package renderer

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// mathInlineTeX は、出力の中のインラインの数式の中身を、順に返す。
func mathInlineTeX(out string) []string {
	var got []string
	for _, m := range regexp.MustCompile(`<span class="math-inline"[^>]*>([^<]*)</span>`).FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	return got
}

// TestRender_MathRawCode は、Markdown の文の中に HTML のタグで書いた code と pre の中の $ を、数式の区切りにしないことを検証する
// （UT-205 ケース 84〜86。根拠: MD-060 / IMP-113。BUG-165）。
//
// 例は、「未確認」と書いたもののほかは、GitHub の公開ファイルで、そのとおりの文字で出ていた形である（code の中の 127 か所と、2 つの
// code をまたいだ 173 か所）。
func TestRender_MathRawCode(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		want  string   // 出力に含まれるもの
		maths []string // 数式の中身
	}{
		// ケース 84: code と pre の中
		{"code", "文 <code>$a$</code> 文 $b$", "<code>$a$</code>", []string{"b"}},
		{"属性と大文字（未確認）", `文 <CODE class="x">$a$</Code> 文`, "$a$</code>", nil},
		{"$$ と前後の文字", "文 <code>$$a$$</code> <code>x = $b$ + 1</code>", "<code>$$a$$</code> <code>x = $b$ + 1</code>", nil},
		{"行をまたぐ", "文 <code>$a\n= b$ $c$</code> 文", "<code>$a\n= b$ $c$</code>", nil},
		{"中にほかの要素", "文 <code><b>$a$</b> **$b$**</code>", "<code><b>$a$</b> <strong>$b$</strong></code>", nil},
		{"外にほかの要素", "**文 <code>$a$</code>** [<code>$b$</code>](x.md) $c$", "<code>$a$</code></strong>", []string{"c"}},
		{"リスト・セル・引用", "- <code>$a$</code>\n\n|x|y|\n|-|-|\n|<code>$b$</code>|$c$|\n\n> <b>x</b> <code>$d$</code>\n", "<code>$b$</code></td>", []string{"c"}},
		{"重ねたもの（未確認）", "文 <code><code>$a$</code> $b$</code> $c$", "$a$</code> $b$</code>", []string{"c"}},
		{"pre（未確認）", "文 <pre>$a$</pre> $b$", "<pre>$a$</pre>", []string{"b"}},
		{"エスケープしたバッククォート", "文 <code>$\\`a\\`$</code> 文", "<code>$`a`$</code>", nil},
		{"バッククォートで囲んだ書き方（未確認）", "文 <code>$`a`$</code> 文", "<code>$<code>a</code>$</code>", nil},

		// ケース 85: 2 つの code をまたぐものと、外で開いて中で閉じるもの
		{"2 つの code", "use <code>$</code> and <code>$</code> for $a$", "<code>$</code> and <code>$</code>", []string{"a"}},
		{"2 つの code と $$", "use <code>$$</code> and <code>$$</code>.", "<code>$$</code> and <code>$$</code>", nil},
		{"文字参照のバッククォート", "(<code>$&#x0060;</code>) and end with (<code>&#x0060;$</code>).", "(<code>$`</code>) and end with (<code>`$</code>)", nil},
		{"改行をはさむ 2 つの code", "use <code>a $</code>, or a\nfunction <code>$</code> x", "<code>a $</code>, or a\nfunction <code>$</code>", nil},
		{"外から中へ", "to insert $, input it twice <code>$$</code>.", "$, input it twice <code>$$</code>", nil},
		{"外から中へ 1 つ（未確認）", "文 $a <code>b$</code> 文 $c$", "$a <code>b$</code>", []string{"c"}},
		{"外から中へ $$（未確認）", "文 $$a <code>b$$</code> 文", "$$a <code>b$$</code>", nil},
		{"外から中へ 行をまたぐ（未確認）", "文 $a\n<code>b$</code> 文", "$a\n<code>b$</code>", nil},
		{"中で開いて閉じる（未確認）", "文 $a <code>b</code> c$ と $$d <PRE>e</PRE>$$ 文", "$a <code>b</code> c$ と $$d <pre>e</pre>$$", nil},
		{"段落の全体（未確認）", "$$\na <code>b</code>\n$$", "$$\na <code>b</code>\n$$", nil},

		// ケース 86: 数式のままのもの
		{"閉じた後ろ", "<code>a</code> $a$ <b><code>x</code></b> $b$", "", []string{"a", "b"}},
		{"閉じ忘れた段落の次（4.239.0。BUG-169）", "文 <code>$a$\n\n文 $b$\n\n- $c$", "", nil},
		{"閉じ忘れたセルの次（未確認）", "|x|y|\n|-|-|\n|<code>$a$|$b$|", "", []string{"b"}},
		{"開いていないものを閉じる（未確認）", "文</code> $a$ <code>$b$</code> $c$", "", []string{"a", "c"}},
		{"ほかの要素（未確認）", "<kbd>$a$</kbd> <samp>$b$</samp> <var>$c$</var>", "", []string{"a", "b", "c"}},
		{"tt は code と違う（4.279.0。BUG-205）", "a <tt>$a$</tt>\n\n<div><tt>\n\n$b$\n\n</tt></div>", "", []string{"a", "b"}},
		{"名前の頭が同じタグ（未確認）", "<codex>$a$</codex> <prefix>$b$</prefix>", "", []string{"a", "b"}},
		{"注釈・コード・エスケープ・属性の値の中のタグ", "文 <!-- <code> --> $a$ `<code>` $b$ \\<code> $c$ <span title=\"<code>\">$d$</span>", "", []string{"a", "b", "c", "d"}},
		{"不等号", "文 $a<b$ と $c <code$", "", []string{"a&lt;b", "c &lt;code"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if !strings.Contains(res.HTML, tt.want) {
				t.Errorf("%s が無い\n出力: %s", tt.want, res.HTML)
			}
			if got := mathInlineTeX(res.HTML); !slices.Equal(got, tt.maths) {
				t.Errorf("数式 = %q, want %q\n出力: %s", got, tt.maths, res.HTML)
			}
			if want := len(tt.maths) > 0; res.NeedsKaTeX != want {
				t.Errorf("NeedsKaTeX = %v, want %v", res.NeedsKaTeX, want)
			}
		})
	}
}

