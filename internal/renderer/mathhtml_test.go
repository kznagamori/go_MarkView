package renderer

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestRender_MathInHTML は、HTML のブロックの中に書いた数式を、Markdown の文と同じ決まりで数式にし、GitHub が文字のまま出すものに
// 目印を付けることを検証する（UT-205 ケース 58〜63。根拠: MD-060, MD-003 / IMP-148, IMP-120。4.214.0。BUG-153）。
//
// 「未確認」と書いたもの以外は、GitHub の公開ファイルで、そのとおりに出ていた形である（短くしたものを含む）。
func TestRender_MathInHTML(t *testing.T) {
	const (
		own  = "default" // 既定の表示でだけ、独立した行に描く
		both = "block"   // GitHub も独立した行に描く
	)
	m := func(tex string) drawnMath { return drawnMath{tex: tex} }
	asText := func(tex, github string) drawnMath { return drawnMath{tex: tex, github: github} }
	tests := []struct {
		name string
		in   string
		want []drawnMath // 無ければ、すべて文字のまま
		text string      // 出力に、このまま残っているべき文字
	}{
		// ケース 58: GitHub も数式にする要素の中
		{"58 セル", "<table><tr><th>$a$</th><td>値 $b$ と $c$</td></tr></table>", []drawnMath{m("a"), m("b"), m("c")}, "<td>値 <span"},
		{"58 段落", "<p align=\"center\">\n  $E = mc^2$\n</p>", []drawnMath{m("E = mc^2")}, "\n</p>"},
		{"58 リスト", "<ul><li>$a$</li><li>x ($b$)</li></ul>", []drawnMath{m("a"), m("b")}, "</span>)</li>"},
		{"58 折りたたみ", "<details><summary>式 $a$</summary>\n中 $b$\n<div>$c$</div></details>", []drawnMath{m("a"), m("b"), m("c")}, "<summary>式 <span"},
		{"58 見出し", "<h2>$a$</h2>", []drawnMath{m("a")}, ""},
		{"58 中の要素", "<p><strong>x $a$</strong><span>$b$</span><sub>$c$</sub><u>$d$</u></p>", []drawnMath{m("a"), m("b"), m("c"), m("d")}, "<sub><span"},
		{"58 外の要素が別のブロック", "<details>\n\n<div>$a$</div>\n\n</details>", []drawnMath{m("a")}, "<div><span"},
		{"58 Markdown のリストと引用の中", "- <div>$a$</div>\n\n> <p>$b$</p>", []drawnMath{m("a"), m("b")}, "<div><span"},
		{"58 後ろの行", "<p>\n$a$\n$b$\n</p>", []drawnMath{m("a"), m("b")}, ""},

		// ケース 59: 中身は、書いたとおり（Markdown として読まれない）。文字参照だけを解く
		{"59 記号", `<p>$\{x_1\}\,\_a*b*$ と $c_1$</p>`, []drawnMath{m(`\{x_1\}\,\_a*b*`), m("c_1")}, ""},
		{"59 文字参照", "<p>$a &lt; b$ と $c &amp; d$ と $e < f$</p>", []drawnMath{m("a < b"), m("c & d"), m("e < f")}, ""},
		{"59 バッククォート（未確認）", "<p>式 $`a_1`$ と $`b`$th</p>", []drawnMath{m("a_1"), m("b")}, "</span>th"},
		{"59 行をまたぐ（未確認）", "<p>式 $a\n  +b$ です</p>", []drawnMath{m("a\n+b")}, "</span> です"},

		// ケース 60: GitHub が文字のまま出すもの。既定の表示は数式で描く
		{"60 div", "<div>式 $a$ と</div>", []drawnMath{asText("a", "$a$")}, "式 <span"},
		{"60 一番外側", "<div></div>\n式 $a$ と", []drawnMath{asText("a", "$a$")}, "</div>\n式 <span"},
		{"60 引用", "<blockquote>$a$</blockquote>", []drawnMath{asText("a", "$a$")}, ""},
		{"60 定義のリスト", "<dl><dt>$a$</dt><dd>$b$</dd></dl>", []drawnMath{asText("a", "$a$"), asText("b", "$b$")}, ""},
		{"60 GitHub が落とすタグ", "<center>$a$</center>\n<figure><figcaption>$b$</figcaption></figure>", []drawnMath{asText("a", "$a$"), asText("b", "$b$")}, ""},
		{"60 段落を閉じるタグ", "<p><center>$a$</center></p>", []drawnMath{asText("a", "$a$")}, ""},
		{"60 斜体・太字・リンク", `<p><em>$a$</em><b>$b$</b><a href="https://example.com">$c$</a><i>$d$</i></p>`,
			[]drawnMath{asText("a", "$a$"), asText("b", "$b$"), asText("c", "$c$"), m("d")}, ""},
		{"60 GitHub が落とすリンク", `<ul><li><a href="javascript:void(0)">$a$</a> <a>$b$</a></li></ul>`, []drawnMath{m("a"), m("b")}, ""},
		{"60 前の文字", "<p>関数$f(x)$は、$a$（$b$）($c$)\t$d$</p>",
			[]drawnMath{asText("f(x)", "$f(x)$"), asText("a", "$a$"), asText("b", "$b$"), m("c"), m("d")}, "関数<span"},
		{"60 閉じの前後が同じ記号", "<p>式 $f(x)$)</p>", []drawnMath{asText("f(x)", "$f(x)$")}, ""},
		{"60 begin", `<p>式 $\begin{cases}a\end{cases}$ と</p>`, []drawnMath{asText(`\begin{cases}a\end{cases}`, `$\begin{cases}a\end{cases}$`)}, ""},
		{"60 文字参照は解く", "<div>$a &lt; b$</div>", []drawnMath{asText("a < b", "$a < b$")}, ""},
		{"60 中に $ がある $$…$$（未確認）", `<p>式 $$\text{($5)}$$ と</p>`, []drawnMath{asText(`\text{($5)}`, `$$\text{($5)}$$`)}, ""},
		{"60 行をまたぐ（未確認）", "<div>式 $a\n+b$ です</div>", []drawnMath{asText("a\n+b", "$a +b$")}, ""},

		// ケース 61: どちらの表示でも、数式にしないもの
		{"61 金額と変数", "<p>$100 と $200、$_GET,$_POST、$5-$10 など</p><p>$ 5$</p>", nil, "$100 と $200、$_GET,$_POST、$5-$10 など</p><p>$ 5$"},
		{"61 エスケープ", `<p>\$5\$ と \$x$</p>`, nil, `\$5\$ と \$x$`},
		{"61 文字参照で書いた $", "<p>&#36;x&#36; と &dollar;y&dollar; と</p>", nil, "$x$ と $y$ と"},
		{"61 コード", "<p><code>$a$</code> と <samp>x</samp></p>\n<pre>$b$ $c$</pre>", nil, "<code>$a$</code>"},
		{"61 属性と注釈", "<p title=\"$a$ $b$\">x<!-- $c$ --></p>", nil, `title="$a$ $b$"`},
		{"61 文字で出すタグ", "<div><script>\nf($a$, $b$); var s = '<b>$c$</b>';\n</script></div>", nil, "f($a$, $b$)"},
		{"61 スタイル", "<style>\n$a$ $b$\n</style>", nil, "$a$ $b$"},
		{"61 タグをまたぐ", "<p>$a <b>b</b> c$ $</p>", nil, "$a <b>b</b> c$ $"},
		{"61 閉じられない $ の次の行", "<p>$a\n$b$ と</p>", []drawnMath{m("b")}, "<p>$a\n<span"},
		{"61 Markdown の文", "<div>$a$</div>\n\n\\$b$ と", []drawnMath{asText("a", "$a$")}, ">$b$ と"},
		{"61 ブロックをまたぐ", "<div>$a</div>\n\n<div>b$ $</div>", nil, "<div>$a</div>"},

		// ケース 62: $$…$$
		{"62 段落の全体", "<p>$$a$$</p>", []drawnMath{{"a", both, ""}}, "<p><span"},
		{"62 段落の全体で、$$ だけの行", "<p align=\"center\">\n  $$\n  a\n  +b\n  $$  \n</p>", []drawnMath{{"a\n+b", both, ""}}, ""},
		{"62 段落の全体で、begin", `<p>$$ \begin{matrix}a\end{matrix} $$</p>`, []drawnMath{{`\begin{matrix}a\end{matrix}`, both, ""}}, ""},
		{"62 段落に 2 つ（未確認）", "<p>$$a$$ $$b$$</p>", []drawnMath{{"a", both, ""}, {"b", both, ""}}, ""},
		{"62 折りたたみの中の段落", "<details><p>$$a$$</p><p>$$\\begin{matrix}b\\end{matrix}$$</p></details>",
			[]drawnMath{{"a", own, ""}, {`\begin{matrix}b\end{matrix}`, own, `$$\begin{matrix}b\end{matrix}$$`}}, ""},
		{"62 セル", "<table><tr><td>$$a$$</td><td>$$b$$ $$c$$</td></tr></table>", []drawnMath{m("a"), m("b"), m("c")}, ""},
		{"62 見出しと題（未確認）", "<h2>$$a$$</h2><details><summary>$$b$$</summary></details>", []drawnMath{m("a"), m("b")}, ""},
		{"62 段落の全体を span で包んだもの", "<p><span class=\"math display\">$$a$$</span></p>", []drawnMath{{"a", both, ""}}, "<p><span><span"},
		{"62 段落の全体を太字の要素で包んだもの（未確認）", "<p><b>$$a$$</b></p>", []drawnMath{{"a", own, "$$a$$"}}, "<b><span"},
		{"62 リストの全体を span で包んだもの", "<ul><li><span>$$a$$</span></li></ul>", []drawnMath{{"a", own, ""}}, ""},
		{"62 段落の一部を包んだもの", "<p>式 <span>$$a$$</span></p><p><span>$$b$$</span> です</p>", []drawnMath{m("a"), m("b")}, ""},
		{"62 前後が別の要素", "<div><p>x</p><span>$$a$$</span><ul><li>y</li></ul></div>", []drawnMath{{"a", own, "$$a$$"}}, ""},
		{"62 自分の行だけ", "<details>\n式:\n$$a$$\n比: $b$\n</details>", []drawnMath{{"a", own, ""}, m("b")}, "式:\n<span"},
		{"62 自分の行だけで、開きの後ろが空白", "<details>\n式:\n$$ a $$\n</details>", []drawnMath{{"a", own, "$$ a $$"}}, ""},
		{"62 文の途中の太字の要素（未確認）", "<p>式 <b>$$a$$</b></p>", []drawnMath{asText("a", "$$a$$")}, ""},
		{"62 改行のタグではさむ（未確認）", "<p>x<br>$$a$$<br/>y</p>", []drawnMath{{"a", own, ""}}, "<br><span"},
		{"62 リストの全体", "<ul><li>$$a$$</li></ul>", []drawnMath{{"a", own, ""}}, ""},
		{"62 div の全体", "<div>\n$$\na\n$$\n</div>", []drawnMath{{"a", own, "$$ a $$"}}, ""},
		{"62 文の途中", "<p>式 $$a$$ と<b>x</b>$$b$$</p>", []drawnMath{m("a"), m("b")}, "式 <span"},
		{"62 文の途中で、開きの後ろが空白", "<p>kill $$ a $$ b</p>", nil, "kill $$ a $$ b"},
		{"62 要素のすぐ後ろで、開きの後ろが空白", "<p><b>x</b>$$ a $$</p>", nil, "$$ a $$"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, got := drawnMaths(t, tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("数式が違う\n got: %q\nwant: %q\n出力: %s", got, tt.want, out)
			}
			if !strings.Contains(out, tt.text) {
				t.Errorf("%q が出力に無い\n出力: %s", tt.text, out)
			}
			if strings.Contains(out, "mv-html-") {
				t.Errorf("印が残っている\n出力: %s", out)
			}
		})
	}
}

