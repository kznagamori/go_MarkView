package main

import (
	"slices"
	"testing"
)

// githubTextsOK は、GitHub が文字のまま出す数式の、正しい実装の結果（鍵の合うものと、生 HTML で偽装したものと、リストの中のブロック）。
func githubTextsOK(on bool) []mathText {
	if on {
		return []mathText{{Own: true, Text: "$f{x}$"}, {Drawn: true}, {Own: true, Text: "$$ j $$"}}
	}
	return []mathText{{Own: true, Drawn: true}, {Drawn: true}, {Own: true, Drawn: true}}
}

// TestCheckMathTexts は UT-826 のケース 23〜26・41・42 を検証する（根拠: MD-003 / IMP-146, IMP-269, BR-054。BUG-143, BUG-159）。
func TestCheckMathTexts(t *testing.T) {
	tests := []struct {
		name  string
		on    bool
		texts []mathText
		want  string
	}{
		{"入れた時点の正しい結果", true, githubTextsOK(true), ""},
		{"切った後の正しい結果", false, githubTextsOK(false), ""},
		{"23 入れても数式のままなら落ちる", true, slices.Replace(githubTextsOK(true), 0, 1, mathText{Own: true, Drawn: true}), "GitHub が文字のまま出す数式が、数式のまま（IMP-269）"},
		{"23 文字が違えば落ちる", true, slices.Replace(githubTextsOK(true), 0, 1, mathText{Own: true, Text: `$f\{x\}$`}), "GitHub が文字のまま出す数式の文字が"},
		{"24 切った後も文字のままなら落ちる", false, slices.Replace(githubTextsOK(false), 0, 1, mathText{Own: true, Text: "$f{x}$"}), "数式（目印の鍵が合う: true）が、文字"},
		{"25 偽装したものまで文字にしたら落ちる", true, slices.Replace(githubTextsOK(true), 1, 2, mathText{Text: "$fake$"}), "数式（目印の鍵が合う: false）が、文字"},
		{"25 鍵の合い方が違えば落ちる", true, slices.Replace(githubTextsOK(true), 1, 2, mathText{Own: true, Text: "$fake$"}), "目印の鍵が合うか: true（false を期待）"},
		{"41 リストの中のブロックが数式のままなら落ちる", true, slices.Replace(githubTextsOK(true), 2, 3, mathText{Own: true, Drawn: true}), "GitHub が文字のまま出す数式が、数式のまま（IMP-269）"},
		{"42 切った後も、リストの中のブロックが文字のままなら落ちる", false, slices.Replace(githubTextsOK(false), 2, 3, mathText{Own: true, Text: "$$ j $$"}), "数式（目印の鍵が合う: true）が、文字"},
		{"26 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "GitHub が文字のまま出す数式が 0 個"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkMathTexts(set, githubStage{On: tt.on, Texts: tt.texts})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// ownLinesOK は、独立した行に描く印（data-display）の付いた数式の、正しい実装の結果。
func ownLinesOK(on bool) []ownLineMath {
	return []ownLineMath{
		{Display: "default", Drawn: true, Own: !on}, {Display: "block", Drawn: true, Own: true}, {Display: "block", Drawn: true, Own: true},
		{Display: "default", Drawn: true, Own: !on}, {Display: "default", Drawn: true, Own: !on}, // リストと折りたたみの中のブロック
	}
}

// TestCheckOwnLineMaths は UT-826 のケース 27〜30・39・40・43・44 を検証する（根拠: MD-060, MD-003 / IMP-232, IMP-269, BR-054。BUG-145, BUG-159）。
func TestCheckOwnLineMaths(t *testing.T) {
	tests := []struct {
		name  string
		on    bool
		maths []ownLineMath
		want  string
	}{
		{"入れた時点の正しい結果", true, ownLinesOK(true), ""},
		{"切った後の正しい結果", false, ownLinesOK(false), ""},
		{"27 入れても独立した行のままなら落ちる", true, slices.Replace(ownLinesOK(true), 0, 1, ownLinesOK(false)[0]), "独立した行に描く数式（default）の描き方が違う"},
		{"28 切った後も文の中のままなら落ちる", false, slices.Replace(ownLinesOK(false), 0, 1, ownLinesOK(true)[0]), "独立した行に描く数式（default）の描き方が違う"},
		{"29 GitHub も独立した行に描くものを、文の中に描いたら落ちる", true, slices.Replace(ownLinesOK(true), 1, 2, ownLineMath{Display: "block", Drawn: true}), "独立した行に描く数式（block）の描き方が違う"},
		{"43 GitHub view の間、独立した行の器が中身を切り取っていれば落ちる", true, slices.Replace(ownLinesOK(true), 1, 2, ownLineMath{Display: "block", Drawn: true, Own: true, Clips: true}), "の器が、項目の印（黒丸と番号）を切り取る"},
		{"44 切っている間、項目の中の器が中身を切り取っていれば落ちる", false, slices.Replace(ownLinesOK(false), 3, 4, ownLineMath{Display: "default", Drawn: true, Own: true, Clips: true}), "の器が、項目の印（黒丸と番号）を切り取る"},
		{"29 描き直していなければ落ちる", false, slices.Replace(ownLinesOK(false), 0, 1, ownLineMath{Display: "default"}), "独立した行に描く数式（default）が描かれていない"},
		{"30 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "独立した行に描く数式の並びが []"},
		{"39 リストの中のブロックが独立した行のままなら落ちる", true, slices.Replace(ownLinesOK(true), 3, 4, ownLinesOK(false)[3]), "独立した行に描く数式（default）の描き方が違う（独立した行: true、false を期待）"},
		{"40 切った後も、折りたたみの中のブロックが文の中のままなら落ちる", false, slices.Replace(ownLinesOK(false), 4, 5, ownLinesOK(true)[4]), "独立した行に描く数式（default）の描き方が違う（独立した行: false、true を期待）"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkOwnLineMaths(set, githubStage{On: tt.on, OwnLines: tt.maths})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// mathTeXOK は、GitHub が書いたとおりには渡さない数式の、正しい実装の結果（鍵の合うもの 2 つと、生 HTML で偽装したもの）。
func mathTeXOK(on bool) []mathTeX {
	if on {
		return []mathTeX{{Own: true, TeX: `{x},y`}, {Own: true, TeX: `{z}`}, {TeX: "h(y)"}}
	}
	return []mathTeX{{Own: true, TeX: `\{x\}\,y`}, {Own: true, TeX: `\{z\}`}, {TeX: "h(y)"}}
}

// TestCheckMathTeX は UT-826 のケース 31〜34 を検証する（根拠: MD-060, MD-003 / IMP-146, IMP-269, BR-054。BUG-152）。
func TestCheckMathTeX(t *testing.T) {
	tests := []struct {
		name  string
		on    bool
		maths []mathTeX
		want  string
	}{
		{"入れた時点の正しい結果", true, mathTeXOK(true), ""},
		{"切った後の正しい結果", false, mathTeXOK(false), ""},
		{"31 入れても書いたとおりの TeX なら落ちる", true, slices.Replace(mathTeXOK(true), 0, 1, mathTeXOK(false)[0]), "数式（目印の鍵が合う: true）を TeX"},
		{"31 ブロックが書いたとおりの TeX なら落ちる", true, slices.Replace(mathTeXOK(true), 1, 2, mathTeXOK(false)[1]), "数式（目印の鍵が合う: true）を TeX"},
		{"32 切った後も GitHub の TeX なら落ちる", false, slices.Replace(mathTeXOK(false), 0, 1, mathTeXOK(true)[0]), "数式（目印の鍵が合う: true）を TeX"},
		{"32 描き直していなければ落ちる", false, slices.Replace(mathTeXOK(false), 1, 2, mathTeX{Own: true}), `を TeX "" で描いている`},
		{"33 偽装したものの TeX を使ったら落ちる", true, slices.Replace(mathTeXOK(true), 2, 3, mathTeX{TeX: "fake"}), `を TeX "fake" で描いている`},
		{"34 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "GitHub が書いたとおりには渡さない数式が 0 個"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkMathTeX(set, githubStage{On: tt.on, TeX: tt.maths})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}

// mathOnlyOK は、GitHub view の間だけ数式にする文字の、正しい実装の結果（鍵の合うものと、生 HTML で偽装したもの）。
func mathOnlyOK(on bool) []mathOnly {
	if on {
		return []mathOnly{{Own: true, TeX: "x_1"}, {Text: "not math"}}
	}
	return []mathOnly{{Own: true, Text: "$x_1$"}, {Text: "not math"}}
}

// TestCheckMathOnly は UT-826 のケース 35〜38 を検証する（根拠: MD-073, MD-003 / IMP-125, IMP-269, BR-054。BUG-158）。
func TestCheckMathOnly(t *testing.T) {
	tests := []struct {
		name  string
		on    bool
		maths []mathOnly
		want  string
	}{
		{"入れた時点の正しい結果", true, mathOnlyOK(true), ""},
		{"切った後の正しい結果", false, mathOnlyOK(false), ""},
		{"35 入れても文字のままなら落ちる", true, mathOnlyOK(false), "（目印の鍵が合う: true）が、TeX \"\"・文字 \"$x_1$\""},
		{"36 切った後も数式のままなら落ちる", false, mathOnlyOK(true), "（目印の鍵が合う: true）が、TeX \"x_1\""},
		{"36 切った後の文字が違えば落ちる", false, []mathOnly{{Own: true, Text: "x_1"}, {Text: "not math"}}, "文字 \"x_1\""},
		{"37 偽装したものまで数式にしたら落ちる", true, []mathOnly{{Own: true, TeX: "x_1"}, {TeX: "fake"}}, "（目印の鍵が合う: false）が、TeX \"fake\""},
		{"38 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "数式にする文字が 0 個"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkMathOnly(set, githubStage{On: tt.on, Only: tt.maths})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
