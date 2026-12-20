package renderer

import (
	"bytes"
	"sort"
	"strconv"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// 本ファイルは行番号の目印（FR-028。IMP-129。4.116.0）の行の数え方と、付ける要素の決め方を持つ。
//
// 属性は data-line="<鍵>:<行>"（行は 1 起点のファイルの物理行。正規化後のテキストの LF を数える。BOM は数えない）。
// **常に付ける**（行番号を出していないときも。切り替えは再描画ではない。FR-028）。**鍵が空なら付けない**。
// **構文木の子の並びを変えない**——目印のノードを差し込まず、属性で付ける（差し込むと Alerts の判定が外れ、
// 脚注の一覧で goldmark が落ちた。実現性検討の試作の発見 14）。行の目印は番号を持たず、walkRefs の数え方
// （IMP-120）に入らない。Locate と Visible は行の目印を知らない（鍵が空の構文解析）。

// attrDataLine は行番号の目印の属性名（IMP-129）。
const attrDataLine = "data-line"

// lineInfoKey は変換 1 回分の行の数え方（lineInfo）を parser.Context へ置く鍵（IMP-129）。
var lineInfoKey = parser.NewContextKey()

// lineIndex は、正規化後のテキスト（前処理の前）の各行の頭のバイト位置（IMP-129）。
type lineIndex []int

// newLineIndex は text の各行の頭の位置を返す。
func newLineIndex(text []byte) lineIndex {
	ix := lineIndex{0}
	for i, c := range text {
		if c == '\n' {
			ix = append(ix, i+1)
		}
	}
	return ix
}

// Line は、前処理の前のテキストの位置 pos が何行目か（1 起点）を返す（二分探索）。
func (ix lineIndex) Line(pos int) int {
	return sort.Search(len(ix), func(i int) bool { return ix[i] > pos })
}

// lineInfo は構文木の位置（前処理の後の本文の位置）をファイルの行に直す（IMP-129）。**前処理が返すずれ
// （shift。Front Matter を除いた長さ。IMP-111）を足してから行に直す**——Front Matter の行も数え、本文の番号は
// その後の行から始まる（FR-028）。
type lineInfo struct {
	index lineIndex
	shift int
}

// line は本文の位置 pos のファイルの行を返す。
func (li *lineInfo) line(pos int) int { return li.index.Line(pos + li.shift) }

// markLines は構文木の要素に行番号の目印を付ける（IMP-129）。refTransformer（優先度 1000。脚注の変換の後の木）
// から呼ぶ。付ける要素と行は linePos の表。
func markLines(doc ast.Node, key string, li *lineInfo) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if pos, ok := linePos(n); ok {
			n.SetAttributeString(attrDataLine, []byte(key+":"+strconv.Itoa(li.line(pos))))
		}
		return ast.WalkContinue, nil
	})
}

// linePos は、行番号の目印を付ける要素なら、その行を決める本文の位置を返す（IMP-129 の表。FR-028）。
//
//   - 段落: **Lines() の最初の区間の頭**（Pos() は使わない——Alert の中の最初の段落は、[!NOTE] の行を Lines() から
//     外しても Pos() がその行のまま残る）。区間が無ければ付けない
//   - 見出し: 文字の行（Setext 見出しは下線ではなく文字の行）。文字の無い見出し（`#` だけ）は Pos()
//   - リストの項目・水平線・表の見出しの行（thead）と本体の行（tr）・Alert（`> [!NOTE]` の行）: Pos()
//   - コードブロック（フェンス・字下げ）・図のブロック・生 HTML のブロック: **中身の 1 行目**（無ければ付けない）
//   - 数式のブロック: 中身の 1 行目（mathBlock.start）
//
// **引用そのものと脚注の定義（の li）には付けない**（中の段落に付く）。
func linePos(n ast.Node) (int, bool) {
	switch v := n.(type) {
	case *ast.Paragraph:
		return firstLine(n)
	case *ast.Heading:
		if v.Lines().Len() > 0 {
			return v.Lines().At(0).Start, true
		}
		return v.Pos(), v.Pos() >= 0
	case *ast.ListItem, *ast.ThematicBreak, *extast.TableHeader, *extast.TableRow, *alert:
		return n.Pos(), n.Pos() >= 0
	case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock, *mermaidBlock, *plantUMLBlock, *waveDromBlock:
		return firstLine(n)
	case *mathBlock:
		return v.start, v.start >= 0
	}
	return 0, false
}

