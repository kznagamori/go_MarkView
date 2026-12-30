// 行番号の目印と Front Matter の器の照合の判定に対するテスト（UT-815 のケース 9・24・26〜32。4.118.0）。
//
// **「対象にしないこと」と「対象にすること」を対で書く**（UT-815 の IMPORTANT）。27・30 だけなら「すべて 0 / null」の
// 実装が、26・29 だけなら「鍵を見ない」実装が通る。
package main

import (
	"strings"
	"testing"
)

// TestCheckRefMatching_Marks は行番号の目印と Front Matter の器の判定を検証する（UT-815）。
func TestCheckRefMatching_Marks(t *testing.T) {
	tests := []struct {
		name   string
		layout func(*refLayout)
		mutate func(*testing.T, *refReport)
		want   []string
	}{
		{
			name: "26 Go の行の目印で lineOf が書かれた行を返し、別の鍵の行の目印で 0 を返せば合格する",
		},
		{
			name: "27 別の鍵の行の目印で lineOf が 1 以上を返したら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Lines[indexOf(t, smokeRefLayout.Lines, originWrongKey, 0)].Line = 5
			},
			want: []string{"生 HTML の行の目印（raw-wrong-key）で lineOf が 1 以上を返した", "FR-028"},
		},
		{
			name: "27 別の鍵の行の目印で lineOf が数でない値を返したら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Lines[indexOf(t, smokeRefLayout.Lines, originWrongKey, 0)].Line = -1
			},
			want: []string{"生 HTML の行の目印（raw-wrong-key）で lineOf が数でない値を返した"},
		},
		{
			name: "28 Go の行の目印で lineOf が 0 を返したら落ちる（「すべて 0」の実装）",
			mutate: func(t *testing.T, r *refReport) {
				for i, origin := range smokeRefLayout.Lines {
					if origin == originGFM {
						r.Lines[i].Line = 0
					}
				}
			},
			want: []string{"Go の行の目印で lineOf が 0 を返した"},
		},
		{
			name: "28 Go の行の目印で lineOf が書かれた行と違う値を返したら落ちる（行を読み違える実装）",
			mutate: func(t *testing.T, r *refReport) {
				el := &r.Lines[indexOf(t, smokeRefLayout.Lines, originGFM, 3)]
				el.Value, el.Line = "fedcba9876543210:12", 13
			},
			want: []string{"Go の行の目印で lineOf が 13 を返した（data-line に書かれた 12 を期待"},
		},
		{
			name: "28 Go の行の目印の data-line から行を読めなければ落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Lines[indexOf(t, smokeRefLayout.Lines, originGFM, 0)].Value = "fedcba9876543210"
			},
			want: []string{"data-line（\"fedcba9876543210\"）から行を読めない"},
		},
		{
			name: "9 行の目印の数が一覧と違えば落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Lines = r.Lines[:len(r.Lines)-1]
			},
			want: []string{"行の目印（data-line を持つ要素）が 213 個（一覧は 214 個"},
		},
		{
			name: "9 行の目印が 1 つも無ければ落ちる（v1.2.0-rc.4 までの実装）",
			mutate: func(t *testing.T, r *refReport) {
				r.Lines = nil
			},
			want: []string{"行の目印（data-line を持つ要素）が 0 個（一覧は 214 個"},
		},
		{
			name: "9 行の目印の一覧に raw-wrong-key が無ければ落ちる",
			layout: func(l *refLayout) {
				var lines []string
				for _, origin := range l.Lines {
					if origin != originWrongKey {
						lines = append(lines, origin)
					}
				}

				l.Lines = lines
			},
			want: []string{"行の目印の一覧に由来 raw-wrong-key が無い"},
		},
		{
			name: "9 行の目印の一覧に raw-no-key と raw-bad-shape は要らない（サニタイズが落とし、集まらない）",
			layout: func(l *refLayout) {
				for _, origin := range l.Lines {
					if origin == originNoKey || origin == originBadShape {
						t.Fatalf("行の目印の一覧に %s がある", origin)
					}
				}
			},
		},
		{
			name: "9 Front Matter の器の数が一覧と違えば落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatters = r.FrontMatters[1:]
				r.FrontMatterBody = frontMatterBodyNull
			},
			want: []string{"Front Matter の器が 3 個（一覧は 4 個", "本文に対する ownFrontMatter が null を返した"},
		},
		{
			name: "9 Front Matter の器の一覧に 4 種類の由来のどれかが無ければ落ちる",
			layout: func(l *refLayout) {
				l.FrontMatters = []string{originGFM, originWrongKey, originNoKey}
			},
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatters = r.FrontMatters[:3]
			},
			want: []string{"Front Matter の器の一覧に由来 raw-bad-shape が無い"},
		},
		{
			name: "29 本文に対する ownFrontMatter が Go の器を返し、生 HTML の器の写しで null なら合格する",
		},
		{
			name: "30 生 HTML の器だけを子に持つ要素に対して ownFrontMatter が器を返したら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatters[indexOf(t, smokeRefLayout.FrontMatters, originWrongKey, 0)].Alone = true
			},
			want: []string{"生 HTML の器（raw-wrong-key）だけを子に持つ要素に対して ownFrontMatter が器を返した"},
		},
		{
			name: "30 鍵の無い生 HTML の器でも、写しに対して器を返したら落ちる（「最初の器を返す」実装）",
			mutate: func(t *testing.T, r *refReport) {
				for i, origin := range smokeRefLayout.FrontMatters {
					r.FrontMatters[i].Alone = origin == originGFM || origin == originNoKey || origin == originBadShape
				}
			},
			want: []string{"生 HTML の器（raw-no-key）だけを子に持つ", "生 HTML の器（raw-bad-shape）だけを子に持つ"},
		},
		{
			name: "30 生 HTML の器で isOwnRef(frontmatter) が真なら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatters[indexOf(t, smokeRefLayout.FrontMatters, originBadShape, 0)].Own["frontmatter"] = true
			},
			want: []string{"生 HTML のFront Matter の器（raw-bad-shape）で isOwnRef(frontmatter) が真"},
		},
		{
			name: "30 本文に対する ownFrontMatter が生 HTML の器を返したら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatterBody = indexOf(t, smokeRefLayout.FrontMatters, originWrongKey, 0)
			},
			want: []string{"本文に対する ownFrontMatter が生 HTML の器（raw-wrong-key）を返した"},
		},
		{
			name: "31 本文に対する ownFrontMatter が null を返したら落ちる（Go の器があるのに）",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatterBody = frontMatterBodyNull
			},
			want: []string{"本文に対する ownFrontMatter が null を返した"},
		},
		{
			name: "31 本文に対する ownFrontMatter が器でない要素を返したら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatterBody = frontMatterBodyUnknown
			},
			want: []string{"本文に対する ownFrontMatter が div.front-matter でない要素を返した"},
		},
		{
			name: "31 Go の器で isOwnRef(frontmatter) が偽なら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatters[indexOf(t, smokeRefLayout.FrontMatters, originGFM, 0)].Own["frontmatter"] = false
			},
			want: []string{"GFM のFront Matter の器で isOwnRef(frontmatter) が偽"},
		},
		{
			name: "32 Front Matter の器の中の表に並べ替えのボタンがあれば落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Tables[indexOf(t, smokeRefLayout.Tables, originGFMNone, 0)].SortButtons = 2
			},
			want: []string{"Front Matter の器の中の表（gfm-none）に並べ替えのボタンがある"},
		},
		{
			name: "24 code の目印のコードブロックを frontmatter として照合して真なら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Codes[indexOf(t, smokeRefLayout.Codes, originGFM, 0)].Own["frontmatter"] = true
			},
			want: []string{"GFM のコードブロックで種類の違う isOwnRef(frontmatter) が真"},
		},
		{
			name: "24 Front Matter の器を code として照合して真なら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.FrontMatters[indexOf(t, smokeRefLayout.FrontMatters, originGFM, 0)].Own["code"] = true
			},
			want: []string{"GFM のFront Matter の器で種類の違う isOwnRef(code) が真"},
		},
		{
			name: "25 Front Matter の器の中のセル（gfm-none）が cell の照合で真なら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Cells[indexOf(t, smokeRefLayout.Cells, originGFMNone, 0)].Own["cell"] = true
			},
			want: []string{"目印を持たない GFM のセル（gfm-none）で isOwnRef(cell) が真"},
		},
		{
			name: "25 Front Matter の器の中の表（gfm-none）が table の照合で真なら落ちる",
			mutate: func(t *testing.T, r *refReport) {
				r.Tables[indexOf(t, smokeRefLayout.Tables, originGFMNone, 2)].Own["table"] = true
			},
			want: []string{"目印を持たない GFM の表（gfm-none）で isOwnRef(table) が真"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layout := smokeRefLayout
			if tt.layout != nil {
				tt.layout(&layout)
			}

			got := refsOK(smokeRefLayout)
			if tt.mutate != nil {
				tt.mutate(t, &got)
			}

			expectFailures(t, checkRefMatching(layout, got), tt.want)
		})
	}
}

