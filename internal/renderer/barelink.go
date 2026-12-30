package renderer

// このファイルは、Markdown の文字の中の裸の URL とメールアドレスを自動リンクにする（IMP-138, MD-070。4.163.0。BUG-093）。
// ここは構文木のノード・行内の構文解析器・描画器を持つ。始まりと終わりの決まりは barelinkscan.go、読み終えた構文木の変換は
// barelinktree.go、生 HTML と Front Matter の中は barelinkhtml.go。
//
// goldmark の Linkify は使わない。始まるのが空白と `* _ ~ (` の後ろだけで、`：https://…` も `（https://…）` も
// リンクにならず、終わりは正規表現が ASCII しか受け付けないことに頼っていた。
//
// **GitHub view のための広い範囲は、構文木を分けずに span で囲んで残す**（linkRange）。`GitHub view` の切り替えは文書を
// 読み直さない（IMP-269）ため、Go は 1 つの HTML に両方の範囲を書き、フロントエンドが見せ方を替える。

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// attrDataLinkGitHub は、GitHub がリンクにする綴り（既定の表示より広いもの）を持つ span の目印（IMP-120）。
const attrDataLinkGitHub = "data-link-github"

var (
	kindBareLink  = ast.NewNodeKind("BareLink")
	kindLinkRange = ast.NewNodeKind("LinkRange")
)

// bareLink は裸の URL かメールアドレスのリンク。子は文字のノード（ast.Text）だけで、見える文字もソース上の位置もそこにある。
type bareLink struct {
	ast.BaseInline

	prefix  string // 開く URL の、書かれた文字の前に足すもの（`http://` / `mailto:` / 空）
	written []byte // 見える文字（data-link の値。IMP-120）
}

func (n *bareLink) Kind() ast.NodeKind { return kindBareLink }

func (n *bareLink) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Written": string(n.written)}, nil)
}

// linkRange は、GitHub が 1 つのリンクにする範囲。最初の子が既定の表示の bareLink で、残りがその後ろの文字
// （既定の表示ではリンクにしないものは、bareLink が無い）。
type linkRange struct {
	ast.BaseInline
}

// newLinkRange は範囲を作る。written は GitHub のリンクの文字（目印の値。書かれたとおりのリンク先でもある）。
//
// **目印の鍵が無くても作る**（4.208.0。BUG-147）。span は書き出さないが、絵文字のショートコードを替えるかは続いた文字ごとに決まる
// （IMP-147）ので、文字の区切りが鍵の有無で変わると、位置の特定（Visible。鍵なし）が画面と食い違う。
func newLinkRange(key string, written []byte, pos int) *linkRange {
	n := &linkRange{}
	if key != "" {
		n.SetAttributeString(attrDataLinkGitHub, append([]byte(key+":"), written...))
	}
	n.SetPos(pos)
	return n
}

func (n *linkRange) Kind() ast.NodeKind { return kindLinkRange }

func (n *linkRange) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// bareLinkExtension は裸の URL の自動リンクを登録する（IMP-111）。
type bareLinkExtension struct{}

func (bareLinkExtension) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(
		// 強調（500）とリンクの後でよい（goldmark の Linkify と同じ所）
		parser.WithInlineParsers(util.Prioritized(bareLinkParser{}, 998)),
		// 数式と図のブロックの差し替え（80〜87）と Alerts（75）の後、見出し（100）の前
		parser.WithASTTransformers(util.Prioritized(bareLinkTransformer{}, 88)),
	)
	md.Renderer().AddOptions(gmrenderer.WithNodeRenderers(util.Prioritized(bareLinkRenderer{}, 500)))
}

// wideLinksKey は、読むときに見つけた広い範囲（[]wideLink）を、変換ごとに parser.Context へ置く鍵。
var wideLinksKey = parser.NewContextKey()

// githubLinksKey は、既定の表示の終わりを当てず、GitHub の範囲だけをリンクにするか（bool。TOML の Front Matter の本文。
// IMP-125, IMP-138。BUG-099）を parser.Context へ置く鍵。
var githubLinksKey = parser.NewContextKey()

// wideLink は、GitHub のリンクが既定の表示より広いもの。位置は本文の上の位置。
type wideLink struct {
	node        *bareLink // 既定の表示のリンク。既定ではリンクにしないものは nil
	start, full int
}

// bareLinkParser は 1 段目の URL（`http://`・`https://`・`www.`）を読む。メールは変換（bareLinkTransformer）で探す。
//
// **読みながらリンクにするのは、URL の中の `_` や `*` を書式と取り違えないためである**（`https://example.com/__init__.py`）。
type bareLinkParser struct{}

// Trigger は `:`（`://` の頭）と、`www.` が始まってよい文字（空白は行の頭を含む）。
func (bareLinkParser) Trigger() []byte { return []byte{':', ' ', '*', '_', '~', '('} }

