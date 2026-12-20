// 読めない画像だけの段落の、高さの違いの振り分けに対するテスト（UT-831 の classify のケース 10・11。BUG-114）。
//
// 根拠: BR-055 / MD-003（2 つ目の表の「読めない画像」の行）。
//
// **段落の高さの違いを広く受け入れると、行の高さや余白の拾い漏らしが二度と出てこなくなる。** 受け入れてよいのは、違いの
// 全部が、受け入れている画像の高さで説明できるものだけである。そのため、わずかに外れた形（ケース 11）を先に置く（UT-013）。
// 段落の印は対応付け（pair）が並びの全体から付けるので、対応付けから振り分けまでを通して見る。
package main

import (
	"reflect"
	"testing"
)

// 要素は、公開済みの testdata/showcase.md を 2026-12-20 に集めた値（段落 24 / 42、画像 223.5 × 24 / 233.5 × 42）に倣う。
func block(tag, text string, x, y, width, height float64) element {
	return element{Tag: tag, Text: text, Box: box{X: x, Y: y, Width: width, Height: height}}
}

func para(text string, y, height float64) element { return block("p", text, 0, y, 966, height) }

// dead は読めない画像（GitHub の側は img、MarkView の側は枠の span）。
func dead(tag string, x, y, height float64) element {
	e := block(tag, "", x, y, 223.5, height)
	e.Part = "broken-image"
	return e
}

// withStyle は、スタイルの値 1 つを持つ写しを返す。
func withStyle(e element, prop, value string) element {
	e.Style = map[string]string{prop: value}
	return e
}

// judged は、2 つの本文を対応させて違いを取り出し、「種類 要素 プロパティ → 行の名前」の並びにする（空なら確かめるもの）。
func judged(t *testing.T, github, markview []element) []string {
	t.Helper()
	pairs, err := pair(github, markview)
	if err != nil {
		t.Fatalf("pair() error = %v", err)
	}
	var out []string
	for _, d := range diff(pairs) {
		e := d.github
		if e == nil {
			e = d.markview
		}
		row := classify(d)
		if row == "" {
			row = "確かめるもの"
		}
		out = append(out, string(d.kind)+" "+e.Tag+" "+d.prop+" → "+row)
	}
	return out
}

