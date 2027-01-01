package main

import (
	"fmt"
	"math"
)

// WaveDrom の曲線の矢じりの向きの検査（BR-054, UT-825 の checkWaveCurves。MD-088, IMP-234, NFR-061。BUG-130。4.187.0）。
//
// 矢じりの向きは、曲線の端と、その隣の制御点を結ぶ方向で決まる。WaveDrom は `-~>` と `<-~>` の 2 つを同じ位置に書くので、
// WebKitGTK は向きを決められず、いつも右へ向ける。本番の wave.js は、その制御点だけを、もう 1 つの制御点の方へ 0.1 % ずらす。
// **描画スモークは Chromium しか起動しないので、矢じりの向きそのものは見えない**（NFR-061）。見るのは、2 つの点が離れて
// いることと、**ほかの線を動かしていないこと**である。

// wavePoint は、曲線の始まりからの位置（SVG の `c` の相対座標）。
type wavePoint [2]float64

// waveCurve は曲線 1 本（collectwave.js の curvesOf）。始まりは (0, 0) とする。
type waveCurve struct {
	ID    string    `json:"id"`    // WaveDrom の付ける id（gmark_<始まり>_<終わり>）
	Start bool      `json:"start"` // 始まりに矢じりがあるか（marker-start）
	End   bool      `json:"end"`   // 終わりに矢じりがあるか（marker-end）
	C1    wavePoint `json:"c1"`    // 始まりの側の制御点
	C2    wavePoint `json:"c2"`    // 終わりの側の制御点
	To    wavePoint `json:"to"`    // 終わりの点
}

// waveForm は、曲線の書き方 1 つの、WaveDrom の決めた形。C1 と C2 は、始まりから終わりまでの差に掛ける割合（横, 縦）。
type waveForm struct {
	Edge       string // testdata/smoke.md の書き方
	Start, End bool
	C1, C2     wavePoint
	Stuck      bool // 終わりの点と C2 が同じ位置にある書き方か（ずらす対象）
}

// waveForms は、testdata/smoke.md の 2 つの波形に書いた曲線。**ずらす対象でない書き方を必ず混ぜる**——どの曲線もずらす実装は、
// ずらす対象だけを見ても分からない。d~->a は、始まりの側が同じ位置だが、そこに矢じりが無い。
var waveForms = map[string]waveForm{
	"gmark_a_b": {Edge: "a~>b", End: true, C1: wavePoint{.7, 0}, C2: wavePoint{.3, 1}},
	"gmark_c_d": {Edge: "c~d", C1: wavePoint{.7, 0}, C2: wavePoint{.3, 1}},
	"gmark_a_d": {Edge: "a-~>d", End: true, C1: wavePoint{.7, 0}, C2: wavePoint{1, 1}, Stuck: true},
	"gmark_b_d": {Edge: "b<-~>d", Start: true, End: true, C1: wavePoint{.7, 0}, C2: wavePoint{1, 1}, Stuck: true},
	"gmark_b_c": {Edge: "b~->c", End: true, C1: wavePoint{0, 0}, C2: wavePoint{.3, 1}},
}

const (
	waveNear  = 0.001 // 位置が同じとみなす差（px）。WaveDrom は小数をそのまま書く
	waveShift = 0.01  // ずらしてよい量の上限（制御点どうしの距離に対する割合）。本番は 0.001
)

func (p wavePoint) minus(q wavePoint) wavePoint { return wavePoint{p[0] - q[0], p[1] - q[1]} }
func (p wavePoint) length() float64             { return math.Hypot(p[0], p[1]) }
func (p wavePoint) near(q wavePoint) bool       { return p.minus(q).length() <= waveNear }

// checkWaveCurves は、1 つの図の曲線を判定する（UT-825。**空なら合格**）。
func checkWaveCurves(curves []waveCurve) []string {
	var failures []string

	seen := map[string]bool{}
	for _, curve := range curves {
		form, ok := waveForms[curve.ID]
		if !ok {
			failures = append(failures, fmt.Sprintf("見分けられない曲線 %q がある（testdata/smoke.md と wavecurve.go の食い違い）", curve.ID))

			continue
		}

		seen[curve.ID] = true
		add := func(format string, args ...any) {
			failures = append(failures, fmt.Sprintf("曲線 %s: %s", form.Edge, fmt.Sprintf(format, args...)))
		}

		if curve.Start != form.Start || curve.End != form.End {
			add("矢じりが 始まり %t・終わり %t（%t・%t を期待）", curve.Start, curve.End, form.Start, form.End)
		}

		c1 := wavePoint{form.C1[0] * curve.To[0], form.C1[1] * curve.To[1]}
		c2 := wavePoint{form.C2[0] * curve.To[0], form.C2[1] * curve.To[1]}
		if !curve.C1.near(c1) {
			add("始まりの側の制御点が %v（%v を期待。矢じりの直しが、ほかの所を動かしている。IMP-234）", curve.C1, c1)
		}

		if !form.Stuck {
			if !curve.C2.near(c2) {
				add("終わりの側の制御点が %v（%v を期待。ずらすのは、矢じりのある端と同じ位置のものだけ。IMP-234）", curve.C2, c2)
			}

			continue
		}

		// **ずらした先は、もう 1 つの制御点の方でなければならない**——ほかの方へずらすと、矢じりが別の向きになる
		gap, whole := curve.To.minus(curve.C2), curve.To.minus(curve.C1)
		along := gap[0]*whole[0] + gap[1]*whole[1]
		switch {
		case gap.length() == 0:
			add("終わりの点と、隣の制御点が同じ位置 %v にある（WebKitGTK で矢じりがいつも右を向く。MD-088, IMP-234）", curve.To)
		case gap.length() > waveShift*whole.length():
			add("終わりの側の制御点が %v（終わりの点 %v から離れすぎ。線の形が変わる。IMP-234）", curve.C2, curve.To)
		case along < 0.999*gap.length()*whole.length():
			add("終わりの側の制御点が %v（始まりの側の制御点 %v の方へずらしていない。IMP-234）", curve.C2, curve.C1)
		}
	}

	for _, id := range []string{"gmark_a_b", "gmark_c_d", "gmark_a_d", "gmark_b_d", "gmark_b_c"} {
		if !seen[id] {
			failures = append(failures, fmt.Sprintf("曲線 %s が図に無い（矢じりの検査が何も見ていない）", waveForms[id].Edge))
		}
	}

	return failures
}
