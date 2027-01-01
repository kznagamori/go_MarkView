package renderer

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// githubTeX は、出力の中の数式（文の中のものとブロック）ごとに、GitHub が数式に渡す TeX（data-tex-github）を返す。目印の無いもの
// （書いたとおりに渡すもの）は空文字。
func githubTeX(t *testing.T, out string) []string {
	t.Helper()
	var got []string
	form := regexp.MustCompile(`<(?:span class="math-inline"|div class="math-block")(?: data-display="\w+")?(?: data-fence="1")?(?: data-tex-github="` +
		mathKey + `:([^"]*)")?(?: data-math-github="[^"]*")?(?: data-line="[^"]*")?>`)
	for _, m := range form.FindAllStringSubmatch(out, -1) {
		got = append(got, html.UnescapeString(m[1]))
	}
	if n := strings.Count(out, `class="math-`); n != len(got) {
		t.Fatalf("数式が %d 個あるのに、読めた形は %d 個\n出力: %s", n, len(got), out)
	}
	return got
}

// texHTML は、source を鍵 key で変換した HTML を返す。
func texHTML(t *testing.T, source, key string) string {
	t.Helper()
	res, err := New().Render([]byte(source), Options{RefKey: key})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	return res.HTML
}

// TestRender_MathGitHubTeX は、GitHub が書いたとおりには渡さない数式にだけ、GitHub が渡す TeX の目印を付けることを検証する
// （UT-205 ケース 50〜56。根拠: MD-060, MD-003 / IMP-146, IMP-120。BUG-152）。
//
// ケース 50〜53 の形は、どれも GitHub の公開ファイルで、そのとおりに出ていた形である（短くしたものを含む）。
func TestRender_MathGitHubTeX(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string // 数式ごとの GitHub の TeX。空なら書いたとおり
	}{
		// ケース 50: \ と記号の並びから \ が落ちる
		{"50 波かっこ", `集合 $\{x_i\}$ は`, []string{`{x_i}`}},
		{"50 空白の命令", `$V=\mathrm{Fin}\,m\;n\!p$`, []string{`V=\mathrm{Fin},m;n!p`}},
		{"50 百分率・下線・番号・縦棒", `$100\%$ と $n\_h$ と $\#S$ と $\|x\|$`, []string{`100%`, `n_h`, `#S`, `|x|`}},
		{"50 行の途中の 2 つの \\", `$a \\ b$`, []string{`a \ b`}},
		{"50 2 つ重ねて書いたもの", `$\\{x\\}$`, []string{`\{x\}`}},
		{"50 $$ を文の中に", `式は $$\{a\}$$ です`, []string{`{a}`}},
		{"50 自分の行だけの $$", "文\n$$\\{a\\}$$\n続き", []string{`{a}`}},
		{"50 行をまたぐもの", "$\\{a,\nb\\}$", []string{"{a,\nb}"}},
		{"50 ブロック", `$$J=\sum \gamma^t\,r_t$$`, []string{`J=\sum \gamma^t,r_t`}},
		{"50 引用の中のブロック", "> $$\n> \\{a\\}\n> b\n> $$", []string{"{a}\nb"}},
		{"50 リストの中のブロック", `- $$\{a\}$$`, []string{`{a}`}},
		{"50 2 つ並べたブロック", "$$\\{a\\}$$\n$$b$$\n$$c\\,d$$", []string{`{a}`, "", `c,d`}},

		// ケース 51: 独立した行の数式では、行の終わりに残った \ が 1 つ増える（書いた \ が 2 つなら、2 つのまま）
		{"51 行の終わりの 2 つ", "$$\n\\begin{aligned}\na &= b \\\\\nc &= d\n\\end{aligned}\n$$", []string{""}},
		{"51 2 つと、ほかの記号", "$$\n\\begin{aligned}\na &= \\{b\\} \\\\\nc &= d\n\\end{aligned}\n$$",
			[]string{"\\begin{aligned}\na &= {b} \\\\\nc &= d\n\\end{aligned}"}},
		{"51 行の途中の 2 つ", "$$\n\\begin{array}{c}\na \\\\ \\hline\nb\n\\end{array}\n$$", []string{"\\begin{array}{c}\na \\ \\hline\nb\n\\end{array}"}},
		{"51 1 つ", "$$\nX,\\\nY\n$$", []string{"X,\nY"}},
		{"51 3 つ", "$$\nX\\\\\\\nY\n$$", []string{"X\\\\\nY"}},
		{"51 4 つ", "$$\nX\\\\\\\\\nY\n$$", []string{"X\\\\\\\nY"}},
		{"51 後ろに空白", "$$\nX \\\\ \nY\n$$", []string{""}},
		{"51 最後の行", "$$\nX \\\\\nY \\\\\n$$", []string{"X \\\\\nY"}},
		{"51 2 つ並べたブロック", "$$\nX \\\\\nY\\,Z\n$$\n$$b$$", []string{"X \\\\\nY,Z", ""}},

		{"51 math のブロック", "```math\nX \\\\\nY \\{Z\\} \\\\\n```", []string{"X \\\\\\\nY \\{Z\\} \\\\"}},
		{"51 文の中は増やさない（未確認）", "$a \\\\\nb\\,c$", []string{"a \\\nb,c"}},

		// ケース 52: 独立した行の数式で、* の組は _ に、~~ の組は無しになる（_ の組は _ のまま）
		{"52 * の組", `$$e^*=argmax_{e} g_e(x), y=g_{e^*}(x)E_{e^*}(x)$$`, []string{`e^_=argmax_{e} g_e(x), y=g_{e^_}(x)E_{e^*}(x)`}},
		{"52 _ の付いた * の組", `$$J(\phi^*_{t+1}) - J(\phi^*_t)$$`, []string{`J(\phi^__{t+1}) - J(\phi^__t)`}},
		{"52 ~~ の組", `$$x,~~\text{subject to}~~\mathbf{0}$$`, []string{`x,\text{subject to}\mathbf{0}`}},
		{"52 _ の組", `$$\text{S}_{F} + \Sigma_{F}$$`, []string{""}},
		{"52 2 つ並べたものの中の組", "$$P^*(a) - Q^*(b)$$\n$$c$$", []string{`P^_(a) - Q^_(b)`, ""}},

		{"52 太字の組は書いたとおり（未確認）", `$$\{a\} **b** c$$`, []string{`{a} **b** c`}},

		// ケース 53: 文字参照は既定の表示でも解くので、それだけなら目印は無い（BUG-163）。表の中では \| が | になる
		{"53 文字参照", `$x &lt; y$ と $$a &amp; b$$`, []string{"", ""}},
		{"53 ブロックの文字参照", `$$x &gt; y$$`, []string{""}},
		{"53 文字参照と記号の前の \\", "$\\{x\\} &lt; y$\n\n$$\\{x\\} &gt; y$$", []string{`{x} < y`, `{x} > y`}},
		{"53 表のセル", "| 量 |\n| --- |\n| $P(A\\|B)$ |", []string{`P(A|B)`}},

		// ケース 54: 目印を付けない
		{"54 命令と添え字だけ", "$\\alpha_1 + \\frac{a}{b}$\n\n$$\\int_0^1 x \\ dx$$", []string{"", ""}},
		{"54 空白だけが違う", "> $$\n> a\n>    b  \n> c\n> $$", []string{""}},
		{"54 math のブロック", "```math\n\\{a\\} \\\\\n```", []string{""}},
		{"54 バッククォート", "$`\\{a\\}\\,b`$", []string{""}},
		{"54 文字のまま出すもの", `関数$\{x\}$は`, []string{""}},
		{"54 途中がタグ・リンク・コードで切れるブロック", "$$a <b>\\{x\\}</b>$$\n\n$$[a](b) \\{x\\}$$\n\n$$a `b` \\{x\\}$$", []string{"", "", ""}},

		// ケース 55: Front Matter を除いた後の位置で読む
		{"55 Front Matter の後ろ", "---\na: 1\n---\n\n$$\\{x\\}$$\n\n$\\{y\\}$", []string{`{x}`, `{y}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := texHTML(t, tt.in+"\n", mathKey)
			if got := githubTeX(t, out); !slices.Equal(got, tt.want) {
				t.Errorf("GitHub の TeX = %q、期待は %q\n出力: %s", got, tt.want, out)
			}
		})
	}

	// ケース 56: 目印を付けても、既定の表示の TeX は変わらない。鍵の無い変換と、生 HTML で偽装したものには目印が無い
	t.Run("56 中身は書いたとおり", func(t *testing.T) {
		out := texHTML(t, "$\\{x\\}\\,y$\n\n$$\\{z\\}$$\n", mathKey)
		for _, want := range []string{`>\{x\}\,y</span>`, `>\{z\}</div>`} {
			if !strings.Contains(out, want) {
				t.Errorf("出力に %q が無い\n出力: %s", want, out)
			}
		}
	})
	t.Run("56 鍵が無い", func(t *testing.T) {
		if out := texHTML(t, "$\\{x\\}$\n\n$$\\{z\\}$$\n", ""); strings.Contains(out, "data-tex-github") {
			t.Errorf("鍵が無いのに目印がある\n出力: %s", out)
		}
	})
	t.Run("56 生 HTML", func(t *testing.T) {
		in := `<p data-tex-github="0123456789abcdef:x">a</p><span data-tex-github="x">b</span>` + "\n"
		if out := texHTML(t, in, mathKey); strings.Contains(out, "data-tex-github") {
			t.Errorf("目印の属性が残った\n出力: %s", out)
		}
	})
}

// TestRender_MathGitHubTeX_Linear は、目印を付ける時間が、数式の数に比例することを検証する（UT-205 ケース 57。根拠: NFR-010 /
// IMP-146。BUG-152）。数式ごとに文書や段落の全体を見直す書き方では、go test の時間の上限を超える。
func TestRender_MathGitHubTeX_Linear(t *testing.T) {
	n := longCount(40_000)
	for name, in := range map[string]string{
		"ブロックを並べる":       strings.Repeat("$$\\{a\\}$$\n\n", n),
		"1 つの段落に並べる":     strings.Repeat("$$\\{a\\}$$\n", n),
		"文の中に並べる":        strings.Repeat("$\\{a\\}$ ", n),
		"1 つのブロックに行を並べる": "$$\n" + strings.Repeat("a\\,b \\\\\n", n) + "c\n$$",
	} {
		t.Run("57 "+name, func(t *testing.T) {
			want := n
			if strings.HasPrefix(in, "$$\n") {
				want = 1
			}
			if got := strings.Count(texHTML(t, in+"\n", mathKey), "data-tex-github"); got != want {
				t.Errorf("目印の数 = %d、期待は %d", got, want)
			}
		})
	}
}