// TestRender_MathRawCodeHeading は、見出しの中の code の $ が、アウトラインの文字とアンカーにも書いたとおりに出ることを検証する
// （UT-205 ケース 87。根拠: IMP-117 / IMP-113）。
func TestRender_MathRawCodeHeading(t *testing.T) {
	res, err := New().Render([]byte("## 式 <code>$a_1$</code> の話\n"), Options{RefKey: mathKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	if len(res.Headings) != 1 || res.Headings[0].Text != "式 $a_1$ の話" || res.Headings[0].ID != "user-content-式-a_1-の話" {
		t.Errorf("Headings = %+v", res.Headings)
	}
}

// TestRender_MathRawCodeLong は、code と数式を多く並べても、時間が 2 乗に伸びないことを検証する（UT-205 ケース 88。根拠: NFR-010 /
// IMP-113）。
func TestRender_MathRawCodeLong(t *testing.T) {
	n := longCount(40000)
	tests := []struct {
		name, in string
		want     int // 数式の数
	}{
		{"閉じたもの", strings.Repeat("<code>$a$</code> $b$ ", n), n},
		{"閉じ忘れたもの", strings.Repeat("<code>$a$ ", n), 0},
		{"外から中へ", strings.Repeat("$a <code>$</code> ", n), 0},
		{"外から中へ 行をまたぐ", strings.Repeat("$a\n<code>$</code> ", n), 0},
		{"1 つの数式の中のタグ", "$a " + strings.Repeat("<code></code>", n) + "$", 0},
		{"閉じの > の無いタグの形", "$a " + strings.Repeat("<code ", n) + "b$", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			res, err := New().Render([]byte("文 "+tt.in), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった", d)
			}
			if got := strings.Count(res.HTML, `<span class="math-inline"`); got != tt.want {
				t.Errorf("数式 = %d 個, want %d", got, tt.want)
			}
		})
	}
}
