package renderer

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// drawnMath は、出力の中のインラインの数式 1 つ。
type drawnMath struct {
	tex     string // 数式の中身
	display string // data-display の値（独立した行に描くもの。無ければ空）
	github  string // GitHub が文字のまま出すときの、その文字（無ければ空）
}

// drawnMaths は、text を鍵 mathKey で変換し、出力とその中のインラインの数式を順に返す。
func drawnMaths(t *testing.T, text string) (string, []drawnMath) {
	t.Helper()
	res, err := New().Render([]byte(text), Options{RefKey: mathKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	var got []drawnMath
	form := regexp.MustCompile(`<span class="math-inline"(?: data-display="(\w+)")?(?: data-math-github="` + mathKey + `:([^"]+)")?>([^<]*)</span>`)
	for _, m := range form.FindAllStringSubmatch(res.HTML, -1) {
		got = append(got, drawnMath{tex: html.UnescapeString(m[3]), display: m[1], github: html.UnescapeString(m[2])})
	}
	if n := strings.Count(res.HTML, "math-inline"); n != len(got) {
		t.Fatalf("インラインの数式が %d 個あるのに、読めた形は %d 個\n出力: %s", n, len(got), res.HTML)
	}
	if want := len(got) > 0 || strings.Contains(res.HTML, "math-block"); res.NeedsKaTeX != want { // MD-061, NFR-013
		t.Errorf("NeedsKaTeX = %v, want %v\n出力: %s", res.NeedsKaTeX, want, res.HTML)
	}
	return res.HTML, got
}

// TestRender_MathDouble は、段落の途中の $$…$$ を、自分の行だけに書いたものは独立した行に、文の途中のものは文の中に描くことを
// 検証する（UT-205 ケース 38〜42。根拠: MD-060, MD-003 / IMP-113, IMP-146。BUG-145）。
//
// github が空でないものと、display が block のものは、どれも GitHub の公開ファイルで、そのとおりに出ていた形である。
func TestRender_MathDouble(t *testing.T) {
	const (
		own  = "default" // 既定の表示でだけ、独立した行に描く
		both = "block"   // GitHub も独立した行に描く
	)
	tests := []struct {
		name string
		in   string
		want []drawnMath // 無ければ、すべて文字のまま
		text string      // 出力に、このまま残っているべき文字
	}{
		// ケース 38: 文の途中。文の中に描く
		{"文の途中", "text $$a+b$$ more", []drawnMath{{"a+b", "", ""}}, "text <span"},
		{"括弧の中", "x ($$f(x)$$) y", []drawnMath{{"f(x)", "", ""}}, "</span>) y"},
		{"行の頭で、後ろに文が続く", "$$a$$ は式", []drawnMath{{"a", "", ""}}, "</span> は式"},
		{"行の終わりに句点", "文\n$$a$$.", []drawnMath{{"a", "", ""}}, "</span>."},
		{"閉じの直前が空白", "x $$a+b $$ y", []drawnMath{{"a+b", "", ""}}, "</span> y"},
		{"途中に改行", "x $$a\n+b$$ y", []drawnMath{{"a\n+b", "", ""}}, "</span> y"},
		{"中に $ がある", `x $$\text{($5)}$$ y`, []drawnMath{{`\text{($5)}`, "", `$$\text{($5)}$$`}}, "</span> y"},
		{"中にエスケープした $ がある", `x $$5\$$$ y`, []drawnMath{{`5\$`, "", "$$5$$$"}}, "</span> y"},

		// ケース 39: 自分の行だけに書いたもの。既定の表示では独立した行に描く
		{"自分の行だけ", "文\n$$a+b$$\n続き", []drawnMath{{"a+b", own, ""}}, "文\n<span"},
		{"段落の終わり", "文\n$$a+b$$", []drawnMath{{"a+b", own, ""}}, "</span></p>"},
		{"段落の頭", "$$a+b$$\nここで a は", []drawnMath{{"a+b", own, ""}}, "</span>\nここで"},
		{"2 行に分けて書いた", "文\n$$a\n+b$$\n続き", []drawnMath{{"a\n+b", own, ""}}, ""},
		{"内側に空白", "文\n$$ a+b $$\n続き", []drawnMath{{"a+b", own, "$$ a+b $$"}}, ""},
		{"$$ だけの行で囲む", "文\n$$\na\n+b\n$$\n続き", []drawnMath{{"a\n+b", own, "$$ a +b $$"}}, ""},
		{"引用の中", "> 文\n> $$\n> a\n> +b\n> $$", []drawnMath{{"a\n+b", own, "$$ a +b $$"}}, ""},
		{"リストの中", "- 文\n  $$a$$\n- $$b$$", []drawnMath{{"a", own, ""}, {"b", own, ""}}, "\"><span"},
		{"行の頭に字下げ", "文\n   $$a$$\n続き", []drawnMath{{"a", own, ""}}, "文\n<span"},
		{"行の終わりに空白", "文\n$$a$$  \n続き", []drawnMath{{"a", own, ""}}, "続き"},
		// 閉じの後ろに句読点だけがある。句読点を次の行に落とさないように文の中に描き、閉じの $$ を次の数式の開きと取り違えない
		{"$$ だけの行で囲み、句点が続く", "文\n$$\na\n$$.\n続き\n$$\nb\n$$", []drawnMath{{"a", "", "$$ a $$"}, {"b", own, "$$ b $$"}}, "</span>.\n続き"},
		{"$$ だけの行で囲み、番号が続く", "文\n$$\na\n$$ (1)\n続き", nil, "$$\na\n$$ (1)"},

		// ケース 40: 段落が $$…$$ で始まり $$…$$ で終わる。2 つ以上なら、GitHub も独立した行に描く
		{"2 つ並べた", "$$a$$\n$$b$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, "\"><span"},
		{"同じ行に 2 つ", "$$a$$ $$b$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, ""},
		{"$$ だけの行で囲んだ 2 つ", "$$\na\n$$\n$$\nb\n$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, ""},
		{"間に文がある", "$$a$$\nと $c$ と\n$$b$$", []drawnMath{{"a", both, ""}, {"c", "", ""}, {"b", both, ""}}, ""},
		{"引用の中に 2 つ", "> $$a$$\n> $$b$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, ""},
		{"リストの中に 2 つ", "- $$a$$\n  $$b$$", []drawnMath{{"a", own, ""}, {"b", own, ""}}, ""},
		{"改行と式が混ざる", "$$\na$$ $$b\n$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, ""},
		{"_ がまたいで組になる", `$$\text{S}_{F}$$` + "\n" + `$$\Sigma_{F}$$`, // 文の途中のものと違い、_ や * の組では切れない
			[]drawnMath{{`\text{S}_{F}`, both, ""}, {`\Sigma_{F}`, both, ""}}, ""},
		{"中がリンクになる", "$$a = b$$\n$$[a + b](x) = c$$", // GitHub は、切れた数式を文字に、切れていない数式を文の中に描く
			[]drawnMath{{"a = b", own, ""}, {"[a + b](x) = c", own, "$$a + b = c$$"}}, ""},
		{"間が強制改行", "$$a$$  \n$$b$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, "<br"}, // 4.243.0（BUG-172）まで own
		{"間が強制改行の \\（未確認）", "$$a$$\\\n$$b$$", []drawnMath{{"a", both, ""}, {"b", both, ""}}, "<br"},
		{"間にコードがある", "$$a$$ `c` $$b$$", []drawnMath{{"a", "", ""}, {"b", "", ""}}, "<code>c</code>"},

		// ケース 41: 数式にしないもの
		{"文の途中で、開きの直後が空白", "a $$ b $$ c", nil, "a $$ b $$ c"},
		{"閉じの直後が英字", "a $$b$$c", nil, "a $$b$$c"},
		{"閉じの直後が _", "a $$b$$_c", nil, "a $$b$$_c"},
		{"開きが文の終わり", "a $$\nb\n$$ c", nil, "a $$\nb\n$$ c"},
		{"閉じが無い", "a $$b", nil, "a $$b"},
		{"段落をまたぐ", "a\n$$b\n\nc$$", nil, "$$b</p>"},
		{"中身が無い", "a\n$$ $$\n$$$$ b", nil, "$$ $$"},
		{"$ が 3 つ並ぶ", "a $$$ b $$$ c", nil, "a $$$ b $$$ c"},
		{"開きだけ $ が 3 つ並ぶ", "a $$$ b$$ c", nil, "a $$$ b$$ c"},
		{"閉じの後ろに $ が続く", "a $$b$$$ c", nil, "a $$b$$$ c"},
		{"閉じをエスケープしてある", `a $$b\$$ c`, nil, "a $$b$$ c"},
		{"シェルの $$", "kill $$; echo $$PPID", nil, "kill $$; echo $$PPID"},
		{"コードをまたぐ", "a $$b `$$` c", nil, "a $$b <code>$$</code> c"},

		// ケース 42: 段落の文字ではない所。いつも文の中に描く
		{"見出し", "# 式 $$a_1$$\n\n## $$b$$", []drawnMath{{"a_1", "", ""}, {"b", "", ""}}, ""},
		{"表のセル", "|x|\n|-|\n|$$a$$|\n|$$ b $$|", []drawnMath{{"a", "", ""}}, "$$ b $$"},
		{"太字の中", "x **$$a$$** y", []drawnMath{{"a", "", ""}}, "<strong><span"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, got := drawnMaths(t, tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %+v\nwant  %+v\n出力: %s", got, tt.want, out)
			}
			if !strings.Contains(out, tt.text) {
				t.Errorf("出力に %q が無い\n出力: %s", tt.text, out)
			}
		})
	}
}

// TestRender_MathDoubleBlock は、段落の全体が 1 組の $$…$$ のものだけを、段落の外のブロック数式にすることを検証する
// （UT-205 ケース 43。根拠: MD-060 / IMP-113）。
//
// 前後の $$ だけを見る書き方では、2 組並べた段落の中身が `a$$ $$b` という 1 つの壊れた数式になる（BUG-145 で直した）。
func TestRender_MathDoubleBlock(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		{"1 組", "$$a$$", "<div class=\"math-block\">a</div>\n"},
		{"中に $ がある 1 組", `$$\text{$5}$$`, "<div class=\"math-block\">\\text{$5}</div>\n"},
		{"リストの項目の段落", "- a\n\n  $$b$$", "<ul>\n<li>\n<p>a</p>\n<div class=\"math-block\">b</div>\n</li>\n</ul>\n"},
		// 1 つ目の $$ は、次の $$ の直後が英字なので文字。2 つ目から見直す
		{"1 つ目の $$ が閉じられない", "$$a$$b$$", "<p>$$a<span class=\"math-inline\" data-display=\"block\">b</span></p>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("出力 = %q\nwant  %q", got, tt.want)
			}
		})
	}
}

// TestRender_MathAcrossLines は、行をまたいで書いた $…$ を数式にし、離れた行の $ どうしは組にしないことを検証する（UT-205
// ケース 44・45。根拠: MD-060 / IMP-113。BUG-145）。
func TestRender_MathAcrossLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []drawnMath
		text string
	}{
		// ケース 44: 数式
		{"改行 1 つ", "and $h: W \\times\nW' \\to Z$ are", []drawnMath{{"h: W \\times\nW' \\to Z", "", ""}}, "</span> are"},
		{"3 行", "$a\n+b\n+c$ です", []drawnMath{{"a\n+b\n+c", "", ""}}, "</span> です"},
		{"引用の記号は入らない", "> $a\n> +b$ です", []drawnMath{{"a\n+b", "", ""}}, "</span> です"},
		{"続きの行の字下げは入らない", "- $a\n  +b$ です", []drawnMath{{"a\n+b", "", ""}}, "</span> です"},
		{"直前が日本語", "使用$a\n+b$です", []drawnMath{{"a\n+b", "", "$a +b$"}}, "</span>です"},
		{"斜体の中", "*x $a\n+b$ y*", []drawnMath{{"a\n+b", "", "$a +b$"}}, ""},
		{"_ が組になる", "$\\text{S}_{F}\n+\\Sigma_{F}$ x", []drawnMath{{"\\text{S}_{F}\n+\\Sigma_{F}", "", `$\text{S}{F} +\Sigma{F}$`}}, ""},
		{"強制改行で切れる", "$a  \n+b$ x", []drawnMath{{"a  \n+b", "", "$a +b$"}}, ""},

		// ケース 45: 文字のまま
		{"直前が ASCII の記号", "sed 's/.$//' a\nsed 's/^M$//'", nil, "/^M$//"},
		{"バッククォートがある", "a ${b}`;\nc `x ${d}", nil, "${d}"},
		{"閉じが行の頭", "a $b\n$ c", nil, "a $b\n$ c"},
		{"閉じの直後が英字", "a $b\n+c$d", nil, "a $b\n+c$d"},
		{"閉じの後ろに $ が続く", "a $b\n+c$$ d", nil, "a $b\n+c$$ d"},
		{"金額と、次の行の数式", "a $5 と\nb $x$ です", []drawnMath{{"x", "", ""}}, "a $5 と\nb <span"},
		{"段落をまたぐ", "a $b\n\nc$ d", nil, "a $b</p>"},
		{"次の行の $$", "a $b\n$$c$$", []drawnMath{{"c", "default", ""}}, "a $b\n<span"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, got := drawnMaths(t, tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %+v\nwant  %+v\n出力: %s", got, tt.want, out)
			}
			if !strings.Contains(out, tt.text) {
				t.Errorf("出力に %q が無い\n出力: %s", tt.text, out)
			}
		})
	}
}

