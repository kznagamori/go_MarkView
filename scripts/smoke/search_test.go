// 検索のハイライトの判定に対するテスト（UT-840。BUG-137）。
package main

import (
	"slices"
	"strings"
	"testing"
	"unicode"
)

// searchOK は、UT-840 の表どおりにハイライトしたときの結果を作る。
func searchOK() searchReport {
	results := make([]searchResult, len(searchCases))
	for i, c := range searchCases {
		results[i] = searchResult{Query: c.Query, Hits: slices.Clone(c.Want), Restored: true}
	}

	return searchReport{Imported: true, Results: results}
}

// searchAt は、その検索語の結果を返す。
func searchAt(t *testing.T, r *searchReport, query string) *searchResult {
	t.Helper()

	for i := range r.Results {
		if r.Results[i].Query == query {
			return &r.Results[i]
		}
	}

	t.Fatalf("%q の結果が無い", query)

	return nil
}

// TestCheckSearch は検索のハイライトの判定を検証する（UT-840 の判定のケース）。
func TestCheckSearch(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *searchReport)
		want   []string
	}{
		{name: "1 すべて表どおりなら合格する"},
		{
			name:   "2 1 文字ずれた所をハイライトしたら落ちる（BUG-137 の形）",
			mutate: func(t *testing.T, r *searchReport) { searchAt(t, r, "xyz").Hits = []string{"z"} },
			want:   []string{`"xyz"（UT-840 の 2）: 期待 ["xyz"]、実際 ["z"]`},
		},
		{
			name: "3 例外で止まったら落ちる（BUG-137 の形）",
			mutate: func(t *testing.T, r *searchReport) {
				*searchAt(t, r, "xyz") = searchResult{Query: "xyz", Error: "IndexSizeError"}
			},
			want: []string{"例外で止まった: IndexSizeError"},
		},
		{
			name: "4 一部しか見つからなければ落ちる",
			mutate: func(t *testing.T, r *searchReport) {
				searchAt(t, r, "ΟΔΟΣ").Hits = []string{"ΟΔΟΣ", "οδος"}
			},
			want: []string{`"ΟΔΟΣ"（UT-840 の 4）`},
		},
		{
			name: "5 1 つの一致を 2 つに分けてハイライトしたら落ちる",
			mutate: func(t *testing.T, r *searchReport) {
				searchAt(t, r, "⚠️ dikkat").Hits = []string{"⚠️", " DİKKAT"}
			},
			want: []string{"（UT-840 の 5）"},
		},
		{
			name: "6 文書の順で返らなければ落ちる",
			mutate: func(t *testing.T, r *searchReport) {
				slices.Reverse(searchAt(t, r, "ABC").Hits)
			},
			want: []string{"（UT-840 の 6）"},
		},
		{
			name:   "7 解いても元に戻らなければ落ちる",
			mutate: func(t *testing.T, r *searchReport) { searchAt(t, r, "a.c").Restored = false },
			want:   []string{"（UT-840 の 7）: 解いても元の HTML に戻らない"},
		},
		{
			name:   "8 結果が 1 つ足りなければ落ちる",
			mutate: func(_ *testing.T, r *searchReport) { r.Results = r.Results[1:] },
			want:   []string{"結果が 11 件（12 件を期待"},
		},
		{
			name: "9 順が入れ替わっていたら落ちる（ページと検査の食い違い）",
			mutate: func(_ *testing.T, r *searchReport) {
				r.Results[0], r.Results[1] = r.Results[1], r.Results[0]
			},
			want: []string{`"abc"（UT-840 の 1）: "xyz" の結果`, `"xyz"（UT-840 の 2）: "abc" の結果`},
		},
		{
			name:   "10 searchmark.js を読めなければ、1 件だけ報告する",
			mutate: func(_ *testing.T, r *searchReport) { *r = searchReport{Error: "SyntaxError"} },
			want:   []string{"searchmark.js を読めない: SyntaxError"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchOK()
			if tt.mutate != nil {
				tt.mutate(t, &got)
			}

			expectExactly(t, checkSearch(got), tt.want)
		})
	}
}

// TestSearchCases_CoverUT840 は、表が UT-840 の 8 行を欠かさず持ち、İ と Σ が決めた符号位置の 1 文字であることを見る
// ——エディタの正規化で分解された形に変わると、別の入力を探したまま通る。
func TestSearchCases_CoverUT840(t *testing.T) {
	rows := map[int]int{}
	for _, c := range searchCases {
		rows[c.Row]++

		if strings.ContainsFunc(c.HTML+c.Query, func(r rune) bool { return unicode.Is(unicode.Mn, r) && r != 0xfe0f }) {
			t.Errorf("UT-840 の %d に結合文字がある: %q", c.Row, c.HTML)
		}
	}

	want := map[int]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 1, 6: 1, 7: 1, 8: 1}
	for row, n := range want {
		if rows[row] != n {
			t.Errorf("UT-840 の %d の検索が %d 件（%d 件を期待）", row, rows[row], n)
		}
	}

	if len(rows) != len(want) {
		t.Errorf("表の行が %d 行（%d 行を期待）", len(rows), len(want))
	}

	if []rune(turkishText)[0] != 0x130 || []rune(greekText)[3] != 0x3a3 {
		t.Errorf("İ か Σ の符号位置が違う: %U %U", []rune(turkishText)[0], []rune(greekText)[3])
	}
}
