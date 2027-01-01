package main

import "fmt"

// Mermaid が描く間に SVG を測らないことの検査（BR-054, E2E-109 の 19, MD-080, NFR-061, IMP-231, UT-833。BUG-082）。

// measureReport は、その事実。ページの collectmeasure.js と対になる。
type measureReport struct {
	Drawn int `json:"drawn"` // 描けた Mermaid の図の数
	BBox  int `json:"bbox"`  // 図を描く間に、SVG の要素の getBBox が呼ばれた回数
	Probe int `json:"probe"` // 描き終えた後に、数える仕掛けの確かめのために自分で呼んだ回数
}

// checkMeasuring は、文書の Mermaid の図を描く間に getBBox が 1 度も呼ばれなかったことを判定する（UT-833）。**空なら合格。**
//
// **4.168.0 で BUG-082 の対策を外した前提の見張りである。** 描く途中の SVG を測る作りに Mermaid が戻ったら、古い形を返す
// 描画エンジン（一部の PC の WebView2）で、また図が崩れうる。**数えられていない「0 回」を合格にしない**（Probe）。
func checkMeasuring(m measureReport) []string {
	var failures []string

	if m.Drawn == 0 {
		failures = append(failures, "Mermaid の測定: 図を 1 つも描いていない（何も見ないまま通らない）")
	}

	if m.BBox > 0 {
		failures = append(failures, fmt.Sprintf("Mermaid の測定: 描く間に SVG を %d 回測った（getBBox。0 回を期待。描く途中の測定に頼る作りに戻ったなら、BUG-082 の対策が要るかを見直す。IMP-231）", m.BBox))
	}

	if m.Probe == 0 {
		failures = append(failures, "Mermaid の測定: getBBox を数える仕掛けが働いていない")
	}

	return failures
}
