package renderer

// このファイルは、文の途中の $$…$$ と、行をまたいで書いた $…$ を読む（IMP-113, MD-060。4.206.0。BUG-145）。

import (
	"bytes"
	"slices"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// mathDisplay は、インラインの数式を独立した行に描くか。値は data-display に書く文字（空なら書かない）。
type mathDisplay string

const (
	mathInText     mathDisplay = ""        // 文の中に描く
	mathOwnLine    mathDisplay = "default" // 既定の表示でだけ、独立した行に描く（GitHub は文の中に描くか、文字のまま出す）
	mathOwnLineAll mathDisplay = "block"   // GitHub も独立した行に描く
)

// attrDataDisplay は、独立した行に描くインラインの数式の印（IMP-113）。見た目にしか効かず、生 HTML で書かれても害が無いので、
// data-fence と同じく鍵を付けない。
const attrDataDisplay = "data-display"

// parseMathDouble は、開きの $$ の位置から $$…$$ を読む。その形でなければ、$$ の 2 文字を文字にする——ここで送り出しておかないと、
// 内側が単独の $ として拾われ、$<span>…</span>$ のような出力になる。
//
// 段落の全体が 1 組の $$…$$ のものは、後で mathTransformer が段落ごとブロック数式に差し替える。
func parseMathDouble(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	at, pos := block.Position()
	if m := readMathDouble(parent, block, pc); m != nil {
		pc.Set(needsKaTeXKey, true)
		return m
	}
	block.SetPosition(at, pos)
	block.Advance(2)
	return ast.NewTextSegment(pos.WithStop(pos.Start + 2))
}

// readMathDouble は $$…$$ を読む（MD-060 の表）。
//
//   - **見るのは次の $$ だけ**（$…$ と同じ。mathInlineParser を見よ）
//   - 自分の行だけに書いたもの（開きの前に何も無く、閉じの後ろに、その行の空白と、文字の無いタグ・注釈しか無いもの）は、独立した行に
//     描く。閉じの後ろに句読点だけがあるもの（$$ だけの行で囲んだ後ろの `$$.`）は、句読点が次の行に落ちないように文の中に描く
//   - 文の途中のものは、開きの直後が空白なら数式にしない。シェルの `$$` や、`$$` という記号そのものの話を数式にしないためである。
//     閉じの直前の空白は許す（$…$ と違う。GitHub と同じ）。$$ で始まって $$ で終わる段落の中では、開きの直後も問わない
//   - 閉じの直後が ASCII の英数字・_・$ なら数式にしない
//   - 中にバッククォートか、code・pre のタグがあれば数式にしない。コードの中の $$ を閉じと取り違えるため
func readMathDouble(parent ast.Node, block text.Reader, pc parser.Context) *mathInline {
	line, open := block.PeekLine()
	if len(line) < 3 || line[2] == '$' {
		return nil
	}
	all, own := false, false
	switch parent.(type) {
	case *ast.Paragraph, *ast.TextBlock: // 見出しと表のセルは、独立した行に描く場所ではない
		all, own = isAllDouble(parent, block.Source()), startsOwnLine(parent, block)
	}
	block.Advance(2)

	m := &mathInline{mark: 2}
	for {
		line, seg := block.PeekLine()
		if line == nil {
			return nil
		}
		stop := closeDouble(line)
		if !m.addLine(line, seg, stop) {
			return nil
		}
		if stop < 0 {
			block.AdvanceLine()
			continue
		}

		m.segment = text.NewSegment(open.Start+2, seg.Start+stop)
		rest := line[stop+2:]
		if hasCodeTag(m.written(block.Source())) || startsWord(rest) || bytes.HasPrefix(rest, []byte("$")) || len(m.tex(block.Source())) == 0 {
			return nil
		}
		block.Advance(stop + 2)
		tail := rest
		if own { // 行の頭のものだけ。並んだ数式の数だけ、行の残りを読み直さない
			tail = tailWithoutTags(parent, block, pc)
		}
		if own && len(tail) == 0 {
			m.display = mathOwnLine
		} else if !all && !(own && len(bytes.Trim(tail, ".,;:!?。、，．；：！？")) == 0) && util.IsSpace(block.Source()[m.segment.Start]) {
			return nil
		}
		return m
	}
}

// unclosedTag は、閉じの無い注釈などの始まり（open は `<!-` など）があった段落。同じ段落の後ろのものも閉じないので、終わりまで探し
// 直さない（探すたびに段落の終わりまで読む。NFR-010）。
type unclosedTag struct {
	paragraph ast.Node
	open      string
}

var unclosedTagKey = parser.NewContextKey()

// tailWithoutTags は、block の位置から行の終わりまでの文字を、生 HTML のタグと注釈を除いて返す（両端の空白も除く。4.244.0。BUG-173）。
// 読む位置は動かさない。
//
// 何をタグと読むかは、goldmark の生 HTML の解析器に任せる（行をまたぐものは、終わった行の残りを見る）。tagfilter に当たるもの
// （`<script>` など）は文字になるので、除かない。
func tailWithoutTags(parent ast.Node, block text.Reader, pc parser.Context) []byte {
	at, pos := block.Position()
	defer block.SetPosition(at, pos)

	var tail []byte
	for {
		line, _ := block.PeekLine()
		i := bytes.IndexByte(line, '<')
		if i < 0 {
			return bytes.TrimSpace(append(tail, line...))
		}
		tail = append(tail, line[:i]...)
		block.Advance(i)
		head := unclosedTag{parent, string(line[i:min(i+3, len(line))])}
		if isFilteredTag(line, i) || pc.Get(unclosedTagKey) == head {
			return append(tail, line[i:]...)
		}
		if parser.NewRawHTMLParser().Parse(parent, block, pc) == nil {
			if len(line) > i+1 && (line[i+1] == '!' || line[i+1] == '?') {
				pc.Set(unclosedTagKey, head)
			}
			return append(tail, line[i:]...)
		}
	}
}

// isAllDouble は、段落が $$ で始まって $$ で終わるかを返す（段落の両端の空白は、goldmark が落としている）。
func isAllDouble(n ast.Node, source []byte) bool {
	lines := n.Lines()
	if lines.Len() == 0 {
		return false
	}
	first, last := lines.At(0), lines.At(lines.Len()-1)
	return bytes.HasPrefix(first.Value(source), []byte("$$")) && bytes.HasSuffix(last.Value(source), []byte("$$"))
}

// addLine は、数式の中身に 1 行分（stop が 0 以上なら、その手前まで）を足す。バッククォートがあれば足さずに false を返す。
func (n *mathInline) addLine(line []byte, seg text.Segment, stop int) bool {
	if stop < 0 {
		stop = len(line)
	}
	n.parts = append(n.parts, seg.WithStop(seg.Start+stop))
	return bytes.IndexByte(line[:stop], '`') < 0
}

// closeDouble は、b の中の、エスケープしていない最初の $$ の位置を返す（無ければ -1）。
func closeDouble(b []byte) int {
	for i := 0; i+1 < len(b); i++ {
		switch {
		case b[i] == '\\':
			i++
		case b[i] == '$' && b[i+1] == '$':
			return i
		}
	}
	return -1
}

// startsOwnLine は、block の位置が段落の行の頭かを返す（字下げは、goldmark が段落の行から落としている）。
func startsOwnLine(parent ast.Node, block text.Reader) bool {
	at, pos := block.Position()
	return pos.Start == parent.Lines().At(at).Start
}

// readMathLines は、同じ行に閉じの $ が無い $…$ を、次の行から先で閉じるところまで読む（IMP-113）。
//
// 見るのは、同じ段落の中の次の $ だけ。1 行のものの条件（closesMath）に加えて、離れた行の $ どうしを組にしないために、開きの直前が
// ASCII の記号か英数字（`(` を除く）のもの（`sed 's/.$//'`）と、間にバッククォートか、code・pre のタグがあるもの、閉じの後ろに $ が続く
// ものを除く。
func readMathLines(block text.Reader) *mathInline {
	if c := block.PrecendingCharacter(); c < 0x80 && !util.IsSpace(byte(c)) && c != '(' {
		return nil
	}
	_, open := block.PeekLine()
	block.Advance(1)

	m := &mathInline{mark: 1}
	for {
		line, seg := block.PeekLine()
		if line == nil {
			return nil
		}
		stop := bytes.IndexByte(line, '$')
		if !m.addLine(line, seg, stop) {
			return nil
		}
		if stop < 0 {
			block.AdvanceLine()
			continue
		}
		if !closesMath(line, stop) || bytes.HasPrefix(line[stop+1:], []byte("$")) || hasCodeTag(m.written(block.Source())) {
			return nil
		}
		m.segment = text.NewSegment(open.Start+1, seg.Start+stop)
		block.Advance(stop + 1)
		return m
	}
}

// markDisplayAll は、$$ で始まって $$ で終わる段落の中の $$…$$ を、どれも独立した行に描くものにする（MD-060。$$a$$ と $$b$$ を続けて
// 書いた段落。GitHub と同じ）。途中にコードやリンクなどがあれば、GitHub も独立した行にしないので、何もしない。
//
// GitHub が独立した行に描くのは、文書の一番外側か、引用か Alert の中の段落だけである。リストの中のものは、既定の表示でだけ独立した行にする。
func markDisplayAll(n ast.Node, source []byte) {
	maths := mathsWithTags(n, source)
	if len(maths) == 0 {
		maths = mathsAlone(n, source)
	}
	display := mathOwnLineAll
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *ast.Document, *ast.Blockquote, *alert:
		default:
			display = mathOwnLine
		}
	}
	for _, m := range maths {
		m.display = display
	}
}

