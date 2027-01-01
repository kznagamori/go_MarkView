package renderer

import (
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

// fmMath は、`GitHub view` の間だけ数式にする所（span[data-math-only-github]）1 つの、既定の表示で見える文字と、数式の中身。
type fmMath struct{ text, tex string }

// gitHubOnlyMaths は、出力の木 n の中の、`GitHub view` の間だけ数式にする所を順に返す。鍵が違えば失敗にする。
func gitHubOnlyMaths(t *testing.T, n *html.Node) []fmMath {
	t.Helper()

	var got []fmMath
	for d := range n.Descendants() {
		if v, ok := domAttr(d, "data-math-only-github"); ok {
			tex, own := strings.CutPrefix(v, testRefKey+":")
			if !own || d.Data != "span" {
				t.Errorf("<%s> の目印 %q の鍵か要素が違う", d.Data, v)
			}
			if class, ok := domAttr(d, "class"); ok {
				t.Errorf("既定の表示で数式として描かれるクラス %q がある", class)
			}
			got = append(got, fmMath{text: domText(d), tex: tex})
		}
	}
	return got
}

// TestRender_FrontMatterMath は、Front Matter の表の値の中の数式を、既定の表示では文字のまま出し、GitHub が数式にする所に目印を
// 付けることを検証する（UT-227 のケース 25〜27。根拠: MD-073, MD-060, MD-003 / IMP-125, IMP-148, IMP-120。4.219.0。BUG-158）。
//
// 「未確認」と書いたもの以外は、GitHub の公開ファイルで、そのとおりに出ていた形である（短くしたものを含む）。
func TestRender_FrontMatterMath(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		cell string // 表の文字に、このまま残っているべき文字
		want []fmMath
	}{
		// ケース 25: GitHub が数式にするもの。中身は書いたとおり（Markdown として読まれない）
		{"25 値の中", "description: inline $x_1$ or $y_2$ a display", "inline $x_1$ or $y_2$ a display", []fmMath{{"$x_1$", "x_1"}, {"$y_2$", "y_2"}}},
		{"25 括弧の中と句読点の前", "a: up (BEN, $\\hat{r}$), $\\sim$.", "", []fmMath{{`$\hat{r}$`, `\hat{r}`}, {`$\sim$`, `\sim`}}},
		{"25 括弧の始まり", "a: 0.230 ($7.6\\times$ chance)", "", []fmMath{{`$7.6\times$`, `7.6\times`}}},
		{"25 $$ は文の中に描く", "a: $$i$$ と $$j$$", "$$i$$ と $$j$$", []fmMath{{"$$i$$", "i"}, {"$$j$$", "j"}}},
		{"25 $$ だけの値", "a: $$i$$", "$$i$$", []fmMath{{"$$i$$", "i"}}},
		{"25 バッククォート", "a: \"choose $`...`$ inline\"", "choose $`...`$ inline", []fmMath{{"$`...`$", "..."}}},
		{"25 記号と < >", `a: "$\\{d_1,d_2\\}$ と $p<2$ と $q>2$"`, `$\{d_1,d_2\}$ と $p<2$`, []fmMath{{`$\{d_1,d_2\}$`, `\{d_1,d_2\}`}, {"$p<2$", "p<2"}, {"$q>2$", "q>2"}}},
		{"25 引用符と &（未確認）", `a: '式 $a"b&c$ と'`, `式 $a"b&c$ と`, []fmMath{{`$a"b&c$`, `a"b&c`}}},
		{"25 文字参照は書いたとおり（未確認）", "a: $a &lt; b$", "$a &lt; b$", []fmMath{{"$a &lt; b$", "a &lt; b"}}},
		{"25 後ろの文字と、次の行", "a: 式 $x$ の後\nb: 次", "a式 $x$ の後b次", []fmMath{{"$x$", "x"}}},
		{"25 折り返した値", "a: >\n  one $a$\n  two $b$", "one $a$ two $b$", []fmMath{{"$a$", "a"}, {"$b$", "b"}}},
		{"25 改行を残す値", "a: |\n  one $a$\n  two $b$", "one $a$\ntwo $b$", []fmMath{{"$a$", "a"}, {"$b$", "b"}}},
		{"25 リストと入れ子", "k: [\"$a$\", x]\nm: {n: $b$}", "", []fmMath{{"$a$", "a"}, {"$b$", "b"}}},
		{"25 リンクの後ろ", "a: https://example.com と $a$", "https://example.com と $a$", []fmMath{{"$a$", "a"}}},
		{"25 キー（未確認）", "$a$: 1\nm: {$b$: 2}", "", []fmMath{{"$a$", "a"}, {"$b$", "b"}}},

		// ケース 26: GitHub も文字のまま出すもの
		{"26 通貨", "a: $5 と $10\nb: $100 and $200", "$5 と $10", nil},
		{"26 前の文字", "a: name$^*$ と 関数$f(x)$は", "name$^*$ と 関数$f(x)$は", nil},
		{"26 数式の直後の $", "a: by $\\sim$$325\\times$.", "", []fmMath{{`$\sim$`, `\sim`}}},
		{"26 正規表現の $", "a: like ^, $, and [].", "like ^, $, and [].", nil},
		{"26 begin", "a: x $\\begin{cases}a\\end{cases}$ y", "", nil},
		{"26 閉じの前後が同じ記号", "a: ($f(x)$)", "($f(x)$)", nil},
		{"26 文字参照で書いた $（未確認）", "a: '&#36;a&#36;'", "&#36;a&#36;", nil},
		{"26 リンクの中（未確認）", "a: https://example.com/($a$)", "https://example.com/($a$)", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, yamlFM(tt.yaml)+"\n本文\n")
			tables := domByClass(fm, "div", "front-matter-table")
			if len(tables) != 1 {
				t.Fatalf("表が %d 個\n出力: %s", len(tables), res.HTML)
			}
			if got := gitHubOnlyMaths(t, tables[0]); !slices.Equal(got, tt.want) {
				t.Errorf("数式にする所 = %q, want %q\n出力: %s", got, tt.want, res.HTML)
			}
			if !strings.Contains(domText(tables[0]), tt.cell) {
				t.Errorf("表の文字に %q が無い（既定の表示は、書かれたとおり）: %q", tt.cell, domText(tables[0]))
			}
			// 既定の表示に数式は無い（KaTeX を読まない。NFR-013）。原文に目印は無い
			if res.NeedsKaTeX || strings.Contains(res.HTML, "math-inline") {
				t.Errorf("NeedsKaTeX = %t。既定の表示の数式がある\n出力: %s", res.NeedsKaTeX, res.HTML)
			}
			if got := gitHubOnlyMaths(t, domByClass(fm, "div", "front-matter-source")[0]); got != nil {
				t.Errorf("原文に目印がある: %q", got)
			}
		})
	}
}

