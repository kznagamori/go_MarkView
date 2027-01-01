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

// needsKaTeXKey は、この変換で数式を 1 つ以上出力したかを記録する鍵（IMP-113）。
//
// KaTeX はフロントエンドで実行する（AR-031）。Go 側の役割は数式を他の
// Markdown 記法から守り、フロントが識別できる形で出すことに限る。
// このフラグが false の文書では KaTeX を読み込まない（MD-061, NFR-013）。
var needsKaTeXKey = parser.NewContextKey()

var (
	kindMathInline = ast.NewNodeKind("MathInline")
	kindMathBlock  = ast.NewNodeKind("MathBlock")
)

// mathInline は $...$ と $`...`$、文の途中の $$...$$ の数式（IMP-113）。
type mathInline struct {
	ast.BaseInline

	mark    int            // 前後の区切りの $ の数（1 か 2）
	segment text.Segment   // 区切りにはさまれた範囲。途中に引用の記号などが入ることがあるので、中身には使わない
	parts   []text.Segment // 中身（行ごと）。$`...`$ では、バッククォートの中（4.205.0。BUG-144）
	code    bool           // $`...`$ か

	display   mathDisplay  // 独立した行に描くか（4.206.0。BUG-145）
	paragraph text.Segment // mathOwnLineAll のとき、GitHub が中の記号で切るかを見る範囲（段落か、数式そのもの。IMP-146）
}

// outer は、前後の区切りも含めた範囲を返す。
func (n *mathInline) outer() (start, stop int) {
	return n.segment.Start - n.mark, n.segment.Stop + n.mark
}

// written は、書いたとおりの中身を返す。$`...`$ の途中の改行は空白にする（GitHub と同じ）。ほかの改行は残す——TeX の % の注釈は、
// 行の終わりまでだから。$$...$$ は、ブロック数式と同じく両端の空白を落とす。
func (n *mathInline) written(source []byte) []byte {
	var b []byte
	for _, s := range n.parts {
		b = append(b, s.Value(source)...)
	}
	if n.code {
		b = bytes.ReplaceAll(b, []byte("\n"), []byte(" "))
	}
	if n.mark == 2 {
		b = bytes.TrimSpace(b)
	}
	return b
}

// tex は、Markdown の文字の中の数式の、KaTeX へ渡す TeX ソースを返す。HTML のブロックの中のものには使わない（mathhtml.go が HTML として
// 解く）。$`...`$ は、コードと同じく書いたとおり。
func (n *mathInline) tex(source []byte) []byte {
	b := n.written(source)
	if n.code {
		return b
	}
	b = decodeReferences(b)
	if n.mark == 2 {
		b = bytes.TrimSpace(b)
	}
	return b
}

func (n *mathInline) Kind() ast.NodeKind { return kindMathInline }

func (n *mathInline) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"TeX": string(n.tex(source))}, nil)
}

// mathBlock は $$...$$ および ```math のブロック数式（IMP-113, MD-060）。
type mathBlock struct {
	ast.BaseBlock

	value []byte // TeX ソース。複数行を連結するため位置ではなく実体を持つ

	// start は中身の 1 行目の頭の位置（行番号の目印。無ければ -1。IMP-113, IMP-129。4.116.0）。```math は囲いの
	// 次の行、$$ だけの行で始まるものはその次の行、1 行の $$a$$ はその行。
	start int

	// fence は ```math のブロックか（IMP-113。4.146.0）。描画で data-fence="1" を付ける。GitHub は $$ を段落の中に置いて
	// 下に余白を取り、```math は段落に包まず余白を取らない。GitHub view（DSP-024）がこの違いに合わせるための印である。
	fence bool

	outer text.Segment // $$ のものの、両端の $$ も含めたソースの範囲（IMP-146。4.213.0）

	// inText は、GitHub が独立した行に描かないものか（リスト・折りたたみ・セルの中。IMP-146。4.220.0。BUG-159）。既定の表示では独立した
	// 行に、GitHub view では文の中に描く（data-display="default"）。
	inText bool
}