// lineOf / ownFrontMatter が無ければ、行の目印と Front Matter の器の失敗は 1 件だけ（ほかの照合は続ける）。
func TestCheckRefMatching_MarksMissingReportsOnce(t *testing.T) {
	got := refsOK(smokeRefLayout)
	got.MarksImported, got.MarksError = false, "refs.js に lineOf / ownFrontMatter がない"
	got.Lines, got.FrontMatters, got.FrontMatterBody = nil, nil, frontMatterBodyNull

	failures := checkRefMatching(smokeRefLayout, got)
	if len(failures) != 1 || !strings.Contains(failures[0], "行の目印と Front Matter の器を照合できない") {
		t.Fatalf("照合できない旨の失敗 1 件を期待したが %d 件:\n%s", len(failures), strings.Join(failures, "\n"))
	}
}

// TestWrittenLine は data-line の値から行を読む（UT-815 のケース 26・28 の「書かれた行」）。
func TestWrittenLine(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  int
	}{
		{"0123456789abcdef:1", 1},
		{"0123456789abcdef:379", 379},
		{"0123456789abcdef:0", 0},
		{"0123456789abcdef:x", 0},
		{"0123456789abcdef:", 0},
		{"0123456789abcdef", 0},
		{"", 0},
		{"0123456789abcdef:-3", 0},
	} {
		if got := writtenLine(tt.value); got != tt.want {
			t.Errorf("writtenLine(%q) = %d, want %d", tt.value, got, tt.want)
		}
	}
}