// TestRender_FrontMatterMathUnused は、`GitHub view` で見せない表に目印を付けないことと、本文の数式に効かないことを検証する
// （UT-227 のケース 27。根拠: MD-073 / IMP-125）。
func TestRender_FrontMatterMathUnused(t *testing.T) {
	for name, src := range map[string]string{
		"別名を使った YAML（GitHub はエラーと原文）": yamlFM("a: &x 式 $a$\nb: *x"),
		"読めない YAML": yamlFM("a: [式 $a$"),
	} {
		res, _, fm := oneFrontMatter(t, src)
		if got := gitHubOnlyMaths(t, fm); got != nil {
			t.Errorf("%s: 目印 %q がある\n出力: %s", name, got, res.HTML)
		}
	}

	// TOML は、GitHub が本文の文字として出す。表は既定の表示でしか見せない
	res, _, fm := oneFrontMatter(t, tomlFM(`a = "式 $x$"`))
	if got := gitHubOnlyMaths(t, domByClass(fm, "div", "front-matter-table")[0]); got != nil {
		t.Errorf("TOML の表に目印 %q がある\n出力: %s", got, res.HTML)
	}

	// 本文の数式は今までどおり
	res, doc, _ := oneFrontMatter(t, yamlFM("a: 式 $x$")+"\n本文 $y$\n")
	if n := len(domByClass(doc, "span", "math-inline")); n != 1 || !res.NeedsKaTeX {
		t.Errorf("本文の数式が %d 個、NeedsKaTeX = %t\n出力: %s", n, res.NeedsKaTeX, res.HTML)
	}
	if got, want := gitHubOnlyMaths(t, doc), []fmMath{{"$x$", "x"}}; !slices.Equal(got, want) {
		t.Errorf("数式にする所 = %q, want %q", got, want)
	}

	// 鍵が無ければ、器ごと無い
	plain, err := New().Render([]byte(yamlFM("a: 式 $x$")+"\n本文\n"), Options{})
	if err != nil || strings.Contains(plain.HTML, "data-math-only-github") {
		t.Errorf("鍵が無いのに目印がある（%v）\n出力: %s", err, plain.HTML)
	}
}