// mathsAlone は、$$ で始まって $$ で終わる段落の中の $$…$$ を返す。間に、文字と、文字の無いタグ（leavesNoText）があってもよい。終わりの
// $$ の後ろにタグがあってもよい（4.244.0。BUG-173）。
func mathsAlone(n ast.Node, source []byte) []*mathInline {
	lines := n.Lines()
	if lines.Len() == 0 {
		return nil
	}
	paragraph := text.NewSegment(lines.At(0).Start, lines.At(lines.Len()-1).Stop)
	if !bytes.HasPrefix(paragraph.Value(source), []byte("$$")) || !endsWithDouble(n, source) {
		return nil
	}
	var maths []*mathInline
	tags := false
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch v := c.(type) {
		case *ast.Text:
		case *mathInline:
			if v.mark == 2 {
				v.paragraph = paragraph
				maths = append(maths, v)
			}
		case *ast.RawHTML:
			if !leavesNoText(rawHTMLOf(v, source)) {
				return nil
			}
			tags = true
		default:
			return nil
		}
	}
	if tags { // 段落の全体で見ると、タグで切れていることになる（markGitHubMath）
		for _, m := range maths {
			m.paragraph = text.NewSegment(m.outer())
		}
	}
	return maths
}

// endsWithDouble は、段落の終わりが、タグと注釈を除いて $$ かを返す（タグの種類は、呼び出し側が段落の全体で見る）。
func endsWithDouble(n ast.Node, source []byte) bool {
	for c := n.LastChild(); c != nil; c = c.PreviousSibling() {
		switch v := c.(type) {
		case *ast.Text:
			if !util.IsBlank(v.Segment.Value(source)) { // $ が別の節に分かれていることがあるので、元の文字で見る
				return bytes.HasSuffix(bytes.TrimRight(source[:v.Segment.Stop], " \t\r\n"), []byte("$$"))
			}
		case *mathInline:
			return v.mark == 2
		case *ast.RawHTML:
		default:
			return false
		}
	}
	return false
}

