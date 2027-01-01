package renderer

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、数式と絵文字がどの要素の中にあるかを調べる（IMP-146〜IMP-148）。GitHub が数式にするかと、独立した行に描くかは、変換した後の
// HTML の、外側の要素で決まる。Alert にするか（IMP-112。alertplace.go）も、同じ骨組みと木で調べる。

// htmlPlace は、続いた文字がどの要素の中にあるか。
type htmlPlace struct {
	searched bool // GitHub が数式を探す要素の中か
	kept     bool // GitHub が文字のまま出す要素（斜体・太字・リンク）の中か
	code     bool // code か pre の中か（見出しに入ると、外側を忘れる）
	tt       bool // tt の中か（同じ。中の絵文字だけを替えない。4.279.0。BUG-205）
	nested   bool // すぐ外の、GitHub が数式を探す要素の外側にも、そのような要素があるか

	// 次の 5 つは、すぐ外のブロックの要素（span などの、行の中の要素は飛ばす）について
	block       bool // 中に、独立した行を置けるか
	paragraph   bool // p か
	first, last bool // 前・後ろに、同じ行の文字や要素が無いか（要素の端か、改行・ブロックの要素の隣）
	whole       bool // 中身のすべてか
}

// readPlaces は、骨組み skeleton を**ブラウザと同じ決まりで木に組み**（wrapRootImages・scanHeadings と同じ形）、中の wbr ごとに、その場所を
// visit に渡す。開いたタグを数えると、閉じ忘れた `<p>` や `<td>` の後ろで取り違える。木にできなければ（入れ子が深すぎる文書など）、1 度も
// 呼ばない。
func readPlaces(skeleton *bytes.Buffer, visit func(wbr *html.Node, place htmlPlace)) {
	root := skeletonTree(skeleton)
	if root == nil {
		return
	}
	var read func(n *html.Node, outer htmlPlace)
	read = func(n *html.Node, outer htmlPlace) {
		if n.Type != html.ElementNode {
			return
		}
		if n.DataAtom == atom.Wbr {
			visit(n, outer.beside(n))
			return
		}
		inner := outer.enter(n)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			read(c, inner)
		}
	}
	read(root, htmlPlace{})
}

