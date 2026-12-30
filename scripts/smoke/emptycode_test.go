package main

import "testing"

// px は、値の番地を返す（ボタンの見えないものを nil で表すため）。
func px(v float64) *float64 { return &v }

// emptyCodesOK は、正しい実装の結果。on は GitHub view に入れているか。
func emptyCodesOK(on bool) []emptyCode {
	if on {
		return []emptyCode{{Name: "", Height: 44, Below: px(8.0)}, {Name: "sh", Height: 52, Below: px(16.0)}, {Name: "raw", Height: 44, Below: px(8.0)}}
	}
	return []emptyCode{{Name: "", Height: 44, Below: px(8.0)}, {Name: "sh", Height: 44, Below: px(8.0)}, {Name: "raw", Height: 44}}
}

// TestCheckEmptyCodes は UT-826 のケース 54〜58 を検証する（根拠: MD-032, FR-060 / DSP-250, DSP-024, BR-054。BUG-193）。
func TestCheckEmptyCodes(t *testing.T) {
	change := func(on bool, i int, f func(*emptyCode)) []emptyCode {
		codes := emptyCodesOK(on)
		f(&codes[i])
		return codes
	}
	tests := []struct {
		name  string
		on    bool
		codes []emptyCode
		want  string
	}{
		{"既定の表示の正しい結果", false, emptyCodesOK(false), ""},
		{"GitHub view の正しい結果", true, emptyCodesOK(true), ""},
		{"ちょうど 0.5px のずれは通す", false, change(false, 0, func(c *emptyCode) { c.Height = 43.5 }), ""},
		{"54 既定の表示で 32px なら落ちる", false, change(false, 0, func(c *emptyCode) { c.Height = 32 }), `空のコードブロック "" の高さが 32.0px（44px を期待）`},
		{"55 GitHub view で 52px なら落ちる", true, change(true, 0, func(c *emptyCode) { c.Height = 52 }), `空のコードブロック "" の高さが 52.0px（44px を期待）`},
		{"55 生の pre も同じ", true, change(true, 2, func(c *emptyCode) { c.Height = 52 }), `空のコードブロック "raw" の高さが 52.0px（44px を期待）`},
		{"56 GitHub view で、色の付く言語が 44px なら落ちる", true, change(true, 1, func(c *emptyCode) { c.Height = 44 }), `空のコードブロック "sh" の高さが 44.0px（52px を期待）`},
		{"57 ボタンがはみ出せば落ちる", false, change(false, 1, func(c *emptyCode) { c.Below = px(-4.0) }), `空のコードブロック "sh" から、コピーボタンが 4.0px はみ出している`},
		{"57 ボタンが無ければ落ちる", false, change(false, 0, func(c *emptyCode) { c.Below = nil }), `空のコードブロック "" に、コピーボタンが無い`},
		{"57 生の pre のボタンは、GitHub view で無ければ落ちる", true, change(true, 2, func(c *emptyCode) { c.Below = nil }), `空のコードブロック "raw" に、コピーボタンが無い`},
		{"58 1 つも無ければ落ちる（何も見ないまま通らない）", false, nil, "空のコードブロックが 0 個"},
		{"58 並びが違えば落ちる", false, change(false, 1, func(c *emptyCode) { c.Name = "go" }), `空のコードブロックが "go"（"sh" を期待）`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkEmptyCodes(set, githubStage{On: tt.on, Empties: tt.codes})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
