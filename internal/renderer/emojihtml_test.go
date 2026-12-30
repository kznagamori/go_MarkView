package renderer

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// UT-237: HTML の中に書いた絵文字のショートコード。根拠: MD-051, MD-021, FR-040 / IMP-147（4.207.0。BUG-146）。
//
// 替えるかどうかの期待値は、GitHub の公開ファイル（216 件、2,199 か所の続いた文字）で確かめた決まりのもの。**「1 つの続いた文字の
// 中で、最初の `:名前:` の前が、無い・空白だけ・半角空白のどれか」なら中のすべてを替え、そうでなければ 1 つも替えない。**

// TestRender_ShortcodesInHTML は、替える所と替えない所を検証する（UT-237 のケース 1〜4・7）。
func TestRender_ShortcodesInHTML(t *testing.T) {
	const nbsp = "\u00a0"
	for _, tt := range []struct{ name, in, want string }{
		// ケース 1: 替える要素
		{"1 セル", "<table><tr><td>:tada:</td></tr></table>", "<table><tr><td>🎉</td></tr></table>"},
		{"1 段落と題", "<details><summary>:tada: S</summary><p align=\"center\">:tada:</p></details>",
			"<details><summary>🎉 S</summary><p align=\"center\">🎉</p></details>"},
		{"1 中の要素", "<div><b>:tada:</b><kbd>:tada:</kbd><samp>:tada:</samp><a href=\"https://example.com\">:tada:</a></div>",
			"<div><b>🎉</b><kbd>🎉</kbd><samp>🎉</samp><a href=\"https://example.com\">🎉</a></div>"},

		// ケース 15: <tt> の中は、<code> と同じく替えない（4.279.0。BUG-205。公開ファイルで確かめた）
		{"15 tt", "<div><tt>:tada:</tt> :tada: <tt><b>:tada:</b></tt></div>", "<div><tt>:tada:</tt> 🎉 <tt><b>:tada:</b></tt></div>"},
		{"1 大きく出す絵文字", "<div>:warning: a</div>", "<div>" + lg(warn) + " a</div>"},

		// ケース 2: 最初の :名前: の前
		{"2 半角空白の後ろ", "<div>a :tada: b</div>", "<div>a 🎉 b</div>"},
		{"2 頭の空白の後ろ", "<div>\n:tada: a<br>\n:tada: b<br>\t:tada: c</div>", "<div>\n🎉 a<br>\n🎉 b<br>\t🎉 c</div>"},
		{"2 英字の後ろ", "<div>a:tada: b</div>", "<div>a:tada: b</div>"},
		{"2 括弧の後ろ", "<div>(:tada:)</div>", "<div>(:tada:)</div>"},
		{"2 日本語の後ろ", "<div>祝:tada:</div>", "<div>祝:tada:</div>"},
		{"2 絵文字の後ろ", "<div>🚀:tada:</div>", "<div>🚀:tada:</div>"},
		{"2 改行の後ろ", "<div>a\n:tada: b</div>", "<div>a\n:tada: b</div>"},
		{"2 タブの後ろ", "<div>a\t:tada: b</div>", "<div>a\t:tada: b</div>"},
		{"2 改行しない空白の後ろ", "<div>&nbsp;:tada: b</div>", "<div>" + nbsp + ":tada: b</div>"},

		// ケース 3: 1 つの続いた文字の中の 2 つ目から後ろは、最初のものに従う
		{"3 最初が替わる", "<div>:tada: a:tada: (:tada:)</div>", "<div>🎉 a🎉 (🎉)</div>"},
		{"3 最初が替わらない", "<div>a:tada: b :tada:</div>", "<div>a:tada: b :tada:</div>"},
		{"3 最初が知らない名前", "<div>:foo: a:tada:</div><div>a:foo: :tada:</div>", "<div>:foo: a🎉</div><div>a:foo: :tada:</div>"},
		{"3 時刻", "<div>10:30:45 :tada:</div>", "<div>10:30:45 :tada:</div>"},
		{"3 名前にならないもの", "<div>a: b :tada:</div><div>a:日本: b :tada:</div>", "<div>a: b 🎉</div><div>a:日本: b 🎉</div>"},
		{"3 要素で分かれる", "<div>a:tada:<b> :tada:</b> :tada:</div>", "<div>a:tada:<b> 🎉</b> 🎉</div>"},
		{"3 続けて書く", "<div>:tada::rocket: :foo:tada: :tada:rocket:</div>", "<div>🎉🚀 :foo🎉 🎉rocket:</div>"},
		{"3 文字参照で書いたコロン", "<div>&#58;tada&#58; a</div>", "<div>🎉 a</div>"},
		{"3 文字参照", "<div>a &amp; b :tada: &lt;x&gt; &amp;amp;</div>", "<div>a &amp; b 🎉 &lt;x&gt; &amp;amp;</div>"},

		// ケース 4: 替えないもの
		{"4 知らない名前", "<div>:foo: :octocat: :Tada:</div>", "<div>:foo: :octocat: :Tada:</div>"},
		{"4 コード", "<div><code>:tada:</code> :tada:</div>", "<div><code>:tada:</code> 🎉</div>"},
		{"4 pre", "<pre>\n:tada:\n</pre>\n<p>:tada:</p>", "<pre>\n:tada:\n</pre>\n<p>🎉</p>"},
		{"4 属性の値", `<p title=":tada:">:tada:</p>`, `<p title=":tada:">🎉</p>`},
		{"4 注釈", "<div>a<!-- :tada: --></div>", "<div>a</div>"},
		{"4 文字で出すタグ", "<div><title>:tada:</title></div>", "<div>&lt;title&gt;:tada:&lt;/title&gt;</div>"},

		// ケース 7: 裸の URL の中は替えない。その後ろは、別の続いた文字になる
		{"7 裸の URL", "<div>:tada: https://example.com/a:tada:b :tada:</div>",
			`<div>🎉 <a href="https://example.com/a:tada:b">https://example.com/a:tada:b</a> 🎉</div>`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := emojiHTML(t, tt.in+"\n"), tt.want+"\n"; got != want {
				t.Errorf("HTML = %q\nwant %q", got, want)
			}
		})
	}
}