// skeletonTree は、骨組みをブラウザと同じ決まりで組んだ木の根（文書の一番外側を表す div）を返す。木にできなければ nil。
func skeletonTree(skeleton *bytes.Buffer) *html.Node {
	nodes, err := html.ParseFragment(skeleton, &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	for _, n := range nodes { // ばらばらに返るので、前後をたどれるように並べ直す
		root.AppendChild(n)
	}
	return root
}

// enter は、要素 n の中の場所を返す。
//
// GitHub が数式を探すのは、下に挙げた要素の中（いくつ外でもよい）だけで、`div`・`blockquote`・`dl` の中と一番外側では探さない。
// どれも公開ファイルで確かめた（MD-060 の表）。
func (p htmlPlace) enter(n *html.Node) htmlPlace {
	switch n.DataAtom {
	case atom.Code, atom.Pre:
		p.code = true
	case atom.Tt:
		p.tt = true
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6: // GitHub は、見出しの中を、外側の要素に関わらず数式と絵文字にする
		p.code, p.tt = false, false
	}
	switch n.DataAtom {
	case atom.P, atom.Li, atom.Details:
		p.searched, p.nested, p.block = true, p.searched, true
	case atom.Td, atom.Th, atom.Summary, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		p.searched, p.nested, p.block = true, p.searched, false // 独立した行を置く場所ではない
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

// keptTags は、1 つの段落・見出し・セルなどの中で開いている、生 HTML の em・b・a（GitHub が、中の数式を文字のまま出す要素。BUG-164）。
//
// ブラウザは、行の中で開いたこれらの要素を、間でほかの要素が閉じても、同じ名前の閉じのタグまで開いたままにする。そのため、入れ子が
// 食い違っていても、名前ごとに数えれば足りる（ブロックをまたぐときは、木を組まないと決まらない。readPlaces）。**閉じ忘れたものは、その
// ブロックの終わりまでとする**——後ろの段落まで続くかは、確かめていない。
type keptTags struct {
	em, b int
	a     bool
}

// open は、どれかが開いているかを返す。
func (k keptTags) open() bool { return k.em > 0 || k.b > 0 || k.a }

// read は、生 HTML の 1 つのタグ raw を読む。
func (k *keptTags) read(raw []byte) {
	step := 1
	z := html.NewTokenizer(bytes.NewReader(raw))
	switch z.Next() {
	case html.StartTagToken, html.SelfClosingTagToken: // `<b/>` も、ブラウザは開始タグとして読む
	case html.EndTagToken:
		step = -1
	default:
		return // 注釈など
	}
	switch tok := z.Token(); tok.DataAtom {
	case atom.Em:
		k.em = max(0, k.em+step)
	case atom.B:
		k.b = max(0, k.b+step)
	case atom.A:
		k.a = step > 0 && isGitHubLink(tok) // 開いている a は、次の a の前で閉じる
	}
}

// nestedMaths は、段落の全体が $$…$$ のもの paragraphs（*mathBlock と段落のノード）のうち、外側にリストの項目・折りたたみ・表のセルなどが
// あるものを返す。**GitHub は、それらを独立した行に描かない**（MD-060。4.220.0。BUG-159）。
//
// 外側の要素は、生 HTML から来ることも（`<details>` の後に空行を置いて書いたもの）、生 HTML で閉じられることもある。生 HTML のある文書では、
// mathHTML と同じく木を組んで決める。生 HTML が無いか、木にできなければ、構文木の外側だけで決める。
func nestedMaths(doc ast.Node, source []byte, paragraphs []ast.Node, key string) map[ast.Node]bool {
	nested := map[ast.Node]bool{}
	if len(paragraphs) == 0 {
		return nested
	}
	for _, n := range paragraphs {
		nested[n] = insideItem(n)
	}
	skeleton, raw := blockSkeleton(doc, source, paragraphs, key)
	if !raw {
		return nested
	}
	readPlaces(skeleton, func(wbr *html.Node, place htmlPlace) {
		for _, a := range wbr.Attr { // 鍵を付けるのは、書き手の書いた wbr と見分けるため
			if v, ok := strings.CutPrefix(a.Val, key+":"); ok {
				if i, err := strconv.Atoi(v); err == nil && i < len(paragraphs) {
					nested[paragraphs[i]] = place.nested
				}
			}
		}
	})
	return nested
}

// insideItem は、n の外側に、Markdown で書いたリストの項目か脚注があるかを返す。
func insideItem(n ast.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.ListItem, *extast.Footnote:
			return true
		}
	}
	return false
}

// blockSkeleton は、文書を描いた HTML と**同じ並びのタグ**を書き出す。marked のうち、引用は blockquote のタグに鍵と番号を付け、段落の所には、
// 鍵と番号を持つ wbr を置く。Alert は、鍵を名前にしたタグで書く。raw は、生 HTML があったか。
//
// 文字（どれも x にする）と改行も、描いた HTML と同じ所に書く。閉じ忘れた `<b>` や `<a>` は、次の文字の前で開き直され、その中に続きが入る。
func blockSkeleton(doc ast.Node, source []byte, marked []ast.Node, key string) (skeleton *bytes.Buffer, raw bool) {
	index := make(map[ast.Node]int, len(marked))
	for i, n := range marked {
		index[n] = i
	}
	skeleton = &bytes.Buffer{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		open, end := skeletonTags(n)
		b := rawHTMLOf(n, source)
		i, wanted := index[n]
		if wanted && n.Kind() == ast.KindBlockquote { // 中の生 HTML も、続きに効く（閉じ忘れた `<b>` など）ので、飛ばさない
			open, wanted = "<blockquote "+htmlRunAttr+`="`+key+":"+strconv.Itoa(i)+`">`+"\n", false
		}
		if wanted && n.Kind() == kindAlert { // 引用と箱の、どちらのタグにもできるように書く（alertbox.go）
			open, end, wanted = "<"+key+">\n<p>x</p>\n", "</"+key+">\n", false
		}
		_, notes := n.(*extast.FootnoteList)
		switch { // 中を飛ばしたノードも、出るときに 1 度呼ばれる
		case notes && n.NextSibling() != nil: // 組み立ての途中の脚注は、書いた所にある。描くときは文書の終わりへ移る
		case b != nil && entering:
			raw = true
			skeleton.Write(filterRawHTML(b)) // 書き出すとき（renderRawHTML・htmlBlockRenderer）と同じ
		case wanted && entering:
			skeleton.WriteString("<p><wbr " + htmlRunAttr + `="` + key + ":" + strconv.Itoa(i) + `">x</p>` + "\n")
		case b != nil, wanted:
		case entering:
			skeleton.WriteString(open)
			return ast.WalkContinue, nil
		default:
			skeleton.WriteString(end)
		}
		return ast.WalkSkipChildren, nil
	})
	return skeleton, raw
}

