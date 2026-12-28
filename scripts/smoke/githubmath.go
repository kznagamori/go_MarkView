package main

import (
	"fmt"
	"slices"
)

// mathText は、GitHub が文字のまま出す数式（data-math-github）1 つの、いまの出し方（4.204.0。BUG-143）。
type mathText struct {
	Own   bool   `json:"own"`   // 目印の鍵が合うか
	Drawn bool   `json:"drawn"` // 数式として描いているか
	Text  string `json:"text"`  // 文字で出しているときの、見えている文字
}

// smokeMathTexts は testdata/smoke.md の、GitHub が文字のまま出す数式の文字（エスケープを解いたもの）。空は、生 HTML で偽装したもの（鍵が
// 合わない）。最後の 1 つは、リストの中の、$$ だけの行で囲んだブロック（4.220.0。BUG-159）。
var smokeMathTexts = []string{"$f{x}$", "", "$$ j $$"}

// checkMathTexts は、GitHub が文字のまま出す数式が、GitHub view の間だけその文字になることを見る（IMP-146, IMP-269）。
func checkMathTexts(set *failureSet, stage githubStage) {
	if len(stage.Texts) != len(smokeMathTexts) {
		set.add(fmt.Sprintf("GitHub が文字のまま出す数式が %d 個（%d 個を期待）", len(stage.Texts), len(smokeMathTexts)), 0)
		return
	}

	for i, math := range stage.Texts {
		want := smokeMathTexts[i]
		if math.Own != (want != "") {
			set.add(fmt.Sprintf("GitHub が文字のまま出す数式の目印の鍵が合うか: %t（%t を期待）", math.Own, want != ""), i)
			continue
		}

		switch asText := stage.On && math.Own; {
		case asText && math.Drawn:
			set.add("GitHub が文字のまま出す数式が、数式のまま（IMP-269）", i)
		case asText && math.Text != want:
			set.add(fmt.Sprintf("GitHub が文字のまま出す数式の文字が %q（%q を期待）", math.Text, want), i)
		case !asText && !math.Drawn:
			set.add(fmt.Sprintf("数式（目印の鍵が合う: %t）が、文字 %q のまま描かれていない", math.Own, math.Text), i)
		}
	}
}

// ownLineMath は、独立した行に描く印（data-display。IMP-113, IMP-146）の付いた数式 1 つの、いまの描き方（4.206.0。BUG-145）。GitHub が文字の
// まま出すものは含まない（mathText が見る）。
type ownLineMath struct {
	Display string `json:"display"` // 印の値。default（既定の表示でだけ）か block（GitHub view でも）
	Drawn   bool   `json:"drawn"`   // 数式として描いているか
	Own     bool   `json:"own"`     // 独立した行に大きく描いているか
	Clips   bool   `json:"clips"`   // ブロックとして置いた器が、はみ出したものを切り取るか（4.245.0。BUG-174）
}

// smokeOwnLines は testdata/smoke.md の、印の値の並び。最後の 2 つは、リストと折りたたみの中のブロック（4.220.0。BUG-159）。
var smokeOwnLines = []string{"default", "block", "block", "default", "default"}

// checkOwnLineMaths は、自分の行だけに書いた $$…$$ と、リストなどの中のブロックが、GitHub view の間だけ文の中に描かれることを見る（IMP-232,
// IMP-269）。
func checkOwnLineMaths(set *failureSet, stage githubStage) {
	var displays []string
	for i, math := range stage.OwnLines {
		displays = append(displays, math.Display)

		if want := math.Display == "block" || !stage.On; !math.Drawn {
			set.add(fmt.Sprintf("独立した行に描く数式（%s）が描かれていない", math.Display), i)
		} else if math.Own != want {
			set.add(fmt.Sprintf("独立した行に描く数式（%s）の描き方が違う（独立した行: %t、%t を期待）", math.Display, math.Own, want), i)
		}

		// 横に動くのは中の器だけ（DSP-271）。WebKitGTK でだけ見える不具合なので、画面ではなく、原因の CSS を見る
		if math.Clips {
			set.add(fmt.Sprintf("独立した行に描く数式（%s）の器が、項目の印（黒丸と番号）を切り取る（overflow が visible でない）", math.Display), i)
		}
	}

	if !slices.Equal(displays, smokeOwnLines) {
		set.add(fmt.Sprintf("独立した行に描く数式の並びが %v（%v を期待）", displays, smokeOwnLines), 0)
	}
}

