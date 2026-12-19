package main

import "testing"

// UT-833: Mermaid が描く間に SVG を測らないことの判定（MD-080, BR-054, NFR-061, IMP-231。BUG-082。4.168.0）。期待値は人が
// 書いたリテラル（UT-031）。
func TestCheckMeasuring(t *testing.T) {
	cases := []struct {
		name string
		in   measureReport
		want int // 失敗の数
	}{
		{"1: 測っていない。数える仕掛けは働いている", measureReport{Drawn: 8, BBox: 0, Probe: 1}, 0},
		{"2: 描く間に SVG を測った（BUG-082 の前提が崩れた）", measureReport{Drawn: 8, BBox: 3, Probe: 1}, 1},
		{"3: 数える仕掛けが働いていない", measureReport{Drawn: 8, BBox: 0, Probe: 0}, 1},
		{"4: 図を 1 つも描いていない", measureReport{Drawn: 0, BBox: 0, Probe: 1}, 1},
		{"5: 何も返っていない", measureReport{}, 2},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := checkMeasuring(c.in); len(got) != c.want {
				t.Errorf("失敗が %d 件（%d 件を期待）: %v", len(got), c.want, got)
			}
		})
	}
}