func (n *mathBlock) Kind() ast.NodeKind { return kindMathBlock }

func (n *mathBlock) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"TeX": string(n.value)}, nil)
}

// mathExtension は数式の保護を登録する（IMP-111, IMP-113）。
type mathExtension struct {
	plain parser.Parser // 数式を守らずに読む構文解析器（findOpenCode）
}

func (e mathExtension) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(
		parser.WithInlineParsers(util.Prioritized(mathInlineParser(e), 500)),
		parser.WithASTTransformers(util.Prioritized(mathTransformer{}, 80)),
	)
	md.Renderer().AddOptions(gmrenderer.WithNodeRenderers(
		util.Prioritized(mathRenderer{}, 500),
	))
}

// mathInlineParser は $...$ を 1 つのノードとして取り込む（IMP-113）。
//
// インラインパーサとして実装するのは、**中身を Markdown として解釈させない**
// ためである。`$x_1 + x_2$` の `_` が強調になってしまう実装を避けるのが、
// この保護の動機そのものである（UT-205 ケース 5）。
//
// コードスパンの内側は対象にならない。goldmark は行を左から処理し、
// バッククォートに当たった時点でコードスパンを丸ごと取り込むため、内側の
// $ はこのパーサへ渡ってこない（IMP-113, UT-205 ケース 6）。
type mathInlineParser struct {
	plain parser.Parser // 数式を守らずに読む構文解析器（findOpenCode）
}

func (mathInlineParser) Trigger() []byte { return []byte{'$'} }

func (p mathInlineParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	findOpenCode(parent, block.Source(), p.plain, pc)
	line, seg := block.PeekLine()
	// <code>$a$</code> の中は、書いたとおりの文字（BUG-165, BUG-166）
	if len(line) < 2 || inRawCode(parent, pc) || inOpenCode(seg.Start, pc) {
		return nil
	}

	if line[1] == '$' {
		return parseMathDouble(parent, block, pc)
	}

	// 開始の $ の直後が空白なら数式ではない（MD-060）。
	if util.IsSpace(line[1]) {
		return nil
	}

	if line[1] == '`' {
		if n := parseMathCode(parent, block, pc); n != nil {
			return n
		}
	}

	// **見るのは次の $ だけ。** それで閉じられなければ、開始の $ を文字にして、次の $ から見直す——先の $ まで
	// 探すと、`$5 and $x$` が「5 and $x」という数式になる。閉じられない $ の並んだ長い行で、時間が長さの
	// 2 乗に伸びることも防ぐ（IMP-113。BUG-142）。
	i := bytes.IndexByte(line[1:], '$') + 1
	if i == 0 {
		if m := readMathLines(parent, block, pc); m != nil { // 行をまたいで書いたもの（BUG-145）
			pc.Set(needsKaTeXKey, true)
			return m
		}
		return nil
	}
	at, pos := block.Position()
	if !closesMath(line, i) || hasCodeTag(line[1:i]) || hasTagCut(parent, block, pc, at, pos, seg.Start+1, seg.Start+i) {
		return nil
	}
	block.Advance(i + 1)
	pc.Set(needsKaTeXKey, true)
	inner := text.NewSegment(seg.Start+1, seg.Start+i)
	return &mathInline{mark: 1, segment: inner, parts: []text.Segment{inner}}
}

