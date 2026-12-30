package renderer

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const mathKey = "0123456789abcdef"

// githubMathTexts は、出力の中のインラインの数式ごとに、GitHub が文字のまま出すもの（data-math-github）の文字を返す。目印の
// 無いもの（GitHub も数式にするもの）は空文字。
func githubMathTexts(t *testing.T, out string) []string {
	t.Helper()
	var got []string
	for _, m := range regexp.MustCompile(`<span class="math-inline"(?: data-math-github="`+mathKey+`:([^"]+)")?>`).FindAllStringSubmatch(out, -1) {
		got = append(got, html.UnescapeString(m[1]))
	}
	if n := strings.Count(out, "math-inline"); n != len(got) {
		t.Fatalf("インラインの数式が %d 個あるのに、読めた形は %d 個\n出力: %s", n, len(got), out)
	}
	return got
}

// TestRender_MathGitHubText は、GitHub が文字のまま出すインラインの数式にだけ、その文字を持つ目印を付けることを検証する
// （UT-205 ケース 20〜27。根拠: MD-003 / IMP-146, IMP-120。BUG-143）。
//
// 例は、目印を付けるものも付けないものも、GitHub の公開ファイルで、そのとおりに出ていた形である
// （突き合わせた 36,849 か所のうち、36,841 か所が一致した）。**ケース 26 だけは、公開
// ファイルに例が無い**——`_` や `*` と同じく、GitHub が先に Markdown として読むことからの見立てである。
func TestRender_MathGitHubText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string // 数式ごとの GitHub の文字。空なら GitHub も数式
	}{
		// ケース 20: 開きの $ の直前が、行の頭・空白・( のどれでもない
		{"直前が日本語", "関数$f(x)$は", []string{"$f(x)$"}},
		{"直前が全角の記号", "値は、$a$（$b$）「$c$」", []string{"$a$", "$b$", "$c$"}},
		{"直前が英数字", "ERL-Re$^2$: k8$n$", []string{"$^2$", "$n$"}},
		{"直前が ASCII の記号", `-$a$ "$b$" /$c$ =$d$ {$e$}`, []string{"$a$", "$b$", "$c$", "$d$", "$e$"}},
		{"直前が全角の空白と NBSP", "あ\u3000$a$ b\u00a0$c$", []string{"$a$", "$c$"}},
		{"続けて書いた数式の 2 つ目", "$x$$y$", []string{"", "$y$"}},
		{"対にならない記号のすぐ後ろ", "a*$x$ と b]$y$ と * $z$", []string{"$x$", "$y$", ""}},

		// ケース 21: 斜体・リンク・脚注の中
		{"斜体の中", "*Let $x$ be*", []string{"$x$"}},
		{"斜体の中身が数式だけ", "*$x$*", []string{"$x$"}},
		{"太字と斜体", "***a $x$***", []string{"$x$"}},
		{"斜体の中の太字", "*a **b $x$***", []string{"$x$"}},
		{"リンクの中", "[the $k$ value](https://example.com/)", []string{"$k$"}},
		{"脚注の中", "a $x$ [^1]\n\n[^1]: note $y$ end\n", []string{"", "$y$"}},
		{"脚注の定義が先にある", "[^1]: 注の $x$ です\n\n本文の $y$ と $z$[^1]", []string{"", "", "$x$"}},

		// ケース 22: 閉じの $ が同じ記号にはさまれている、中身に \begin{ がある
		{"括弧が続く", "map ($f(x)$) and ($g$)", []string{"$f(x)$", ""}},
		{"同じ記号にはさまれた閉じの $", `the $\Delta^-$-entries, $a-b$, $c-d$- e`, []string{`$\Delta^-$`, "", ""}},
		{"begin", `a $\begin{cases} 1 \end{cases}$ b`, []string{`$\begin{cases} 1 \end{cases}$`}},

		// ケース 23: 目印の文字は、エスケープと文字参照を解いたもの（GitHub が画面に出す文字）
		{"エスケープと文字参照", `集合$\{a\\b\}$と$x&lt;y$と$a"b$`, []string{`${a\b}$`, "$x<y$", `$a"b$`}},

		// ケース 24: GitHub も数式にするもの
		{"行の頭と空白と括弧", "$a$ b $c$ ($d$) e\t$f$", []string{"", "", "", ""}},
		{"改行の後ろ", "あ\n$a$ と\n$b$", []string{"", ""}},
		{"強制改行の後ろ", "あ  \n$a$ い\\\n$b$", []string{"", ""}},
		{"太字の中と後ろ", "**$a$** **b $c$** **d**$e$", []string{"", "", ""}},
		{"見出しとリストと表と引用", "# $a$ b\n\n- $c$\n\n|x|\n|-|\n|$d$|\n\n> $e$\n", []string{"", "", "", ""}},
		{"バッククォートで囲んだ書き方", "a $`x_1`$ と ($`n\\ge 3`$)、-$`q`$ と $`a_i`$", []string{"", "", "", ""}},

		// ケース 25: _ や * が、数式をまたいで（または中で）組になる。GitHub は先に Markdown として読むので、数式が壊れ、記号も消える
		{"_ がまたぐ", `the $\text{S}_{F}$ model and $\Sigma_{F}$ here`, []string{`$\text{S}{F}$`, `$\Sigma{F}$`}},
		{"* がまたぐ", "$p^*$ と $q^*$ と $r^*$", []string{"$p^$", "$q^$", ""}},
		{"_ が 1 つの数式の中で組になる", `$\{x_i\}_{i=1}\}_{n}$`, []string{`${x_i}{i=1}}{n}$`}},
		{"語の中の _ は組にならない", "$x_1 + x_2 = y$ と $a_i$", []string{"", ""}},
		{"数式の中の _ が斜体を先に閉じる", "_a $x}_$ b_", []string{"$x}$"}},
		{"取り消し線がまたぐ", "a $x~~y$ と $z~~w$ c", []string{"$xy$", "$zw$"}},

		// ケース 26: タグやコードが数式の中で切る。すぐ後ろが要素の終わりなら、後ろの記号に数えない。閉じのタグもあれば、既定の表示でも
		// 数式にしないので、目印は無い（ケース 113。BUG-216）
		{"閉じの無いタグが中で切る", "a $x <b>y$ c", []string{"$x y$"}},
		{"閉じの無いタグの中で終わる", `a $x <b title="$"> c`, []string{"$x "}},
		{"閉じのあるタグが中で切る", "a $x <b>y</b> z$ c", nil},
		{"閉じのあるタグの中で終わる", `a $x <b title="$">y</b> c`, nil},
		{"コードが中で切る", "a $x `_y\\_` z$ c", []string{"$x _y\\_ z$"}},
		{"片方の端だけがコード", "a $`x` y$ と $x `y`$ c", []string{"$x y$", "$x y$"}},
		{"太字の終わりは後ろに数えない", "**$p^*$** と **$q$**", []string{"", ""}},

		// ケース 27: GitHub の振る舞いを確かめていない形には、付けない
		{"取り消し線の中", "~~a $x$~~", []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := githubMathTexts(t, res.HTML); !slices.Equal(got, tt.want) {
				t.Errorf("GitHub の文字 = %q, want %q\n出力: %s", got, tt.want, res.HTML)
			}
		})
	}
}

