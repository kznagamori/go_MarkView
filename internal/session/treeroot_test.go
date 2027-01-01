package session

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// TestResolveStartup_TreeRoot は、--tree-root で渡したディレクトリをツリールートにすることを検証する
// （UT-803 のケース 18〜22。根拠: FR-012, FR-054 / IMP-193。4.187.0）。
//
// **変えるのはツリールートだけで、表示対象の決め方は変えない。** ケース 18（使う）とケース 20（使えなければ、無かったものとして
// 扱う）は両方向である。
func TestResolveStartup_TreeRoot(t *testing.T) {
	root := tempDir(t)
	docs, sub, other, cwd := filepath.Join(root, "docs"), filepath.Join(root, "docs", "sub"), tempDir(t), tempDir(t)
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatalf("ディレクトリを作成できない: %v", err)
	}
	writeFiles(t, docs, "a.md")
	writeFiles(t, sub, "a.md")
	writeFiles(t, other, "README.md")
	writeFiles(t, cwd, "README.md")

	inDocs := filepath.Join(docs, "a.md")
	for _, tt := range []struct {
		name          string
		args          []string
		treeRoot, cwd string
		wantRoot      string
		wantInitial   string
	}{
		{"18: 引数のファイルの上のディレクトリ", []string{inDocs}, root, cwd, root, inDocs},
		{"19: 引数がディレクトリ", []string{other}, root, cwd, root, filepath.Join(other, "README.md")},
		{"19: 引数なし", nil, root, cwd, root, filepath.Join(cwd, "README.md")},
		{"20: 無いディレクトリ", []string{inDocs}, filepath.Join(root, "nosuch"), cwd, docs, inDocs},
		{"20: ファイル", []string{inDocs}, inDocs, cwd, docs, inDocs},
		{"21: 相対パス", []string{filepath.Join("docs", "sub", "a.md")}, "docs", root, docs, filepath.Join(sub, "a.md")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveStartup(tt.args, tt.treeRoot, tt.cwd, tempDir(t))
			if err != nil {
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

	t.Run("22: 引数のファイルが無い", func(t *testing.T) {
		got, err := ResolveStartup([]string{filepath.Join(docs, "nosuch.md")}, root, cwd, tempDir(t))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("エラー = %v, want fs.ErrNotExist", err)
		}
		if got.TreeRoot != root || got.Initial != "" {
			t.Errorf("TreeRoot = %q, Initial = %q, want %q, \"\"", got.TreeRoot, got.Initial, root)
		}
	})
}
