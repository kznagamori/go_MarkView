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

// TestCascadeShift は、中央からずらす量を検証する（UT-837。根拠: UI-011, FR-054 / IMP-193。4.196.0）。
//
// **縦と横を別々に数え、はみ出す向きだけ 1 段目に戻る。** 余白を求める呼び出し側（desktop/cascade_windows.go）は対象外である
// （UT-002）。E2E で見る。
func TestCascadeShift(t *testing.T) {
	for _, tt := range []struct {
		name             string
		steps, step      int
		marginX, marginY int
		wantX, wantY     int
	}{
		{"1: ずらさない", 0, 32, 100, 100, 0, 0},
		{"2: 1 段", 1, 32, 640, 110, 32, 32},
		{"3: 横の余白ちょうど", 3, 32, 96, 200, 96, 96},
		{"3: 縦の余白ちょうど", 3, 32, 200, 96, 96, 96},
		{"4: 横が 1 足りない", 3, 32, 95, 200, 32, 96},
		{"4: 縦が 1 足りない", 3, 32, 200, 95, 96, 32},
		{"5: 余白が無い", 1, 32, 0, 0, 0, 0},
		{"5: 横だけ、作業領域より広い", 1, 32, -8, 100, 0, 32},
		{"6: 表示スケール 150 %", 3, 48, 144, 144, 144, 144},
		{"6: 表示スケール 150 % で横が 1 足りない", 3, 48, 143, 144, 48, 144},
		{"8: 縦に 1 段も入らない", 4, 40, 160, 24, 160, 0},
		{"8: 横が一回りする", 5, 40, 160, 24, 40, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if x, y := CascadeShift(tt.steps, tt.step, tt.marginX, tt.marginY); x != tt.wantX || y != tt.wantY {
				t.Errorf("CascadeShift(%d, %d, %d, %d) = %d, %d, want %d, %d",
					tt.steps, tt.step, tt.marginX, tt.marginY, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}

// TestCascadeShift_Series は、同じウィンドウから続けて開いたときに、前のものと同じ位置にならないことを検証する（UT-837 の
// ケース 7。1920 × 1080・表示スケール 100 %・タスクバー 48px・既定の大きさの余白）。
func TestCascadeShift_Series(t *testing.T) {
	want := [][2]int{{32, 32}, {64, 64}, {96, 32}, {128, 64}, {160, 32}, {192, 64}, {224, 32}, {256, 64}, {288, 32}, {320, 64}, {32, 32}}
	for i, w := range want {
		if x, y := CascadeShift(i+1, 32, 320, 86); x != w[0] || y != w[1] {
			t.Errorf("%d 段目 = %d, %d, want %d, %d", i+1, x, y, w[0], w[1])
		}
	}
}
