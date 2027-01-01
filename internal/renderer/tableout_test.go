package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_RowOutsideContainer は、引用や項目の中の表のすぐ次に、`>` や字下げの足りない行を書くと、そこで表が終わり、入れ物の外の
// 段落になることを検証する（UT-201 のケース 27・28。根拠: MD-024 / IMP-111。BUG-213）。
//
// GitHub のファイルの表示で確かめた形は、名前の後ろに「公開」と書いた。ほかは cmark-gfm を手元で動かして見当を付けたもの。
func TestRender_RowOutsideContainer(t *testing.T) {
	const inQuote, inItem = "> | a | b |\n> | --- | --- |\n", "- | a | b |\n  | --- | --- |\n"
	quote := func(s string) string { return "<blockquote>\n" + s + "</blockquote>\n" }
	item := func(s string) string { return "<ul>\n<li>\n" + s + "</li>\n</ul>\n" }
	const row = "<p>| 1 | 2 |</p>\n"

	for _, tt := range []struct{ name, in, want string }{
		// ケース 27: 届いていない普通の行
		{"27 引用（公開）", inQuote + "| 1 | 2 |\n", quote(wantHeadOnly) + row},
		{"27 引用で、本文の行の後ろ", inQuote + "> | 1 | 2 |\nx\n", quote(wantOneRow) + "<p>x</p>\n"},
		{"27 引用で、3 つの字下げ", inQuote + "   x\n", quote(wantHeadOnly) + "<p>x</p>\n"},
		{"27 引用で、===", inQuote + "===\n", quote(wantHeadOnly) + "<p>===</p>\n"},
		{"27 引用で、--", inQuote + "--\n", quote(wantHeadOnly) + "<p>--</p>\n"},
		{"27 項目（公開）", inItem + "| 1 | 2 |\n", item(wantHeadOnly) + row},
		{"27 項目で、字下げが 1 つ足りない", inItem + " | 1 | 2 |\n", item(wantHeadOnly) + row},
		{"27 番号の項目", "1. | a | b |\n   | --- | --- |\n  x\n", "<ol>\n<li>\n" + wantHeadOnly + "</li>\n</ol>\n<p>x</p>\n"},
		{"27 入れ子の引用で、> が 1 つ足りない", "> > | a | b |\n> > | --- | --- |\n> x\n", quote(quote(wantHeadOnly) + "<p>x</p>\n")},
		{"27 引用の中の項目", "> - | a | b |\n>   | --- | --- |\n> x\n", quote(item(wantHeadOnly) + "<p>x</p>\n")},
		{"27 項目の中の引用", "- > | a | b |\n  > | --- | --- |\n  x\n", "<ul>\n<li>\n" + quote(wantHeadOnly) + "x</li>\n</ul>\n"},

		// ケース 28: 外に出た段落の続き
		{"28 続く文字", inQuote + "x\ny\n", quote(wantHeadOnly) + "<p>x\ny</p>\n"},
		{"28 字下げのある表の行は、段落の続き", inItem + "x\n  | 3 | 4 |\n", item(wantHeadOnly) + "<p>x\n| 3 | 4 |</p>\n"},
		{"28 > のある行は、新しい引用", inQuote + "x\n> | 3 | 4 |\n", quote(wantHeadOnly) + "<p>x</p>\n" + quote("<p>| 3 | 4 |</p>\n")},
		{"28 続く項目", inItem + "x\n- y\n", item(wantHeadOnly) + "<p>x</p>\n<ul>\n<li>y</li>\n</ul>\n"},
		{"28 外の新しい表", inQuote + "| a | b |\n| --- | --- |\n| 1 | 2 |\n", quote(wantHeadOnly) + wantOneRow},
		{"28 外の書式", inQuote + "**x** `y`\n", quote(wantHeadOnly) + "<p><strong>x</strong> <code>y</code></p>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_RowInsideContainer は、届いている行と、表にならない段落の続きの行は、今までどおり中に入ることを検証する（UT-201 の
// ケース 29。根拠: MD-024, MD-020 / IMP-111。BUG-213）。**上と対で書く**——上だけなら「届いていない行はいつも外に出す」実装が通る。
func TestRender_RowInsideContainer(t *testing.T) {
	quote := func(s string) string { return "<blockquote>\n" + s + "</blockquote>\n" }
	for _, tt := range []struct{ name, in, want string }{
		{"29 ほかのブロックを始める行は、外でそのブロックになる: 見出し", "> | a | b |\n> | --- | --- |\n# h\n", quote(wantHeadOnly) + "<h1 id=\"user-content-h\">h</h1>\n"},
		{"29 同じく、水平線", "> | a | b |\n> | --- | --- |\n***\n", quote(wantHeadOnly) + "<hr>\n"},
		{"29 同じく、番号の項目", "> | a | b |\n> | --- | --- |\n2. c\n", quote(wantHeadOnly) + "<ol start=\"2\">\n<li>c</li>\n</ol>\n"},
		{"29 同じく、タグだけの行", "> | a | b |\n> | --- | --- |\n<br>\n", quote(wantHeadOnly) + "<br>\n"},
		{"29 引用で、届いている文字", "> | a | b |\n> | --- | --- |\n> x\n", quote(rowOf("x", ""))},
		{"29 項目で、届いている文字", "- | a | b |\n  | --- | --- |\n  x\n", "<ul>\n<li>\n" + rowOf("x", "") + "</li>\n</ul>\n"},
		{"29 入れ物の外の表", "| a | b |\n| --- | --- |\nx\n", rowOf("x", "")},
		{"29 引用の中の段落", "> x\ny\n", quote("<p>x\ny</p>\n")},
		{"29 項目の中の段落", "- x\ny\n", "<ul>\n<li>x\ny</li>\n</ul>\n"},
		{"29 列の数が合わない段落（BUG-202）", "> | a |\n> | --- | --- |\nx\n", quote("<p>| a |\n| --- | --- |\nx</p>\n")},
		{"29 区切りの行が届いていない段落（BUG-212）", "> | a | b |\n| --- | --- |\nx\n", quote("<p>| a | b |\n| --- | --- |\nx</p>\n")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_RowOutsideTime は、入れ物の中の表と外の行が長く続いても、時間が行の数の 2 乗に伸びないことを検証する
// （UT-201 のケース 30。根拠: NFR-011 / IMP-111。BUG-213）。
func TestRender_RowOutsideTime(t *testing.T) {
	n := longCount(20000)
	for _, tt := range []struct{ name, in string }{
		{"30 外に出た行が続く", "> | a |\n> | - |\n" + strings.Repeat("x\n", n)},
		{"30 長い表の後ろ", "> | a |\n> | - |\n" + strings.Repeat("> | 1 |\n", n) + "x\n"},
		{"30 表と外の行の組", strings.Repeat("> | a |\n> | - |\nx\n", n/2)},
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

// TestLocate_RowOutsideContainer は、外に出た行をセルに数えず、描画も書き換えの位置も同じに数えることを検証する
// （UT-218 のケース 27。根拠: FR-142 / IMP-120, IMP-121。BUG-213）。
func TestLocate_RowOutsideContainer(t *testing.T) {
	src := "> | a |\n> | --- |\n> | 1 |\n| 2 |\n\n| c |\n| --- |\n| 3 |\n"
	locs := locate(t, src)
	if len(locs.Tables) != 2 || len(locs.Tables[0].Cells) != 2 || len(locs.Tables[1].Cells) != 2 {
		t.Fatalf("want 2 行の表 2 つ: %+v", locs)
	}
	for i, want := range []string{"1", "3"} {
		cell := locs.Tables[i].Cells[1][0].Content
		if got := src[cell.Start:cell.Stop]; got != want {
			t.Errorf("表 %d の本文のセルが %q, want %q", i, got, want)
		}
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if c := strings.Count(res.HTML, ":cell:"); c != 4 {
		t.Errorf("セルの目印が %d 個, want 4\n出力: %s", c, res.HTML)
	}
}