// TestRender_ShortcodesInHTML_Markdown は、同じ文書の Markdown の文字にも同じ決まりが当たること（詳しくは UT-238。4.208.0。
// BUG-147）と、Front Matter の値を替えないことを検証する（UT-237 のケース 5）。
func TestRender_ShortcodesInHTML_Markdown(t *testing.T) {
	in := "<div>:tada:</div>\n\n\\:tada: と a:tada: と `:tada:`\n\na:tada:\n\n<b>:tada:</b> a\n"
	want := "<div>🎉</div>\n<p>🎉 と a🎉 と <code>:tada:</code></p>\n<p>a:tada:</p>\n<p><b>🎉</b> a</p>\n"
	if got := emojiHTML(t, in); got != want {
		t.Errorf("HTML = %q\nwant %q", got, want)
	}

	const key = "0123456789abcdef"
	res, err := New().Render([]byte("---\na: ':tada:'\n---\n<div>:tada:</div>\n"), Options{RefKey: key})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "<td>:tada:</td>") || !strings.Contains(res.HTML, "<div>🎉</div>") {
		t.Errorf("Front Matter の値か HTML の文字が違う: %q", res.HTML)
	}
}

// TestRender_ShortcodesInHTML_Headings は、生 HTML の見出しの、画面の文字・アウトラインの文字・アンカーを検証する
// （UT-237 のケース 6）。アンカーは、替えた絵文字ではなく名前で作る（MD-021）。
func TestRender_ShortcodesInHTML_Headings(t *testing.T) {
	in := "<h1 align=\"center\">:tada: Foo</h1>\n\n## :+1: Bar\n\n<h2>:+1: Baz :foo:</h2>\n\n<h3>a:tada: b</h3>\n\n<h4>:tada: <code>:tada:</code></h4>\n"
	res, err := New().Render([]byte(in), Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Heading{
		{1, "🎉 Foo", "user-content-tada-foo"}, {2, "👍 Bar", "user-content-1-bar"}, {2, "👍 Baz :foo:", "user-content-1-baz-foo"},
		{3, "a:tada: b", "user-content-atada-b"}, {4, "🎉 :tada:", "user-content-tada-tada"},
	}
	if !reflect.DeepEqual(res.Headings, want) {
		t.Errorf("Headings = %+v\nwant %+v", res.Headings, want)
	}
	wantHTML := "<h1 id=\"user-content-tada-foo\" align=\"center\">🎉 Foo</h1>\n<h2 id=\"user-content-1-bar\">👍 Bar</h2>\n" +
		"<h2 id=\"user-content-1-baz-foo\">👍 Baz :foo:</h2>\n<h3 id=\"user-content-atada-b\">a:tada: b</h3>\n" +
		"<h4 id=\"user-content-tada-tada\">🎉 <code>:tada:</code></h4>\n"
	if res.HTML != wantHTML {
		t.Errorf("HTML = %q\nwant %q", res.HTML, wantHTML)
	}
}

// TestRender_ShortcodesInHTML_PreLang は、置き換えた <pre lang>（IMP-115）の中を替えないことを検証する（UT-237 のケース 8）。
// 図のブロックは原文を属性にも持ち、数式は器の文字が KaTeX の読む原文になる。
func TestRender_ShortcodesInHTML_PreLang(t *testing.T) {
	for _, lang := range []string{"go", "math", "mermaid", "text"} {
		in := "<div>\n<pre lang=\"" + lang + "\">\nx :tada: y\n</pre>\n<p>:tada:</p>\n</div>\n"
		got := emojiHTML(t, in)
		if strings.Count(got, "🎉") != 1 || !strings.Contains(got, "<p>🎉</p>") || !strings.Contains(got, "tada") {
			t.Errorf("%s: HTML = %q", lang, got)
		}
	}
}

// TestRender_ShortcodesInHTML_NoMarks は、変換の途中で入れる印が、出力のどこにも残らないことを検証する（UT-237 のケース 9）。
// 閉じていない引用符や注釈は、後ろのブロックを属性の値や注釈として飲み込む。
func TestRender_ShortcodesInHTML_NoMarks(t *testing.T) {
	for _, in := range []string{
		"<p title='a\n:tada:\n\n<div>:tada:</div>\n\nb' >c</p>",
		"<div><!-- :tada:\n\nb\n\n<div>:tada:</div>\n\n<h1>:tada: A</h1>\n\n--> c</div>",
		"<h1>:tada: A</h1>\n\n<p title='a\n\n<h2>:tada: B</h2>\n\n' >c</p>",
		"<div><pre lang=\"go\">\n\n<div>:tada:</div>\n\n</pre></div>",
		"<h1>:tada: A",
		"<div :tada:",
	} {
		a, b := emojiHTML(t, in), emojiHTML(t, in)
		if a != b || strings.Contains(a, "wbr") || strings.Contains(a, "mark") {
			t.Errorf("印が残った: %q\n-> %q\n-> %q", in, a, b)
		}
	}
}

// TestRender_ShortcodesInHTML_Long は、長い入力でも時間内に終わることを検証する（UT-237 のケース 10）。
func TestRender_ShortcodesInHTML_Long(t *testing.T) {
	for name, unit := range map[string]string{"ショートコード": ":tada: ", "名前の途中": ":a", "コロン": "::", "知らない名前": ":foo:", "要素": "<b>:tada:</b>"} {
		t.Run(name, func(t *testing.T) {
			in := "<div>" + strings.Repeat(unit, longCount(512*1024/len(unit))) + ":tada:</div>\n"
			if _, err := renderWithin(t, in, Options{}, renderLimit()); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestRender_HTMLText_OpenCode は、HTML のブロックの中の文字が code・pre の中かを、タグの数ではなく、ブラウザが閉じる所で決めることを
// 検証する（UT-237 のケース 11〜13。根拠: MD-051 / MD-060 / IMP-147 / IMP-148。4.240.0。BUG-170）。`$` は GitHub では未確認。
func TestRender_HTMLText_OpenCode(t *testing.T) {
	tests := []struct {
		name, in string
		emoji    int
		maths    []string
	}{
		// ケース 11: 閉じ忘れても、外の要素の終わりで閉じるもの
		{"セルの中の pre", "<table>\n<tr><td><pre>:tada: $x$</td><td>:tada: $a$</td></tr>\n</table>\n\n<p>:tada: $b$</p>", 2, []string{"a", "b"}},
		{"セルの中の code（未確認）", "<table>\n<tr><td><code>:tada: $x$</td><td>:tada: $a$</td></tr>\n</table>\n\n<p>:tada: $b$</p>", 2, []string{"a", "b"}},
		{"閉じが字下げのコードになったもの", "<table>\n<tr>\n<td>\n<pre>\nx\n\n    </pre>\n\n</td>\n</tr>\n</table>\n* :tada: $a$", 1, []string{"a"}},
		{"項目の中の pre（未確認）", "<ul>\n<li><pre>:tada: $x$</li>\n<li>:tada: $a$</li>\n</ul>", 1, []string{"a"}},
		{"Markdown のセルの中（未確認）", "|x|\n|-|\n|<code> y|\n\n<p>:tada: $a$</p>", 1, []string{"a"}},

		// ケース 12: 閉じ忘れて、続くもの（未確認）
		{"div と段落の中の code", "<div><code>a</div>\n\n<p>:tada: $x$</p>\n\n<table><tr><td>:tada: $y$</td></tr></table>", 0, nil},
		{"Markdown の段落の中の code", "文 <code> と\n\n<p>:tada: $x$</p>", 0, nil},
		{"外の code を閉じられない、セルの中の閉じ", "<div><code><table><tr><td></code>:tada: $x$</td></tr></table></code></div>\n\n<p>:tada: $a$</p>", 1, []string{"a"}},

		// ケース 13: 見出し（未確認）と、閉じたもの
		{"code を閉じ忘れた後ろの見出し", "<div><code>a</div>\n\n<h3>:tada: $a$</h3>\n\n<p>:tada: $x$</p>", 1, []string{"a"}},
		{"見出しの中の code", "<h3><code>:tada: $x$</code> $a$ と</h3>\n\n<p>:tada:</p>", 1, []string{"a"}},
		{"閉じたもの", "<p><code>:tada: $x$</code><b>:tada:</b> $a$</p>\n<pre>:tada: $y$</pre>\n<p>:tada:</p>", 2, []string{"a"}},

		// ケース 16: tt の中は、絵文字だけ替えず、数式は数式にする。閉じ忘れは code と同じく続く（続くものは未確認。4.279.0。BUG-205）
		{"tt の中", "<p><tt>:tada: $a$</tt> :tada: $b$</p>", 1, []string{"a", "b"}},
		{"閉じ忘れた tt の後ろ", "<div><tt>x</div>\n\n<p>:tada: $a$</p>\n\n<h3>:tada:</h3>", 1, []string{"a"}},
		{"セルの中で閉じ忘れた tt", "<table>\n<tr><td><tt>:tada:</td><td>:tada: $a$</td></tr>\n</table>", 1, []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{RefKey: mathKey})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(res.HTML, "🎉"); got != tt.emoji {
				t.Errorf("絵文字 = %d 個, want %d\nHTML = %q", got, tt.emoji, res.HTML)
			}
			if got := mathTeX(res.HTML); !slices.Equal(got, tt.maths) {
				t.Errorf("数式 = %q, want %q\nHTML = %q", got, tt.maths, res.HTML)
			}
		})
	}
}

// TestRender_HTMLText_TooDeep は、入れ子が深すぎて木にできない文書では、絵文字はタグの数で決めて替え、数式は文字のまま出すことを
// 検証する（UT-237 のケース 14。根拠: IMP-147 / IMP-148）。
func TestRender_HTMLText_TooDeep(t *testing.T) {
	got := emojiHTML(t, strings.Repeat("<div>", 600)+"<code>:tada:</code><tt>:tada:</tt><p>:tada: $x$</p>"+strings.Repeat("</div>", 600))
	if !strings.Contains(got, "<code>:tada:</code><tt>:tada:</tt><p>🎉 $x$</p>") {
		t.Errorf("HTML の中ほど = %q", got[len(got)/2-80:len(got)/2+80])
	}
}