// TestSmokeMarksLayout は testdata/smoke.md の一覧の数と、4.118.0 で足した由来を見る（UT-815 のケース 9）。
//
// **数は人が数えたリテラルである**（layout.go の注記）。testdata/smoke.md のブロックを足したり消したりしたら、
// 一覧とここを同じ変更で直す。
func TestSmokeMarksLayout(t *testing.T) {
	for _, tt := range []struct {
		name    string
		origins []string
		want    int
	}{
		{"表", smokeRefLayout.Tables, 12},
		{"セル", smokeRefLayout.Cells, 38},
		{"修飾できるブロック", smokeRefLayout.Texts, 145},
		{"行の目印", smokeRefLayout.Lines, 214},
		{"Front Matter の器", smokeRefLayout.FrontMatters, 4},
	} {
		if len(tt.origins) != tt.want {
			t.Errorf("%sの一覧が %d 個（%d 個を期待）", tt.name, len(tt.origins), tt.want)
		}
	}

	// WaveDrom の GFM のブロックは 6 つで、描けないことが決まっているものはそのうち 2 つ（UT-815 のケース 33。4.133.0）。
	// **描けない印を付けすぎると、描けなくなったことを見逃す。**
	waves, undrawable := 0, 0

	for _, spec := range smokeRefLayout.Blocks {
		if spec.Origin == originGFM && spec.Kind == blockWaveDrom {
			waves++

			if spec.Undrawable {
				undrawable++
			}
		}
	}

	if waves != 6 || undrawable != 2 {
		t.Errorf("GFM の WaveDrom のブロックが %d 個（うち描けないもの %d 個）。6 個と 2 個を期待", waves, undrawable)
	}

	// Go の器は 1 つだけで、本文の先頭にある（ownFrontMatter の本文の判定の前提）。
	if got := strings.Count(strings.Join(smokeRefLayout.FrontMatters, ","), originGFM); got != 1 ||
		smokeRefLayout.FrontMatters[0] != originGFM {
		t.Errorf("Front Matter の器の一覧の先頭が Go の器 1 つでない: %v", smokeRefLayout.FrontMatters)
	}

	// 先頭の Front Matter の器の中の表とセル（gfm-none）を欠かさない（UT-815 のケース 32）。
	indexOf(t, smokeRefLayout.Tables, originGFMNone, 0)
	indexOf(t, smokeRefLayout.Cells, originGFMNone, 0)
}
