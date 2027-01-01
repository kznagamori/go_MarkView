package filetree

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// nodeNamed は nodes から name の要素を返す（無ければテストを止める）。
func nodeNamed(t *testing.T, nodes []Node, name string) Node {
	t.Helper()
	n, ok := byName(nodes, name)
	if !ok {
		t.Fatalf("%s が結果にない: %v", name, names(nodes))
	}
	return n
}

// TestReadDir_Times は日時の取得を検証する（UT-309 のケース 1・2。根拠: FR-038, UI-034 / IMP-130, IMP-131, IMP-136。
// 4.118.0）。
//
// 日時は os.Chtimes で人が決めた値にし、**Unix ミリ秒のリテラルと比べる**（UT-031）。作成日時（ケース 4）は
// times_windows_test.go、リンク先の日時（ケース 3）と作成日時の取得（ケース 5）は times_linux_test.go。
// 表示の時刻の書き方（ローカルの時刻・分まで・not available。UI-034）はフロント側で対象外（E2E で見る）。
func TestReadDir_Times(t *testing.T) {
	t.Run("1 ファイルの更新日時", func(t *testing.T) {
		root := mkTree(t, "a.md")
		mt := time.Date(2001, 2, 3, 4, 5, 6, 789_000_000, time.UTC)
		if err := os.Chtimes(filepath.Join(root, "a.md"), mt, mt); err != nil {
			t.Fatal(err)
		}

		if got := nodeNamed(t, readDir(t, root), "a.md").Modified; got != 981173106789 {
			t.Errorf("Modified = %d, want 981173106789（2001-02-03T04:05:06.789Z）", got)
		}
	})

	t.Run("2 ディレクトリ自身の更新日時", func(t *testing.T) {
		// 中に x.md を作った後に、d の更新日時を決める（作ると d の更新日時が変わるため）
		root := mkTree(t, "d/x.md")
		mt := time.Date(2002, 3, 4, 5, 6, 7, 0, time.UTC)
		if err := os.Chtimes(filepath.Join(root, "d"), mt, mt); err != nil {
			t.Fatal(err)
		}

		if got := nodeNamed(t, readDir(t, root), "d").Modified; got != 1015218367000 {
			t.Errorf("d の Modified = %d, want 1015218367000（2002-03-04T05:06:07Z。ディレクトリ自身の日時。FR-038）", got)
		}
	})
}
