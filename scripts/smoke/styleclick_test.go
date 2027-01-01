package main

import (
	"slices"
	"strings"
	"testing"
)

// okClickTexts は、`click` を付けた部品の文字（UT-835 のケース 41）。in と out は、同じ図の、箱の中と外の文字。
func okClickTexts(in, out styleText) []styleText {
	text := func(like styleText, name string, link bool) styleText {
		like.Text, like.Link = name, link
		return like
	}
	return []styleText{text(in, "linked box", true), text(in, "linked tip box", true), text(out, "linked plain", true),
		text(out, "linked tip below", true), text(out, "tip plain", false)}
}

// TestCheckDiagramStyle_ClickLabels は、`click` を付けた部品の文字の判定を検証する（UT-835 のケース 42〜44。根拠: MD-092, FR-073 /
// IMP-235, DSP-275。4.332.0。BUG-242）。合格する側（ケース 41）は TestCheckDiagramStyle が見る。
func TestCheckDiagramStyle_ClickLabels(t *testing.T) {
	tests := []struct {
		name, stage, text string
		mutate            func(text *styleText)
		want              []string
	}{
		{"42 URL を付けた箱の文字が、箱の地と同じ色", "light/midnight", "linked box", func(text *styleText) { text.Color = "#0f172a" },
			[]string{"箱の中の文字", "#f8fafc を期待", "コントラスト比 1.0"}},
		{"43 URL を付けた text の文字が、白い地に白", "light/midnight", "linked plain", func(text *styleText) { text.Color = "#f8fafc" },
			[]string{"箱の外の文字", "#0f172a を期待", "読めない"}},
		{"43 説明だけを付けた text の文字が、白い地に白", "light/midnight", "tip plain", func(text *styleText) { text.Color = "#f8fafc" },
			[]string{"箱の外の文字", "#0f172a を期待", "読めない"}},
		{"44 文字が図の中に無い", "dark/rose", "linked tip box", func(text *styleText) { text.Text = "other" }, []string{"図の中に無い"}},
		{"44 URL を付けた部品の文字が a の中に無い", "light/indigo", "linked plain", func(text *styleText) { text.Link = false },
			[]string{"a の中にあるか = false"}},
		{"44 箱の中のはずの文字が、ページの地の上にある", "light/indigo", "linked box", func(text *styleText) { text.Ground = "#ffffff" },
			[]string{"箱の中にあるか = false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okStyle()
			figure := figureAt(t, &got, tt.stage, clickFlow)
			i := slices.IndexFunc(figure.Texts, func(text styleText) bool { return text.Text == tt.text })
			if i < 0 {
				t.Fatalf("前提: 文字 %q が無い", tt.text)
			}
			tt.mutate(&figure.Texts[i])

			failures := checkDiagramStyle(got)
			joined := strings.Join(failures, "\n")
			for _, want := range append([]string{tt.stage, clickFlow, tt.text}, tt.want...) {
				if !strings.Contains(joined, want) {
					t.Errorf("失敗 = %s\nwant %q を挙げること", joined, want)
				}
			}
			for _, f := range failures {
				if !strings.Contains(f, clickFlow) {
					t.Errorf("変えていない図まで落ちた: %s", f)
				}
			}
		})
	}
}
