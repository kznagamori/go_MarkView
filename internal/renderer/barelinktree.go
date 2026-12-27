package renderer

// このファイルは、読み終えた構文木に、GitHub の広い範囲の囲みと、メールアドレスと 2 段目の URL のリンクを加える AST 変換を持つ
// （IMP-138。4.163.0。BUG-093）。ノードの型と行内の構文解析器は barelink.go。

import (
	"bytes"
	"slices"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// bareLinkTransformer は、読み終えた構文木に、GitHub の広い範囲の span と、メールと 2 段目のリンクを加える。
type bareLinkTransformer struct{}

func (bareLinkTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	t := &bareLinker{source: reader.Source()}
	t.githubOnly, _ = pc.Get(githubLinksKey).(bool)
	t.key, _ = pc.Get(refKeyKey).(string)
	wides, _ := pc.Get(wideLinksKey).([]wideLink)
	t.wides = slices.SortedFunc(slices.Values(wides), func(a, b wideLink) int { return a.start - b.start })
	t.visit(doc, false)
}

// bareLinker は構文木を文書の順に 1 回だけ辿る。
type bareLinker struct {
	source []byte
	key    string     // 目印の鍵。空なら、広い範囲のノードは作るが、目印の付いた span を書き出さない（newLinkRange）
	wides  []wideLink // まだ囲んでいない広い範囲（位置の順）
	tags   skipTags

	githubOnly bool // 2 段目のリンクも GitHub の範囲だけにする（githubLinksKey）
}

// visit は n の子を辿り、広い範囲を囲み、続けて並ぶ文字のノードをまとめて link に渡す。inRange は linkRange の中か。
func (t *bareLinker) visit(n ast.Node, inRange bool) {
	switch n.Kind() {
	case ast.KindLink, ast.KindImage, ast.KindCodeSpan, kindBareLink:
		return // 中の文字をリンクにしない
	}
	if n.Type() == ast.TypeBlock {
		t.tags = skipTags{}
	}

	var run []*ast.Text
	for c := n.FirstChild(); c != nil; {
		if w, ok := t.takeWide(c); ok && !inRange {
			if v, ok := c.(*ast.Text); ok && w.start > v.Segment.Start {
				front := ast.NewTextSegment(v.Segment.WithStop(w.start))
				n.InsertBefore(n, v, front)
				v.Segment = v.Segment.WithStart(w.start)
				run = append(run, front)
			}
			t.link(run, inRange)
			run = nil
			box := t.wrap(c, w)
			t.visit(box, true)
			c = box.NextSibling()
			continue
		}
		next := c.NextSibling()
		if v, ok := c.(*ast.Text); ok {
			run = append(run, v)
			c = next
			continue
		}
		t.link(run, inRange)
		run = nil
		if raw, ok := c.(*ast.RawHTML); ok {
			t.tags.read(rawTagToken(raw, t.source))
		} else {
			t.visit(c, inRange)
		}
		c = next
	}
	t.link(run, inRange)
}

// takeWide は、c が次の広い範囲の頭（そのリンクか、頭を含む文字）なら、その範囲を取り出す。通り過ぎた範囲（数式などに
// 差し替わって木に無いもの）は捨てる。
func (t *bareLinker) takeWide(c ast.Node) (wideLink, bool) {
	from, to := c.Pos(), 0
	if v, ok := c.(*ast.Text); ok {
		from, to = v.Segment.Start, v.Segment.Stop
	} else if c.Kind() != kindBareLink {
		return wideLink{}, false
	}
	for len(t.wides) > 0 && t.wides[0].start < from {
		t.wides = t.wides[1:]
	}
	if len(t.wides) == 0 {
		return wideLink{}, false
	}
	w := t.wides[0]
	if (w.node != nil && c != ast.Node(w.node)) || (w.node == nil && w.start >= to) {
		return wideLink{}, false
	}
	t.wides = t.wides[1:]
	return w, true
}

// wrap は first から w の範囲の終わりまでを linkRange で囲み、それを返す。**範囲にかかる要素（途中で終わらない太字など）の
// 手前で止める**——構文木を組み替えずに表せるのは、丸ごと入る要素までである（GitHub では記号ごとリンクの文字になる。
// MD-003 の 2 つ目の表）。
func (t *bareLinker) wrap(first ast.Node, w wideLink) ast.Node {
	parent := first.Parent()
	var written []byte
	for _, s := range cellSegments(parent, t.source, w.start, w.full) {
		written = append(written, s.Value(t.source)...)
	}
	box := newLinkRange(t.key, written, w.start)
	parent.InsertBefore(parent, first, box)

	at := w.start
	for c := first; c != nil && at < w.full; {
		next := c.NextSibling()
		switch n := c.(type) {
		case *ast.Text:
			if n.Segment.Start >= w.full {
				return box
			}
			if n.Segment.Stop > w.full || n.SoftLineBreak() || n.HardLineBreak() {
				// 残り（改行の印を持つもの）を外に置く
				stop := min(n.Segment.Stop, w.full)
				box.AppendChild(box, ast.NewTextSegment(n.Segment.WithStop(stop)))
				n.Segment = n.Segment.WithStart(stop)
				return box
			}
			at = n.Segment.Stop
		case *ast.RawHTML, *ast.AutoLink:
			return box // `<` で終わる
		default:
			stop := lastTextStop(c)
			if stop > w.full {
				return box
			}
			at = max(at, stop)
		}
		box.AppendChild(box, c)
		c = next
	}
	return box
}

// lastTextStop は n の子孫の文字のノードの、最も後ろの終わりの位置を返す（無ければ 0）。
func lastTextStop(n ast.Node) int {
	stop := 0
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if v, ok := c.(*ast.Text); ok && entering {
			stop = max(stop, v.Segment.Stop)
		}
		return ast.WalkContinue, nil
	})
	return stop
}

