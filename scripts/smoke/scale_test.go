package main

import "testing"

// UT-834: 表示スケールを変えたときの Mermaid のラベルの判定（BR-054, MD-080, UI-012, IMP-231。BUG-083・BUG-082）。
// 期待値は人が書いたリテラル（UT-031）。
func TestCheckScaledLabels(t *testing.T) {
	wrapped := scaledLabel{Width: 200, Height: 72, Text: 200, TextHeight: 72}
	short := scaledLabel{Width: 20, Height: 24, Text: 20, TextHeight: 24}
	word := scaledLabel{Width: 130, Height: 21, Text: 130, TextHeight: 21}

	// 12 の図がすべて正しく描けた結果。ケースごとに作り直す（スライスを共有させない）。
	ok := func() scaleReport {
		return scaleReport{DPR: 1.75, Diagrams: []scaledResult{
			{SVG: 1, Scale: 1, Title: "Titled flowchart", Labels: []scaledLabel{wrapped, wrapped, short}},
			{SVG: 1, Scale: 1, Title: "Titled states", Labels: []scaledLabel{wrapped, short}},
			{SVG: 1, Scale: 1, Title: "Titled classes", Labels: []scaledLabel{short, wrapped}},
			{SVG: 1, Scale: 1, Title: "Titled entities", Labels: []scaledLabel{wrapped}},
			{SVG: 1, Scale: 1, Labels: []scaledLabel{short, wrapped}},
			{SVG: 1, Scale: 1, Title: "Titled word", Labels: []scaledLabel{word, short}},
			{SVG: 1, Scale: 0.3, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.25, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.2, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.15, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.1, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.05, Title: "Titled chain", Labels: []scaledLabel{short}},
		}}
	}

	cases := []struct {
		name   string
		change func(*scaleReport)
		want   int // 失敗の数
	}{
		{"1: すべて折り返して、切れていない", func(*scaleReport) {}, 0},
		{"2: ラベルの文字が切れている", func(r *scaleReport) { r.Diagrams[0].Labels[0] = scaledLabel{Width: 200, Height: 24, Text: 560} }, 1},
		{"3: 2 つの図で切れている", func(r *scaleReport) {
			r.Diagrams[1].Labels[0] = scaledLabel{Width: 200, Height: 24, Text: 560}
			r.Diagrams[4].Labels[1] = scaledLabel{Width: 200, Height: 24, Text: 560}
		}, 2},
		{"4: 文字の幅が器より 2 px だけ広い（丸めの差）", func(r *scaleReport) { r.Diagrams[0].Labels[0].Text = 202 }, 0},
		{"5: 文字の幅が器より 2 px を超えて広い", func(r *scaleReport) { r.Diagrams[0].Labels[0].Text = 202.5 }, 1},
		{"6: 折り返したラベルが無い", func(r *scaleReport) { r.Diagrams[3].Labels = []scaledLabel{short} }, 1},
		{"7: ラベルが 1 つも無い", func(r *scaleReport) { r.Diagrams[3].Labels = nil }, 1},
		{"8: 題のある正常な図が理由の表示に変わった（BUG-082）", func(r *scaleReport) {
			r.Diagrams[0] = scaledResult{Error: "Parse error"}
		}, 1},
		{"9: 題が出ていない", func(r *scaleReport) { r.Diagrams[2].Title = "" }, 1},
		{"10: ブラウザが 100 % で描いた", func(r *scaleReport) { r.DPR = 1 }, 1},
		{"11: 図の数が足りない", func(r *scaleReport) { r.Diagrams = r.Diagrams[:4] }, 1},
		{"12: 何も集めていない", func(r *scaleReport) { *r = scaleReport{} }, 1},
		{"13: 縮めた図が理由の表示に変わった", func(r *scaleReport) {
			r.Diagrams[8] = scaledResult{Error: "Parse error"}
		}, 1},
		{"14: 縮めた図の縮尺がちょうど 0.5", func(r *scaleReport) { r.Diagrams[6].Scale = 0.5 }, 0},
		{"15: 縮めた図が縮んでいない", func(r *scaleReport) { r.Diagrams[6].Scale = 0.51 }, 1},
		{"16: 切れ目の無い語が 2 行に割れ、下がはみ出した", func(r *scaleReport) { r.Diagrams[5].Labels[0].Text, r.Diagrams[5].Labels[0].TextHeight = 120, 42 }, 1},
		{"17: 文字の高さが器より 2 px だけ高い（丸めの差）", func(r *scaleReport) { r.Diagrams[5].Labels[0].TextHeight = 23 }, 0},
		{"18: 1 行の長い語が無い", func(r *scaleReport) { r.Diagrams[5].Labels = []scaledLabel{short, wrapped} }, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := ok()
			c.change(&r)
			if got := checkScaledLabels(r); len(got) != c.want {
				t.Errorf("失敗が %d 件（%d 件を期待）: %v", len(got), c.want, got)
			}
		})
	}
}
