package main

import "testing"

// okLinkRing は、期待どおりの見え方を返す（UT-843 のケース 1）。URL を付けた Mermaid のノードと、PlantUML の文字だけのリンク。
func okLinkRing() linkRingReport {
	ringed := func(kind, name string, shapes int) ringedLink {
		return ringedLink{
			Name: name, Kind: kind, Shapes: shapes, Keyboard: true,
			Rings: 1, Own: true, Shown: true,
			Fill: "none", Stroke: "rgb(9, 105, 218)", Accent: "rgb(9, 105, 218)", Width: "2px", Effect: "non-scaling-stroke",
			Outline: "none",
		}
	}
	return linkRingReport{
		Imported: true,
		Links:    []ringedLink{ringed("mermaid", "Open URL", 1), ringed("plantuml", "file", 0)},
		Changes:  ringChanges{Placed: true, Removed: true},
		PNG:      ringPNG{Made: true},
	}
}

// TestCheckLinkRing は、図の中のリンクのフォーカスの枠の判定を見る（UT-843。BUG-237）。
func TestCheckLinkRing(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*linkRingReport)
		want   []string
	}{
		{"1 期待どおり", func(*linkRingReport) {}, nil},
		{"2 文字だけのリンクに枠が無い", func(r *linkRingReport) { r.Links[1].Rings, r.Links[1].Own = 0, false },
			[]string{`plantuml の "file": 枠が 0 個`}},
		{"3 見えない", func(r *linkRingReport) { r.Links[0].Shown = false }, []string{`mermaid の "Open URL": 枠が見えない`}},
		{"3 別のリンクの中", func(r *linkRingReport) { r.Links[0].Own = false }, []string{"枠が 1 個・リンクの中にある = false"}},
		{"4 線の色", func(r *linkRingReport) { r.Links[0].Stroke = "rgb(147, 112, 219)" }, []string{"線の色 rgb(147, 112, 219)"}},
		{"4 太さ", func(r *linkRingReport) { r.Links[0].Width = "1px" }, []string{"太さ 1px"}},
		{"4 縮尺に左右される", func(r *linkRingReport) { r.Links[0].Effect = "none" }, []string{"太さ 2px・none"}},
		{"4 塗り", func(r *linkRingReport) { r.Links[0].Fill = "rgb(0, 0, 0)" }, []string{"塗り rgb(0, 0, 0)"}},
		{"5 outline も引く", func(r *linkRingReport) { r.Links[0].Outline = "solid" }, []string{"outline（solid）も引いている"}},
		{"6 1px のずれ（境界値）", func(r *linkRingReport) { r.Links[0].Gap = 1 }, nil},
		{"6 1.6px のずれ", func(r *linkRingReport) { r.Links[0].Gap = 1.6 }, []string{"1.6 px ずれている"}},
		{"7 2 つある", func(r *linkRingReport) { r.Links[0].Rings = 2 }, []string{"枠が 2 個"}},
		{"7 離れても残る", func(r *linkRingReport) { r.Links[1].Left = 1 }, []string{"離れた後に、枠が 1 個残った"}},
		{"8 画像に入る", func(r *linkRingReport) { r.PNG.Rings = 1 }, []string{"枠の入った画像 1 枚"}},
		{"8 画像を作れない", func(r *linkRingReport) { r.PNG.Made = false }, []string{"画像にした = false"}},
		{"9 足したことを本文の変化とみなす", func(r *linkRingReport) { r.Changes.Placed = false }, []string{"Placed:false"}},
		{"9 除いたことを本文の変化とみなす", func(r *linkRingReport) { r.Changes.Removed = false }, []string{"Removed:false"}},
		{"9 本文の変化を枠とみなす", func(r *linkRingReport) { r.Changes.Text = true }, []string{"Text:true"}},
		{"9 両方の変化を枠とみなす", func(r *linkRingReport) { r.Changes.Both = true }, []string{"Both:true"}},
		{"10 Mermaid のリンクが無い", func(r *linkRingReport) { r.Links = r.Links[1:] }, []string{"Mermaid のリンクが 0 個"}},
		{"10 文字だけのリンクが無い", func(r *linkRingReport) { r.Links = r.Links[:1] }, []string{"文字だけのリンクが 0 個"}},
		{"10 :focus-visible が当たらない", func(r *linkRingReport) { r.Links[0].Keyboard = false }, []string{":focus-visible が当たっていない"}},
		{"11 読めない", func(r *linkRingReport) { *r = linkRingReport{Error: "linkring.js を読めない"} },
			[]string{"図の中のリンクの枠: linkring.js を読めない"}},
		{"11 途中で止まった", func(r *linkRingReport) { r.Error, r.Links = "stopped", nil }, []string{"図の中のリンクの枠: stopped"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okLinkRing()
			tt.mutate(&got)
			expectExactly(t, checkLinkRing(got), tt.want)
		})
	}
}
