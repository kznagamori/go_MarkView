package main

import (
	"slices"
	"strings"
	"testing"
)

// testGrounds は、入れ物の地の色（DSP-275）。判定の側とは別にリテラルで書く（UT-031）。
var testGrounds = map[string]string{
	"light/indigo": "#ffffff", "light/emerald": "#ffffff", "light/rose": "#ffffff", "light/amber": "#ffffff", "light/midnight": "#e0f2fe",
	"dark/indigo": "#0d1117", "dark/emerald": "#0d1117", "dark/rose": "#0d1117", "dark/amber": "#0d1117", "dark/midnight": "#0d1117",
}

// TestCheckDiagramStyle_Container は、色を選んだ図の入れ物の地の判定を検証する（UT-835 のケース 46・47。根拠: MD-092, FR-073 /
// IMP-235, DSP-275。4.336.0。BUG-245）。合格する側（ケース 45）は TestCheckDiagramStyle が見る。
func TestCheckDiagramStyle_Container(t *testing.T) {
	container := func(f *styleFigure, ground string) *styleBox {
		return &f.Boxes[slices.IndexFunc(f.Boxes, func(b styleBox) bool { return b.Fill == ground })]
	}
	remove := func(ground string) func(*styleFigure) {
		return func(f *styleFigure) {
			f.Boxes = slices.DeleteFunc(f.Boxes, func(b styleBox) bool { return b.Fill == ground })
		}
	}
	tests := []struct {
		name, stage, figure string
		mutate              func(*styleFigure)
		want                string
	}{
		{"46 サブグラフの地が無い", "light/emerald", "flowchart", remove("#ffffff"), "入れ物の地 #ffffff（枠 #059669）が無い"},
		{"46 複合状態の地が無い", "dark/midnight", "stateDiagram", remove("#0d1117"), "入れ物の地 #0d1117（枠 #38bdf8）が無い"},
		{"46 Midnight の Light の名前空間の地が無い", "light/midnight", "classDiagram", remove("#e0f2fe"), "入れ物の地 #e0f2fe（枠 #0284c7）が無い"},
		{"46 塗りが透けている", "dark/rose", "classDiagram", func(f *styleFigure) { container(f, "#0d1117").Alpha = 99 }, "入れ物の地 #0d1117（枠 #fda4af）が無い"},
		{"46 Dark で Light の地の色", "dark/amber", "stateDiagram", func(f *styleFigure) { container(f, "#0d1117").Fill = "#ffffff" }, "入れ物の地 #0d1117（枠 #fcd34d）が無い"},
		{"46 サブグラフの枠が線の色でない", "light/indigo", "flowchart", func(f *styleFigure) { container(f, "#ffffff").Stroke = "#4f46e5" }, "入れ物の地 #ffffff（枠 #6366f1）が無い"},
		{"47 影の付いた部品に塗りが無い（BUG-245 の形）", "light/emerald", "flowchart", func(f *styleFigure) { f.Hollow = 1 }, "影の付いた部品のうち 1 個に塗りが無い"},
		{"47 入れ物の無い図でも見る", "dark/indigo", "sequenceDiagram", func(f *styleFigure) { f.Hollow = 2 }, "影の付いた部品のうち 2 個に塗りが無い"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okStyle()
			tt.mutate(figureAt(t, &got, tt.stage, tt.figure))

			failures := checkDiagramStyle(got)
			if !strings.Contains(strings.Join(failures, "\n"), tt.want) {
				t.Errorf("失敗 = %q\nwant %q を挙げること", failures, tt.want)
			}
			for _, f := range failures {
				if !strings.Contains(f, tt.stage) || !strings.Contains(f, tt.figure) {
					t.Errorf("変えていない図まで落ちた: %s", f)
				}
			}
		})
	}
}
