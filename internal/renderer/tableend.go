package renderer

// このファイルは、表のすぐ次の行に書いた、1 以外の番号の項目・中身の無い項目・4 つ以上の字下げの行が、GitHub と同じくそこで表を
// 終えるようにする（MD-024, IMP-111。4.277.0。BUG-203）。
//
// この 3 つは、段落を切れない（CommonMark）。cmark-gfm は区切りの行を読んだ所で段落を表に替えるので、表のすぐ次の行は段落の続きでは
// なく、どれも新しいブロックを始める。goldmark は段落を閉じるときに表に替えるので、それまでは段落の続きとして読み、表の行にする。
// 開いている段落が表になるか（becomesTable。lazytag.go）を見て、そのときだけ、段落が無いものとして読ませる。
//
// `===` と `--` だけの行は逆に、goldmark が Setext の見出しの線と読んで表を閉じ、線だけの段落を残す。GitHub は表の行にする。
//
// 引用や項目の中の表のすぐ次の、`>` や字下げの足りない行も、段落の続きではないので、入れ物の外の段落になる（4.288.0。BUG-213）。

import (
	"reflect"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// rowOutPriority は、rowOutParser の優先度（標準の段落は 1000）。行の頭の文字で選ばれる構文解析器（見出し・項目・タグなど）は、優先度に
// 関わらず、文字を選ばないこれより先に呼ばれる（goldmark v1.8.5 の parser.go）ので、ほかのブロックを始める行を横取りしない。
const rowOutPriority = 950

// endTables は、標準のブロックの構文解析器のうち、表のすぐ次の行で判断が分かれる 3 つを包み、rowOutParser を足して返す。
func endTables(blocks []util.PrioritizedValue) []util.PrioritizedValue {
	list, code, setext := reflect.TypeOf(parser.NewListParser()), reflect.TypeOf(parser.NewCodeBlockParser()), reflect.TypeOf(parser.NewSetextHeadingParser())
	for i, v := range blocks {
		bp, ok := v.Value.(parser.BlockParser)
		if !ok {
			continue
		}
		switch reflect.TypeOf(v.Value) {
		case list:
			blocks[i].Value = tableListParser{BlockParser: bp}
		case code:
			blocks[i].Value = tableCodeParser{BlockParser: bp}
		case setext:
			blocks[i].Value = tableSetextParser{BlockParser: bp}
		}
	}

	return append(blocks, util.Prioritized(rowOutParser{BlockParser: parser.NewParagraphParser()}, rowOutPriority))
}

// inTable は、開いている一番内側のブロックが、表になる段落か。
func inTable(reader text.Reader, pc parser.Context) bool {
	last := pc.LastOpenedBlock().Node
	return last != nil && ast.IsParagraph(last) && becomesTable(last, reader, pc)
}

// tableListParser は、標準のリストの構文解析器を包む。標準の Open が開いているブロックを見るのは、リストの続きか、段落の続きかを
// 決めるためだけである（goldmark v1.8.5 の list.go）。
type tableListParser struct {
	parser.BlockParser
}

// Open は標準の Open を呼ぶ。
func (p tableListParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	if inTable(reader, pc) {
		pc = noOpenedBlock{Context: pc}
	}
	return p.BlockParser.Open(parent, reader, pc)
}

// tableCodeParser は、標準の字下げのコードブロックの構文解析器を包む。
type tableCodeParser struct {
	parser.BlockParser
}

// CanInterruptParagraph は、段落の続きの行でも Open を呼ばせる（切ってよいかは Open が決める）。
func (tableCodeParser) CanInterruptParagraph() bool { return true }

// Open は、表にならない段落の続きなら断り、ほかは標準の Open を呼ぶ。続きの行が入れ物に届いていなければ、ここで控える（lazytable.go）。
func (p tableCodeParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	if last := pc.LastOpenedBlock().Node; last != nil && ast.IsParagraph(last) {
		noteLazyLine(last, parent, reader, pc)
		if !becomesTable(last, reader, pc) {
			return nil, parser.NoChildren
		}
	}
	return p.BlockParser.Open(parent, reader, pc)
}

// tableSetextParser は、標準の Setext の見出しの構文解析器を包む。
type tableSetextParser struct {
	parser.BlockParser
}

// Open は、表のすぐ次の行なら断り、ほかは標準の Open を呼ぶ。`---` の水平線と `-` の項目は、後ろの構文解析器が読む。
func (p tableSetextParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	if inTable(reader, pc) {
		return nil, parser.NoChildren
	}
	return p.BlockParser.Open(parent, reader, pc)
}

// rowOutParser は、入れ物の中の表のすぐ次に来た、その入れ物に届いていない行から、届いた入れ物の中で新しい段落を始める。
// 標準の段落の構文解析器を包み、始めた後の続きと閉じ方は標準のものに任せる。
type rowOutParser struct {
	parser.BlockParser
}

// CanInterruptParagraph は、段落の続きの行でも Open を呼ばせる（切ってよいかは Open が決める）。
func (rowOutParser) CanInterruptParagraph() bool { return true }

// Open は、開いている段落が表になり、行がその段落の入れ物に届いていないときだけ、段落を始める。parent は、行の届いた入れ物。
func (p rowOutParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	if !inTable(reader, pc) || pc.LastOpenedBlock().Node.Parent() == parent {
		return nil, parser.NoChildren
	}
	return p.BlockParser.Open(parent, reader, pc)
}
