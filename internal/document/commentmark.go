package document

import (
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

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

// 印の語のうち、CommentColor の値ではないもの。
const (
	markYellow = "yellow" // 読むだけ（手で書いたもの）
	markDone   = "done"
)

// markHead は印の始まり。**行番号のすぐ後ろに、半角空白 1 つを挟んで書いたものだけを印とみなす**（MD-093 の「読み方」の 3）。
const markHead = " ["

// known は、書いてよい色かを返す。**知らない色を書くと、MarkView のコメントとして読めないものになる**（4.187.0）。
func (c CommentColor) known() bool {
	switch c {
	case ColorYellow, ColorRed, ColorBlue, ColorGreen:
		return true
	}
	return false
}

// parseMark は、markHead の後ろから `]` までの印を読み、`]` の後ろを返す（IMP-139）。
//
// **緩く読まない。** 知らない語・空の語・同じ種類の語が 2 つ・中の改行があれば、形の合わない注釈とする。書き手のほかの
// 注釈（`<!-- L3 [TODO]: … -->` など）を、MarkView のコメントとして書き換えないためである。改行を認めないのは、印だけの
// 書き換え（mark）で行数が変わらないようにするため（4.187.0）。
func parseMark(s string) (color CommentColor, done bool, rest string, ok bool) {
	words, rest, closed := strings.Cut(s, "]")
	if !closed || strings.Contains(words, "\n") {
		return ColorYellow, false, "", false
	}
	colored := false
	for word := range strings.SplitSeq(words, ",") {
		word = strings.ToLower(strings.Trim(word, commentSpaces))
		switch {
		case word == markDone && !done:
			done = true
		case colored || word == "":
			return ColorYellow, false, "", false
		case word == markYellow:
			colored = true
		case CommentColor(word).known():
			color, colored = CommentColor(word), true
		default:
			return ColorYellow, false, "", false
		}
	}
	return color, done, rest, true
}

// encodeMark は、行番号のすぐ後ろに書く印を返す。**黄で未完了なら、何も書かない**（色を使わない文書は、4.185.0 までと
// 1 バイトも変わらない。MD-093）。
func encodeMark(color CommentColor, done bool) string {
	words := make([]string, 0, 2)
	if color != ColorYellow {
		words = append(words, string(color))
	}
	if done {
		words = append(words, markDone)
	}
	if len(words) == 0 {
		return ""
	}
	return markHead + strings.Join(words, ", ") + "]"
}

// PlanMarkComment は、index のコメントの色と完了の印だけを書き換える（FR-163）。印が今と同じなら changed は偽。
//
// **注釈を組み立て直さない。** 替えるのは、行番号の数字の直後から、引用か `:` の手前までだけとする——手で書いたコメントの
// 文と控えた文字を、書かれたまま残す。
func PlanMarkComment(r *renderer.Renderer, raw []byte, index int, color CommentColor, done bool) (ch Change, changed bool, err error) {
	d, err := openComments(r, raw)
	if err != nil {
		return nil, false, err
	}
	return d.mark(r, index, color, done)
}

// mark は PlanMarkComment の本体。
func (d *commentDoc) mark(r *renderer.Renderer, index int, color CommentColor, done bool) (Change, bool, error) {
	if index < 0 || index >= len(d.list) || !color.known() {
		return nil, false, ErrBadComment
	}
	if d.list[index].Color == color && d.list[index].Done == done {
		return nil, false, nil
	}

	// 一覧にあるので、形は parseComment が確かめてある: 数字の後ろの markHead は印の始まりであり、`]` がある
	from := d.numberEdit(index, 0).to
	to := from
	if note := string(d.text[from:d.span(index).Stop]); strings.HasPrefix(note, markHead) {
		to += strings.IndexByte(note, ']') + 1
	}
	ch := chain(d.patches([]textEdit{{from: from, to: to, new: []byte(encodeMark(color, done))}}))

	want := slices.Clone(d.list)
	want[index].Color, want[index].Done = color, done
	if err := d.verify(r, ch, want); err != nil {
		return nil, false, err
	}
	return ch, true, nil
}
