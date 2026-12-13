package filetree

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// TestCanRead は、ツリールートを移す先を、移す前に読めるか確かめることを検証する
// （UT-311。根拠: FR-039, FR-036, FR-110 / IMP-131, IMP-196。4.133.0）。
//
// 「上へ」のボタン・`Alt+↑`・右クリックメニューで**ツリールートを変える前に**呼ぶ。先に変えると空のツリーに
// なり、無いときに黙って何もしないとボタンが効かないように見える（FR-039）。移れないケースを先に置く（UT-013）。
//
// **ケース 5 と 6 が要である。** 「1 件読めたら通す」実装は空のディレクトリ（io.EOF が返る）を失敗と取り違え、
// 一覧の関数（ReadDir）の結果の件数で決める実装は、Markdown も図も無いディレクトリへ上がれなくする。
//
// 全部を読まないこと（IMP-131）は時間でしか見えないため、ここでは見ない（UT-035。レビュー）。失敗したら
// ツリールートを変えないことは desktop にあり対象外（UT-002。E2E-250）。
func TestCanRead(t *testing.T) {
	// ケース 1: 存在しないパス（desktop が not-found を出す。IMP-315）。
	t.Run("1 存在しないパス", func(t *testing.T) {
		if err := CanRead(filepath.Join(t.TempDir(), "nosuch")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("エラー = %v, want fs.ErrNotExist", err)
		}
	})

	// ケース 2: ファイル。
	t.Run("2 ファイル", func(t *testing.T) {
		root := mkTree(t, "a.md")
		if err := CanRead(filepath.Join(root, "a.md")); !errors.Is(err, ErrNotDir) {
			t.Errorf("エラー = %v, want ErrNotDir", err)
		}
	})

	// ケース 3: 読む権限の無いディレクトリ（permission を出す）。
	t.Run("3 権限の無いディレクトリ", func(t *testing.T) {
		skipUnlessLinux(t, "権限を落としたディレクトリ")
		if os.Geteuid() == 0 {
			t.Skip("実行ユーザが root のため、権限を無視して読める（UT-035）")
		}
		dir := filepath.Join(mkTree(t, "locked/"), "locked")
		if err := os.Chmod(dir, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		if err := CanRead(dir); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("エラー = %v, want fs.ErrPermission", err)
		}
	})

	// ケース 4: 宛先の無いシンボリックリンク。
	t.Run("4 宛先の無いシンボリックリンク", func(t *testing.T) {
		skipUnlessLinux(t, "シンボリックリンク")
		root := t.TempDir()
		link := filepath.Join(root, "dead")
		symlink(t, filepath.Join(root, "nosuch"), link)
		if err := CanRead(link); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("エラー = %v, want fs.ErrNotExist", err)
		}
	})

	// ケース 5〜7: 移れるディレクトリ。ツリーに出すものが無くても、名前が除外の規則に当たっても移れる
	// （フィルターや除外の規則を当てない。ツリールート自身の名前にも当てない。UT-308 のケース 17 と同じ）。
	for _, tt := range []struct {
		name string
		tree []string
		dir  string
	}{
		{"5 空のディレクトリ", []string{"empty/"}, "empty"},
		{"6 .txt だけのディレクトリ", []string{"notes/a.txt"}, "notes"},
		{"6 すべて . で始まるディレクトリ", []string{"dots/.a.md", "dots/.b"}, "dots"},
		{"7 名前が .proj", []string{".proj/a.md"}, ".proj"},
		{"7 名前が node_modules", []string{"node_modules/a.md"}, "node_modules"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := CanRead(filepath.Join(mkTree(t, tt.tree...), tt.dir)); err != nil {
				t.Errorf("エラー = %v, want nil", err)
			}
		})
	}

	// ケース 8: ディレクトリを指すシンボリックリンク。
	t.Run("8 ディレクトリを指すシンボリックリンク", func(t *testing.T) {
		skipUnlessLinux(t, "シンボリックリンク")
		root := mkTree(t, "real/a.md")
		link := filepath.Join(root, "link")
		symlink(t, filepath.Join(root, "real"), link)
		if err := CanRead(link); err != nil {
			t.Errorf("エラー = %v, want nil", err)
		}
	})
}
