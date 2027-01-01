package main

import "testing"

// 本文に重ねるボタンの非表示の判定（UT-841。根拠: FR-127, UI-053, UI-110, BR-054 / IMP-274, IMP-210, IMP-228, DSP-136。4.318.0）。

// okOverlay は、正しい実装の結果を作る（**期待はリテラルで書く**。UT-031）。
func okOverlay() overlayReport {
	view := func(gitHub bool, sorts int) overlayView {
		shown := func() overlayStage {
			return overlayStage{
				Pressed: "true",
				Copy:    overlayCount{5, 5}, Diagram: overlayCount{7, 7}, Image: overlayCount{2, 2}, Table: overlayCount{1, 1},
				Pens: []overlayPen{{true, 40, 8}, {true, 136, 8}}, Sorts: sorts,
			}
		}
		hidden := overlayStage{Pressed: "false", Pens: []overlayPen{{true, 8, 8}, {true, 8.4, 7.6}}, Sorts: sorts}

		return overlayView{GitHub: gitHub, Stages: []overlayStage{shown(), hidden, shown()}}
	}
	yes, no := true, false

	return overlayReport{
		Imported: true, Placed: 1, Images: 1,
		Views: []overlayView{view(false, 6), view(true, 0)},
		Focus: []overlayFocus{
			{"コピーで消す", true}, {"図で消す", true}, {"画像で消す", true}, {"表で消す", true}, {"編集で消す", false}, {"編集で出す", false},
		},
		Panel: []overlayPanel{{Saving: false, Closed: true}, {Saving: true, Closed: false}},
		Saved: []overlaySaved{{Shown: false, Sent: &no}, {Shown: true, Sent: &yes}},
	}
}

