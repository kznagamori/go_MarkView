package document

import "github.com/kznagamori/go_MarkView/internal/renderer"

// commentmove.go はコメントの取り除き方と、まとめ直し・すべて削除を持つ（IMP-139。FR-162, MD-093。4.170.0）。

// PlanMoveComments は、途中のコメントを末尾へ移し、すべての行番号を書き直す（FR-162）。
// lines は一覧の順に、いま●が出ている行の番号（書く前の内容での行）。moved は移した数。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-129 が赤）。
func PlanMoveComments(r *renderer.Renderer, raw []byte, lines []int) (ch Change, moved int, changed bool, err error) {
	return nil, 0, false, nil
}

// PlanDeleteAllComments は、すべてのコメントを取り除く（FR-162）。n は消した数。形の合わない注釈は残す。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-128・UT-129 が赤）。
func PlanDeleteAllComments(r *renderer.Renderer, raw []byte) (ch Change, n int, err error) {
	return nil, 0, nil
}
