package renderer

import (
	"strings"
	"testing"
)

// UT-238: 文字で出すタグ（tagfilter の 9 種。IMP-111）と、絵文字のショートコード。根拠: MD-051 / IMP-147（4.292.0。BUG-217）。
//
// GitHub は変換した後の HTML の文字を見る。文字にしたタグは、もう要素ではないので、前後の文字と 1 つに続く。

// TestRender_Shortcodes_FilteredTags は、文字で出すタグの前後で、続いた文字を分けないことを検証する（UT-238 のケース 15〜17）。
func TestRender_Shortcodes_FilteredTags(t *testing.T) {
	p := func(s string) string { return "<p>" + s + "</p>" }
	type example struct{ name, in, want string }
	var examples []example

	// ケース 15: タグのすぐ後ろは、前の文字が `>` なので替えない。9 種とも、GitHub のファイルの表示で確かめた
	for _, name := range []string{"iframe", "noembed", "noframes", "plaintext", "script", "style", "textarea", "title", "xmp"} {
		examples = append(examples, example{"15 " + name, "a <" + name + ">:tada:</" + name + ">", p("a &lt;" + name + "&gt;:tada:&lt;/" + name + "&gt;")})
	}
	examples = append(examples, []example{
		{"15 大文字と属性", `a <IFRAME width="1">:tada:`, p(`a &lt;IFRAME width=&#34;1&#34;&gt;:tada:`)},
		{"15 閉じのタグの後ろ", "a <title>x</title>:tada: b :tada:", p("a &lt;title&gt;x&lt;/title&gt;:tada: b :tada:")},
		{"15 太字とセルの中", "**<title>:tada:**\n\n|x|\n|-|\n|<title>:tada:|", p("<strong>&lt;title&gt;:tada:</strong>") +
			"\n<table>\n<thead>\n<tr>\n<th>x</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>&lt;title&gt;:tada:</td>\n</tr>\n</tbody>\n</table>"},

		// ケース 16: 最初の `:名前:` が替わるなら、後ろはすべて替わる（MD-051 の決まりのまま）
		{"16 タグの中の半角空白の後ろ", "a <title> :tada:</title>:tada:", p("a &lt;title&gt; 🎉&lt;/title&gt;🎉")},
		{"16 タグより前", ":tada: <title>:tada:</title> 祝:tada:", p("🎉 &lt;title&gt;🎉&lt;/title&gt; 祝🎉")},
		{"16 タグより前の文字の後ろ", "祝:tada: <title> :tada:</title>", p("祝:tada: &lt;title&gt; :tada:&lt;/title&gt;")},
		{"16 次の行", "a <title>\n:tada: </title> :tada:", p("a &lt;title&gt;\n:tada: &lt;/title&gt; :tada:")},
		{"16 属性の中が最初（未確認）", `a <iframe title=":tada:"> :tada:`, p(`a &lt;iframe title=&#34;:tada:&#34;&gt; :tada:`)},
		{"16 属性の中は替えない（未確認）", `a <iframe title="x :tada:">:tada:`, p(`a &lt;iframe title=&#34;x :tada:&#34;&gt;🎉`)},

		// ケース 17: ほかのタグ・要素・コードの決まりは変わらない
		{"17 ほかのタグ", "祝<b>:tada:</b><title>x<b>:tada:</b>:tada:", p("祝<b>🎉</b>&lt;title&gt;x<b>🎉</b>🎉")},
		{"17 コードの中", "<code>a <title> :tada:</code> <title> :tada:", p("<code>a &lt;title&gt; :tada:</code> &lt;title&gt; 🎉")},
		{"17 似た名前", "a <titles>:tada:</titles>", p("a 🎉")},
		{"17 HTML のブロック", "<div>a <title>:tada:</title></div>\n\n<div><title> :tada:</title></div>",
			"<div>a &lt;title&gt;:tada:&lt;/title&gt;</div>\n<div>&lt;title&gt; 🎉&lt;/title&gt;</div>"},
	}...)
	for _, tt := range examples {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := emojiHTML(t, tt.in+"\n"), tt.want+"\n"; got != want {
				t.Errorf("HTML = %q\nwant %q", got, want)
			}
		})
	}
}

// TestVisible_Shortcodes_FilteredTags は、修飾が使う見える文字が画面の文字と同じになることと、見出しの文字を検証する（UT-238 の
// ケース 18）。
func TestVisible_Shortcodes_FilteredTags(t *testing.T) {
	for in, want := range map[string]string{
		"a <title>:tada:</title> b":         "a <title>:tada:</title> b",
		"a <title> :tada:</title>:tada: b":  "a <title> 🎉</title>🎉 b",
		`a <iframe title="x :tada:">:tada:`: `a <iframe title="x :tada:">🎉`,
	} {
		res, err := New().Render([]byte(in), Options{RefKey: "0123456789abcdef", TextRefs: true})
		if err != nil {
			t.Fatal(err)
		}
		if got, page := string(visible(t, in, textN(0)).Visible), strings.TrimSpace(pageText(t, res.HTML)); got != want || page != want {
			t.Errorf("%q: 見える文字 = %q, 画面の文字 = %q, want %q", in, got, page, want)
		}
	}

	res, err := New().Render([]byte("# a <title>:tada:</title>\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Headings[0].Text; !strings.Contains(got, ":tada:") { // タグの文字は、見出しの文字に入らない（IMP-117）
		t.Errorf("見出しの文字 = %q, want :tada: のまま", got)
	}
}
