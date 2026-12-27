package renderer

// このファイルは、文の途中に書いた宣言（`<!DOCTYPE html>`）を、GitHub と同じ決まりで読む（IMP-111, MD-072。4.218.0。BUG-157）。
//
// CommonMark の宣言は 0.30 で「`<!` の後ろが英字 1 字」に変わったが、GitHub（cmark-gfm）は前の版の決まりのままで、大文字の名前の
// 後ろに空白を求める。`<!DOCTYPE>` のように空白の無いものは、ただの文字として画面に出る。goldmark は `<!` の後ろが大文字なら `>` まで
// を宣言と読むため、`<!DOCTYPE> は HTML のタグではない` のような説明の文から、宣言の文字だけが消えていた。
//
// **行の頭から始まる宣言（HTML のブロック）には関わらない。** そちらは GitHub も空白を見ず、どれも画面に出さない。

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// declarationParser は標準の生 HTML の構文解析器を包み、宣言の形をしていて名前の後ろに空白の無いものだけを、文字のままにする。
// ほかの判断（開きと閉じのタグ・注釈・処理命令・CDATA）は、すべて標準のものに任せる。
type declarationParser struct {
	parser.InlineParser
}

// Parse は、空白の続かない宣言では nil を返す（goldmark は `<` を文字とし、続きをふつうの Markdown として読む）。
func (p declarationParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	if line, _ := block.PeekLine(); isBareDeclaration(line) {
		return nil
	}
	return p.InlineParser.Parse(parent, block, pc)
}

// isBareDeclaration は、line が `<!` と大文字の名前で始まり、その後ろに空白が続かないかを返す。空白は CommonMark の 6 つ
// （半角空白・タブ・改行・復帰・垂直タブ・改ページ）で、全角の空白は数えない。
func isBareDeclaration(line []byte) bool {
	if len(line) < 3 || line[0] != '<' || line[1] != '!' || !isUpper(line[2]) {
		return false
	}
	i := 3
	for i < len(line) && isUpper(line[i]) {
		i++
	}
	if i == len(line) {
		return true // 段落の終わり。`>` が無いので、どちらに読んでも文字になる
	}
	switch line[i] {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return false
	}
	return true
}

// isUpper は、c が ASCII の大文字かを返す。
func isUpper(c byte) bool { return 'A' <= c && c <= 'Z' }
