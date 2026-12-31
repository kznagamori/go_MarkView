package main

import "fmt"

// 図の中のリンクのフォーカスの枠の検査（BR-054, E2E-109 の 28, UT-843。UI-021, NFR-061, DSP-016, IMP-296, IMP-255。
// BUG-237。4.326.0）。
//
// WebKitGTK は、SVG の中の要素に付けた outline を描かない。**症状そのものは Chromium では起きない**ので、枠を自前で描いて
// いるか（リンクを囲む四角が、決めた色と太さで出ているか）を見る。

// linkRingReport はページから返る事実（collectring.js と対になる）。
type linkRingReport struct {
	Imported bool         `json:"imported"`
	Error    string       `json:"error"`
	Links    []ringedLink `json:"links"`
	Changes  ringChanges  `json:"changes"`
	PNG      ringPNG      `json:"png"`
}

// ringedLink は、フォーカスを移したリンク 1 つと、そのときの枠。
type ringedLink struct {
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`     // mermaid か plantuml
	Shapes   int     `json:"shapes"`   // リンクの中の図形の数（0 なら、文字だけのリンク）
	Keyboard bool    `json:"keyboard"` // :focus-visible が当たっているか
	Rings    int     `json:"rings"`    // 本文の中の枠の数
	Own      bool    `json:"own"`      // そのリンクの中に枠があるか
	Shown    bool    `json:"shown"`
	Fill     string  `json:"fill"`
	Stroke   string  `json:"stroke"`
	Accent   string  `json:"accent"` // --accent-fg の計算後の色
	Width    string  `json:"width"`
	Effect   string  `json:"effect"`  // vector-effect
	Gap      float64 `json:"gap"`     // 枠の縁と、リンクの外接の四角の縁の差のうち、最も大きいもの（px）
	Outline  string  `json:"outline"` // リンクの outline-style
	Left     int     `json:"left"`    // 離れた後の、本文の中の枠の数
}

// ringChanges は、変化が「枠の出し入れだけ」とみなされたか（isRingOnly）。
type ringChanges struct {
	Placed  bool `json:"placed"`  // 枠を足した
	Removed bool `json:"removed"` // 枠を除いた
	Text    bool `json:"text"`    // 本文に要素を足した
	Both    bool `json:"both"`    // 枠を足し、本文も変えた
}

// ringPNG は、枠を出したまま、図を保存の画像にした結果。
type ringPNG struct {
	Made  bool `json:"made"`
	Rings int  `json:"rings"` // 枠の入った画像の数
}

const (
	ringGap    = 1.0 // 枠の縁の差の許容（px。端数の丸めの分）
	ringWidth  = "2px"
	ringEffect = "non-scaling-stroke"
)

// checkLinkRing は、図の中のリンクのフォーカスの枠を判定する（UT-843。**空なら合格**）。
func checkLinkRing(got linkRingReport) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "図の中のリンクの枠: "+fmt.Sprintf(format, args...))
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	mermaid, textOnly := 0, 0
	for _, link := range got.Links {
		if link.Kind == "mermaid" {
			mermaid++
		}
		if link.Shapes == 0 {
			textOnly++
		}
		for _, failure := range checkRingedLink(link) {
			add("%s の %q: %s", link.Kind, link.Name, failure)
		}
	}
	if mermaid == 0 || textOnly == 0 {
		add("Mermaid のリンクが %d 個・文字だけのリンクが %d 個（どちらも 1 個以上を期待。検査が何も見ていない）", mermaid, textOnly)
	}

	if want := (ringChanges{Placed: true, Removed: true}); got.Changes != want {
		add("枠の出し入れだけの変化とみなしたもの = %+v（%+v を期待。IMP-296, IMP-280）", got.Changes, want)
	}
	if !got.PNG.Made || got.PNG.Rings != 0 {
		add("図の PNG 保存: 画像にした = %t・枠の入った画像 %d 枚（true・0 枚を期待。IMP-255）", got.PNG.Made, got.PNG.Rings)
	}
	return failures
}

// checkRingedLink は、リンク 1 つの枠を見る。
func checkRingedLink(link ringedLink) []string {
	var failures []string
	add := func(format string, args ...any) { failures = append(failures, fmt.Sprintf(format, args...)) }

	switch {
	case !link.Keyboard:
		add(":focus-visible が当たっていない（検査が何も見ていない）")
		return failures
	case link.Rings != 1 || !link.Own:
		add("枠が %d 個・リンクの中にある = %t（1 個・true を期待。DSP-016）", link.Rings, link.Own)
		return failures
	case !link.Shown:
		add("枠が見えない（DSP-016）")
		return failures
	}

	if link.Stroke != link.Accent || link.Width != ringWidth || link.Effect != ringEffect || link.Fill != "none" {
		add("線の色 %s・太さ %s・%s・塗り %s（%s・%s・%s・none を期待。DSP-016）",
			link.Stroke, link.Width, link.Effect, link.Fill, link.Accent, ringWidth, ringEffect)
	}
	if link.Gap > ringGap {
		add("枠が、リンクの外接の四角から %.1f px ずれている（IMP-296）", link.Gap)
	}
	if link.Outline != "none" {
		add("outline（%s）も引いている（枠が二重になる。DSP-016）", link.Outline)
	}
	if link.Left != 0 {
		add("離れた後に、枠が %d 個残った（IMP-296）", link.Left)
	}
	return failures
}
