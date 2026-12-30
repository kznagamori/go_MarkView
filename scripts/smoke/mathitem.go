package main

import (
	"fmt"
	"math"
)

// mathItem は、```math から始まるリストの項目 1 つの、項目の高さと式の位置（DSP-024。BUG-228）。
//
// 項目の印（黒丸と番号）と式の高さをそろえるために、式は少し下がる。その量は、式を置く箱の種類で変わる。
type mathItem struct {
	TeX    string  `json:"tex"`    // KaTeX が残したソース
	Own    itemBox `json:"own"`    // 画面の項目
	Ref    itemBox `json:"ref"`    // GitHub と同じ作りの項目（検査が足して取り除く）
	Marked string  `json:"marked"` // 項目の印の行が要るエンジンのつもりのときの、式の箱（.katex-display）の display
}

// itemBox は、項目の高さと、項目の上端から式の上端まで（px）。
type itemBox struct {
	Height float64 `json:"height"`
	Top    float64 `json:"top"`
}

// smokeMathItems は testdata/smoke.md の、```math から始まる項目の式の並び。**人が書いた値**（UT-031）。
var smokeMathItems = []string{`m_3 = 3`, `x`}

// maxMathItemOffset は、GitHub と同じ作りの項目とのずれの、受け入れる大きさ（px）。直す前のずれ（W1 で 0.5px と 0.64px）より小さくする。
const maxMathItemOffset = 0.1

// checkMathItems は、GitHub view の間、式から始まる項目が GitHub と同じ作りの項目と同じ高さになることと、項目の印の行が要るエンジンでは、
// 式の箱を行の中の箱のままにすることを見る（BUG-174 を崩さない）。
func checkMathItems(set *failureSet, stage githubStage) {
	if len(stage.MathItems) != len(smokeMathItems) {
		set.add(fmt.Sprintf("式から始まる項目が %d 個（%d 個を期待）", len(stage.MathItems), len(smokeMathItems)), 0)
		return
	}
	for i, item := range stage.MathItems {
		switch want := smokeMathItems[i]; {
		case item.TeX != want:
			set.add(fmt.Sprintf("式から始まる項目が %q（%q を期待）", item.TeX, want), i)
		case item.Marked != "inline-block":
			set.add(fmt.Sprintf("式 %q の箱が、項目の印の行が要るエンジンでも %q（inline-block を期待。DSP-271）", want, item.Marked), i)
		case stage.On && (differs(item.Own.Height, item.Ref.Height) || differs(item.Own.Top, item.Ref.Top)):
			set.add(fmt.Sprintf("式 %q から始まる項目の高さが %.2fpx・式の位置が %.2fpx（GitHub と同じ作りでは %.2fpx・%.2fpx。DSP-024）",
				want, item.Own.Height, item.Own.Top, item.Ref.Height, item.Ref.Top), i)
		}
	}
}

// differs は、2 つの長さが受け入れる大きさを超えて違うかを返す。小数 2 桁に丸めてから比べる（ちょうどの値を、計算の誤差で落とさない）。
func differs(a, b float64) bool {
	return math.Round(math.Abs(a-b)*100)/100 > maxMathItemOffset
}
