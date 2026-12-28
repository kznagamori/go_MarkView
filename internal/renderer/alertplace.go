package renderer

import (
	"crypto/rand"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、HTML の要素の中に書いた引用を、GitHub が Alert にするかを調べる（MD-040, IMP-112 の判定規則 6。BUG-175）。
//
// 構文木では、`<details>` と `</details>` の間に空行をはさんで書いた引用も、文書の直下にある。GitHub は、サニタイズした後の HTML の、すぐ
// 外の要素で見分ける。

// plainQuotes は、文書の直下の引用 quotes のうち、GitHub が通常の引用のまま出すものを返す。生 HTML が無いか、木にできなければ（入れ子が
// 深すぎる文書など）、1 つも返さない。
//
// 要素の中かは、数式と同じく**ブラウザと同じ決まりで木に組んで**決める（skeletonTree）。閉じ忘れた `<div>` は後ろの引用も包み、閉じ忘れた
// `<p>` は包まない。
func plainQuotes(doc ast.Node, source []byte, quotes []ast.Node) map[ast.Node]bool {
	if len(quotes) == 0 {
		return nil
	}
	key := rand.Text() // 書き手の書いた blockquote と見分ける
	skeleton, raw := blockSkeleton(doc, source, quotes, key)
	if !raw {
		return nil
	}
	root := skeletonTree(skeleton)
	if root == nil {
		return nil
	}

	plain := map[ast.Node]bool{}
	for n := range root.Descendants() {
		if n.DataAtom != atom.Blockquote || !keepsQuote(n) {
			continue
		}
		for _, a := range n.Attr {
			if v, ok := strings.CutPrefix(a.Val, key+":"); ok {
				if i, err := strconv.Atoi(v); err == nil && i < len(quotes) {
					plain[quotes[i]] = true
				}
			}
		}
	}
	return plain
}

// keepsQuote は、引用 n のすぐ外の要素が、GitHub が中の引用を Alert にしない要素かを返す。どの要素かは、公開ファイルで確かめた（MD-040 の表。例の
// 無い要素は false）。
//
// **見るのは、GitHub の画面に残る要素のうち、一番近い 1 つだけである。** `<details>` の中の表のセルに書いた引用は Alert になり、サニタイズで
// 消える要素（`<center>` など）は、無いものとして外側を見る。
func keepsQuote(n *html.Node) bool {
	for p := n.Parent; p != nil && p.Parent != nil; p = p.Parent { // 根（文書の一番外側）は、親を持たない
		switch p.DataAtom {
		case atom.Details, atom.Div, atom.Li, atom.Blockquote, atom.Code, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
			return true
		case atom.Section, atom.Tt: // 画面に残る要素のうち、alignTextElements に無いもの
			return false
		}
		if slices.Contains(alignTextElements, p.Data) { // GitHub の画面にも残る要素
			return false
		}
	}
	return false
}
