package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_BlockAfterTable は、表のすぐ次の行に書いた、1 以外の番号の項目・中身の無い項目・4 つ以上の字下げの行が、そこで表を終える
// ことと、`===` と `--` だけの行は表の行になることを検証する（UT-201 のケース 13〜17。根拠: MD-024 / IMP-111。BUG-203）。
//
// GitHub のファイルの表示で確かめた形は、名前の後ろに「公開」と書いた。ほかは cmark-gfm を手元で動かして見当を付けたもの。
func TestRender_BlockAfterTable(t *testing.T) {
	const head, row = "| a | b |\n| --- | --- |\n", "| 1 | 2 |\n"
	for _, tt := range []struct{ name, in, want string }{
		// ケース 13: 1 以外の番号の項目
		{"13 3. （公開）", head + row + "3. c\n", wantOneRow + "<ol start=\"3\">\n<li>c</li>\n</ol>\n"},
		{"13 括弧の番号", head + row + "2) c\n", wantOneRow + "<ol start=\"2\">\n<li>c</li>\n</ol>\n"},
		{"13 0 番", head + row + "0. c\n", wantOneRow + "<ol start=\"0\">\n<li>c</li>\n</ol>\n"},
		{"13 3 つまでの字下げ", head + row + "   10. c\n", wantOneRow + "<ol start=\"10\">\n<li>c</li>\n</ol>\n"},
		{"13 見出しの行だけの表", head + "2. c\n", wantHeadOnly + "<ol start=\"2\">\n<li>c</li>\n</ol>\n"},
		{"13 項目の中に |", head + row + "2. c | d\n", wantOneRow + "<ol start=\"2\">\n<li>c | d</li>\n</ol>\n"},
		{"13 続く項目", head + row + "2. c\n3. d\n", wantOneRow + "<ol start=\"2\">\n<li>c</li>\n<li>d</li>\n</ol>\n"},
		{"13 続く表の行は、項目の文字の続き", head + row + "2. c\n| 3 | 4 |\n", wantOneRow + "<ol start=\"2\">\n<li>c\n| 3 | 4 |</li>\n</ol>\n"},
		{"13 1 番（前から同じ）", head + row + "1. c\n", wantOneRow + "<ol>\n<li>c</li>\n</ol>\n"},

		// ケース 14: 中身の無い項目
		{"14 *", head + row + "*\n", wantOneRow + "<ul>\n<li></li>\n</ul>\n"},
		{"14 +", head + row + "+\n", wantOneRow + "<ul>\n<li></li>\n</ul>\n"},
		{"14 1.", head + row + "1.\n", wantOneRow + "<ol>\n<li></li>\n</ol>\n"},
		{"14 -（前から同じ）", head + row + "-\n", wantOneRow + "<ul>\n<li></li>\n</ul>\n"},

		// ケース 15: 4 つ以上の字下げ
		{"15 4 つの空白（公開）", head + row + "    c\n", wantOneRow + codeOf("c")},
		{"15 両端に | のある行", head + row + "    | c | d |\n", wantOneRow + codeOf("| c | d |")},
		{"15 タブ", head + row + "\tc\n", wantOneRow + codeOf("c")},
		{"15 続く行", head + row + "    c\n      d\n", wantOneRow + codeOf("c", "  d")},
		{"15 その後ろの表の行は、段落", head + row + "    c\n| 3 | 4 |\n", wantOneRow + codeOf("c") + "<p>| 3 | 4 |</p>\n"},
		{"15 見出しの行だけの表", head + "    c\n", wantHeadOnly + codeOf("c")},
		{"15 3 つの空白は、表の行", head + "   | 1 | 2 |\n", wantOneRow},

		// ケース 16: = と - だけの行
		{"16 ===", head + "===\n", rowOf("===", "")},
		{"16 =", head + "=\n", rowOf("=", "")},
		{"16 --", head + "--\n", rowOf("--", "")},
		{"16 字下げと行の終わりの空白", head + "  ===  \n", rowOf("===", "")},
		{"16 --- は水平線（前から同じ）", head + row + "---\n", wantOneRow + "<hr>\n"},
		{"16 続く番号の項目", head + "===\n2. c\n", rowOf("===", "") + "<ol start=\"2\">\n<li>c</li>\n</ol>\n"},

		// ケース 17: 項目と引用の中の表
		{"17 項目の中の 2.", "- | a | b |\n  | --- | --- |\n  2. c\n", "<ul>\n<li>\n" + wantHeadOnly + "<ol start=\"2\">\n<li>c</li>\n</ol>\n</li>\n</ul>\n"},
		{"17 項目の中の字下げ", "- | a | b |\n  | --- | --- |\n      c\n", "<ul>\n<li>\n" + wantHeadOnly + codeOf("c") + "</li>\n</ul>\n"},
		{"17 項目の中の、項目の分だけの字下げ", "- | a | b |\n  | --- | --- |\n    c\n", "<ul>\n<li>\n" + rowOf("c", "") + "</li>\n</ul>\n"},
		{"17 引用の中の 2.", "> | a | b |\n> | --- | --- |\n> 2. c\n", "<blockquote>\n" + wantHeadOnly + "<ol start=\"2\">\n<li>c</li>\n</ol>\n</blockquote>\n"},
		{"17 引用の中の表の次の、> の無い字下げ", "> | a | b |\n> | --- | --- |\n    c\n", "<blockquote>\n" + wantHeadOnly + "</blockquote>\n" + codeOf("c")},
		{"17 外側のリストの次の番号（公開。前から同じ）", "5. | a | b |\n   | --- | --- |\n   | 1 | 2 |\n6. c\n", "<ol start=\"5\">\n<li>\n" + wantOneRow + "</li>\n<li>c</li>\n</ol>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// codeOf は、字下げで書いたコードブロックの HTML を返す。
func codeOf(lines ...string) string {
	return "<div class=\"code-block\"><pre><code><span class=\"line\"><span class=\"cl\">" +
		strings.Join(lines, "\n</span></span><span class=\"line\"><span class=\"cl\">") + "\n</span></span></code></pre></div>\n"
}

// TestRender_BlockAfterParagraph は、表にならない段落では、今までどおり段落の続き（か Setext の見出し）として読むことを検証する
// （UT-201 のケース 18。根拠: MD-024, MD-020 / IMP-111。BUG-203）。**上と対で書く**——上だけなら「どの段落でも切る」実装が通る。
func TestRender_BlockAfterParagraph(t *testing.T) {
	const bad = "| a |\n| --- | --- |\n" // 列の数が合わない（BUG-202）
	for _, tt := range []struct{ name, in, want string }{
		{"18 段落の次の 2.", "x\n2. c\n", "<p>x\n2. c</p>\n"},
		{"18 段落の次の *", "x\n*\n", "<p>x\n*</p>\n"},
		{"18 段落の次の字下げ", "x\n    c\n", "<p>x\nc</p>\n"},
		{"18 段落の次の ===", "x\n===\n", "<h1 id=\"user-content-x\">x</h1>\n"},
		{"18 段落の次の --", "x\n--\n", "<h2 id=\"user-content-x\">x</h2>\n"},
		{"18 列の数が合わない段落の次の 2.", bad + "2. c\n", "<p>| a |\n| --- | --- |\n2. c</p>\n"},
		{"18 列の数が合わない段落の次の字下げ", bad + "    c\n", "<p>| a |\n| --- | --- |\nc</p>\n"},
		{"18 列の数が合わない段落の次の ===", bad + "===\n", "<h1 id=\"user-content--a-----------\">| a |\n| --- | --- |</h1>\n"},
		{"18 項目の中の段落の次の、届かない字下げ", "- x\n      c\n", "<ul>\n<li>x\nc</li>\n</ul>\n"},
		{"18 引用の中の段落の次の、> の無い字下げ", "> x\n    c\n", "<blockquote>\n<p>x\nc</p>\n</blockquote>\n"},
		{"18 リストの中の字下げのコード", "- x\n\n      c\n", "<ul>\n<li>\n<p>x</p>\n" + codeOf("c") + "</li>\n</ul>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_BlockLinesLong は、番号や字下げの行が何万行も続く段落でも、変換が行の数に比例した時間で終わることを検証する
// （UT-201 のケース 19。根拠: NFR-011 / IMP-111。BUG-203）。行のたびに段落を初めから読み直すと、2 乗で伸びる。
func TestRender_BlockLinesLong(t *testing.T) {
	n := longCount(20_000)
	for _, tt := range []struct{ name, head, unit string }{
		{"番号の行", "a\n", "2. c\n"},
		{"字下げの行", "a\n", "    c\n"},
		{"列の数が合わない区切りの行の後ろ", "| a |\n| --- | --- |\n", "    c\n"},
		{"表の行の間の ===", "| a | b |\n| --- | --- |\n", "===\nc\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			out := render(t, tt.head+strings.Repeat(tt.unit, n))
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった", d)
			}
			if got := strings.Count(out, "c"); got < n {
				t.Errorf("c が %d 個, want %d 個以上", got, n)
			}
		})
	}
}

// TestLocate_BlockAfterTable は、表の外に出た項目のタスクと、その後ろの表を、描画も書き換えの位置も同じに数えることを検証する
// （UT-218 のケース 24。根拠: FR-141, FR-142 / IMP-120, IMP-121。BUG-203）。
func TestLocate_BlockAfterTable(t *testing.T) {
	src := "| a | b |\n| --- | --- |\n| 1 | 2 |\n2. [ ] t\n\n| c |\n| --- |\n===\n"
	locs := locate(t, src)
	if len(locs.Tasks) != 1 || len(locs.Tables) != 2 || len(locs.Tables[0].Cells) != 2 || len(locs.Tables[1].Cells) != 2 {
		t.Fatalf("want タスク 1 つと、2 行の表 2 つ: %+v", locs)
	}
	last := locs.Tables[1].Cells[1][0].Content
	if got := src[last.Start:last.Stop]; got != "===" {
		t.Errorf("2 つ目の表の本文のセルが %q, want %q", got, "===")
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if c, k := strings.Count(res.HTML, ":cell:"), strings.Count(res.HTML, ":task:"); c != 6 || k != 1 {
		t.Errorf("セルの目印が %d 個, want 6。タスクの目印が %d 個, want 1\n出力: %s", c, k, res.HTML)
	}
}
