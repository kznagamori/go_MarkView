package document

import (
	"errors"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// commentformat.go はコメントの読み取りと書く形を持つ（IMP-139。FR-160, FR-161, MD-093。4.169.0）。
//
// **ファイルにも Wails にも触れない**（読み書きは desktop。IMP-199）。注釈がどこにあれば読むか（一番外側に
// 単独で置かれたもの）は renderer の CommentBlocks が決め、ここでは注釈の中身の形だけを見る。

// AnchorKind は、コメントが何を手掛かりに位置を決めるか（MD-093 の表）。
type AnchorKind string

const (
	AnchorNone AnchorKind = ""     // 行番号だけ（1 つ目の形）
	AnchorText AnchorKind = "text" // 選んだ文字（2 つ目と 3 つ目の形）
	AnchorLine AnchorKind = "line" // 行の頭の文字（4 つ目の形。行全体へのコメント）
)

// Comment はコメント 1 つ。文字はどれもエスケープを解いたもの、改行は LF（IMP-139）。
type Comment struct {
	Line   int // 書いてある行番号（1 起点）
	Kind   AnchorKind
	Before string // AnchorText: 見分けるための前の文字（無ければ空）
	Quote  string // AnchorText: 選んだ文字 / AnchorLine: 行の頭の文字
	After  string // AnchorText: 見分けるための後の文字（無ければ空）
	Text   string // コメントの文
}

// 控える文字の上限（FR-161, MD-093）。符号位置の数で数える。
const (
	MaxQuote   = 200 // 控える文字
	MaxContext = 40  // 前後の文字の、それぞれの上限
)

// コメントの番兵エラー（IMP-139, IMP-021）。
var (
	// ErrNoCommentPlace は、コメントを書くと見え方が変わる文書であることを表す（閉じていないコードブロックで終わる
	// 文書など。FR-161, FR-162。comment-rejected で知らせる。IMP-315）。
	ErrNoCommentPlace = errors.New("comments cannot be added to the end of this document")

	// ErrBadComment は、指示の中身が決まりに合わないことを表す。通知しない（EditSession が ErrStale に写す。IMP-109）。
	ErrBadComment = errors.New("malformed comment request")
)

// ParseComments は、正規化後のテキストと注釈のブロック（renderer の CommentBlocks）から、コメントを読む。
// 形の合わないものは飛ばす（MD-093 の「読み方」の 2。4.170.0）。順はファイルに書かれた順。
// at[i] は、list[i] が blocks.Items の何番目か。**1 つも無くても nil ではなく空スライスを返す**（IMP-302）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-124 が赤）。
func ParseComments(text []byte, blocks renderer.CommentBlocks) (list []Comment, at []int) {
	return nil, nil
}

// Encode は c を MD-093 の形の注釈にする。newline は文の改行に使う改行コード。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-125 が赤）。
func (c Comment) Encode(newline string) string {
	return ""
}
