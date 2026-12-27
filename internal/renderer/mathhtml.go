package renderer

import (
	"bufio"
	"bytes"
	"net/url"
	"slices"
	"strconv"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、HTML のブロックの中に書いた数式（`<td>$x$</td>`・`<p align="center">$$…$$</p>`）を数式の要素に替える（IMP-148。
// MD-060。4.214.0。BUG-153）。
//
// HTML のブロックの中には、構文木に文字のノードが無い。GitHub は変換した後の HTML の文字から数式を探すので、HTML の中でも数式に
// なる。**どこからどこまでが数式かは、Markdown の文と同じ構文解析器に決めさせる**（mathInlineParser）。ここで決めるのは、文字の
// 切れ目と、独立した行に描くかと、GitHub が文字のまま出すか（IMP-146）だけである。

// htmlMathRun は、数式を探す文字 1 続き（タグと注釈で切れる）。
type htmlMathRun struct {
	span  Span // converted の中の区間
	place htmlPlace
}

// htmlPlace は、続いた文字がどの要素の中にあるか。
type htmlPlace struct {
	searched bool // GitHub が数式を探す要素の中か
	kept     bool // GitHub が文字のまま出す要素（斜体・太字・リンク）の中か
	details  bool // 折りたたみの中か

	// 次の 5 つは、すぐ外のブロックの要素（span などの、行の中の要素は飛ばす）について
	block       bool // 中に、独立した行を置けるか
	paragraph   bool // p か
	first, last bool // 前・後ろに、同じ行の文字や要素が無いか（要素の端か、改行・ブロックの要素の隣）
	whole       bool // 中身のすべてか
}

// mathHTML は converted（サニタイズの前の HTML）の、印 mark で囲んだ所——HTML のブロック（IMP-147）——の文字の中の数式を、数式の
// 要素に替える。替えたかも返す（MD-061）。印は残す（expandHTMLShortcodes が取り除く）。替えない所は、元のバイト列をそのまま書く。
//
// key が空なら、GitHub の出し方の目印を付けない（IMP-120）。
func mathHTML(converted []byte, mark htmlMark, key string) ([]byte, bool) {
	if mark == "" {
		return converted, false
	}
	runs := findHTMLMathRuns(converted, mark)
	var out bytes.Buffer
	w := bufio.NewWriter(&out)
	done := 0
	for _, r := range runs {
		raw := converted[r.span.Start:r.span.Stop]
		for _, m := range r.place.findMath(raw) {
			from, to := m.outer()
			tex := []byte(html.UnescapeString(string(m.tex(raw))))
			if key != "" {
				r.place.markGitHub(m, raw, tex, key)
			}
			_, _ = w.Write(converted[done : r.span.Start+from])
			writeMathInline(w, m, tex)
			done = r.span.Start + to
		}
	}
	if done == 0 {
		return converted, false
	}
	_, _ = w.Write(converted[done:])
	_ = w.Flush() // bytes.Buffer への書き込みは失敗しない
	return out.Bytes(), true
}

// htmlRunAttr・htmlKeptAttr は、骨組みの要素に、文字の番号と、GitHub が文字のまま出すリンクであることを控える属性の名前（骨組みは
// 出力に出ない）。
const (
	htmlRunAttr  = "t"
	htmlKeptAttr = "k"
)

// findHTMLMathRuns は、HTML のブロック（印 mark で囲んだ所。mark が空なら converted の全体）の文字のうち、$ が 2 つ以上あるものを集め、
// どの要素の中にあるかを調べる。
//
// **要素の中かは、ブラウザと同じ決まりで木を組んで決める**（wrapRootImages・scanHeadings と同じ形の骨組み）。外の要素が、前のブロックや
// Markdown の書き方から来ることもあるので、骨組みは文書の全体で作る。木にできなければ（入れ子が深すぎる文書など）、どれも替えない。
func findHTMLMathRuns(converted []byte, mark htmlMark) []htmlMathRun {
	open, closing := mark.open(), mark.closing()
	var runs []htmlMathRun
	var skeleton bytes.Buffer
	var tags skipTags
	inside, program := false, false
	at := 0
	for z := html.NewTokenizer(bytes.NewReader(converted)); ; {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		raw := z.Raw()
		start := at
		at += len(raw)
		if mark != "" && (bytes.Equal(raw, open) || bytes.Equal(raw, closing)) {
			inside, program = bytes.Equal(raw, open), false
			continue // 印は、木に無い
		}
		switch tt {
		case html.TextToken:
			code := inProgram(raw, &program)
			if inside && !code && !tags.verbatim() && bytes.Count(raw, []byte("$")) >= 2 {
				skeleton.WriteString("<wbr " + htmlRunAttr + `="` + strconv.Itoa(len(runs)) + `">`)
				runs = append(runs, htmlMathRun{span: Span{Start: start, Stop: at}})
			} else if len(bytes.TrimSpace(raw)) > 0 {
				skeleton.WriteString("<wbr>")
			}
		case html.StartTagToken, html.SelfClosingTagToken: // `<div/>` も、ブラウザは開始タグとして読む
			tok := z.Token()
			tags.read(tt, tok)
			skeleton.WriteString("<" + tok.Data)
			if tok.DataAtom == atom.A && isGitHubLink(tok) {
				skeleton.WriteString(" " + htmlKeptAttr)
			}
			skeleton.WriteByte('>')
		case html.EndTagToken:
			tok := z.Token()
			tags.read(tt, tok)
			skeleton.WriteString("</" + tok.Data + ">")
		}
	}
	if len(runs) == 0 {
		return nil
	}

	nodes, err := html.ParseFragment(&skeleton, &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	found := make([]bool, len(runs))
	var read func(n *html.Node, outer htmlPlace)
	read = func(n *html.Node, outer htmlPlace) {
		if n.Type != html.ElementNode {
			return
		}
		if n.DataAtom == atom.Wbr {
			if i, ok := htmlRunIndex(n); ok {
				runs[i].place, found[i] = outer.beside(n), true
			}
			return
		}
		inner := outer.enter(n)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			read(c, inner)
		}
	}
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	for _, n := range nodes { // ばらばらに返るので、前後をたどれるように並べ直す
		root.AppendChild(n)
	}
	read(root, htmlPlace{})
	return keepFound(runs, found)
}

// keepFound は、木の中にあった文字だけを残す。
func keepFound(runs []htmlMathRun, found []bool) []htmlMathRun {
	i := -1
	return slices.DeleteFunc(runs, func(htmlMathRun) bool { i++; return !found[i] })
}

// htmlRunIndex は、骨組みの wbr が控える文字の番号を返す。
func htmlRunIndex(n *html.Node) (int, bool) {
	for _, a := range n.Attr {
		if a.Key == htmlRunAttr {
			i, err := strconv.Atoi(a.Val)
			return i, err == nil
		}
	}
	return 0, false
}

// enter は、要素 n の中の場所を返す。
//
// GitHub が数式を探すのは、下に挙げた要素の中（いくつ外でもよい）だけで、`div`・`blockquote`・`dl` の中と一番外側では探さない。
// どれも公開ファイルで確かめた（MD-060 の表）。
func (p htmlPlace) enter(n *html.Node) htmlPlace {
	switch n.DataAtom {
	case atom.P, atom.Li:
		p.searched, p.block = true, true
	case atom.Details:
		p.searched, p.block, p.details = true, true, true
	case atom.Td, atom.Th, atom.Summary, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		p.searched, p.block = true, false // 独立した行を置く場所ではない
	case atom.Em, atom.B:
		p.kept = true
		return p.beside(n)
	case atom.A:
		p.kept = p.kept || len(n.Attr) > 0
		return p.beside(n)
	default:
		if !isHTMLBlock(n.DataAtom) {
			return p.beside(n)
		}
		p.block = true
	}
	p.paragraph = n.DataAtom == atom.P
	p.first, p.last, p.whole = true, true, true
	return p
}

// beside は、要素の中の文字か、行の中の要素 n の場所を返す。
func (p htmlPlace) beside(n *html.Node) htmlPlace {
	if prev := n.PrevSibling; prev != nil {
		p.first, p.whole = prev.DataAtom == atom.Br || isHTMLBlock(prev.DataAtom), false
	}
	if next := n.NextSibling; next != nil {
		p.last, p.whole = next.DataAtom == atom.Br || isHTMLBlock(next.DataAtom), false
	}
	return p
}

// isHTMLBlock は、前後で行が変わる要素かを返す。
func isHTMLBlock(a atom.Atom) bool {
	switch a {
	case atom.P, atom.Div, atom.Ul, atom.Ol, atom.Li, atom.Dl, atom.Dt, atom.Dd, atom.Table, atom.Pre, atom.Blockquote, atom.Details,
		atom.Summary, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Hr, atom.Center, atom.Figure, atom.Figcaption,
		atom.Section, atom.Article:
		return true
	}
	return false
}

// isGitHubLink は、a が GitHub でもリンクか目印として残るかを返す。行き先を落とされたもの（`javascript:` など）は、GitHub では a ごと
// 無くなり、中が数式になる。
func isGitHubLink(tok html.Token) bool {
	for _, a := range tok.Attr {
		switch a.Key {
		case "name":
			return true
		case "href":
			u, err := url.Parse(a.Val)
			return err == nil && slices.Contains([]string{"", "http", "https", "mailto"}, u.Scheme)
		}
	}
	return false
}

// programTags は、tagfilter（IMP-111）が文字にしたタグのうち、中が文ではないもの。
var programTags = [][2][]byte{
	{[]byte("&lt;script"), []byte("&lt;/script")},
	{[]byte("&lt;style"), []byte("&lt;/style")},
}

// inProgram は、文字 raw が、文字で出している `<script>`・`<style>` の中にかかるかを返し、後ろも中かを program に残す。中の `$` は、数式の
// 区切りではない。
func inProgram(raw []byte, program *bool) bool {
	in := *program
	if bytes.Contains(raw, []byte("&lt;")) {
		lower := bytes.ToLower(raw)
		for _, t := range programTags {
			opened, closed := bytes.LastIndex(lower, t[0]), bytes.LastIndex(lower, t[1])
			if opened >= 0 {
				in = true
			}
			if opened != closed { // どちらも無ければ -1 で同じ
				*program = opened > closed
			}
		}
	}
	return in
}

// findMath は、続いた文字 raw（文字参照を解く前）の中の数式を、順に返す。
//
// 段落か見出し（独立した行を置けない所）を組み立て、行ごとに前の字下げを落としてから、Markdown の文と同じ構文解析器に渡す。文字参照で
// 書いた $（`&#36;`）は、書き手が文字と決めた $ なので、解く前の文字で読む。
func (p htmlPlace) findMath(raw []byte) []*mathInline {
	parent := ast.Node(ast.NewHeading(1))
	if p.block {
		parent = ast.NewParagraph()
	}
	parent.SetLines(htmlTextLines(raw))
	if parent.Lines().Len() == 0 {
		return nil
	}
	all := p.block && p.whole && isAllDouble(parent, raw)

	var found []*mathInline
	pc := parser.NewContext()
	for block := text.NewBlockReader(raw, parent.Lines()); ; {
		line, _ := block.PeekLine()
		if line == nil {
			return found
		}
		i := bytes.IndexByte(line, '$')
		if i < 0 {
			block.AdvanceLine()
			continue
		}
		block.Advance(i)
		if endsWithBreak(line[:i]) { // エスケープした $
			block.Advance(1)
			continue
		}
		at, pos := block.Position()
		n := mathInlineParser{}.Parse(parent, block, pc)
		if n == nil {
			block.SetPosition(at, pos)
			block.Advance(1)
			continue
		}
		if m, ok := n.(*mathInline); ok && p.setDisplay(m, raw, all) {
			found = append(found, m)
		}
	}
}

// setDisplay は、$$…$$ を独立した行に描くかを決め直す（MD-060。読んだ構文解析器は、まわりの要素を知らない）。数式にしないものなら
// 偽を返す。all は、要素の中身が $$ で始まって $$ で終わるか。
func (p htmlPlace) setDisplay(m *mathInline, raw []byte, all bool) bool {
	if m.mark != 2 {
		return true
	}
	if all {
		m.display = mathOwnLine
		if p.paragraph && !p.details && !p.kept { // GitHub も独立した行に描く
			m.display = mathOwnLineAll
		}
		return true
	}
	from, to := m.outer()
	blank := func(b []byte) bool { return len(bytes.TrimSpace(b)) == 0 }
	if m.display == mathOwnLine && (!p.first && blank(raw[:from]) || !p.last && blank(raw[to:])) {
		m.display = mathInText // 同じ行に、ほかの要素がある
		return !util.IsSpace(raw[from+2])
	}
	return true
}

// markGitHub は、GitHub が文字のまま出す数式と、書いたとおりには渡さない数式に、目印を付ける（IMP-146）。Markdown の文と違い、
// 先に Markdown として読まれないので、変わるのは独立した行の、行の終わりの `\\` だけである（` ```math ` と同じ）。
func (p htmlPlace) markGitHub(m *mathInline, raw, tex []byte, key string) {
	if m.display == mathOwnLineAll {
		markGitHubTeX(m, key, addBreaks(tex), tex)
	} else if p.isGitHubText(m, raw) {
		from, to := m.outer()
		shown := html.UnescapeString(string(bytes.ReplaceAll(raw[from:to], []byte("\n"), []byte(" "))))
		m.SetAttributeString(attrDataMathGitHub, []byte(key+":"+shown))
	}
}

// isGitHubText は、文の中の数式を、GitHub が文字のまま出すかを返す。文字の決まりは Markdown の文と同じ（isGitHubText。mathgithub.go）。
func (p htmlPlace) isGitHubText(m *mathInline, raw []byte) bool {
	if p.kept || !p.searched {
		return true
	}
	if m.code {
		return false
	}
	from, to := m.outer()
	if from > 0 && bytes.IndexByte([]byte(" \t\n("), raw[from-1]) < 0 {
		return true
	}
	if m.mark == 2 {
		if util.IsSpace(raw[from+2]) || bytes.IndexByte(raw[from+2:to-2], '$') >= 0 {
			return true
		}
	} else if to < len(raw) && util.IsPunct(raw[to]) && raw[to] == raw[to-2] {
		return true
	}
	return bytes.Contains(raw[from:to], []byte(`\begin{`))
}

// htmlTextLines は、続いた文字 raw を行に分ける。goldmark の段落と同じく、行の頭の空白と、最後の行の終わりの空白を落とす。
func htmlTextLines(raw []byte) *text.Segments {
	const blank = " \t\r\n"
	lines := text.NewSegments()
	stop := len(bytes.TrimRight(raw, blank))
	for at := 0; at < stop; {
		next := stop
		if i := bytes.IndexByte(raw[at:stop], '\n'); i >= 0 {
			next = at + i + 1
		}
		if start := next - len(bytes.TrimLeft(raw[at:next], blank)); start < next {
			lines.Append(text.NewSegment(start, next))
		}
		at = next
	}
	return lines
}
