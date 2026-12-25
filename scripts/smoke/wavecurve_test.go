// WaveDrom の曲線の矢じりの向きの判定に対するテスト（UT-825 の checkWaveCurves。BUG-130。4.187.0）。
package main

import "testing"

// waveCurvesOK は、本番の wave.js が直した後の曲線。**座標は人が書いたリテラルにする**（UT-031）。終わりの点は (80, 60)。
func waveCurvesOK() []waveCurve {
	to := wavePoint{80, 60}

	return []waveCurve{
		{ID: "gmark_a_b", End: true, C1: wavePoint{56, 0}, C2: wavePoint{24, 60}, To: to},
		{ID: "gmark_c_d", C1: wavePoint{56, 0}, C2: wavePoint{24, 60}, To: to},
		{ID: "gmark_a_d", End: true, C1: wavePoint{56, 0}, C2: wavePoint{79.976, 59.94}, To: to},
		{ID: "gmark_b_d", Start: true, End: true, C1: wavePoint{56, 0}, C2: wavePoint{79.976, 59.94}, To: to},
		{ID: "gmark_b_c", End: true, C1: wavePoint{0, 0}, C2: wavePoint{24, 60}, To: to},
	}
}

// TestCheckWaveCurves は UT-825 の「曲線の矢じりの向き」の表を検証する。
func TestCheckWaveCurves(t *testing.T) {
	const (
		straight = iota // a~>b
		plain           // c~d（矢じり無し）
		stuck           // a-~>d
		both            // b<-~>d
		started         // b~->c（始まりの側が同じ位置だが、そこに矢じりが無い）
	)

	tests := []struct {
		name   string
		mutate func([]waveCurve) []waveCurve
		want   []string
	}{
		{"1 直した後の形なら合格する", nil, nil},
		{"2 終わりの点と制御点が同じ位置なら落ちる（WaveDrom のまま。BUG-130）", func(c []waveCurve) []waveCurve {
			c[stuck].C2 = wavePoint{80, 60}
			return c
		}, []string{"曲線 a-~>d: 終わりの点と、隣の制御点が同じ位置 [80 60]"}},
		{"2 両方に矢じりのある書き方だけが残っても落ちる", func(c []waveCurve) []waveCurve {
			c[both].C2 = wavePoint{80, 60}
			return c
		}, []string{"曲線 b<-~>d: 終わりの点と、隣の制御点が同じ位置"}},
		{"3 ずらしすぎれば落ちる（線の形が変わる）", func(c []waveCurve) []waveCurve {
			c[stuck].C2 = wavePoint{77.6, 54}
			return c
		}, []string{"曲線 a-~>d: 終わりの側の制御点が [77.6 54]（終わりの点 [80 60] から離れすぎ"}},
		{"3 もう 1 つの制御点と違う方へずらせば落ちる（矢じりが別の向きになる）", func(c []waveCurve) []waveCurve {
			c[stuck].C2 = wavePoint{79.94, 60}
			return c
		}, []string{"曲線 a-~>d: 終わりの側の制御点が [79.94 60]（始まりの側の制御点 [56 0] の方へずらしていない"}},
		{"4 ずらす対象でない曲線の制御点が動けば落ちる", func(c []waveCurve) []waveCurve {
			c[straight].C2 = wavePoint{24.032, 59.94}
			return c
		}, []string{"曲線 a~>b: 終わりの側の制御点が [24.032 59.94]"}},
		{"4 矢じりの無い曲線が動いても落ちる", func(c []waveCurve) []waveCurve {
			c[plain].C1 = wavePoint{55.9, 0}
			return c
		}, []string{"曲線 c~d: 始まりの側の制御点が [55.9 0]"}},
		{"4 矢じりの無い始まりの側の制御点をずらせば落ちる", func(c []waveCurve) []waveCurve {
			c[started].C1 = wavePoint{0.024, 0.06}
			return c
		}, []string{"曲線 b~->c: 始まりの側の制御点が [0.024 0.06]"}},
		{"5 矢じりが消えれば落ちる", func(c []waveCurve) []waveCurve {
			c[both].Start = false
			return c
		}, []string{"曲線 b<-~>d: 矢じりが 始まり false・終わり true"}},
		{"6 曲線が 1 つも読めなければ落ちる（何も見ずに通らない）", func([]waveCurve) []waveCurve { return nil },
			[]string{"a~>b が図に無い", "c~d が図に無い", "a-~>d が図に無い", "b<-~>d が図に無い", "b~->c が図に無い"}},
		{"6 知らない曲線があれば落ちる", func(c []waveCurve) []waveCurve {
			return append(c, waveCurve{ID: "gmark_x_y", To: wavePoint{1, 1}})
		}, []string{`見分けられない曲線 "gmark_x_y"`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			curves := waveCurvesOK()
			if tt.mutate != nil {
				curves = tt.mutate(curves)
			}

			expectExactly(t, checkWaveCurves(curves), tt.want)
		})
	}
}
