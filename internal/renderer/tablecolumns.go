package renderer

// このファイルは、見出しと区切りの行の列の数が違うものを、GitHub と同じく表にしない（MD-024, IMP-111。4.276.0。BUG-202）。
//
// GFM は、列の数が合わなければ表と認めない。goldmark は、見出しの足りないセルを空で補ってから数を比べるので、見出しのほうが少ない
// ものも表にする。手元では正しい表に見え、GitHub へ上げて初めて崩れていると分かることになる。

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// tableExtension は、標準の表の拡張（goldmark v1.8.5 の extension.Table）の、段落を表に替える所だけを tableTransformer に置き換えた
// もの。桁揃えは style ではなく align 属性で出す（サニタイズで style を許さずに済む。IMP-116）。
type tableExtension struct{}

// Extend は goldmark に登録する。優先度は標準と同じ。
func (tableExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithParagraphTransformers(util.Prioritized(tableTransformer{}, 200)),
		parser.WithASTTransformers(util.Prioritized(extension.NewTableASTTransformer(), 0)),
	)
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(
		extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)), 500,
	)))
}

// tableTransformer は、列の数が合い、区切りの行が入れ物に届いている段落だけを、標準の変換に渡す。
type tableTransformer struct{}

// Transform は、一番上の区切りの行と、そのすぐ上の行を比べる。**合わなければ、下に合う区切りの行があっても表にしない**（標準のものも
// cmark-gfm も、初めの 1 つだけを見る）。区切りの行が入れ物に届いていないときも、表にしない（lazytable.go。BUG-212）。
func (tableTransformer) Transform(node *ast.Paragraph, reader text.Reader, pc parser.Context) {
	lines, source := node.Lines(), reader.Source()
	for i := 1; i < lines.Len(); i++ {
		line := lines.At(i)
		delimiter := line.Value(source)
		if !tableDelimiter.Match(delimiter) {
			continue
		}
		above := lines.At(i - 1)
		if isLazyLine(node, line, pc) || tableColumns(above.Value(source)) != tableColumns(delimiter) {
			return
		}
		break
	}
	extension.NewTableParagraphTransformer().Transform(node, reader, pc)
}

// tableColumns は、表の 1 行のセルの数を、cmark-gfm と同じに数える。始まりと終わりの `|` は囲いで、`\|` は文字。**空のセルも数える**
// （`| a ||` は 2 つ）。コードの中の `|` も区切りである。
func tableColumns(line []byte) int {
	const space = " \t\v\f\r\n" // U+00A0 は文字
	line = bytes.TrimPrefix(bytes.Trim(line, space), []byte("|"))
	n, last := 0, 0
	for i, c := range line {
		if c == '|' && (i == 0 || line[i-1] != '\\') {
			n, last = n+1, i+1
		}
	}
	if len(bytes.Trim(line[last:], space)) > 0 {
		n++ // 終わりの | が無い行の、最後のセル
	}
	return n
}