// rawHTMLOf は、生 HTML のノードの、書かれたとおりの綴りを返す。ほかのノードなら nil。
func rawHTMLOf(n ast.Node, source []byte) []byte {
	var b []byte
	switch v := n.(type) {
	case *ast.RawHTML:
		for i := range v.Segments.Len() {
			s := v.Segments.At(i)
			b = append(b, s.Value(source)...)
		}
	case *ast.HTMLBlock:
		b = append(b, v.Lines().Value(source)...)
		if v.HasClosure() {
			b = append(b, v.ClosureLine.Value(source)...)
		}
	}
	return b
}

// skeletonTags は、構文木のノード n を描いたときに、前と後ろに書くものを返す。
func skeletonTags(n ast.Node) (open, end string) {
	switch v := n.(type) {
	case *ast.Document, *ast.TextBlock:
		return "", ""
	case *ast.Paragraph:
		return "<p>", "</p>\n"
	case *ast.Heading:
		return "<h1>", "</h1>\n" // 段の数は、置かれ方に関わらない
	case *ast.Blockquote:
		return "<blockquote>\n", "</blockquote>\n"
	case *alert:
		return "<blockquote>\n<p>x</p>\n", "</blockquote>\n" // 箱の終わりは、引用のタグで決まる（alertbox.go）
	case *ast.List:
		if v.IsOrdered() {
			return "<ol>\n", "</ol>\n"
		}
		return "<ul>\n", "</ul>\n"
	case *extast.FootnoteList:
		return "<div>\n<hr>\n<ol>\n", "</ol>\n</div>\n"
	case *ast.ListItem, *extast.Footnote:
		return "<li>", "</li>\n"
	case *extast.Table:
		return "<table>\n", "</table>\n"
	case *extast.TableHeader:
		return "<thead>\n<tr>\n", "</tr>\n</thead>\n"
	case *extast.TableRow:
		return "<tr>\n", "</tr>\n"
	case *extast.TableCell:
		if n.Parent().Kind() == extast.KindTableHeader {
			return "<th>", "</th>\n"
		}
		return "<td>", "</td>\n"
	case *ast.Link, *bareLink: // 生 HTML の閉じ忘れた `<a>` を、ここで閉じる
		return `<a href="x">`, "</a>"
	case *ast.AutoLink, *extast.FootnoteLink:
		return `<a href="x">x`, "</a>"
	}
	if n.Type() == ast.TypeBlock {
		return "<div>x", "</div>\n" // コード・図・` ```math `・水平線
	}
	if n.HasChildren() {
		return "", "" // 斜体など。タグを書いても、段落や引用の外側は変わらない
	}
	return "x", ""
}
