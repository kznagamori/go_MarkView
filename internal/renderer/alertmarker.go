package renderer

// このファイルは、GitHub Alerts の種別の行（`> [!NOTE]`）を読み、段落から取り除く（IMP-112, MD-040。BUG-160）。
//
// **行を書かれたままの文字ではなく、解いた後の文字で見る。** 行の終わりには、強制改行の `\` や空白 2 つ、`<br>`、注釈の
// ような、文字としては見えないものが付き、`\[!NOTE]` のように括弧をエスケープする書き手もいる（GitHub はどれも Alert に
// する）。4.220.0 までは書かれたままの行を見ており、これらが普通の引用で出ていた。

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// alertMarker は、段落から読んだ種別の行。
type alertMarker struct {
	kind alertKind
	rest ast.Node // 本文の最初のノード（段落に残りが無ければ nil）
	stop int      // 種別の行が終わる、ソースの上の位置（rest の頭か、次の行の頭）
	same bool     // 本文が種別の行と同じ行から始まる（`> [!NOTE]<br>本文`）
}

// readAlertMarker は、段落 p の 1 行目の文字が `[!種別]` だけかを調べる（IMP-112 の判定規則 3・4）。**本文が
// あるかは見ない**（判定規則 7。hasAlertBody）。
//
// 種別の後ろの空白は、行の終わりか、段落を終わらせるタグの前なら、無いものとみなす。**`[!NOTE] <br>` の空白は落とさない**（GitHub でも
// 引用。BUG-227）——GitHub は、種別だけの段落なら前後の空白を除いて比べ、後ろに改行が続くときは、種別のすぐ後ろの改行だけを探すと見られる。
func readAlertMarker(p *ast.Paragraph, source []byte) (alertMarker, bool) {
	n, line, ended := readAlertText(p.FirstChild(), source)
	mark := strings.TrimRight(line, blankChars)
	kind, ok := alertKindOf(mark)
	if !ok {
		return alertMarker{}, false
	}
	if ended { // 行の終わりの空白は出ない（goldmark は、タブを含む 2 つ以上の空白を 1 つ残す）
		return alertMarker{kind: kind, rest: n.NextSibling(), stop: lineStop(p, n)}, true
	}
	spaced := mark != line // 種別と同じ行に、画面に出る空白があるか

	// 種別のすぐ後ろが文字でないもの。注釈は飛ばし、改行の役をするもの 1 つまでを種別の行とする
	for n != nil {
		if _, ok := n.(*ast.Text); ok {
			last, blank, ended := readAlertText(n, source)
			if strings.Trim(blank, blankChars) != "" || ended && spaced {
				return alertMarker{}, false
			}
			if ended {
				return alertMarker{kind: kind, rest: last.NextSibling(), stop: lineStop(p, last)}, true
			}
			spaced = spaced || blank != ""
			n = last
			continue
		}
		raw, ok := n.(*ast.RawHTML)
		if !ok {
			return alertMarker{}, false
		}
		switch role := alertTagRole(raw.Segments.Value(source)); role {
		case tagComment:
			n = n.NextSibling()
			continue
		case tagBreak:
			if spaced {
				return alertMarker{}, false
			}
			m := afterBreakTag(p, raw, source)
			m.kind = kind
			return m, true
		case tagBlock:
			start := raw.Segments.At(0).Start
			return alertMarker{kind: kind, rest: n, stop: start, same: true}, true
		default:
			return alertMarker{}, false
		}
	}
	// 段落に種別しか無い（あっても注釈だけ）。**空白が残るものは、GitHub の実物で確かめていないので、引用のままにする**
	return alertMarker{kind: kind, stop: p.Lines().At(p.Lines().Len() - 1).Stop}, !spaced
}

// readAlertText は、段落の頭から続く文字を、行の終わりか、文字でないノードまで読む。返す n は、行を終わらせた文字のノード
// （ended が真）か、文字でない最初のノード（無ければ nil）。
func readAlertText(n ast.Node, source []byte) (last ast.Node, line string, ended bool) {
	var raw []byte
	for ; n != nil; n = n.NextSibling() {
		t, ok := n.(*ast.Text)
		if !ok {
			break
		}
		raw = append(raw, t.Segment.Value(source)...)
		if t.SoftLineBreak() || t.HardLineBreak() {
			ended = true
			break
		}
	}
	runes, _ := decodeText(raw, 0) // バックスラッシュのエスケープと文字参照を解く（描画と同じ規則）
	return n, string(runes), ended
}

