package filetree

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Sort はツリーの並び順（FR-038。IMP-137。4.116.0）。desktop が App.cfg から作る（IMP-196）。
type Sort struct {
	Key  string // SortName | SortCreated | SortModified
	Desc bool
}

// 並び順の基準（FR-038, UI-110。IMP-137）。設定の値（config.TreeSortKey。IMP-150）と同じ文字列。
const (
	SortName     = "name"
	SortCreated  = "created"
	SortModified = "modified"
)

// sortNodes は nodes を s の並び順で並べる（ReadDir が件数の上限で切る前に呼ぶ。IMP-137）。
//
// 規則（FR-038）:
//  1. ディレクトリを先、ファイルを後にまとめる（向きに関わらない）。それぞれを同じ基準・同じ向きで並べる
//  2. 名前は golang.org/x/text/collate（language.Und・Loose・Numeric）で比べる。同じなら Loose を付けない照合、
//     それでも同じならバイト列で比べる（区別して比べた順。並びを決まった順にする）
//  3. 日時は Unix ミリ秒で比べる。作成日時が 0（取れない）なら更新日時で代える。日時が同じなら名前の昇順
//     （向きに関わらない）。日時を取れない項目（0）は最も古いもの
//  4. 降順は 2 と 3 の基準の比べを逆にする。3 の「同じなら名前の昇順」は逆にしない
//
// 知らない Key は SortName として扱う（設定の正規化を通った値しか来ないが、境界の値を信じない）。
//
// **collate.Collator は複数のゴルーチンから同時に使えない**ため、呼ぶたびに作り、パッケージ変数で共有しない
// （IMP-024, IMP-137）。照合は比べるたびではなく、項目ごとに 1 回だけ照合の鍵（KeyFromString）を作って
// バイト列で比べる（鍵の比べは Compare と同じ順。5,000 件のディレクトリで照合を何万回も繰り返さない）。
func sortNodes(nodes []Node, s Sort) {
	loose := collate.New(language.Und, collate.Loose, collate.Numeric)
	strict := collate.New(language.Und, collate.Numeric)
	var looseBuf, strictBuf collate.Buffer

	items := make([]sortItem, len(nodes))
	for i, n := range nodes {
		items[i] = sortItem{
			node:   n,
			loose:  loose.KeyFromString(&looseBuf, n.Name),
			strict: strict.KeyFromString(&strictBuf, n.Name),
		}
	}

	var when func(Node) int64
	switch s.Key {
	case SortCreated:
		when = func(n Node) int64 {
			if n.Created != 0 {
				return n.Created
			}
			return n.Modified // 作成日時を取れなければ更新日時で代える
		}
	case SortModified:
		when = func(n Node) int64 { return n.Modified }
	}

	slices.SortFunc(items, func(a, b sortItem) int {
		// 1. ディレクトリを先（向きに関わらない）
		if a.node.IsDir != b.node.IsDir {
			if a.node.IsDir {
				return -1
			}
			return 1
		}
		// 2. 名前の並び。降順なら全体を逆にする
		if when == nil {
			return directed(a.compareName(b), s.Desc)
		}
		// 3. 日時の並び。0（取れない）は最も古い。同じなら名前の昇順（逆にしない）
		if c := cmp.Compare(when(a.node), when(b.node)); c != 0 {
			return directed(c, s.Desc)
		}
		return a.compareName(b)
	})

	for i := range items {
		nodes[i] = items[i].node
	}
}

// sortItem は並べる項目と、その名前の照合の鍵（sortNodes）。
type sortItem struct {
	node          Node
	loose, strict []byte
}

// compareName は名前の昇順で比べる（IMP-137 の規則 2）。
func (a sortItem) compareName(b sortItem) int {
	if c := bytes.Compare(a.loose, b.loose); c != 0 {
		return c
	}
	if c := bytes.Compare(a.strict, b.strict); c != 0 {
		return c
	}
	return strings.Compare(a.node.Name, b.node.Name)
}

// directed は昇順の比べの結果を、desc なら逆にする（IMP-137 の規則 4）。
func directed(c int, desc bool) int {
	if desc {
		return -c
	}
	return c
}
