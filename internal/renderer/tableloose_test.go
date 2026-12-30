package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_ListLoosenedByTable は、見出しの行だけの表（本文の行が無い表）の後ろに、次の項目か別のブロックがあると、リスト全体が
// 広いリスト（項目の文字を p で包む）になることを検証する（UT-201 のケース 31・32。根拠: MD-022, MD-024 / IMP-111。BUG-214）。
//
// 期待値は cmark-gfm を手元で動かして見当を付けたもの。GitHub のファイルの表示では確かめていない（公開ファイルに例が無い）。
func TestRender_ListLoosenedByTable(t *testing.T) {
	const table = "- | a | b |\n  | --- | --- |\n"
	const wide = "<li>\n<p>c</p>\n</li>\n"
	ul := func(s string) string { return "<ul>\n" + s + "</ul>\n" }
	li := func(s string) string { return "<li>\n" + s + "</li>\n" }

	for _, tt := range []struct{ name, in, want string }{
		// ケース 31: 後ろに次の項目がある
		{"31 すぐ次の項目", table + "- c\n", ul(li(wantHeadOnly) + wide)},
		{"31 前の項目も", "- c\n" + table + "- c\n", ul(wide + li(wantHeadOnly) + wide)},
		{"31 後ろの項目すべて", table + "- c\n- c\n", ul(li(wantHeadOnly) + wide + wide)},
		{"31 番号の項目", "5. | a | b |\n   | --- | --- |\n6. c\n", "<ol start=\"5\">\n" + li(wantHeadOnly) + wide + "</ol>\n"},
		{"31 表の前の文字も", "- c\n  | a | b |\n  | --- | --- |\n- c\n", ul(li("<p>c</p>\n"+wantHeadOnly) + wide)},
		{"31 引用の中のリスト", "> - | a | b |\n>   | --- | --- |\n> - c\n", "<blockquote>\n" + ul(li(wantHeadOnly)+wide) + "</blockquote>\n"},

		// ケース 32: 入れ子の最後が表 / 表の後ろに別のブロック
		{"32 入れ子の最後が表なら、外のリストが広い", "- - | a | b |\n    | --- | --- |\n- c\n", ul(li(ul(li(wantHeadOnly))) + wide)},
		{"32 2 段の入れ子", "- - - | a | b |\n      | --- | --- |\n- c\n", ul(li(ul(li(ul(li(wantHeadOnly))))) + wide)},
		{"32 入れ子の途中の表なら、内のリストだけが広い", "- - | a | b |\n    | --- | --- |\n  - c\n- d\n", ul(li(ul(li(wantHeadOnly)+wide)) + "<li>d</li>\n")},
		{"32 表の後ろに水平線", table + "  ***\n- c\n", ul(li(wantHeadOnly+"<hr>\n") + wide)},
		{"32 表の後ろに入れ子のリスト", table + "  - n\n- c\n", ul(li(wantHeadOnly+ul("<li>n</li>\n")) + wide)},
		{"32 表の外に出た文字（BUG-213）", "- - | a | b |\n    | --- | --- |\n  c\n", ul(li(ul(li(wantHeadOnly)) + "<p>c</p>\n"))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_ListKeptTight は、ほかの形では今までどおり詰まったリストのままであることを検証する（UT-201 のケース 33。
// 根拠: MD-022 / IMP-111。BUG-214）。**上と対で書く**——上だけなら「表のあるリストはいつも広い」実装が通る。
func TestRender_ListKeptTight(t *testing.T) {
	const table = "- | a | b |\n  | --- | --- |\n"
	const tight = "<li>c</li>\n"
	ul := func(s string) string { return "<ul>\n" + s + "</ul>\n" }
	li := func(s string) string { return "<li>\n" + s + "</li>\n" }

	for _, tt := range []struct{ name, in, want string }{
		{"33 本文の行がある表（公開）", table + "  | 1 | 2 |\n- c\n", ul(li(wantOneRow) + tight)},
		{"33 表がリストの最後", "- c\n" + table, ul(tight + li(wantHeadOnly))},
		{"33 入れ子のリストの最後", "- c\n- - | a | b |\n    | --- | --- |\n", ul(tight + li(ul(li(wantHeadOnly))))},
		{"33 引用の中の表", "- > | a | b |\n  > | --- | --- |\n- c\n", ul(li("<blockquote>\n"+wantHeadOnly+"</blockquote>\n") + tight)},
		{"33 記号が違えば、別のリスト", table + "* c\n", ul(li(wantHeadOnly)) + ul(tight)},
		{"33 列の数が合わない段落（BUG-202）", "- | a |\n  | --- | --- |\n- c\n", ul("<li>| a |\n| --- | --- |</li>\n" + tight)},
		{"33 区切りの行が届いていない段落（BUG-212）", "- | a | b |\n| --- | --- |\n- c\n", ul("<li>| a | b |\n| --- | --- |</li>\n" + tight)},
		{"33 表の無いリスト", "- c\n- c\n", ul(tight + tight)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_ListLoosenedTime は、項目が多くても、入れ子が深くても、時間が伸びすぎないことを検証する
// （UT-201 のケース 34。根拠: NFR-011 / IMP-111。BUG-214）。
func TestRender_ListLoosenedTime(t *testing.T) {
	const deep = 300
	var nest strings.Builder
	for i := range deep {
		nest.WriteString(strings.Repeat("  ", i) + "- x\n")
	}
	for _, tt := range []struct{ name, in string }{
		{"34 本文の行のある表の項目が続く", strings.Repeat("- | a |\n  | - |\n  | 1 |\n", longCount(10000))},
		{"34 最後だけが見出しの行だけの表", strings.Repeat("- x\n", longCount(20000)) + "- | a |\n  | - |\n"},
		{"34 深い入れ子の組", strings.Repeat(nest.String(), 5)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			render(t, tt.in)
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった。want 5 秒以内", d)
			}
		})
	}
}

// TestRender_ListLoosenedSkeleton は、広いリストになっても、行の目印・タスクの目印が今までどおり付くことを検証する
// （UT-218 のケース 28。根拠: FR-028, FR-141 / IMP-120, IMP-129。BUG-214）。
func TestRender_ListLoosenedSkeleton(t *testing.T) {
	src := "- [ ] t\n  | a |\n  | --- |\n- [x] c\n"
	locs := locate(t, src)
	if len(locs.Tasks) != 2 || len(locs.Tables) != 1 {
		t.Fatalf("want タスク 2・表 1: %+v", locs)
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, "type=\"checkbox\""); n != 2 {
		t.Errorf("チェックボックスが %d 個, want 2\n%s", n, res.HTML)
	}
	for _, want := range []string{testRefKey + ":task:0", testRefKey + ":task:1", "data-line=\"" + testRefKey + ":4\"", "</p>"} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("%q が無い\n%s", want, res.HTML)
		}
	}
}