// alertKindOf は、行の文字 s がちょうど `[!種別]` なら、その種別を返す。大文字と小文字は区別しない（MD-040）。
func alertKindOf(s string) (alertKind, bool) {
	inner, ok := strings.CutPrefix(s, "[!")
	if !ok {
		return 0, false
	}
	inner, ok = strings.CutSuffix(inner, "]")
	if !ok {
		return 0, false
	}
	for i, k := range alertKinds {
		if strings.EqualFold(k.token, inner) {
			return alertKind(i), true
		}
	}
	return 0, false
}

// tagRole は、種別のすぐ後ろに書いた生 HTML の役（IMP-112 の判定規則 3 の表）。
type tagRole int

const (
	tagOther   tagRole = iota // そのほか（文字が続くのと同じに扱う）
	tagComment                // 注釈（画面に出ない）
	tagBreak                  // <br>（改行）
	tagBlock                  // 段落を終わらせるタグ
)

// paragraphClosers は、開きのタグが段落（<p>）を終わらせる要素（HTML の決まり）。**サニタイズで消える要素（<article> など）も
// 入れる**——GitHub は、段落を終わらせた後の木から種別を読む。<search> は入れない（GitHub が段落を終わらせない）。
var paragraphClosers = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true, "center": true, "details": true, "dialog": true,
	"dir": true, "div": true, "dl": true, "fieldset": true, "figcaption": true, "figure": true, "footer": true,
	"header": true, "hgroup": true, "main": true, "menu": true, "nav": true, "ol": true, "p": true, "section": true,
	"summary": true, "ul": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"dd": true, "dt": true, "form": true, "hr": true, "li": true, "listing": true, "pre": true, "table": true,
}

func alertTagRole(raw []byte) tagRole {
	z := html.NewTokenizer(bytes.NewReader(raw))
	switch z.Next() {
	case html.CommentToken:
		return tagComment
	case html.StartTagToken, html.SelfClosingTagToken:
		name, _ := z.TagName()
		if string(name) == "br" {
			return tagBreak
		}
		if paragraphClosers[string(name)] {
			return tagBlock
		}
	}
	return tagOther
}

// afterBreakTag は、種別の後ろの <br>（br）の次からを本文とする。**取り除く改行は 1 つだけ**（GitHub と同じ。`<br><br>` の
// 2 つ目は残る）。<br> のすぐ後ろの、ソースの上の改行は空白なので、行の終わりとして一緒に取り除く。
func afterBreakTag(p *ast.Paragraph, br *ast.RawHTML, source []byte) alertMarker {
	m := alertMarker{rest: br.NextSibling(), stop: br.Segments.At(br.Segments.Len() - 1).Stop}
	for ; m.rest != nil; m.rest = m.rest.NextSibling() {
		t, ok := m.rest.(*ast.Text)
		if !ok {
			break
		}
		t.Segment = t.Segment.TrimLeftSpace(source) // 本文の頭の空白は出さない（空白だけのノードに分かれていることがある）
		m.stop = t.Segment.Start
		if t.Segment.Len() > 0 || t.HardLineBreak() {
			break
		}
		if t.SoftLineBreak() {
			return alertMarker{rest: t.NextSibling(), stop: lineStop(p, t)}
		}
	}
	m.same = m.rest != nil
	return m
}

// lineStop は、ノード n を含む行の終わり（次の行の頭）を返す。
func lineStop(p *ast.Paragraph, n ast.Node) int {
	at := n.(*ast.Text).Segment.Stop
	for i := 0; i < p.Lines().Len(); i++ {
		if line := p.Lines().At(i); at < line.Stop {
			return line.Stop
		}
	}
	return p.Lines().At(p.Lines().Len() - 1).Stop
}

// stripAlertMarker は、種別の行のノードと行を段落 p から取り除く。**行の一覧も食い違わせない**——行番号の目印（IMP-129）と
// 見える文字（IMP-123）は、行の一覧の頭から位置を求める。本文が同じ行から始まるなら、その行は本文の頭から残す。
func stripAlertMarker(p *ast.Paragraph, m alertMarker) {
	for c := p.FirstChild(); c != nil && c != m.rest; {
		next := c.NextSibling()
		p.RemoveChild(p, c)
		c = next
	}
	lines := text.NewSegments()
	for i := 0; i < p.Lines().Len(); i++ {
		line := p.Lines().At(i)
		if line.Stop <= m.stop {
			continue
		}
		if line.Start < m.stop {
			line = text.NewSegment(m.stop, line.Stop)
		}
		lines.Append(line)
	}
	p.SetLines(lines)
}