// mathsWithTags は、自分の行だけに書いた $$…$$ と、文字の無いタグ（leavesNoText）か画像だけの段落の $$…$$ を返す（4.243.0。BUG-172）。
// GitHub は、数式のほかに文字が無ければ、タグを消して独立した行に描く。Markdown の画像も <img> と同じ（4.262.0。BUG-190）。1 行に
// 並べた $$…$$（mathsAlone）には、画像を当てない——既定の表示も変わる。
func mathsWithTags(n ast.Node, source []byte) []*mathInline {
	var maths []*mathInline
	tags := false
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch v := c.(type) {
		case *ast.Text:
			if !util.IsBlank(v.Segment.Value(source)) {
				return nil
			}
		case *mathInline:
			if v.display != mathOwnLine {
				return nil
			}
			v.paragraph = text.NewSegment(v.outer())
			maths = append(maths, v)
		case *ast.RawHTML:
			if !leavesNoText(rawHTMLOf(v, source)) {
				return nil
			}
			tags = true
		case *ast.Image:
			tags = true
		default:
			return nil
		}
	}
	if !tags {
		return nil
	}
	return maths
}

// leavesNoText は、生 HTML の 1 つのタグか注釈 raw を、GitHub が数式を探すときに無いものとして扱うかを返す。
//
// **公開ファイルで確かめたものだけにする**: 注釈と、サニタイズが落とす要素・br・img・span。`<a id="…">` のある段落は独立した行に
// ならず（公開ファイル 6 個）、tagfilter に当たるもの（`<script>` など）は文字になる。
func leavesNoText(raw []byte) bool {
	if isFilteredTag(raw, 0) {
		return false
	}
	z := html.NewTokenizer(bytes.NewReader(raw))
	switch z.Next() {
	case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
		tag := z.Token().Data
		return tag == "br" || tag == "img" || tag == "span" || !slices.Contains(allowedElements, tag)
	}
	return true
}
