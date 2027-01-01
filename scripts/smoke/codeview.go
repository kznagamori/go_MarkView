package main

import (
	"fmt"
	"slices"
	"strings"
)

// 図とコードの切り替えの検査（BR-054, UT-838。FR-124, FR-160, IMP-257, IMP-269, IMP-281, DSP-270, DSP-272。4.187.0）。
//
// 本番の codeview.js で、描き終えた図をコードに替えて、図に戻す。**図の要素を作り直していないこと**も見る——作り直すと、
// 重い PlantUML では戻すたびに何秒も待ち、拡大画面と原寸表示の対象も失う。
// ボタン・キー・押した図の位置を保つことは、ここでは見えない（E2E-353 ほか）。

// codeViewReport はページから返る事実（collectcodeview.js と対になる）。Blocks は assets 部、Turns は github 部だけが入る。
type codeViewReport struct {
	Imported bool        `json:"imported"`
	Error    string      `json:"error"`
	Blocks   []codeBlock `json:"blocks"`
	Turns    []codeTurn  `json:"turns"`
}

// codeBlock は図 1 つの、切り替える前・コードにした後・戻した後の見え方。
type codeBlock struct {
	Block    int      `json:"block"` // 図のブロックの一覧（refReport.Blocks）の何番目か
	Kind     string   `json:"kind"`
	Original []string `json:"original"` // 描く前に Go が出していた原文の行
	Source   string   `json:"source"`   // data-source
	Quote    string   `json:"quote"`    // 図のコードに付けたコメントの、控えた文字
	Views    []codeAt `json:"views"`
}

type codeAt struct {
	Shown   bool     `json:"shown"`   // isCodeShown
	Same    bool     `json:"same"`    // 図の要素が、はじめと同じものか
	Figures int      `json:"figures"` // 見えている図の器の数
	Sources int      `json:"sources"` // 見えている原文の pre の数
	Lines   []string `json:"lines"`   // 見えている原文の行
	Label   string   `json:"label"`   // ボタンの、支援技術に対する名前
	Lost    bool     `json:"lost"`    // コメントの元の文字が見つからないか
	Marked  string   `json:"marked"`  // コメントの範囲の文字（ハイライトする所）
}

// codeTurn は、コードを見せたまま描き直しや GitHub view の切り替えを挟んだときの、図 1 つの見え方。
type codeTurn struct {
	Kind    string `json:"kind"`
	Sources int    `json:"sources"`
	Figures int    `json:"figures"`
	Fresh   bool   `json:"fresh"` // 描いてある図が、いまの見え方（テーマ・図の見た目）のものか
}

// codeViewNames は、見え方の名前と、ボタンの名前の期待（押すと出るほうを言う。UI-053）。
var codeViewNames = []struct{ name, label string }{{"切り替える前", ""}, {"コード", "Show diagram"}, {"図に戻した後", "Show code"}}

// checkCodeViews は、描いた図の 1 つずつの切り替えを判定する（UT-838。**空なら合格**）。layout は図の並び（どれが描けるはずか）。
func checkCodeViews(layout refLayout, got codeViewReport) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "図とコードの切り替え: "+fmt.Sprintf(format, args...))
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	seen := map[int]bool{}
	for _, b := range got.Blocks {
		seen[b.Block] = true
		at := fmt.Sprintf("[%s %d]", b.Kind, b.Block)

		if want := strings.Split(strings.TrimSuffix(b.Source, "\n"), "\n"); len(b.Views) != 3 || !slices.Equal(b.Original, want) {
			add("%s 見え方が %d 件・描く前の原文が %d 行（3 件と %d 行を期待。検査が何も見ていない）", at, len(b.Views), len(b.Original), len(want))
			continue
		}
		for i, v := range b.Views {
			name, code := codeViewNames[i].name, i == 1
			figures, sources, marked := 1, 0, ""
			if code {
				figures, sources, marked = 0, 1, b.Quote
			}

			if v.Shown != code || v.Figures != figures || v.Sources != sources {
				add("%s %s: isCodeShown %t・見えている図 %d・原文 %d（%t・%d・%d を期待。FR-124）", at, name, v.Shown, v.Figures, v.Sources, code, figures, sources)
			}
			if code && !slices.Equal(v.Lines, b.Original) {
				add("%s %s: 原文が %d 行で、Go の出力の %d 行と違う（行番号・検索・コメントの位置がずれる。IMP-257）", at, name, len(v.Lines), len(b.Original))
			}
			if !v.Same {
				add("%s %s: 図の要素が、はじめと違う（描き直している。IMP-257）", at, name)
			}
			if v.Label != codeViewNames[i].label {
				add("%s %s: ボタンの名前が %q（%q を期待。UI-053）", at, name, v.Label, codeViewNames[i].label)
			}
			if v.Lost || v.Marked != marked {
				add("%s %s: コードに付けたコメントが、見つからない = %t・範囲 %q（false・%q を期待。FR-160, IMP-281）", at, name, v.Lost, v.Marked, marked)
			}
		}
	}

	for i, spec := range layout.Blocks {
		if spec.Origin == originGFM && spec.Kind != blockCode && !spec.Undrawable && !seen[i] {
			add("[%s %d] 描けるはずの図の結果が無い", spec.Kind, i)
		}
	}
	return failures
}

// checkCodeTurns は、コードを見せたまま、テーマを替え、GitHub view を出入りしたときを判定する（UT-838 のケース 7・8）。
// **どの時点でも、原文は 1 つだけ見える。** 図に戻したときは、いまのテーマで描いた図でなければならない。
func checkCodeTurns(got codeViewReport) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "コードを見せたままの切り替え: "+fmt.Sprintf(format, args...))
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	kinds := []string{"mermaid", "plantuml", "wavedrom"}
	turns := []string{"コードにした後", "テーマを替えた後", "GitHub view を入れた後", "切った後", "図に戻した後"}
	if len(got.Turns) != len(kinds)*len(turns) {
		add("結果が %d 件（%d 件を期待）", len(got.Turns), len(kinds)*len(turns))
		return failures
	}
	for i, turn := range got.Turns {
		sources, figures, last := 1, 0, i/len(kinds) == len(turns)-1
		if last {
			sources, figures = 0, 1
		}
		if turn.Kind != kinds[i%len(kinds)] || turn.Sources != sources || turn.Figures != figures {
			add("%s [%s]: 見えている原文 %d・図 %d（%s の %d・%d を期待。IMP-257, IMP-269）", turns[i/len(kinds)], turn.Kind, turn.Sources, turn.Figures, kinds[i%len(kinds)], sources, figures)
		}
		if last && !turn.Fresh {
			add("%s [%s]: 前のテーマで描いた図が出る（FR-124, IMP-230）", turns[i/len(kinds)], turn.Kind)
		}
	}
	return failures
}
