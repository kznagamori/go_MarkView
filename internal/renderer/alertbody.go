package renderer

import (
	"bytes"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// 本ファイルは、種別の行を持つ引用に、画面に残る本文があるかを調べる（MD-040, IMP-112 の判定規則 7。BUG-176）。
//
// GitHub は、サニタイズした後の引用の中が種別の行だけなら、通常の引用のまま出す。何も書いていないものだけでなく、注釈や、サニタイズで
// 消えるタグだけのものも同じである。
//
// 種別の行を外した後の段落の頭も、同じ見方で調べる（headOf。BUG-226）。

// hasAlertBody は、種別の行が m の段落 p の残りか、p に続くブロックに、画面に残るものがあるかを返す。
func hasAlertBody(p *ast.Paragraph, m alertMarker, source []byte) bool {
	for n := m.rest; n != nil; n = n.NextSibling() {
		if remains(n, source) {
			return true
		}
	}
	for n := p.NextSibling(); n != nil; n = n.NextSibling() {
		if remains(n, source) {
			return true
		}
	}
	return false
}

// remains は、ノード n が、GitHub の画面に文字か要素を残すかを返す。**文字の無い要素（`<hr>`・空の見出し・画像など）も残る。**
func remains(n ast.Node, source []byte) bool {
	switch v := n.(type) {
	case *ast.Text:
		runes, _ := decodeText(v.Segment.Value(source), 0)
		return v.HardLineBreak() || strings.Trim(string(runes), blankChars) != ""
	case *ast.RawHTML:
		raw := rawHTMLOf(v, source)
		// 段落の途中の `<main>` などは、消えても、段落を 2 つに分ける（後ろに空の段落が残る）
		return alertTagRole(raw) == tagBlock || rawHTMLRemains(raw)
	case *ast.HTMLBlock:
		return rawHTMLRemains(rawHTMLOf(v, source))
	case *ast.LinkReferenceDefinition, *extast.FootnoteList: // 脚注の一覧は、後で文書の終わりへ移る
		return false
	}
	return true
}

// rawHTMLRemains は、生 HTML の綴り raw が、画面に文字か要素を残すかを返す。
func rawHTMLRemains(raw []byte) bool {
	z := html.NewTokenizer(bytes.NewReader(filterRawHTML(raw))) // tagfilter に当たるタグは、文字として残る
	for {
		switch z.Next() {
		case html.ErrorToken:
			return false
		case html.TextToken:
			if strings.Trim(z.Token().Data, blankChars) != "" {
				return true
			}
		case html.EndTagToken: // 相手の無い閉じのタグは消える。`</p>` と `</br>` だけは、開きのタグも補われる（HTML の決まり）
			if tag := z.Token().Data; tag == "p" || tag == "br" {
				return true
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			readImageAlias(&tok)
			if slices.Contains(allowedElements, tok.Data) {
				return true
			}
		}
	}
}

// paragraphHead は、種別の行を外した後の段落が、何から始まるか。
type paragraphHead int

const (
	headContent paragraphHead = iota // 画面に残る文字か要素
	headNone                         // 画面に残るものが無い
	headCloser                       // 段落を終わらせるタグ
)

// headOf は、種別の行を外した後の段落 p の頭を調べる（IMP-112 の判定規則 5。BUG-226）。注釈と、サニタイズで消えるタグは飛ばす。
//
// GitHub は、画面に残るものから種別の段落を見分け、種別しか無ければ `<p>` ごと外す。`[!NOTE]<div>` では、`<div>` が段落を終わらせて
// いるので、種別の段落に残りは無い。
func headOf(p *ast.Paragraph, source []byte) paragraphHead {
	for n := p.FirstChild(); n != nil; n = n.NextSibling() {
		if raw, ok := n.(*ast.RawHTML); ok && alertTagRole(raw.Segments.Value(source)) == tagBlock {
			return headCloser
		}
		if remains(n, source) {
			return headContent
		}
	}
	return headNone
}

// renderParagraph は段落を描画する。**段落を終わらせるタグから始まる Alert の最初の段落（noOpen）だけ、`<p>` を書かない**（BUG-226）。
// ほかは goldmark の既定の描画器と同じ出力にする。
//
// 後ろの `</p>` は書く。開いた段落の無い `</p>` は、ブラウザが空の段落にする（HTML の決まり）。GitHub の木にも、これがある。
func renderParagraph(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</p>\n")
		return ast.WalkContinue, nil
	}
	if a, ok := n.Parent().(*alert); ok && a.noOpen && n.PreviousSibling() == nil {
		if v := lineAttr(n); v != "" { // 種別の次の行から始まるもの。番号は、生 HTML のブロックと同じ目印に付ける（IMP-129）
			_, _ = w.WriteString(lineMarkOpen)
			writeLineAttr(w, v)
			_, _ = w.WriteString(`></span>`)
		}
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString("<p")
	if n.Attributes() != nil {
		gmhtml.RenderAttributes(w, n, gmhtml.ParagraphAttributeFilter)
	}
	_ = w.WriteByte('>')
	return ast.WalkContinue, nil
}
