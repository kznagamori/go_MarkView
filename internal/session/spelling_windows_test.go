package session

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// ActualPath は実物の綴りを返す（UT-832。根拠: FR-012, FR-030, FR-031, FR-050 / IMP-025, IMP-191）。
//
// **期待値は、作ったときの名前を人が書いたリテラルとする**（UT-031）。結果の末尾だけを比べず、根（root）からの
// 全体を比べる——途中のディレクトリの綴りが違うだけでも、ツリーの行と一致しなくなる（BUG-075）。
func TestActualPath_Windows(t *testing.T) {
	root := tempDir(t)
	touch(t, filepath.Join(root, "Docs", "Read Me.md"))
	touch(t, filepath.Join(root, "Docs", "日本語 Ａ.md"))

	tests := []struct {
		name string
		in   string // root の下のパス。書かれた綴り
		want string // root の下のパス。実物の綴り
	}{
		// 直さないケースを先に見る（UT-013）
		{"ケース 1: 実物と同じ綴り", `Docs\Read Me.md`, `Docs\Read Me.md`},
		{"ケース 2: 無いファイルは、途中のディレクトリも書かれたまま", `docs\none.md`, `docs\none.md`},
		{"ケース 3: ワイルドカードを、合う名前に読み替えない", `Docs\Read*.md`, `Docs\Read*.md`},

		{"ケース 4: ファイル名だけが違う", `Docs\read me.MD`, `Docs\Read Me.md`},
		{"ケース 5: 途中のディレクトリだけが違う", `DOCS\Read Me.md`, `Docs\Read Me.md`},
		{"ケース 6: ディレクトリそのもの（末尾の区切り文字は除く）", `docs\`, `Docs`},
		{"ケース 7: 全角の英字", `docs\日本語 ａ.md`, `Docs\日本語 Ａ.md`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// filepath.Join は末尾の区切り文字を落とすため、つなぐだけにする。
			got := ActualPath(root + `\` + tt.in)

			if want := root + `\` + tt.want; got != want {
				t.Errorf("ActualPath(%q) = %q, want %q", tt.in, got, want)
			}
		})
	}

	// ケース 8: ドライブ文字と、根の側の綴り。ツリーの行は、根まで上がっても実物の綴りである（FR-039）。
	t.Run("ケース 8: ドライブ文字から小文字で書かれた絶対パス", func(t *testing.T) {
		want := filepath.Join(root, "Docs", "Read Me.md")

		if got := ActualPath(strings.ToLower(want)); got != want {
			t.Errorf("ActualPath(%q) = %q, want %q", strings.ToLower(want), got, want)
		}
	})

	t.Run("ケース 9: ドライブの根", func(t *testing.T) {
		drive := strings.ToLower(filepath.VolumeName(root)) + `\`

		if got, want := ActualPath(drive), strings.ToUpper(drive); got != want {
			t.Errorf("ActualPath(%q) = %q, want %q", drive, got, want)
		}
	})

	t.Run("ケース 10: 絶対パスでないものと空文字は、そのまま", func(t *testing.T) {
		for _, in := range []string{"", ".", `docs\Read Me.md`} {
			if got := ActualPath(in); got != in {
				t.Errorf("ActualPath(%q) = %q。そのまま返すはず", in, got)
			}
		}
	})
}

// TestActualPath_KeepsLink は、リンクを解かずに、リンクの名前の綴りだけを直すことを検証する
// （UT-832 のケース 11）。ツリーに並ぶのはリンクの名前であり、実体のパスに変えると、行と一致せず、リンクで開いた
// 文書のパスの表示も変わる（IMP-025, AR-070）。
//
// **シンボリックリンクの方が要である。** filepath.EvalSymlinks はジャンクションを解かないため、EvalSymlinks で綴りを
// 直す実装は、ジャンクションだけでは見分けられない。作るのに管理者の権限か開発者モードが要り、無い環境では飛ばす
// （CI の Windows のランナーでは走る）。
func TestActualPath_KeepsLink(t *testing.T) {
	root := tempDir(t)
	target := filepath.Join(root, "Real")
	touch(t, filepath.Join(target, "A.md"))

	check := func(t *testing.T, in, want string) {
		t.Helper()
		if got := ActualPath(filepath.Join(root, in)); got != filepath.Join(root, want) {
			t.Errorf("ActualPath(%q) = %q, want %q（リンクは解かない）", in, got, want)
		}
	}

	t.Run("ジャンクション", func(t *testing.T) {
		// 作る関数は標準ライブラリに無い。
		cmd := exec.Command("cmd")
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: fmt.Sprintf(`cmd /c mklink /J "%s" "%s"`, filepath.Join(root, "Link"), target),
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("ジャンクションを作れない: %v: %s", err, out)
		}
		check(t, `link\a.MD`, `Link\A.md`)
	})

	t.Run("シンボリックリンク", func(t *testing.T) {
		if err := os.Symlink(target, filepath.Join(root, "Sym")); err != nil {
			t.Skipf("シンボリックリンクを作る権限が無い: %v", err)
		}
		if err := os.Symlink(filepath.Join(target, "A.md"), filepath.Join(root, "Alias.md")); err != nil {
			t.Fatalf("シンボリックリンクを作れない: %v", err)
		}
		check(t, `sym\a.MD`, `Sym\A.md`)
		check(t, `alias.MD`, `Alias.md`)
	})
}

// TestActualPath_ShortName は、8.3 形式の短い名前を実物の名前にすることを検証する（UT-832 のケース 12）。
// ツリーには長い名前で並ぶ。%TEMP% が短い名前で設定されている環境もある。
func TestActualPath_ShortName(t *testing.T) {
	root := tempDir(t)
	long := filepath.Join(root, "Long Directory Name", "Long File Name.md")
	touch(t, long)

	in, err := syscall.UTF16PtrFromString(long)
	if err != nil {
		t.Fatalf("パスを変換できない: %v", err)
	}
	buf := make([]uint16, 1024)
	if n, err := syscall.GetShortPathName(in, &buf[0], uint32(len(buf))); err != nil || n == 0 {
		t.Fatalf("短い名前を得られない: %v", err)
	}
	short := syscall.UTF16ToString(buf)
	if !strings.Contains(filepath.Base(short), "~") {
		t.Skipf("このボリュームは 8.3 形式の短い名前を作らない（%s）", filepath.VolumeName(root))
	}

	if got := ActualPath(short); got != long {
		t.Errorf("ActualPath(%q) = %q, want %q", short, got, long)
	}
}

// TestResolveStartup_ActualSpelling は、起動時の引数とカレントディレクトリを実物の綴りにすることを検証する
// （UT-803 のケース 14〜17。根拠: FR-012, FR-013, FR-030 / IMP-193）。
func TestResolveStartup_ActualSpelling(t *testing.T) {
	root := tempDir(t)
	docs, plain := filepath.Join(root, "Docs"), filepath.Join(root, "Plain")
	touch(t, filepath.Join(docs, "README.md"))
	touch(t, filepath.Join(docs, "Design.md"))
	touch(t, filepath.Join(plain, "a.txt"))

	tests := []struct {
		name        string
		args        []string
		cwd         string
		wantRoot    string
		wantInitial string
	}{
		{"ケース 14: ファイル名の綴りが違う引数", []string{`design.MD`}, docs, docs, filepath.Join(docs, "Design.md")},
		{"ケース 15: ディレクトリの綴りが違う引数", []string{`dOCS`}, root, docs, filepath.Join(docs, "README.md")},
		{"ケース 16: カレントの綴りが違い、引数なし", nil, filepath.Join(root, "DOCS"), docs, filepath.Join(docs, "README.md")},
		{"ケース 17: カレントの綴りが違い、無いファイルの引数", []string{`none.md`}, filepath.Join(root, "PLAIN"), plain, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// ケース 17 は解決に失敗する。ツリールートはそのときも決まる（FR-012）。
			got, err := ResolveStartup(tt.args, "", tt.cwd, "")
			if (err != nil) != (tt.wantInitial == "") {
				t.Fatalf("ResolveStartup() = %v", err)
			}

			if got.TreeRoot != tt.wantRoot {
				t.Errorf("TreeRoot = %q, want %q", got.TreeRoot, tt.wantRoot)
			}
			if got.Initial != tt.wantInitial {
				t.Errorf("Initial = %q, want %q", got.Initial, tt.wantInitial)
			}
		})
	}
}

// TestResolveStartup_TreeRootSpelling は、--tree-root の綴りも実物にそろえることを検証する
// （UT-803 のケース 23。根拠: FR-012, FR-054, FR-030 / IMP-193。4.187.0）。
//
// 綴りが違うままだと、ツリーの強調（FR-031）が新しいウィンドウでだけ出ない（BUG-075 と同じ形）。
func TestResolveStartup_TreeRootSpelling(t *testing.T) {
	root := tempDir(t)
	docs := filepath.Join(root, "Docs")
	target := filepath.Join(docs, "sub", "a.md")
	touch(t, target)

	got, err := ResolveStartup([]string{target}, filepath.Join(root, "dOCS"), root, "")
	if err != nil {
		t.Fatalf("ResolveStartup() = %v", err)
	}
	if got.TreeRoot != docs || got.Initial != target {
		t.Errorf("TreeRoot = %q, Initial = %q, want %q, %q", got.TreeRoot, got.Initial, docs, target)
	}
}

// caseSensitiveDir は、中の名前の大文字と小文字を区別するディレクトリを作る。作れない環境では飛ばす。
func caseSensitiveDir(t *testing.T) string {
	t.Helper()

	dir := filepath.Join(tempDir(t), "Sensitive")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("ディレクトリを作れない: %v", err)
	}
	if out, err := exec.Command("fsutil", "file", "setCaseSensitiveInfo", dir, "enable").CombinedOutput(); err != nil {
		t.Skipf("大文字と小文字を区別するディレクトリを作れない: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return dir
}

// TestActualPath_CaseSensitiveDir は、大文字と小文字を区別するディレクトリ（WSL で作ったものなど）で、別の
// ファイルのパスに変えないことを検証する（UT-832 のケース 13）。**開く文書を取り違えると、編集モードで別のファイルを
// 書き換える**（FR-143）。
func TestActualPath_CaseSensitiveDir(t *testing.T) {
	dir := caseSensitiveDir(t)
	touch(t, filepath.Join(dir, "A.md"))
	touch(t, filepath.Join(dir, "a.md"))

	for _, name := range []string{"A.md", "a.md"} {
		in := filepath.Join(dir, name)
		if got := ActualPath(in); got != in {
			t.Errorf("ActualPath(%q) = %q。別のファイルを指している", in, got)
		}
	}
}
