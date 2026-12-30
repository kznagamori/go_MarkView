package renderer

import (
	"bytes"
	"crypto/rand"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// このファイルは、脚注の体裁のクラス（footnotes・footnote-ref・footnote-backref）を、脚注の記法（MD-050）から作った要素に
// だけ残す（MD-072, IMP-111, IMP-116。BUG-179）。
//
// 書き手が `<ol class="footnotes">` のように書いても、GitHub は書き手の class を使わない。書き手は MarkView の出力と同じ綴りも
// 書けるので、綴りでは見分けられない。**脚注の記法から作った要素には、名前の前に印の付いたクラスを出し、サニタイズは印の
// 付いた名前だけを通す。** 印はサニタイズの後に取り除く（dropFootnoteMark）。

// footnoteMark は、脚注の体裁のクラスの名前の前に付ける印。書き手が書けない乱数にする。引用符を閉じ忘れた属性の値に飲み込まれて
// も形が変わらないよう、エスケープされない文字だけで作る（noscriptMark と同じ）。
var footnoteMark = "mv-" + strings.ToLower(rand.Text()) + "-"

// footnoteExtension は goldmark の脚注の拡張（MD-050）に、印の付いたクラスを出させる。
type footnoteExtension struct{}

func (footnoteExtension) Extend(m goldmark.Markdown) {
	// 戻りリンクの記号は goldmark 既定の U+21A9 + U+FE0E（異体字セレクタ付き）ではなく、GitHub と同じ U+21A9 単独にする。
	// セレクタが付くと白黒の記号として描かれ、GitHub の色付きの矢印と見た目が変わる（MD-002）。
	//
	// id には文書の接頭辞を付ける（MD-050, AR-053）。goldmark はこの値を id 属性と相互リンクの href（#user-content-fn:1）の
	// 両方に付ける。
	extension.NewFootnote(
		extension.WithFootnoteBacklinkHTML("&#x21a9;"),
		extension.WithFootnoteIDPrefix(DocumentIDPrefix),
		extension.WithFootnoteLinkClass(footnoteMark+"footnote-ref"),
		extension.WithFootnoteBacklinkClass(footnoteMark+"footnote-backref"),
	).Extend(m)
	// 一覧の器のクラスは goldmark の設定で変えられない。既定の描画器（優先度 500）より小さい値で上書きする
	m.Renderer().AddOptions(gmrenderer.WithNodeRenderers(util.Prioritized(footnoteListRenderer{}, 400)))
}

// footnoteListRenderer は脚注の一覧の器を書く。クラスの印のほかは、goldmark の既定の出力と同じ。
type footnoteListRenderer struct{}

func (footnoteListRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(extast.KindFootnoteList, func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(`<div class="` + footnoteMark + `footnotes" role="doc-endnotes">` + "\n<hr>\n<ol>\n")
		} else {
			_, _ = w.WriteString("</ol>\n</div>\n")
		}
		return ast.WalkContinue, nil
	})
}

// dropFootnoteMark は、サニタイズを通った後の出力から印を取り除く。クラスの値のほかに、引用符を閉じ忘れた属性の値の中にも
// 現れるので、場所を選ばない。
func dropFootnoteMark(sanitized []byte) []byte {
	if !bytes.Contains(sanitized, []byte(footnoteMark)) {
		return sanitized
	}
	return bytes.ReplaceAll(sanitized, []byte(footnoteMark), nil)
}