// TestRender_MathInHTMLGitHubTeX は、GitHub が HTML の段落の数式の、行の終わりの `\\` を `\\\` にして渡すことを検証する（UT-205
// ケース 63。根拠: MD-060 / IMP-148。BUG-153）。ほかは書いたとおりに渡すので、目印を付けない。
func TestRender_MathInHTMLGitHubTeX(t *testing.T) {
	for _, tt := range []struct {
		name, in string
		want     []string
	}{
		{"段落の全体", "<p>\n$$\na \\\\\nb\n$$\n</p>", []string{"a \\\\\\\nb"}},
		{"行の途中と、ほかの記号", `<p>$$\{a\} \\ b\,c$$</p>`, []string{""}},
		{"文の中", `<p>式 $\{a\}$ と</p>`, []string{""}},
		{"セル", "<table><tr><td>$$a \\\\\nb$$</td></tr></table>", []string{""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := githubTeX(t, texHTML(t, tt.in, mathKey)); !slices.Equal(got, tt.want) {
				t.Errorf("GitHub の TeX = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRender_MathInHTMLAround は、数式の前後の処理との組み合わせを検証する（UT-205 ケース 64・65。根拠: MD-021, FR-040, NFR-030 /
// IMP-117, IMP-138, IMP-147, IMP-148。BUG-153）。
func TestRender_MathInHTMLAround(t *testing.T) {
	// ケース 64: 見出しの文字とアンカーは、Markdown の見出しと同じ
	res, err := New().Render([]byte("<h2>式 $a_1$ の話</h2>\n\n## 式 $a_1$ の話\n"), Options{RefKey: mathKey})
	if err != nil {
		t.Fatal(err)
	}
	want := []Heading{{Level: 2, Text: "式 a_1 の話", ID: DocumentIDPrefix + "式-a_1-の話"}, {Level: 2, Text: "式 a_1 の話", ID: DocumentIDPrefix + "式-a_1-の話-1"}}
	if !slices.Equal(res.Headings, want) {
		t.Errorf("見出し = %+v, want %+v", res.Headings, want)
	}

	// ケース 65: 数式の中は、リンクにも絵文字にもしない。外は替える
	out, got := drawnMaths(t, "<p>$a:b:c$ と $\\href{https://example.com/a}{x}$ と :tada: https://example.com/b</p>")
	if w := []drawnMath{{tex: "a:b:c"}, {tex: `\href{https://example.com/a}{x}`}}; !slices.Equal(got, w) {
		t.Errorf("数式 = %q, want %q", got, w)
	}
	if !strings.Contains(out, "🎉") || strings.Count(out, "<a ") != 1 {
		t.Errorf("外の絵文字とリンクが替わっていない\n出力: %s", out)
	}

	// 生 HTML で書いた数式の器の中は、書いたとおりに残す。目印は偽装できない
	out = texHTML(t, `<p><span class="math-inline">$a$ $b$</span></p>`, mathKey)
	if !strings.Contains(out, `<span class="math-inline">$a$ $b$</span>`) {
		t.Errorf("書き手の器の中を、もう一度数式にした\n出力: %s", out)
	}

	// 鍵の無い変換には、目印を付けない
	if out := texHTML(t, "<div>$a$</div>\n<p>$$a \\\\\nb$$</p>", ""); strings.Contains(out, "-github") || strings.Count(out, "math-inline") != 2 {
		t.Errorf("鍵が無いのに目印がある\n出力: %s", out)
	}
}

// TestRender_MathInHTMLLinear は、長い文と深い入れ子で、時間が 2 乗に伸びないことを検証する（UT-205 ケース 66。根拠: NFR-010 /
// IMP-148。BUG-153）。
func TestRender_MathInHTMLLinear(t *testing.T) {
	n := longCount(40000)
	for _, tt := range []struct {
		name, in string
		want     int // 数式の数。-1 は問わない
	}{
		{"1 行に並べた数式", "<p>" + strings.Repeat("$a$ ", n) + "</p>", n},
		{"行に並べた数式", "<p>" + strings.Repeat("$$a$$\n", n) + "</p>", n},
		{"セル", "<table>" + strings.Repeat("<tr><td>$a$</td></tr>\n", n) + "</table>", n},
		{"閉じられない $", "<p>" + strings.Repeat("$a ", n) + "</p>", 0},
		{"閉じられない $$", "<p>" + strings.Repeat("$$ a ", n) + "</p>", -1},
		{"エスケープした $", "<p>" + strings.Repeat(`\$`, n) + "</p>", 0},
		{"ブロックに分けたもの", strings.Repeat("<div>$a$</div>\n\n", n), n},
		{"閉じ忘れた b", "<p>" + strings.Repeat("<b>$a$ ", 400) + "</p>", 400},
		{"深い入れ子", strings.Repeat("<div>", 2000) + "$a$", -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			res, err := New().Render([]byte(tt.in), Options{RefKey: mathKey})
			if err != nil {
				t.Fatal(err)
			}
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった", d)
			}
			if got := strings.Count(res.HTML, "math-inline"); tt.want >= 0 && got != tt.want {
				t.Errorf("数式 = %d 個, want %d", got, tt.want)
			}
		})
	}
}
