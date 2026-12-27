package main

import (
	"errors"
	"slices"
	"testing"
)

// コメントの色とまとめ方の判定（UT-839。根拠: FR-163, FR-164, UI-059, MD-093, BR-054 / IMP-282, IMP-139, IMP-304, DSP-134。4.187.0）。

// okState は、正しい実装の結果を作る。**期待はリテラルで書く**（UT-031）。
func okState() commentStateReport {
	return commentStateReport{
		Imported: true,
		Colors:   []string{"red=Must fix", "=Comment", "blue=Question", "green=Suggestion"},
		Heaviest: []string{"", "blue", "", "red", "green", "done", "done", "", "blue", "red"},
		Count:    commentCount{Open: 5, Done: 3, ByColor: map[string]int{"red": 1, "": 2, "blue": 1, "green": 1}},
		Next:     []int{7, 0, 0, 0, 1, 3, 7, 3, 1, 0, 3, 1, 2, 7, -1, -1},
		Visible: []visibleState{
			{false, []int{0, 1, 2, 3, 4, 5, 6, 7}, true}, {true, []int{0, 1, 3, 4, 7}, true}, {false, []int{0, 1, 2, 3, 4, 5, 6, 7}, true},
		},
	}
}

// okStateInput は、Go の書く形を通しても一覧が変わらないときの入力。
func okStateInput() commentStateInput {
	return commentStateInput{Comments: slices.Clone(stateComments), Steps: stateSteps}
}

// TestCheckCommentState は UT-839 の表を検証する。
func TestCheckCommentState(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*commentStateReport, *commentStateInput)
		want   []string
	}{
		{"1 合格", func(*commentStateReport, *commentStateInput) {}, nil},
		{"2 完了した赤を数えて、緑の●が赤くなる", func(c *commentStateReport, _ *commentStateInput) { c.Heaviest[4] = "red" },
			[]string{`まとめた● [2 1] の色が "red"（"green" を期待`}},
		{"2 すべて完了なのに、色が付く", func(c *commentStateReport, _ *commentStateInput) { c.Heaviest[5] = "red" },
			[]string{`まとめた● [2 5 6] の色が "red"（"done" を期待`}},
		{"2 先頭の色を使う", func(c *commentStateReport, _ *commentStateInput) { c.Heaviest[2] = "green" },
			[]string{`まとめた● [1 0 3] の色が "green"（"" を期待`}},
		{"3 内訳に完了したものを数える", func(c *commentStateReport, _ *commentStateInput) { c.Count.ByColor["red"] = 2 },
			[]string{"数が {Open:5 Done:3"}},
		{"3 未完了の数が違う", func(c *commentStateReport, _ *commentStateInput) { c.Count.Open = 8 }, []string{"数が {Open:8 Done:3"}},
		{"4 完了したものへ移る", func(c *commentStateReport, _ *commentStateInput) { c.Next[4] = 2 },
			[]string{"移る先 [完了を飛ばす] が 2（1 を期待"}},
		{"4 番号の順に移る", func(c *commentStateReport, _ *commentStateInput) { c.Next[0] = 0 },
			[]string{"移る先 [先頭から] が 0（7 を期待"}},
		{"4 同じ高さの 2 つ目を飛ばす", func(c *commentStateReport, _ *commentStateInput) { c.Next[5] = 7 },
			[]string{"移る先 [同じ高さはファイルの順] が 7（3 を期待"}},
		{"4 端で止まる", func(c *commentStateReport, _ *commentStateInput) { c.Next[6] = -1 },
			[]string{"移る先 [終わりで反対の端へ回る] が -1（7 を期待"}},
		{"4 折りたたみの中を、ファイルに書かれた順に移る", func(c *commentStateReport, _ *commentStateInput) { c.Next[11] = 0 },
			[]string{"移る先 [折りたたみの中は文書の順] が 0（1 を期待"}},
		{"4 後ろへ移るとき、折りたたみの中を飛ばす", func(c *commentStateReport, _ *commentStateInput) { c.Next[12] = 4 },
			[]string{"移る先 [後ろへ: 折りたたみの中は文書の順] が 4（2 を期待"}},
		{"4 1 つも無いのに移る", func(c *commentStateReport, _ *commentStateInput) { c.Next[14] = 5 },
			[]string{"移る先 [未完了が 1 つも無い] が 5（-1 を期待"}},
		{"5 隠しても、完了したものが残る", func(c *commentStateReport, _ *commentStateInput) { c.Visible[1].Items = wantAll },
			[]string{"Hide done の 1 回目の一覧が"}},
		{"5 番号を振り直す（違うコメントを直してしまう）", func(c *commentStateReport, _ *commentStateInput) {
			c.Visible[1].Items = []int{0, 1, 2, 3, 4}
		}, []string{"Hide done の 1 回目の一覧が"}},
		{"5 番号とコメントが合っていない", func(c *commentStateReport, _ *commentStateInput) { c.Visible[1].Same = false },
			[]string{"Hide done の 1 回目の一覧が"}},
		{"5 もう一度切っても戻らない", func(c *commentStateReport, _ *commentStateInput) { c.Visible[2] = c.Visible[1] },
			[]string{"Hide done の 2 回目の一覧が"}},
		{"6 色の並びが違う", func(c *commentStateReport, _ *commentStateInput) { c.Colors[0], c.Colors[1] = c.Colors[1], c.Colors[0] },
			[]string{"色の並びと名前が"}},
		{"7 Go の書く形で色が落ちる", func(_ *commentStateReport, in *commentStateInput) { in.Comments[4].Color = "" },
			[]string{"Go が書いて読み直した一覧が"}},
		{"7 Go が書けない", func(_ *commentStateReport, in *commentStateInput) { in.Err = errors.New("boom") },
			[]string{"Go の書く形を通せない: boom"}},
		{"8 本番のモジュールが無い", func(c *commentStateReport, _ *commentStateInput) { *c = commentStateReport{Error: "not found"} },
			[]string{"not found"}},
		{"8 途中で止まった", func(c *commentStateReport, _ *commentStateInput) { c.Error = "boom" }, []string{"boom"}},
		{"8 結果が足りない", func(c *commentStateReport, _ *commentStateInput) { c.Next = c.Next[1:] }, []string{"結果の数が 10・15・3"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, in := okState(), okStateInput()
			tt.mutate(&got, &in)
			expectExactly(t, checkCommentState(got, in), tt.want)
		})
	}
}
