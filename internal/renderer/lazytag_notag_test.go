package renderer

import (
	"strings"
	"testing"
)

// TestRender_NotCloseTagLine は、`/>` で終えた閉じのタグ（`</br/>`）と、斜線の後ろに空白のある閉じのタグ（`</ br>`）だけの行が、生 HTML の
// ブロックを始めず、文字として出ることを検証する（UT-209 のケース 158・159。根拠: MD-072 / IMP-111。BUG-215）。
//
// どちらも、CommonMark の閉じのタグの形（`</`・名前・空白・`>`）に合わない。期待値は cmark-gfm を手元で動かした結果と同じ形で、GitHub の
// ファイルの表示では確かめていない（公開ファイルに例が無い）。
func TestRender_NotCloseTagLine(t *testing.T) {
	const b = "<strong>b</strong>"
	for _, tt := range []struct{ name, in, want string }{
		// ケース 158: 段落の文字になり、次の行の Markdown も効く
		{"158 </br/>", "</br/>\n**b**\n", "<p>&lt;/br/&gt;\n" + b + "</p>\n"},
		{"158 </ br>", "</ br>\n**b**\n", "<p>&lt;/ br&gt;\n" + b + "</p>\n"},
		{"158 </a/>", "</a/>\n**b**\n", "<p>&lt;/a/&gt;\n" + b + "</p>\n"},
		{"158 </textarea/>", "</textarea/>\n**b**\n", "<p>&lt;/textarea/&gt;\n" + b + "</p>\n"},
		{"158 斜線の後ろの空白は、div でも", "</ div>\n**b**\n", "<p>&lt;/ div&gt;\n" + b + "</p>\n"},
		{"158 大文字・3 つの字下げ・名前の後ろの空白", "   </BR />\n**b**\n", "<p>&lt;/BR /&gt;\n" + b + "</p>\n"},
		{"158 見出しのすぐ次", "# a\n</br/>\n**b**\n", "<h1 id=\"user-content-a\">a</h1>\n<p>&lt;/br/&gt;\n" + b + "</p>\n"},

		// ケース 159: 段落・入れ物・表のすぐ次では、切らずに続きになる
		{"159 段落のすぐ次の </ div>", "a\n</ div>\n**b**\n", "<p>a\n&lt;/ div&gt;\n" + b + "</p>\n"},
		{"159 引用の中", "> </br/>\n> **b**\n", "<blockquote>\n<p>&lt;/br/&gt;\n" + b + "</p>\n</blockquote>\n"},
		{"159 項目の中", "- </br/>\n  **b**\n", "<ul>\n<li>&lt;/br/&gt;\n" + b + "</li>\n</ul>\n"},
		{"159 項目のすぐ次", "- a\n</br/>\n**b**\n", "<ul>\n<li>a\n&lt;/br/&gt;\n" + b + "</li>\n</ul>\n"},
		{"159 引用のすぐ次", "> a\n</ br>\n**b**\n", "<blockquote>\n<p>a\n&lt;/ br&gt;\n" + b + "</p>\n</blockquote>\n"},
		{"159 表のすぐ次は、表の行", "| a | b |\n| --- | --- |\n</br/>\n", rowOf("&lt;/br/&gt;", "")},
		{"159 表のすぐ次の </ br>", "| a | b |\n| --- | --- |\n</ br>\n", rowOf("&lt;/ br&gt;", "")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_StillTagLine は、正しい形のタグと、名前の並びで始まるブロック（`</div/>`）は、今までどおり次の空行までの生 HTML に
// なることを検証する（UT-209 のケース 160。根拠: MD-072 / IMP-111。BUG-215）。**上と対で書く**——上だけなら「閉じのタグの行は、
// いつも段落にする」実装が通る。
func TestRender_StillTagLine(t *testing.T) {
	const after = "**b**\n"
	for _, tt := range []struct{ name, in, want string }{
		{"160 </br>", "</br>\n" + after, "</br>\n" + after},
		{"160 </br >", "</br >\n" + after, "</br>\n" + after},
		{"160 <br/>", "<br/>\n" + after, "<br/>\n" + after},
		{"160 </a>", "</a>\n" + after, "</a>\n" + after},
		{"160 </div/> は、6 つ目の形", "</div/>\n" + after, "</div>\n" + after},
		{"160 </div/> は、段落を切る", "a\n</div/>\n" + after, "<p>a</p>\n</div>\n" + after},
		{"160 </p />", "</p />\n" + after, "</p>\n" + after},
		{"160 </style>（BUG-196）", "</style>\n" + after, "&lt;/style&gt;\n" + after},
		{"160 <pre/>（BUG-204）", "<pre/>\n" + after, "<pre/>\n" + after},
		{"160 生 HTML の中の行", "<div>\n</br/>\n" + after + "</div>\n", "<div>\n</br>\n" + after + "</div>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestLocate_NotCloseTagLine は、文字になったタグの行のすぐ次のタスクを、描画も書き換えの位置も数えることを検証する
// （UT-218 のケース 29。根拠: FR-141 / IMP-120, IMP-121。BUG-215）。
func TestLocate_NotCloseTagLine(t *testing.T) {
	src := "</br/>\n- [ ] a\n\n</br>\n- [ ] b\n"
	locs := locate(t, src)
	if len(locs.Tasks) != 1 {
		t.Fatalf("Tasks が %d 個, want 1: %+v", len(locs.Tasks), locs.Tasks)
	}
	if got := src[locs.Tasks[0].Start-3:]; !strings.HasPrefix(got, "- [ ] a") {
		t.Errorf("Tasks[0] が指すのは %q の中, want 項目 a", got)
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, ":task:"); n != 1 {
		t.Errorf("タスクの目印が %d 個, want 1\n出力: %s", n, res.HTML)
	}
}
