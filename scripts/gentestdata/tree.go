package main

// tree.go — ファイルツリーの並べ替えの検証用（E2E-012。E2E-249。4.119.0）。
//
//   - sort/: 名前の順・作成日時の順・更新日時の順が、逆順も含めてどれも違うように作る（FR-038）。基準を
//     変えても並びが変わらなければ、その基準が効いていない
//   - many/: f0001.md〜f5000.md の 5,000 件。更新日時を名前の順に 1 秒ずつ新しくする（E2E-249 の手順 12。
//     更新日時の降順で並べてから 1,000 件で切ると、f5000.md〜f4001.md が残る。FR-032, FR-038）
//
// **どちらも作るたびに消してから作り直す。** sort/ は作る順が作成日時になる——既にあるファイルへ書き直すと、
// 作成日時が前に作ったときのまま残る。E2E-249 の手順 11 が sort/ に足した a1.md も消える。

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// sortItem は sort/ の 1 つの項目（E2E-012 の表の 1 行）。
type sortItem struct {
	name     string
	dir      bool      // ディレクトリなら中に x.md を作る（表示する種類を含まないディレクトリはツリーに出ない。FR-031）
	modified time.Time // 更新日時（os.Chtimes）
}

// sortItems は sort/ の項目を、**作る順**（＝作成日時の順。E2E-012 の表の「作る順」）に並べたもの。
//
// 4.120.0 の順。4.119.0 の順は名前のちょうど逆で、作成日時の降順が名前の昇順と同じ並びだった。
// 更新日時は UTC の正午（ツールチップのローカルの時刻で、日付が時差で変わらない。UI-034）。
var sortItems = []sortItem{
	{name: "dir1", dir: true, modified: noonUTC(2022, time.June, 1)},
	{name: "dir10", dir: true, modified: noonUTC(2023, time.June, 1)},
	{name: "dir2", dir: true, modified: noonUTC(2021, time.June, 1)},
	{name: "b.md", modified: noonUTC(2023, time.January, 1)},
	{name: "a2.md", modified: noonUTC(2020, time.January, 1)},
	{name: "C.md", modified: noonUTC(2021, time.January, 1)},
	{name: "a10.md", modified: noonUTC(2022, time.January, 1)},
}

// sortModifyOrder は更新日時を設定する順（**名前の昇順**。E2E-012。人が書いたリテラル）。
//
// **7 つすべて（ディレクトリの中の x.md を含む）を作り終えてから設定する**——中にファイルを作ると
// ディレクトリの更新日時が変わる。**作る順と違う順で設定する**のは、L1 で os.Chtimes が状態の変更日時
// （ctime）を今の時刻にするため——ctime を作成日時と取り違える実装（IMP-136 に反するもの）では作成日時の
// 並びが名前の順になり、作成日時の並び（E2E-249 の確認内容 6）と見分けられる（4.120.0）。
var sortModifyOrder = []string{"dir1", "dir2", "dir10", "a2.md", "a10.md", "b.md", "C.md"}

// sortCreateGap は項目を作る間隔。**1 秒以上空ける**（作成日時が同じだと名前の昇順で並び、作成日時の並びを
// 見分けられない。E2E-012）。時刻の細かさがファイルシステムで違うため、少し余らせる。
const sortCreateGap = 1100 * time.Millisecond

// manyCount は many/ の件数（E2E-249 の手順 12）。
const manyCount = 5000

// manyBase は many/ の f0001.md の更新日時。以降は名前の順に 1 秒ずつ新しくする（UTC の正午から）。
var manyBase = noonUTC(2024, time.January, 1)

func noonUTC(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.UTC)
}

// generateSort は dir/sort/ を作り直す。
func generateSort(dir string) error {
	root := filepath.Join(dir, "sort")
	if err := removeAll(root); err != nil {
		return err
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("生成先を作れない (%s): %w", root, err)
	}

	fmt.Printf("sort/: 作成日時を分けるため、%v ずつ空けて %d 項目を作る\n", sortCreateGap, len(sortItems))

	for i, item := range sortItems {
		if i > 0 {
			time.Sleep(sortCreateGap)
		}

		if err := createSortItem(root, item); err != nil {
			return err
		}
	}

	byName := make(map[string]sortItem, len(sortItems))
	for _, item := range sortItems {
		byName[item.name] = item
	}

	for _, name := range sortModifyOrder {
		item, ok := byName[name]
		if !ok {
			return fmt.Errorf("sort/ の更新日時の順に、作る項目に無い名前がある: %s", name)
		}

		path := filepath.Join(root, name)
		if err := os.Chtimes(path, item.modified, item.modified); err != nil {
			return fmt.Errorf("更新日時を設定できない (%s): %w", path, err)
		}
	}

	return nil
}

// createSortItem は sort/ の 1 項目を作る。ディレクトリなら中に x.md を作る。
func createSortItem(root string, item sortItem) error {
	path := filepath.Join(root, item.name)

	if !item.dir {
		return os.WriteFile(path, []byte(sortFileContent(item.name)), 0o644)
	}

	if err := os.Mkdir(path, 0o755); err != nil {
		return fmt.Errorf("ディレクトリを作れない (%s): %w", path, err)
	}

	return os.WriteFile(filepath.Join(path, "x.md"), []byte(sortFileContent(item.name+"/x.md")), 0o644)
}

func sortFileContent(name string) string {
	return fmt.Sprintf(`# %s

ファイルツリーの並べ替え（E2E-249）の検証用のファイルです（E2E-012）。`+"`go run ./scripts/gentestdata`"+` が作ります。
作り直すと作成日時は作り直した時刻になりますが、順は同じです。
`, name)
}

// generateMany は dir/many/ を作り直す。
func generateMany(dir string) error {
	root := filepath.Join(dir, "many")
	if err := removeAll(root); err != nil {
		return err
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("生成先を作れない (%s): %w", root, err)
	}

	for i := 1; i <= manyCount; i++ {
		name := fmt.Sprintf("f%04d.md", i)
		path := filepath.Join(root, name)

		if err := os.WriteFile(path, []byte("# "+name+"\n"), 0o644); err != nil {
			return fmt.Errorf("作成できない (%s): %w", path, err)
		}

		modified := manyBase.Add(time.Duration(i-1) * time.Second)
		if err := os.Chtimes(path, modified, modified); err != nil {
			return fmt.Errorf("更新日時を設定できない (%s): %w", path, err)
		}
	}

	fmt.Printf("many/: %d 件（更新日時は名前の順に 1 秒ずつ新しい）\n", manyCount)

	return nil
}