// parseMathCode は、開始の $ の位置から $`...`$ を読む（IMP-113。BUG-144）。その形でなければ、位置を戻して nil を返す。
//
// GitHub は先にコードスパンとして読み、その両側に $ があれば数式にする。同じ読み方をするので、**バッククォートの数・改行・両端の
// 空白の扱いは goldmark のコードスパンに任せる。** $...$ と違い、閉じの $ の後ろの文字は見ない（$`i`$th も数式。公開ファイル）。
// 中身が空白だけなら数式にせず、開始の $ を文字にする（数式にすると、画面に何も出ない）。
func parseMathCode(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	at, pos := block.Position()
	block.Advance(1)
	if span, ok := parser.NewCodeSpanParser().Parse(parent, block, pc).(*ast.CodeSpan); ok {
		if line, end := block.PeekLine(); len(line) > 0 && line[0] == '$' {
			if span.IsBlank(block.Source()) {
				block.SetPosition(at, pos)
				block.Advance(1)
				return ast.NewTextSegment(pos.WithStop(pos.Start + 1))
			}
			m := &mathInline{mark: 1, segment: text.NewSegment(pos.Start+1, end.Start), code: true}
			for c := span.FirstChild(); c != nil; c = c.NextSibling() {
				m.parts = append(m.parts, c.(*ast.Text).Segment)
			}
			block.Advance(1)
			pc.Set(needsKaTeXKey, true)
			return m
		}
	}
	block.SetPosition(at, pos)
	return nil
}

// closesMath は、行の i 番目の $ がインラインの数式を閉じるかを返す（MD-060, IMP-113）。行の頭の $ は、直前が改行なので閉じない。
//
//   - 直前が空白なら閉じない。`$100 と $200` を通貨表記のまま残す
//   - エスケープした $（`\$`）では閉じない。書き手が文字と決めた $ である
//   - 直後が ASCII の英数字か _ なら閉じない。`$_GET,$_POST` と `$5-$10` の 2 つ目の $ は、次の変数や金額の
//     始まりである。`\_` も同じ——GitHub は、エスケープを外した後の文字で見る。日本語が続くものは閉じる（`$x$は`）
//
// どれも GitHub の公開ファイルで確かめた（BUG-142）。
func closesMath(line []byte, i int) bool {
	if i == 0 || util.IsSpace(line[i-1]) {
		return false
	}
	escaped := false
	for j := i - 1; j >= 0 && line[j] == '\\'; j-- {
		escaped = !escaped
	}
	return !escaped && !startsWord(line[i+1:])
}

// startsWord は、数式の閉じのすぐ後ろ b が、ASCII の英数字か _（`\_` も）で始まるかを返す。
func startsWord(b []byte) bool {
	return len(b) > 0 && (util.IsAlphaNumeric(b[0]) || b[0] == '_') || bytes.HasPrefix(b, []byte(`\_`))
}

// mathTransformer はブロック数式を専用ノードへ差し替える（IMP-113, MD-060）。
//
// 対象は 2 つ。
//
//   - 段落全体が 1 組の $$…$$ であるもの。インライン解析の結果は捨て、段落の生テキスト
//     （Lines）から TeX を取り出す。ブロック要素を段落の内側に置けないため、
//     インラインパーサではなくここで段落ごと差し替える。
//   - 言語指定が math のフェンス付きコードブロック。
//
// 段落が $$…$$ で始まって終わり、2 組以上あるもの・文字の無いタグと一緒のものは、段落のまま、中の数式をどれも独立した行に描くものに
// する（markDisplayAll。4.206.0・4.243.0。BUG-145・BUG-172）。
type mathTransformer struct{}

func (mathTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	source := reader.Source()

	// 走査しながら木を書き換えないよう、対象を集めてから差し替える。
	var targets []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.(type) {
		case *ast.Paragraph, *ast.TextBlock, *ast.FencedCodeBlock:
			targets = append(targets, n)
		}
		return ast.WalkContinue, nil
	})

	for _, n := range targets {
		if _, fence := n.(*ast.FencedCodeBlock); !fence && n.Lines().Len() > 0 && inOpenCode(n.Lines().At(0).Start, pc) {
			continue // インラインの解析でも、文字にしている（BUG-166）
		}
		b := mathBlockFrom(n, source)
		if b == nil {
			continue
		}
		// 元のノードの位置と中身の行を写す（IMP-111, IMP-129。4.116.0）。
		b.SetPos(n.Pos())
		b.SetLines(n.Lines())
		n.Parent().ReplaceChild(n.Parent(), n, b)
		pc.Set(needsKaTeXKey, true)
	}
}