// mathTeX は、GitHub が書いたとおりには渡さない数式（data-tex-github）1 つの、いま描いている TeX（4.213.0。BUG-152）。
type mathTeX struct {
	Own bool   `json:"own"` // 目印の鍵が合うか
	TeX string `json:"tex"` // 描いている TeX（KaTeX が残したソース）。描いていなければ空
}

// smokeTeX は testdata/smoke.md の、GitHub が書いたとおりには渡さない数式の、GitHub の TeX と書いたとおりの TeX。
// 最後の 1 つは生 HTML で偽装したもの（鍵が合わない）。
var smokeTeX = []struct {
	own             bool
	gitHub, written string
}{
	{true, `{x},y`, `\{x\}\,y`},
	{true, `{z}`, `\{z\}`},
	{false, `h(y)`, `h(y)`},
}

// checkMathTeX は、GitHub が書いたとおりには渡さない数式が、GitHub view の間だけ GitHub の TeX で描かれることを見る（IMP-146, IMP-269）。
func checkMathTeX(set *failureSet, stage githubStage) {
	if len(stage.TeX) != len(smokeTeX) {
		set.add(fmt.Sprintf("GitHub が書いたとおりには渡さない数式が %d 個（%d 個を期待）", len(stage.TeX), len(smokeTeX)), 0)
		return
	}
	for i, math := range stage.TeX {
		want := smokeTeX[i].written
		if stage.On {
			want = smokeTeX[i].gitHub
		}
		if math.Own != smokeTeX[i].own || math.TeX != want {
			set.add(fmt.Sprintf("数式（目印の鍵が合う: %t）を TeX %q で描いている（%q を期待。IMP-269）", math.Own, math.TeX, want), i)
		}
	}
}

// mathOnly は、GitHub view の間だけ数式にする文字（data-math-only-github。Front Matter の値）1 つの、いまの出し方（4.219.0。BUG-158）。
type mathOnly struct {
	Own  bool   `json:"own"`  // 目印の鍵が合うか
	TeX  string `json:"tex"`  // 描いている TeX（KaTeX が残したソース）。描いていなければ空
	Text string `json:"text"` // 文字で出しているときの、見えている文字
}

// smokeOnly は testdata/smoke.md の、GitHub view の間だけ数式にする文字と、その TeX。最後の 1 つは生 HTML で偽装したもの（鍵が
// 合わない）。
var smokeOnly = []struct {
	own       bool
	text, tex string
}{
	{true, "$x_1$", "x_1"},
	{false, "not math", ""},
}

// checkMathOnly は、Front Matter の値の数式が、GitHub view の間だけ数式で描かれ、切ると書かれたとおりの文字に戻ることを見る（IMP-125,
// IMP-269）。
func checkMathOnly(set *failureSet, stage githubStage) {
	if len(stage.Only) != len(smokeOnly) {
		set.add(fmt.Sprintf("GitHub view の間だけ数式にする文字が %d 個（%d 個を期待）", len(stage.Only), len(smokeOnly)), 0)
		return
	}
	for i, math := range stage.Only {
		want := mathOnly{Own: smokeOnly[i].own, Text: smokeOnly[i].text}
		if stage.On && want.Own {
			want = mathOnly{Own: true, TeX: smokeOnly[i].tex}
		}
		if math != want {
			set.add(fmt.Sprintf("GitHub view の間だけ数式にする文字（目印の鍵が合う: %t）が、TeX %q・文字 %q（%q・%q を期待。IMP-269）",
				math.Own, math.TeX, math.Text, want.TeX, want.Text), i)
		}
	}
}