// TestRender_MathGitHubMark は、目印の属性が、鍵の無い変換では出ず、書き手が別の要素や形で書いても通らないことを検証する
// （UT-205 ケース 28。根拠: IMP-116, IMP-120, NFR-030）。
func TestRender_MathGitHubMark(t *testing.T) {
	const attr = "data-math-github"

	plain, err := New().Render([]byte("関数$f(x)$は"), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	if want := `<p>関数<span class="math-inline">f(x)</span>は</p>`; !strings.Contains(plain.HTML, want) {
		t.Errorf("鍵の無い変換の出力に %s が無い\n出力: %s", want, plain.HTML)
	}

	for _, in := range []string{
		`<p data-math-github="0123456789abcdef:$x$">a</p>`, // span ではない
		`<span data-math-github="$x$">a</span>`,            // 鍵の形ではない
	} {
		res, err := New().Render([]byte(in), Options{RefKey: mathKey})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		if strings.Contains(res.HTML, attr) {
			t.Errorf("%s の属性が残った\n出力: %s", in, res.HTML)
		}
	}
}

// TestRender_MathGitHubFrontMatter は、Front Matter を除いた後の位置で判断することを検証する（UT-205 ケース 29。根拠: IMP-146,
// IMP-125）。
func TestRender_MathGitHubFrontMatter(t *testing.T) {
	res, err := New().Render([]byte("---\ntitle: a\n---\n\n関数$f$は $g$\n"), Options{RefKey: mathKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	if got, want := githubMathTexts(t, res.HTML), []string{"$f$", ""}; !slices.Equal(got, want) {
		t.Errorf("GitHub の文字 = %q, want %q\n出力: %s", got, want, res.HTML)
	}
}
