package main

import "fmt"

// 画面の枠からのはみ出しの検査（BR-054, E2E-109 の 17, UI-050, IMP-202, IMP-231, DSP-270, UT-828。BUG-057）。
//
// **同梱資産は、渡した要素の外（body の末尾）にも要素を足す。** Mermaid のツールチップの要素が #app のすぐ下に 6 px の
// 高さを足し、末尾近くの見出しへ移ると画面全体がずれて戻らなくなった。ここでは症状ではなく原因——**枠の外に余分な
// 大きさができていること**——を見る。ページの枠は本番の index.html そのものを使う（server.go の buildPage）。

// boxSize は要素の中身の大きさと表示領域の大きさ（px）。
type boxSize struct {
	ScrollWidth  int `json:"scrollWidth"`
	ScrollHeight int `json:"scrollHeight"`
	ClientWidth  int `json:"clientWidth"`
	ClientHeight int `json:"clientHeight"`
}

// overflowReport は図と数式を描き終えた後の、html と body の大きさ（collectmisc.js の collectOverflow と対になる）。
type overflowReport struct {
	Drawn bool    `json:"drawn"` // 図と数式を描き終えてから測ったか
	HTML  boxSize `json:"html"`
	Body  boxSize `json:"body"`
}

// checkPageOverflow はページの高さと幅が画面を超えていないかを判定する（UT-828）。**空なら合格。**
//
// **html と body の両方を見る**——どちらがスクロールする要素になるかは、枠の CSS で変わる。
func checkPageOverflow(got overflowReport) []string {
	if !got.Drawn {
		return []string{"画面の枠: 図を描き終える前に測った（足された要素は描いた後に現れる。UT-828）"}
	}

	var failures []string

	for _, box := range []struct {
		name string
		size boxSize
	}{{"html", got.HTML}, {"body", got.Body}} {
		size := box.size

		// **0 のまま通さない。** 測れていなければ、はみ出しも 0 になる。
		if size.ScrollWidth <= 0 || size.ScrollHeight <= 0 || size.ClientWidth <= 0 || size.ClientHeight <= 0 {
			failures = append(failures, fmt.Sprintf("画面の枠: %s の大きさを測れていない（中身 %d×%d、表示領域 %d×%d）",
				box.name, size.ScrollWidth, size.ScrollHeight, size.ClientWidth, size.ClientHeight))

			continue
		}

		if over := size.ScrollWidth - size.ClientWidth; over > 0 {
			failures = append(failures,
				fmt.Sprintf("画面の枠: %s の中身が横に %d px はみ出している（BUG-057）", box.name, over))
		}

		if over := size.ScrollHeight - size.ClientHeight; over > 0 {
			failures = append(failures,
				fmt.Sprintf("画面の枠: %s の中身が縦に %d px はみ出している（BUG-057）", box.name, over))
		}
	}

	return failures
}
