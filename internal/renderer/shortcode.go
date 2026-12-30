package renderer

import (
	"bytes"
	"html"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark-emoji/definition"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// 本ファイルは、絵文字のショートコード（`:tada:`）を替えるかどうかの決まりと、Markdown の文字への当て方を持つ（IMP-147。MD-051）。
// HTML の中（`<td>:tada:</td>`）は emojihtml.go。
//
// **読みながら絵文字にしない**（4.208.0。BUG-147）。goldmark-emoji の構文解析器は `:` を見つけたその場で替えるので、前の文字も、
// 後から分かる要素の区切りも見られず、`祝:tada:` を替え、`:partly\_sunny:` を替えなかった。GitHub は変換し終えた HTML の文字を
// 見て決めるので、こちらも木ができてから、続いた文字ごとに決める。goldmark-emoji は名前の表だけを使う。

// shortcodePattern は `:名前:` の形。GitHub と同じく、ASCII の英数字と `_` `+` `-` だけを名前と読む（知らない名前も含む）。
var shortcodePattern = regexp.MustCompile(`:([a-zA-Z0-9_+-]+):`)

// shortcodes は、名前から絵文字を引く表。
var shortcodes = sync.OnceValue(func() definition.Emojis { return definition.Github() })

// asciiSpaces は、続いた文字の頭にあるとき、無いものとして扱う空白（改行しない空白と全角の空白は入れない）。
const asciiSpaces = " \t\n\r\f\v"

// shortcodeEmoji は、名前 name の絵文字を返す。表に無い名前（GitHub だけの画像 `:octocat:` もここに入る）と、字の無いものは偽。
func shortcodeEmoji(name string) (string, bool) {
	e, ok := shortcodes().Get(name)
	if !ok || !e.IsUnicode() {
		return "", false
	}
	return string(e.Unicode), true
}

// shortcodeHit は、替えるショートコード 1 つ。位置はコロンを含む。
type shortcodeHit struct {
	start, stop int
	name, emoji string
}

// findShortcodes は、1 つの続いた文字 s の中の、替えるショートコードを返す。
//
// **替えるかどうかは、最初の `:名前:`（知らない名前も含む）の前だけで決まる**: 何も無いか、空白だけか、半角空白で終わるなら、s の
// 中のすべてを替える（2 つ目から後ろは前を見ない）。そうでなければ 1 つも替えない。奇妙だが、GitHub の公開ファイル 216 件の
// 2,199 か所のすべてがこのとおりだった（MD-051）。
func findShortcodes(s string) []shortcodeHit {
	m := shortcodePattern.FindStringSubmatchIndex(s)
	if m == nil {
		return nil
	}
	if before := s[:m[0]]; strings.Trim(before, asciiSpaces) != "" && !strings.HasSuffix(before, " ") {
		return nil
	}
	var hits []shortcodeHit
	for at := 0; m != nil; m = shortcodePattern.FindStringSubmatchIndex(s[at:]) {
		h := shortcodeHit{start: at + m[0], stop: at + m[1], name: s[at+m[2] : at+m[3]]}
		var ok bool
		if h.emoji, ok = shortcodeEmoji(h.name); ok {
			hits = append(hits, h)
			at = h.stop
		} else {
			at = h.stop - 1 // 閉じのコロンは、次の名前の開きになりうる
		}
	}
	return hits
}

var kindShortcode = ast.NewNodeKind("Shortcode")

// shortcode は、絵文字に替えたショートコード。
type shortcode struct {
	ast.BaseInline

	name, emoji string
	span        Span // 前処理の後の本文の上の綴り（コロンと、エスケープの記号を含む）
}

func (n *shortcode) Kind() ast.NodeKind { return kindShortcode }

func (n *shortcode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Name": n.name, "Emoji": n.emoji}, nil)
}

// shortcodeExtension は絵文字のショートコードを登録する（IMP-111）。
type shortcodeExtension struct {
	plain parser.Parser // 数式を守らずに読む構文解析器（findOpenCode）
}

func (e shortcodeExtension) Extend(md goldmark.Markdown) {
	// 裸の URL（88。リンクの前後で文字が分かれる）と Alerts（75。印の行が除かれる）の後、見出し（100。名前と字を読む）の前
	md.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(shortcodeTransformer(e), 92)))
	md.Renderer().AddOptions(gmrenderer.WithNodeRenderers(util.Prioritized(shortcodeRenderer{}, 500)))
}

type shortcodeRenderer struct{}

func (shortcodeRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(kindShortcode, func(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(node.(*shortcode).emoji)
		}
		return ast.WalkContinue, nil
	})
}

// shortcodeTransformer は、読み終えた構文木の文字の中のショートコードを、絵文字のノードに替える。
type shortcodeTransformer struct {
	plain parser.Parser
}

func (t shortcodeTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	(&shortcoder{source: reader.Source(), plain: t.plain, pc: pc}).visit(doc)
}

