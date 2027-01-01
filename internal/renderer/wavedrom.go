package renderer

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// needsWaveDromKey は、この変換で WaveDrom のブロックを出力したかを記録する鍵（MD-090, NFR-013）。
var needsWaveDromKey = parser.NewContextKey()

var kindWaveDromBlock = ast.NewNodeKind("WaveDromBlock")

// waveDromBlock は言語指定が wavedrom のフェンス付きコードブロック（IMP-115, MD-088。4.131.0）。
// 出す形・番号の数え方・data-locked・行の包みは、すべて Mermaid（mermaidBlock）と同じ規則である。
type waveDromBlock struct {
	ast.BaseBlock

	source []byte // 図の元テキスト

	// ref は図のブロックの目印の値（`<鍵>:wavedrom:<n>`）。鍵が空なら空で、属性を出さない。
	// 目印の変換（refTransformer）が walkRefs で振る（IMP-120）。
	ref string

	// locked は前置きが行ごとに違う（data-locked。FR-145。IMP-122）。目印の変換が決める。
	locked bool

	// fence は差し替える前のフェンス付きのコードブロック（囲いの位置を引く。IMP-121）。
	fence *ast.FencedCodeBlock
}

func (n *waveDromBlock) Kind() ast.NodeKind { return kindWaveDromBlock }

func (n *waveDromBlock) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Source": string(n.source)}, nil)
}

// waveDromExtension は WaveDrom ブロックの取り出しを登録する（IMP-111, IMP-115）。
type waveDromExtension struct{}

func (waveDromExtension) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(parser.WithASTTransformers(
		// PlantUML（86）の次に置く。互いに別の言語名を見るため結果は変わらない。
		util.Prioritized(waveDromTransformer{}, 87),
	))
	md.Renderer().AddOptions(gmrenderer.WithNodeRenderers(
		util.Prioritized(waveDromRenderer{}, 500),
	))
}

// waveDromTransformer は wavedrom のコードブロックを専用ノードへ差し替える。
//
// **対象は言語指定が wavedrom のものだけ**（大文字と小文字は区別しない。MD-088。利用者の判断）。wavejson などの
// 別名は、ふつうのコードブロックのまま残す。**WaveJSON は解かず、正しいかも見ない**（AR-031）——式を含む原文を
// ここで弾くと、正しい WaveJSON まで拒む。実行しないことは画面の読み方で守る（MD-089）。
type waveDromTransformer struct{}

func (waveDromTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	source := reader.Source()

	// 番号はここでは振らない。目印の変換（refTransformer）が walkRefs で振る（IMP-120）。
	for _, b := range diagramFences(doc, source, diagramWaveDrom) {
		d := &waveDromBlock{
			source: bytes.TrimRight(b.Lines().Value(source), "\n"),
			fence:  b,
		}
		// 元のノードの位置と中身の行を写す（行番号の目印に要る。IMP-111, IMP-129）。
		d.SetPos(b.Pos())
		d.SetLines(b.Lines())
		b.Parent().ReplaceChild(b.Parent(), b, d)
		pc.Set(needsWaveDromKey, true)
	}
}

// waveDromRenderer は WaveDrom ブロックを描画する（IMP-115）。
type waveDromRenderer struct{}

func (waveDromRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(kindWaveDromBlock, renderWaveDrom)
}

func renderWaveDrom(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		block := n.(*waveDromBlock)
		writeDiagramBlock(w, diagramWaveDrom, block.source, block.ref, lineAttr(block), block.locked)
	}

	return ast.WalkContinue, nil
}
