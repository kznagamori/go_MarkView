package main

import (
	"fmt"
	"math"
	"slices"
)

// 本文の置き場所の検査（BR-054, E2E-109 の 29, UT-844。UI-050, UI-056, NFR-012, NFR-061, IMP-202, IMP-267, DSP-120。BUG-240。
// 4.329.0）。
//
// **行番号の列とコメントペインの分の余白は、本文を包む器（#markdown-frame）が持つ。** 書体を決めている #markdown に持たせると、
// WebKitGTK が、出し入れのたびに本文の全体の体裁を計算し直すことがある。遅くなることは Chromium では起きないので、余白の
// 持ち主と、本文の位置を見る。

// bodyPlaceReport は、本文の置き場所の事実（collectbodyplace.js）。
type bodyPlaceReport struct {
	Imported bool        `json:"imported"`
	Error    string      `json:"error"`
	Column   float64     `json:"column"`  // 行番号の列の幅（px）
	Written  []string    `json:"written"` // --line-col-width を書いた要素の id
	Places   []bodyPlace `json:"places"`
}

// bodyPlace は、1 つの組での本文の左右の端（本文ペインの内容の左端から。px）と、#markdown そのものの余白。
type bodyPlace struct {
	Width    int     `json:"width"`    // 本文ペインの幅（スクロールバーを除く）
	Lines    bool    `json:"lines"`    // 行番号の列を出している
	Comments bool    `json:"comments"` // コメントペインを出している
	Bar      int     `json:"bar"`      // 重なる形のスクロールバーの幅
	Left     float64 `json:"left"`
	Right    float64 `json:"right"`
	Margins  string  `json:"margins"`
}

const (
	atColumn      = -1.0 // 左端は行番号の列の右端
	placeGap      = 0.5  // 端の差の許容（px。端数の丸めの分）
	columnAtLeast = 39.0 // 列の幅の下限（px）。これより狭いと、1115 の幅で本文が列の右に収まり、右端が 1115 にならない
)

// wantBodyPlaces は、期待する本文の左右の端（UT-844 の表。最大幅は 1076、コメントペインは 32）。
var wantBodyPlaces = []bodyPlace{
	{Width: 1300, Left: 112, Right: 1188},
	{Width: 1300, Comments: true, Left: 112, Right: 1188},
	{Width: 1300, Lines: true, Left: 112, Right: 1188},
	{Width: 1300, Lines: true, Comments: true, Left: 112, Right: 1188},
	{Width: 1115, Left: 19.5, Right: 1095.5},
	{Width: 1115, Comments: true, Left: 7, Right: 1083},
	{Width: 1115, Lines: true, Left: atColumn, Right: 1115},
	{Width: 1115, Lines: true, Comments: true, Left: atColumn, Right: 1083},
	{Width: 700, Left: 0, Right: 700},
	{Width: 700, Comments: true, Left: 0, Right: 668},
	{Width: 700, Lines: true, Left: atColumn, Right: 700},
	{Width: 700, Lines: true, Comments: true, Left: atColumn, Right: 668},
	{Width: 700, Comments: true, Bar: 21, Left: 0, Right: 647},
}

// checkBodyPlace は、本文の置き場所を判定する（UT-844。**空なら合格**）。
func checkBodyPlace(got bodyPlaceReport) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "本文の置き場所: "+fmt.Sprintf(format, args...))
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	if got.Column < columnAtLeast {
		add("行番号の列の幅が %.1f px（%.0f px 以上を期待。検査が何も見ていない）", got.Column, columnAtLeast)
	}
	if want := []string{"linenumbers", "markdown-frame"}; !slices.Equal(got.Written, want) {
		add("--line-col-width を書いた要素 = %v（%v を期待。#markdown に書かない。IMP-267）", got.Written, want)
	}

	for _, want := range wantBodyPlaces {
		label := fmt.Sprintf("幅 %d・行番号 %t・コメント %t・スクロールバー %d", want.Width, want.Lines, want.Comments, want.Bar)
		i := slices.IndexFunc(got.Places, func(p bodyPlace) bool {
			return p.Width == want.Width && p.Lines == want.Lines && p.Comments == want.Comments && p.Bar == want.Bar
		})
		if i < 0 {
			add("%s: 結果が無い（検査が何も見ていない）", label)
			continue
		}

		place, left := got.Places[i], want.Left
		if left == atColumn {
			left = got.Column
		}
		if math.Abs(place.Left-left) > placeGap || math.Abs(place.Right-want.Right) > placeGap {
			add("%s: 本文が %.1f〜%.1f px（%.1f〜%.1f を期待。UI-050, UI-056）", label, place.Left, place.Right, left, want.Right)
		}
		if place.Margins != "0px 0px" {
			add("%s: #markdown そのものの余白が %s（0px 0px を期待。余白は #markdown-frame が持つ。IMP-202, BUG-240）", label, place.Margins)
		}
	}
	return failures
}