// link は続けて並ぶ文字のノード run の中の、メールと 2 段目の URL をリンクにする。
func (t *bareLinker) link(run []*ast.Text, inRange bool) {
	if len(run) == 0 {
		return
	}
	r := newTextRun(run, t.source)
	if bytes.IndexByte(r.text, '@') < 0 && !mayHaveURL(r.text) {
		return
	}

	// GitHub では、メールのリンクが先にでき、残りの文字を 2 段目が見る
	hits := emailLinks(r.text)
	if !t.tags.skip() {
		mails := hits
		hits = nil
		from := 0
		for _, m := range mails {
			hits = append(append(hits, htmlLinksIn(r.text, from, m.start)...), m)
			from = m.stop
		}
		hits = append(hits, htmlLinksIn(r.text, from, len(r.text))...)
	}
	if len(hits) == 0 {
		return
	}
	if t.githubOnly {
		for i := range hits {
			hits[i] = hits[i].githubOnly()
		}
	}

	parent := run[0].Parent()
	for _, n := range r.build(hits, 0, len(r.text), t.key, !inRange) { // 前の URL の範囲の中なら、範囲を入れ子にしない
		parent.InsertBefore(parent, run[0], n)
	}
	for _, n := range run {
		parent.RemoveChild(parent, n)
	}
}

// htmlLinksIn は、[from, to) を 1 つの文字のノードとして 2 段目のリンクを探す（位置は b の上の位置で返す）。
func htmlLinksIn(b []byte, from, to int) []linkHit {
	shift := func(hits []linkHit) {
		for i := range hits {
			hits[i].start, hits[i].stop, hits[i].full = hits[i].start+from, hits[i].stop+from, hits[i].full+from
		}
	}
	hits := htmlLinks(b[from:to], 0, false)
	for _, h := range hits {
		shift(h.inner)
	}
	shift(hits)
	return hits
}

