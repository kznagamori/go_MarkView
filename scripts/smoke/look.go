package main

import "fmt"

// Mermaid の図の見た目（ノードと影と、線のラベルの箱の色）の検査（BR-054, E2E-109 の 11, MD-080, FR-072, IMP-231, DSP-270,
// DSP-024, UT-816。BUG-021・BUG-047）。check.go が 400 行の目安（IMP-011）を超えるため分けた。
//
// **4.168.0 で、Mermaid 13 に合わせて書き直した。** 12 までは data-look の値を見ていたが、13 は出さない。計算後の色を見る。

// mermaidLook は 1 つの表示（既定の表示か GitHub view）で期待する色。どれも Light のときの計算後の値。
//
// **人が書いたリテラルにする**（UT-031）。lazy.js や同梱資産から読み取らない——読み取ると、指定が消えたときに検査も
// 一緒に空になる。**2 つの表示を別々に見る**——片方だけを見ると、片方の設定がもう片方に漏れる実装が通る。
type mermaidLook struct {
	name     string
	node     string // フローチャートのノードの地と枠の色
	shadow   string // 影の色
	edgeLine bool   // 線のラベルの箱に枠があるべきか
}

// noStroke は、枠が無いときの計算後の値。
const noStroke = "none"

var (
	// defaultLook は既定の表示。**Mermaid 13 の既定のテーマのまま**（MD-080。利用者の判断。4.168.0）。資産の更新で
	// ここに落ちたら、Mermaid が既定の見た目を変えている——**新しい見た目を利用者が見てから**、ここと DSP-270 を直す。
	defaultLook = mermaidLook{name: "既定の表示", node: "rgb(240, 241, 254) rgb(106, 111, 220)", shadow: "rgba(0, 0, 0, 0.06)", edgeLine: true}

	// githubLook は GitHub view。**GitHub の描画（いまは Mermaid 12 の neo）に合わせる**（MD-002, DSP-024）。GitHub が
	// 変わったら、lazy.js の GITHUB_DIAGRAM と IMP-231 / DSP-024 と一緒にここを変える。
	githubLook = mermaidLook{name: "GitHub view", node: "rgb(236, 236, 255) rgb(147, 112, 219)", shadow: "rgb(185, 185, 185)"}
)

// checkMermaidLook は Mermaid の図が、その表示の見た目で描かれたかを判定する（UT-816）。**空なら合格。**
//
// **描けていないブロックは数えない**（checkMermaid が落とす）。同じ原因を 2 度数えない。
// **影やノードの色を持たない図（ガント・円グラフなど）は、見ずに通す。ただし、描けた図のどれからも読めなければ落とす**——
// 何も見ずに通ることになるためである（処理系がクラス名や影の付け方を変えたときにここへ来る）。
func checkMermaidLook(blocks []diagramBlock, want mermaidLook) []string {
	var failures []string

	drawn, nodes, shadows, edges := 0, 0, 0, 0

	for _, block := range blocks {
		if block.SVG != 1 || block.Error != "" {
			continue
		}

		drawn++
		nodes += len(block.Nodes)
		shadows += block.Filtered
		edges += len(block.EdgeBoxes)

		add := func(format string, args ...any) {
			failures = append(failures, block.Head+": "+fmt.Sprintf(format, args...))
		}

		for _, node := range block.Nodes {
			if node != want.node {
				add("ノードの色が %s（%sは %s を期待。MD-080, IMP-231）", node, want.name, want.node)
			}
		}

		for _, shadow := range block.Shadows {
			if shadow != want.shadow {
				add("影の色が %s（%sは %s を期待。DSP-270, DSP-024）", shadow, want.name, want.shadow)
			}
		}

		for _, stroke := range block.EdgeBoxes {
			if (stroke != noStroke) != want.edgeLine {
				add("線のラベルの箱の枠が %s（%sの見た目と違う。IMP-231）", stroke, want.name)
			}
		}
	}

	if drawn == 0 {
		return failures
	}

	if nodes == 0 {
		failures = append(failures, "ノードの色を読めた Mermaid の図が 1 つも無い（見た目の検査が何も見ていない）")
	}

	if shadows == 0 {
		failures = append(failures, "影（filter）の付いた要素が 1 つも無い（"+want.name+"の図には影がある。MD-080, DSP-270, DSP-024）")
	}

	if edges == 0 {
		failures = append(failures, "線のラベルの箱が 1 つも無い（枠の検査が何も見ていない）")
	}

	return failures
}
