package renderer

// このファイルは、Front Matter の器に入れる `GitHub view` のための 2 つ（IMP-125, MD-073。4.160.0。BUG-092）を持つ。
//
// GitHub は、別名を使った YAML を表にせずエラーと原文で出し、TOML は読まずに本文の Markdown として出す。MarkView の
// 既定の表示は今までどおり表にし（利用者の判断）、`GitHub view` の間だけ GitHub と同じに見せる。**見せるかを決めるのは
// フロントエンド**であり（IMP-268, IMP-269）、Go は両方を器に入れておく（切り替えで文書を読み直さない）。

import (
	"bytes"

	emoji "github.com/yuin/goldmark-emoji"
	yaml "go.yaml.in/yaml/v3"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

// yamlHasAlias は、読める YAML の木に別名のノード（`*name`。`<<: *name` を含む）があるかを返す。読めなければ偽。
//
// **錨（`&name`）だけでは真にしない**——GitHub（Ruby の Psych）が拒むのは別名を読むときである。別名の先はたどらない
// （たどると、何重にも広げる入力で止まらない）。木は書かれたとおりの大きさなので、行きがけに 1 度ずつ見るだけでよい。
func yamlHasAlias(body []byte) bool {
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return false
	}
	stack := []*yaml.Node{&doc}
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
func newBodyMarkdown() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
			extension.Strikethrough,
			extension.TaskList,
			bareLinkExtension{},
			emoji.Emoji,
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
// `GitHub view` でしか見せないので、既定の表示の範囲に分けておく必要が無い。生 HTML の中の URL もここで済ませる——器ごと通る
// Render の linkHTMLText は既定の表示の範囲で見るが、済んだものは a の中か、リンクにならない文字なので変わらない。
func renderFrontMatterBody(md goldmark.Markdown, fm *frontMatter) []byte {
	if md == nil || fm == nil || fm.Format != "toml" {
		return nil
	}
	pc := parser.NewContext()
	pc.Set(githubLinksKey, true)
	var b bytes.Buffer
	b.WriteString(`<div class="front-matter-body">`)
	if err := md.Convert(fm.Text, &b, parser.WithContext(pc)); err != nil {
		return nil
	}
	b.WriteString("</div>")
	return linkHTML(b.Bytes(), "", true)
}
