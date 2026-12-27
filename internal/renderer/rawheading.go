package renderer

import (
	"bytes"
	"crypto/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、生 HTML で書いた見出し（`<h1 align="center">` など）に、Markdown の見出しと同じ決まりのアンカーを付け、見出しの
// 一覧に入れる（IMP-117。MD-021, FR-040。4.200.0。BUG-139）。
//
// GitHub は、出来上がった HTML の h1〜h6 のすべてに、文書の順に連番を数えながらアンカーを付ける。生 HTML の見出しの範囲と
// 文字は構文木からは分からない（空行をはさむと中は Markdown になり、閉じのタグの数字が違っても閉じる）ので、**生 HTML の
// 見出しがある文書だけ**、サニタイズまで済んだ HTML を木にして、Markdown の見出しと合わせて番号を付け直す。

// headingMarkPrefix は、変換の途中の Markdown の見出しの id に入れる印の頭。後ろに変換ごとの乱数が付く（書き手は書けない）。
const headingMarkPrefix = "heading-mark-"

// hasRawHeadingKey は、構文木の生 HTML に見出しのタグがあったかを parser.Context へ置く鍵。
var hasRawHeadingKey = parser.NewContextKey()

// htmlMarkKey は、HTML のブロックの前後に書く印（IMP-147, IMP-148。無ければ空）を parser.Context へ置く鍵。
var htmlMarkKey = parser.NewContextKey()

// headingMarksKey は、headingMarks を parser.Context へ置く鍵。
var headingMarksKey = parser.NewContextKey()

// rawHeadingTag は、生 HTML の見出しの開きのタグの頭。多めに当たってもよい（木にする手間が増えるだけ）。
var rawHeadingTag = regexp.MustCompile(`(?i)<h[1-6]`)

// headingMarks は、Markdown の見出しに番号を付けるのを、HTML ができた後まで延ばすための控え。
type headingMarks struct {
	mark  string   // 印（headingMarkPrefix + 乱数）
	slugs []string // 見出しの一覧と同じ順の、スラッグの元の文字（headingText の slug）
}

// id は、i 番目の Markdown の見出しに仮に付ける id。
func (m *headingMarks) id(i int) string {
	return DocumentIDPrefix + m.mark + "-" + strconv.Itoa(i)
}

// emoji は、ショートコード `:name:` から替えた絵文字を、名前を控えた形で返す。生 HTML の見出しのアンカーは、絵文字ではなく名前で作る
// （MD-021）。どこに書いても、shown か clean が絵文字だけに戻す。
func (m *headingMarks) emoji(name, emoji string) string {
	return m.mark + ":" + name + ":" + emoji + ":"
}

// shown は、文字 s の中の emoji の形を絵文字に、named は名前に戻す。
func (m *headingMarks) shown(s string) string { return m.replaceEmoji(s, "$2") }
func (m *headingMarks) named(s string) string { return m.replaceEmoji(s, "$1") }

func (m *headingMarks) replaceEmoji(s, to string) string {
	if !strings.Contains(s, m.mark) {
		return s
	}
	return regexp.MustCompile(m.mark+":([^:]*):([^:]*):").ReplaceAllString(s, to)
}

func newHeadingMarks() *headingMarks {
	return &headingMarks{mark: headingMarkPrefix + rand.Text()}
}

// rawHTMLTransformer は構文木に生 HTML（HTMLBlock / RawHTML）と、その中の見出しのタグがあるかを調べ、Context に置く
// （走査を省いてよいかの判断（walksAround）。IMP-116。見出しの番号をいつ付けるかの判断（headingTransformer）。IMP-117）。
// 絵文字のショートコードか、数式の区切りになりうる $ があるブロックには、書き出すときに前後へ書く印を持たせる
// （expandHTMLShortcodes。IMP-147。mathHTML。IMP-148）。
type rawHTMLTransformer struct{}

func (rawHTMLTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	found, heading := false, false
	var mark htmlMark
	source := reader.Source()
	look := func(segments *text.Segments) {
		for i := 0; !heading && i < segments.Len(); i++ {
			s := segments.At(i)
			heading = rawHeadingTag.Match(s.Value(source))
		}
	}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.HTMLBlock:
			found = true
			look(v.Lines())
			if v.HasClosure() {
				heading = heading || rawHeadingTag.Match(v.ClosureLine.Value(source))
			}
			if raw := htmlBlockSource(v, source); hasShortcode(raw) || bytes.Count(raw, []byte("$")) >= 2 {
				if mark == "" {
					mark = newHTMLMark()
				}
				v.SetAttributeString(attrHTMLMark, mark)
			}
		case *ast.RawHTML:
			found = true
			look(v.Segments)
		}
		return ast.WalkContinue, nil
	})
	pc.Set(hasRawHTMLKey, found)
	pc.Set(hasRawHeadingKey, heading)
	pc.Set(htmlMarkKey, mark)
}

