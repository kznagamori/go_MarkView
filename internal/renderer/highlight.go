package renderer

import (
	"bufio"
	"bytes"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/kznagamori/go_MarkView/internal/applog"
)

// attrCodeBlock は、すべてのフェンス付きのコードブロックに置くノードの属性（codeAttrTransformer）。
// 出力には書かない（codeBlockWrapper が書くのは data-ref と data-locked と data-line だけ）。
const attrCodeBlock = "markview-code-block"

// codeAttrTransformer は、すべてのフェンス付きのコードブロックにノードの属性を置き、goldmark-highlighting
// に言語指定の後ろの属性（```go {nohl=true}）を読ませない（IMP-114。4.86.0。利用者の判断「常に無視
// する」）。GitHub は言語指定の最初の語だけを使い、後ろは無視する（MD-002）。
//
// goldmark-highlighting は、ノードに属性があればそれを使い、無いときだけ言語指定の後ろの {…} を読む
// （v2 の getAttributes）。v1.1.0 はノードに属性を置かなかったため {nohl=true} でハイライトが消えた。
// v1.2.0 でコードブロックに目印（data-ref）を置いたことで、鍵があるときだけ読まなくなっていた（独立した
// レビューの指摘）。さらに鍵が空のとき（テストだけ）は、言語指定の後ろに書いた data-ref がそのまま出力
// されていた。鍵の有無にかかわらず、ここで必ず属性を置く。
type codeAttrTransformer struct{}

func (codeAttrTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if fc, ok := n.(*ast.FencedCodeBlock); ok && entering {
			fc.SetAttributeString(attrCodeBlock, []byte("1"))
		}
		return ast.WalkContinue, nil
	})
}

// newHighlighting は chroma によるシンタックスハイライトを構成する（IMP-114）。
//
// TODO(T2-8): 登録言語を MD-031 の一覧へ限定するか（AR-033）を決める。
// 配色 CSS の生成（DSP-250）も T2-8 で扱う。
func newHighlighting() goldmark.Extender {
	return highlighting.NewHighlighting(highlightingOptions()...)
}

// highlightingOptions は goldmark-highlighting の設定（IMP-114）。拡張と fencedCodeRenderer が同じものを使う。
func highlightingOptions() []highlighting.Option {
	return []highlighting.Option{
		highlighting.WithFormatOptions(
			// **クラスのみを出力し、インラインスタイルを書かせない。**
			// chroma が style 属性で色を書き込むと、テーマ切り替え（FR-070）の
			// たびに Markdown の再変換が必要になり、「ちらつきなく即座に
			// 切り替える」（UI-105）が満たせなくなる（IMP-114）。
			chromahtml.WithClasses(true),

			// 行番号は出さない（MD-032）。
			chromahtml.WithLineNumbers(false),
		),
		// 文書側が ```go {linenos=table} と書いても行番号を出させない。
		// goldmark-highlighting は info string の属性から行番号を有効に
		// できてしまうが、MD-032 は行番号を出さないことを求めている。
		// CodeBlockOptions は属性由来の設定より後に適用されるため、
		// ここで確実に打ち消せる。
		highlighting.WithCodeBlockOptions(func(highlighting.CodeBlockContext) []chromahtml.Option {
			return []chromahtml.Option{chromahtml.WithLineNumbers(false)}
		}),

		highlighting.WithWrapperRenderer(codeBlockWrapper),
	}
}

// fencedCodeRenderer はフェンス付きのコードブロックを描画する（IMP-114, IMP-115。4.116.0）。
//
// **ハイライトしないブロック（言語指定が無い・chroma の知らない言語・色付けに時間のかかりすぎるもの（slowToHighlight）・
// 色を付けない言語（uncoloredLexers）・色付けの部品が落ちたもの）の各行を、chroma と同じ形で包む**
// （`span.line > span.cl`。中身の空行も 1 行。FR-028）——行番号（IMP-267）が各行の位置を要素から読むため。
// goldmark-highlighting はハイライトしないブロックの行をラッパの 2 回の呼び出しの間にそのまま書き、ラッパからは
// 包めない。そこで、ハイライトするか（言語名を lexers.Get で引けるか。goldmark-highlighting と同じ判定。
// 言語の推測はしない設定）だけを先に見て、**ハイライトするものは goldmark-highlighting の描画にそのまま渡し**、
// しないものはここで書く。ハイライトしていない印（pre に chroma のクラスを付けない）は変えない。
type fencedCodeRenderer struct {
	highlighted gmrenderer.NodeRendererFunc
}

func newFencedCodeRenderer() fencedCodeRenderer {
	replaceEndlessLexers()
	c := &funcCapture{}
	highlighting.NewHTMLRenderer(highlightingOptions()...).RegisterFuncs(c)
	return fencedCodeRenderer{highlighted: c.fenced}
}

func (r fencedCodeRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.render)
}

func (r fencedCodeRenderer) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil // 閉じ側では何も書かない（goldmark-highlighting も同じ）
	}
	n := node.(*ast.FencedCodeBlock)
	lang := n.Language(source)
	if lang != nil && r.highlighted != nil && r.renderHighlighted(w, source, n) {
		return ast.WalkContinue, nil
	}
	ctx := plainCodeBlock{node: n, language: lang}
	codeBlockWrapper(w, ctx, true)
	writeSegmentLines(w, n.Lines(), source)
	codeBlockWrapper(w, ctx, false)
	return ast.WalkContinue, nil
}

