package main

// このファイルは、描画スモークの github 部のうち、GitHub の図のページに合わせた 2 つ（ラベルのタグ・図の枠の高さ）の判定を
// 持つ（UT-816 のケース 15〜17。MD-080, IMP-231, DSP-024, DSP-270。4.160.0。BUG-091）。4.168.0 で、文字を測るときの書体の
// 判定を外した（Mermaid 13 は SVG で測らない）。
//
// **ラベルのタグは、同梱の Mermaid の内部に頼る**（HTML のラベルを、いつ・どこへ差し込むか）。資産の自動更新（BR-043）で
// それが変わったら、ここで分かるようにする。

import (
	"fmt"
	"slices"
	"strings"
)

// frameSize は Mermaid の図 1 つの、器（.mermaid-rendered）と SVG の高さ（px）。
type frameSize struct {
	Holder float64 `json:"holder"`
	SVG    float64 `json:"svg"`
}

// githubLabelTags は GitHub の図のページが描いた後に通す HTML の要素（lazy.js の GITHUB_LABEL_TAGS と同じ。IMP-231）。
var githubLabelTags = []string{"a", "b", "blockquote", "br", "dd", "div", "dl", "dt", "em", "h1", "h2", "h3", "h4", "h5", "h6",
	"hr", "i", "li", "ul", "ol", "p", "pre", "span", "strike", "strong", "table", "tbody", "td", "tfoot", "th", "thead", "tr"}

// githubMinFrame は GitHub view の図の器の最小の高さ（DSP-270）。
const (
	githubMinFrame = 180
	frameSlack     = 0.5
)

// checkGitHubMermaid は 1 つの時点の 2 つを判定する（**空なら合格**）。
func checkGitHubMermaid(stage githubStage) []string {
	var failures []string

	if stage.On {
		var extra []string
		for _, tag := range stage.Labels {
			if !slices.Contains(githubLabelTags, tag) {
				extra = append(extra, tag)
			}
		}
		if len(extra) > 0 {
			failures = append(failures, "Mermaid のラベルに、GitHub が落とす要素が残っている: "+strings.Join(extra, ", "))
		}

		small := false
		for i, f := range stage.Frames {
			if f.SVG < githubMinFrame {
				small = true
			}
			if f.Holder+frameSlack < githubMinFrame || f.Holder+frameSlack < f.SVG {
				failures = append(failures, fmt.Sprintf("Mermaid の図 %d の器の高さが %.1fpx（図 %.1fpx。最低 %dpx）", i, f.Holder, f.SVG, githubMinFrame))
			}
		}
		if !small {
			failures = append(failures, fmt.Sprintf("高さが %dpx 未満の Mermaid の図が無い（器の最小の高さを見られない）", githubMinFrame))
		}
	} else if !slices.Contains(stage.Labels, "u") {
		failures = append(failures, "既定の表示で Mermaid のラベルに u が無い（検査の文書に無いか、既定の表示でもタグを落としている）")
	}

	return failures
}
