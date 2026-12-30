package renderer

import (
	"github.com/yuin/goldmark/ast"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// strongRenderer は強調（`*` と `**`）を書く。goldmark の既定の出力との違いは、**太字のすぐ内側の太字のタグを出さない**ことだけ
// （MD-025, IMP-111。4.283.0。BUG-208）。GitHub（cmark-gfm）と同じで、`**外 **内** 外**` は 1 つの太字になる。
//
// 見るのはすぐ外側だけである。間にリンクや斜体があるものと、生 HTML の `<strong>` は、GitHub もそのまま出す。構文木は変えない
// （書き換えの位置（IMP-121）と見える文字（IMP-123）は、今までどおり 2 つの太字として数える）。
type strongRenderer struct{}

func (strongRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindEmphasis, func(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
		level := node.(*ast.Emphasis).Level
		tag := "em>"
		if level == 2 {
			if p, ok := node.Parent().(*ast.Emphasis); ok && p.Level == 2 {
				return ast.WalkContinue, nil
			}
			tag = "strong>"
		}
		if entering {
			_, _ = w.WriteString("<" + tag)
		} else {
			_, _ = w.WriteString("</" + tag)
		}
		return ast.WalkContinue, nil
	})
}
