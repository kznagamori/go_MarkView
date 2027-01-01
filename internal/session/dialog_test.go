package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// dialogSep は OS の区切り文字を人が書いたもの（UT-031。filepath.Separator や DialogDir の式を使わない）。
func dialogSep() string {
	if runtime.GOOS == "windows" {
		return `\`
	}
	return "/"
}

// dirLink は target を指すディレクトリのリンク link を作る。Windows はジャンクション（管理者の権限なしに
// 作れる）、ほかはシンボリックリンク。作れなければ t.Skip する（UT-035）。
//
// **前提を確かめる。** os.Lstat がリンクをディレクトリと認めてしまう環境では、UT-824 のケース 9 が何も見ない
// まま緑になる（Wails v2.15.0 の確かめは os.Lstat）。
func dirLink(t *testing.T, target, link string) {
	t.Helper()

	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Skipf("ジャンクションを作れない（UT-035）: %v\n%s", err, out)
		}
	} else if err := os.Symlink(target, link); err != nil {
		t.Skipf("シンボリックリンクを作れない（UT-035）: %v", err)
	}

	fi, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("作ったリンクを調べられない: %v", err)
	}
	if fi.IsDir() {
		t.Fatalf("前提: os.Lstat がリンク %s をディレクトリと認めた（Mode = %v）", link, fi.Mode())
	}
}

// TestDialogDir は、OS のファイルのダイアログに渡す初めのディレクトリを検証する
// （UT-824。根拠: FR-010, FR-123 / IMP-198。4.133.0。BUG-067）。
//
// Wails v2.15.0 は、初めのディレクトリが無いとダイアログを出さずにエラーを返し、確かめに os.Lstat を使うため
// リンクをディレクトリと認めない。ファイルを開くボタンを押しても何も起きない形で現れた。
//
// **ケース 2 と 8 が BUG-067 の 2 つの形である**——2 は開いている文書のフォルダを消した後、8 はリンクの
// フォルダで起動した後。**ケース 9 を欠くと、末尾の区切り文字を付け忘れた実装が、5 の期待を直すだけで通る。**
// 空文字を返すケースを先に書く（UT-013）。期待のパスは、t.TempDir() の値に続けて人が書く（UT-031）。
//
// 2 つのダイアログがこの関数を通ることは desktop にあり対象外（UT-002。E2E-221・E2E-324・E2E-424）。
func TestDialogDir(t *testing.T) {
	sep := dialogSep()

	// ケース 1: ツリールートが未確定。
	t.Run("1 空文字", func(t *testing.T) {
		if got := DialogDir(""); got != "" {
			t.Errorf("DialogDir(\"\") = %q, want 空文字", got)
		}
	})

	// ケース 2: 開いている文書のフォルダごと消した形。残っている親を返さない（OS の既定に任せる。利用者の判断）。
	t.Run("2 存在しないディレクトリ", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "gone")
		if got := DialogDir(dir); got != "" {
			t.Errorf("DialogDir(%q) = %q, want 空文字（残っている親を返さない）", dir, got)
		}
	})

	// ケース 3: ファイル。
	t.Run("3 ファイル", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "a.md")
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := DialogDir(file); got != "" {
			t.Errorf("DialogDir(%q) = %q, want 空文字", file, got)
		}
	})

	// ケース 4: 宛先の無いリンク（Linux はシンボリックリンク、Windows はジャンクション）。
	t.Run("4 宛先の無いリンク", func(t *testing.T) {
		root := t.TempDir()
		target, link := filepath.Join(root, "target"), filepath.Join(root, "link")
		if err := os.Mkdir(target, 0o755); err != nil {
			t.Fatal(err)
		}
		dirLink(t, target, link)
		if err := os.Remove(target); err != nil {
			t.Fatal(err)
		}
		if got := DialogDir(link); got != "" {
			t.Errorf("DialogDir(%q) = %q, want 空文字", link, got)
		}
	})

	// ケース 5: 末尾に区切り文字を 1 つ付ける。ケース 6: 既に付いていれば重ねない。
	t.Run("5・6 ディレクトリ", func(t *testing.T) {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "d"), 0o755); err != nil {
			t.Fatal(err)
		}
		want := root + sep + "d" + sep
		if got := DialogDir(root + sep + "d"); got != want {
			t.Errorf("DialogDir(区切り文字なし) = %q, want %q", got, want)
		}
		if got := DialogDir(want); got != want {
			t.Errorf("DialogDir(%q) = %q, want そのまま（重ねない）", want, got)
		}
	})

	// ケース 7: ドライブの根とファイルシステムの根はそのまま。
	t.Run("7 根", func(t *testing.T) {
		root := "/"
		if runtime.GOOS == "windows" {
			root = `C:\`
		}
		if got := DialogDir(root); got != root {
			t.Errorf("DialogDir(%q) = %q, want そのまま", root, got)
		}
	})

	// ケース 8: リンク自身のパスに区切り文字を付ける（実体のパスへ置き換えない）。
	// ケース 9: その結果を os.Lstat に渡すとディレクトリである（Wails の確かめを通る形）。
	t.Run("8・9 ディレクトリを指すリンク", func(t *testing.T) {
		root := t.TempDir()
		target, link := filepath.Join(root, "target"), filepath.Join(root, "link")
		if err := os.Mkdir(target, 0o755); err != nil {
			t.Fatal(err)
		}
		dirLink(t, target, link)

		got := DialogDir(link)
		if want := root + sep + "link" + sep; got != want {
			t.Errorf("DialogDir(%q) = %q, want %q", link, got, want)
		}
		fi, err := os.Lstat(got)
		if err != nil || !fi.IsDir() {
			t.Errorf("os.Lstat(%q) がディレクトリではない（%v, %v）", got, fi, err)
		}
	})
}
