package renderer

// このファイルは、前のブロックで開いた code と pre が、空行をまたいで後ろのブロックで閉じるとき、その間を求める（IMP-113, MD-060。
// 4.236.0。BUG-166）。求めた範囲は、絵文字のショートコード（shortcode.go。IMP-147）も使う（4.238.0。BUG-168）。
//
// HTML のブロックは空行で終わる。`<div><pre><code>` の中に空行があると、その後ろは Markdown の段落として読まれ、コードの中の `$b$` が
// 数式になっていた。GitHub は、書いたとおりの文字で出す。
//
// **閉じのタグが後ろにあるときだけを数える。** 閉じ忘れた <code> の後ろにある本物の数式まで、文字にしないためである。

import (
	"bytes"
	"slices"
	"sort"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// openCodeKey は、この変換の openCode（[]Span）を parser.Context へ置く鍵。
var openCodeKey = parser.NewContextKey()

// inOpenCode は、本文の位置 at が、ブロックをまたぐ code か pre の中かを返す。まだ求めていなければ、いいえとする。
func inOpenCode(at int, pc parser.Context) bool {
	spans, _ := pc.Get(openCodeKey).([]Span)
	return withinSpans(spans, at)
}

// withinSpans は、位置 at が、openCodeSpans の返した範囲 spans のどれかの中かを返す。
func withinSpans(spans []Span, at int) bool {
	i := sort.Search(len(spans), func(i int) bool { return spans[i].Stop > at })
	return i < len(spans) && spans[i].Start < at
}

// findOpenCode は、文書の最初の $ に当たったときに 1 度だけ、ブロックをまたぐ code と pre の範囲を求めて pc に置く。n は、いま読んで
// いるブロック。goldmark は、すべてのブロックを分け終えてから文の中を読むので、このとき文書の全体のブロックがそろっている。
//
// どれがタグかは、文の中まで読まないと決まらない（コードスパンや注釈の中の `</code>` は、タグではない）。後ろの段落はまだ読んでいない
// ので、数式を守らない構文解析器 plain で、文書をもう一度読む。**開いたまま終わるように見えるブロックが無ければ、読まない**（NFR-010）。
func findOpenCode(n ast.Node, source []byte, plain parser.Parser, pc parser.Context) {
	if _, done := pc.Get(openCodeKey).([]Span); done {
		return
	}
	for n.Parent() != nil {
		n = n.Parent()
	}
	spans := []Span{}
	if mayLeaveCodeOpen(n, source) {
		spans = openCodeSpans(plain.Parse(text.NewReader(source)), source)
	}
	pc.Set(openCodeKey, spans)
}

// mayLeaveCodeOpen は、code か pre を開いたまま終わるように見えるブロックがあるかを返す。タグの形の文字も数えるので、多めに答える。
func mayLeaveCodeOpen(doc ast.Node, source []byte) bool {
	found := false
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, raw := n.(*ast.HTMLBlock); !entering || n.Type() != ast.TypeBlock || n.IsRaw() && !raw {
			return ast.WalkContinue, nil // コードブロックの中は、タグではない
		}
		code, pre := 0, 0
		for i := range n.Lines().Len() {
			line := n.Lines().At(i)
			code, pre = countTags(line.Value(source), "code", code), countTags(line.Value(source), "pre", pre)
		}
		if found = code+pre > 0; found {
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return found
}

// countTags は、開いている name の数 depth に、b の中のタグを数え足して返す。
func countTags(b []byte, name string, depth int) int {
	for i, c := range b {
		switch {
		case c != '<' || tagNameAt(b, i, name) < 0:
		case b[i+1] != '/':
			depth++
		case depth > 0:
			depth--
		}
	}
	return depth
}

// openCodeSpans は、木 doc の、閉じのタグがある code と pre の範囲を、位置の順に、重なりをまとめて返す。閉じのタグは、いちばん近い
// 同じ名前の開きのタグと組にする。HTML のブロックの中のタグの位置は、ブロックの頭とする（知りたいのは、間の段落が中にあるかだけ）。
//
// **表のセルの中のタグは数えない。** ブラウザは、セルの中で閉じ忘れたタグをセルの終わりで閉じる。
func openCodeSpans(doc ast.Node, source []byte) []Span {
	open := map[string][]int{} // 開いているタグの位置
	var spans []Span
	read := func(tt html.TokenType, tok html.Token, at int) {
		if tok.Data != "code" && tok.Data != "pre" {
			return
		}
		switch tags := open[tok.Data]; tt {
		case html.StartTagToken, html.SelfClosingTagToken: // `<code/>` も、ブラウザは開始タグとして読む
			open[tok.Data] = append(tags, at)
		case html.EndTagToken:
			if last := len(tags) - 1; last >= 0 {
				spans = append(spans, Span{Start: tags[last], Stop: at})
				open[tok.Data] = tags[:last]
			}
		}
	}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *extast.TableCell:
			return ast.WalkSkipChildren, nil
		case *ast.RawHTML:
			tt, tok := rawTagToken(v, source)
			read(tt, tok, v.Segments.At(0).Start)
		case *ast.HTMLBlock:
			z := html.NewTokenizer(bytes.NewReader(rawHTMLOf(v, source)))
			for tt := z.Next(); tt != html.ErrorToken; tt = z.Next() {
				read(tt, z.Token(), v.Lines().At(0).Start)
			}
		}
		return ast.WalkContinue, nil
	})

	slices.SortFunc(spans, func(a, b Span) int { return a.Start - b.Start })
	var merged []Span
	for _, s := range spans {
		if last := len(merged) - 1; last >= 0 && s.Start <= merged[last].Stop {
			merged[last].Stop = max(merged[last].Stop, s.Stop)
		} else {
			merged = append(merged, s)
		}
	}
	return merged
}
