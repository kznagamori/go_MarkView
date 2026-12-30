package renderer

// このファイルは、リストの項目か引用のすぐ次の行に、字下げも `>` も無しでタグだけを書いた行（`- 項目` の次の行の `<br>`）を、GitHub と
// 同じ所で切る（MD-072, IMP-111。4.249.0。BUG-177）。
//
// CommonMark は、タグだけの行（HTML のブロックの 7 つ目の形）は段落を切れない、と決めている。goldmark は、開いたままの段落があれば、
// どこの段落でも切らず、リストや引用の中の段落の続きとして読む。**GitHub（cmark-gfm）は、その行が届いた入れ物だけを見る**——字下げも `>` も
// 無い行は項目や引用に届いていないので、外側の入れ物の中で、段落ではない所にあるとみなし、HTML のブロックを始める。公開ファイルで、
// 外に出るもの 80 か所と中のままのもの 95 か所が、どれもこの決まりのとおりだった。

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// lazyTagParser は、標準の HTML のブロックの構文解析器を包む。判断は標準のものに任せ、開いたままの段落が、この行の届いた入れ物 parent の
// 直の子でないときだけ、段落が無いものとして読ませる。
type lazyTagParser struct {
	parser.BlockParser
}

// Open は標準の Open を呼ぶ。
func (p lazyTagParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	if last := pc.LastOpenedBlock().Node; last != nil && ast.IsParagraph(last) && last.Parent() != parent {
		pc = noOpenedBlock{Context: pc}
	}

	return p.BlockParser.Open(parent, reader, pc)
}

// noOpenedBlock は、開いているブロックが無いと答える文脈。標準の Open が LastOpenedBlock を使うのは、段落の続きかを見るためだけである
// （goldmark v1.8.5 の html_block.go）。
type noOpenedBlock struct {
	parser.Context
}

// LastOpenedBlock は、いつも空のブロックを返す。
func (noOpenedBlock) LastOpenedBlock() parser.Block { return parser.Block{} }