// textRun は続けて並ぶ文字のノードと、その見える文字（文字参照とエスケープを解いたもの）。
type textRun struct {
	nodes []*ast.Text
	text  []byte
	ends  []int // nodes[i] の文字（改行の印は \n 1 つ）の、text の中の終わり
	at    []int // text の 1 バイトごとの、ソースの上の始まり
	done  int   // slice で使い終えたノードの数（slice は前から順に呼ぶ）
}

func newTextRun(nodes []*ast.Text, source []byte) *textRun {
	r := &textRun{nodes: nodes}
	for _, n := range nodes {
		runes, spans := decodeText(n.Segment.Value(source), n.Segment.Start)
		for i, c := range runes {
			before := len(r.text)
			r.text = append(r.text, string(c)...)
			for range len(r.text) - before {
				r.at = append(r.at, spans[i].Start)
			}
		}
		if n.SoftLineBreak() || n.HardLineBreak() {
			r.text = append(r.text, '\n')
			r.at = append(r.at, n.Segment.Stop)
		}
		r.ends = append(r.ends, len(r.text))
	}
	return r
}

// build は [from, to) を、hits をリンクにしたノードの並びにする。wide が真なら、広い範囲を linkRange で囲む。
func (r *textRun) build(hits []linkHit, from, to int, key string, wide bool) []ast.Node {
	var out []ast.Node
	for _, h := range hits {
		out = append(out, r.slice(from, h.start)...)
		var nodes []ast.Node
		if h.stop > h.start {
			n := &bareLink{prefix: h.prefix, written: slices.Clone(r.text[h.start:h.stop])}
			n.SetPos(r.at[h.start])
			for _, c := range r.slice(h.start, h.stop) {
				n.AppendChild(n, c)
			}
			nodes = append(nodes, n)
		}
		nodes = append(nodes, r.build(h.inner, h.stop, h.full, key, false)...)
		if wide && h.full > h.stop {
			box := newLinkRange(key, r.text[h.start:h.full], r.at[h.start])
			for _, c := range nodes {
				box.AppendChild(box, c)
			}
			nodes = []ast.Node{box}
		}
		out = append(out, nodes...)
		from = h.full
	}
	return append(out, r.slice(from, to)...)
}

// slice は [from, to) の文字のノードを作り直す。改行の印は、その \n を含む側に付ける。**前から順に呼ぶ**（使い終えた
// ノードを読み飛ばす）。
func (r *textRun) slice(from, to int) []ast.Node {
	var out []ast.Node
	for i := r.done; i < len(r.nodes); i++ {
		n, lo, hi := r.nodes[i], 0, r.ends[i]
		if i > 0 {
			lo = r.ends[i-1]
		}
		if hi <= from {
			r.done = i + 1
			continue
		}
		if lo >= to {
			break
		}
		a, z := max(from, lo), min(to, hi)
		if a >= z {
			continue
		}
		seg := n.Segment
		if a < len(r.at) {
			seg = seg.WithStart(max(seg.Start, r.at[a]))
		}
		if z < hi {
			seg = seg.WithStop(r.at[z])
		}
		t := ast.NewTextSegment(seg)
		if z == hi {
			t.SetSoftLineBreak(n.SoftLineBreak())
			t.SetHardLineBreak(n.HardLineBreak())
		}
		out = append(out, t)
	}
	return out
}

// sourceStop は、text の stop バイト目の手前の文字の、ソースの上の終わりを返す。
func (r *textRun) sourceStop(stop int) int {
	if i, _ := slices.BinarySearch(r.ends, stop); stop == r.ends[i] {
		return r.nodes[i].Segment.Stop
	}
	return r.at[stop]
}

// rawTagToken は行の中の生 HTML のタグを読む。
func rawTagToken(n *ast.RawHTML, source []byte) (html.TokenType, html.Token) {
	z := html.NewTokenizer(bytes.NewReader(n.Segments.Value(source)))
	tt := z.Next()
	return tt, z.Token()
}
