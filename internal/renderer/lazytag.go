package renderer

// このファイルは、リストの項目か引用のすぐ次の行に、字下げも `>` も無しでタグだけを書いた行（`- 項目` の次の行の `<br>`）と、表のすぐ
// 次のタグだけの行を、GitHub と同じ所で切る（MD-072, IMP-111。4.249.0。BUG-177。表は 4.268.0。BUG-195）。段落の外の `</style>` などだけの
// 行も、GitHub と同じく生 HTML として始める（4.269.0。BUG-196）。
//
// CommonMark は、タグだけの行（HTML のブロックの 7 つ目の形）は段落を切れない、と決めている。goldmark は、開いたままの段落があれば、
// どこの段落でも切らず、リストや引用の中の段落の続きとして読む。**GitHub（cmark-gfm）は、その行が届いた入れ物だけを見る**——字下げも `>` も
// 無い行は項目や引用に届いていないので、外側の入れ物の中で、段落ではない所にあるとみなし、HTML のブロックを始める。公開ファイルで、
// 外に出るもの 80 か所と中のままのもの 95 か所が、どれもこの決まりのとおりだった。
//
// 表も同じ理由で分かれる。cmark-gfm は、区切りの行（`| --- |`）を読んだ所で段落を表に替えるので、次の行は段落の続きではない。goldmark は、
// 段落を閉じるときに初めて表に替えるので、それまでは段落の続きとして読み、タグだけの行を表の行にする。
//
// `</script>`・`</style>`・`</pre>` だけの行は、CommonMark の決まりの文では 7 つ目の形から除かれていて、goldmark はそのとおりに段落とする。
// cmark-gfm の実装は除いていない。開きのほう（`<style>` など）は 1 つ目の形であり、どちらも同じに読む。

import (
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// lazyTagParser は、標準の HTML のブロックの構文解析器を包む。判断は標準のものに任せ、開いたままの段落が、この行の届いた入れ物 parent の
// 直の子でないときと、表になるときだけ、段落が無いものとして読ませる。段落の外で標準のものが断った行は、rawCloseTag の形なら始める。
type lazyTagParser struct {
	parser.BlockParser
}

// Open は標準の Open を呼ぶ。
func (p lazyTagParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	last := pc.LastOpenedBlock().Node
	inParagraph := last != nil && ast.IsParagraph(last)
	if inParagraph && (last.Parent() != parent || becomesTable(last, reader, pc)) {
		inParagraph, pc = false, noOpenedBlock{Context: pc}
	}
	node, state := p.BlockParser.Open(parent, reader, pc)
	if node != nil || inParagraph {
		return node, state
	}
	line, segment := reader.PeekLine()
	if !rawCloseTag.Match(line) {
		return nil, state
	}
	block := ast.NewHTMLBlock(ast.HTMLBlockType7)
	block.Lines().Append(segment)
	reader.AdvanceToEOL()

	return block, parser.NoChildren
}

// rawCloseTag は、`</script>`・`</style>`・`</pre>` だけの行（cmark-gfm の scanners.re の closetag と html_block_start_7）。
var rawCloseTag = regexp.MustCompile(`(?i)^ {0,3}</(?:script|style|pre)\s*>\s*$`)

// noOpenedBlock は、開いているブロックが無いと答える文脈。標準の Open が LastOpenedBlock を使うのは、段落の続きかを見るためだけである
// （goldmark v1.8.5 の html_block.go）。
type noOpenedBlock struct {
	parser.Context
}

// LastOpenedBlock は、いつも空のブロックを返す。
func (noOpenedBlock) LastOpenedBlock() parser.Block { return parser.Block{} }

// tableSearch は、開いている段落 1 つの中で、表の区切りの行をどこまで探したか。タグだけの行のたびに段落の初めから探すと、そうした行が
// 並ぶ段落で、時間が行の数の 2 乗に伸びる（NFR-011）。
type tableSearch struct {
	paragraph ast.Node
	next      int  // 次に見る行
	found     bool // 区切りの行が見つかったか（それより後ろの行は見ない）
	table     bool // 表になるか
}

var tableSearchKey = parser.NewContextKey()

// tableDelimiter は、goldmark が表の区切りの行と読む行（extension/table.go の parseDelimiter。goldmark v1.8.5）。
var tableDelimiter = regexp.MustCompile(`^ {0,3}\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)

// becomesTable は、開いている段落が、閉じたときに表になるか。goldmark と同じく、一番上の区切りの行と、そのすぐ上の行だけで決める。
func becomesTable(paragraph ast.Node, reader text.Reader, pc parser.Context) bool {
	s, _ := pc.Get(tableSearchKey).(*tableSearch)
	if s == nil || s.paragraph != paragraph {
		s = &tableSearch{paragraph: paragraph, next: 1}
		pc.Set(tableSearchKey, s)
	}
	for lines := paragraph.Lines(); !s.found && s.next < lines.Len(); s.next++ {
		if line := lines.At(s.next); tableDelimiter.Match(line.Value(reader.Source())) {
			s.found, s.table = true, isTable(lines, s.next, reader)
		}
	}
	return s.table
}

// isTable は、段落の行 lines のうち delimiter 行目（区切りの行）までを、goldmark が表にするか。列の数の数え方と、上から取り除くリンクの定義
// （`[文字]: URL`。残りの行だけで決まる）は、goldmark の 2 つの変換にそのまま任せる。
func isTable(lines *text.Segments, delimiter int, reader text.Reader) bool {
	doc, p, pc := ast.NewDocument(), ast.NewParagraph(), parser.NewContext()
	doc.AppendChild(doc, p)
	p.Lines().AppendAll(lines.Sliced(0, delimiter+1))
	parser.LinkReferenceParagraphTransformer.Transform(p, reader, pc)
	if p.Parent() == nil {
		return false
	}
	extension.NewTableParagraphTransformer().Transform(p, reader, pc)

	return doc.LastChild() != ast.Node(p)
}