// TestBrokenImageParagraph_Check は、読めない画像だけでは説明できない高さの違いが「確かめるもの」のままであることを検証する
// （UT-831 の classify のケース 11）。
func TestBrokenImageParagraph_Check(t *testing.T) {
	const (
		image  = "tag img  → 読めない画像"
		height = "size p height → 確かめるもの"
	)
	good := func(x, y, height float64) element { return block("img", "", x, y, 100, height) }

	tests := []struct {
		name             string
		github, markview []element
		want             []string
	}{
		{
			name:     "画像の無い段落",
			github:   []element{para("本文", 0, 24), para("次", 40, 24)},
			markview: []element{para("本文", 0, 42), para("次", 58, 24)},
			want:     []string{height},
		},
		{
			name:     "文字と一緒に並ぶ、読めない画像",
			github:   []element{para("図は です", 0, 24), dead("img", 32, 0, 24)},
			markview: []element{para("図は です", 0, 42), dead("span", 32, 0, 42)},
			want:     []string{height, image},
		},
		{
			name:     "読めない画像と、読めている画像が並ぶ",
			github:   []element{para("", 0, 24), dead("img", 0, 0, 24), good(230, 0, 16)},
			markview: []element{para("", 0, 42), dead("span", 0, 0, 42), good(230, 0, 16)},
			want:     []string{height, image},
		},
		{
			name:     "GitHub では読めている画像（BUG-033 の形）",
			github:   []element{para("", 0, 24), good(0, 0, 24)},
			markview: []element{para("", 0, 42), dead("span", 0, 0, 42)},
			want:     []string{height, "tag img  → 確かめるもの"},
		},
		{
			name:     "MarkView では読めている画像",
			github:   []element{para("", 0, 24), dead("img", 0, 0, 24)},
			markview: []element{para("", 0, 80), good(0, 0, 80)},
			want:     []string{height, "size img width → 確かめるもの", "size img height → 確かめるもの"},
		},
		{
			name:     "段落の高さが、MarkView の側だけ画像より大きい",
			github:   []element{para("", 0, 24), dead("img", 0, 0, 24)},
			markview: []element{para("", 0, 58), dead("span", 0, 0, 42)},
			want:     []string{height, image},
		},
		{
			name:     "段落の高さが、GitHub の側だけ画像より大きい（画像が下にずれている）",
			github:   []element{para("", 0, 40), dead("img", 0, 16, 24)},
			markview: []element{para("", 0, 42), dead("span", 0, 0, 42)},
			want:     []string{height, image},
		},
		{
			name:     "読めない画像が、段落の中ではなく次の段落にある",
			github:   []element{para("", 0, 24), para("", 40, 24), dead("img", 0, 40, 24)},
			markview: []element{para("", 0, 42), para("", 58, 24), dead("span", 0, 58, 24)},
			want:     []string{height, image},
		},
		{
			name:     "読めない画像が、隣のセルにある（高さの範囲は同じ）",
			github:   []element{block("p", "", 0, 0, 200, 24), dead("img", 210, 0, 24)},
			markview: []element{block("p", "", 0, 0, 200, 42), dead("span", 210, 0, 42)},
			want:     []string{height, image},
		},
		{
			name:     "段落ではない要素（リストの項目）",
			github:   []element{block("li", "", 0, 0, 900, 24), dead("img", 0, 0, 24)},
			markview: []element{block("li", "", 0, 0, 900, 42), dead("span", 0, 0, 42)},
			want:     []string{"size li height → 確かめるもの", image},
		},
		{
			name:     "高さのほかの違い（幅と、下の余白）",
			github:   []element{withStyle(block("p", "", 0, 0, 966, 24), "margin-bottom", "16px"), dead("img", 0, 0, 24)},
			markview: []element{withStyle(block("p", "", 0, 0, 900, 24), "margin-bottom", "0px"), dead("span", 0, 0, 24)},
			want:     []string{"style p margin-bottom → 確かめるもの", "size p width → 確かめるもの", image},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judged(t, tt.github, tt.markview); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("違い = %q\nwant  %q", got, tt.want)
			}
		})
	}
}

// TestBrokenImageParagraph_Accepted は、段落の高さの違いの全部が読めない画像で説明できるとき、「読めない画像」の行で
// 受け入れることを検証する（UT-831 の classify のケース 10）。
func TestBrokenImageParagraph_Accepted(t *testing.T) {
	const (
		image  = "tag img  → 読めない画像"
		height = "size p height → 読めない画像"
	)
	tests := []struct {
		name             string
		github, markview []element
		want             []string
	}{
		{
			name:     "読めない画像 1 枚（公開済みの見本の値）",
			github:   []element{para("前", 6055.2, 24), para("", 6095.2, 24), dead("img", 0, 6095.2, 24), para("後", 6135.2, 24)},
			markview: []element{para("前", 6079.8, 24), para("", 6119.8, 42), dead("span", 0, 6119.8, 42), para("後", 6177.8, 24)},
			want:     []string{height, image},
		},
		{
			name:     "1 行に 2 枚",
			github:   []element{para("", 0, 24), dead("img", 0, 0, 24), dead("img", 230, 0, 24)},
			markview: []element{para("", 0, 42), dead("span", 0, 0, 42), dead("span", 240, 0, 42)},
			want:     []string{height, image, image},
		},
		{
			name:     "2 行に折り返した 2 枚",
			github:   []element{para("", 0, 48), dead("img", 0, 0, 24), dead("img", 0, 24, 24)},
			markview: []element{para("", 0, 84), dead("span", 0, 0, 42), dead("span", 0, 42, 42)},
			want:     []string{height, image, image},
		},
		{
			name:     "高さの端数（0.5px まで）",
			github:   []element{para("", 0, 24.4), dead("img", 0, 0.1, 24)},
			markview: []element{para("", 0, 42.3), dead("span", 0, 0, 42)},
			want:     []string{height, image},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judged(t, tt.github, tt.markview); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("違い = %q\nwant  %q", got, tt.want)
			}
		})
	}
}
