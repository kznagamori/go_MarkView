package main

import (
	"errors"
	"slices"
	"testing"
)

// コメントの色とまとめ方の判定（UT-839。根拠: FR-163, FR-164, UI-059, MD-093, BR-054 / IMP-282, IMP-139, IMP-304, DSP-134。4.187.0。灰と、
// Done / Reopen の後の色・名前は 4.317.0）。

// okState は、正しい実装の結果を作る。**期待はリテラルで書く**（UT-031）。
func okState() commentStateReport {
	return commentStateReport{
		Imported: true,
		Colors:   []string{"red=Must fix", "=Comment", "blue=Question", "green=Suggestion", "gray=FYI"},
		Heaviest: []string{"", "blue", "", "red", "green", "red", "green", "", "blue", "red", "gray", "", "green", "gray", "gray"},
		Count:    commentCount{Total: 10, Open: 6, Done: 4, ByColor: map[string]int{"red": 2, "": 3, "blue": 1, "green": 2, "gray": 2}},
		After:    []string{"gray", "gray", "gray", "", "red", "", "blue", "", "blue", "gray"},
		Labels:   []string{"Must fix", "Comment", "FYI", "Done (Must fix)", "Done (Comment)", "Done"},
		Next:     []int{7, 0, 0, 0, 1, 3, 7, 3, 1, 0, 3, 1, 2, 7, -1, -1},
		Visible: []visibleState{
			{false, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, true}, {true, []int{0, 1, 3, 4, 7, 8}, true}, {false, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, true},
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
		{"2 すべて完了のとき、色が決まらない", func(c *commentStateReport, _ *commentStateInput) { c.Heaviest[5] = "done" },
			[]string{`まとめた● [2 5 6] の色が "done"（"red" を期待`}},
		{"2 完了した赤を数えて、灰の●が赤くなる", func(c *commentStateReport, _ *commentStateInput) { c.Heaviest[13] = "red" },
			[]string{`まとめた● [8 2] の色が "red"（"gray" を期待`}},
		{"2 先頭の色を使う", func(c *commentStateReport, _ *commentStateInput) { c.Heaviest[2] = "green" },
			[]string{`まとめた● [1 0 3] の色が "green"（"" を期待`}},
		{"3 内訳が未完了だけ", func(c *commentStateReport, _ *commentStateInput) { c.Count.ByColor["red"] = 1 },
			[]string{"数が {Total:10 Open:6 Done:4"}},
		{"3 灰を数えない", func(c *commentStateReport, _ *commentStateInput) { delete(c.Count.ByColor, "gray") },
			[]string{"数が {Total:10 Open:6 Done:4"}},
		{"3 未完了の数が違う", func(c *commentStateReport, _ *commentStateInput) { c.Count.Open = 10 }, []string{"数が {Total:10 Open:10 Done:4"}},
		{"3 総数が違う", func(c *commentStateReport, _ *commentStateInput) { c.Count.Total = 6 }, []string{"数が {Total:6 Open:6 Done:4"}},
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
		{"8 結果が足りない", func(c *commentStateReport, _ *commentStateInput) { c.Next = c.Next[1:] }, []string{"結果の数が 15・15・3・10・6"}},
		{"9 無効なのに、灰にする", func(c *commentStateReport, _ *commentStateInput) { c.After[6] = "gray" },
			[]string{`Done / Reopen の後の色 [無効: 青を完了に] が "gray"（"blue" を期待`}},
		{"9 灰でない完了まで、黄に戻す", func(c *commentStateReport, _ *commentStateInput) { c.After[4] = "" },
			[]string{`Done / Reopen の後の色 [有効: 赤の完了を戻す] が ""（"red" を期待`}},
		{"9 灰の完了を戻しても、灰のまま", func(c *commentStateReport, _ *commentStateInput) { c.After[3] = "gray" },
			[]string{`Done / Reopen の後の色 [有効: 灰の完了を戻す] が "gray"（"" を期待`}},
		{"10 灰の完了が Done (FYI)", func(c *commentStateReport, _ *commentStateInput) { c.Labels[5] = "Done (FYI)" },
			[]string{`吹き出しの名前 [灰の完了] が "Done (FYI)"（"Done" を期待`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, in := okState(), okStateInput()
			tt.mutate(&got, &in)
			expectExactly(t, checkCommentState(got, in), tt.want)
		})
	}
}
