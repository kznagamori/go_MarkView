package main

import (
	"slices"
	"testing"
)

// UT-834: 表示スケールを変えたときの Mermaid のラベルの判定（BR-054, MD-080, UI-012, IMP-231。BUG-083・BUG-082・BUG-218）。
// 期待値は人が書いたリテラル（UT-031）。
func TestCheckScaledLabels(t *testing.T) {
	wrapped := scaledLabel{Width: 200, Height: 72, Text: 200, TextHeight: 72}
	short := scaledLabel{Width: 20, Height: 24, Text: 20, TextHeight: 24}
	word := scaledLabel{Width: 130, Height: 21, Text: 130, TextHeight: 21}

	keys := scaledLabel{Width: 120, Height: 84, Text: 118, TextHeight: 84}
	code := scaledLabel{Width: 220, Height: 42, Text: 220, TextHeight: 42, Over: 0.2}

	// 14 の図がすべて正しく描けた結果。ケースごとに作り直す（スライスを共有させない）。
	ok := func() scaleReport {
		r := scaleReport{DPR: 1.75, Diagrams: []scaledResult{
			{SVG: 1, Scale: 1, Title: "Titled flowchart", Labels: []scaledLabel{wrapped, wrapped, short}},
			{SVG: 1, Scale: 1, Title: "Titled states", Labels: []scaledLabel{wrapped, short}},
			{SVG: 1, Scale: 1, Title: "Titled classes", Labels: []scaledLabel{short, wrapped}},
			{SVG: 1, Scale: 1, Title: "Titled entities", Labels: []scaledLabel{wrapped}},
			{SVG: 1, Scale: 1, Labels: []scaledLabel{short, wrapped}},
			{SVG: 1, Scale: 1, Title: "Titled word", Labels: []scaledLabel{word, short}},
			{SVG: 1, Scale: 1, Title: "Titled keys", Labels: []scaledLabel{keys, short, keys}, Keys: 8},
			{SVG: 1, Scale: 1, Title: "Titled code", Labels: []scaledLabel{wrapped, code}, Codes: 7},
			{SVG: 1, Scale: 0.3, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.25, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.2, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.15, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.1, Title: "Titled chain", Labels: []scaledLabel{short}},
			{SVG: 1, Scale: 0.05, Title: "Titled chain", Labels: []scaledLabel{short}},
		}}

		for i := range r.Diagrams { // 図は倍率に従わないので、200 % でも同じ大きさ
			r.Diagrams[i].Zoomed = slices.Clone(r.Diagrams[i].Labels)
		}

		return r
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
		{"6: 折り返したラベルが無い", func(r *scaleReport) {
			r.Diagrams[3].Labels, r.Diagrams[3].Zoomed = []scaledLabel{short}, []scaledLabel{short}
		}, 1},
		{"7: ラベルが 1 つも無い", func(r *scaleReport) { r.Diagrams[3].Labels, r.Diagrams[3].Zoomed = nil, nil }, 1},
		{"8: 題のある正常な図が理由の表示に変わった（BUG-082）", func(r *scaleReport) {
			r.Diagrams[0] = scaledResult{Error: "Parse error"}
		}, 1},
		{"9: 題が出ていない", func(r *scaleReport) { r.Diagrams[2].Title = "" }, 1},
		{"10: ブラウザが 100 % で描いた", func(r *scaleReport) { r.DPR = 1 }, 1},
		{"11: 図の数が足りない", func(r *scaleReport) { r.Diagrams = r.Diagrams[:4] }, 1},
		{"12: 何も集めていない", func(r *scaleReport) { *r = scaleReport{} }, 1},
		{"13: 縮めた図が理由の表示に変わった", func(r *scaleReport) {
			r.Diagrams[10] = scaledResult{Error: "Parse error"}
		}, 1},
		{"14: 縮めた図の縮尺がちょうど 0.5", func(r *scaleReport) { r.Diagrams[8].Scale = 0.5 }, 0},
		{"15: 縮めた図が縮んでいない", func(r *scaleReport) { r.Diagrams[8].Scale = 0.51 }, 1},
		{"16: 切れ目の無い語が 2 行に割れ、下がはみ出した", func(r *scaleReport) { r.Diagrams[5].Labels[0].Text, r.Diagrams[5].Labels[0].TextHeight = 120, 42 }, 1},
		{"17: 文字の高さが器より 2 px だけ高い（丸めの差）", func(r *scaleReport) { r.Diagrams[5].Labels[0].TextHeight = 23 }, 0},
		{"18: 1 行の長い語が無い", func(r *scaleReport) { r.Diagrams[5].Labels = []scaledLabel{short, wrapped} }, 1},
		{"30: 倍率 200 % で、キー表記の行が器より高い（BUG-206）", func(r *scaleReport) {
			r.Diagrams[6].Zoomed[1] = scaledLabel{Width: 120, Height: 21, Text: 92, TextHeight: 38}
		}, 1},
		{"31: 倍率 200 % で測り直していない", func(r *scaleReport) { r.Diagrams[6].Zoomed = nil }, 1},
		{"32: キー表記が無い", func(r *scaleReport) { r.Diagrams[6].Keys = 0 }, 1},
		{"33: 器と同じ幅の文字が、右へ 24.5 px ずれて切れた（BUG-218）", func(r *scaleReport) { r.Diagrams[5].Labels[0].Over = 24.5 }, 1},
		{"34: 横へのはみ出しがちょうど 2 px（丸めの差）", func(r *scaleReport) { r.Diagrams[5].Labels[0].Over = 2 }, 0},
		{"35: コードの行が増えて、下がはみ出した（BUG-218）", func(r *scaleReport) { r.Diagrams[7].Labels[0].TextHeight = 93 }, 1},
		{"36: コードが無い", func(r *scaleReport) { r.Diagrams[7].Codes = 0 }, 1},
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

// UT-834（ケース 19〜29）: 端数の位置から文書を離れるときに記録する位置の判定（FR-051, UI-012, IMP-311。BUG-136。4.197.0）。
func TestCheckScaledRecords(t *testing.T) {
	sent := func(v float64) *float64 { return &v }

	ok := func() scaleReport {
		return scaleReport{Records: []scaledRecord{
			{Shown: 258.28570556640625, Sent: sent(258)},
			{Shown: 671.4285888671875, Sent: sent(671)},
			{Shown: 1200, Sent: sent(1200)},
			{Shown: 1500.5714111328125, Sent: sent(1501)},
			{Shown: 2000, Sent: sent(2000)},
			{Shown: 2100, Sent: sent(2100)},
			{Shown: 2200, Sent: sent(2200)},
			{Shown: 2300, Sent: sent(2300)},
			{Shown: 2400, Sent: sent(2400)},
			{Shown: 2500, Sent: sent(2500)},
			{Shown: 2600, Sent: sent(2600)},
			{Shown: 2700, Sent: sent(2700)},
			{Shown: 2800, Sent: sent(2800)},
			{Shown: 2900, Sent: sent(2900)},
		}}
	}

	cases := []struct {
		name   string
		change func(*scaleReport)
		want   int // 失敗の数
	}{
		{"19: 端数の位置でも整数を渡す", func(*scaleReport) {}, 0},
		{"20: 端数のまま渡した（BUG-136）", func(r *scaleReport) { r.Records[0].Sent = sent(258.28570556640625) }, 1},
		{"21: 2 か所で端数のまま渡した（1 件にまとめる）", func(r *scaleReport) {
			r.Records[0].Sent, r.Records[3].Sent = sent(258.28570556640625), sent(1500.5714111328125)
		}, 1},
		{"22: 画面の位置とちょうど 0.5 px 違う", func(r *scaleReport) { r.Records[0] = scaledRecord{Shown: 258.5, Sent: sent(259)} }, 0},
		{"23: 画面の位置と 1 px 違う", func(r *scaleReport) { r.Records[2].Sent = sent(1201) }, 1},
		{"24: Go へ渡していない", func(r *scaleReport) { r.Records[2].Sent = nil }, 1},
		{"25: 整数を渡したが、例外を投げた", func(r *scaleReport) { r.Records[2].Error = "boom" }, 1},
		{"26: 端数の位置が 1 つも無い", func(r *scaleReport) {
			for i := range r.Records {
				r.Records[i] = scaledRecord{Shown: 100, Sent: sent(100)}
			}
		}, 1},
		{"27: Go が断ると、例外を投げる", func(r *scaleReport) { r.Refused = "cannot unmarshal" }, 1},
		{"28: recordScroll を呼べない", func(r *scaleReport) { *r = scaleReport{RecordError: "navigate.js を読めない"} }, 1},
		{"28: 記録はそろったが、その後で止まった", func(r *scaleReport) { r.RecordError = "boom" }, 1},
		{"29: 記録の数が足りない・何も無い", func(r *scaleReport) { r.Records = slices.Clone(r.Records[:13]) }, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := ok()
			c.change(&r)
			if got := checkScaledRecords(r); len(got) != c.want {
				t.Errorf("失敗が %d 件（%d 件を期待）: %v", len(got), c.want, got)
			}
		})
	}

	if got := checkScaledRecords(scaleReport{}); len(got) != 1 {
		t.Errorf("29: 何も集めていないのに、失敗が %d 件（1 件を期待）: %v", len(got), got)
	}
}
