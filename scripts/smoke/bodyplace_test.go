package main

import (
	"slices"
	"testing"
)

// okBodyPlace は、期待どおりの置き場所を返す（UT-844 のケース 1）。行番号の列の幅は 49 px とする。
func okBodyPlace() bodyPlaceReport {
	const none = "0px 0px"
	return bodyPlaceReport{
		Imported: true,
		Column:   49,
		Written:  []string{"linenumbers", "markdown-frame"},
		Places: []bodyPlace{
			{Width: 1300, Left: 112, Right: 1188, Margins: none},
			{Width: 1300, Comments: true, Left: 112, Right: 1188, Margins: none},
			{Width: 1300, Lines: true, Left: 112, Right: 1188, Margins: none},
			{Width: 1300, Lines: true, Comments: true, Left: 112, Right: 1188, Margins: none},
			{Width: 1115, Left: 19.5, Right: 1095.5, Margins: none},
			{Width: 1115, Comments: true, Left: 7, Right: 1083, Margins: none},
			{Width: 1115, Lines: true, Left: 49, Right: 1115, Margins: none},
			{Width: 1115, Lines: true, Comments: true, Left: 49, Right: 1083, Margins: none},
			{Width: 700, Left: 0, Right: 700, Margins: none},
			{Width: 700, Comments: true, Left: 0, Right: 668, Margins: none},
			{Width: 700, Lines: true, Left: 49, Right: 700, Margins: none},
			{Width: 700, Lines: true, Comments: true, Left: 49, Right: 668, Margins: none},
			{Width: 700, Comments: true, Bar: 21, Left: 0, Right: 647, Margins: none},
		},
	}
}

// TestCheckBodyPlace は、本文の置き場所の判定を見る（UT-844。根拠: UI-050, UI-056, NFR-012, NFR-061 / IMP-202, IMP-267,
// DSP-120, DSP-130, DSP-132。BUG-240）。
func TestCheckBodyPlace(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*bodyPlaceReport)
		want   []string
	}{
		{"1 期待どおり", func(*bodyPlaceReport) {}, nil},
		{"2 端の差が 0.5 px（境界値）", func(r *bodyPlaceReport) { r.Places[0].Left = 112.5 }, nil},
		{"2 端の差が 1 px", func(r *bodyPlaceReport) { r.Places[0].Left = 113 }, []string{"幅 1300・行番号 false・コメント false・スクロールバー 0: 本文が 113.0〜1188.0 px"}},
		{"3 広い幅で、コメントペインの分だけ左へ寄る", func(r *bodyPlaceReport) { r.Places[1].Left, r.Places[1].Right = 96, 1172 },
			[]string{"幅 1300・行番号 false・コメント true・スクロールバー 0: 本文が 96.0〜1172.0 px"}},
		{"4 コメントペインの下に入る", func(r *bodyPlaceReport) { r.Places[9].Right = 700 }, []string{"本文が 0.0〜700.0 px（0.0〜668.0 を期待"}},
		{"4 スクロールバーの分を空けない", func(r *bodyPlaceReport) { r.Places[12].Right = 668 }, []string{"スクロールバー 21: 本文が 0.0〜668.0 px"}},
		{"4 行番号の列の下に入る", func(r *bodyPlaceReport) { r.Places[10].Left = 0 }, []string{"本文が 0.0〜700.0 px（49.0〜700.0 を期待"}},
		{"5 #markdown に余白がある", func(r *bodyPlaceReport) { r.Places[9].Margins = "0px 32px" }, []string{"#markdown そのものの余白が 0px 32px"}},
		{"6 #markdown にも書く", func(r *bodyPlaceReport) { r.Written = []string{"linenumbers", "markdown", "markdown-frame"} },
			[]string{"--line-col-width を書いた要素 = [linenumbers markdown markdown-frame]"}},
		{"6 #markdown-frame に書かない", func(r *bodyPlaceReport) { r.Written = []string{"linenumbers"} }, []string{"--line-col-width を書いた要素 = [linenumbers]"}},
		{"7 列の幅が 39 px（境界値）", func(r *bodyPlaceReport) {
			r.Column = 39
			for _, i := range []int{6, 7, 10, 11} {
				r.Places[i].Left = 39
			}
		}, nil},
		{"7 列の幅が 38.9 px", func(r *bodyPlaceReport) {
			r.Column = 38.9
			r.Places[6].Left, r.Places[7].Left, r.Places[10].Left, r.Places[11].Left = 39, 39, 39, 39
		},
			[]string{"行番号の列の幅が 38.9 px"}},
		{"8 組が 1 つ足りない", func(r *bodyPlaceReport) { r.Places = slices.Delete(r.Places, 12, 13) }, []string{"スクロールバー 21: 結果が無い"}},
		{"9 器が無い", func(r *bodyPlaceReport) { *r = bodyPlaceReport{Error: "#markdown-frame が無い"} }, []string{"本文の置き場所: #markdown-frame が無い"}},
		{"9 途中で止まった", func(r *bodyPlaceReport) { r.Error, r.Places = "stopped", nil }, []string{"本文の置き場所: stopped"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okBodyPlace()
			tt.mutate(&got)
			expectExactly(t, checkBodyPlace(got), tt.want)
		})
	}
}
