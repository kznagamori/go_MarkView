package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_LazyDelimiter は、引用や項目の中の見出しの行のすぐ次に、`>` や字下げの足りない区切りの行を書いても、表にしないことを
// 検証する（UT-201 のケース 23・24。根拠: MD-024 / IMP-111。BUG-212）。
//
// GitHub のファイルの表示で確かめた形は、名前の後ろに「公開」と書いた。ほかは cmark-gfm を手元で動かして見当を付けたもの。
func TestRender_LazyDelimiter(t *testing.T) {
	const head, row = "| a | b |\n| --- | --- |\n", "| 1 | 2 |\n"
	quote := func(s string) string { return "<blockquote>\n" + s + "</blockquote>\n" }
	item := func(s string) string { return "<ul>\n<li>" + s + "</li>\n</ul>\n" }
	const text, whole = "| a | b |\n| --- | --- |", "| a | b |\n| --- | --- |\n| 1 | 2 |"

	for _, tt := range []struct{ name, in, want string }{
		// ケース 23: 届いていない区切りの行
		{"23 引用（公開）", "> " + head + row, quote("<p>" + whole + "</p>\n")},
		{"23 引用で、両端の | が無い", "> a | b\n--- | ---\n1 | 2\n", quote("<p>a | b\n--- | ---\n1 | 2</p>\n")},
		{"23 引用で、1 列", "> a\n| --- |\n", quote("<p>a\n| --- |</p>\n")},
		{"23 入れ子の引用で、> が 1 つ足りない", "> > | a | b |\n> | --- | --- |\n> | 1 | 2 |\n", quote(quote("<p>" + whole + "</p>\n"))},
		{"23 項目の文字のすぐ次の表（公開）", "- x\n" + head + row, item("x\n" + whole)},
		{"23 項目の文字のすぐ次の、-- だけの行（公開）", "* x\n  y\n--\n", item("x\ny\n--")},
		{"23 引用の中の、項目の文字のすぐ次の表（公開）", "> - x\n> | a | b |\n> |-|-|\n", quote(item("x\n| a | b |\n|-|-|"))},
		{"23 項目", "- " + head + row, item(whole)},
		{"23 項目で、字下げが 1 つ足りない", "- | a | b |\n | --- | --- |\n | 1 | 2 |\n", item(whole)},
		{"23 番号の項目", "1. | a | b |\n  | --- | --- |\n", "<ol>\n<li>" + text + "</li>\n</ol>\n"},
		{"23 入れ子の項目で、外側までの字下げ", "- - | a | b |\n  | --- | --- |\n", "<ul>\n<li>\n" + item(text) + "</li>\n</ul>\n"},
		{"23 項目の中の引用", "- > | a | b |\n  | --- | --- |\n", "<ul>\n<li>\n" + quote("<p>"+text+"</p>\n") + "</li>\n</ul>\n"},
		{"23 引用の中の項目", "> - | a | b |\n> | --- | --- |\n", quote(item(text))},
		{"23 上にリンクの定義", "> [r]: /u\n> | a | b |\n| --- | --- |\n", quote("<p>" + text + "</p>\n")},

		// ケース 24: その次の行は、段落のすぐ次と同じ
		{"24 番号の項目", "> " + head + "2. c\n", quote("<p>"+text+"</p>\n") + "<ol start=\"2\">\n<li>c</li>\n</ol>\n"},
		{"24 タグだけの行", "> " + head + "<br>\n", quote("<p>"+text+"</p>\n") + "<br>\n"},
		{"24 4 つの字下げ", "> " + head + "    c\n", quote("<p>" + text + "\nc</p>\n")},
		{"24 空行の後ろの表", "> " + head + "\n" + head, quote("<p>"+text+"</p>\n") + wantHeadOnly},
		{"24 引用の中の、空行の後ろの表", "> " + head + ">\n> | a | b |\n> | --- | --- |\n", quote("<p>" + text + "</p>\n" + wantHeadOnly)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_LazyDelimiterHeading は、表にしない 2 行の次に届いた `===` があれば、見出しになることを検証する（UT-201 のケース 24。
// 根拠: MD-024 / IMP-111。BUG-212）。**見出しの線を試すときだけ、段落の行の頭の空白が先に除かれる**ので、区切りの行を字下げしておく。
func TestRender_LazyDelimiterHeading(t *testing.T) {
	got := render(t, "- | a | b |\n | --- | --- |\n  ===\n")
	if strings.Contains(got, "<table") || !strings.Contains(got, "| a | b |\n| --- | --- |</h1>") {
		t.Errorf("2 行とも見出しの文字になっていない: %q", got)
	}
}

// TestRender_ReachedDelimiter は、区切りの行が入れ物に届いていれば、今までどおり表にすることを検証する（UT-201 のケース 25。根拠:
// MD-024 / IMP-111。BUG-212）。**上と対で書く**——上だけなら「引用と項目の中では表にしない」実装が通る。
func TestRender_ReachedDelimiter(t *testing.T) {
	quote := func(s string) string { return "<blockquote>\n" + s + "</blockquote>\n" }
	for _, tt := range []struct{ name, in, want string }{
		{"25 引用", "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n", quote(wantOneRow)},
		{"25 引用で、> の後ろの空白が無い", ">| a | b |\n>| --- | --- |\n", quote(wantHeadOnly)},
		{"25 引用で、> の前に 3 つの空白", "> | a | b |\n   > | --- | --- |\n", quote(wantHeadOnly)},
		{"25 項目", "- | a | b |\n  | --- | --- |\n  | 1 | 2 |\n", "<ul>\n<li>\n" + wantOneRow + "</li>\n</ul>\n"},
		{"25 項目で、タブの字下げ", "- | a | b |\n\t| --- | --- |\n", "<ul>\n<li>\n" + wantHeadOnly + "</li>\n</ul>\n"},
		{"25 見出しの行だけが届いていない", "> x\n| a | b |\n> | --- | --- |\n> | 1 | 2 |\n", quote("<p>x</p>\n" + wantOneRow)},
		{"25 入れ物の外", "| a | b |\n| --- | --- |\n| 1 | 2 |\n", wantOneRow},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_LazyDelimiterTime は、届いていない行が長く続く段落でも、時間が行の数の 2 乗に伸びないことを検証する
// （UT-201 のケース 26。根拠: NFR-011 / IMP-111。BUG-212）。
func TestRender_LazyDelimiterTime(t *testing.T) {
	n := longCount(20000)
	for _, tt := range []struct{ name, in string }{
		{"26 続く区切りの行", "> | a |\n" + strings.Repeat("| - |\n", n)},
		{"26 続く文字の後ろの区切り", "> a\n" + strings.Repeat("b\n", n) + "| - |\n" + strings.Repeat("2. c\n", 10)},
		{"26 見出しと区切りの組", strings.Repeat("> | a |\n| - |\n", n)},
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

// TestLocate_LazyDelimiter は、表にしない段落を、描画も書き換えの位置も同じに数えることを検証する（UT-218 のケース 26。根拠: FR-142 /
// IMP-120, IMP-121。BUG-212）。数え方が分かれると、別の表のセルを書き換える。
func TestLocate_LazyDelimiter(t *testing.T) {
	src := "> | a | b |\n| --- | --- |\n| 1 | 2 |\n\n| c |\n| --- |\n| 3 |\n"
	locs := locate(t, src)
	if len(locs.Tables) != 1 || len(locs.Tables[0].Cells) != 2 {
		t.Fatalf("want 2 行の表 1 つ: %+v", locs)
	}
	cell := locs.Tables[0].Cells[1][0].Content
	if got := src[cell.Start:cell.Stop]; got != "3" {
		t.Errorf("表の本文のセルが %q, want %q", got, "3")
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if c := strings.Count(res.HTML, ":cell:"); c != 2 {
		t.Errorf("セルの目印が %d 個, want 2\n出力: %s", c, res.HTML)
	}
}