// TestRender_TOMLBodyMath は、TOML の本文の部分の数式に、GitHub と同じ所だけ目印を付けることを検証する（UT-227 のケース 28。
// 根拠: MD-073 / IMP-125）。GitHub は先に Markdown として読むので、`_` と `*` の組で切れたものは数式にならず、`\\` は `\` になる。
func TestRender_TOMLBodyMath(t *testing.T) {
	tests := []struct {
		name, toml string
		want       []fmMath
		text       string // 本文の部分の文字に、このまま残っているべき文字
	}{
		{"値の中", `title = "The $\\alpha$ of $\\phi^4$"`, []fmMath{{`$\alpha$`, `\alpha`}, {`$\phi^4$`, `\phi^4`}}, `The $\alpha$ of`},
		{"記号のエスケープ", `a = "at $R_{\\rm GC} \\lt 40$, $\\sim2-3$ kpc"`, []fmMath{{`$R_{\rm GC} \lt 40$`, `R_{\rm GC} \lt 40`}, {`$\sim2-3$`, `\sim2-3`}}, ""},
		{"_ の組で切れる", `a = "at $\\text{S}_{F}$ and $\\Sigma_{F}$ ok"`, nil, `$\text{S}{F}$ and $\Sigma{F}$`},
		{"前の文字", `a = "10$^{-1}$ and ${\\eta}$ x"`, []fmMath{{`${\eta}$`, `{\eta}`}}, `10$^{-1}$`},
		{"引用符のすぐ後ろ", `a = "$x$ y"`, nil, `"$x$ y"`},
		{"見出しになる注釈の行", "a = 1\n# 式 $n$ の", []fmMath{{"$n$", "n"}}, ""},
		{"コード（未確認）", "a = \"`$x$` y\"", nil, "$x$ y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, tomlFM(tt.toml)+"\n本文\n")
			body := domByClass(fm, "div", "front-matter-body")[0]
			if got := gitHubOnlyMaths(t, body); !slices.Equal(got, tt.want) {
				t.Errorf("数式にする所 = %q, want %q\n出力: %s", got, tt.want, res.HTML)
			}
			if !strings.Contains(domText(body), tt.text) {
				t.Errorf("本文の部分の文字に %q が無い: %q", tt.text, domText(body))
			}
			if res.NeedsKaTeX || strings.Contains(res.HTML, "math-inline") {
				t.Errorf("NeedsKaTeX = %t。既定の表示の数式がある\n出力: %s", res.NeedsKaTeX, res.HTML)
			}
		})
	}
}

