package renderer

import (
	"bytes"
	"crypto/rand"
	"regexp"
	"strings"
	"sync"

	"github.com/yuin/goldmark-emoji/definition"
	"golang.org/x/net/html"
)

// 本ファイルは、HTML の中に書いた絵文字のショートコード（`<h1>:rocket: Foo</h1>`・`<td>:tada:</td>`）を絵文字に替える（IMP-147。
// MD-051。4.207.0。BUG-146）。
//
// goldmark-emoji が見るのは Markdown の文字だけで、HTML のブロックの中は書かれたとおりに通る。GitHub は変換した後の HTML の
// 文字に対して替えるので、HTML の中でも絵文字になる。**Markdown の文字の扱いは変えない**——替えるのは HTML のブロックから来た
// 文字だけにするため、ブロックの前後に印（変換ごとの乱数のタグ）を書いておき、この走査で取り除く。

// shortcodePattern は `:名前:` の形。GitHub と同じく、ASCII の英数字と `_` `+` `-` だけを名前と読む（知らない名前も含む）。
var shortcodePattern = regexp.MustCompile(`:([a-zA-Z0-9_+-]+):`)

// shortcodes は、名前から絵文字を引く表（Markdown の文字と同じもの）。
var shortcodes = sync.OnceValue(func() definition.Emojis { return definition.Github() })

// asciiSpaces は、続いた文字の頭にあるとき、無いものとして扱う空白（改行しない空白と全角の空白は入れない）。
const asciiSpaces = " \t\n\r\f\v"

// attrHTMLMark は、HTML のブロックの前後に書く印を控える、構文木の属性の名前（出力には出ない）。
const attrHTMLMark = "html-mark"

// htmlMark は、HTML のブロックの前後に書く印（開きと閉じのタグ）の名前。許可リストに無い名前なので、もし残ってもサニタイズが落とす。
type htmlMark string

func newHTMLMark() htmlMark { return htmlMark("mv-html-" + rand.Text()) }

func (m htmlMark) open() []byte    { return []byte("<" + string(m) + ">") }
func (m htmlMark) closing() []byte { return []byte("</" + string(m) + ">") }

// shortcodeEmoji は、名前 name の絵文字を返す。
func shortcodeEmoji(name string) (string, bool) {
	e, ok := shortcodes().Get(name)
	if !ok || !e.IsUnicode() {
		return "", false
	}
	return string(e.Unicode), true
}

// hasShortcode は、b に知っている名前のショートコードがあるかを返す。多めに当たってもよい（1 回走査する手間が増えるだけ）。
func hasShortcode(b []byte) bool {
	if len(b) >= 0 {
		return false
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

// expandShortcodes は、1 つの続いた文字 text の中のショートコードを write の返す文字に替える。替えるものが無ければ偽。
//
// **替えるかどうかは、最初の `:名前:`（知らない名前も含む）の前だけで決まる**: 何も無いか、空白だけか、半角空白で終わるなら、text の
// 中のすべてを替える（2 つ目から後ろは前を見ない）。そうでなければ 1 つも替えない。奇妙だが、GitHub の公開ファイル 216 件の
// 2,199 か所のすべてがこのとおりだった（IMP-147）。
func expandShortcodes(text string, write func(name, emoji string) string) (string, bool) {
	m := shortcodePattern.FindStringSubmatchIndex(text)
	if m == nil {
		return text, false
	}
	if before := text[:m[0]]; strings.Trim(before, asciiSpaces) != "" && !strings.HasSuffix(before, " ") {
		return text, false
	}
	var out strings.Builder
	done, at := 0, 0
	for m != nil {
		start, stop := at+m[0], at+m[1]
		if emoji, ok := shortcodeEmoji(text[at+m[2] : at+m[3]]); ok {
			out.WriteString(text[done:start])
			out.WriteString(write(text[at+m[2]:at+m[3]], emoji))
			done, at = stop, stop
		} else {
			at = stop - 1
		}
		m = shortcodePattern.FindStringSubmatchIndex(text[at:])
	}
	if done == 0 {
		return text, false
	}
	out.WriteString(text[done:])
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
