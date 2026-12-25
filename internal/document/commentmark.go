package document

import "github.com/kznagamori/go_MarkView/internal/renderer"

// commentmark.go は、コメントの色と完了の印（`[red, done]`）の読み取り・書く形・書き換えを持つ
// （IMP-139。FR-163, MD-093。4.186.0）。

// CommentColor はコメントの色（FR-163, MD-093）。値はファイルに書く語と同じ。
type CommentColor string

const (
	ColorYellow CommentColor = "" // 書かない。読むときは "yellow" も受け付ける
	ColorRed    CommentColor = "red"
	ColorBlue   CommentColor = "blue"
	ColorGreen  CommentColor = "green"
)

// PlanMarkComment は、index のコメントの色と完了の印だけを書き換える（FR-163）。印が今と同じなら changed は偽。
//
// **注釈を組み立て直さない。** 替えるのは、行番号の数字の直後から、引用か `:` の手前までだけとする——手で書いたコメントの
// 文と控えた文字を、書かれたまま残す。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-132 が赤）。
func PlanMarkComment(r *renderer.Renderer, raw []byte, index int, color CommentColor, done bool) (ch Change, changed bool, err error) {
	return nil, false, nil
}
