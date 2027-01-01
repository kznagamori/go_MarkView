package renderer

// このファイルは、引用やリストの項目の中の見出しの行のすぐ次に、`>` や字下げの足りない区切りの行を書いたものを、GitHub と同じく表に
// しない（MD-024, IMP-111。4.287.0。BUG-212）。
//
//	> | a | b |
//	| --- | --- |
//
// `>` の無い 2 行目は、引用には届いていないが、段落の続きとして引用の中に入る（CommonMark の lazy continuation line）。cmark-gfm は、
// 区切りの行が見出しの行と同じ入れ物に届いているときだけ表にするので、GitHub では 2 行とも文字のまま出る。goldmark は、段落を閉じる
// ときに行の並びだけを見て表に替えるので、届いていたかが分からない。そこで、続きの行を読む所で、届いていない行を控えておく。
//
// **見出しの行は、届いていなくてもよい**（cmark-gfm も、区切りの行だけを見る）。

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// lazyLines は、開いている段落 1 つの、入れ物に届いていない行。
type lazyLines struct {
	paragraph ast.Node
	lines     []text.Segment
}

var lazyLinesKey = parser.NewContextKey()

// noteLazyLine は、これから段落 paragraph の続きになる行が、段落の入れ物に届いていなければ控える。parent は、その行の届いた入れ物。
// 段落の続きの行のたびに呼ぶ（tableCodeParser。CanInterruptParagraph が真で、文字を選ばないので、続きの行では必ず呼ばれる。
// goldmark v1.8.5 の parser.go の openBlocks）。
func noteLazyLine(paragraph, parent ast.Node, reader text.Reader, pc parser.Context) {
	if paragraph.Parent() == parent {
		return
	}
	l, _ := pc.Get(lazyLinesKey).(*lazyLines)
	if l == nil || l.paragraph != paragraph {
		l = &lazyLines{paragraph: paragraph}
		pc.Set(lazyLinesKey, l)
	}
	_, segment := reader.PeekLine()
	l.lines = append(l.lines, segment)
}

// isLazyLine は、段落 paragraph の行 line が、入れ物に届いていない行か。段落の行は前後の空白が除かれうるので、始まりが中にあるかで比べる。
func isLazyLine(paragraph ast.Node, line text.Segment, pc parser.Context) bool {
	l, _ := pc.Get(lazyLinesKey).(*lazyLines)
	if l == nil || l.paragraph != paragraph {
		return false
	}
	for _, s := range l.lines {
		if s.Start <= line.Start && line.Start < s.Stop {
			return true
		}
	}
	return false
}
