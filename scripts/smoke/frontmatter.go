package main

import (
	"fmt"
	"math"
	"slices"
)

// Front Matter の見た目の検査（BR-054, E2E-109 の 30, UT-845。FR-029, UI-057, MD-030, IMP-114, DSP-013, DSP-131。BUG-244。4.335.0）。
//
// 原文は「本文のコードブロックと同じ見た目」（UI-057）だが、コピーと編集の対象にしないため .code-block ではない。コードブロックに
// だけ効く規則を足すと、原文が黙って取り残される。表の状態では、行番号の高さも見る（FR-028, UI-056, IMP-267。BUG-246。4.337.0）。

// frontMatterReport は、Front Matter の見た目の事実（collectfrontmatter.js）。
type frontMatterReport struct {
	Imported bool              `json:"imported"`
	Error    string            `json:"error"`
	Looks    []frontMatterLook `json:"looks"`
	Rows     []frontMatterRow  `json:"rows"`
}

// frontMatterRow は、表の状態の一番外の行。
type frontMatterRow struct {
	Line  int     `json:"line"`  // ファイルの行
	Depth int     `json:"depth"` // 値が、何段の表から始まるか（文字なら 0）
	Gap   float64 `json:"gap"`   // 番号の中央から、値の 1 行目の文字の中央まで（px。負なら番号が上）
}

// smokeFrontMatterRows は、testdata/smoke.md の Front Matter の行（title・tags・math・owner）。
var smokeFrontMatterRows = []frontMatterRow{{Line: 2}, {Line: 3, Depth: 2}, {Line: 4}, {Line: 5, Depth: 1}}

// maxFrontMatterRowGap は、番号と文字の高さの差の許容（px。行の中央と文字の中央の、書体による差の分）。
const maxFrontMatterRowGap = 2.0

// frontMatterLook は、テーマと見え方の 1 とおりでの、字句の種類ごとの色。
type frontMatterLook struct {
	Theme  string      `json:"theme"`
	View   string      `json:"view"`   // 空なら既定の表示、"github" なら GitHub view
	Source []tokenLook `json:"source"` // Front Matter の原文
	Code   []tokenLook `json:"code"`   // 同じ原文を入れた、本文の YAML のコードブロック
}

type tokenLook struct {
	Class  string `json:"class"` // chroma のクラス
	Color  string `json:"color"`
	Weight string `json:"weight"`
}

// wantYAMLColors は、YAML のキー（nt）と引用符の無い値（l）の色（DSP-013 の、言語とクラスの組ごとの割り当て）。**人が書いた値**（UT-031）。
var wantYAMLColors = []struct{ theme, class, color string }{
	{"light", "nt", "rgb(5, 80, 174)"},
	{"light", "l", "rgb(10, 48, 105)"},
	{"dark", "nt", "rgb(126, 231, 135)"},
	{"dark", "l", "rgb(165, 214, 255)"},
}

// checkFrontMatter は、Front Matter の見た目を判定する（UT-845。**空なら合格**）。
func checkFrontMatter(got frontMatterReport) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "Front Matter の見た目: "+fmt.Sprintf(format, args...))
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	for _, theme := range []string{"light", "dark"} {
		for _, view := range []string{"", "github"} {
			label := fmt.Sprintf("%s・GitHub view %t", theme, view != "")
			i := slices.IndexFunc(got.Looks, func(l frontMatterLook) bool { return l.Theme == theme && l.View == view })
			if i < 0 {
				add("%s: 結果が無い（検査が何も見ていない）", label)
				continue
			}

			look := got.Looks[i]
			if !slices.Equal(look.Source, look.Code) {
				add("%s: 原文の字句の色と太さが、本文の YAML のコードと違う（原文 %v / コード %v。UI-057, BUG-244）", label, look.Source, look.Code)
			}
			for _, want := range wantYAMLColors {
				if want.theme == theme && tokenColor(look.Source, want.class) != want.color {
					add("%s: 原文の .%s の色が %q（%q を期待。DSP-013）", label, want.class, tokenColor(look.Source, want.class), want.color)
				}
			}
		}
	}

	same := func(a, b frontMatterRow) bool { return a.Line == b.Line && a.Depth == b.Depth }
	if !slices.EqualFunc(got.Rows, smokeFrontMatterRows, same) {
		add("表の行が %+v（行と入れ子の深さは %+v を期待。検査が何も見ていない）", got.Rows, smokeFrontMatterRows)
		return failures
	}
	for _, row := range got.Rows {
		if math.Abs(row.Gap) > maxFrontMatterRowGap {
			add("%d 行目（値の入れ子 %d 段）の番号が、値の文字と %.1f px ずれている（%.0f px 以内を期待。UI-056, IMP-267, BUG-246）",
				row.Line, row.Depth, row.Gap, maxFrontMatterRowGap)
		}
	}

	return failures
}

// tokenColor は、字句の種類 class の色を返す。無ければ空文字。
func tokenColor(tokens []tokenLook, class string) string {
	for _, t := range tokens {
		if t.Class == class {
			return t.Color
		}
	}
	return ""
}
