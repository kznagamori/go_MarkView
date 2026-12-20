package document

import "github.com/kznagamori/go_MarkView/internal/renderer"

// comment.go はコメントを付ける・直す・消す書き換えを作る（IMP-139。FR-161, MD-093。4.169.0）。
// 書いた後に解き直して、本文のブロックの並びとコメントの一覧が書こうとしたとおりかを確かめる。

// PlanAddComment は、c をファイルの末尾に足す書き換えを作る（MD-093 の「置き場所」）。
// 書けない文書は ErrNoCommentPlace、決まりに合わない c は ErrBadComment、不正なバイト列は ErrNotEditable。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-126 が赤）。
func PlanAddComment(r *renderer.Renderer, raw []byte, c Comment) (Change, error) {
	return nil, nil
}

// PlanUpdateComment は、一覧の index 番目のコメントを c に置き換える書き換えを作る。中身が同じなら changed は偽。
// 行数が変わるときは、その下を指しているほかのコメントの行番号も、同じ Change で直す（4.170.0）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-127 が赤）。
func PlanUpdateComment(r *renderer.Renderer, raw []byte, index int, c Comment) (ch Change, changed bool, err error) {
	return nil, false, nil
}

// PlanDeleteComment は、一覧の index 番目のコメントを取り除く書き換えを作る（MD-093 の「取り除き方」）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-127・UT-128 が赤）。
func PlanDeleteComment(r *renderer.Renderer, raw []byte, index int) (Change, error) {
	return nil, nil
}
