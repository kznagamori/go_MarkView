package renderer

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// drawnBlock は、出力の中の div.math-block 1 つ。
type drawnBlock struct {
	tex     string // 数式の中身（書いたとおり）
	display string // data-display の値。default は、GitHub view の間は文の中に描く
	github  string // GitHub が文字のまま出すときの、その文字（無ければ空）
	other   string // GitHub が渡す TeX が、書いたとおりと違うときの、その TeX（無ければ空）
}

// drawnBlocks は、text を鍵 mathKey で変換し、出力とその中の div.math-block を順に返す。
func drawnBlocks(t *testing.T, text string) (string, []drawnBlock) {
	t.Helper()
	res, err := New().Render([]byte(text), Options{RefKey: mathKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	var got []drawnBlock
	form := regexp.MustCompile(`<div class="math-block"(?: data-fence="1")?(?: data-display="(\w+)")?(?: data-tex-github="` + mathKey + `:([^"]+)")?(?: data-math-github="` + mathKey + `:([^"]+)")?(?: data-line="[^"]+")?>([^<]*)</div>`)
	for _, m := range form.FindAllStringSubmatch(res.HTML, -1) {
		got = append(got, drawnBlock{tex: html.UnescapeString(m[4]), display: m[1], github: html.UnescapeString(m[3]), other: html.UnescapeString(m[2])})
	}
	if n := strings.Count(res.HTML, "math-block"); n != len(got) {
		t.Fatalf("ブロックの数式が %d 個あるのに、読めた形は %d 個\n出力: %s", n, len(got), res.HTML)
	}
	return res.HTML, got
}

// TestRender_MathNested は、段落の全体が $$…$$ のもののうち、外側にリストの項目・折りたたみ・表のセルがあるものにだけ、GitHub が文の中に
// 描くか文字のまま出すという目印を付けることを検証する（UT-205 ケース 68〜71。根拠: MD-060, MD-003 / IMP-146。BUG-159）。
//
// 公開ファイルでは、外側にどれかがあるもの 310 か所の中に、独立した行のものは 1 つも無い（文の中 125・文字 185）。無いもの 4,073 か所の
// うち 4,054 か所は独立した行だった。
func TestRender_MathNested(t *testing.T) {
	const in = "default"
	one := func(b drawnBlock) []drawnBlock { return []drawnBlock{b} }
	inline, plain := one(drawnBlock{"a", in, "", ""}), one(drawnBlock{"a", "", "", ""})
	tests := []struct {
		name string
		in   string
		want []drawnBlock
	}{
		// ケース 68: 外側にあるもの。文の中に描く
		{"リストの項目", "- x\n\n  $$a$$\n", inline},
		{"リストの項目の初め", "- $$a$$\n\n  x\n", inline},
		{"番号付きの、入れ子のリスト", "1. x\n\n   - y\n\n     $$a$$\n", inline},
		{"リストの中の引用", "- x\n\n  > $$a$$\n", inline},
		{"折りたたみ", "<details>\n\n$$a$$\n\n</details>\n", inline},
		{"折りたたみの中の引用と div", "<details><summary>s</summary>\n<div>\n\n> $$a$$\n\n</div></details>\n", inline},
		{"表のセル", "<table><tr><td>\n\n$$a$$\n\n</td></tr></table>\n", inline},
		{"HTML のリスト", "<ul>\n<li>\n\n$$a$$\n\n</li></ul>\n", inline},
		{"リストの中の折りたたみ", "- x\n\n  <details>\n\n  $$a$$\n\n  </details>\n", inline},
		{"生 HTML もある文書の、リストの項目", "- x\n\n  $$a$$\n\ny<br>\n", inline},
		{"段落の中で開いた div の中の折りたたみ", "x <div>\n\n<details>\n\n$$a$$\n", inline},
		{"大文字のタグ", "<DETAILS OPEN>\n\n$$a$$\n\n</DETAILS>\n", inline},
		{"複数行の注釈の後ろの折りたたみ", "<!-- x\n<div>\n-->\n\n<details>\n\n$$a$$\n", inline},
		{"文字で出す script の中の折りたたみ", "<script>\n<details>\n</script>\n\n$$a$$\n", inline}, // MD-072。タグは文字になり、中は生きる
		{"Markdown のリストを挟んだ HTML のリスト", "<ul>\n<li>\n\n- x\n\ny\n\n$$a$$\n", inline},
		{"番号付きのリストの中の、合わない </ul> の後ろ", "<li>\n\n1. x</li></ul>\n\ny\n\n$$a$$\n", inline}, // 閉じるのは <ol>。</ul> は読み飛ばされる
		{"太字と見出しを閉じ忘れた段落の後ろ", "<b><h2>x\n\n# y\n\n$$a$$\n", inline},                      // 文字の前で <b> が開き直され、<h1> が <h2> を閉じない

		// ケース 69: 外側に無いもの。今までどおり
		{"一番外側", "$$a$$\n", plain},
		{"引用", "> $$a$$\n", plain},
		{"Alert", "> [!NOTE]\n> x\n>\n> $$a$$\n", plain},
		{"div", "<div align=\"center\">\n\n$$a$$\n\n</div>\n", plain},
		{"閉じた折りたたみの後ろ", "<details>\n\nx\n\n</details>\n\n$$a$$\n", plain},
		{"文の終わりで閉じた折りたたみの後ろ", "<details>\n\nx</details>\n\n$$a$$\n", plain},
		{"リストの後ろ", "- x\n\ny\n\n$$a$$\n", plain},
		{"閉じ忘れた p の後ろ", "<p>x\n\n$$a$$\n", plain},
		{"注釈の中の折りたたみ", "<!-- <details> -->\n\n$$a$$\n", plain},
		{"コードの中の折りたたみ", "`<details>` x\n\n```html\n<details>\n```\n\n$$a$$\n", plain},
		{"見出しの中で閉じ忘れた折りたたみの後ろ", "# x <details>\n\n$$a$$\n", plain},
		{"引用の中で閉じ忘れた折りたたみの後ろ", "> x\n>\n> <details>\n\n$$a$$\n", plain},
		{"リストの中で閉じ忘れた折りたたみの後ろ", "- x\n\n  <details>\n\ny\n\n$$a$$\n", plain},
		{"Markdown のセルの中で閉じ忘れた折りたたみの後ろ", "| x |\n| --- |\n| <details> |\n\n$$a$$\n", plain},
		{"項目の中の </li> の後ろ", "- x</li>\n\n  $$a$$\n", plain},
		{"Alert の中で閉じ忘れた折りたたみの後ろ", "> [!NOTE]\n> <details>\n\n$$a$$\n", plain},
		{"書き手の wbr", "<ul><li><p><wbr " + htmlRunAttr + "=\"0\"></p></li></ul>\n\n$$a$$\n", plain},
		{"数式の後ろの、書き手の wbr", "$$a$$\n\n<ul><li><p><wbr " + htmlRunAttr + "=\"0\"></p></li></ul>\n", plain},
		{"属性の値の中の折りたたみ", "<div title=\"<details>\">\n\n$$a$$\n\n</div>\n", plain},
		{"```math", "- x\n\n  ```math\n  a\n  ```\n", plain},

		// ケース 70: GitHub が文字のまま出すもの
		{"$$ だけの行で囲む", "- x\n\n  $$\n  a\n  $$\n", one(drawnBlock{"a", in, "$$ a $$", ""})},
		{"折りたたみの中で囲む", "<details>\n\n$$\na\n$$\n\n</details>\n", one(drawnBlock{"a", in, "$$ a $$", ""})},
		{"開きの直後が空白", "- x\n\n  $$ a $$\n", one(drawnBlock{"a", in, "$$ a $$", ""})},
		{"begin", "- x\n\n  $$\\begin{matrix}\n  a \\\\\n  b\n  \\end{matrix}$$\n", one(drawnBlock{"\\begin{matrix}\na \\\\\nb\n\\end{matrix}", in, `$$\begin{matrix} a \ b \end{matrix}$$`, ""})},
		{"_ が組になる", "- x\n\n  $$\\text{a}_{b}+\\text{c}_{d}$$\n", one(drawnBlock{`\text{a}_{b}+\text{c}_{d}`, in, `$$\text{a}{b}+\text{c}{d}$$`, ""})},
		{"中に $ がある", "- x\n\n  $$a \\text{ $b$ }$$\n", one(drawnBlock{`a \text{ $b$ }`, in, `$$a \text{ $b$ }$$`, ""})},
		{"脚注", "x[^1]\n\n[^1]: y\n\n    $$a$$\n", one(drawnBlock{"a", in, "$$a$$", ""})},

		// ケース 71: 文の中に描くときの TeX。行の終わりの \\ は、独立した行のものと違って戻らない
		{"複数行", "- x\n\n  $$a\n  +b$$\n", one(drawnBlock{"a\n+b", in, "", ""})},
		{"エスケープ", "- x\n\n  $$\\{a\\}$$\n", one(drawnBlock{`\{a\}`, in, "", "{a}"})},
		{"行の終わりの \\\\", "- x\n\n  $$a \\\\\n  b$$\n", one(drawnBlock{"a \\\\\nb", in, "", "a \\\nb"})},
		{"閉じの直前の空白", "- x\n\n  $$a $$\n", inline},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, got := drawnBlocks(t, tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %q\nwant  %q\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_MathNestedGroups は、$$…$$ を 2 つ以上並べた段落と、HTML の <p> の全体に書いたものも、外側にリストの項目・折りたたみ・セルが
// あれば、GitHub view の間は文の中に描くものにすることを検証する（UT-205 ケース 72。根拠: MD-060, MD-003 / IMP-146, IMP-148。BUG-159）。
// **公開ファイルに例が無い**——GitHub は変換した後の HTML を見るので、1 つのものと同じと見立てている。
func TestRender_MathNestedGroups(t *testing.T) {
	for _, tt := range []struct {
		name, in string
		want     []drawnMath
	}{
		{"折りたたみの中に 2 つ", "<details>\n\n$$a$$\n$$b$$\n\n</details>\n", []drawnMath{{"a", "default", ""}, {"b", "default", ""}}},
		{"セルの中に 2 つ", "<table><tr><td>\n\n$$a$$\n$$b$$\n\n</td></tr></table>\n", []drawnMath{{"a", "default", ""}, {"b", "default", ""}}},
		{"一番外側に 2 つ", "<details>\n\nx\n\n</details>\n\n$$a$$\n$$b$$\n", []drawnMath{{"a", "block", ""}, {"b", "block", ""}}},
		{"HTML のリストの中の p", "<ul><li><p>$$a$$</p></li></ul>\n", []drawnMath{{"a", "default", ""}}},
		{"リストの中の HTML の p", "- x\n\n  <p align=\"center\">$$a$$</p>\n", []drawnMath{{"a", "default", ""}}},
		{"セルの中の p", "<table><tr><td><p>$$a$$</p></td></tr></table>\n", []drawnMath{{"a", "default", ""}}},
		{"div の中の p", "<div><p>$$a$$</p></div>\n", []drawnMath{{"a", "block", ""}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if out, got := drawnMaths(t, tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %+v\nwant  %+v\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_MathNestedMark は、目印が既定の表示を変えないことと、偽装できないことを検証する（UT-205 ケース 73。根拠: MD-003, NFR-030 /
// IMP-116, IMP-120。BUG-159）。
func TestRender_MathNestedMark(t *testing.T) {
	const in = "- x\n\n  $$\n  \\{a\\}\n  $$\n\n<details>\n\n$$\\{b\\}$$\n\n</details>\n\n$$c$$\n"
	res, err := New().Render([]byte(in), Options{RefKey: mathKey})
	if err != nil {
		t.Fatal(err)
	}
	marked := regexp.MustCompile(`<span class="line-mark"[^>]*></span>| data-(?:display|math-github|tex-github|line)="[^"]*"`).ReplaceAllString(res.HTML, "")
	if plain := render(t, in); marked != plain {
		t.Errorf("目印のほかが、鍵の無い変換と違う\n%s\n%s", marked, plain)
	}

	for _, forged := range []string{
		`<div class="math-block" data-math-github="x">a</div>`,
		`<p data-math-github="` + mathKey + `:x">a</p>`,
		`<div class="math-block" data-display="flex">a</div>`,
	} {
		if got := texHTML(t, forged, mathKey); strings.Contains(got, "data-math-github") || strings.Contains(got, "data-display") {
			t.Errorf("%s の属性が残った\n出力: %s", forged, got)
		}
	}
}

// TestRender_MathNestedLinear は、数式の多い文書と深い入れ子で、時間が 2 乗に伸びないことを検証する（UT-205 ケース 74。根拠: NFR-010 /
// IMP-146。BUG-159）。
func TestRender_MathNestedLinear(t *testing.T) {
	n := longCount(20000)
	for _, tt := range []struct {
		name, in string
		want     int // data-display="default" の数。-1 は問わない
	}{
		{"リストの項目", strings.Repeat("- x\n\n  $$a$$\n\n", n), n},
		{"1 つの折りたたみの中", "<details>\n\n" + strings.Repeat("$$a$$\n\n", n) + "</details>\n", n},
		{"折りたたみを並べる", strings.Repeat("<details>\n\n$$a$$\n\n</details>\n\n", n), n},
		{"閉じ忘れた折りたたみ", strings.Repeat("<details>\n\n$$a$$\n\n", 400), 400},
		{"深い入れ子", strings.Repeat("<div>", 2000) + "\n\n$$a$$\n", -1},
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
			if got := strings.Count(res.HTML, `data-display="default"`); tt.want >= 0 && got != tt.want {
				t.Errorf("文の中に描くもの = %d 個, want %d", got, tt.want)
			}
		})
	}
}
