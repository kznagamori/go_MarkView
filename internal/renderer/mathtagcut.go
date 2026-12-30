package renderer

// このファイルは、間にタグの切れ目がある $ と $ を、数式の組にしない（IMP-113, MD-060。4.291.0。BUG-216）。
//
// `<tt>$NAME</tt>, <tt>${NAME}</tt>` の 2 つの $ は、別の要素の中にある。goldmark は 1 行の文字として読むので、組にすると
// `NAME</tt>, <tt>` というタグの文字ごと数式になっていた。GitHub は、先にタグを読むので、組にしない。
//
// 組にしないのは、間に次のどちらかがあるもの。
//
//   - 閉じのタグ（開きが間にあるものも。数式の中に書いた `<b>y</b>` は、KaTeX にはタグの文字でしかない）
//   - 間で開いて、閉じの $ の後ろで閉じるタグ
//
// **名前だけ、あるいは `<` だけでは決めない。** `$G/<a>$`・`$s^{<t>}$`・`$a <b > c$` は、書き手が山括弧や不等号のつもりで書いた数式で
// ある。これらには、組になる閉じのタグが無い。

import (
	"bytes"
	"slices"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// tagCutsKey は、いま読んでいるブロックの tagCuts を parser.Context へ置く鍵。
var tagCutsKey = parser.NewContextKey()

// tagCuts は、1 つのブロック（段落・見出し・セルなど）の中の、切れ目になるタグの始まりのソースの位置（小さい順）。
type tagCuts struct {
	block ast.Node
	at    []int
}

// codeSpanParser は、コードスパンの中をタグと読まないために使う、標準の構文解析器。
var codeSpanParser = parser.NewCodeSpanParser()

// hasTagCut は、ソースの from から to までの間に、切れ目になるタグがあるかを返す。line と pos は、block の from より前の位置。
//
// 位置は、ブロックごとに 1 度だけ、初めに訊かれた所から終わりまでを読んで決める。数式は前から順に読むので、手前は要らない。
func hasTagCut(parent ast.Node, block text.Reader, pc parser.Context, line int, pos text.Segment, from, to int) bool {
	if bytes.IndexByte(block.Source()[from:to], '<') < 0 {
		return false
	}
	cuts, _ := pc.Get(tagCutsKey).(*tagCuts)
	if cuts == nil || cuts.block != parent {
		cuts = &tagCuts{block: parent, at: findTagCuts(parent, block, pc, line, pos)}
		pc.Set(tagCutsKey, cuts)
	}
	i, _ := slices.BinarySearch(cuts.at, from)
	return i < len(cuts.at) && cuts.at[i] < to
}

// findTagCuts は、line と pos の位置からブロックの終わりまでの、切れ目になるタグの位置を返す。block の位置は動かさない。
//
// 閉じのタグは、同じ名前の、まだ閉じていない一番近い開きのタグと組にする。何をタグと読むかは、文の中と同じく goldmark の構文解析器に
// 任せる（エスケープした `<`・コードスパンの中・注釈は、タグではない）。
func findTagCuts(parent ast.Node, block text.Reader, pc parser.Context, line int, pos text.Segment) []int {
	at, now := block.Position()
	defer block.SetPosition(at, now)
	block.SetPosition(line, pos)

	var cuts []int
	open := map[string][]int{}
	for {
		b, seg := block.PeekLine()
		if b == nil {
			break
		}
		i := bytes.IndexAny(b, "\\`<")
		if i < 0 {
			block.AdvanceLine()
			continue
		}
		block.Advance(i)
		switch b[i] {
		case '\\':
			block.Advance(min(2, len(b)-i))
		case '`':
			codeSpanParser.Parse(parent, block, pc) // 閉じが無ければ、記号の並びだけ進む
		case '<':
			raw, ok := rawHTMLParser.Parse(parent, block, pc).(*ast.RawHTML)
			if !ok {
				block.Advance(1)
				continue
			}
			start := seg.Start + i
			switch kind, tag := rawTagToken(raw, block.Source()); kind {
			case html.StartTagToken, html.SelfClosingTagToken: // `<b/>` も、ブラウザは開始タグとして読む
				open[tag.Data] = append(open[tag.Data], start)
			case html.EndTagToken:
				cuts = append(cuts, start)
				if s := open[tag.Data]; len(s) > 0 {
					cuts = append(cuts, s[len(s)-1])
					open[tag.Data] = s[:len(s)-1]
				}
			}
		}
	}
	slices.Sort(cuts)
	return cuts
}