// TestRender_TOMLBodyMathDisplay は、TOML の本文の部分の `$$…$$` を独立した行に描くかを検証する（UT-227 のケース 28。根拠: MD-060,
// MD-073 / IMP-125, IMP-148）。段落のすべてが `$$…$$` のものだけ、本文の段落と同じく独立した行に描く。
func TestRender_TOMLBodyMathDisplay(t *testing.T) {
	for name, tt := range map[string]struct {
		toml, want string // want は data-display の値
	}{
		"段落のすべて（未確認）": {"a = '''\nx\n\n$$y$$\n\nz'''", "block"},
		"文の途中":        {"a = '''\nx $$y$$ z'''", ""},
		"自分の行だけ":      {"a = '''\nx\n$$y$$\nz'''", ""}, // GitHub は文の中に描く（MD-003）
	} {
		res, _, fm := oneFrontMatter(t, tomlFM(tt.toml))
		var got []string
		for d := range domByClass(fm, "div", "front-matter-body")[0].Descendants() {
			if _, ok := domAttr(d, "data-math-only-github"); ok {
				v, _ := domAttr(d, "data-display")
				got = append(got, v)
			}
		}
		if !slices.Equal(got, []string{tt.want}) {
			t.Errorf("%s: data-display = %q, want [%q]\n出力: %s", name, got, tt.want, res.HTML)
		}
	}
}

// TestRender_FrontMatterMathForged は、書き手が目印に似せたものを、鍵の形でなければ落とすことを検証する（UT-227 のケース 29。
// 根拠: NFR-030, MD-072 / IMP-116, IMP-120）。鍵の形のものは残るが、鍵が違うのでフロントエンドは使わない（UT-826）。
func TestRender_FrontMatterMathForged(t *testing.T) {
	for _, in := range []string{
		`<span data-math-only-github="x">$x$</span>`,                  // 鍵の形ではない
		`<p data-math-only-github="0123456789abcdef:x">$x$</p>`,       // span ではない
		`<span data-as-math="$x$">x</span>`,                           // 画面が付ける属性
		`<div data-as-math="$x$" class="math-inline">x</div>`,         // 〃
		`<table><tr><td data-math-only-github="0123456789abcdef:x">x`, // セルそのもの
	} {
		res, err := New().Render([]byte(in+"\n"), Options{RefKey: mathKey})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(res.HTML, "data-math-only-github") || strings.Contains(res.HTML, "data-as-math") {
			t.Errorf("%s の属性が残った\n出力: %s", in, res.HTML)
		}
	}
}

// TestRender_FrontMatterMathLinear は、大きな Front Matter で、時間が 2 乗に伸びないことを検証する（UT-227 のケース 30。根拠:
// NFR-010 / IMP-125）。
func TestRender_FrontMatterMathLinear(t *testing.T) {
	n, items := longCount(40000), longCount(5000)
	for name, tt := range map[string]struct {
		in   string
		want int
	}{
		"1 つの値に並べた数式":  {yamlFM("a: " + strings.Repeat("$a$ ", n)), n},
		"閉じられない $":     {yamlFM("a: x " + strings.Repeat("$a ", n)), 0},
		"エスケープした $":    {yamlFM("a: x " + strings.Repeat(`\$`, n)), 0},
		"リストの項目":       {yamlFM("a:\n" + strings.TrimSuffix(strings.Repeat("  - x $a$\n", items), "\n")), items},
		"TOML の本文":     {tomlFM(`a = "x ` + strings.Repeat("$a$ ", n) + `"`), n},
		"TOML の、並んだ段落": {tomlFM("a = '''\n" + strings.Repeat("$a$\n\n", n) + "'''"), n},
	} {
		start := time.Now()
		res, err := New().Render([]byte(tt.in), Options{RefKey: mathKey})
		if err != nil {
			t.Fatal(err)
		}
		if d := time.Since(start); d > longLimit(5*time.Second) {
			t.Errorf("%s: %v かかった", name, d)
		}
		if got := strings.Count(res.HTML, " data-math-only-github="); got != tt.want {
			t.Errorf("%s: 目印が %d 個, want %d", name, got, tt.want)
		}
	}
}
