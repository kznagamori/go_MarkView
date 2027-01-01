package renderer

// このファイルは、文の途中に書いた、閉じの無い注釈などの始まり（`a <!-- b`）を、段落ごとに 1 度しか探さないようにする（IMP-111。
// 4.263.0。BUG-191）。
//
// goldmark は、注釈・処理命令・CDATA・宣言の始まりのたびに、段落の終わりまで閉じを探す。閉じが無ければ何も読めないので、始まりを
// 含む行が並ぶと、時間が行の数の 2 乗に伸びる。

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// unclosedParser は標準の生 HTML の構文解析器を包み、閉じが無いと分かった種類の始まりを、同じ段落の後ろでは探さずに文字のままに
// する。ある所から後ろに閉じが無ければ、それより後ろの、同じ種類の始まりにも閉じは無い。読んだ結果は変わらない。
type unclosedParser struct {
	parser.InlineParser
}

// rawHTMLParser は、標準の生 HTML の構文解析器。構文解析器の一覧（newParser）と、数式の後ろの先読み（tailWithoutTags）が使う。
var rawHTMLParser = unclosedParser{InlineParser: parser.NewRawHTMLParser()}

// unclosedStarts は、ブロック（段落・見出し・セル）の中の、閉じが無いと分かった始まりのソースの位置。種類（unclosedKind）ごとに、一番
// 手前のものを持つ（無ければ -1）。
//
// 位置を持つのは、数式の後ろを先に読むから。`$$x$$ <!-- a --> <!-- b` では、2 つ目に閉じが無いと分かった後で、1 つ目を読む。
type unclosedStarts struct {
	block ast.Node
	at    [4]int
}

var unclosedStartsKey = parser.NewContextKey()

// Parse は、閉じが無いと分かっている始まりでは nil を返す（goldmark は `<` を文字とする）。ほかは標準のものに任せる。
func (p unclosedParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, pos := block.PeekLine()
	kind := unclosedKind(line)
	if kind < 0 {
		return p.InlineParser.Parse(parent, block, pc)
	}

	starts, _ := pc.Get(unclosedStartsKey).(*unclosedStarts)
	if starts == nil || starts.block != parent {
		starts = &unclosedStarts{block: parent, at: [4]int{-1, -1, -1, -1}}
		pc.Set(unclosedStartsKey, starts)
	}
	first := &starts.at[kind]
	if *first >= 0 && pos.Start >= *first {
		return nil
	}
	n := p.InlineParser.Parse(parent, block, pc)
	if n == nil {
		*first = pos.Start
	}

	return n
}

// unclosedKind は、line が始まりなら、閉じの種類の番号（注釈・処理命令・CDATA・宣言）を返す。どれでもなければ -1。見分け方は
// goldmark と同じで、`<!-` や `<!b` は始まりではない。
func unclosedKind(line []byte) int {
	switch {
	case bytes.HasPrefix(line, []byte("<!--")):
		return 0
	case bytes.HasPrefix(line, []byte("<?")):
		return 1
	case bytes.HasPrefix(line, []byte("<![CDATA[")):
		return 2
	case len(line) > 2 && line[0] == '<' && line[1] == '!' && isUpper(line[2]):
		return 3
	}
	return -1
}
