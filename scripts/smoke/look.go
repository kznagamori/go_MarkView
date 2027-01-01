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

	// plain は、シーケンス図の登場人物の箱と、URL を付けたノードに影を付けず、URL を付けたノードの文字を link の色と
	// 下線にするか（BUG-117。4.187.0）。偽なら Mermaid のまま（どちらにも影があり、文字はほかのノードと同じ）。
	plain bool
	link  string

	drop string // 影の「横のずれ 縦のずれ ぼかし」（shadowform.go。4.314.0）
}

// noStroke は、枠が無いときの計算後の値。
const noStroke = "none"

// ownColor は、検証用文書の「URL を付けて、書き手が文字の色も決めたノード」の色（#b91c1c）。**どちらの表示でも、この色で
// 出る**（GitHub の実物も、書き手の色を残して下線だけを付ける。DSP-024。4.190.0）。
const ownColor = "rgb(185, 28, 28)"

var (
	// defaultLook は既定の表示。**Mermaid 13 の既定のテーマのまま**（MD-080。利用者の判断。4.168.0）。資産の更新で
	// ここに落ちたら、Mermaid が既定の見た目を変えている——**新しい見た目を利用者が見てから**、ここと DSP-270 を直す。
	defaultLook = mermaidLook{name: "既定の表示", node: "rgb(240, 241, 254) rgb(106, 111, 220)", shadow: "rgba(0, 0, 0, 0.06)", edgeLine: true,
		drop: "4 4 0"}

	// githubLook は GitHub view。**GitHub の描画（いまは Mermaid 12 の neo）に合わせる**（MD-002, DSP-024）。GitHub が
	// 変わったら、lazy.js の GITHUB_DIAGRAM と IMP-231 / DSP-024 と一緒にここを変える。
	githubLook = mermaidLook{name: "GitHub view", node: "rgb(236, 236, 255) rgb(147, 112, 219)", shadow: "rgb(185, 185, 185)",
		plain: true, link: "rgb(9, 105, 218)", drop: "1 2 2"}
)

// checkMermaidLook は Mermaid の図が、その表示の見た目で描かれたかを判定する（UT-816）。**空なら合格。**
//
// **描けていないブロックは数えない**（checkMermaid が落とす）。同じ原因を 2 度数えない。
// **影やノードの色を持たない図（ガント・円グラフなど）は、見ずに通す。ただし、描けた図のどれからも読めなければ落とす**——
// 何も見ずに通ることになるためである（処理系がクラス名や影の付け方を変えたときにここへ来る）。
func checkMermaidLook(blocks []diagramBlock, want mermaidLook) []string {
	var failures []string

	drawn, nodes, shadows, edges, actors, linked, tinted := 0, 0, 0, 0, 0, 0, 0
	copies, seeThrough := 0, 0

	for _, block := range blocks {
		if block.SVG != 1 || block.Error != "" {
			continue
		}

		drawn++
		nodes += len(block.Nodes)
		shadows += block.Filtered
		edges += len(block.EdgeBoxes)
		actors += block.Actors
		linked += len(block.Linked)
		tinted += len(block.Tinted)
		copies += block.Copies
		seeThrough += block.SeeThrough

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

		checkShadowForm(block, want, add)
		checkShadowForms(block, want, add)
	}

	if drawn == 0 {
		return failures
	}

	if nodes == 0 {
		failures = append(failures, "ノードの色を読めた Mermaid の図が 1 つも無い（見た目の検査が何も見ていない）")
	}

	if shadows == 0 {
		failures = append(failures, "影（filter）の付いた要素が 1 つも無い（"+want.name+"の図には影がある。MD-080, DSP-270, DSP-024）")
	} else {
		failures = append(failures, missingShadowForms(copies, seeThrough, want.blurred())...)
	}

	if edges == 0 {
		failures = append(failures, "線のラベルの箱が 1 つも無い（枠の検査が何も見ていない）")
	}

	if actors == 0 || linked == 0 {
		failures = append(failures, fmt.Sprintf("登場人物の箱が %d 個・URL を付けたノードが %d 個（どちらも 1 個以上を期待。影の付け分けの検査が何も見ていない）", actors, linked))
	}

	if tinted == 0 {
		failures = append(failures, "書き手が文字の色を決めた、URL を付けたノードが 1 つも無い（色を残す検査が何も見ていない）")
	}

	return failures
}

// checkShadowForm は、影の付け方と、影を付ける部品の分け方を見る（UT-816 のケース 20〜26。BUG-117・BUG-118。4.187.0・
// 4.190.0）。
//
// **drop-shadow() が残っていれば落とす。** Chromium では出るので、ここの見た目は変わらない——WebKitGTK でだけ影が消える
// （NFR-061）。描画スモークが L1 の見え方の代わりに見られるのは、この付け方だけである。
func checkShadowForm(block diagramBlock, want mermaidLook, add func(string, ...any)) {
	if block.Leftovers > 0 {
		add("影が drop-shadow() のまま %d 個残っている（WebKitGTK は描かない。<filter> に替える。MD-080, IMP-231）", block.Leftovers)
	}

	if len(block.Lost) > 0 {
		add("影の <filter> が同じ図の中に見つからない: %v（IMP-231）", block.Lost)
	}

	switch {
	case want.plain && block.ActorShadows > 0:
		add("登場人物の箱 %d 個のうち %d 個に影がある（%sでは付けない。DSP-024）", block.Actors, block.ActorShadows, want.name)
	case !want.plain && block.ActorShadows != block.Actors:
		add("登場人物の箱 %d 個のうち %d 個にしか影がない（%sは Mermaid のまま。MD-080）", block.Actors, block.ActorShadows, want.name)
	}

	for _, node := range block.Linked {
		if node.Shadow == want.plain {
			add("URL を付けたノードの影の有無が %t（%sでは %t を期待。DSP-024, MD-080）", node.Shadow, want.name, !want.plain)
		}

		styled := node.Underline && node.Color == want.link
		if want.plain && !styled {
			add("URL を付けたノードの文字が %s・下線 %t（%sでは %s と下線を期待。DSP-024）", node.Color, node.Underline, want.name, want.link)
		}
		if !want.plain && (node.Underline || node.Color == githubLook.link) {
			add("URL を付けたノードの文字が %s・下線 %t（%sは Mermaid のまま。MD-080）", node.Color, node.Underline, want.name)
		}
	}

	for _, node := range block.Tinted {
		if node.Color != ownColor || node.Underline != want.plain {
			add("書き手が色を決めたノードの文字が %s・下線 %t（%sでは %s・下線 %t を期待。DSP-024）",
				node.Color, node.Underline, want.name, ownColor, want.plain)
		}
	}
}
