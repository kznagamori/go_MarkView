package main

import (
	"slices"
	"strings"
	"testing"
)

// okLinkTexts は、リンクを持つ図の文字（UT-835 のケース 34）。色と地は、描いた図で測った値を書き写したもの。
func okLinkTexts(name string, stage styleStage) []styleText {
	switch name {
	case linkPlantUML:
		field, note, arrow := "#0000ff", "#0000ff", "#0000ff"
		box, paper, page := "#f1f1f1", "#feffdd", "#ffffff"
		switch {
		case stage.PlantUMLTheme == "classic":
			box, paper = "#fefece", "#fbfb77"
		case stage.Dark:
			field, note, arrow = "#79c0ff", "#79c0ff", "#79c0ff"
			box, paper, page = "#313139", "#714137", "#1b1b1b"
		case stage.PlantUMLColor == "midnight":
			field, note = "#79c0ff", "#79c0ff"
			box, paper = "#0f172a", "#0f172a"
		}
		return []styleText{{Text: "field link", Color: field, Ground: box}, {Text: "note link", Color: note, Ground: paper},
			{Text: "arrow link", Color: arrow, Ground: page}, {Text: "painted link", Color: "#0000ff", Ground: "#ffd000"}}
	case linkGantt, linkOnlyGantt:
		link, crit, plain, bar := "#003163", "#1f2240", "#1f2240", "#cccccc"
		if stage.Dark {
			link, crit, plain, bar = "#e8e9f7", "#e8e9f7", "#e8e9f7", "#1f2020"
		}
		if stage.MermaidTheme == "github" {
			link, crit = "#003163", "#003163"
		}
		red := "#ff0000"
		if stage.MermaidTheme == "mono" && !stage.Dark {
			crit, red = "#003163", "#cccccc"
		}
		texts := []styleText{{Text: "Normal link", Color: link, Ground: bar}, {Text: "Done link", Color: link, Ground: bar}}
		if name == linkOnlyGantt {
			return texts
		}
		for _, kind := range []string{"Active", "Outside of the bar"} {
			texts = append(texts, styleText{Text: kind + " link", Color: link, Ground: bar}, styleText{Text: kind + " plain", Color: plain, Ground: bar})
		}
		return append(texts, styleText{Text: "Normal plain", Color: plain, Ground: bar}, styleText{Text: "Done plain", Color: plain, Ground: bar},
			styleText{Text: "Crit link", Color: crit, Ground: red}, styleText{Text: "Crit plain", Color: plain, Ground: red})
	}
	return nil
}

// TestCheckDiagramStyle_LinkColors は、図の中のリンクの文字の色の判定を検証する（UT-835 のケース 35〜40。根拠: MD-092, FR-073 /
// IMP-231, IMP-236, DSP-275。4.331.0。BUG-241）。合格する側（ケース 34）は TestCheckDiagramStyle が見る。
func TestCheckDiagramStyle_LinkColors(t *testing.T) {
	tests := []struct {
		name, stage, figs string
		text, color       string // この文字の色を、これに変える（空なら文字を消す）
		want              []string
	}{
		{"35 Dark の矢印の上で青のまま", "dark/default", linkPlantUML, "arrow link", "#0000ff", []string{"#79c0ff を期待", "コントラスト比 2.0"}},
		{"35 Dark の note の中で青のまま", "dark/indigo", linkPlantUML, "note link", "#0000ff", []string{"#79c0ff を期待", "コントラスト比 1.0"}},
		{"36 Dark でも、明るく塗った箱の中は替えない", "dark/default", linkPlantUML, "painted link", "#79c0ff", []string{"#0000ff を期待", "コントラスト比 1.3"}},
		{"36 白い地に描く Classic は、Dark でも替えない", "dark/classic", linkPlantUML, "arrow link", "#79c0ff", []string{"#0000ff を期待", "コントラスト比 1.9"}},
		{"36 Light の矢印は替えない", "light/default", linkPlantUML, "arrow link", "#79c0ff", []string{"#0000ff を期待", "コントラスト比 1.9"}},
		{"37 Light の Midnight の箱の中で青のまま", "light/midnight", linkPlantUML, "field link", "#0000ff", []string{"#79c0ff を期待", "コントラスト比 2.1"}},
		{"37 Light の Midnight の箱の外まで替えた", "light/midnight", linkPlantUML, "arrow link", "#79c0ff", []string{"#0000ff を期待", "コントラスト比 1.9"}},
		{"38 Dark の帯の上で紺のまま", "dark/default", linkGantt, "Normal link", "#003163", []string{"#e8e9f7 を期待", "コントラスト比 1.3"}},
		{"38 Dark の帯の外に出た名前が紺のまま", "dark/mono", linkGantt, "Outside of the bar link", "#003163", []string{"#e8e9f7 を期待", "コントラスト比 1.3"}},
		{"38 読めるが、リンクの無い項目と違う色", "dark/rose", linkGantt, "Done link", "#79c0ff", []string{"#e8e9f7 を期待"}},
		{"38 写す元の無い図で紺のまま", "dark/default", linkOnlyGantt, "Done link", "#003163", []string{"コントラスト比 1.3"}},
		{"39 Light の、読めている名前まで替えた", "light/default", linkGantt, "Normal link", "#1f2240", []string{"#003163 を期待"}},
		{"39 Light の赤い帯の上で紺のまま", "light/default", linkGantt, "Crit link", "#003163", []string{"#1f2240 を期待"}},
		{"39 Light のリンクだけの図で替えた", "light/default", linkOnlyGantt, "Normal link", "#1f2240", []string{"#003163 のままを期待"}},
		{"39 GitHub の見た目で替えた", "dark/github", linkGantt, "Normal link", "#cccccc", []string{"GitHub の見た目では #003163 のままを期待"}},
		{"40 PlantUML のリンクの文字が無い", "light/default", linkPlantUML, "field link", "", []string{`文字 "field link" が無い`}},
		{"40 比べる相手の名前が無い", "dark/default", linkGantt, "Crit plain", "", []string{`文字 "Crit plain" が無い`}},
		{"40 リンクだけの図の文字が無い", "dark/default", linkOnlyGantt, "Normal link", "", []string{`文字 "Normal link" が無い`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okStyle()
			f := figureAt(t, &got, tt.stage, tt.figs)
			i := slices.IndexFunc(f.Texts, func(text styleText) bool { return text.Text == tt.text })
			if i < 0 {
				t.Fatalf("前提: 文字 %q が無い", tt.text)
			}
			if f.Texts[i].Color = tt.color; tt.color == "" {
				f.Texts = slices.Delete(f.Texts, i, i+1)
			}

			joined := strings.Join(checkDiagramStyle(got), "\n")
			for _, part := range append(tt.want, "["+tt.stage+"] "+tt.figs+":", tt.text) {
				if !strings.Contains(joined, part) {
					t.Errorf("失敗 = %q\nwant %q を含むこと", joined, part)
				}
			}
		})
	}
}
