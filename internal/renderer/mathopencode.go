package renderer

// このファイルは、前のブロックで開いた code と pre が、後ろのブロックのどこまで続くかを求める（IMP-113, MD-060。4.236.0。BUG-166）。
// 求めた範囲は、数式と、絵文字のショートコード（shortcode.go。IMP-147。4.238.0。BUG-168）が使う。
//
// HTML のブロックは空行で終わる。`<div><pre><code>` の中に空行があると、その後ろは Markdown の段落として読まれ、コードの中の `$b$` が
// 数式になっていた。GitHub は、書いたとおりの文字で出す。
//
// **どこまで続くかは、ブラウザと同じ決まりで木を組んで決める**（4.239.0。BUG-169）。閉じ忘れた <code> は、段落や div を出ても、文書の
// 終わりまで続く（表のセルの中で開いたものだけは、セルの終わりまで）。閉じ忘れた <pre> は、外の要素（項目・引用・div など）の終わりで
// 閉じる。タグを数えるだけでは、これを見分けられない。GitHub も木のとおりに決めている。ただし**見出しの中は、外の code と pre に
// 関わらず、数式と絵文字にする**（どちらも公開ファイルで確かめた）。

import (
	"bytes"
	"crypto/rand"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// openCodeKey は、この変換の openCode（[]Span）を parser.Context へ置く鍵。
var openCodeKey = parser.NewContextKey()

// inOpenCode は、本文の位置 at が、前のブロックから続く code か pre の中かを返す。まだ求めていなければ、いいえとする。
func inOpenCode(at int, pc parser.Context) bool {
	spans, _ := pc.Get(openCodeKey).([]Span)
	i := sort.Search(len(spans), func(i int) bool { return spans[i].Stop > at })
	return i < len(spans) && spans[i].Start <= at
}

// findOpenCode は、文書の最初の $ かショートコードに当たったときに 1 度だけ、code と pre の範囲を求めて pc に置く。n は、いま読んで
// いるブロック。goldmark は、すべてのブロックを分け終えてから文の中を読むので、このとき文書の全体のブロックがそろっている。
//
// どれがタグかは、文の中まで読まないと決まらない（コードスパンや注釈の中の `</code>` は、タグではない）。数式を読んでいるときは、後ろの
// 段落をまだ読んでいないので、数式を守らない構文解析器 plain で、文書をもう一度読む。**開いたまま終わるように見えるブロックが
// 無ければ、読まない**（NFR-010）。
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

// openCodeSpans は、構文木 doc を描いたときに、生 HTML の code か pre の中に入る文字の範囲を、位置の順に返す。木にできなければ（入れ子が
// 深すぎる文書など）、1 つも返さない。
func openCodeSpans(doc ast.Node, source []byte) []Span {
	mark := rand.Text() + ":"
	nodes, err := html.ParseFragment(codeSkeleton(doc, source, mark), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}

	inCode := map[int]bool{} // 目印の位置から、次の目印までが、中か
	var places []int
	var read func(n *html.Node, in bool)
	read = func(n *html.Node, in bool) {
		switch n.DataAtom {
		case atom.Code, atom.Pre:
			in = true
		case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6: // GitHub は、見出しの中を、外側の要素に関わらず数式と絵文字にする
			in = false
		case atom.Wbr:
			for _, a := range n.Attr {
				if v, ok := strings.CutPrefix(a.Val, mark); ok {
					at, _ := strconv.Atoi(v)
					inCode[at], places = in, append(places, at)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			read(c, in)
		}
	}
	for _, n := range nodes {
		read(n, false)
	}

	slices.Sort(places) // 脚注の中身は、木では最後にある
	var spans []Span
	for i, at := range places {
		if !inCode[at] {
			continue
		}
		stop := len(source)
		if i+1 < len(places) {
			stop = places[i+1]
		}
		spans = append(spans, Span{Start: at, Stop: stop})
	}
	return spans
}

// codeSkeleton は、文書を描いた HTML と同じ並びのタグを書き出す（blockSkeleton と同じ形）。文字の始まりうる所——段落・見出し・項目・
// セルの頭と、文の中のタグのすぐ後ろ——に、mark とソースの位置を持つ wbr を置く。wbr は文字と同じく、閉じ忘れた code の中に入る。
func codeSkeleton(doc ast.Node, source []byte, mark string) *bytes.Buffer {
	var skeleton bytes.Buffer
	place := func(at int) {
		skeleton.WriteString("<wbr " + htmlRunAttr + `="` + mark + strconv.Itoa(at) + `">`)
	}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		open, end := skeletonTags(n)
		raw := rawHTMLOf(n, source)
		switch {
		case raw != nil && entering:
			skeleton.Write(filterRawHTML(raw)) // 書き出すとき（renderRawHTML・htmlBlockRenderer）と同じ
			if v, ok := n.(*ast.RawHTML); ok {
				place(v.Segments.At(v.Segments.Len() - 1).Stop)
			}
		case raw != nil:
		case entering:
			skeleton.WriteString(open)
			switch n.(type) {
			case *ast.Paragraph, *ast.TextBlock, *ast.Heading, *extast.TableCell:
				if n.Lines().Len() > 0 {
					place(n.Lines().At(0).Start)
				}
			}
		default:
			skeleton.WriteString(end)
		}
		return ast.WalkContinue, nil
	})
	return &skeleton
}
