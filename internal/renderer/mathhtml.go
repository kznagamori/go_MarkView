package renderer

import (
	"bufio"
	"bytes"
	"net/url"
	"slices"
	"strconv"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、HTML のブロックの中に書いた数式（`<td>$x$</td>`・`<p align="center">$$…$$</p>`）を数式の要素に替える（IMP-148。
// MD-060。4.214.0。BUG-153）。
//
// HTML のブロックの中には、構文木に文字のノードが無い。GitHub は変換した後の HTML の文字から数式を探すので、HTML の中でも数式に
// なる。**どこからどこまでが数式かは、Markdown の文と同じ構文解析器に決めさせる**（mathInlineParser）。ここで決めるのは、文字の
// 切れ目と、独立した行に描くかと、GitHub が文字のまま出すか（IMP-146）だけである。

// htmlTextRun は、数式か絵文字のショートコードを探す文字 1 続き（タグと注釈で切れる）。
type htmlTextRun struct {
	span  Span // converted の中の区間
	place htmlPlace
	found bool // 組んだ木の中にあったか
}

// mathHTML は converted（サニタイズの前の HTML）の、印 mark で囲んだ所——HTML のブロック（IMP-147）——の文字の中の数式を、数式の
// 要素に替える。替えたかも返す（MD-061）。印は残す（expandHTMLShortcodes が取り除く）。替えない所は、元のバイト列をそのまま書く。
//
// key が空なら、GitHub の出し方の目印を付けない（IMP-120）。
func mathHTML(converted []byte, mark htmlMark, key string) ([]byte, bool) {
	if mark == "" {
		return converted, false
	}
	runs := findHTMLMathRuns(converted, mark)
	var out bytes.Buffer
	w := bufio.NewWriter(&out)
	done := 0
	for _, r := range runs {
		raw := converted[r.span.Start:r.span.Stop]
		for _, m := range r.place.findMath(raw) {
			from, to := m.outer()
			tex := []byte(html.UnescapeString(string(m.written(raw))))
			if key != "" {
				r.place.markGitHub(m, raw, tex, key)
			}
			_, _ = w.Write(converted[done : r.span.Start+from])
			writeMathInline(w, m, tex)
			done = r.span.Start + to
		}
	}
	if done == 0 {
		return converted, false
	}
	_, _ = w.Write(converted[done:])
	_ = w.Flush() // bytes.Buffer への書き込みは失敗しない
	return out.Bytes(), true
}

// htmlRunAttr・htmlKeptAttr は、骨組みの要素に、文字の番号と、GitHub が文字のまま出すリンクであることを控える属性の名前（骨組みは
// 出力に出ない）。
const (
	htmlRunAttr  = "t"
	htmlKeptAttr = "k"
)

// findHTMLMathRuns は、HTML のブロック（印 mark で囲んだ所。mark が空なら converted の全体）の文字のうち、$ が 2 つ以上あって、コードの中に
// ないものを集める。木にできなければ（入れ子が深すぎる文書など）、1 つも返さない。
func findHTMLMathRuns(converted []byte, mark htmlMark) []htmlTextRun {
	runs := findHTMLTexts(converted, mark, func(raw []byte, program bool) bool {
		return !program && bytes.Count(raw, []byte("$")) >= 2
	})
	return slices.DeleteFunc(runs, func(r htmlTextRun) bool { return !r.found || r.place.code })
}

// findHTMLTexts は、HTML のブロック（印 mark で囲んだ所。mark が空なら converted の全体）の文字のうち、wanted が真を返すものを集め、
// どの要素の中にあるかを調べる。wanted には、文字と、文字で出している `<script>`・`<style>` の中かを渡す。数式の器の中は、除く。
//
// **要素の中かは、木を組んで決める**（readPlaces）。外の要素が、前のブロックや Markdown の書き方から来ることもあるので、骨組みは文書の
// 全体で作る。木に無かったもの（found が偽）は、コードの中かだけを、タグの数で決めておく。
func findHTMLTexts(converted []byte, mark htmlMark, wanted func(raw []byte, program bool) bool) []htmlTextRun {
	open, closing := mark.open(), mark.closing()
	var runs []htmlTextRun
	var skeleton bytes.Buffer
	var tags skipTags
	inside, program := mark == "", false
	at := 0
	for z := html.NewTokenizer(bytes.NewReader(converted)); ; {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		raw := z.Raw()
		start := at
		at += len(raw)
		if mark != "" && (bytes.Equal(raw, open) || bytes.Equal(raw, closing)) {
			inside, program = bytes.Equal(raw, open), false
			continue // 印は、木に無い
		}
		switch tt {
		case html.TextToken:
			code := inProgram(raw, &program)
			if inside && !tags.math && wanted(raw, code) {
				skeleton.WriteString("<wbr " + htmlRunAttr + `="` + strconv.Itoa(len(runs)) + `">`)
				runs = append(runs, htmlTextRun{span: Span{Start: start, Stop: at}, place: htmlPlace{code: tags.inCode(), tt: tags.tt > 0}})
			} else if len(bytes.TrimSpace(raw)) > 0 {
				skeleton.WriteString("<wbr>")
			}
		case html.StartTagToken, html.SelfClosingTagToken: // `<div/>` も、ブラウザは開始タグとして読む
			tok := z.Token()
			tags.read(tt, tok)
			skeleton.WriteString("<" + tok.Data)
			if tok.DataAtom == atom.A && isGitHubLink(tok) {
				skeleton.WriteString(" " + htmlKeptAttr)
			}
			skeleton.WriteByte('>')
		case html.EndTagToken:
			tok := z.Token()
			tags.read(tt, tok)
			skeleton.WriteString("</" + tok.Data + ">")
		}
	}
	if len(runs) == 0 {
		return nil
	}

	readPlaces(&skeleton, func(wbr *html.Node, place htmlPlace) {
		if i, ok := htmlRunIndex(wbr); ok {
			runs[i].place, runs[i].found = place, true
		}
	})
	return runs
}

// htmlRunIndex は、骨組みの wbr が控える文字の番号を返す。
func htmlRunIndex(n *html.Node) (int, bool) {
	for _, a := range n.Attr {
		if a.Key == htmlRunAttr {
			i, err := strconv.Atoi(a.Val)
			return i, err == nil
		}
	}
	return 0, false
}

// isGitHubLink は、a が GitHub でもリンクか目印として残るかを返す。行き先を落とされたもの（`javascript:` など）は、GitHub では a ごと
// 無くなり、中が数式になる。
func isGitHubLink(tok html.Token) bool {
	for _, a := range tok.Attr {
		switch a.Key {
		case "name":
			return true
		case "href":
			u, err := url.Parse(a.Val)
			return err == nil && slices.Contains([]string{"", "http", "https", "mailto"}, u.Scheme)
		}
	}
	return false
}

// programTags は、tagfilter（IMP-111）が文字にしたタグのうち、中が文ではないもの。
var programTags = [][2][]byte{
	{[]byte("&lt;script"), []byte("&lt;/script")},
	{[]byte("&lt;style"), []byte("&lt;/style")},
}

// inProgram は、文字 raw が、文字で出している `<script>`・`<style>` の中にかかるかを返し、後ろも中かを program に残す。中の `$` は、数式の
// 区切りではない。
func inProgram(raw []byte, program *bool) bool {
	in := *program
	if bytes.Contains(raw, []byte("&lt;")) {
		lower := bytes.ToLower(raw)
		for _, t := range programTags {
			opened, closed := bytes.LastIndex(lower, t[0]), bytes.LastIndex(lower, t[1])
			if opened >= 0 {
				in = true
			}
			if opened != closed { // どちらも無ければ -1 で同じ
				*program = opened > closed
			}
		}
	}
	return in
}

// findMath は、続いた文字 raw（文字参照を解く前）の中の数式を、順に返す。
//
// 段落か見出し（独立した行を置けない所）を組み立て、行ごとに前の字下げを落としてから、Markdown の文と同じ構文解析器に渡す。文字参照で
// 書いた $（`&#36;`）は、書き手が文字と決めた $ なので、解く前の文字で読む。
func (p htmlPlace) findMath(raw []byte) []*mathInline {
	parent := ast.Node(ast.NewHeading(1))
	if p.block {
		parent = ast.NewParagraph()
	}
	parent.SetLines(htmlTextLines(raw))
	if parent.Lines().Len() == 0 {
		return nil
	}
	all := p.block && p.whole && isAllDouble(parent, raw)

	var found []*mathInline
	pc := parser.NewContext()
	for block := text.NewBlockReader(raw, parent.Lines()); ; {
		line, _ := block.PeekLine()
		if line == nil {
			return found
		}
		i := bytes.IndexByte(line, '$')
		if i < 0 {
			block.AdvanceLine()
			continue
		}
		block.Advance(i)
		if endsWithBreak(line[:i]) { // エスケープした $
			block.Advance(1)
			continue
		}
		at, pos := block.Position()
		n := mathInlineParser{}.Parse(parent, block, pc)
		if n == nil {
			block.SetPosition(at, pos)
			block.Advance(1)
			continue
		}
		if m, ok := n.(*mathInline); ok && p.setDisplay(m, raw, all) {
			found = append(found, m)
		}
	}
}

// setDisplay は、$$…$$ を独立した行に描くかを決め直す（MD-060。読んだ構文解析器は、まわりの要素を知らない）。数式にしないものなら
// 偽を返す。all は、要素の中身が $$ で始まって $$ で終わるか。
func (p htmlPlace) setDisplay(m *mathInline, raw []byte, all bool) bool {
	if m.mark != 2 {
		return true
	}
	if all {
		m.display = mathOwnLine
		if p.paragraph && !p.nested && !p.kept { // GitHub も独立した行に描く
			m.display = mathOwnLineAll
		}
		return true
	}
	from, to := m.outer()
	blank := func(b []byte) bool { return len(bytes.TrimSpace(b)) == 0 }
	if m.display == mathOwnLine && (!p.first && blank(raw[:from]) || !p.last && blank(raw[to:])) {
		m.display = mathInText // 同じ行に、ほかの要素がある
		return !util.IsSpace(raw[from+2])
	}
	return true
}

// markGitHub は、GitHub が文字のまま出す数式と、書いたとおりには渡さない数式に、目印を付ける（IMP-146）。Markdown の文と違い、
// 先に Markdown として読まれないので、変わるのは独立した行の、行の終わりの `\\` だけである（` ```math ` と同じ）。
func (p htmlPlace) markGitHub(m *mathInline, raw, tex []byte, key string) {
	if m.display == mathOwnLineAll {
		markGitHubTeX(m, key, addBreaks(tex), tex)
	} else if p.isGitHubText(m, raw) {
		from, to := m.outer()
		shown := html.UnescapeString(string(bytes.ReplaceAll(raw[from:to], []byte("\n"), []byte(" "))))
		m.SetAttributeString(attrDataMathGitHub, []byte(key+":"+shown))
	}
}

// isGitHubText は、文の中の数式を、GitHub が文字のまま出すかを返す。文字の決まりは Markdown の文と同じ（isGitHubText。mathgithub.go）。
func (p htmlPlace) isGitHubText(m *mathInline, raw []byte) bool {
	if p.kept || !p.searched {
		return true
	}
	if m.code {
		return false
	}
	from, to := m.outer()
	if from > 0 && bytes.IndexByte([]byte(" \t\n("), raw[from-1]) < 0 {
		return true
	}
	if m.mark == 2 {
		if util.IsSpace(raw[from+2]) || bytes.IndexByte(raw[from+2:to-2], '$') >= 0 {
			return true
		}
	} else if to < len(raw) && util.IsPunct(raw[to]) && raw[to] == raw[to-2] {
		return true
	}
	return bytes.Contains(raw[from:to], []byte(`\begin{`))
}

// htmlTextLines は、続いた文字 raw を行に分ける。goldmark の段落と同じく、行の頭の空白と、最後の行の終わりの空白を落とす。
func htmlTextLines(raw []byte) *text.Segments {
	const blank = " \t\r\n"
	lines := text.NewSegments()
	stop := len(bytes.TrimRight(raw, blank))
	for at := 0; at < stop; {
		next := stop
		if i := bytes.IndexByte(raw[at:stop], '\n'); i >= 0 {
			next = at + i + 1
		}
		if start := next - len(bytes.TrimLeft(raw[at:next], blank)); start < next {
			lines.Append(text.NewSegment(start, next))
		}
		at = next
	}
	return lines
}
