package renderer

import (
	"bytes"
	"io"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、書き手の生 HTML の閉じていない注釈（`<!-- 書きかけ`）を見分け、脚注の一覧を書く前に閉じる
// （MD-050, IMP-111。4.189.0。BUG-132。4.175.0（BUG-107）では、文書の最後の生 HTML だけを閉じていた）。
//
// goldmark は、空行やリスト・引用の終わりで生 HTML のブロックを終えるため、注釈が閉じないまま出力に出る。画面では、次の
// `-->` までがすべて注釈の続きとして消える。

// renderTree は、構文木 doc を描いて w に書く。
//
// **脚注の一覧（goldmark が構文木の最後に置く）は、閉じていない注釈と、開いたままの要素を閉じてから書く。** 続けて書くだけでは、
// 注釈の続きとして消えるか、閉じのタグを注釈に飲まれた引用やリストの中に出る。本文の途中では閉じない（注釈の後ろの本文は、
// 書かれたとおり消える）。
func (r *Renderer) renderTree(w *bytes.Buffer, source []byte, doc ast.Node) error {
	notes := doc.LastChild()
	if notes == nil || notes.Kind() != extast.KindFootnoteList {
		return r.md.Renderer().Render(w, source, doc)
	}
	doc.RemoveChild(doc, notes)
	defer doc.AppendChild(doc, notes)

	if err := r.md.Renderer().Render(w, source, doc); err != nil {
		return err
	}
	// 閉じるかは、本文の終わりが注釈の途中かでは決めない。末尾のコメント（MD-093）が注釈を閉じた文書でも、閉じのタグは
	// 飲まれたままで、コメントの有無で一覧の出る場所が変わる（書く前の確かめが断る。IMP-139）
	if hasUnclosedComment(doc, source) {
		_, _ = w.WriteString(closingTail(w.Bytes()))
	}
	return r.md.Renderer().Render(w, source, notes)
}

// hasUnclosedComment は、doc の下に、閉じていない注釈で終わる生 HTML のブロックがあるかを返す。
func hasUnclosedComment(doc ast.Node, source []byte) (found bool) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.HTMLBlock); ok && entering && opensComment(h, source) {
			found = true
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return found
}

// opensComment は、生 HTML のブロック n が、閉じていない注釈で終わっているかを返す（Locations.OpenComment と renderTree）。
//
// **画面では、そこから後ろの別の注釈の `-->` までが、すべて注釈の続きとして消える**——その注釈を取り除くと、以後の本文が
// 画面から消える。
func opensComment(n *ast.HTMLBlock, body []byte) bool {
	// 描くときと同じく、tagfilter を当てた後で見る（文字にしたタグの後ろの注釈も、注釈として読まれる）
	return unclosedComment(append(filterRawHTML(htmlBlockSource(n, body)), '\n')) != ""
}

// unclosedComment は、raw（改行で終わる）が閉じていない注釈で終わっていれば、それを閉じる文字列を返す。無ければ空。
//
// 注釈かどうかはトークナイザに任せる（属性の値の中の `<!--` は注釈ではない。`<?…`・`<!X…` の形も注釈として読み、`>` で
// 終わる）。**閉じた注釈の後ろには必ず改行の文字のトークンが来る**ので、最後のトークンが注釈なら、閉じていない。
func unclosedComment(raw []byte) string {
	if !bytes.Contains(raw, []byte("<!")) && !bytes.Contains(raw, []byte("<?")) {
		return ""
	}
	closing := ""
	for z := html.NewTokenizer(bytes.NewReader(raw)); ; {
		switch z.Next() {
		case html.ErrorToken:
			return closing
		case html.CommentToken, html.DoctypeToken:
			closing = ">"
			if bytes.HasPrefix(z.Raw(), []byte("<!--")) {
				closing = "-->"
			}
		default:
			closing = ""
		}
	}
}

// closingTail は、本文の HTML body（改行で終わる）の後ろに書く、注釈の閉じと、開いたままの要素の閉じのタグを返す。
//
// 開いたままの要素は、ブラウザと同じ決まりで求める——body の後ろに印の注釈を置いて木に組み、その祖先をたどる（注釈は、表の
// 中でも、いま開いている要素の中にそのまま入る）。木に組めなければ（入れ子が深すぎるなど）、注釈だけを閉じる。
func closingTail(body []byte) string {
	const mark = "mv-end-of-body"
	tail := unclosedComment(body) + "\n"
	nodes, err := html.ParseFragment(
		io.MultiReader(bytes.NewReader(body), strings.NewReader(tail+"<!--"+mark+"-->")),
		&html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return tail
	}
	for n := lastComment(nodes, mark); n != nil && n.Parent != nil; n = n.Parent {
		tail += "</" + n.Parent.Data + ">"
	}
	return tail
}

// lastComment は、nodes の下の、中身が data の注釈のうち、最後のものを返す（書き手が同じ文字を書いていても、印は最後にある）。
func lastComment(nodes []*html.Node, data string) (last *html.Node) {
	for _, root := range nodes {
		if root.Type == html.CommentNode && root.Data == data {
			last = root
		}
		for n := range root.Descendants() {
			if n.Type == html.CommentNode && n.Data == data {
				last = n
			}
		}
	}
	return last
}
