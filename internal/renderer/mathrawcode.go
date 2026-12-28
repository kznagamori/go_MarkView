package renderer

// このファイルは、Markdown の文の中に HTML のタグで書いた <code> と <pre> の中の $ を、数式の区切りにしない（IMP-113, MD-060。
// 4.235.0。BUG-165）。
//
// goldmark にとって <code> はただの生 HTML なので、中の `$a$` は文の中のものと同じに読まれる。GitHub は、バッククォートのコードと同じく
// 書いたとおりの文字で出す。HTML のブロックの中のもの（mathhtml.go）も、4.215.0 からそうしている。
//
// 決まりは 2 つ。どちらも、開きの $ を見つけた時点で決める——閉じの $ から後ろは読まずに済み、開きの $ は文字になって、続きが
// ふつうの Markdown として読まれる。
//
//   - 開きの $ が、code か pre の中にあるもの（inRawCode）
//   - 開きと閉じの $ の間に、code か pre のタグがあるもの（hasCodeTag）。`$ は <code>$$</code> と書く` のような説明の文の $ どうしを、
//     組にしないためである

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// rawCodeKey は、いま読んでいるブロックの rawCode を parser.Context へ置く鍵。
var rawCodeKey = parser.NewContextKey()

// rawCode は、1 つのブロック（段落・見出し・セルなど）の中で、ここまでに開いている生 HTML のタグ。**ブロックごとに数え直す**——閉じ
// 忘れた <code> が、次の段落や隣のセルの数式まで文字にしないためである。
type rawCode struct {
	block ast.Node
	tags  skipTags
}

// rawCodeRecorder は生 HTML の構文解析器を包み、読んだタグを rawCode に数える。判断はすべて包んだものに任せる。
//
// goldmark は行を左から読むので、数式の構文解析器が呼ばれたときには、その前のタグをすべて数え終えている。コードスパンの中・注釈の中・
// エスケープした `<` は、生 HTML のタグとして読まれないので、数えない。
type rawCodeRecorder struct {
	parser.InlineParser
}

// Parse は包んだものの Parse を呼び、生 HTML のタグを返したら数える。
func (p rawCodeRecorder) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	n := p.InlineParser.Parse(parent, block, pc)
	if n == nil {
		return nil
	}
	state, _ := pc.Get(rawCodeKey).(*rawCode)
	if state == nil || state.block != parent {
		state = &rawCode{block: parent}
		pc.Set(rawCodeKey, state)
	}
	z := html.NewTokenizer(bytes.NewReader(rawHTMLOf(n, block.Source())))
	if tt := z.Next(); tt != html.ErrorToken {
		state.tags.read(tt, z.Token())
	}
	return n
}

// inRawCode は、ブロック parent の中のいま読んでいる所が、生 HTML の code か pre の中かを返す。
func inRawCode(parent ast.Node, pc parser.Context) bool {
	state, _ := pc.Get(rawCodeKey).(*rawCode)
	return state != nil && state.block == parent && state.tags.inCode()
}

// hasCodeTag は、b の中に code か pre のタグ（開きか閉じ）があるかを返す。`a <code` のように閉じの `>` の無いものは、タグではなく
// 不等号と文字である。
func hasCodeTag(b []byte) bool {
	b = b[:bytes.LastIndexByte(b, '>')+1]
	for i, c := range b {
		if c == '<' && (tagNameAt(b, i, "code") > 0 || tagNameAt(b, i, "pre") > 0) {
			return true
		}
	}
	return false
}
