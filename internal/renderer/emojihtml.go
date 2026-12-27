package renderer

import (
	"bytes"
	"crypto/rand"
	"strings"

	"golang.org/x/net/html"
)

// 本ファイルは、HTML の中に書いた絵文字のショートコード（`<h1>:rocket: Foo</h1>`・`<td>:tada:</td>`）を絵文字に替える（IMP-147。
// MD-051。4.207.0。BUG-146）。
//
// Markdown の文字は構文木の上で替える（shortcode.go）が、HTML のブロックの中は構文木に文字のノードが無い。GitHub は変換した後の
// HTML の文字に対して替えるので、HTML の中でも絵文字になる。**ここで見るのは HTML のブロックから来た文字だけにする**——Markdown の
// 文字は決め終えており、見出しの名前と見える文字の位置（IMP-117, IMP-123）も、その木から作ってある。ブロックの前後に印（変換ごとの
// 乱数のタグ）を書いておき、この走査で取り除く。

// attrHTMLMark は、HTML のブロックの前後に書く印を控える、構文木の属性の名前（出力には出ない）。
const attrHTMLMark = "html-mark"

// htmlMark は、HTML のブロックの前後に書く印（開きと閉じのタグ）の名前。許可リストに無い名前なので、もし残ってもサニタイズが落とす。
type htmlMark string

func newHTMLMark() htmlMark { return htmlMark("mv-html-" + rand.Text()) }

func (m htmlMark) open() []byte    { return []byte("<" + string(m) + ">") }
func (m htmlMark) closing() []byte { return []byte("</" + string(m) + ">") }

// hasShortcode は、b に知っている名前のショートコードがあるかを返す。多めに当たってもよい（1 回走査する手間が増えるだけ）。
func hasShortcode(b []byte) bool {
	if bytes.IndexByte(b, '&') >= 0 {
		b = []byte(html.UnescapeString(string(b))) // コロンを文字参照で書いたもの（`&#58;tada:`）
	}
	for {
		m := shortcodePattern.FindSubmatchIndex(b)
		if m == nil {
			return false
		}
		if _, ok := shortcodeEmoji(string(b[m[2]:m[3]])); ok {
			return true
		}
		b = b[m[1]-1:] // 閉じのコロンは、次の名前の開きになりうる
	}
}

// expandShortcodes は、1 つの続いた文字 text の中のショートコードを write の返す文字に替える（決まりは findShortcodes）。替えるものが
// 無ければ偽。
func expandShortcodes(text string, write func(name, emoji string) string) (string, bool) {
	hits := findShortcodes(text)
	if len(hits) == 0 {
		return text, false
	}
	var out strings.Builder
	from := 0
	for _, h := range hits {
		out.WriteString(text[from:h.start])
		out.WriteString(write(h.name, h.emoji))
		from = h.stop
	}
	out.WriteString(text[from:])
	return out.String(), true
}

// expandHTMLShortcodes は converted（サニタイズの前の HTML）の、印 mark で囲んだ所——HTML のブロック——の文字の中のショートコードを
// 絵文字に替え、印を取り除く。pre・code・数式の器の中は替えない。替えない所は、元のバイト列をそのまま書く。
//
// **裸の URL をリンクにした後に行う**（IMP-138）——リンクの文字は別の続いた文字になり、中の `:tada:` を替えない。headings が nil で
// なければ（生 HTML の見出しがある）、アンカーを名前で作れるように、名前も控える（headingMarks.emoji。IMP-117）。
func expandHTMLShortcodes(converted []byte, mark htmlMark, headings *headingMarks) []byte {
	if mark == "" {
		return converted
	}
	open, closing := mark.open(), mark.closing()
	write := func(_, emoji string) string { return emoji }
	if headings != nil {
		write = headings.emoji
	}

	var out bytes.Buffer
	out.Grow(len(converted))
	var tags skipTags
	inside := false
	for z := html.NewTokenizer(bytes.NewReader(converted)); ; {
		tt := z.Next()
		raw := z.Raw()
		switch {
		case tt == html.TextToken && inside && !tags.verbatim():
			if text, ok := expandShortcodes(html.UnescapeString(string(raw)), write); ok {
				out.WriteString(html.EscapeString(text))
				continue
			}
		case bytes.Equal(raw, open):
			inside = true
		case bytes.Equal(raw, closing):
			inside = false
		}
		out.Write(raw)
		switch tt {
		case html.ErrorToken:
			// 閉じていない引用符や注釈が飲み込んだものも含めて、印をすべて取り除く
			return bytes.ReplaceAll(bytes.ReplaceAll(out.Bytes(), open, nil), closing, nil)
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			tags.read(tt, z.Token())
		}
	}
}
