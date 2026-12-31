package main

import "testing"

// markerLinesOK は、正しい実装の結果（どちらの表示でも同じ）。
func markerLinesOK() []markerLine {
	return []markerLine{{Text: "fenced", Line: true}, {Text: "nested", Line: true, Offset: 0.4}, {Text: "raw code", Line: true}, {Text: "raw text", Line: true}}
}

// TestCheckMarkerLines は UT-826 のケース 49〜53 を検証する（根拠: MD-022, NFR-061 / DSP-250, BR-054。BUG-192）。
func TestCheckMarkerLines(t *testing.T) {
	change := func(i int, f func(*markerLine)) []markerLine {
		lines := markerLinesOK()
		f(&lines[i])
		return lines
	}
	tests := []struct {
		name  string
		lines []markerLine
		want  string
	}{
		{"正しい結果", markerLinesOK(), ""},
		{"ちょうど 1px のずれは通す", change(1, func(m *markerLine) { m.Offset, m.Indent = -1, 1 }), ""},
		{"49 印を置く行が無ければ落ちる", change(0, func(m *markerLine) { m.Line = false }), `コード "fenced" の器の先頭に、項目の印を置く行が無い`},
		{"49 中が文字だけの生の pre でも落ちる", change(3, func(m *markerLine) { m.Line = false }), `コード "raw text" の器の先頭に、項目の印を置く行が無い`},
		{"50 器が切り取れば落ちる", change(2, func(m *markerLine) { m.Clips = true }), `コード "raw code" の器が、項目の印を切り取る`},
		{"51 印の高さがずれれば落ちる", change(1, func(m *markerLine) { m.Offset = 3 }), `コード "nested" の印の高さが、1 行目の文字と 3.0px ずれている`},
		{"52 コードが右へずれれば落ちる", change(0, func(m *markerLine) { m.Indent = 420.5 }), `コード "fenced" が、器の左端から 420.5px ずれている`},
		{"53 1 つも無ければ落ちる（何も見ないまま通らない）", nil, "リストの項目の中のコードが 0 個"},
		{"53 並びが違えば落ちる", change(0, func(m *markerLine) { m.Text = "" }), `リストの項目の中のコードが ""（"fenced" を期待）`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkMarkerLines(set, githubStage{Markers: tt.lines})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// itemMarksOK は、正しい実装の結果（どちらの表示でも同じ）。
func itemMarksOK() []itemMark {
	return []itemMark{
		{Text: "生 HTML の前の項目の文字 項目の中の生 HTML"}, {Text: "強調 を含む項目の文字 もう 1 つの生 HTML"},
		{Text: "raw code"}, {Text: "raw text"},
		{Text: "table", Out: true}, {Text: "wrapped", Out: true}, {Text: "no table"}, {Text: "captiontext first"},
	}
}

// TestCheckItemMarks は UT-826 のケース 63〜66 を検証する（根拠: MD-022, NFR-061 / DSP-121, BR-054。BUG-209）。
func TestCheckItemMarks(t *testing.T) {
	change := func(i int, f func(*itemMark)) []itemMark {
		marks := itemMarksOK()
		f(&marks[i])
		return marks
	}
	tests := []struct {
		name  string
		marks []itemMark
		want  string
	}{
		{"正しい結果", itemMarksOK(), ""},
		{"63 表の前の目印が場所を取れば落ちる", change(4, func(m *itemMark) { m.Out = false }), `表から始まる項目 "table" の目印が、場所を取っている`},
		{"64 入れ子で、包んだ表でも落ちる", change(5, func(m *itemMark) { m.Out = false }), `表から始まる項目 "wrapped" の目印が、場所を取っている`},
		{"65 表の無い項目の目印まで外せば落ちる", change(6, func(m *itemMark) { m.Out = true }), `表から始まらない項目 "no table" の目印が、場所を取っていない`},
		{"65 表の前に文字がある項目でも落ちる", change(7, func(m *itemMark) { m.Out = true }), `表から始まらない項目 "captiontext first" の目印が、場所を取っていない`},
		{"66 1 つも無ければ落ちる（何も見ないまま通らない）", nil, "リストの項目の中の目印が 0 個"},
		{"66 並びが違えば落ちる", change(2, func(m *itemMark) { m.Text = "" }), `目印のある項目が ""（"raw code" を期待）`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkItemMarks(set, githubStage{ItemMarks: tt.marks})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// itemHeadsOK は、正しい実装の結果。印の行を下げる長さだけが、表示で違う。
func itemHeadsOK(on bool) itemHeads {
	drops := []float64{0, 26, 25}
	if on {
		drops = []float64{0, 24, 25}
	}
	return itemHeads{Drops: drops, Figures: itemFiguresOK(), Heads: []itemHead{
		{Text: "table", Kind: "table", Made: true}, {Text: "wrapped", Kind: "table", Made: true}, {Text: "captiontext first", Kind: "text", Made: true},
		{Text: "after empty", Kind: "text", Made: true}, {Text: "", Kind: "rule", Made: true},
	}}
}

// TestCheckItemHeads は UT-826 のケース 67〜72 を検証する（根拠: MD-022, NFR-061 / DSP-121, BR-054。BUG-219）。
func TestCheckItemHeads(t *testing.T) {
	change := func(i int, f func(*itemHead)) itemHeads {
		heads := itemHeadsOK(false)
		f(&heads.Heads[i])
		return heads
	}
	measured := itemHeadsOK(false)
	measured.Measured = "table"
	tests := []struct {
		name  string
		heads itemHeads
		want  string
	}{
		{"正しい結果", itemHeadsOK(false), ""},
		{"67 表から始まる項目に行が出なければ落ちる", change(0, func(h *itemHead) { h.Made = false }), `項目 "table" に、要るエンジンでも印の行が出ない`},
		{"68 中身の無い要素の後ろの文字でも落ちる", change(3, func(h *itemHead) { h.Made = false }), `項目 "after empty" に、要るエンジンでも印の行が出ない`},
		{"69 水平線だけの項目でも落ちる", change(4, func(h *itemHead) { h.Made = false }), `項目 "" に、要るエンジンでも印の行が出ない`},
		{"70 要らないエンジンで行を足せば落ちる", change(1, func(h *itemHead) { h.Idle = true }), `項目 "wrapped" に、要らないエンジンで印の行を足している`},
		{"71 測定が Chromium で足すと決めれば落ちる", measured, `Chromium で、項目の印の行を足すと決めた（"table"）`},
		{"72 1 つも無ければ落ちる（何も見ないまま通らない）", itemHeads{}, "項目の頭の印が 0 個"},
		{"72 種類が違えば落ちる", change(2, func(h *itemHead) { h.Kind = "table" }), `項目の頭の印が "captiontext first" の "table"（"captiontext first" の "text" を期待）`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkItemHeads(set, githubStage{ItemHeads: tt.heads})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// TestCheckItemDrops は UT-826 のケース 73〜75 を検証する（根拠: MD-022, NFR-061 / DSP-121, BR-054。BUG-223）。
func TestCheckItemDrops(t *testing.T) {
	tests := []struct {
		name  string
		on    bool
		drops []float64
		want  string
	}{
		{"正しい結果（既定の表示）", false, []float64{0, 26, 25}, ""},
		{"正しい結果（GitHub view）", true, []float64{0, 24, 25}, ""},
		{"73 1 行目が 2 行の表で下げなければ落ちる", false, []float64{0, 0, 25}, "1 行目が 2 行の表で、印の行を 0.0px 下げている（25.6px を期待）"},
		{"73 1.6px 足りなくても落ちる", false, []float64{0, 24, 25}, "1 行目が 2 行の表で、印の行を 24.0px 下げている"},
		{"74 水平線の後ろの表で下げなければ落ちる", true, []float64{0, 24, 0}, "水平線の後ろの表で、印の行を 0.0px 下げている（25.0px を期待）"},
		{"75 文字 1 行の表で下げれば落ちる", false, []float64{2, 26, 25}, "1 行目が文字 1 行の表で、印の行を 2.0px 下げている（0.0px を期待）"},
		{"75 測っていなければ落ちる（何も見ないまま通らない）", false, nil, "印の行を下げた長さが 0 個（3 個を期待）"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkItemDrops(set, githubStage{On: tt.on, ItemHeads: itemHeads{Drops: tt.drops}})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// itemFiguresOK は、正しい実装の結果（どちらの表示でも同じ）。
func itemFiguresOK() []itemFigure {
	const line = `"Noto Sans" / 16px / 25.6px`
	return []itemFigure{
		{Kind: "mermaid", Line: true, Look: line, Text: line},
		{Kind: "plantuml", Line: true, Look: line, Text: line},
		{Kind: "wavedrom", Line: true, Look: line, Text: line},
	}
}

// TestCheckItemFigures は UT-826 のケース 85〜88 を検証する（根拠: MD-022 / DSP-250, BR-054。BUG-249）。
func TestCheckItemFigures(t *testing.T) {
	change := func(i int, f func(*itemFigure)) []itemFigure {
		figures := itemFiguresOK()
		f(&figures[i])
		return figures
	}
	tests := []struct {
		name    string
		figures []itemFigure
		want    string
	}{
		{"正しい結果", itemFiguresOK(), ""},
		{"85 行が無ければ落ちる（BUG-249 の形）", change(0, func(f *itemFigure) { f.Line = false }), "mermaid の図から始まる項目に、項目の印を置く行が無い"},
		{"86 書体が等幅のままなら落ちる", change(1, func(f *itemFigure) { f.Look = `"Liberation Mono" / 16px / 25.6px` }), `plantuml の図から始まる項目の印の行が "\"Liberation Mono\" / 16px / 25.6px"`},
		{"86 行の高さが違っても落ちる", change(2, func(f *itemFigure) { f.Look = `"Noto Sans" / 16px / 30px` }), "wavedrom の図から始まる項目の印の行が"},
		{"87 図が下がれば落ちる", change(0, func(f *itemFigure) { f.Shift = 1 }), "図を 1.0px、項目の高さを 0.0px 変えている"},
		{"87 項目が低くなっても落ちる", change(2, func(f *itemFigure) { f.Grow = -5.7 }), "図を 0.0px、項目の高さを -5.7px 変えている"},
		{"87 ちょうど 0.1px は通す", change(1, func(f *itemFigure) { f.Shift, f.Grow = 0.1, -0.1 }), ""},
		{"88 1 つも無ければ落ちる（何も見ないまま通らない）", nil, "図から始まる項目が 0 個"},
		{"88 並びが違えば落ちる", change(0, func(f *itemFigure) { f.Kind = "wavedrom" }), `図から始まる項目が "wavedrom"（"mermaid" を期待）`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkItemFigures(set, githubStage{ItemHeads: itemHeads{Figures: tt.figures}})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
