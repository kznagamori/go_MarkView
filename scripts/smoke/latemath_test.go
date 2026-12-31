package main

import "testing"

// TestCheckLateMath は、数式を描く相手の選び方の判定を検証する（UT-819 のケース 30〜33。根拠: BR-054, MD-060 / IMP-232。
// 4.320.0）。
func TestCheckLateMath(t *testing.T) {
	tests := []struct {
		name string
		got  lateMath
		want string // 失敗の文に含まれる語。空なら合格
	}{
		{"30 移したものと、そのままのものだけを描いた", lateMath{Measured: true, Moved: true, Kept: true}, ""},
		{"31 移したものを描いていない", lateMath{Measured: true, Kept: true}, "器の外へ移した数式を描いた = false"},
		{"31 そのままのものを描いていない", lateMath{Measured: true, Moved: true}, "そのままの数式を描いた = false"},
		{"32 文字で出すものを描いた", lateMath{Measured: true, Moved: true, Kept: true, AsText: true}, "文字で出す印を付けた数式を描いた = true"},
		{"32 木から外したものを描いた", lateMath{Measured: true, Moved: true, Kept: true, Gone: true}, "画面の木から外した数式を描いた = true"},
		{"33 結果が無い", lateMath{}, "結果が無い"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := 1
			if tt.want == "" {
				want = 0
			}
			wantFailures(t, checkLateMath(tt.got), want, tt.want)
		})
	}
}