func (bareLinkParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	if pc.IsInLinkLabel() {
		return nil // リンクの文字の中。リンクにならなかった角括弧の中は、2 段目が見る
	}
	line, seg := block.PeekLine()
	source := block.Source()
	githubOnly, _ := pc.Get(githubLinksKey).(bool)
	// 前の URL の、GitHub の範囲の中なら、その範囲だけを見て、既定の表示のリンクだけを作る（広い範囲は入れ子にしない）
	stop, short := seg.Stop, false
	if wides, _ := pc.Get(wideLinksKey).([]wideLink); len(wides) > 0 {
		if w := wides[len(wides)-1]; w.start <= seg.Start && seg.Start < w.full {
			stop, short = w.full, true
		}
	}

	if line[0] == ':' {
		// `:` の前の英字は、もう文字のノードとして親に付いている。同じノードの中だけを戻る
		prev, ok := parent.LastChild().(*ast.Text)
		if !ok || prev.Segment.Stop != seg.Start {
			return nil
		}
		base := prev.Segment.Start
		hit, ok := schemeLink(source[base:stop], seg.Start-base, short)
		if !ok {
			return nil
		}
		if githubOnly {
			hit = hit.githubOnly()
		}
		n := newParsedLink(parent, pc, source, base, hit)
		if n == nil {
			return nil
		}
		if prev.Segment = prev.Segment.WithStop(base + hit.start); prev.Segment.IsEmpty() {
			parent.RemoveChild(parent, prev)
		}
		block.Advance(base + hit.stop - seg.Start)
		return n
	}

	at := 0
	if bytes.IndexByte([]byte(" \t*_~("), line[0]) >= 0 {
		at = 1
	} else if prev := block.PrecendingCharacter(); !isWWWLead(prev) {
		return nil // 行の頭ではなく、コードや生 HTML のタグの直後（2 段目が見る）
	}
	if at > stop-seg.Start {
		return nil
	}
	hit, ok := wwwLink(line[:stop-seg.Start], at, short)
	if !ok {
		return nil
	}
	if githubOnly {
		hit = hit.githubOnly()
	}
	n := newParsedLink(parent, pc, source, seg.Start, hit)
	if n == nil {
		return nil
	}
	if at > 0 {
		ast.MergeOrAppendTextSegment(parent, seg.WithStop(seg.Start+at))
	}
	block.Advance(hit.stop)
	return n
}

// isWWWLead は、1 段目の `www.` が始まってよい直前の文字か（空白と `* _ ~ (`）を返す。
func isWWWLead(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', '*', '_', '~', '(':
		return true
	}
	return false
}

// newParsedLink は hit（base からの位置）の既定の表示のリンクを作り、GitHub の範囲が広ければ控える。既定の表示では
// リンクにしないものは nil（範囲だけを控える）。
//
// 範囲の決め方（githubLinksKey）は、呼び出し側が hit に当ててある。
func newParsedLink(parent ast.Node, pc parser.Context, source []byte, base int, hit linkHit) ast.Node {
	var n *bareLink
	if hit.stop > hit.start {
		n = &bareLink{prefix: hit.prefix}
		n.SetPos(base + hit.start)
		for _, s := range cellSegments(parent, source, base+hit.start, base+hit.stop) {
			t := ast.NewTextSegment(s)
			t.SetRaw(true) // 文字参照もエスケープも解かない（GitHub と同じ。リンクの文字は綴りのまま）
			n.AppendChild(n, t)
			n.written = append(n.written, s.Value(source)...)
		}
	}
	if hit.full > hit.stop {
		wides, _ := pc.Get(wideLinksKey).([]wideLink)
		pc.Set(wideLinksKey, append(wides, wideLink{node: n, start: base + hit.start, full: base + hit.full}))
	}
	if n == nil {
		return nil
	}
	return n
}

// cellSegments は [start, stop) の区間を返す。表のセルの中なら、`\|` の `\` を除いて分ける（GitHub はセルを切り分けるときに
// `\|` を `|` にするため、URL に `\` が入らない）。
func cellSegments(parent ast.Node, source []byte, start, stop int) []text.Segment {
	var segs []text.Segment
	if parent.Kind() == extast.KindTableCell {
		for i := bytes.Index(source[start:stop], []byte(`\|`)); i >= 0; i = bytes.Index(source[start:stop], []byte(`\|`)) {
			if i > 0 {
				segs = append(segs, text.NewSegment(start, start+i))
			}
			start += i + 1
		}
	}
	return append(segs, text.NewSegment(start, stop))
}

// bareLinkRenderer は bareLink と linkRange を書き出す。
type bareLinkRenderer struct{}

func (bareLinkRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(kindBareLink, renderBareLink)
	reg.Register(kindLinkRange, renderLinkRange)
}

func renderBareLink(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</a>")
		return ast.WalkContinue, nil
	}
	n := node.(*bareLink)
	_, _ = w.WriteString(`<a href="`)
	_, _ = w.Write(bareLinkHref(n.prefix, n.written))
	_ = w.WriteByte('"')
	gmhtml.RenderAttributes(w, n, gmhtml.LinkAttributeFilter)
	_ = w.WriteByte('>')
	return ast.WalkContinue, nil
}

// bareLinkHref は href の値（URL として、属性の値としてエスケープしたもの）を返す。
func bareLinkHref(prefix string, written []byte) []byte {
	return util.EscapeHTML(util.URLEscape(append([]byte(prefix), written...), false))
}

func renderLinkRange(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if len(node.Attributes()) == 0 {
		return ast.WalkContinue, nil // 目印の鍵が無い
	}
	if !entering {
		_, _ = w.WriteString("</span>")
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString("<span")
	gmhtml.RenderAttributes(w, node, nil)
	_ = w.WriteByte('>')
	return ast.WalkContinue, nil
}
