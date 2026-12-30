package renderer

// このファイルは、Front Matter の器に入れる `GitHub view` のための 3 つ（別名の印・TOML の本文・原文の後ろの空行の数。もう 1 つは frontmatterescape.go。IMP-125, MD-073。4.160.0。BUG-092）を持つ。
//
// GitHub は、別名を使った YAML を表にせずエラーと原文で出し、TOML は読まずに本文の Markdown として出す。MarkView の
// 既定の表示は今までどおり表にし（利用者の判断）、`GitHub view` の間だけ GitHub と同じに見せる。**見せるかを決めるのは
// フロントエンド**であり（IMP-268, IMP-269）、Go は両方を器に入れておく（切り替えで文書を読み直さない）。

import (
	"bytes"
	"slices"

	yaml "go.yaml.in/yaml/v3"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// yamlHasAlias は、YAML の木に別名のノード（`*name`。`<<: *name` を含む）があるかを返す。読めないもの（root が nil）は偽。
//
// **錨（`&name`）だけでは真にしない**——GitHub（Ruby の Psych）が拒むのは別名を読むときである。別名の先はたどらない
// （たどると、何重にも広げる入力で止まらない）。木は書かれたとおりの大きさなので、行きがけに 1 度ずつ見るだけでよい。
func yamlHasAlias(root *yaml.Node) bool {
	stack := []*yaml.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == nil {
			continue
		}
		if n.Kind == yaml.AliasNode {
			return true
		}
		stack = append(stack, n.Content...)
	}
	return false
}

// newBodyMarkdown は、TOML の原文を本文として描く goldmark を作る（IMP-125。4.160.0）。
//
// **GFM の拡張だけを入れる**（表・取り消し線・タスクリスト・自動リンク・絵文字）。見出しに id を付けず（アウトラインと
// アンカーに入れない。本文の見出しの id と重ならない）、目印（IMP-120）と行の目印（IMP-129）を付けず、図と数式の
// ブロックを作らない。生 HTML は本文と同じ描画器で書き出し、GFM の tagfilter を当てる（IMP-111）。安全性の担保は、
// 本文と一緒に通るサニタイズ（IMP-116）である。
func newBodyMarkdown(plain parser.Parser) goldmark.Markdown {
	return goldmark.New(
		goldmark.WithParser(newParser()), // 拡張より前に置く（置き換わるため。IMP-111）
		goldmark.WithExtensions(
			extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
			extension.Strikethrough,
			extension.TaskList,
			bareLinkExtension{},
			shortcodeExtension{plain: plain},
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(), // サニタイズ（IMP-116）と対。器ごと本文と一緒にサニタイズを通る
			gmrenderer.WithNodeRenderers(
				util.Prioritized(htmlBlockRenderer{}, 500),
				util.Prioritized(rawHTMLRenderer{}, 500),
			),
		),
	)
}

// renderFrontMatterBody は、区切りの行を含めた原文（fm.Text）を本文として描いた `div.front-matter-body` を返す。
// TOML だけ（GitHub は YAML を表にする）。描けなければ nil（器の残りは今どおり出す）。
//
// **裸の URL は、はじめから GitHub の範囲で 1 つのリンクにし、目印を付けない**（IMP-138。4.171.0。BUG-099）。この部分は
// `GitHub view` でしか見せないので、既定の表示の範囲に分けておく必要が無い。生 HTML の中の URL もここで済ませる。
//
// **開きと閉じを、この部分の中でそろえてから返す**（closeTags。IMP-125。4.175.0。BUG-111）。書き手の生 HTML をそのまま含む
// ので、そろわないまま本文の前に置くと、閉じていない注釈が本文を丸ごと飲み込み、閉じていない div が本文を隠れた器の中に入れる。
func renderFrontMatterBody(md goldmark.Markdown, fm *frontMatter) []byte {
	if md == nil || fm == nil || fm.Format != "toml" {
		return nil
	}
	pc := parser.NewContext()
	pc.Set(githubLinksKey, true)
	var b bytes.Buffer
	if err := md.Convert(fm.Text, &b, parser.WithContext(pc)); err != nil {
		return nil
	}
	closed, err := closeTags(b.Bytes())
	if err != nil {
		return nil
	}
	return linkHTML(slices.Concat([]byte(`<div class="front-matter-body">`), closed, []byte("</div>")), "", true)
}

// closeTags は HTML の断片を木に組み直して書き出す。開きと閉じがそろい、余った閉じのタグと閉じていない注釈が外へ効かない。
// 画面での見え方は変わらない（ブラウザも同じ決まりで木に組む）。サニタイズの前に使う——無害化はしない。
func closeTags(fragment []byte) ([]byte, error) {
	context := &nethtml.Node{Type: nethtml.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := nethtml.ParseFragment(bytes.NewReader(fragment), context)
	if err != nil {
		return nil, err // 入れ子が深すぎるなど。呼び出し側は、この部分だけを出さない
	}
	var out bytes.Buffer
	for _, n := range nodes {
		if err := nethtml.Render(&out, n); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}

// maxTailLines は data-tail に書く空行の数の上限（IMP-125。4.273.0）。空行だけが何万行も続く文書で、箱を際限なく伸ばさない。
const maxTailLines = 1000

// tailLines は、GitHub がエラーと一緒に出す原文に足す空行の数を返す（MD-073, IMP-125。4.273.0。BUG-199）。足すものが無ければ 0。
//
// GitHub は閉じの区切りの後ろの空行も原文に含める。空行が 1 行なら、原文の終わりの改行 1 つになって見た目は変わらないので、
// 2 行からとする。YAML だけ（TOML は、`GitHub view` では本文の文字として出す）。
func tailLines(fm *frontMatter) int {
	if fm.Format != "yaml" || fm.Tail < 2 {
		return 0
	}
	return min(fm.Tail, maxTailLines)
}

// countBlankLines は、b の頭から続く空行（空白とタブだけの行を含む）の数を返す。改行で終わらない最後の行は数えない。
func countBlankLines(b []byte) int {
	n := 0
	for {
		line, rest, ok := bytes.Cut(b, []byte("\n"))
		if !ok || len(bytes.Trim(line, " \t")) > 0 {
			return n
		}
		n, b = n+1, rest
	}
}
