package renderer

import (
	"strconv"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは、出力 HTML を木として調べる補助である（UT-227〜UT-230。4.118.0）。
//
// 平たい要素の並び（htmlscan_test.go の scanElements）では、入れ子の表（Front Matter の表。UT-228 /
// UT-229）の「どのセルの中の表か」や、コードブロックの器の中の span.line を、親子で見分けられない。
// ここでは html.Parse で木を組み立てて調べる。**html.Parse は表の外に置けない要素を表の前へ移す**
// （foster parenting）ため、生 HTML の表の中の目印（UT-230 のケース 11）は scanElements で見る。

// parseDOM は出力 HTML を木にして返す（html.Parse が補う html / head / body を含む）。
func parseDOM(t *testing.T, s string) *html.Node {
	t.Helper()

	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatalf("出力 HTML を木にできない: %v\n出力: %s", err, s)
	}
	return doc
}

// domAttr は要素 n の属性 name の値と、属性があるかを返す。
func domAttr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

// domHasClass は要素 n の class に語 class があるかを返す。
func domHasClass(n *html.Node, class string) bool {
	v, _ := domAttr(n, "class")
	for _, c := range strings.Fields(v) {
		if c == class {
			return true
		}
	}
	return false
}

// domFind は n の子孫（n を含まない）のうち、match に合う要素を文書の順に返す。
func domFind(n *html.Node, match func(*html.Node) bool) []*html.Node {
	var got []*html.Node
	var walk func(*html.Node)
	walk = func(p *html.Node) {
		for c := p.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && match(c) {
				got = append(got, c)
			}
			walk(c)
		}
	}
	walk(n)
	return got
}

// domByClass は n の子孫のうち、tag（空なら問わない）で class を持つ要素を返す。
func domByClass(n *html.Node, tag, class string) []*html.Node {
	return domFind(n, func(e *html.Node) bool {
		return (tag == "" || e.Data == tag) && domHasClass(e, class)
	})
}

// domByTag は n の子孫のうち、tag の要素を返す。
func domByTag(n *html.Node, tag string) []*html.Node {
	return domFind(n, func(e *html.Node) bool { return e.Data == tag })
}

// domChildren は n の直下の子のうち、tag の要素を返す（入れ子の表の中を数えないため）。
func domChildren(n *html.Node, tag string) []*html.Node {
	var got []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == tag {
			got = append(got, c)
		}
	}
	return got
}

// domText は n の子孫の文字をつないだもの（textContent）を返す。
func domText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(p *html.Node) {
		if p.Type == html.TextNode {
			b.WriteString(p.Data)
		}
		for c := p.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// domInside は n が、match に合う要素の子孫であるかを返す。
func domInside(n *html.Node, match func(*html.Node) bool) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && match(p) {
			return true
		}
	}
	return false
}

// domRender は n を HTML の文字列に戻す（失敗の報告に使う）。
func domRender(n *html.Node) string {
	var b strings.Builder
	_ = html.Render(&b, n)
	return b.String()
}

// lineValue は data-line の値から行を取り出す（`<鍵>:<行>` の行）。鍵が testRefKey でない・
// 形が違うときは 0 を返す（UT-230 の「期待の行は data-line の値の : の後ろ」）。
func lineValue(v string) int {
	rest, ok := strings.CutPrefix(v, testRefKey+":")
	if !ok {
		return 0
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return 0
	}
	return n
}

// elementLine は scanElements の要素の data-line の行と、属性があるかを返す。
func elementLine(e element) (int, bool) {
	v, ok := e.Attr("data-line")
	if !ok {
		return 0, false
	}
	return lineValue(v), true
}

// domLine は木の要素の data-line の行と、属性があるかを返す。
func domLine(n *html.Node) (int, bool) {
	v, ok := domAttr(n, "data-line")
	if !ok {
		return 0, false
	}
	return lineValue(v), true
}
