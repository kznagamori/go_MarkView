package main

import (
	"fmt"
	"math"
)

// headingMath は、数式のある見出し 1 つの、計算後の高さ（DSP-024。BUG-194）。
type headingMath struct {
	Level  int     `json:"level"`  // 見出しの段（1〜6）
	Height float64 `json:"height"` // 見出しの高さ（px）
}

// smokeHeadingMaths は testdata/smoke.md の数式のある見出しの並び。高さは GitHub view に入れているときのもので、**人が書いた値**
// （UT-031）。GitHub の、数式のある見出しと無い見出しの両方の高さ（公開ファイルのページで測った）。
var smokeHeadingMaths = []headingMath{
	{Level: 3, Height: 25},
	{Level: 5, Height: 17.5},
}

// maxHeadingMathOffset は、高さのずれの受け入れる大きさ（px）。
const maxHeadingMathOffset = 0.5

// checkHeadingMaths は、GitHub view で、数式のある見出しの高さが、数式の無い見出しと同じことを見る。**既定の表示の高さは見ない**
// （数式を本文の 1.21 倍の字で描くので、見出しも高くなる。GitHub に合わせていない所。MD-003）。
func checkHeadingMaths(set *failureSet, stage githubStage) {
	if len(stage.Headings) != len(smokeHeadingMaths) {
		set.add(fmt.Sprintf("数式のある見出しが %d 個（%d 個を期待）", len(stage.Headings), len(smokeHeadingMaths)), 0)
		return
	}
	for i, heading := range stage.Headings {
		want := smokeHeadingMaths[i]
		switch {
		case heading.Level != want.Level:
			set.add(fmt.Sprintf("数式のある見出しが h%d（h%d を期待）", heading.Level, want.Level), i)
		case stage.On && math.Abs(heading.Height-want.Height) > maxHeadingMathOffset:
			set.add(fmt.Sprintf("数式のある見出し h%d の高さが %.1fpx（%.1fpx を期待）", want.Level, heading.Height, want.Height), i)
		}
	}
}
