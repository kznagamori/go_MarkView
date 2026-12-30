package renderer

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// UT-238: Markdown の文字の絵文字のショートコード。根拠: MD-051, MD-021, FR-040, FR-146 / IMP-147（4.208.0。BUG-147）。
//
// 決まりは HTML の中と同じ（UT-237）。GitHub は変換した後の HTML の文字を見るので、Markdown の記号・エスケープ・文字参照は、
// 決める前に解けている。

// TestRender_Shortcodes は、替える所と替えない所を検証する（UT-238 のケース 1〜7）。
func TestRender_Shortcodes(t *testing.T) {
	p := func(s string) string { return "<p>" + s + "</p>" }
	for _, tt := range []struct{ name, in, want string }{
		// ケース 1: 前が何も無いか、半角空白
		{"1 段落の頭と半角空白の後ろ", ":tada: a :tada:", p("🎉 a 🎉")},
		{"1 インラインの要素の中", "祝 **:tada:**[:tada:](https://example.com)~~:tada:~~", p(`祝 <strong>🎉</strong><a href="https://example.com">🎉</a><del>🎉</del>`)},
		{"1 表のセル", "| :tada: | a :tada: |\n| --- | --- |", "<table>\n<thead>\n<tr>\n<th>🎉</th>\n<th>a 🎉</th>\n</tr>\n</thead>\n</table>"},
		{"1 引用の印", "> [!NOTE]\n> :tada: a", "<div class=\"markdown-alert markdown-alert-note\">\n<p class=\"markdown-alert-title\">Note</p>\n<p>🎉 a</p>\n</div>"},

		// ケース 2: それ以外の文字の後ろ。直す前は、どれも絵文字にしていた
		{"2 日本語の後ろ", "祝:tada:", p("祝:tada:")},
		{"2 中国語の後ろ", "安装:inbox_tray: x", p("安装:inbox_tray: x")},
		{"2 括弧の後ろ", "（:tada:）", p("（:tada:）")},
		{"2 絵文字の後ろ", "🚀:tada:", p("🚀:tada:")},
		{"2 行の頭", "a\n:tada: b", p("a\n:tada: b")},
		{"2 2 つ目の前が半角空白でも", "a:tada: b :tada:", p("a:tada: b :tada:")},
		{"2 時刻", "10:30:45 :tada:", p("10:30:45 :tada:")},

		// ケース 3: 最初が替わるなら、後ろは前を見ない
		{"3 日本語の後ろ", ":tada: 祝:tada:（:tada:）", p("🎉 祝🎉（🎉）")},
		{"3 次の行の頭", ":tada: a\n:tada: b", p("🎉 a\n🎉 b")},
		{"3 知らない名前が最初", ":foo: 祝:tada:", p(":foo: 祝🎉")},

		// ケース 4: 要素で区切った所から、数え直す
		{"4 強調", "**祝**:tada: *a*:tada:", p("<strong>祝</strong>🎉 <em>a</em>🎉")},
		{"4 コードとリンク", "`a`:tada:[b](https://example.com):tada:", p(`<code>a</code>🎉<a href="https://example.com">b</a>🎉`)},
		{"4 生 HTML のタグと注釈", "祝<b>:tada:</b>祝<!-- x -->:tada:", p("祝<b>🎉</b>祝🎉")},
		{"4 強制改行", "祝  \n:tada: a", p("祝<br>\n🎉 a")},
		{"4 数式と画像", "$x$:tada:![a](https://example.com/a.png):tada:",
			p(`<span class="math-inline">x</span>🎉<img src="https://example.com/a.png" alt="a">🎉`)},

		// ケース 5: エスケープと文字参照は、解いてから見る
		{"5 名前の中のエスケープ", `:partly\_sunny: a :white\_check\_mark:`, p("⛅ a ✅")},
		{"5 コロンのエスケープ", `\:tada: x \:tada\: y`, p("🎉 x 🎉 y")},
		{"5 文字参照", "&#58;tada&#58; x &colon;tada&#x3a;", p("🎉 x 🎉")},
		{"5 前の文字は見る", `祝\:tada:`, p("祝:tada:")},

		// ケース 6: 替えない所
		{"6 インラインコード", "`:tada:` a :tada:", p("<code>:tada:</code> a 🎉")},
		{"6 生 HTML のコード", "<code>:tada:</code> :tada: <kbd>:tada:</kbd>", p("<code>:tada:</code> 🎉 <kbd>🎉</kbd>")},
		{"6 閉じていないコードは、次の段落に及ぶ（4.239.0。BUG-169）", "a <code>:tada:</b>\n\n:tada: b", p("a <code>:tada:</b>") + "\n" + p(":tada: b")},
		{"6 代替テキスト", "![:tada: x](https://example.com/a.png)", p(`<img src="https://example.com/a.png" alt=":tada: x">`)},
		{"6 知らない名前と、GitHub だけの画像", ":foo: :octocat: :Tada:", p(":foo: :octocat: :Tada:")},
		{"6 下線の対に見えるもの", "a _b_ :white_check_mark: _c_", p("a <em>b</em> ✅ <em>c</em>")},

		// ケース 7: 裸の URL の中は替えず、その後ろは別の続いた文字になる
		{"7 裸の URL", ":tada: https://example.com/a:tada:b :tada:", p(`🎉 <a href="https://example.com/a:tada:b">https://example.com/a:tada:b</a> 🎉`)},
		{"7 すぐ前", ":tada:https://example.com/", p(`🎉<a href="https://example.com/">https://example.com/</a>`)},
		{"7 GitHub の範囲の後ろ", "https://example.com/あ\n:tada:", p("<a href=\"https://example.com/\">https://example.com/</a>あ\n🎉")},
		{"7 注釈の中身がタグの名前", "x <!--code-->:tada:", p("x 🎉")},

		// ケース 14: <tt> の中は、<code> と同じく替えない。<samp> の中は替える（4.279.0。BUG-205。どちらも公開ファイルで確かめた）
		{"14 tt", "<tt>:tada:</tt> :tada: <samp>:tada:</samp>", p("<tt>:tada:</tt> 🎉 <samp>🎉</samp>")},
		{"14 tt の中の太字", "<tt>**:tada:** a</tt>", p("<tt><strong>:tada:</strong> a</tt>")},
		{"14 空行をまたぐ tt", "<div><tt>\n\n:tada: a\n\n</tt>\n</div>\n\n:tada: b", "<div><tt>\n" + p(":tada: a") + "\n</tt>\n</div>\n" + p("🎉 b")},
		{"14 閉じ忘れた tt は、次の段落に及ぶ（未確認）", "a <tt>:tada:</b>\n\n:tada: b\n\n# :tada:", p("a <tt>:tada:</b>") + "\n" + p(":tada: b") + "\n<h1 id=\"user-content-tada\">🎉</h1>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := emojiHTML(t, tt.in+"\n"), tt.want+"\n"; got != want {
				t.Errorf("HTML = %q\nwant %q", got, want)
			}
		})
	}
}