// mathBlockFrom はノードがブロック数式であれば、対応するノードを返す。
func mathBlockFrom(n ast.Node, source []byte) *mathBlock {
	switch v := n.(type) {
	case *ast.FencedCodeBlock:
		if !bytes.EqualFold(v.Language(source), []byte("math")) {
			return nil
		}
		start := -1
		if v.Lines().Len() > 0 {
			start = v.Lines().At(0).Start
		}
		return &mathBlock{value: bytes.TrimRight(v.Lines().Value(source), "\n"), start: start, fence: true}

	case *ast.TextBlock: // 項目の間を空けないリストの、項目の文字
		markDisplayAll(v, source)

	case *ast.Paragraph:
		raw := bytes.TrimSpace(v.Lines().Value(source))
		// 開きと閉じで 4 文字。$$ だけの段落や $$$$ は数式にしない。次の $$ が段落の終わりでなければ、1 組ではない
		if len(raw) < 5 || !bytes.HasPrefix(raw, []byte("$$")) || closeDouble(raw[2:]) != len(raw)-4 {
			markDisplayAll(v, source)
			return nil
		}
		if hasCodeTag(raw) {
			return nil // インラインの解析でも、文字にしている（BUG-165）
		}
		inner := bytes.TrimSpace(decodeReferences(raw[2 : len(raw)-2]))
		if len(inner) == 0 {
			return nil
		}
		// 中身の 1 行目: 1 行目が $$ だけならその次の行、そうでなければ 1 行目（$$a$$ や $$a の行）。
		lines := v.Lines()
		first := lines.At(0)
		start := first.Start
		if string(bytes.TrimSpace(first.Value(source))) == "$$" && lines.Len() > 1 {
			start = lines.At(1).Start
		}
		return &mathBlock{value: inner, start: start, outer: text.NewSegment(v.Lines().At(0).Start, v.Lines().At(v.Lines().Len()-1).Stop)}
	}

	return nil
}

// mathRenderer は数式ノードを描画する（IMP-113）。
type mathRenderer struct{}

func (mathRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(kindMathInline, renderMathInline)
	reg.Register(kindMathBlock, renderMathBlock)
}

// renderMathInline は <span class="math-inline"> を出力する。
//
// 中身は TeX ソースそのものであり、HTML としてエスケープして入れる。
// フロントエンドはこの要素の textContent を KaTeX へ渡す（IMP-232）。
func renderMathInline(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	m := n.(*mathInline)
	writeMathInline(w, m, m.tex(source))

	return ast.WalkContinue, nil
}

// writeMathInline は、数式 m の要素を、中身を tex にして書く（HTML のブロックの中の数式も同じ形で書く。IMP-148）。
func writeMathInline(w util.BufWriter, m *mathInline, tex []byte) {
	_, _ = w.WriteString(`<span class="math-inline"`)
	if m.display != mathInText {
		_, _ = w.WriteString(` ` + attrDataDisplay + `="` + string(m.display) + `"`)
	}
	writeGitHubMathAttrs(w, m)
	_ = w.WriteByte('>')
	_, _ = w.Write(util.EscapeHTML(tex))
	_, _ = w.WriteString("</span>")
}

// renderMathBlock は <div class="math-block"> を出力する。```math のものには data-fence="1" も付ける（IMP-113。4.146.0）。
func renderMathBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	_, _ = w.WriteString(`<div class="math-block"`)
	if n.(*mathBlock).inText {
		_, _ = w.WriteString(` ` + attrDataDisplay + `="` + string(mathOwnLine) + `"`)
	}
	if n.(*mathBlock).fence {
		_, _ = w.WriteString(` data-fence="1"`)
	}
	writeGitHubMathAttrs(w, n)
	writeLineAttr(w, lineAttr(n)) // 行番号の目印（中身の 1 行目。IMP-129）
	_, _ = w.WriteString(`>`)
	_, _ = w.Write(util.EscapeHTML(n.(*mathBlock).value))
	_, _ = w.WriteString("</div>\n")

	return ast.WalkContinue, nil
}