// firstLine は Lines() の最初の区間の頭を返す（区間が無ければ ok は偽）。
func firstLine(n ast.Node) (int, bool) {
	if n.Lines().Len() == 0 {
		return 0, false
	}
	return n.Lines().At(0).Start, true
}

// lineAttr はノードの行番号の目印の値を返す（無ければ空文字）。
func lineAttr(n ast.Node) string {
	v, ok := n.AttributeString(attrDataLine)
	if !ok {
		return ""
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return ""
}

// writeLineAttr は値が空でなければ ` data-line="<値>"` を書く（値は鍵と数だけで、エスケープは要らないが念のため行う）。
func writeLineAttr(w blockWriter, value string) {
	if value == "" {
		return
	}
	_, _ = w.WriteString(` ` + attrDataLine + `="`)
	_, _ = w.Write(util.EscapeHTML([]byte(value)))
	_, _ = w.WriteString(`"`)
}

// lineMarkValue は鍵と行から目印の値を作る（鍵が空なら空文字）。
func lineMarkValue(key string, line int) string {
	if key == "" {
		return ""
	}
	return key + ":" + strconv.Itoa(line)
}

// writeLine は 1 行を chroma と同じ形（`<span class="line"><span class="cl">…</span></span>`。行の終わりの改行は
// cl の中）で、HTML としてエスケープして書く（IMP-115）。行番号（IMP-267）が各行の位置を要素から読むため、
// 言語の無いコードブロック・図の原文・Front Matter の原文を同じ形で包む。包んでも textContent は変わらない
// （コピー・検索・編集欄の中身は変わらない）。
func writeLine(w blockWriter, line []byte) {
	_, _ = w.WriteString(`<span class="line"><span class="cl">`)
	_, _ = w.Write(util.EscapeHTML(line))
	_, _ = w.WriteString(`</span></span>`)
}

// writeTextLines は text を改行で分けて 1 行ずつ包む（最後の行の後ろに改行が無くてもよい）。空なら何も書かない。
func writeTextLines(w blockWriter, text []byte) {
	for len(text) > 0 {
		line := text
		if i := bytes.IndexByte(text, '\n'); i >= 0 {
			line = text[:i+1]
		}
		writeLine(w, line)
		text = text[len(line):]
	}
}

// htmlBlockRenderer は生 HTML のブロックを描画する（IMP-111, IMP-129。4.116.0）。
//
// **書き手の要素に属性を足さず、直前に中身の無い `<span class="line-mark" data-line="…"></span>` を置く**
// （書き手の HTML を組み立て直さない）。その後ろは goldmark の既定の描画器（html.WithUnsafe() のとき）と
// 同じ出力にする（各行と閉じの行を SecureWrite で書く。html.WithUnsafe() の扱いは変えない。IMP-111）。
// 閉じのタグだけのブロックにも目印を書く（番号を出すかは画面が決める。IMP-267）。**中身が注釈だけのブロックには書かない**
// （onlyComments。4.171.0。BUG-098）。
//
// **tagfilter（filterRawHTML）は、各行と閉じの行をつないだブロック全体に 1 回だけ当てる**（4.161.0。レビューの指摘 K31）
// ——行ごとに当てると、行をまたぐ属性の値の中の `<noscript>` をタグと取り違えて読み替える。行と閉じの行の間に書くものは
// 無い（HTML ブロックは子を持たない）ので、つないで書いても出力は同じである。
type htmlBlockRenderer struct{}

func (htmlBlockRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHTMLBlock, renderHTMLBlock)
}

func renderHTMLBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.HTMLBlock)
	if entering {
		raw := htmlBlockSource(n, source)
		if v := lineAttr(n); v != "" && !onlyComments(raw) {
			_, _ = w.WriteString(`<span class="line-mark"`)
			writeLineAttr(w, v)
			_, _ = w.WriteString(`></span>`)
		}
		// **文書が改行なしで終わるとき、改行を補う**（IMP-111。BUG-107）。`<script` のような書きかけのタグで終わると、後ろに
		// 続けて書く脚注の一覧の器（`<div class="footnotes">`）と 1 つのタグに読まれ、両方が消える。tagfilter も、名前の後ろに
		// 区切りが無いので当たらない
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			raw = append(raw, '\n')
		}
		out := filterRawHTML(raw) // tagfilter（IMP-111。BUG-084）
		gmhtml.DefaultWriter.SecureWrite(w, out)
		// 文書の終わりの、閉じていない注釈も閉じる（同じ理由。後ろの脚注の一覧が注釈の続きとして読まれる）。当てた後で見る——
		// 文字にしたタグの後ろの注釈も、注釈として読まれる
		if endsDocument(n) {
			_, _ = w.WriteString(unclosedComment(out))
		}
	}
	return ast.WalkContinue, nil
}

// htmlBlockSource は、生 HTML のブロック n のソース（各行と閉じの行）を返す。
func htmlBlockSource(n *ast.HTMLBlock, source []byte) []byte {
	var raw []byte
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		raw = append(raw, line.Value(source)...)
	}
	if n.HasClosure() {
		raw = append(raw, n.ClosureLine.Value(source)...)
	}
	return raw
}

// endsDocument は、生 HTML のブロックが文書の終わりにあるか（一番外側の最後で、後ろには Go が足す脚注の一覧しか無い）を返す。
// リストや引用の中は含めない——そこで閉じていない注釈は、後ろの本文も飲み込む（書かれたとおりに出す）。
func endsDocument(n ast.Node) bool {
	next := n.NextSibling()
	return n.Parent().Kind() == ast.KindDocument && (next == nil || next.Kind() == extast.KindFootnoteList)
}

// unclosedComment は、raw（改行で終わる）が閉じていない注釈で終わっていれば、それを閉じる文字列を返す。無ければ空。
//
// 注釈かどうかはトークナイザに任せる（属性の値の中の `<!--` は注釈ではない。`<?…`・`<!X…` の形も注釈として読み、`>` で
// 終わる）。**閉じた注釈の後ろには必ず改行の文字のトークンが来る**ので、最後のトークンが注釈なら、閉じていない。
func unclosedComment(raw []byte) string {
	if !bytes.Contains(raw, []byte("<!")) && !bytes.Contains(raw, []byte("<?")) {
		return ""
	}
	closing := ""
	for z := html.NewTokenizer(bytes.NewReader(raw)); ; {
		switch z.Next() {
		case html.ErrorToken:
			return closing
		case html.CommentToken, html.DoctypeToken:
			closing = ">"
			if bytes.HasPrefix(z.Raw(), []byte("<!--")) {
				closing = "-->"
			}
		default:
			closing = ""
		}
	}
}

// onlyComments は、生 HTML のブロックの中身 raw が注釈（`<!-- … -->`）と空白だけでできているかを返す（IMP-129, FR-028）。
//
// 画面に何も出ないので、目印を置くと番号が後ろのブロックへ移る——表・リスト・引用は目印が中の要素に付くため、先頭の行の
// 番号が、注釈の行の番号に替わっていた（BUG-098）。**一番外側かどうかも、コメントとして読む形か（IMP-139）も見ない。**
//
// 注釈の終わりはブラウザと同じに読む（トークナイザに任せる。`--!>` でも終わり、`<!-->` と `<!--->` は中身の無い注釈になる）。
// `<?…?>` や `<!X …>` も注釈のトークンになるが、書かれた形が注釈ではないので数えない。
func onlyComments(raw []byte) bool {
	found := false
	z := html.NewTokenizer(bytes.NewReader(raw))
	for {
		switch tt := z.Next(); {
		case tt == html.ErrorToken:
			return found
		case tt == html.CommentToken && bytes.HasPrefix(z.Raw(), []byte("<!--")):
			found = true
		case tt == html.TextToken && len(bytes.Trim(z.Raw(), blankChars)) == 0: // 全角の空白と NBSP は画面に出る
		default:
			return false
		}
	}
}

// writeSegmentLines は構文木の行（コードブロックの中身）を 1 行ずつ包む。**中身の空行も 1 行として包む**
// （FR-028）。中身の行が無ければ何も書かない。
func writeSegmentLines(w blockWriter, lines *text.Segments, source []byte) {
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i) // Value はポインタレシーバのため一度変数へ受ける
		writeLine(w, line.Value(source))
	}
}
