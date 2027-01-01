package main

import "testing"

// 図とコードの切り替えの判定（UT-838。根拠: FR-124, FR-160, UI-053, BR-054 / IMP-257, IMP-269, IMP-281。4.187.0）。

// codeLayout は、描ける図 2 つ・生 HTML で偽装したもの・描けない図の並び。
var codeLayout = refLayout{Blocks: []blockSpec{
	{Origin: originGFM, Kind: blockMermaid}, {Origin: originNoKey, Kind: blockMermaid},
	{Origin: originGFM, Kind: blockWaveDrom, Undrawable: true}, {Origin: originGFM, Kind: blockPlantUML},
}}

// okCodeViews は、正しい実装の結果を作る（**期待はリテラルで書く**。UT-031）。
func okCodeViews() codeViewReport {
	block := func(index int, kind string) codeBlock {
		lines := []string{"one two", "", "  three"}

		return codeBlock{
			Block: index, Kind: kind, Original: lines, Source: "one two\n\n  three\n", Quote: "one two",
			Views: []codeAt{
				{Same: true, Figures: 1},
				{Shown: true, Same: true, Sources: 1, Lines: []string{"one two", "", "  three"}, Label: "Show diagram", Marked: "one two"},
				{Same: true, Figures: 1, Label: "Show code"},
			},
		}
	}

	got := codeViewReport{Imported: true, Blocks: []codeBlock{block(0, "mermaid"), block(3, "plantuml")}}
	for turn := range 5 {
		for _, kind := range []string{"mermaid", "plantuml", "wavedrom"} {
			t := codeTurn{Kind: kind, Sources: 1}
			if turn == 4 {
				t = codeTurn{Kind: kind, Figures: 1, Fresh: true}
			}
			got.Turns = append(got.Turns, t)
		}
	}
	return got
}

// TestCheckCodeViews は UT-838 のケース 1〜6・9 を検証する。
func TestCheckCodeViews(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*codeViewReport)
		want   []string
	}{
		{"1 合格", func(*codeViewReport) {}, nil},
		{"2 コードにしても図が残る", func(c *codeViewReport) { c.Blocks[0].Views[1].Figures = 1 },
			[]string{"[mermaid 0] コード: isCodeShown true・見えている図 1・原文 1"}},
		{"2 戻しても原文が残る", func(c *codeViewReport) { c.Blocks[1].Views[2].Sources = 1 },
			[]string{"[plantuml 3] 図に戻した後: isCodeShown false・見えている図 1・原文 1"}},
		{"2 状態の返り値が違う", func(c *codeViewReport) { c.Blocks[0].Views[2].Shown = true },
			[]string{"[mermaid 0] 図に戻した後: isCodeShown true"}},
		{"3 空の行が落ちる", func(c *codeViewReport) { c.Blocks[0].Views[1].Lines = []string{"one two", "  three"} },
			[]string{"[mermaid 0] コード: 原文が 2 行で、Go の出力の 3 行と違う"}},
		{"3 行の数は同じで、字下げが落ちる", func(c *codeViewReport) { c.Blocks[0].Views[1].Lines[2] = "three" },
			[]string{"[mermaid 0] コード: 原文が 3 行で"}},
		{"4 戻すときに図を作り直す", func(c *codeViewReport) { c.Blocks[1].Views[2].Same = false },
			[]string{"[plantuml 3] 図に戻した後: 図の要素が、はじめと違う"}},
		{"5 ボタンの名前が今の表示を言う", func(c *codeViewReport) {
			c.Blocks[0].Views[1].Label, c.Blocks[0].Views[2].Label = "Show code", "Show diagram"
		}, []string{`[mermaid 0] コード: ボタンの名前が "Show code"`, `[mermaid 0] 図に戻した後: ボタンの名前が "Show diagram"`}},
		{"6 図の間、コメントが見つからない", func(c *codeViewReport) { c.Blocks[0].Views[0].Lost = true },
			[]string{"[mermaid 0] 切り替える前: コードに付けたコメントが、見つからない = true"}},
		{"6 図に戻しても範囲がある", func(c *codeViewReport) { c.Blocks[0].Views[2].Marked = "one two" },
			[]string{`[mermaid 0] 図に戻した後: コードに付けたコメントが、見つからない = false・範囲 "one two"`}},
		{"6 コードの間に範囲が無い", func(c *codeViewReport) { c.Blocks[0].Views[1].Marked = "" },
			[]string{`[mermaid 0] コード: コードに付けたコメントが、見つからない = false・範囲 ""`}},
		{"9 描けるはずの図の結果が無い", func(c *codeViewReport) { c.Blocks = c.Blocks[:1] }, []string{"[plantuml 3] 描けるはずの図の結果が無い"}},
		{"9 描く前の原文を読めていない", func(c *codeViewReport) { c.Blocks[0].Original = nil }, []string{"[mermaid 0] 見え方が 3 件・描く前の原文が 0 行"}},
		{"9 本番のモジュールが無い", func(c *codeViewReport) { *c = codeViewReport{Error: "not found"} }, []string{"not found"}},
		{"9 途中で止まった", func(c *codeViewReport) { c.Error = "boom" }, []string{"boom"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okCodeViews()
			tt.mutate(&got)
			expectExactly(t, checkCodeViews(codeLayout, got), tt.want)
		})
	}
}

// TestCheckCodeTurns は UT-838 のケース 7・8 を検証する。
func TestCheckCodeTurns(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*codeViewReport)
		want   []string
	}{
		{"7 合格", func(*codeViewReport) {}, nil},
		{"8 GitHub view を入れると、原文が 2 つ並ぶ", func(c *codeViewReport) { c.Turns[7].Sources = 2 },
			[]string{"GitHub view を入れた後 [plantuml]: 見えている原文 2・図 0"}},
		{"8 テーマの描き直しで、原文が 2 つ並ぶ", func(c *codeViewReport) { c.Turns[4].Sources = 2 },
			[]string{"テーマを替えた後 [plantuml]: 見えている原文 2・図 0"}},
		{"8 描き直しで、図の表示に戻ってしまう", func(c *codeViewReport) { c.Turns[3] = codeTurn{"mermaid", 0, 1, true} },
			[]string{"テーマを替えた後 [mermaid]: 見えている原文 0・図 1"}},
		{"8 前のテーマで描いた図が出る", func(c *codeViewReport) { c.Turns[13].Fresh = false },
			[]string{"図に戻した後 [plantuml]: 前のテーマで描いた図が出る"}},
		{"8 切った後に、コードの表示を当て直さない", func(c *codeViewReport) { c.Turns[11] = codeTurn{"wavedrom", 0, 1, true} },
			[]string{"切った後 [wavedrom]: 見えている原文 0・図 1"}},
		{"8 図に戻しても、原文が残る", func(c *codeViewReport) { c.Turns[13].Sources = 1 },
			[]string{"図に戻した後 [plantuml]: 見えている原文 1・図 1"}},
		{"8 結果が足りない", func(c *codeViewReport) { c.Turns = c.Turns[1:] }, []string{"結果が 14 件（15 件を期待）"}},
		{"8 本番のモジュールが無い", func(c *codeViewReport) { *c = codeViewReport{Error: "not found"} }, []string{"not found"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okCodeViews()
			tt.mutate(&got)
			expectExactly(t, checkCodeTurns(got), tt.want)
		})
	}
}
