package session

import "testing"

// TestParseCascade は、--cascade の値の読み方を検証する（UT-837。根拠: FR-012, FR-054, UI-011 / IMP-193。4.187.0）。
//
// 使えない値でも起動は止めない。**読めない値は 0、範囲の外の数は端の値**であり、2 つを混ぜない。
func TestParseCascade(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  int
	}{
		// ケース 1: 数として読めない
		{"", 0}, {"abc", 0}, {"3.5", 0}, {"3段", 0}, {" 3", 0},
		// ケース 2: 下の境界
		{"-1", 0}, {"0", 0}, {"1", 1},
		// ケース 3: 上の境界
		{"20", 20}, {"21", 20}, {"1000", 20},
		// ケース 4: int に収まらない数
		{"99999999999999999999", 20}, {"-99999999999999999999", 0},
	} {
		if got := ParseCascade(tt.value); got != tt.want {
			t.Errorf("ParseCascade(%q) = %d, want %d", tt.value, got, tt.want)
		}
	}
}

// TestCascadeStep は、ずらしたウィンドウが作業領域に収まるかの判断を検証する（UT-837。根拠: UI-011, FR-054 / IMP-193）。
//
// 余白を求める呼び出し側（desktop/cascade_windows.go）は対象外である（UT-002）。E2E で見る。
func TestCascadeStep(t *testing.T) {
	for _, tt := range []struct {
		name             string
		steps, step      int
		marginX, marginY int
		want             int
	}{
		{"1: ずらさない", 0, 32, 100, 100, 0},
		{"2: 1 段", 1, 32, 640, 110, 1},
		{"3: 横の余白ちょうど", 3, 32, 96, 200, 3},
		{"3: 縦の余白ちょうど", 3, 32, 200, 96, 3},
		{"4: 横が 1 足りない", 3, 32, 95, 200, 0},
		{"4: 縦が 1 足りない", 3, 32, 200, 95, 0},
		{"5: 余白が無い", 1, 32, 0, 0, 0},
		{"5: 作業領域より広い", 1, 32, -8, 100, 0},
		{"6: 表示スケール 150 %", 3, 48, 144, 144, 3},
		{"6: 表示スケール 150 % で 1 足りない", 3, 48, 143, 144, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := CascadeStep(tt.steps, tt.step, tt.marginX, tt.marginY); got != tt.want {
				t.Errorf("CascadeStep(%d, %d, %d, %d) = %d, want %d", tt.steps, tt.step, tt.marginX, tt.marginY, got, tt.want)
			}
		})
	}
}
