package main

import "testing"

// mathItemsOK は、正しい実装の結果。値は W1 で測ったもの。既定の表示では GitHub とそろえないので、違っていてよい。
func mathItemsOK(on bool) []mathItem {
	items := []mathItem{
		{TeX: `m_3 = 3`, Own: itemBox{27.27, 2}, Ref: itemBox{27.27, 2}, Marked: "inline-block"},
		{TeX: `x`, Own: itemBox{24, 5}, Ref: itemBox{24, 5}, Marked: "inline-block"},
	}
	if !on {
		items[0].Own, items[1].Own = itemBox{51.2, 20}, itemBox{47, 18}
	}
	return items
}

// TestCheckMathItems は UT-826 のケース 81〜84 を検証する（根拠: MD-060, MD-003, NFR-061 / DSP-024, DSP-271, IMP-220, BR-054。BUG-228）。
func TestCheckMathItems(t *testing.T) {
	change := func(on bool, i int, f func(*mathItem)) []mathItem {
		items := mathItemsOK(on)
		f(&items[i])
		return items
	}
	tests := []struct {
		name  string
		on    bool
		items []mathItem
		want  string
	}{
		{"正しい結果（GitHub view）", true, mathItemsOK(true), ""},
		{"82 既定の表示では、GitHub と違ってよい", false, mathItemsOK(false), ""},
		{"82 ちょうど 0.1px の違いは通す", true, change(true, 0, func(m *mathItem) { m.Own = itemBox{27.17, 1.9} }), ""},
		{"81 項目が低ければ落ちる", true, change(true, 0, func(m *mathItem) { m.Own = itemBox{26.63, 1.36} }),
			`式 "m_3 = 3" から始まる項目の高さが 26.63px・式の位置が 1.36px（GitHub と同じ作りでは 27.27px・2.00px`},
		{"81 式の位置だけが違っても落ちる", true, change(true, 1, func(m *mathItem) { m.Own.Top = 4.5 }), `式 "x" から始まる項目の高さが 24.00px・式の位置が 4.50px`},
		{"81 高さだけが違っても落ちる", true, change(true, 1, func(m *mathItem) { m.Own.Height = 24.11 }), `式 "x" から始まる項目の高さが 24.11px`},
		{"83 印の行が要るエンジンでもブロックなら落ちる", true, change(true, 0, func(m *mathItem) { m.Marked = "block" }), `式 "m_3 = 3" の箱が、項目の印の行が要るエンジンでも "block"`},
		{"83 既定の表示でも落ちる", false, change(false, 1, func(m *mathItem) { m.Marked = "block" }), `式 "x" の箱が、項目の印の行が要るエンジンでも "block"`},
		{"84 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "式から始まる項目が 0 個（2 個を期待）"},
		{"84 並びが違えば落ちる", false, change(false, 0, func(m *mathItem) { m.TeX = "x" }), `式から始まる項目が "x"（"m_3 = 3" を期待）`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkMathItems(set, githubStage{On: tt.on, MathItems: tt.items})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