// TestRender_Shortcodes_Headings は、見出しの文字とアンカーを検証する（UT-238 のケース 8）。アンカーは、替えても替えなくても
// 名前で作るので同じになる（MD-021）。
func TestRender_Shortcodes_Headings(t *testing.T) {
	res, err := New().Render([]byte("## 祝:tada: A\n\n## :white\\_check\\_mark: B\n\n## ![:tada: x](a.png)\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []Heading{
		{2, "祝:tada: A", "user-content-祝tada-a"},
		{2, "✅ B", "user-content-white_check_mark-b"},
		{2, ":tada: x", ""},
	}
	if !reflect.DeepEqual(res.Headings, want) {
		t.Errorf("Headings = %+v\nwant %+v", res.Headings, want)
	}
}

// TestVisible_Shortcodes は、見える文字とソースの位置を検証する（UT-238 のケース 9。IMP-123）。絵文字は、エスケープを含めた
// 綴りの全体を指す部品になる。**目印の鍵の有無で区切りが変わらないこと**も見る——位置の特定（Visible）は、鍵なしで解き直す。
func TestVisible_Shortcodes(t *testing.T) {
	tb := visible(t, `x :white\_check\_mark: 祝`, textN(0))
	if got := string(tb.Visible); got != "x ✅ 祝" {
		t.Fatalf("Visible = %q", got)
	}
	if want := (Span{Start: 2, Stop: 22}); tb.Source[2] != want || !hasAtom(tb, Span{Start: 2, Stop: 3}) {
		t.Errorf("絵文字の位置 = %+v（部品 %+v）, want %+v", tb.Source[2], tb.Atoms, want)
	}
	if want := (Span{Start: 22, Stop: 23}); tb.Source[3] != want {
		t.Errorf("絵文字の後ろの位置 = %+v, want %+v", tb.Source[3], want)
	}

	for _, in := range []string{"祝:tada: a", "https://example.com/あ\n:tada:", "WWW.example.com/あ\n:tada:", "- [ ] :tada: 祝:tada:", "x\n:octocat: :tada:", "<div><code>\n\n:tada: a\n\n</code></div>"} {
		const key = "0123456789abcdef"
		res, err := New().Render([]byte(in), Options{RefKey: key, TextRefs: true})
		if err != nil {
			t.Fatal(err)
		}
		if got, page := string(visible(t, in, textN(0)).Visible), strings.TrimSpace(pageText(t, res.HTML)); got != page {
			t.Errorf("%q: 見える文字 = %q, 画面の文字 = %q", in, got, page)
		}
	}
}

// pageText は、HTML の文字だけをつないで返す（画面の文字）。
func pageText(t *testing.T, page string) string {
	t.Helper()
	var b strings.Builder
	for z := html.NewTokenizer(strings.NewReader(page)); ; {
		switch z.Next() {
		case html.ErrorToken:
			return b.String()
		case html.TextToken:
			b.WriteString(html.UnescapeString(string(z.Raw())))
		}
	}
}

// TestRender_Shortcodes_FrontMatter は、TOML の Front Matter を本文として描く部分（GitHub view）にも、同じ決まりを当てることを
// 検証する（UT-238 のケース 10。IMP-125）。
func TestRender_Shortcodes_FrontMatter(t *testing.T) {
	res, err := New().Render([]byte("+++\na = ':tada: x'\n+++\nb\n"), Options{RefKey: "0123456789abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	_, body, found := strings.Cut(res.HTML, `<div class="front-matter-body">`)
	if !found || !strings.Contains(html.UnescapeString(body), "a = ':tada: x'") {
		t.Errorf("引用符の後ろのショートコードが替わった: %q", res.HTML)
	}

	res, err = New().Render([]byte("+++\na = 'y :tada: x'\n+++\nb\n"), Options{RefKey: "0123456789abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	if _, body, _ = strings.Cut(res.HTML, `<div class="front-matter-body">`); !strings.Contains(html.UnescapeString(body), "a = 'y 🎉 x'") {
		t.Errorf("半角空白の後ろのショートコードが替わらない: %q", res.HTML)
	}
}

// TestRender_Shortcodes_Long は、長い入力でも時間内に終わることを検証する（UT-238 のケース 11）。
func TestRender_Shortcodes_Long(t *testing.T) {
	for name, unit := range map[string]string{
		"ショートコード": ":tada: ", "名前の途中": ":a", "コロン": "::", "知らない名前": ":foo:", "要素": "**:tada:** ", "エスケープ": `:partly\_sunny: `, "行": ":tada:\n",
		"文字で出すタグ": "<title> :tada:", "文字で出すタグだけ": "<title>", "文字で出すタグと文字": "a<title>:tada:",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := renderWithin(t, strings.Repeat(unit, longCount(256*1024/len(unit)))+"\n", Options{}, renderLimit()); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestRender_Shortcodes_OpenCode は、前のブロックで開いた code と pre が、空行をまたいで後ろのブロックで閉じるとき、間のショート
// コードを替えないことと、閉じのタグが無いときに、ブラウザが閉じる所まで替えないことを検証する（UT-238 のケース 12・13。BUG-168）。範囲の求め方は、数式と同じ
// ものを使う（UT-205 のケース 89〜92）。
//
// 「未確認」と書いたもののほかは、GitHub の公開ファイルで、そのとおりの文字で出ていた形である（1 個のファイルの 2 か所）。
func TestRender_Shortcodes_OpenCode(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   string
		want string // 出力に含まれるもの
		n    int    // 絵文字（🎉）の数
	}{
		// ケース 12: 開いた後、閉じるまで
		{"空行で切れたもの", "<blockquote><pre><code>\n\nvar e;\n\nemojify('I :heart: :tada:!');\n\n:tada: x\n\n</code></pre></blockquote>\n\n:tada:", "emojify(&#39;I :heart: :tada:!&#39;);</p>\n<p>:tada: x</p>", 1},
		{"閉じた後ろの文字（未確認）", "<div><pre><code>a\n\n:tada:</code></pre> :tada:\n</div>", "<p>:tada:</code></pre> 🎉", 1},
		{"code だけ・pre だけ（未確認）", "<div><code>\n\n:tada: a\n\n</code></div>\n\n:tada:\n\n<div><PRE>\n\n:tada: b\n\n</Pre></div>", "<p>:tada: b</p>", 1},
		{"リスト・引用・セル（未確認）", "<div><code>\n\n- :tada:\n\n> **:tada:**\n\n|x|\n|-|\n|:tada:|\n\n</code></div>\n\n:tada:", "<td>:tada:</td>", 1},
		{"文の中で開いたもの（未確認）", "文 <code>:tada:\n\n:tada:</code> と :tada:", "<p>:tada:</code> と 🎉</p>", 1},
		{"Front Matter の後ろ（未確認）", "---\nt: 1\n---\n<div><code>x\n\n:tada:</code></div>\n\n:tada:", "<p>:tada:</code></div></p>", 1},

		// ケース 13: 閉じのタグが無いもの（4.239.0。BUG-169。4.238.0 までは、どれも後ろを絵文字にしていた）
		{"段落と項目で閉じ忘れた code", "- 文 <code> と\n\n:tada: a\n\n|x|\n|-|\n|:tada:|", "<td>:tada:</td>", 0},
		{"HTML のブロックで閉じ忘れたもの（未確認）", "<div><pre><code>x\n\n:tada: a", "<p>:tada: a</p>", 0},
		{"見出し・項目・セルで閉じ忘れた pre", "# 文 <pre> と\n\n:tada:\n\n- 文 <pre> と\n- :tada:\n\n|x|y|\n|-|-|\n|<pre> z|:tada:|\n\n:tada:", "", 4},
		{"見出しは、外の code に関わらず絵文字", "文 <code> と\n\n### :tada: a\n\n- :tada: b\n\n:tada: c\n---", ">:tada: b</li>", 2},
		{"タグの形の文字", "`<code>` \\<code> <!-- <code> --> :tada:\n\n:tada: </code> :tada:", "", 3},
		{"同じブロックで閉じたもの", "<div><pre><code>:tada:</code></pre></div>\n\n:tada:\n\n<div><pre><code>:tada:</code></pre></div>", "", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := emojiHTML(t, tt.in+"\n")
			if n := strings.Count(got, "🎉"); n != tt.n || !strings.Contains(got, tt.want) {
				t.Errorf("絵文字 = %d 個, want %d 個（%q を含む）\nHTML = %q", n, tt.n, tt.want, got)
			}
		})
	}
}
