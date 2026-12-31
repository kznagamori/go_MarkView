// 画像のある文書を開いたときの位置の判定に対するテスト（UT-842。BUG-233。4.325.0）。
package main

import "testing"

// TestCheckPlaces は UT-842 の表を検証する。根拠: FR-012, FR-014, FR-050, FR-051, NFR-061, BR-054 / IMP-220, IMP-228, DSP-350。
// 数は placeTolerance / placeHoldMS を使わずに書く（UT-031）。
func TestCheckPlaces(t *testing.T) {
	ok := func() placesReport {
		return placesReport{Imported: true, Scenes: []placeScene{
			{Name: "anchor", Held: true, HeldMS: 420, HeldWhenArrived: true, Before: 4000, After: 4900},
			{Name: "restore", Offset: -200, Top: 2600, Want: 2600, Held: true, Before: 4000, After: 4900},
			{Name: "clamped", Top: 2400, Want: 2400, Held: true, Before: 2100, After: 3000},
			{Name: "again", Offset: -200, Top: 3100, Want: 3100, Held: true, Before: 4900, After: 5400},
			{Name: "broken", Held: true, Before: 4000, After: 4036},
			{Name: "ready", Before: 2550, After: 2550},
			{Name: "scrolled", Offset: -1100, Top: 1700, Want: 1700, Held: true, Before: 4000, After: 4900},
			{Name: "late", Offset: 430, Held: true, HeldMS: 3000, Before: 4000, After: 4430},
			{Name: "none", Before: 3900, After: 3900},
		}}
	}
	scene := func(name string, change func(*placeScene)) func(*placesReport) {
		return func(r *placesReport) {
			for i := range r.Scenes {
				if r.Scenes[i].Name == name {
					change(&r.Scenes[i])
				}
			}
		}
	}

	tests := []struct {
		name   string
		mutate func(*placesReport)
		want   []string
	}{
		{name: "1 どの場面も、決めた所にある（late は、待つのをやめた後の分だけずれる）"},
		{name: "2 見出しがちょうど 2px ずれるだけなら合格する（境界値）", mutate: scene("anchor", func(s *placeScene) { s.Offset = 2 })},
		{"3 見出しが 3px 下がる", scene("anchor", func(s *placeScene) { s.Offset = 3 }), []string{"（anchor）: 見出しが本文ペインの上端から 3 px"}},
		{"3 見出しが 430px 下がる（待たない実装）", scene("anchor", func(s *placeScene) { s.Offset = 430 }), []string{"（anchor）: 見出しが本文ペインの上端から 430 px"}},
		{"4 読めない画像の枠の分だけ下がる", scene("broken", func(s *placeScene) { s.Offset = 18 }), []string{"（broken）: 見出しが本文ペインの上端から 18 px"}},
		{"5 器に入れる間に切り詰められる", scene("ready", func(s *placeScene) { s.Offset = 394 }), []string{"（ready）: 見出しが本文ペインの上端から 394 px"}},
		{"6 戻った位置が 3px 違う", scene("restore", func(s *placeScene) { s.Top = 2603 }), []string{"（restore）: 位置が 2603（控えた値は 2600"}},
		{"6 戻った位置が 700px 違う", scene("restore", func(s *placeScene) { s.Top = 3300 }), []string{"（restore）: 位置が 3300"}},
		{"6 動かせる所で止まったまま", scene("clamped", func(s *placeScene) { s.Top = 1500 }), []string{"（clamped）: 位置が 1500（控えた値は 2400"}},
		{"6 原寸に戻った分だけ違う", scene("again", func(s *placeScene) { s.Top = 2600 }), []string{"（again）: 位置が 2600（控えた値は 3100"}},
		{"7 利用者が動かした先から引き戻す", scene("scrolled", func(s *placeScene) { s.Top = 2400 }), []string{"（scrolled）: 利用者が 1700 へ動かしたのに、2400 へ引き戻した"}},
		{"8 2,899 ms で待つのをやめる", scene("late", func(s *placeScene) { s.HeldMS = 2899 }), []string{"（late）: 待つのを 2899 ms でやめた"}},
		{"8 画像が届くまで待ち続ける", scene("late", func(s *placeScene) { s.HeldMS, s.HeldWhenArrived = 4500, true }), []string{"（late）: 3 秒を過ぎても"}},
		{"8 初めから待たない", scene("late", func(s *placeScene) { s.Held, s.HeldMS = false, 0 }), []string{"（late）: 開いた直後に、位置を保っていない"}},
		{"9 待つものが無いのに保つ", scene("none", func(s *placeScene) { s.Held = true }), []string{"（none）: 待つものが無いのに"}},
		{"10 画像が遅れて届いていない", scene("clamped", func(s *placeScene) { s.After = 2100 }), []string{"（clamped）: 本文の高さが変わっていない"}},
		{"11 viewer.js を読めない", func(r *placesReport) { *r = placesReport{Error: "Failed to fetch"} }, []string{"viewer.js を読めない: Failed to fetch"}},
		{"11 途中で止まった", scene("broken", func(s *placeScene) { s.Error, s.Offset = "boom", 18 }), []string{"（broken）: 途中で止まった: boom"}},
		{"11 場面が足りない", func(r *placesReport) { r.Scenes = r.Scenes[:8] }, []string{"場面が [anchor restore clamped again broken ready scrolled late]"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ok()
			if tt.mutate != nil {
				tt.mutate(&got)
			}

			expectExactly(t, checkPlaces(got), tt.want)
		})
	}
}
