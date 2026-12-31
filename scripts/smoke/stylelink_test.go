package main

import (
	"strings"
	"testing"
)

// okFrames は、GitHub の見た目で、URL を付けたノードを持つ図の枠（UT-835 のケース 30）。ほかの図には無い。
func okFrames(name string, dark bool) []nodeFrame {
	switch {
	case name == "classDef" && dark:
		return []nodeFrame{{true, "#7a3e00"}, {true, "#cccccc"}, {false, "gradient"}}
	case name == "classDef":
		return []nodeFrame{{true, "#7a3e00"}, {true, "#9370db"}, {false, "#9370db"}}
	case name == "themeVariables" && dark:
		return []nodeFrame{{true, "#7a3e00"}, {false, "gradient"}}
	case name == "themeVariables":
		return []nodeFrame{{true, "#7a3e00"}, {false, "#7a3e00"}}
	}
	return nil
}

// TestCheckDiagramStyle_LinkFrames は、URL を付けたノードの枠の判定を検証する（UT-835 のケース 31〜33。根拠: MD-080, FR-072 /
// IMP-231, DSP-024。4.322.0。BUG-236）。合格する側（ケース 30）は TestCheckDiagramStyle が見る。
func TestCheckDiagramStyle_LinkFrames(t *testing.T) {
	tests := []struct {
		name        string
		stage, figs string
		frames      []nodeFrame
		want        string
	}{
		{"31 GitHub view の Dark で濃淡のまま", "dark/github-view", "classDef", []nodeFrame{{true, "#7a3e00"}, {true, "gradient"}, {false, "gradient"}}, "枠が [#7a3e00 gradient]（[#7a3e00 #cccccc] を期待"},
		{"31 設定の GitHub の Dark で濃淡のまま", "dark/github", "classDef", []nodeFrame{{true, "#7a3e00"}, {true, "gradient"}, {false, "gradient"}}, "枠が [#7a3e00 gradient]（[#7a3e00 #cccccc] を期待"},
		{"31 書き手が決めたノードの枠まで塗り替えた", "dark/github", "classDef", []nodeFrame{{true, "#cccccc"}, {false, "gradient"}}, "枠が [#cccccc]（[#7a3e00 #cccccc] を期待"},
		{"31 図の書いた色でなく、決め打ちの色", "dark/github-view", "themeVariables", []nodeFrame{{true, "#cccccc"}, {false, "gradient"}}, "枠が [#cccccc]（[#7a3e00] を期待"},
		{"32 URL の無いノードまで 1 色", "dark/github-view", "classDef", []nodeFrame{{true, "#7a3e00"}, {true, "#cccccc"}, {false, "#cccccc"}}, "URL の無いノードの枠が、グラデーションでない"},
		{"33 URL を付けたノードが無い", "light/github", "classDef", []nodeFrame{{false, "#9370db"}}, "枠が 0 個・ほかの枠が 1 個"},
		{"33 ほかのノードが無い", "dark/github", "themeVariables", []nodeFrame{{true, "#7a3e00"}}, "枠が 1 個・ほかの枠が 0 個"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okStyle()
			figureAt(t, &got, tt.stage, tt.figs).Frames = tt.frames
			failures := checkDiagramStyle(got)
			if len(failures) != 1 {
				t.Fatalf("失敗 = %q, want 1 件", failures)
			}
			for _, part := range []string{tt.stage, tt.figs, tt.want} {
				if !strings.Contains(failures[0], part) {
					t.Errorf("失敗 = %s\nwant %q を含むこと", failures[0], part)
				}
			}
		})
	}
}
