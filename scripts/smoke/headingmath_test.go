package main

import "testing"

// headingMathsOK は、正しい実装の結果。on は GitHub view に入れているか（既定の表示では、数式の字が大きい分だけ高い）。
func headingMathsOK(on bool) []headingMath {
	if on {
		return []headingMath{{Level: 3, Height: 25}, {Level: 5, Height: 17.5}}
	}
	return []headingMath{{Level: 3, Height: 31}, {Level: 5, Height: 21.3}}
}

// TestCheckHeadingMaths は UT-826 のケース 59〜62 を検証する（根拠: MD-003, MD-060 / DSP-024, BR-054。BUG-194）。
func TestCheckHeadingMaths(t *testing.T) {
	tests := []struct {
		name  string
		on    bool
		maths []headingMath
		want  string
	}{
		{"GitHub view の正しい結果", true, headingMathsOK(true), ""},
		{"ちょうど 0.5px のずれは通す", true, []headingMath{{3, 25.5}, {5, 17}}, ""},
		{"59 GitHub view で 27px なら落ちる", true, []headingMath{{3, 27}, {5, 17.5}}, "数式のある見出し h3 の高さが 27.0px（25.0px を期待）"},
		{"59 低い段も同じ", true, []headingMath{{3, 25}, {5, 19}}, "数式のある見出し h5 の高さが 19.0px（17.5px を期待）"},
		{"60 低すぎても落ちる", true, []headingMath{{3, 24.4}, {5, 17.5}}, "数式のある見出し h3 の高さが 24.4px（25.0px を期待）"},
		{"61 既定の表示の高さは見ない", false, headingMathsOK(false), ""},
		{"62 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "数式のある見出しが 0 個"},
		{"62 既定の表示でも、無ければ落ちる", false, nil, "数式のある見出しが 0 個"},
		{"62 並びが違えば落ちる", true, []headingMath{{4, 20}, {5, 17.5}}, "数式のある見出しが h4（h3 を期待）"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkHeadingMaths(set, githubStage{On: tt.on, Headings: tt.maths})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
