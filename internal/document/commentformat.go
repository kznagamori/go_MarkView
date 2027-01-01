package document

import (
	"errors"
	"strconv"
	"strings"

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

	// 色と完了の印（FR-163。4.186.0。commentmark.go）
	Color CommentColor // 色。ゼロ値は黄
	Done  bool         // 完了したか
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

// commentSpaces は、コメントの読み書きで空白とみなす文字（MD-093 の 5 つ）。**unicode.IsSpace・strings.Fields・
// strings.TrimSpace を使わない**——全角の空白と、改行しない空白（NBSP）も空白とみなすため。
const commentSpaces = " \t\n\r\f"

// 注釈の形の、決まった文字（MD-093）。
const (
	commentOpen = "<!--"
	commentEnd  = "-->"
	commentHead = commentOpen + " L"
	lineMark    = "…" // AnchorLine の印（控えた文字の最後に付ける）
)

// ParseComments は、正規化後のテキストと注釈のブロック（renderer の CommentBlocks）から、コメントを読む。
// 形の合わないものは飛ばす（MD-093 の「読み方」の 2。4.170.0）。順はファイルに書かれた順。
// at[i] は、list[i] が blocks.Items の何番目か。**1 つも無くても nil ではなく空スライスを返す**（IMP-302）。
func ParseComments(text []byte, blocks renderer.CommentBlocks) (list []Comment, at []int) {
	list, at = []Comment{}, []int{}
	for i, b := range blocks.Items {
		if c, ok := parseComment(string(text[b.Span.Start:b.Span.Stop])); ok {
			list, at = append(list, c), append(at, i)
		}
	}
	return list, at
}

// parseComment は注釈 1 つ（`<!--` から `-->` まで。前後に空白があってよい）を読む。形が違えば ok は偽。
//
// `<!-- L<数字>（ [<印>]）（ "<引用>"）: <文> -->` を先頭から順に読む。空白は、どこも半角空白 1 つだけを認める（MD-093 の「読み方」の 3）。
func parseComment(s string) (c Comment, ok bool) {
	s, ok = strings.CutPrefix(strings.Trim(s, commentSpaces), commentHead)
	if !ok {
		return Comment{}, false
	}
	if s, ok = strings.CutSuffix(s, " "+commentEnd); !ok {
		return Comment{}, false
	}

	digits := len(s) - len(strings.TrimLeft(s, "0123456789"))
	line, err := strconv.Atoi(s[:digits]) // 空と、int に収まらないものもエラーになる
	if err != nil || line < 1 {
		return Comment{}, false
	}
	c.Line = line

	// 数字より後ろは、引用と文のエスケープ（`&gt;` など）を先に解く。区切りの `"`・`[ ]`・`:` は変わらない
	s = entityUnescaper.Replace(s[digits:])
	if marked, found := strings.CutPrefix(s, markHead); found {
		if c.Color, c.Done, s, ok = parseMark(marked); !ok {
			return Comment{}, false
		}
	}
	if quoted, found := strings.CutPrefix(s, ` "`); found {
		if s, ok = c.parseQuote(quoted); !ok {
			return Comment{}, false
		}
	}
	if c.Text, ok = strings.CutPrefix(s, ": "); !ok || strings.Trim(c.Text, commentSpaces) == "" {
		return Comment{}, false
	}
	return c, true
}

// parseQuote は、開きの `"` の後ろから引用を読み、Kind と控えた文字を c に入れて、閉じの `"` の後ろを返す。
//
// **`\` を 1 文字ずつ読む**（IMP-139）。`"` と `[ ]` が区切りかどうかは、前の `\` の有無で決まる——正規表現 1 本で読むと
// `\\"`（`\` の後ろの閉じの `"`）を取り違える。
func (c *Comment) parseQuote(s string) (rest string, ok bool) {
	var parts [3]strings.Builder // 前・`[ ]` の中・後ろ。`[ ]` が無ければ、すべて 1 つ目
	n := 0
	for i := 0; i < len(s); i++ {
		switch b := s[i]; b {
		case '\\':
			// `\` を付けるのは 4 つの文字だけ。ほかの文字の前の `\` は、手で書かれた素の文字
			if i+1 < len(s) && strings.IndexByte(quoteSpecials, s[i+1]) >= 0 {
				i++
			}
			parts[n].WriteByte(s[i])
		case '[':
			if n != 0 {
				return "", false
			}
			n = 1
		case ']':
			if n != 1 {
				return "", false
			}
			n = 2
		case '"':
			if n == 1 { // `[` が閉じていない
				return "", false
			}
			if n == 2 {
				c.Kind, c.Before, c.Quote, c.After = AnchorText, parts[0].String(), parts[1].String(), parts[2].String()
			} else if head, found := strings.CutSuffix(parts[0].String(), lineMark); found {
				c.Kind, c.Quote = AnchorLine, head
			} else {
				c.Kind, c.Quote = AnchorText, parts[0].String()
			}
			return s[i+1:], c.Quote != ""
		default:
			parts[n].WriteByte(b)
		}
	}
	return "", false // `"` が閉じていない
}

// Encode は c を MD-093 の形の注釈にする。newline は文の改行に使う改行コード。
func (c Comment) Encode(newline string) string {
	quote := ""
	switch c.Kind {
	case AnchorText:
		quote = quoteEscaper.Replace(c.Quote)
		// `…` で終わる選んだ文字は、行全体へのコメント（AnchorLine）と紛れないように `[ ]` で囲む
		if c.Before != "" || c.After != "" || strings.HasSuffix(c.Quote, lineMark) {
			quote = quoteEscaper.Replace(c.Before) + "[" + quote + "]" + quoteEscaper.Replace(c.After)
		}
	case AnchorLine:
		quote = quoteEscaper.Replace(c.Quote) + lineMark
	}
	if quote != "" {
		quote = ` "` + quote + `"`
	}
	body := entityEscaper.Replace(quote + ": " + trimCommentText(c.Text))
	return commentHead + strconv.Itoa(c.Line) + encodeMark(c.Color, c.Done) + strings.ReplaceAll(body, "\n", newline) + " " + commentEnd
}

// quoteSpecials は、控えた文字の中で `\` を付ける文字（MD-093 の「文字の書き方」の 3）。
const quoteSpecials = `\"[]`

var quoteEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `[`, `\[`, `]`, `\]`)

// trimCommentText は、文の改行を LF にそろえ、前後の空白と空行を除く（MD-093 の「文字の書き方」の 5）。
func trimCommentText(s string) string {
	return strings.Trim(normalizeInput(s), commentSpaces)
}

// entityEscaper は、注釈を途中で終わらせる `-->` と `--!>` の `>` を `&gt;` に替える（MD-093 の「文字の書き方」の 4）。元から
// `&gt;`・`&amp;` と書いてある所は、読むときに元へ戻せるように `&` を `&amp;` にする。ほかの `<`・`>`・`&` は変えない。
//
// entityUnescaper はその逆。**自分が書いた形だけを解く**——手で書いた `&lt;` や、`--` の後ろでない `&gt;` は、文字のまま残す
// （IMP-139）。どちらも左から 1 度だけ置き換えるので、二重に解くことは無い。
var (
	entityEscaper = strings.NewReplacer(
		"-->", "--&gt;", "--!>", "--!&gt;", "&gt;", "&amp;gt;", "&amp;", "&amp;amp;")
	entityUnescaper = strings.NewReplacer(
		"--&gt;", "-->", "--!&gt;", "--!>", "&amp;gt;", "&gt;", "&amp;amp;", "&amp;")
)
