package renderer

import (
	"strings"
	"testing"
)

// TestRender_RawCloseTagLine は、段落の外に `</style>`・`</pre>`・`</script>` だけを書いた行が、次の空行までを生 HTML として出すことを
// 検証する（UT-209 のケース 138〜140。根拠: MD-072 / IMP-111。BUG-196）。
//
// **ケース 138・139 と、140 は対で書く**——前だけなら「この 3 つの閉じタグなら、段落の途中でも切る」実装が通る。GitHub で確かめた形は、
// 名前の後ろに「公開」（公開ファイル）と書いた。ほかは、cmark-gfm を手元で動かした結果と同じ形。
func TestRender_RawCloseTagLine(t *testing.T) {
	const code = "<div class=\"code-block\"><pre><code><span class=\"line\"><span class=\"cl\">a\n</span></span></code></pre></div>\n"
	for _, tt := range []struct{ name, in, want string }{
		// ケース 138: 段落に包まず、次の空行までは生 HTML。Markdown の記号は文字のまま
		{"138 </style>", "</style>\n**b**\n\n**c**\n", "&lt;/style&gt;\n**b**\n<p><strong>c</strong></p>\n"},
		{"138 </script>", "</script>\n**b**\n", "&lt;/script&gt;\n**b**\n"},
		{"138 </pre>", "</pre>\n**b**\n", "</pre>\n**b**\n"},
		{"138 大文字と、名前の後ろの空白", "</STYLE >\n**b**\n", "&lt;/STYLE &gt;\n**b**\n"},
		{"138 3 つまでの字下げと、行の終わりの空白", "   </style>  \n- b\n", "   &lt;/style&gt;  \n- b\n"},
		{"138 空行の後ろ（公開）", "a\n\n</style>\n\n**b**\n", "<p>a</p>\n&lt;/style&gt;\n<p><strong>b</strong></p>\n"},
		{"138 字下げのコードのすぐ次（公開。pandas の表の前）", "    a\n</style>\n<table>\n<tr><td>b</td></tr>\n</table>\n", code + "&lt;/style&gt;\n<table>\n<tr><td>b</td></tr>\n</table>\n"},
		{"138 <style> から始まるブロックのすぐ次（公開）", "<style>\n> a\n> </style>\n</style>\n**b**\n", "&lt;style&gt;\n&gt; a\n&gt; &lt;/style&gt;\n&lt;/style&gt;\n**b**\n"},
		{"138 見出しのすぐ次", "# a\n</style>\n- b\n", "<h1 id=\"user-content-a\">a</h1>\n&lt;/style&gt;\n- b\n"},

		// ケース 139: 入れ物の中と、入れ物・表のすぐ次（ケース 118・134 と同じ所で切る）
		{"139 引用の中", "> </style>\n> **b**\n", "<blockquote>\n&lt;/style&gt;\n**b**\n</blockquote>\n"},
		{"139 項目の中", "- </style>\n  **b**\n", "<ul>\n<li>\n&lt;/style&gt;\n**b**\n</li>\n</ul>\n"},
		{"139 引用のすぐ次", "> a\n</style>\n", "<blockquote>\n<p>a</p>\n</blockquote>\n&lt;/style&gt;\n"},
		{"139 項目のすぐ次", "- a\n</style>\n**b**\n", "<ul>\n<li>a</li>\n</ul>\n&lt;/style&gt;\n**b**\n"},
		{"139 表のすぐ次", "| a | b |\n| --- | --- |\n</style>\n**c**\n", wantHeadOnly + "&lt;/style&gt;\n**c**\n"},

		// ケース 140: 段落の途中と、閉じタグだけでない行は、今までどおり
		{"140 段落の途中の </script>（公開）", "a\n</script>\n**b**\n", "<p>a\n&lt;/script&gt;\n<strong>b</strong></p>\n"},
		{"140 段落の途中の </style>", "a\n</style>\n**b**\n", "<p>a\n&lt;/style&gt;\n<strong>b</strong></p>\n"},
		{"140 項目の中の段落の途中", "- a\n  </style>\n", "<ul>\n<li>a\n&lt;/style&gt;</li>\n</ul>\n"},
		{"140 後ろの文字", "</style> **b**\n", "<p>&lt;/style&gt; <strong>b</strong></p>\n"},
		{"140 2 つのタグ", "</style></style>\n**b**\n", "<p>&lt;/style&gt;&lt;/style&gt;\n<strong>b</strong></p>\n"},
		{"140 タグにならない形", "</style x>\n**b**\n", "<p>&lt;/style x&gt;\n<strong>b</strong></p>\n"},
		{"140 4 つの字下げ", "    </style>\n", strings.Replace(code, "a\n", "&lt;/style&gt;\n", 1)},
		{"140 <style> から始まるブロックの終わり", "<style>\n**a**\n</style>\n**b**\n", "&lt;style&gt;\n**a**\n&lt;/style&gt;\n<p><strong>b</strong></p>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestLocate_RawCloseTagLine は、生 HTML になった行のタスクを、描画も書き換えの位置も数えないことを検証する
// （UT-218 のケース 22。根拠: FR-142 / IMP-120, IMP-121。BUG-196）。
func TestLocate_RawCloseTagLine(t *testing.T) {
	src := "</style>\n- [ ] a\n\n- [ ] b\n"
	locs := locate(t, src)
	if len(locs.Tasks) != 1 {
		t.Fatalf("Tasks が %d 個, want 1: %+v", len(locs.Tasks), locs.Tasks)
	}
	if got := src[locs.Tasks[0].Start-3:]; !strings.HasPrefix(got, "- [ ] b") {
		t.Errorf("Tasks[0] が指すのは %q の中, want 項目 b", got)
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, ":task:"); n != 1 {
		t.Errorf("タスクの目印が %d 個, want 1\n出力: %s", n, res.HTML)
	}
}
