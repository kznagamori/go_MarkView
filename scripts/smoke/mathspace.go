package main

import (
	"fmt"
	"slices"
	"strings"
)

// mathSpace は、空きを書いた数式 1 つの、MathML の空き（IMP-232。BUG-225）。
type mathSpace struct {
	TeX    string   `json:"tex"`    // KaTeX が残したソース
	Spaces []string `json:"spaces"` // MathML の空きの要素（mspace）の幅の並び
	Width  float64  `json:"width"`  // MathML の幅（px）
}

// spaceSample は、空きを書いた数式 1 つの、正しい描き方。
type spaceSample struct {
	tex    string
	spaces []string
	gap    float64 // GitHub view で、空きの無い数式（一覧の先頭）より広い幅（px）
}

// smokeMathSpaces は testdata/smoke.md の、空きを書いた数式の並び。**人が書いた値**（UT-031）。
//
// `\,`・`\:`・`\;`・`\!` の幅は、GitHub の公開ページで見た値。`\mkern` の 4 つは、KaTeX が同じ形（要素の外の文字）で出す残りの空きで、
// GitHub の丸め方（小数 3 桁）で書いた。負の空きは、WebView が 0 として描く（GitHub の実物も、同じ要素を同じ WebView に描かせている）。
var smokeMathSpaces = []spaceSample{
	{tex: `pq`},
	{`p\,q`, []string{"0.167em"}, 2.7},
	{`p\:q`, []string{"0.222em"}, 3.6},
	{`p\;q`, []string{"0.278em"}, 4.4},
	{`p\!q`, []string{"-0.167em"}, 0},
	{`p\mkern1mu q`, []string{"0.056em"}, 0.9},
	{`p\mkern-1mu q`, []string{"-0.056em"}, 0},
	{`p\mkern-4mu q`, []string{"-0.222em"}, 0},
	{`p\mkern-5mu q`, []string{"-0.278em"}, 0},
	{`p\quad q`, []string{"1em"}, 16},
	{`p\,q\;q`, []string{"0.167em", "0.278em"}, -1}, // ```math のもの。字の数が違うので、幅は見ない
}

// maxMathGapOffset は、空きの幅のずれの受け入れる大きさ（px）。**いちばん狭い空き（0.9px）より小さくする**——消えていても通らないように。
const maxMathGapOffset = 0.8

// checkMathSpaces は、数式の中の空きが、WebView の描ける要素で置かれていることを見る（IMP-232）。KaTeX の MathML の出力は、空きを要素の
// 外の文字のまま置き、WebView はそれを無視する。loose は、そのような文字の残っている数式の TeX（文書のすべての数式を見る）。
func checkMathSpaces(set *failureSet, stage githubStage) {
	for i, tex := range stage.Loose {
		set.add(fmt.Sprintf("数式 %q の MathML に、要素の外の文字が残っている（WebView が無視する。IMP-232）", tex), i)
	}

	if len(stage.Spaces) != len(smokeMathSpaces) {
		set.add(fmt.Sprintf("空きを書いた数式が %d 個（%d 個を期待）", len(stage.Spaces), len(smokeMathSpaces)), 0)
		return
	}
	for i, got := range stage.Spaces {
		want := smokeMathSpaces[i]
		gap := got.Width - stage.Spaces[0].Width
		switch {
		case got.TeX != want.tex:
			set.add(fmt.Sprintf("空きを書いた数式の並びが違う: %q（%q を期待）", got.TeX, want.tex), i)
		case !slices.Equal(got.Spaces, want.spaces):
			set.add(fmt.Sprintf("数式 %q の空きが [%s]（[%s] を期待。IMP-232）", got.TeX, strings.Join(got.Spaces, " "), strings.Join(want.spaces, " ")), i)
		case stage.On && want.gap >= 0 && (gap < want.gap-maxMathGapOffset || gap > want.gap+maxMathGapOffset):
			set.add(fmt.Sprintf("数式 %q の空きの幅が %.1fpx（%.1fpx を期待。DSP-024）", got.TeX, gap, want.gap), i)
		}
	}
}
