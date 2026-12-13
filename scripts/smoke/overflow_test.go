// 画面の枠からのはみ出しの判定に対するテスト（UT-828。BUG-057）。
package main

import "testing"

// frameBox は中身と表示領域の大きさを作る（幅・高さの順）。
func frameBox(scrollWidth, scrollHeight, clientWidth, clientHeight int) boxSize {
	return boxSize{ScrollWidth: scrollWidth, ScrollHeight: scrollHeight, ClientWidth: clientWidth, ClientHeight: clientHeight}
}

// TestCheckPageOverflow は UT-828 の表を検証する。
func TestCheckPageOverflow(t *testing.T) {
	fit := frameBox(1280, 800, 1280, 800)

	tests := []struct {
		name string
		got  overflowReport
		want []string
	}{
		{
			name: "2 html が縦に 6 px はみ出せば落ちる（BUG-057 そのもの。はみ出した px を報告する）",
			got:  overflowReport{Drawn: true, HTML: frameBox(1280, 806, 1280, 800), Body: fit},
			want: []string{"html の中身が縦に 6 px"},
		},
		{
			name: "3 横のはみ出しも落ちる",
			got:  overflowReport{Drawn: true, HTML: frameBox(1295, 800, 1280, 800), Body: fit},
			want: []string{"html の中身が横に 15 px"},
		},
		{
			name: "4 body だけがはみ出しても落ちる（スクロールする要素はどちらにもなりうる）",
			got:  overflowReport{Drawn: true, HTML: fit, Body: frameBox(1280, 806, 1280, 800)},
			want: []string{"body の中身が縦に 6 px"},
		},
		{
			name: "6 どの値も 0（測っていない）なら落ちる（何も見ないまま通らない）",
			got:  overflowReport{Drawn: true},
			want: []string{"html の大きさを測れていない", "body の大きさを測れていない"},
		},
		{
			name: "7 図の描画が終わる前に測ったら落ちる",
			got:  overflowReport{HTML: fit, Body: fit},
			want: []string{"図を描き終える前に測った"},
		},
		{
			name: "1 収まっていれば合格する",
			got:  overflowReport{Drawn: true, HTML: fit, Body: fit},
		},
		{
			name: "5 中身が表示領域より小さくても合格する",
			got:  overflowReport{Drawn: true, HTML: frameBox(1280, 640, 1280, 800), Body: frameBox(1280, 640, 1280, 800)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectExactly(t, checkPageOverflow(tt.got), tt.want)
		})
	}
}
