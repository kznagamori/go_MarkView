package main

import "fmt"

// 数式を描く相手の選び方の検査（UT-819 のケース 30〜33。IMP-232。BUG-234・BUG-143。4.320.0）。
//
// 本番の drawMath は、KaTeX を待ってから描く。待つ間に、表が拡大画面へ移る・文字で出すことになる・文書が替わる、の 3 つが
// 起こりうるので、ページは、呼んだ直後に 1 つずつその形にしてから、描いたかどうかを返す（collectmisc.js の collectLateMath）。

// lateMath は、検査が足した 4 つの数式を描いたか。
type lateMath struct {
	Measured bool `json:"measured"`
	Moved    bool `json:"moved"`  // 渡した器の外（画面の木の中）へ移したもの
	Kept     bool `json:"kept"`   // そのままのもの
	AsText   bool `json:"asText"` // 文字で出す印（data-as-text）を付けたもの
	Gone     bool `json:"gone"`   // 画面の木から外したもの
}

// checkLateMath は、描く相手の選び方を判定する。**空なら合格。**
func checkLateMath(got lateMath) []string {
	if !got.Measured {
		return []string{"数式を描く相手: 結果が無い（検査が何も見ていない）"}
	}

	var failures []string
	for _, c := range []struct {
		name        string
		drawn, want bool
		reason      string
	}{
		{"待つ間に器の外へ移した数式", got.Moved, true, "表の拡大画面へ移った数式が、原文の文字のまま残る。BUG-234"},
		{"そのままの数式", got.Kept, true, "何も描いていない"},
		{"待つ間に文字で出す印を付けた数式", got.AsText, false, "$ を含む文字を TeX として描く。BUG-143"},
		{"待つ間に画面の木から外した数式", got.Gone, false, "替わった後の文書のために、前の文書の数式を描き続ける"},
	} {
		if c.drawn != c.want {
			failures = append(failures, fmt.Sprintf("数式を描く相手: %sを描いた = %t（%t を期待。%s。IMP-232）", c.name, c.drawn, c.want, c.reason))
		}
	}
	return failures
}
