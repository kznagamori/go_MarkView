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
//
// tt の範囲も、同じ木で一緒に求める（4.279.0。BUG-205）。使うのは絵文字だけで、数式は tt の中でも数式にする。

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
)

// openCodeKey は、この変換の openCode を parser.Context へ置く鍵。
var openCodeKey = parser.NewContextKey()

// openCode は、生 HTML の要素の中に入る文字の範囲（位置の順）。
type openCode struct {
	code []Span // code か pre の中
	tt   []Span // tt の中
}

// inOpenCode は、本文の位置 at が、前のブロックから続く code か pre の中かを返す。まだ求めていなければ、いいえとする。
func inOpenCode(at int, pc parser.Context) bool {
	open, _ := pc.Get(openCodeKey).(openCode)
	return inSpans(open.code, at)
}

// inOpenTT は、同じく tt の中かを返す。
func inOpenTT(at int, pc parser.Context) bool {
	open, _ := pc.Get(openCodeKey).(openCode)
	return inSpans(open.tt, at)
}

// inSpans は、位置の順に並んだ重ならない範囲 spans のどれかに、at が入るかを返す。
func inSpans(spans []Span, at int) bool {
	i := sort.Search(len(spans), func(i int) bool { return spans[i].Stop > at })
	return i < len(spans) && spans[i].Start <= at
}

// findOpenCode は、文書の最初の $ かショートコードに当たったときに 1 度だけ、code・pre・tt の範囲を求めて pc に置く。n は、いま読んで
// いるブロック。goldmark は、すべてのブロックを分け終えてから文の中を読むので、このとき文書の全体のブロックがそろっている。
//
// どれがタグかは、文の中まで読まないと決まらない（コードスパンや注釈の中の `</code>` は、タグではない）。数式を読んでいるときは、後ろの
// 段落をまだ読んでいないので、数式を守らない構文解析器 plain で、文書をもう一度読む。**開いたまま終わるように見えるブロックが
// 無ければ、読まない**（NFR-010）。
func findOpenCode(n ast.Node, source []byte, plain parser.Parser, pc parser.Context) {
	if _, done := pc.Get(openCodeKey).(openCode); done {
		return
	}
	for n.Parent() != nil {
		n = n.Parent()
	}
	var open openCode
	if mayLeaveCodeOpen(n, source) {
		open = openCodeSpans(plain.Parse(text.NewReader(source)), source)
	}
	pc.Set(openCodeKey, open)
}

// mayLeaveCodeOpen は、code・pre・tt のどれかを開いたまま終わるように見えるブロックがあるかを返す。タグの形の文字も数えるので、多めに答える。
func mayLeaveCodeOpen(doc ast.Node, source []byte) bool {
	found := false
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, raw := n.(*ast.HTMLBlock); !entering || n.Type() != ast.TypeBlock || n.IsRaw() && !raw {
			return ast.WalkContinue, nil // コードブロックの中は、タグではない
		}
		var depth [3]int
		for i := range n.Lines().Len() {
			line := n.Lines().At(i)
			for k, name := range [...]string{"code", "pre", "tt"} {
				depth[k] = countTags(line.Value(source), name, depth[k])
			}
		}
		if found = depth != [3]int{}; found {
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

// openCodeSpans は、構文木 doc を描いたときに、生 HTML の code か pre の中と、tt の中に入る文字の範囲を返す。木にできなければ
// （入れ子が深すぎる文書など）、1 つも返さない。
func openCodeSpans(doc ast.Node, source []byte) openCode {
	mark := rand.Text() + ":"
	inside := map[int]htmlPlace{} // 目印の位置から、次の目印までの場所
	var places []int
	readPlaces(codeSkeleton(doc, source, mark), func(wbr *html.Node, place htmlPlace) {
		for _, a := range wbr.Attr {
			if v, ok := strings.CutPrefix(a.Val, mark); ok {
				at, _ := strconv.Atoi(v)
				inside[at], places = place, append(places, at)
			}
		}
	})

	slices.Sort(places) // 脚注の中身は、木では最後にある
	var open openCode
	for i, at := range places {
		span := Span{Start: at, Stop: len(source)}
		if i+1 < len(places) {
			span.Stop = places[i+1]
		}
		if inside[at].code {
			open.code = append(open.code, span)
		}
		if inside[at].tt {
			open.tt = append(open.tt, span)
		}
	}
	return open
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
