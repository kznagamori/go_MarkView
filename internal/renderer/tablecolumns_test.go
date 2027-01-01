package renderer

import (
	"strings"
	"testing"
)

// TestRender_TableColumns は、見出しと区切りの行の列の数が違えば表にせず、同じなら表にすることを検証する
// （UT-201 のケース 7〜11。根拠: MD-024 / IMP-111。BUG-202）。
//
// **表になるものと、ならないものを対で書く**——片方だけなら「見出しの空のセルを数えない」「`\|` も区切りに数える」実装が通る。
// GitHub のファイルの表示で確かめた形は、名前の後ろに「公開」と書いた。ほかは cmark-gfm を手元で動かして見当を付けたもの。
func TestRender_TableColumns(t *testing.T) {
	const body = "| 1 | 2 |\n"
	for _, tt := range []struct {
		name, in string
		cells    int // 見出しのセルの数。0 なら表にならない
	}{
		// ケース 7: 見出しの列が少ない
		{"7 両端の | あり（公開）", "| a |\n| --- | --- |\n", 0},
		{"7 終わりの | だけ", "a |\n---|---\n", 0},
		{"7 始まりの | だけ（公開）", "| a | b\n---|---|---\n", 0},
		{"7 | の無い見出し", "a\n| --- | --- |\n", 0},
		{"7 | 1 つだけの見出し", "|\n| --- |\n", 0},

		// ケース 8: 空のセルも 1 列に数える
		{"8 終わりの空のセル（空白なし）", "| a ||\n| --- | --- |\n", 2},
		{"8 終わりの空のセルが 2 つ", "|a|||\n|-|-|-|\n", 3},
		{"8 終わりの空のセル（空白あり）", "| a | |\n| --- | --- |\n", 2},
		{"8 初めの空のセル", "|| a |\n| --- | --- |\n", 2},
		{"8 空のセルだけ", "|||\n| --- | --- |\n", 2},
		{"8 終わりの | の後ろの NBSP", "| a |\u00a0\n| --- | --- |\n", 2},
		{"8 行の終わりの空白とタブは数えない", "| a | b |  \t\n| --- | --- |  \n", 2},
		{"8 空のセルの分だけ見出しが多い", "| a ||\n| --- |\n", 0},
		{"8 空のセルを足しても足りない", "||\n| --- | --- |\n", 0},

		// ケース 9: \| は区切りに数えない。コードの中の | は数える
		{"9 \\| を含むセル 1 つ", "| a \\| b |\n| --- |\n", 1},
		{"9 \\| を区切りに数えると合う", "| a \\| b |\n| --- | --- |\n", 0},
		{"9 \\\\| も区切りでない", "| a \\\\| b |\n| --- | --- |\n", 0},
		{"9 行の頭の \\|", "\\| a | b\n| --- | --- |\n", 2},
		{"9 コードの中の |", "| `a | b` |\n| --- | --- |\n", 2},

		// ケース 10: 段落のどこにあっても同じ
		{"10 上に文字がある（足りない）", "x\n| a |\n| --- | --- |\n", 0},
		{"10 上に文字がある（合う）", "x\n| a | b |\n| --- | --- |\n", 2},
		{"10 リンクの定義のすぐ下（足りない）", "[r]: https://example.com\n| a |\n| --- | --- |\n", 0},
		{"10 足りない区切りの後ろの、合う区切り", "| a |\n| --- | --- |\n| a | b |\n| --- | --- |\n", 0},
		{"10 空行の後ろの、合う区切り", "| a |\n| --- | --- |\n\n| a | b |\n| --- | --- |\n", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in+body)
			if n := strings.Count(got, "<th>"); n != tt.cells || (tt.cells > 0) != strings.Contains(got, "<table>") {
				t.Errorf("見出しのセルが %d 個, want %d\n入力 %q\n出力 %q", n, tt.cells, tt.in, got)
			}
		})
	}
}

// TestRender_TableColumnsText は、表にしなかった段落が、書いた文字のまま残ることを検証する（UT-201 のケース 11。根拠: MD-024,
// MD-072 / IMP-111。BUG-202）。
func TestRender_TableColumnsText(t *testing.T) {
	const bad = "| **a** |\n| --- | --- |\n| 1 | 2 |\n"
	const text = "| <strong>a</strong> |\n| --- | --- |\n| 1 | 2 |"
	for _, tt := range []struct{ name, in, want string }{
		{"11 段落になる（公開）", bad, "<p>" + text + "</p>\n"},
		{"11 すぐ次のタグだけの行は、段落の続き", bad + "<br>\n", "<p>" + text + "\n<br></p>\n"},
		{"11 項目の中", "- | **a** |\n  | --- | --- |\n  | 1 | 2 |\n", "<ul>\n<li>" + text + "</li>\n</ul>\n"},
		{"11 引用の中", "> | **a** |\n> | --- | --- |\n> | 1 | 2 |\n", "<blockquote>\n<p>" + text + "</p>\n</blockquote>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_TableColumnsParsers は、本文と別に組み立てる 2 つの構文解析器（TOML の本文と、数式を守らないもの）も、同じ判定を使う
// ことを検証する（UT-201 のケース 12。根拠: MD-024, MD-073 / IMP-125, IMP-146。BUG-202）。
func TestRender_TableColumnsParsers(t *testing.T) {
	const delimiter = "| --- | --- |\n"
	for _, tt := range []struct {
		name, in, mark string
		want           bool
	}{
		{"12 TOML の本文（合う）", "+++\na = \"\"\"\n| x | y |\n" + delimiter + "\"\"\"\n+++\n", "<th>x</th>", true},
		{"12 TOML の本文（足りない）", "+++\na = \"\"\"\n| x |\n" + delimiter + "\"\"\"\n+++\n", "<th>x</th>", false},
		// 表なら * はセルをまたがず、段落なら行をまたいで斜体になり、GitHub は数式にしない
		{"12 数式（合う）", "| $a*b$ | z |\n" + delimiter + "| $c*d$ | 2 |\n", attrDataMathGitHub, false},
		{"12 数式（足りない）", "| $a*b$ |\n" + delimiter + "| $c*d$ | 2 |\n", attrDataMathGitHub, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, _ := renderWithKey(t, tt.in, testRefKey)
			if got := strings.Contains(res.HTML, tt.mark); got != tt.want {
				t.Errorf("%q があるか %v, want %v\n出力 %s", tt.mark, got, tt.want, res.HTML)
			}
		})
	}
}

// TestLocate_TableColumns は、表にしなかった段落を、描画も書き換えの位置も表に数えないことを検証する（UT-218 のケース 23。
// 根拠: FR-142 / IMP-120, IMP-121。BUG-202）。数え方が分かれると、後ろの表の別のセルを書き換える。
func TestLocate_TableColumns(t *testing.T) {
	src := "| a |\n| --- | --- |\n| 1 | 2 |\n\n| b | c |\n| --- | --- |\n| 3 | 4 |\n"
	locs := locate(t, src)
	if len(locs.Tables) != 1 || len(locs.Tables[0].Cells) != 2 {
		t.Fatalf("Tables が want と違う（表 1 つ、2 行）: %+v", locs.Tables)
	}
	cell := locs.Tables[0].Cells[1][1].Content
	if got := src[cell.Start:cell.Stop]; got != "4" {
		t.Errorf("本文の 2 つ目のセルが %q, want %q", got, "4")
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, ":cell:"); n != 4 {
		t.Errorf("セルの目印が %d 個, want 4\n出力: %s", n, res.HTML)
	}
}
