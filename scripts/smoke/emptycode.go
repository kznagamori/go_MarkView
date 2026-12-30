package main

import (
	"fmt"
	"math"
)

// emptyCode は、中身が空のコードブロック 1 つの、計算後の高さ（DSP-250, DSP-024。BUG-193）。
type emptyCode struct {
	Name   string   `json:"name"`   // 囲みの言語。無ければ空、生 HTML の <pre><code> なら "raw"
	Height float64  `json:"height"` // ブロックの高さ（px）
	Below  *float64 `json:"below"`  // コピーボタンの下の端から、ブロックの下の端まで（px）。ボタンが見えていなければ無い
}

// emptyCodeSpec は、testdata/smoke.md の空のコードブロック 1 つの、期待する高さ（px）。**人が書いた値**（UT-031）。
type emptyCodeSpec struct {
	Name         string
	Default, Git float64 // 既定の表示 / GitHub view
	AlwaysButton bool    // 既定の表示でもコピーボタンが見える
}

// smokeEmptyCodes は testdata/smoke.md の空のコードブロックの並び。44 はコピーボタンの列（28px ＋ 上下 8px）の高さで、GitHub の
// 色の付かない空のブロックと同じ。色の付く言語は、GitHub が 52px を下限にしている（どちらも公開ファイルのページで測った）。
var smokeEmptyCodes = []emptyCodeSpec{
	{Name: "", Default: 44, Git: 44, AlwaysButton: true},
	{Name: "sh", Default: 44, Git: 52, AlwaysButton: true},
	{Name: "raw", Default: 44, Git: 44},
}

// maxEmptyCodeOffset は、高さのずれの受け入れる大きさ（px）。
const maxEmptyCodeOffset = 0.5

// checkEmptyCodes は、中身が空のコードブロックの高さと、コピーボタンがブロックに収まることを見る。
func checkEmptyCodes(set *failureSet, stage githubStage) {
	if len(stage.Empties) != len(smokeEmptyCodes) {
		set.add(fmt.Sprintf("空のコードブロックが %d 個（%d 個を期待）", len(stage.Empties), len(smokeEmptyCodes)), 0)
		return
	}
	for i, code := range stage.Empties {
		spec := smokeEmptyCodes[i]
		want := spec.Default
		if stage.On {
			want = spec.Git
		}
		switch {
		case code.Name != spec.Name:
			set.add(fmt.Sprintf("空のコードブロックが %q（%q を期待）", code.Name, spec.Name), i)
		case math.Abs(code.Height-want) > maxEmptyCodeOffset:
			set.add(fmt.Sprintf("空のコードブロック %q の高さが %.1fpx（%.0fpx を期待）", spec.Name, code.Height, want), i)
		case code.Below == nil && (stage.On || spec.AlwaysButton):
			set.add(fmt.Sprintf("空のコードブロック %q に、コピーボタンが無い", spec.Name), i)
		case code.Below != nil && *code.Below < 0:
			set.add(fmt.Sprintf("空のコードブロック %q から、コピーボタンが %.1fpx はみ出している", spec.Name, -*code.Below), i)
		}
	}
}
