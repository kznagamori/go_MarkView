package opener

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestOpenNewWindow_Rejects は、開くファイルが確かめられないときに起動しないことを検証する
// （UT-707 のケース 1。根拠: FR-054, NFR-035, FR-110 / IMP-174。4.187.0）。
func TestOpenNewWindow_Rejects(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("# a"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir) // 相対パスの a.md が実在するようにする（os.Stat の失敗だけで拒む実装を通さない）

	for name, path := range map[string]string{
		"空文字": "", "実在する相対パス": "a.md", "存在しない絶対パス": filepath.Join(dir, "nosuch.md"),
	} {
		t.Run(name, func(t *testing.T) {
			calls := record(t)
			if err := OpenNewWindow(NewWindow{Path: path}); !errors.Is(err, ErrNotFound) {
				t.Errorf("OpenNewWindow = %v, want ErrNotFound", err)
			}
			if len(*calls) != 0 {
				t.Errorf("起動した: %+v", *calls)
			}
		})
	}
}

// TestOpenNewWindow_Command は、起動するものと引数を検証する（UT-707 のケース 2〜5。根拠: FR-054, FR-012, NFR-035 / IMP-174）。
//
// **起動するものが、いま動いている実行ファイルであることが要である**（NFR-035 の 5 つ目）。
func TestOpenNewWindow_Command(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	file := filepath.Join(base, "a.md")
	// ケース 5: 空白と記号を含む名前（シェルを経由しない）
	odd := filepath.Join(base, "a b&c;d'e(f)")
	oddFile := filepath.Join(odd, "x y&z;.md")
	if err := os.Mkdir(odd, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{file, oddFile} {
		if err := os.WriteFile(p, []byte("# a"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, tt := range []struct {
		name string
		w    NewWindow
		want []string
	}{
		{"2: ファイルだけ", NewWindow{Path: file}, []string{file}},
		{"3: すべて", NewWindow{Path: file, TreeRoot: base, Anchor: "概要", Cascade: 3},
			[]string{"--tree-root=" + base, "--anchor=概要", "--cascade=3", file}},
		{"4: ツリールートが空", NewWindow{Path: file, Anchor: "概要", Cascade: 3},
			[]string{"--anchor=概要", "--cascade=3", file}},
		{"4: 見出しが空", NewWindow{Path: file, TreeRoot: base, Cascade: 3},
			[]string{"--tree-root=" + base, "--cascade=3", file}},
		{"4: 段数が 0", NewWindow{Path: file, TreeRoot: base, Anchor: "概要"},
			[]string{"--tree-root=" + base, "--anchor=概要", file}},
		{"5: 記号と、オプションに見える見出し", NewWindow{Path: oddFile, TreeRoot: odd, Anchor: "--help"},
			[]string{"--tree-root=" + odd, "--anchor=--help", oddFile}},
		{"5: = と空白のある見出し", NewWindow{Path: file, Anchor: "a=b c"}, []string{"--anchor=a=b c", file}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := record(t)
			if err := OpenNewWindow(tt.w); err != nil {
				t.Fatalf("OpenNewWindow がエラーを返した: %v", err)
			}
			if len(*calls) != 1 {
				t.Fatalf("起動が %d 回, want 1", len(*calls))
			}
			if got := (*calls)[0]; got.name != exe || !reflect.DeepEqual(got.args, tt.want) {
				t.Errorf("起動 = %q %q\nwant %q %q", got.name, got.args, exe, tt.want)
			}
		})
	}
}

// TestOpenNewWindow_StartError は、起動の失敗を、ファイルが無いことと分けて返すことを検証する
// （UT-707 のケース 6。根拠: FR-110 / IMP-174, IMP-315）。
func TestOpenNewWindow_StartError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.md")
	if err := os.WriteFile(file, []byte("# a"), 0o644); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("failed to start")
	original := runCommand
	runCommand = func(string, ...string) error { return failed }
	t.Cleanup(func() { runCommand = original })

	if err := OpenNewWindow(NewWindow{Path: file}); !errors.Is(err, failed) || errors.Is(err, ErrNotFound) {
		t.Errorf("OpenNewWindow = %v, want 起動の失敗（ErrNotFound ではない）", err)
	}
}