// shortcoder は構文木を文書の順に 1 回だけ辿る。
type shortcoder struct {
	source []byte
	plain  parser.Parser
	pc     parser.Context
	tags   skipTags // 段落の中に書いた生 HTML の <code> などの中か
}

// visit は n の子を辿り、続けて並ぶ文字のノードをまとめて replace に渡す。**続いた文字の区切りは、HTML にしたときの要素の区切り**
// である（タグ・注釈・リンク・コード・数式・強制改行）。**文字で出すタグ（tagfilter）は要素にならないので、区切らずに、続いた文字に
// 入れる**（4.292.0。BUG-217）。
func (t *shortcoder) visit(n ast.Node) {
	switch n.Kind() {
	case ast.KindImage, ast.KindCodeSpan, kindBareLink:
		return // 代替テキストは属性の値になり、GitHub は替えない。コードと裸の URL の中も替えない
	}
	if n.Type() == ast.TypeBlock {
		t.tags = skipTags{}
	}

	var run []ast.Node // *ast.Text か、文字で出すタグの *ast.RawHTML
	flush := func() {
		t.replace(run)
		run = nil
	}
	for c := n.FirstChild(); c != nil; {
		next := c.NextSibling()
		switch v := c.(type) {
		case *ast.Text:
			run = append(run, v)
			if v.HardLineBreak() {
				flush() // <br> で分かれる
			}
		case *ast.RawHTML:
			if isFilteredTag(v.Segments.Value(t.source), 0) {
				run = append(run, v)
				break
			}
			flush()
			t.tags.read(rawTagToken(v, t.source))
		default:
			flush()
			t.visit(c)
		}
		c = next
	}
	flush()
}

// inOpenCode は、文字のノード n が、前のブロックから続く code・pre・tt の中かを返す（4.238.0。BUG-168。tt は 4.279.0）。範囲は、替える
// ショートコードが初めて見つかったときに求め、数式と同じ所で求めたものを使う（findOpenCode）。
func (t *shortcoder) inOpenCode(n *ast.Text) bool {
	findOpenCode(n.Parent(), t.source, t.plain, t.pc)
	return inOpenCode(n.Segment.Start, t.pc) || inOpenTT(n.Segment.Start, t.pc)
}

// replace は、続いた文字 run の中のショートコードを絵文字のノードに替える。
//
// **どれを替えるかは run の全体で決め、替えるのは文字のノードの中だけとする。** `:名前:` は `<` を含まないので、文字で出すタグを
// またがない。タグの属性の中のものは替えない。
func (t *shortcoder) replace(run []ast.Node) {
	if t.tags.keepsShortcode() || !slices.ContainsFunc(run, t.mayHaveShortcode) {
		return
	}

	type part struct {
		*textRun
		from int // 全体の中の始まり
	}
	var (
		all   []byte
		parts []part
	)
	for len(run) > 0 {
		if tag, ok := run[0].(*ast.RawHTML); ok {
			all = append(all, html.UnescapeString(string(tag.Segments.Value(t.source)))...)
			run = run[1:]
			continue
		}
		var texts []*ast.Text
		for len(run) > 0 {
			n, ok := run[0].(*ast.Text)
			if !ok {
				break
			}
			texts, run = append(texts, n), run[1:]
		}
		r := newTextRun(texts, t.source)
		parts = append(parts, part{r, len(all)})
		all = append(all, r.text...)
	}

	hits := findShortcodes(string(all))
	if len(hits) == 0 || t.inOpenCode(parts[0].nodes[0]) {
		return
	}
	for _, p := range parts {
		var inside []shortcodeHit
		for ; len(hits) > 0 && hits[0].start < p.from+len(p.text); hits = hits[1:] {
			if h := hits[0]; h.start >= p.from {
				h.start, h.stop = h.start-p.from, h.stop-p.from
				inside = append(inside, h)
			}
		}
		p.emojify(inside)
	}
}

// emojify は、r の文字のノードを、hits を絵文字のノードにした並びに置き換える。
func (r *textRun) emojify(hits []shortcodeHit) {
	if len(hits) == 0 {
		return
	}
	first := r.nodes[0]
	parent, from := first.Parent(), 0
	insert := func(nodes ...ast.Node) {
		for _, n := range nodes {
			parent.InsertBefore(parent, first, n)
		}
	}
	for _, h := range hits {
		insert(r.slice(from, h.start)...)
		n := &shortcode{name: h.name, emoji: h.emoji, span: Span{Start: r.at[h.start], Stop: r.sourceStop(h.stop)}}
		n.SetPos(n.span.Start)
		insert(n)
		from = h.stop
	}
	insert(r.slice(from, len(r.text))...)
	for _, n := range r.nodes {
		parent.RemoveChild(parent, n)
	}
}

// mayHaveShortcode は、n が文字のノードで、コロン（文字参照で書いたものを含む）がありうるかを返す（無い文字を解かないため。
// NFR-011）。
func (t *shortcoder) mayHaveShortcode(n ast.Node) bool {
	v, ok := n.(*ast.Text)
	return ok && bytes.ContainsAny(v.Segment.Value(t.source), ":&")
}