// renderHighlighted は、色を付けて書けたか（false なら何も書いていない）を返す。
//
// **色付けの部品のパニックは、ここで recover する**（IMP-022。4.258.0。BUG-186）——1 つのブロックのために、文書の全体を
// 状態画面にしない（FR-111。yang の、注釈の中の `/*` で起きた）。途中まで書いた分が残らないように、別の場所に書いてから写す。
func (r fencedCodeRenderer) renderHighlighted(w util.BufWriter, source []byte, n *ast.FencedCodeBlock) (ok bool) {
	defer func() {
		if v := recover(); v != nil {
			applog.Recovered("renderer.renderHighlighted", v)
			ok = false
		}
	}()
	lexer := lexers.Get(string(n.Language(source)))
	if lexer == nil || uncoloredLexers[lexer.Config().Name] || slowToHighlight(lexer, string(n.Lines().Value(source))) {
		return false
	}
	var b bytes.Buffer
	bw := bufio.NewWriter(&b)
	if _, err := r.highlighted(bw, source, n, true); err != nil || bw.Flush() != nil {
		return false
	}
	_, _ = w.Write(b.Bytes())
	return true
}

// funcCapture は goldmark-highlighting の描画の関数を受け取る（fencedCodeRenderer）。
type funcCapture struct{ fenced gmrenderer.NodeRendererFunc }

func (c *funcCapture) Register(k ast.NodeKind, f gmrenderer.NodeRendererFunc) {
	if k == ast.KindFencedCodeBlock {
		c.fenced = f
	}
}

// plainCodeBlock はハイライトしないブロックを codeBlockWrapper に渡す文脈（goldmark-highlighting と同じ形）。
type plainCodeBlock struct {
	node     ast.Node
	language []byte
}

func (c plainCodeBlock) Language() ([]byte, bool) { return c.language, c.language != nil }
func (plainCodeBlock) Highlighted() bool          { return false }
func (c plainCodeBlock) Attributes() highlighting.ImmutableAttributes {
	if c.node.Attributes() == nil {
		return nil
	}
	return nodeAttributes{c.node}
}

// nodeAttributes はノードの属性を goldmark-highlighting の ImmutableAttributes として渡す。
type nodeAttributes struct{ n ast.Node }

func (a nodeAttributes) Get(name []byte) (interface{}, bool)       { return a.n.Attribute(name) }
func (a nodeAttributes) GetString(name string) (interface{}, bool) { return a.n.AttributeString(name) }
func (a nodeAttributes) All() []ast.Attribute                      { return a.n.Attributes() }

// codeBlockWrapper はフェンス付きコードブロックを共通のラッパで包む（IMP-115）。
//
// フロントエンドはこのラッパを目印に、コピーボタン（FR-060）の対象を見つける。
//
// goldmark-highlighting は、ハイライトした場合は chroma が出す <pre><code> を
// この関数の出力で挟むだけだが、**ハイライトしない場合は pre/code を書かない**。
// 未知の言語（UT-206 ケース 4）と言語指定なし（同 2）はその経路を通るため、
// ここで補う。
func codeBlockWrapper(w util.BufWriter, ctx highlighting.CodeBlockContext, entering bool) {
	if !entering {
		if !ctx.Highlighted() {
			_, _ = w.WriteString("</code></pre>")
		}
		_, _ = w.WriteString("</div>\n")
		return
	}

	_, _ = w.WriteString(`<div class="code-block"`)

	// 言語指定がない場合は data-lang を付けない（UT-206 ケース 2）。
	if lang, ok := ctx.Language(); ok {
		_, _ = w.WriteString(` data-lang="`)
		_, _ = w.Write(util.EscapeHTML(lang))
		_ = w.WriteByte('"')
	}
	// コードブロックの目印（code:<n>）と、前置きが行ごとに違うものの data-locked（IMP-115, IMP-120）。
	// 目印の変換（refTransformer）がノードの属性に置いたものを書く。goldmark-highlighting は、ノードに
	// 属性があればそれを CodeBlockContext.Attributes() として渡す（v2 の getAttributes）。
	if attrs := ctx.Attributes(); attrs != nil {
		// data-line は行番号の目印（中身の 1 行目。IMP-129。4.116.0）。
		for _, name := range []string{attrDataRef, attrDataLocked, attrDataLine} {
			v, ok := attrs.Get([]byte(name))
			if !ok {
				continue
			}
			var b []byte
			switch val := v.(type) {
			case []byte:
				b = val
			case string:
				b = []byte(val)
			default:
				continue
			}
			_, _ = w.WriteString(" " + name + `="`)
			_, _ = w.Write(util.EscapeHTML(b))
			_ = w.WriteByte('"')
		}
	}
	_ = w.WriteByte('>')

	if !ctx.Highlighted() {
		_, _ = w.WriteString("<pre><code>")
	}
}

// codeBlockRenderer はインデント形式のコードブロックを描画する（IMP-115）。
//
// goldmark-highlighting が扱うのはフェンス付きだけであり、インデント形式は
// goldmark の既定の描画器が <pre><code> をそのまま出す。ラッパで包まれないと
// コピーボタンの対象から漏れるため（UT-206 ケース 3）、ここで置き換える。
type codeBlockRenderer struct{}

func (codeBlockRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindCodeBlock, renderIndentedCodeBlock)
}

func renderIndentedCodeBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</code></pre></div>\n")
		return ast.WalkContinue, nil
	}

	// インデント形式には言語指定がないため data-lang は付かない。目印（code:<n>）も付けない（FR-145 の
	// 対象外）。行番号の目印（中身の 1 行目。IMP-129）は付け、各行を包む（IMP-115。4.116.0）。
	_, _ = w.WriteString(`<div class="code-block"`)
	writeLineAttr(w, lineAttr(n))
	_, _ = w.WriteString(`><pre><code>`)
	writeSegmentLines(w, n.Lines(), source)

	return ast.WalkContinue, nil
}
