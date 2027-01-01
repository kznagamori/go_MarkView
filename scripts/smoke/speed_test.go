// 見出しの多い文書の速さの判定に対するテスト（UT-829。BUG-043）。**時間は測らない**——ページが返した数の判定だけを
// 見る（UT-035, UT-037）。
package main

import "testing"

// TestCheckHeadingSpeed は UT-829 の表を検証する。数は speedHeadings / speedLimitMS を使わずに書く（UT-031）。
func TestCheckHeadingSpeed(t *testing.T) {
	ok := func() speedReport {
		return speedReport{Imported: true, Headings: 1000, Items: 1000, Current: 1000, RenderMS: 5, ObserveMS: 4, SyncMS: 3, ClickFocus: "viewer"}
	}

	tests := []struct {
		name   string
		mutate func(*speedReport)
		want   []string
	}{
		{
			name:   "3 合計が 1,001 ms なら落ちる（測った時間を報告する）",
			mutate: func(r *speedReport) { r.RenderMS, r.ObserveMS, r.SyncMS = 1, 600, 400 },
			want:   []string{"合わせて 1001 ms"},
		},
		{
			name:   "4 合計が 5,000 ms なら落ちる（BUG-043 の形）",
			mutate: func(r *speedReport) { r.RenderMS, r.ObserveMS, r.SyncMS = 4, 2500, 2496 },
			want:   []string{"合わせて 5000 ms"},
		},
		{
			name:   "5 見出しが 999 なら落ちる",
			mutate: func(r *speedReport) { r.Headings = 999 },
			want:   []string{"見出しが 999 個"},
		},
		{
			name:   "5 アウトラインの項目が 0 なら落ちる（組み立てていないから速い、を通さない）",
			mutate: func(r *speedReport) { r.Items = 0 },
			want:   []string{"アウトラインの項目が 0 個"},
		},
		{
			name:   "6 現在位置が決まっていなければ落ちる",
			mutate: func(r *speedReport) { r.Current = 0 },
			want:   []string{"現在位置が 0 番目"},
		},
		{
			name:   "6 現在位置が 1 番目のままなら落ちる（末尾へ動かしていない）",
			mutate: func(r *speedReport) { r.Current = 1 },
			want:   []string{"現在位置が 1 番目"},
		},
		{
			name:   "7 outline.js を読めなければ、失敗は 1 件だけ",
			mutate: func(r *speedReport) { *r = speedReport{Error: "Failed to fetch"} },
			want:   []string{"outline.js を読めない: Failed to fetch"},
		},
		{
			name:   "8 項目を押した後のフォーカスが本文ペインに無ければ落ちる（BUG-243 の形）",
			mutate: func(r *speedReport) { r.ClickFocus = "BODY" },
			want:   []string{`項目を押した後のフォーカスが "BODY" にある`},
		},
		{
			name: "1 1,000 個の見出しがすべてそろい、合計 12 ms なら合格する",
		},
		{
			name:   "2 合計がちょうど 1,000 ms なら合格する（境界値）",
			mutate: func(r *speedReport) { r.RenderMS, r.ObserveMS, r.SyncMS = 100, 500, 400 },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ok()
			if tt.mutate != nil {
				tt.mutate(&got)
			}

			expectExactly(t, checkHeadingSpeed(got), tt.want)
		})
	}
}