// containsRawHeading は、Markdown の見出し h の中に、生 HTML の見出しのタグがあるかを返す。
func containsRawHeading(h ast.Node, source []byte) bool {
	found := false
	_ = ast.Walk(h, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if raw, ok := n.(*ast.RawHTML); ok && entering && rawHeadingTag.Match(raw.Segments.Value(source)) {
			found = true
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return found
}

// headingElement は、本文の HTML の中の見出しの開きのタグ 1 つ。
type headingElement struct {
	span     Span
	level    int
	markdown int    // Markdown の見出しなら一覧の番号、生 HTML なら -1
	authorID string // 書き手の id（接頭辞つき）

	plain, slug string // 見出しの文字とスラッグの元（生 HTML だけ。readHeadings が埋める）
	skip        bool   // アンカーを付けない（Front Matter の本文の中。IMP-125）
}

// numberHeadings は、サニタイズとその後の走査が済んだ body の見出しのすべてに、文書の順でアンカーを付け、一覧を作り直す。
// headings と m は、headingTransformer が構文木から作ったもの。印は 1 つも残さない。
func numberHeadings(body []byte, headings []Heading, m *headingMarks) ([]byte, []Heading) {
	elements, order := scanHeadings(body, m)
	s := newSlugger()
	if order == nil {
		// 木にできない（入れ子が深すぎる文書など）。生 HTML の見出しは文字を読めていないので付かず、Markdown の見出しだけに付く
		for i := range elements {
			order = append(order, i)
		}
	}

	ids := make([]string, len(elements))
	list := []Heading{}
	for _, i := range order {
		e := &elements[i]
		if e.skip {
			continue
		}
		h := Heading{Level: e.level, Text: e.plain}
		slug := e.slug
		if e.markdown >= 0 {
			h, slug = headings[e.markdown], m.slugs[e.markdown]
		}
		if slug = s.Slug(slug); slug != "" {
			ids[i] = DocumentIDPrefix + slug
		}
		h.ID = ids[i]
		if h.ID == "" {
			h.ID = e.authorID // アンカーが無くても、書き手の id で移れる
		}
		// 文字の無い生 HTML の見出し（代替テキストの無い画像だけ・飾りの空の見出し）は、アウトラインに空の行を作るだけなので並べない
		if e.markdown >= 0 || h.Text != "" {
			list = append(list, h)
		}
	}

	var out bytes.Buffer
	out.Grow(len(body) + 64*len(elements))
	done := 0
	for i, e := range elements {
		out.Write(body[done:e.span.Start])
		tag := body[e.span.Start:e.span.Stop]
		if e.markdown >= 0 {
			from := []byte(` id="` + m.id(e.markdown) + `"`)
			var to []byte
			if ids[i] != "" {
				to = []byte(` id="` + ids[i] + `"`) // スラッグに、エスケープの要る文字は無い（MD-021 の 4）
			}
			out.Write(bytes.Replace(tag, from, to, 1))
		} else {
			writeRawHeading(&out, tag, e, ids[i])
		}
		done = e.span.Stop
	}
	out.Write(body[done:])
	return m.clean(out.Bytes()), list
}

// writeRawHeading は、生 HTML の見出しの開きのタグ tag を、id をアンカー id に替えて書く。**書き手の id が違えば、すぐ後ろの空の
// span に移す**——要素の id は 1 つしか持てず、GitHub ではどちらのリンクでも移れる（MD-021, AR-053）。
func writeRawHeading(out *bytes.Buffer, tag []byte, e headingElement, id string) {
	if id == "" || id == e.authorID {
		out.Write(tag)
		return
	}
	z := html.NewTokenizer(bytes.NewReader(tag))
	z.Next()
	tok := z.Token()
	set := false
	for i := range tok.Attr {
		if tok.Attr[i].Key == "id" {
			tok.Attr[i].Val, set = id, true
		}
	}
	if !set {
		tok.Attr = append([]html.Attribute{{Key: "id", Val: id}}, tok.Attr...)
	}
	out.WriteString(tok.String())
	if e.authorID != "" {
		out.WriteString(`<span id="` + html.EscapeString(e.authorID) + `"></span>`)
	}
}

// clean は、見出しのタグの外へ出た印を取り除き、名前を控えた絵文字（emoji）を絵文字だけに戻す。閉じていない引用符の属性（`<p title='`）は、後ろの見出しを HTML ごと値として
// 飲み込む。残すと、描くたびに違う文字が本文に出る。
func (m *headingMarks) clean(body []byte) []byte {
	if !bytes.Contains(body, []byte(m.mark)) {
		return body
	}
	id := DocumentIDPrefix + m.mark + `-[0-9]+`
	body = regexp.MustCompile(` id="`+id+`"|`+id).ReplaceAll(body, nil)
	return []byte(m.shown(string(body)))
}

// headingIndexAttr・headingTextAttr・headingAltAttr は、骨組みの要素に、見出し・文字・画像の番号を控える属性の名前、
// headingSkipAttr は、中の生 HTML の見出しを数えないことを控える属性の名前（骨組みは出力に出ない）。
const (
	headingIndexAttr = "h"
	headingTextAttr  = "t"
	headingAltAttr   = "a"
	headingSkipAttr  = "skip"
)

// scanHeadings は、body の見出しの開きのタグをすべて集め、生 HTML の見出しの文字を読む。order は文書の順（木の順）に並べた番号。
// 木にできなければ nil。
//
// **見出しの範囲は、ブラウザと同じ決まりで木を組んで決める**（wrapRootImages・wrapLargeEmoji と同じ形の骨組み）。
func scanHeadings(body []byte, m *headingMarks) (elements []headingElement, order []int) {
	var skeleton strings.Builder
	var texts, alts []string
	at := 0
	for z := html.NewTokenizer(bytes.NewReader(body)); ; {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		start := at
		at += len(z.Raw())
		switch tt {
		case html.TextToken:
			// どの見出しよりも前の文字は要らない
			if len(elements) > 0 {
				skeleton.WriteString("<wbr " + headingTextAttr + `="` + strconv.Itoa(len(texts)) + `">`)
				texts = append(texts, string(z.Text()))
			}
		case html.StartTagToken, html.SelfClosingTagToken: // `<h1/>` も、ブラウザは開始タグとして読む
			name, more := z.TagName()
			tag, attr := string(name), ""
			switch {
			case isHeadingTag(tag):
				attr = " " + headingIndexAttr + `="` + strconv.Itoa(len(elements)) + `"`
				e := headingElement{span: Span{Start: start, Stop: at}, level: int(tag[1] - '0'), authorID: tagAttr(z, more, "id")}
				if e.markdown = m.index(e.authorID); e.markdown >= 0 {
					e.authorID = "" // 仮の id は書き手のものではない
				}
				elements = append(elements, e)
			case tag == "img" && len(elements) > 0:
				attr = " " + headingAltAttr + `="` + strconv.Itoa(len(alts)) + `"`
				alts = append(alts, tagAttr(z, more, "alt"))
			case tag == "div" && tagAttr(z, more, "class") == "front-matter-body":
				attr = " " + headingSkipAttr
			}
			skeleton.WriteString("<" + tag + attr + ">")
		case html.EndTagToken:
			name, _ := z.TagName()
			skeleton.WriteString("</" + string(name) + ">")
		}
	}

	nodes, err := html.ParseFragment(strings.NewReader(skeleton.String()), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return elements, nil
	}
	r := headingReader{marks: m, elements: elements, texts: texts, alts: alts, order: make([]int, 0, len(elements))}
	for _, n := range nodes {
		r.read(n, nil, false)
	}
	return elements, r.order
}

// index は、id が Markdown の見出しの仮の id なら、一覧の番号を返す。違えば -1。
func (m *headingMarks) index(id string) int {
	rest, ok := strings.CutPrefix(id, DocumentIDPrefix+m.mark+"-")
	if !ok {
		return -1
	}
	i, err := strconv.Atoi(rest)
	if err != nil || i < 0 || i >= len(m.slugs) {
		return -1
	}
	return i
}

// headingReader は、骨組みの木をたどって、見出しの順と、生 HTML の見出しの文字を読む。
type headingReader struct {
	marks       *headingMarks
	elements    []headingElement
	texts, alts []string
	order       []int
}

// openHeading は、いま中にいる見出しの、組み立てている途中の文字。words と all は outlineText に渡すもの。
type openHeading struct {
	words, all, slug strings.Builder
}

// show は、画面に出る文字を足す。
func (o *openHeading) show(text string) {
	o.words.WriteString(text)
	o.all.WriteString(text)
}

// read は n とその中を読む。open は、いま中にいる見出し（無ければ nil）。**見出しの中の見出しの文字は、内側にだけ入れる**
// （両方に入れると、何重にも入れ子にした入力で文字の量が掛け算で増える）。
func (r *headingReader) read(n *html.Node, open *openHeading, skip bool) {
	if n.Type != html.ElementNode {
		return
	}
	heading := -1
	for _, a := range n.Attr {
		i, _ := strconv.Atoi(a.Val)
		switch a.Key {
		case headingSkipAttr:
			skip = true
		case headingTextAttr:
			if open != nil {
				open.show(r.marks.shown(r.texts[i]))
				open.slug.WriteString(r.marks.named(r.texts[i]))
			}
		case headingAltAttr:
			if open != nil {
				open.all.WriteString(r.alts[i]) // スラッグには入れない（MD-021 の 1）
			}
		case headingIndexAttr:
			heading = i
		}
	}
	if n.DataAtom == atom.Br && open != nil {
		open.show(" ")
	}
	if heading >= 0 {
		open = &openHeading{}
		r.order = append(r.order, heading)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		r.read(c, open, skip)
	}
	if heading >= 0 {
		e := &r.elements[heading]
		e.skip = skip && e.markdown < 0
		e.plain, e.slug = outlineText(open.words.String(), open.all.String()), open.slug.String()
	}
}

// collapseSpace は、画面と同じく、続く空白（ASCII のものだけ）を半角空白 1 つに詰め、前後を落とす。
func collapseSpace(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(" \t\n\r\f", r) }), " ")
}

func isHeadingTag(name string) bool {
	return len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6'
}

// tagAttr は、z がいま見ているタグの属性 name の値を返す。無ければ空。
func tagAttr(z *html.Tokenizer, more bool, name string) string {
	for more {
		var key, val []byte
		key, val, more = z.TagAttr()
		if string(key) == name {
			return string(val)
		}
	}
	return ""
}
