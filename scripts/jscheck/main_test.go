// jscheck の合否に対するテスト（UT-830。BR-052）。
package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFiles はテスト用の frontend/js を組み立てる（UT-052）。
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	return dir
}

// TestRun は、2 つの検査の違反がどちらも 1 回の実行で報告され、合否に現れることを検証する
// （UT-830 の 2 つの表のケース 1・2・6・7）。**判定が正しくても、呼び出し側が合否に使わなければ通ってしまう。**
func TestRun(t *testing.T) {
	const defs = `export const S = { open: "Open", rendering: "Rendering..." };`

	tests := []struct {
		name  string
		files map[string]string
		want  []string // エラーに含まれるべき断片。空なら合格を期待
	}{
		{
			name: "2 種類の違反を、どちらも報告する（下の階層のファイルも読む）",
			files: map[string]string{
				"strings.js":   defs,
				"util.js":      utilOK,
				"sub/panel.js": `title = S.open; if (event.key === "Tab") b();`,
			},
			want: []string{"strings.js:1: S.rendering", "sub/panel.js:1: title = S.open;"},
		},
		{
			name:  "文言だけの違反",
			files: map[string]string{"strings.js": defs, "util.js": utilOK, "a.js": `title = S.open;`},
			want:  []string{"strings.js:1: S.rendering"},
		},
		{
			name:  "Tab だけの違反",
			files: map[string]string{"strings.js": defs, "util.js": utilOK, "a.js": `t = S.open + S.rendering; f("Tab" === key);`},
			want:  []string{"a.js:1: t = S.open"},
		},
		{
			name:  "strings.js と util.js の形が変わって、どちらも読み取れない",
			files: map[string]string{"strings.js": `export default {};`, "util.js": `export const x = 1;`},
			want:  []string{"UI 文言を検査できない", "Tab の判定を検査できない"},
		},
		{
			name:  ".js が 1 つも無い",
			files: map[string]string{"readme.txt": "S.open"},
			want:  []string{"UI 文言を検査できない", "Tab の判定を検査できない"},
		},
		{
			name: "違反なし（.js のほかは読まない）",
			files: map[string]string{
				"strings.js": defs, "util.js": utilOK, "a.js": `t = S.open + S.rendering;`,
				"memo.txt": `event.key === "Tab"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := run(writeFiles(t, tt.files))
			if len(tt.want) == 0 {
				if err != nil {
					t.Errorf("run() error = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("run() error = nil, want エラー")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("run() error = %q, want %q を含む", err, want)
				}
			}
		})
	}
}

// TestRun_MissingDir は、探索先が無ければ、そのことを理由に失敗することを検証する（UT-013）。
func TestRun_MissingDir(t *testing.T) {
	if err := run(filepath.Join(t.TempDir(), "nope")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("run() error = %v, want fs.ErrNotExist", err)
	}
}