// TestRender_MathDoubleGitHub は、文の途中の $$…$$ のうち、GitHub が文字のまま出すものにだけ目印を付けることを検証する
// （UT-205 ケース 46。根拠: MD-003 / IMP-146。BUG-145）。どれも公開ファイルで、そのとおりに出ていた形である。
func TestRender_MathDoubleGitHub(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string // 数式ごとの GitHub の文字。空なら GitHub も数式
	}{
		{"直前が日本語", "式は$$a$$です", []string{"$$a$$"}},
		{"直前が全角の記号", "則：$$a$$", []string{"$$a$$"}},
		{"直前が ASCII の記号", "x,$$a$$, y", []string{"$$a$$"}},
		{"begin", "x\n$$\\begin{aligned} a \\end{aligned}$$", []string{`$$\begin{aligned} a \end{aligned}$$`}},
		{"斜体の中", "*x $$a$$ y*", []string{"$$a$$"}},
		{"脚注の中", "a[^1]\n\n[^1]: x $$b$$ y", []string{"$$b$$"}},
		{"エスケープを解く", `式は$$\{a\}$$です`, []string{"$${a}$$"}},

		{"空白・括弧・行の頭の後ろ", "a $$b$$ ($$c$$)\n$$d$$ e", []string{"", "", ""}},
		{"閉じが同じ記号にはさまれている", "x ($$f(x)$$) y", []string{""}}, // $…$ と違い、GitHub も数式にする
		{"太字の中", "x **y $$a$$** z", []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, maths := drawnMaths(t, tt.in)
			var got []string
			for _, m := range maths {
				got = append(got, m.github)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("GitHub の文字 = %q, want %q\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_MathDoubleHeading は、見出しの $$…$$ と、行をまたぐ $…$ が、アウトラインに 1 行の文字で出ることを検証する
// （UT-205 ケース 47。根拠: FR-040, MD-021 / IMP-117。BUG-145）。
func TestRender_MathDoubleHeading(t *testing.T) {
	res, err := New().Render([]byte("## 式 $$a_1$$ の話\n\n$a\n+b$ の話\n---\n"), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	var got []string
	for _, h := range res.Headings {
		got = append(got, h.Text)
	}
	if want := []string{"式 a_1 の話", "a +b の話"}; !slices.Equal(got, want) {
		t.Errorf("見出し = %q, want %q", got, want)
	}
}

// TestRender_MathDisplayMark は、書き手が生 HTML で書いた data-display を、span の決めた 2 つの値のほかは落とすことを検証する
// （UT-205 ケース 48。根拠: IMP-116, NFR-030。BUG-145）。
func TestRender_MathDisplayMark(t *testing.T) {
	for _, in := range []string{
		`<p data-display="block">a</p>`,
		`<span class="math-inline" data-display="flex">a</span>`,
		`<span class="math-inline" data-display="">a</span>`,
	} {
		if got := render(t, in); strings.Contains(got, "data-display") {
			t.Errorf("%s の属性が残った\n出力: %s", in, got)
		}
	}
}

// TestRender_MathDoubleLong は、$$ や $ の並んだ長い段落でも、時間が長さの 2 乗に伸びないことを検証する（UT-205 ケース 49。
// 根拠: IMP-113, IMP-146, NFR-010。BUG-145）。
func TestRender_MathDoubleLong(t *testing.T) {
	n := longCount(100_000)
	for _, tt := range []struct {
		unit string
		math int
	}{
		{"$$a ", 0},                // 閉じの直後が英字
		{"$$ ", 0},                 // 開きの直後が空白
		{"$$a$$ ", n},              // 1 行に並べた数式（段落の全体）
		{"$$a$$\n", n},             // 1 行に 1 つずつ
		{"x $$a$$\n", n},           // 文の途中
		{"文$$a$$\n$$b$$\n", 2 * n}, // GitHub が文字のまま出すものと、自分の行だけのもの
		{"$a\n", 0},                // 閉じが行の頭
		{"$a\n+b$ ", n},            // 行をまたぐ
		{"`$$`\n$$a\n", 0},         // コードの中の $$
	} {
		t.Run(fmt.Sprintf("%q", tt.unit), func(t *testing.T) {
			res, err := New().Render([]byte(strings.Repeat(tt.unit, n)), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := strings.Count(res.HTML, `class="math-inline"`); got != tt.math {
				t.Errorf("数式の数 = %d, want %d", got, tt.math)
			}
		})
	}
}
