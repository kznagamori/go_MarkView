package renderer

import (
	"strings"
	"testing"
)

// TestRender_TagLineAfterContainer は、リストの項目か引用のすぐ次の行に、字下げも `>` も無しでタグだけを書いた行が、そこで
// リストや引用を閉じて、次の空行までを生 HTML として出すことを検証する（UT-209 のケース 118〜121。根拠: MD-072 / IMP-111。BUG-177）。
//
// **ケース 118・119 と、120・121 は対で書く**——前だけなら「タグだけの行なら、どこでも段落を切る」実装が通る。GitHub で確かめた形は、
// 名前の後ろに「公開」（公開ファイル）と書いた。ほかは、cmark-gfm の同じ条件で読まれると見立てたもの。
func TestRender_TagLineAfterContainer(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		// ケース 118: リストの項目と引用の外に出る
		{"118 リストの次の <br>（公開）", "- a\n<br>\n", "<ul>\n<li>a</li>\n</ul>\n<br>\n"},
		{"118 番号のリストの次の <br/>（公開）", "1. a\n<br/>\n", "<ol>\n<li>a</li>\n</ol>\n<br/>\n"},
		{"118 引用の次の <br>（公開）", "> a\n<br>\n", "<blockquote>\n<p>a</p>\n</blockquote>\n<br>\n"},
		{"118 閉じの形の </br>（公開）", "- a\n</br>\n", "<ul>\n<li>a</li>\n</ul>\n</br>\n"},
		{"118 画像（公開。1 枚ずつの段落になる）", "- a\n<img src=\"https://example.com/x.png\">\n", "<ul>\n<li>a</li>\n</ul>\n<p><img src=\"https://example.com/x.png\"></p>\n"},
		{"118 消えるタグ（公開）", "- a\n</grid>\n", "<ul>\n<li>a</li>\n</ul>\n\n"},
		{"118 項目の 2 行目の段落の次", "- a\n\n  b\n<br>\n", "<ul>\n<li>\n<p>a</p>\n<p>b</p>\n</li>\n</ul>\n<br>\n"},
		{"118 3 つまでの字下げと、行の終わりの空白", "> a\n   <br>  \n", "<blockquote>\n<p>a</p>\n</blockquote>\n   <br>  \n"},
		{"118 内側の項目だけを閉じる", "- a\n  - b\n  <br>\n", "<ul>\n<li>a\n<ul>\n<li>b</li>\n</ul>\n<br>\n</li>\n</ul>\n"},
		{"118 引用の中のリストだけを閉じる", "> - a\n> <br>\n", "<blockquote>\n<ul>\n<li>a</li>\n</ul>\n<br>\n</blockquote>\n"},
		{"118 リストの中の引用だけを閉じる", "- > a\n  <br>\n", "<ul>\n<li>\n<blockquote>\n<p>a</p>\n</blockquote>\n<br>\n</li>\n</ul>\n"},

		// ケース 119: 次の空行までは生 HTML。Markdown の記号は文字のまま
		{"119 続く行（公開）", "> a\n<br>\n**b** <b>c</b>\n> d\n\n**e**\n", "<blockquote>\n<p>a</p>\n</blockquote>\n<br>\n**b** <b>c</b>\n&gt; d\n<p><strong>e</strong></p>\n"},
		{"119 続く項目も文字のまま", "- a\n<br>\n- b\n\n- c\n", "<ul>\n<li>a</li>\n</ul>\n<br>\n- b\n<ul>\n<li>c</li>\n</ul>\n"},
		{"119 外に出た後の、次のタグの行", "- a\n<br>\n<br>\n", "<ul>\n<li>a</li>\n</ul>\n<br>\n<br>\n"},

		// ケース 120: 入れ物に届いている行は、段落の続き
		{"120 項目の字下げのある <br>（公開）", "- a\n  <br>\n", "<ul>\n<li>a\n<br></li>\n</ul>\n"},
		{"120 引用の記号のある <br>（公開）", "> a\n> <br>\n", "<blockquote>\n<p>a\n<br></p>\n</blockquote>\n"},
		{"120 入れ物の無い段落の次の <br>", "a\n<br>\n", "<p>a\n<br></p>\n"},

		// ケース 121: タグだけでない行と、4 つ以上の字下げは、項目と引用の続き
		{"121 タグの後ろの文字", "- a\n<br> b\n", "<ul>\n<li>a\n<br> b</li>\n</ul>\n"},
		{"121 タグの前の文字", "> a\nb<br>\n", "<blockquote>\n<p>a\nb<br></p>\n</blockquote>\n"},
		{"121 2 つのタグ", "- a\n<br><br>\n", "<ul>\n<li>a\n<br><br></li>\n</ul>\n"},
		{"121 文字を囲むタグ", "- a\n<b>b</b>\n", "<ul>\n<li>a\n<b>b</b></li>\n</ul>\n"},
		{"121 4 つの字下げ", "> a\n    <br>\n", "<blockquote>\n<p>a\n<br></p>\n</blockquote>\n"},
		{"121 タグでない文字", "- a\nb\n", "<ul>\n<li>a\nb</li>\n</ul>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_TagLineAfterContainer_Body は、TOML の Front Matter の本文の部分（`GitHub view`）も、同じ決まりで読むことを検証する
// （UT-209 のケース 122。根拠: MD-073 / IMP-111, IMP-125。BUG-177）。
func TestRender_TagLineAfterContainer_Body(t *testing.T) {
	res, _ := renderWithKey(t, "+++\n# a = 1\n- b\n<br>\n+++\n\nx\n", testRefKey)
	bodies := domByClass(parseDOM(t, res.HTML), "div", "front-matter-body")
	if len(bodies) != 1 {
		t.Fatalf("div.front-matter-body が %d 個, want 1", len(bodies))
	}
	if got := domRender(bodies[0]); !strings.Contains(got, "</ul>\n<br") {
		t.Errorf("<br> がリストの外に無い\n出力: %s", got)
	}
}

// TestLocate_TagLineAfterContainer は、生 HTML になった行のタスクを、描画も書き換えの位置も数えないことを検証する
// （UT-218 のケース 20。根拠: FR-142 / IMP-120, IMP-121。BUG-177）。
func TestLocate_TagLineAfterContainer(t *testing.T) {
	src := "- [ ] a\n<br>\n- [ ] b\n\n- [ ] c\n"
	locs := locate(t, src)
	if len(locs.Tasks) != 2 {
		t.Fatalf("Tasks が %d 個, want 2: %+v", len(locs.Tasks), locs.Tasks)
	}
	if got := src[locs.Tasks[1].Start-3:]; !strings.HasPrefix(got, "- [ ] c") {
		t.Errorf("Tasks[1] が指すのは %q の中, want 項目 c", got)
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, ":task:"); n != 2 {
		t.Errorf("タスクの目印が %d 個, want 2\n出力: %s", n, res.HTML)
	}
}
