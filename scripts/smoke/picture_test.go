package main

import "testing"

// okPicture は、テーマを切り替えるたびに、その側の画像が選び直された結果（UT-811 のケース 15）。
func okPicture() pictureReport {
	return pictureReport{Imported: true, Stages: []pictureStage{
		{Theme: "light", Current: "theme-light.png", NaturalWidth: 240},
		{Theme: "dark", Current: "theme-dark.png", NaturalWidth: 240},
		{Theme: "light", Current: "theme-light.png", NaturalWidth: 240},
	}}
}

// TestCheckPicture は <picture> の選び直しの判定を検証する
// （UT-811 のケース 15〜20。根拠: FR-022, MD-072 / IMP-226。4.172.0。BUG-100）。
//
// **ケース 16 は、OS の設定に任せる実装を捕まえる**——この部のブラウザは OS の設定が Light なので、アプリのテーマを Dark に
// しても明るい画像のままになる。
func TestCheckPicture(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*pictureReport)
		want   []string
	}{
		{"15 切り替えるたびに選び直される", func(*pictureReport) {}, nil},
		{"16 Dark でも明るい画像のまま", func(p *pictureReport) { p.Stages[1].Current = pictureLight },
			[]string{`2 回目（dark）: 選ばれた画像が "theme-light.png"`}},
		{"16 はじめの Light で暗い画像", func(p *pictureReport) { p.Stages[0].Current = pictureDark },
			[]string{`1 回目（light）: 選ばれた画像が "theme-dark.png"`}},
		{"17 Light に戻しても暗い画像のまま", func(p *pictureReport) { p.Stages[2].Current = pictureDark },
			[]string{`3 回目（light）: 選ばれた画像が "theme-dark.png"`}},
		{"18 読めない画像の表示に置き換わった", func(p *pictureReport) {
			p.Stages[1] = pictureStage{Theme: "dark", Broken: true}
			p.Stages[2] = pictureStage{Theme: "light", Broken: true}
		}, []string{"2 回目（dark）: 読めない画像の表示", "3 回目（light）: 読めない画像の表示"}},
		{"15 選ばれた画像が読めていない", func(p *pictureReport) { p.Stages[1].NaturalWidth = 0 },
			[]string{"2 回目（dark）: 選ばれた画像が読めていない"}},
		{"19 結果が無い", func(p *pictureReport) { p.Stages = nil }, []string{"結果が 0 件（3 件を期待"}},
		{"19 本番の関数が無い", func(p *pictureReport) { *p = pictureReport{Error: "not found"} },
			[]string{"applyPictureTheme を読めない: not found"}},
		{"20 幅の条件が成り立たない source", func(p *pictureReport) { p.Stages[1].Current, p.Stages[1].NaturalWidth = pictureOther, 0 },
			[]string{"2 回目（dark）: 幅の条件が成り立たない"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okPicture()
			tt.mutate(&got)
			expectExactly(t, checkPicture(got), tt.want)
		})
	}
}
