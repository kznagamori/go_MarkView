package main

import (
	"slices"
	"strings"
	"testing"
)

// TestSelectPasses は、動かす部の選び方を検証する（UT-819 のケース 29。根拠: BR-054。4.173.0）。
func TestSelectPasses(t *testing.T) {
	all := []pass{{mode: "assets"}, {mode: "limits"}, {mode: "engine"}, {mode: "style"}}

	tests := []struct {
		name string
		only string
		want []string // nil ならエラー
	}{
		{"空ならすべて", "", []string{"assets", "limits", "engine", "style"}},
		{"書いた 2 つだけ", "engine,style", []string{"engine", "style"}},
		{"無い名前が混ざればエラー（何も描かずに合格にしない）", "engin,style", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passes, err := selectPasses(all, tt.only)
			if tt.want == nil {
				if err == nil || !strings.Contains(err.Error(), "engin") {
					t.Errorf("エラー = %v, want 無い部の名前を挙げたエラー", err)
				}
				return
			}
			var got []string
			for _, p := range passes {
				got = append(got, p.mode)
			}
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("部 = %v（エラー %v）, want %v", got, err, tt.want)
			}
		})
	}
}
