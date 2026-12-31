package main

import "slices"

// GitHub の見た目で、URL を付けたノードの枠が 1 色であることの検査（UT-835 のケース 30〜33。MD-080, DSP-024, IMP-231。BUG-236。
// 4.322.0）。
//
// **Dark で見る。** Light では、どのノードの枠も 1 色なので、違いが出ない（UT-816 は Light だけを見る）。

// nodeFrame は、Mermaid の箱 1 つの枠。Stroke は #rrggbb か、グラデーションなら frameGradient。
type nodeFrame struct {
	Link   bool   `json:"link"` // URL を付けたノード（a の中）か
	Stroke string `json:"stroke"`
}

const frameGradient = "gradient"

// linkFrameColors は、URL を付けたノードを持つ図の、GitHub の見た目での枠の色（偽が Light、真が Dark。文書の順）。**人が書いた
// リテラルにする**（UT-031）。classDef の図の 1 つ目は、書き手が枠の色を決めたノード。themeVariables の図は、図の書いた色になる
// ——決め打ちの色で塗る実装は、ここで落ちる。
var linkFrameColors = map[string]map[bool][]string{
	"classDef":       {false: {"#7a3e00", "#9370db"}, true: {"#7a3e00", "#cccccc"}},
	"themeVariables": {false: {"#7a3e00"}, true: {"#7a3e00"}},
}

// linkFrames は、GitHub の設定と GitHub view の両方で、枠の色を見る。
func (j *styleJudge) linkFrames(dark bool, at func(string) []styleFigure) {
	for _, stage := range []string{stageGitHub, stageView} {
		for i, d := range styleDiagrams {
			want, ok := linkFrameColors[d.Name]
			if !ok {
				continue
			}
			add := func(format string, args ...any) { j.add(stageName(dark, stage), d.Name, format, args...) }

			var linked, plain []string
			for _, frame := range at(stage)[i].Frames {
				if frame.Link {
					linked = append(linked, frame.Stroke)
				} else {
					plain = append(plain, frame.Stroke)
				}
			}
			switch {
			case len(linked) == 0 || len(plain) == 0:
				add("URL を付けたノードの枠が %d 個・ほかの枠が %d 個（どちらも 1 個以上を期待。検査が何も見ていない）", len(linked), len(plain))
				continue
			case !slices.Equal(linked, want[dark]):
				add("URL を付けたノードの枠が %v（%v を期待。GitHub では 1 色。MD-080, DSP-024, IMP-231）", linked, want[dark])
			}
			if dark && !slices.Contains(plain, frameGradient) {
				add("URL の無いノードの枠が、グラデーションでない（%v。GitHub は Dark で濃淡を付ける。DSP-024）", plain)
			}
		}
	}
}
