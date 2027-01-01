package renderer

import "testing"

// TestRender_SectionTag は、`<section>` をタグごと残すことを検証する（UT-209 のケース 141〜143。根拠: MD-072, MD-071 / IMP-116。BUG-197）。
//
// **ケース 141 と 142 は対で書く**——前だけなら「落とさない要素を広げた」実装が通る。GitHub で確かめた形は、名前の後ろに「公開」
// （公開ファイル）と書いた。
func TestRender_SectionTag(t *testing.T) {
	const img = `<img src="https://example.com/a.png">`
	for _, tt := range []struct{ name, in, want string }{
		// ケース 141: 要素と、id・align が残る。ほかの属性は、div と同じ決まりで落ちる
		{"141 空行で区切った中身（公開）", "<section>\n\n**a**\n\n</section>\n", "<section>\n<p><strong>a</strong></p>\n</section>\n"},
		{"141 id（公開）", "<section id=\"s1\">\n\na\n\n</section>\n", "<section id=\"user-content-s1\">\n<p>a</p>\n</section>\n"},
		{"141 align（公開）", "<section align=\"center\">\n\na\n\n</section>\n", "<section align=\"center\">\n<p>a</p>\n</section>\n"},
		{"141 大文字", "<SECTION>\na\n</SECTION>\n", "<section>\na\n</section>\n"},
		{"141 class・style・data-・イベント", "<section class=\"code-block\" style=\"color: red\" data-markdown onclick=\"x()\">\na\n</section>\n", "<section>\na\n</section>\n"},
		{"141 項目の中", "- a\n  <section>b</section>\n", "<ul>\n<li>a\n<section>b</section>\n</li>\n</ul>\n"},

		// ケース 142: GitHub も落とすタグは、今までどおりタグだけを落とす
		{"142 header（公開）", "<header>\na\n</header>\n", "\na\n\n"},
		{"142 footer（公開）", "<footer>\na\n</footer>\n", "\na\n\n"},
		{"142 nav（公開）", "<nav>\na\n</nav>\n", "\na\n\n"},
		{"142 article（公開）", "<article>\na\n</article>\n", "\na\n\n"},
		{"142 aside（公開）", "<aside>\na\n</aside>\n", "\na\n\n"},
		{"142 main（公開）", "<main>\na\n</main>\n", "\na\n\n"},
		{"142 center（公開）", "<center>\na\n</center>\n", "\na\n\n"},

		// ケース 143: section の中の画像は、一番外側に無いので段落で包まない。閉じた後ろの画像は包む
		{"143 中の画像（公開）", "<section>\n" + img + "\n</section>\n", "<section>\n" + img + "\n</section>\n"},
		{"143 後ろの画像", "<section>\na\n</section>\n\n" + img + "\n", "<section>\na\n</section>\n<p>" + img + "</p>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}
