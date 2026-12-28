package renderer

import (
	"bytes"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"golang.org/x/net/html"
)

// 本ファイルは、種別の行を持つ引用に、画面に残る本文があるかを調べる（MD-040, IMP-112 の判定規則 7。BUG-176）。
//
// GitHub は、サニタイズした後の引用の中が種別の行だけなら、通常の引用のまま出す。何も書いていないものだけでなく、注釈や、サニタイズで
// 消えるタグだけのものも同じである。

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
			// section と tt は、GitHub の画面に残る（allowedElements には無い。keepsQuote と同じ）
			if slices.Contains(allowedElements, tok.Data) || tok.Data == "section" || tok.Data == "tt" {
				return true
			}
		}
	}
}
