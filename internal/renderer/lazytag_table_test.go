package renderer

import (
	"strings"
	"testing"
	"time"
)

// 表の HTML。下のテストの期待値で使う（見出しの行だけの表と、本文が 1 行の表）。
const (
	wantHeadOnly = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n</table>\n"
	wantOneRow   = "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n"
)

// TestRender_TagLineAfterTable は、表のすぐ次の行に書いたタグだけの行が、そこで表を終えて、次の空行までを生 HTML として出すことを
// 検証する（UT-209 のケース 134〜136。根拠: MD-072, MD-024 / IMP-111。BUG-195）。
//
// **ケース 134・135 と、136 は対で書く**——前だけなら「タグだけの行なら、どこでも段落を切る」実装が通る。GitHub で確かめた形は、
// 名前の後ろに「公開」（公開ファイル）と書いた。ほかは、cmark-gfm の同じ条件で読まれると見立てたもの。
func TestRender_TagLineAfterTable(t *testing.T) {
	const head, row = "| a | b |\n| --- | --- |\n", "| 1 | 2 |\n"
	for _, tt := range []struct{ name, in, want string }{
		// ケース 134: 表の外に出る
		{"134 <br>（公開）", head + row + "<br>\n", wantOneRow + "<br>\n"},
		{"134 <br/>（公開）", head + row + "<br/>\n", wantOneRow + "<br/>\n"},
		{"134 </br>（公開）", head + row + "</br>\n", wantOneRow + "</br>\n"},
		{"134 画像（1 枚ずつの段落になる）", head + row + "<img src=\"https://example.com/x.png\">\n", wantOneRow + "<p><img src=\"https://example.com/x.png\"></p>\n"},
		{"134 見出しの行だけの表", head + "<br>\n", wantHeadOnly + "<br>\n"},
		{"134 両端の | の無い表", "a | b\n--- | ---\n1 | 2\n<br>\n", wantOneRow + "<br>\n"},
		{"134 3 つまでの字下げと、行の終わりの空白", head + row + "   <br>  \n", wantOneRow + "   <br>  \n"},
		{"134 表の上に文字がある段落", "x\n" + head + row + "<br>\n", "<p>x</p>\n" + wantOneRow + "<br>\n"},
		{"134 リンクの定義のすぐ下の表", "[r]: https://example.com\n" + head + row + "<br>\n", wantOneRow + "<br>\n"},
		{"134 見出しに \\| とコード", "| `x\\|y` | b |\n| --- | --- |\n<br>\n", "<table>\n<thead>\n<tr>\n<th><code>x|y</code></th>\n<th>b</th>\n</tr>\n</thead>\n</table>\n<br>\n"},
		{"134 項目の中の表", "- | a | b |\n  | --- | --- |\n  | 1 | 2 |\n  <br>\n", "<ul>\n<li>\n" + wantOneRow + "<br>\n</li>\n</ul>\n"},
		{"134 引用の中の表", "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n> <br>\n", "<blockquote>\n" + wantOneRow + "<br>\n</blockquote>\n"},

		// ケース 135: 次の空行までは生 HTML。Markdown の記号は文字のまま
		{"135 続く文字の行", head + row + "<br>\n**c**\n\n**d**\n", wantOneRow + "<br>\n**c**\n<p><strong>d</strong></p>\n"},
		{"135 続く表の行も文字のまま", head + row + "<br>\n| 3 | 4 |\n", wantOneRow + "<br>\n| 3 | 4 |\n"},
		{"135 続くブロックのタグ（公開）", head + row + "<br/>\n<div align=\"right\">\nx\n</div>\n", wantOneRow + "<br/>\n<div align=\"right\">\nx\n</div>\n"},
		{"135 空行の後ろの、次の表", head + "<br>\n\n" + head + "<br>\n", wantHeadOnly + "<br>\n" + wantHeadOnly + "<br>\n"},

		// ケース 136: タグだけでない行は表の行のまま。表にならない段落は、段落の続きのまま
		{"136 タグの後ろの文字", head + "<br> c\n", rowOf("<br> c", "")},
		{"136 タグの後ろの |", head + "<br> | c\n", rowOf("<br>", "c")},
		{"136 両端の | のある行", head + "| <br> |\n", rowOf("<br>", "")},
		{"136 2 つのタグ", head + "<br><br>\n", rowOf("<br><br>", "")},
		{"136 文字を囲むタグ", head + "<b>c</b>\n", rowOf("<b>c</b>", "")},
		{"136 タグの無い行", head + "c\n", rowOf("c", "")},
		{"136 列の数が合わない（表にならない）", "| a | b |\n| --- |\n<br>\n", "<p>| a | b |\n| --- |\n<br></p>\n"},
		{"136 列の数が合わない区切りの後ろの、合う区切り（表にならない）", "| a | b |\n| --- |\n" + head + "<br>\n", "<p>| a | b |\n| --- |\n| a | b |\n| --- | --- |\n<br></p>\n"},
		{"136 区切りの行が無い", "| a | b |\n<br>\n", "<p>| a | b |\n<br></p>\n"},
		{"136 区切りに見える行だけ", "| --- | --- |\n<br>\n", "<p>| --- | --- |\n<br></p>\n"},
		{"136 表の後ろの、ふつうの段落", head + "<br>\n\nx\n<br>\n", wantHeadOnly + "<br>\n<p>x\n<br></p>\n"},
		{"136 ふつうの段落の後ろの表", "x\n<br>\n\n" + head + "<br>\n", "<p>x\n<br></p>\n" + wantHeadOnly + "<br>\n"},
		{"136 リンクの定義のすぐ下の区切り（定義を除くと、見出しの行が無い）", "[r]: https://example.com\n| --- | --- |\n<br>\n", "<p>| --- | --- |\n<br></p>\n"},
		{"136 タグの行のすぐ下から始まる表", "x\n<br>\n" + head, "<p>x\n<br></p>\n" + wantHeadOnly},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// rowOf は、本文が 1 行（セルは a と b）の表の HTML を返す。
func rowOf(a, b string) string {
	return strings.Replace(wantOneRow, "<td>1</td>\n<td>2</td>", "<td>"+a+"</td>\n<td>"+b+"</td>", 1)
}

// TestRender_TagLinesLong は、タグだけの行が何万行も続く段落でも、変換が行の数に比例した時間で終わることを検証する
// （UT-209 のケース 137。根拠: NFR-011 / IMP-111。BUG-195）。行のたびに段落を初めから読み直すと、2 乗で伸びる。
func TestRender_TagLinesLong(t *testing.T) {
	n := longCount(20_000)
	for _, tt := range []struct{ name, head, unit string }{
		{"区切りの行の無い段落", "a\n", "<br>\n"},
		{"区切りの行に見えて、そうでない行", "a\n", "-:-\n<br>\n"},
		{"列の数が合わない区切りの行", "| a | b |\n| --- |\n", "<br>\n"},
		{"列の数が合わない区切りの行が並ぶもの", "| a | b |\n", "| --- |\n| --- |\n| --- |\n<br>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			out := render(t, tt.head+strings.Repeat(tt.unit, n))
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった", d)
			}
			if got := strings.Count(out, "<br>"); got != n {
				t.Errorf("<br> が %d 個, want %d", got, n)
			}
		})
	}
}

// TestLocate_TagLineAfterTable は、生 HTML になった表の行を、描画も書き換えの位置も数えないことを検証する
// （UT-218 のケース 21。根拠: FR-142 / IMP-120, IMP-121。BUG-195）。
func TestLocate_TagLineAfterTable(t *testing.T) {
	src := "| a | b |\n| --- | --- |\n| 1 | 2 |\n<br>\n| 3 | 4 |\n\n| c |\n| --- |\n| 5 |\n"
	locs := locate(t, src)
	if len(locs.Tables) != 2 || len(locs.Tables[0].Cells) != 2 {
		t.Fatalf("Tables が want と違う（表 2 つ、1 つ目は 2 行）: %+v", locs.Tables)
	}
	last := locs.Tables[1].Cells[1][0].Content
	if got := src[last.Start:last.Stop]; got != "5" {
		t.Errorf("2 つ目の表の本文のセルが %q, want %q", got, "5")
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, ":cell:"); n != 6 {
		t.Errorf("セルの目印が %d 個, want 6\n出力: %s", n, res.HTML)
	}
}