// TestCheckOverlay は UT-841 のケース 1〜14 を検証する。
func TestCheckOverlay(t *testing.T) {
	hidden := func(o *overlayReport, view int) *overlayStage { return &o.Views[view].Stages[1] }
	yes := true

	tests := []struct {
		name   string
		mutate func(*overlayReport)
		want   []string
	}{
		{"1 合格", func(*overlayReport) {}, nil},
		{"2 コピーが見える", func(o *overlayReport) { hidden(o, 0).Copy = overlayCount{1, 1} },
			[]string{"既定の表示 消した後: 見えているコピーのボタンが 1 個（0 個を期待"}},
		{"2 図が見える", func(o *overlayReport) { hidden(o, 0).Diagram = overlayCount{1, 1} },
			[]string{"既定の表示 消した後: 見えている図のボタンが 1 個"}},
		{"2 画像が見える", func(o *overlayReport) { hidden(o, 1).Image = overlayCount{1, 1} },
			[]string{"GitHub view 消した後: 見えている画像のボタンが 1 個"}},
		{"2 表が見える", func(o *overlayReport) { hidden(o, 1).Table = overlayCount{1, 1} },
			[]string{"GitHub view 消した後: 見えている表のボタンが 1 個"}},
		{"3 見えないのにフォーカスを受け取る", func(o *overlayReport) { hidden(o, 0).Copy.Focusable = 1 },
			[]string{"既定の表示 消した後: フォーカスを受け取るコピーのボタンが 1 個（0 個を期待"}},
		{"4 編集のボタンも消える", func(o *overlayReport) { hidden(o, 0).Pens[1].Shown = false },
			[]string{"既定の表示 消した後: 編集のボタン 1: 見えている = false"}},
		{"4 編集のボタンが元の場所に残る", func(o *overlayReport) { hidden(o, 1).Pens[0].Right = 40 },
			[]string{"GitHub view 消した後: 編集のボタン 0: 見えている = true・器の右から 40.0px"}},
		{"4 編集のボタンが上へずれる", func(o *overlayReport) { hidden(o, 0).Pens[0].Top = 0 },
			[]string{"既定の表示 消した後: 編集のボタン 0: 見えている = true・器の右から 8.0px・上から 0.0px"}},
		{"5 並べ替えのボタンが減る", func(o *overlayReport) { hidden(o, 0).Sorts = 0 },
			[]string{"既定の表示 消した後: 並べ替えのボタンが 0 個（はじめは 6 個"}},
		{"6 本文が動く", func(o *overlayReport) { hidden(o, 0).Moved = 3 },
			[]string{"既定の表示 消した後: 本文の要素が 3 個"}},
		{"7 戻しても足りない", func(o *overlayReport) { o.Views[0].Stages[2].Diagram = overlayCount{6, 6} },
			[]string{"既定の表示 戻した後: 見えている図のボタンが 6 個（7 個を期待"}},
		{"8 押した見た目が逆", func(o *overlayReport) { hidden(o, 0).Pressed = "true" },
			[]string{`既定の表示 消した後: ツールバーのボタンの aria-pressed が "true"（"false" を期待`}},
		{"8 押した見た目が無い", func(o *overlayReport) { o.Views[1].Stages[0].Pressed = "" },
			[]string{`GitHub view 消す前: ツールバーのボタンの aria-pressed が ""（"true" を期待`}},
		{"9 画像のボタンの置き場所が決まらない", func(o *overlayReport) { o.Placed = 0 },
			[]string{"消したまま付けた画像のボタン 1 個のうち、置き場所が決まったのは 0 個"}},
		{"10 本文ペインへ移さない", func(o *overlayReport) { o.Focus[0].Moved = false },
			[]string{`フォーカス: "コピーで消す" で本文ペインへ移した = false`}},
		{"10 編集のボタンから移してしまう", func(o *overlayReport) { o.Focus[4].Moved = true },
			[]string{`フォーカス: "編集で消す" で本文ペインへ移した = true`}},
		{"10 出すときに移してしまう", func(o *overlayReport) { o.Focus[5].Moved = true },
			[]string{`フォーカス: "編集で出す" で本文ペインへ移した = true`}},
		{"11 保存の枚を閉じない", func(o *overlayReport) { o.Panel[0].Closed = false },
			[]string{"図の保存の枚を閉じた = false・保存の途中に閉じた = false"}},
		{"11 保存の途中に閉じる", func(o *overlayReport) { o.Panel[1].Closed = true },
			[]string{"図の保存の枚を閉じた = true・保存の途中に閉じた = true"}},
		{"12 設定へ渡さない", func(o *overlayReport) { o.Saved[0].Sent = nil },
			[]string{"設定の保存に overlayButtons が無い"}},
		{"12 切り替える前の値を渡す", func(o *overlayReport) { o.Saved[0].Sent = &yes },
			[]string{"表示 = false のときに、設定へ true を渡した"}},
		{"13 ボタンが 1 つも無い", func(o *overlayReport) {
			for i := range o.Views[0].Stages {
				o.Views[0].Stages[i].Table = overlayCount{}
			}
		}, []string{"既定の表示 消す前: 表のボタンが、消す前に 1 つも", "既定の表示 消した後: 表のボタンが、消す前に 1 つも", "既定の表示 戻した後: 表のボタンが、消す前に 1 つも"}},
		{"14 時点が足りない", func(o *overlayReport) { o.Views[1].Stages = o.Views[1].Stages[:2] },
			[]string{"GitHub view: 時点が 2 件（3 件を期待）"}},
		{"14 表示が足りない", func(o *overlayReport) { o.Views = o.Views[:1] }, []string{"表示が 1 件"}},
		{"14 読めない", func(o *overlayReport) { *o = overlayReport{Error: "overlaybuttons.js を読めない"} },
			[]string{"本文に重ねるボタン: overlaybuttons.js を読めない"}},
		{"14 途中で止まった", func(o *overlayReport) { o.Error = "stopped" }, []string{"本文に重ねるボタン: stopped"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okOverlay()
			tt.mutate(&got)
			expectExactly(t, checkOverlay(got), tt.want)
		})
	}
}
