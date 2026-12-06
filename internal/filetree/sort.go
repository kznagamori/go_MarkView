package filetree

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
// 規則（FR-038）: ディレクトリを先、ファイルを後にまとめ、それぞれを同じ基準・同じ向きで並べる。名前は
// golang.org/x/text/collate（language.Und・Loose・Numeric）で比べ、同じなら Loose を付けない照合、それでも
// 同じならバイト列で比べる。日時は Unix ミリ秒で比べ、作成日時が 0 なら更新日時で代え、日時が同じなら名前の
// 昇順。日時を取れない項目（0）は最も古いもの。降順は名前と日時の比べを逆にする（日時の同点の名前の昇順は
// 逆にしない）。知らない Key は SortName として扱う。**collate.Collator は呼ぶたびに作る**（IMP-024）。
//
// TODO(v1.2.0): 宣言だけのスタブ。何もしない。実装で置き換える（UT-310 が赤）。
func sortNodes(nodes []Node, s Sort) {}
