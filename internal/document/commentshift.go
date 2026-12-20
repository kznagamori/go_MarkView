package document

import "github.com/kznagamori/go_MarkView/internal/renderer"

// commentshift.go は、本文の行数が変わる書き換えと、コメントの行番号の関係を持つ（IMP-139。FR-145, FR-161）。

// Reflows は、ch を当てると本文の行番号が動くかを返す（Entry.Reflow。IMP-108。4.170.0）。
// 行数が変わる Patch の後ろに、本文（空白と、末尾に続けて並ぶ注釈のほかのもの）があれば真。
// 末尾の最後のコメントと一緒に直前の空行を取り除くときは、後ろに本文が無いので偽。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-123 のケース 14〜16 が赤）。
func (c Change) Reflows(raw []byte, blocks renderer.CommentBlocks) bool {
	return false
}

// ShiftComments は、コードブロックの書き換え p（IMP-122）で行数が変わるとき、
// コメントの行番号を直す Patch を足した Change を返す。変わらなければ p だけ。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-130 が赤）。
func ShiftComments(r *renderer.Renderer, raw []byte, p Patch) (Change, error) {
	return Change{p}, nil
}
