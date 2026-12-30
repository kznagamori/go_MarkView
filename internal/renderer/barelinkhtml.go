package renderer

// このファイルは、生 HTML と Front Matter の表の中の裸の URL を自動リンクにする（IMP-138。4.163.0。BUG-093）。
// GitHub が変換した HTML の文字に対して行う 2 段目（barelinkscan.go の htmlLinks）を、同じ所で当てる。

import (
	"bytes"

	"golang.org/x/net/html"
)

// skipTags は、2 段目がリンクにしない要素の中かを数える（GitHub と同じ: a・pre・code・kbd）。**samp は入れない**
// （GitHub はリンクにする）。MarkView が出す数式の器も飛ばす（中は KaTeX が読む原文）。
//
// **tt は、絵文字のショートコードを替えないだけで、中の URL はリンクに、数式は数式にする**（GitHub と同じ。公開ファイルで確かめた。
// 4.279.0。BUG-205）。code と 1 つにまとめない。
type skipTags struct {
	link, math bool // a は入れ子にならない（次の <a> が前のものを閉じる）。数式の器の中にタグは無い
	pre, code  int
	kbd, tt    int
}

func (s *skipTags) skip() bool { return s.link || s.kbd > 0 || s.math || s.inCode() }

// keepsShortcode は、絵文字のショートコードを替えない所（コード・tt・数式の原文）の中かを返す（IMP-147）。
func (s *skipTags) keepsShortcode() bool { return s.math || s.tt > 0 || s.inCode() }

// inCode は、コードの中かを返す。
func (s *skipTags) inCode() bool { return s.pre+s.code > 0 }

// read はタグ 1 つを数える。
func (s *skipTags) read(tt html.TokenType, tok html.Token) {
	if tt != html.StartTagToken && tt != html.SelfClosingTagToken && tt != html.EndTagToken {
		return // 注釈（`<!--code-->`）の中身は、タグの名前ではない
	}
	var depth *int
	switch tok.Data {
	case "a":
		s.link = tt != html.EndTagToken
		return
	case "pre":
		depth = &s.pre
	case "code":
		depth = &s.code
	case "kbd":
		depth = &s.kbd
	case "tt":
		depth = &s.tt
	case "span", "div":
		s.math = false
		for _, a := range tok.Attr {
			s.math = s.math || (a.Key == "class" && (a.Val == "math-inline" || a.Val == "math-block"))
		}
		return
	default:
		return
	}
	if tt != html.EndTagToken {
		*depth++
	} else if *depth > 0 {
		*depth--
	}
}

// linkHTMLText は converted（サニタイズの前の HTML）の文字の中の裸の URL をリンクにする。Markdown の文字の中は
// bareLinkTransformer が済ませており、ここで新しくリンクになるのは、構文木の文字のノードではない所——HTML ブロック・
// 文字で出すタグ（tagfilter。IMP-111）・Front Matter の表——だけである。
//
// **コードの中かは、タグの数で決める**（数式と絵文字は、木を組んで決める。findHTMLTexts）。GitHub は、閉じ忘れた <pre> の後ろの URL を、
// 外の要素を出た後も、文字のまま出していた（公開ファイルで確かめた。BUG-170）。
//
// リンクの無い所は Raw() のバイト列をそのまま書く。**サニタイズの前に行う**（ここで足した a も同じ検査を通す。AR-031）。
func linkHTMLText(converted []byte, key string) []byte {
	return linkHTML(converted, key, false)
}

// linkHTML は linkHTMLText の中身。githubOnly が真なら、既定の表示の終わりを当てず、GitHub の範囲だけをリンクにする
// （TOML の Front Matter の本文。IMP-125, IMP-138。BUG-099）。
func linkHTML(converted []byte, key string, githubOnly bool) []byte {
	if !mayHaveURL(converted) {
		return converted
	}
	var out bytes.Buffer
	out.Grow(len(converted) + 256)
	var tags skipTags
	z := html.NewTokenizer(bytes.NewReader(converted))
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			return out.Bytes()
		case html.TextToken:
			raw := z.Raw()
			if tags.skip() || !mayHaveURL(raw) {
				out.Write(raw)
				continue
			}
			text := []byte(html.UnescapeString(string(raw)))
			hits := htmlLinks(text, 0, false)
			if len(hits) == 0 {
				out.Write(raw)
				continue
			}
			if githubOnly {
				for i := range hits {
					hits[i] = hits[i].githubOnly()
				}
			}
			writeHTMLLinks(&out, text, hits, 0, len(text), key)
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			out.Write(z.Raw())
			tags.read(tt, z.Token())
		default:
			out.Write(z.Raw())
		}
	}
}

// writeHTMLLinks は text[from:to] を、hits をリンクにして書く（barelink.go の build と同じ形。key が空なら目印を付けない）。
func writeHTMLLinks(out *bytes.Buffer, text []byte, hits []linkHit, from, to int, key string) {
	escape := func(b []byte) { out.WriteString(html.EscapeString(string(b))) }
	attr := func(name string, written []byte) {
		if key != "" {
			out.WriteString(` ` + name + `="` + key + `:`)
			escape(written)
			out.WriteByte('"')
		}
	}
	for _, h := range hits {
		escape(text[from:h.start])
		wide := key != "" && h.full > h.stop
		if wide {
			out.WriteString("<span")
			attr(attrDataLinkGitHub, text[h.start:h.full])
			out.WriteByte('>')
		}
		if h.stop > h.start {
			written := text[h.start:h.stop]
			out.WriteString(`<a href="`)
			out.Write(bareLinkHref(h.prefix, written))
			out.WriteByte('"')
			attr(attrDataLink, written)
			out.WriteByte('>')
			escape(written)
			out.WriteString("</a>")
		}
		writeHTMLLinks(out, text, h.inner, h.stop, h.full, key)
		if wide {
			out.WriteString("</span>")
		}
		from = h.full
	}
	escape(text[from:to])
}

// mayHaveURL は b に URL の手がかり（`//` か `www`）があるかを返す（無い文書を読み直さないため）。
func mayHaveURL(b []byte) bool {
	return bytes.Contains(b, []byte("//")) || containsWWW(b)
}

func containsWWW(b []byte) bool {
	for i := 0; i+4 <= len(b); i++ {
		if b[i+3] == '.' && b[i]|0x20 == 'w' && b[i+1]|0x20 == 'w' && b[i+2]|0x20 == 'w' {
			return true
		}
	}
	return false
}
