package main

import "fmt"

// Mermaid の図の見た目（look と影）の検査（BR-054, E2E-109 の 11, MD-080, FR-072, IMP-231, DSP-270, DSP-024, UT-816。
// BUG-021・BUG-047）。check.go が 400 行の目安（IMP-011）を超えるため分けた。

// mermaidLook は 1 つの表示（既定の表示か GitHub view）で期待する look と影。
//
// **人が書いたリテラルにする**（UT-031）。lazy.js から読み取らない——読み取ると、lazy.js から指定が消えたときに検査も
// 一緒に空になる。**2 つの表示を別々に見る**——片方だけを見ると、片方の設定がもう片方に漏れる実装が通る。
type mermaidLook struct {
	look   string
	shadow bool // 影（計算値の filter）の付いた要素があるべきか
}

var (
	// defaultLook は既定の表示。**classic のまま変えない**（MD-080。利用者の判断。4.131.0）。影は付かない（DSP-270）。
	defaultLook = mermaidLook{look: "classic"}

	// githubLook は GitHub view。**GitHub の描画に合わせる**（MD-002, DSP-024。いまは neo）。GitHub が変わったら、
	// lazy.js と IMP-231 / DSP-024 と一緒にここを変える。
	githubLook = mermaidLook{look: "neo", shadow: true}
)

// checkMermaidLook は Mermaid の図が、その表示の look で描かれたかを判定する（UT-816）。**空なら合格。**
//
// **描けていないブロックは数えない**（checkMermaid が落とす）。同じ原因を 2 度数えない。
// **data-look を持たない図は look を見ずに通す**——classic のシーケンス図は data-look を出さない
// （11.17.2 / 12.0.0 で実測）。**ただし、描けた図のどれも data-look を持たなければ落とす。**
// 何も見ずに通ることになるためである（処理系が属性の名前を変えたときにここへ来る）。
// **影は look と別に見る。** classic は影を付けず、neo は付ける（どの図に付くかは図の種類と版で違うため、
// GitHub view では「1 つも無い」だけを落とす。ケース 12）。
func checkMermaidLook(blocks []diagramBlock, want mermaidLook) []string {
	var failures []string

	drawn, seen, shadows := 0, false, 0

	for _, block := range blocks {
		if block.SVG != 1 || block.Error != "" {
			continue
		}
		drawn++
		shadows += block.Filtered

		if len(block.Looks) > 0 {
			seen = true
		}

		for _, look := range block.Looks {
			if look != want.look {
				failures = append(failures,
					fmt.Sprintf("%s: look が %s（%s を期待。IMP-231, BUG-021, BUG-047）", block.Head, look, want.look))
			}
		}

		if !want.shadow && block.Filtered > 0 {
			failures = append(failures,
				fmt.Sprintf("%s: 影（filter）の付いた要素が %d 個（DSP-270, BUG-021）", block.Head, block.Filtered))
		}
	}

	if drawn == 0 {
		return failures
	}

	if !seen {
		failures = append(failures, "data-look を持つ Mermaid の図が 1 つも無い（look の検査が何も見ていない）")
	}

	if want.shadow && shadows == 0 {
		failures = append(failures, "影（filter）の付いた要素が 1 つも無い（"+want.look+" は影を付ける。DSP-024, MD-080）")
	}

	return failures
}
