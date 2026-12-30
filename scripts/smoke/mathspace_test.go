package main

import (
	"slices"
	"testing"
)

// mathSpacesOK は、正しい実装の結果。既定の表示では、MathML は 1 × 1 px に切り取られて隠れているので、幅は意味を持たない。
func mathSpacesOK(on bool) []mathSpace {
	width := func(px float64) float64 {
		if on {
			return px
		}
		return 1
	}
	return []mathSpace{
		{`pq`, nil, width(16)},
		{`p\,q`, []string{"0.167em"}, width(18.7)},
		{`p\:q`, []string{"0.222em"}, width(19.6)},
		{`p\;q`, []string{"0.278em"}, width(20.4)},
		{`p\!q`, []string{"-0.167em"}, width(16)},
		{`p\mkern1mu q`, []string{"0.056em"}, width(16.9)},
		{`p\mkern-1mu q`, []string{"-0.056em"}, width(16)},
		{`p\mkern-4mu q`, []string{"-0.222em"}, width(16)},
		{`p\mkern-5mu q`, []string{"-0.278em"}, width(16)},
		{`p\quad q`, []string{"1em"}, width(32)},
		{`p\,q\;q`, []string{"0.167em", "0.278em"}, width(31)},
	}
}

// TestCheckMathSpaces は UT-826 のケース 76〜80 を検証する（根拠: MD-003, MD-060 / IMP-232, DSP-024, BR-054。BUG-225）。
func TestCheckMathSpaces(t *testing.T) {
	replace := func(on bool, i int, space mathSpace) []mathSpace {
		return slices.Replace(mathSpacesOK(on), i, i+1, space)
	}
	tests := []struct {
		name   string
		on     bool
		loose  []string
		spaces []mathSpace
		want   string
	}{
		{"GitHub view の正しい結果", true, nil, mathSpacesOK(true), ""},
		{"既定の表示の正しい結果", false, nil, mathSpacesOK(false), ""},
		{"76 要素の外の文字が残っていれば落ちる", true, []string{`p\,q`}, mathSpacesOK(true), `数式 "p\\,q" の MathML に、要素の外の文字が残っている`},
		{"76 既定の表示でも落ちる", false, []string{`p\,q`}, mathSpacesOK(false), `数式 "p\\,q" の MathML に、要素の外の文字が残っている`},
		{"77 空きの要素が無ければ落ちる", true, nil, replace(true, 1, mathSpace{`p\,q`, nil, 16}), `数式 "p\\,q" の空きが []（[0.167em] を期待`},
		{"77 負の空きの向きが違えば落ちる", true, nil, replace(true, 4, mathSpace{`p\!q`, []string{"0.167em"}, 18.7}), `数式 "p\\!q" の空きが [0.167em]（[-0.167em] を期待`},
		{"78 要素はあるのに描かれていなければ落ちる", true, nil, replace(true, 1, mathSpace{`p\,q`, []string{"0.167em"}, 16}), `数式 "p\\,q" の空きの幅が 0.0px（2.7px を期待`},
		{"78 いちばん狭い空きが消えても落ちる", true, nil, replace(true, 5, mathSpace{`p\mkern1mu q`, []string{"0.056em"}, 16}), `の空きの幅が 0.0px（0.9px を期待`},
		{"78 広すぎても落ちる", true, nil, replace(true, 1, mathSpace{`p\,q`, []string{"0.167em"}, 21}), `数式 "p\\,q" の空きの幅が 5.0px（2.7px を期待`},
		{"79 ちょうど 0.8px 広いものは通す", true, nil, replace(true, 9, mathSpace{`p\quad q`, []string{"1em"}, 32.8}), ""},
		{"80 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, nil, "空きを書いた数式が 0 個"},
		{"80 並びが違えば落ちる", true, nil, replace(true, 1, mathSpace{`p\;q`, []string{"0.278em"}, 20.4}), "空きを書いた数式の並びが違う"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkMathSpaces(set, githubStage{On: tt.on, Loose: tt.loose, Spaces: tt.spaces})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
