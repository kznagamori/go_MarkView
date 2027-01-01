package renderer

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// mathTeX は、出力の中の数式（文の中のものとブロック）の中身を、順に返す。
func mathTeX(out string) []string {
	var got []string
	for _, m := range regexp.MustCompile(`<(?:span|div) class="math-(?:inline|block)"[^>]*>([^<]*)</`).FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	return got
}

// TestRender_MathOpenCode は、前のブロックで開いた code と pre が、空行をまたいで後ろのブロックで閉じるとき、間の $ を数式の区切りに
// しないことと、閉じのタグが無いときに、ブラウザが閉じる所まで文字にすることを検証する（UT-205 ケース 89〜91・93。根拠: MD-060 /
// IMP-113。BUG-166, BUG-169）。
//
// 「未確認」と書いたもののほかは、GitHub の公開ファイルで、そのとおりの文字で出ていた形である（4 個のファイルの 9 か所）。
func TestRender_MathOpenCode(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		want  string   // 出力に含まれるもの
		maths []string // 数式の中身
	}{
		// ケース 89: 開いた後、閉じるまで
		{"空行で切れたもの", "<div><pre><code>$a$\n\n$$b$$ と $c$</code></pre></div>\n\n後 $d$", "$$b$$ と $c$</code></pre></div>", []string{"d"}},
		{"段落のタグの次の行の pre", "<p>x</p>\n<pre><code>$n$\n\n$$\\sum$$</code></pre>\n<blockquote>\n<p>y</p>\n</blockquote>\n\n$d$", "$$\\sum$$</code></pre>", []string{"d"}},
		{"間に段落がいくつかあるもの", "<div class=\"x\"><pre><code>a\n\nb $c$\n\nd <span>$</span><i>e</i><span>$</span>\n\n$f$ \n</code></pre>\n</div>\n\n$g$", "<span>$</span><i>e</i><span>$</span>", []string{"g"}},
		{"閉じた後ろの文字（未確認）", "<div><pre><code>a\n\n$b$</code></pre> $c$\n</div>", "$b$</code></pre>", []string{"c"}},
		{"また開いて、また閉じる（未確認）", "<div><pre><code>a\n\n$b$</code></pre> $c$ <pre><code>$d$\n\n$e$</code></pre></div>\n\n$f$", "$e$</code></pre>", []string{"c", "f"}},
		{"段落の全体（未確認）", "<div><pre><code>\n\n$$b$$\n\n$$\nc\n$$\n\n</code></pre></div>\n\n$$d$$", "$$b$$", []string{"d"}},
		{"code だけ（未確認）", "<div><code>\n\n$a$\n\n</code></div>\n\n$b$", "$a$", []string{"b"}},
		{"pre だけと、大文字（未確認）", "<div><PRE>\n\n$a$\n\n</Pre></div>\n\n$b$", "$a$", []string{"b"}},
		{"code の閉じと pre の閉じの間（未確認）", "<div><pre><code>x\n\n$a$</code> $b$</pre></div>\n\n$c$", "$a$</code> $b$</pre>", []string{"c"}},
		{"重なるもの（未確認）", "<div><pre>\n\n<div><code>\n\n$a$\n\n</code></div>\n\n$b$\n\n</pre></div>\n\n$c$", "$b$", []string{"c"}},
		{"余分な閉じの後ろで開いたもの（未確認）", "<div></code></pre><code>x\n\n$a$</code></div>\n\n$b$", "$a$</code>", []string{"b"}},
		{"リスト・引用・セル（未確認）", "<div><code>\n\n- $b$\n\n> $c$\n\n|x|\n|-|\n|$d$|\n\n</code></div>\n\n$e$", ">$d$</td>", []string{"e"}},
		{"文の中で開いたもの（未確認）", "文 <code>$a$\n\n$b$</code> と $c$", "$b$</code>", []string{"c"}},
		{"バッククォートで囲んだ書き方（未確認）", "<div><code>\n\n$`a`$ $`b`$\n\n</code></div>", "$<code>a</code>$ $<code>b</code>$", nil},

		// ケース 90: 閉じのタグが無い code。文書の終わりまで続く（4.239.0。BUG-169。4.238.0 までは、後ろを数式にしていた）
		{"段落で閉じ忘れた code", "文 <code> と\n\n$a$\n\n- $b$\n\n$$c$$", ">$a$</p>", nil},
		{"項目で閉じ忘れた code", "- 文 <code> と\n\n後 $a$\n\n$$\nb\n$$", "後 $a$", nil},
		{"HTML のブロックで閉じ忘れた code と pre（未確認）", "<div><pre><code>x\n\n$a$\n\n後 $b$", "後 $b$", nil},
		{"外の要素だけを閉じた code（未確認）", "<div><code>x</div>\n\n$a$\n\n<pre><code>y</pre>\n\n$b$", "$b$", nil},
		{"閉じのタグの形の文字（未確認）", "<div><code>x\n\n$a$ `</code>` \\</code> <!-- </code> -->\n\n$b$", "$b$", nil},
		{"別の code の閉じと、名前の違う閉じ（未確認）", "<div><code>x\n\n$a$ <code>y</code> </pre>\n\n$b$", "$b$", nil},
		{"開きのタグの形の文字", "`<code>` \\<code> <!-- <code> --> $a$\n\n$b$ </code> $c$", "", []string{"a", "b", "c"}},
		{"同じブロックで閉じたもの", "<div><pre><code>$x$</code></pre></div>\n\n$a$\n\n<div><pre><code>$y$</code></pre></div>", "", []string{"a"}},
		{"閉じ忘れより前と、余分な閉じの後ろ", "<div></code></div>\n\n$a$\n\n<div><code></div>", "", []string{"a"}},

		{"文字で出すタグの後ろ（未確認）", "<div><textarea>\n\n文 <code> と\n\n$a$", ">$a$</p>", nil},
		{"脚注の中身は、文書の終わりにある（未確認）", "文[^1] $a$\n\n[^1]: 注 $b$\n\n後 $c$ <code> と\n\n$d$", "注 $b$", []string{"a", "c"}},

		// ケース 93: 閉じのタグが無い pre。外の要素の終わりで閉じる（4.239.0。BUG-169）
		{"段落で閉じ忘れた pre", "文 <pre> と\n\n$a$\n\n- $b$", ">$a$</p>", nil},
		{"項目で閉じ忘れた pre", "- 文 <pre> と $a$\n- $b$\n\n後 $c$", "と $a$", []string{"b", "c"}},
		{"見出しで閉じ忘れた pre（絵文字で確かめた）", "# 文 <pre> と\n\n$a$", "", []string{"a"}},
		{"引用で閉じ忘れた pre（未確認）", "> 文 <pre> と\n>\n> $a$\n\n$b$", ">$a$</p>", []string{"b"}},
		{"div で閉じた pre（未確認）", "<div><pre>x</div>\n\n$a$", "", []string{"a"}},
		{"HTML の表のセルで閉じ忘れたもの", "<table><tr><td><pre><code>\nx\n</td></tr></table>\n\n$a$", "", []string{"a"}},
		{"表のセルで閉じ忘れたもの（絵文字で確かめた）", "|x|y|\n|-|-|\n|<code><pre>z|$a$|\n\n$b$ </code> $c$", "", []string{"a", "b", "c"}},

		// ケース 94: 見出しの中は、外の code と pre に関わらず数式（4.239.0。BUG-169）
		{"見出し", "文 <pre> と\n\n## $a$\n\n$b$", ">$b$</p>", []string{"a"}},
		{"code の中の見出しと、下線の見出し（絵文字で確かめた）", "<div><code>\n\n# *$a$*\n\n$b$\n===\n\n$c$\n\n</code></div>", ">$c$</p>", []string{"a", "b"}},
		{"生 HTML の見出しの中の段落（未確認）", "<div><code><h2>\n\n$a$\n\n</h2>\n\n$b$\n\n</code></div>", ">$b$</p>", []string{"a"}},
		{"見出しの中で開いた code（未確認）", "文 <pre> と\n\n# $a$ <code>$b$</code> $c$", "<code>$b$</code>", []string{"a", "c"}},

		// ケース 91: 前処理で行が動く文書
		{"Front Matter の後ろ", "---\nt: 1\n---\n<div><code>x\n\n$a$</code></div>\n\n$b$", "$a$</code></div>", []string{"b"}},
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
			if got := mathTeX(res.HTML); !slices.Equal(got, tt.maths) {
				t.Errorf("数式 = %q, want %q\n出力: %s", got, tt.maths, res.HTML)
			}
			if want := len(tt.maths) > 0; res.NeedsKaTeX != want {
				t.Errorf("NeedsKaTeX = %v, want %v", res.NeedsKaTeX, want)
			}
		})
	}
}

// TestRender_MathOpenCodeLong は、ブロックをまたぐ code を多く並べても、時間が 2 乗に伸びないことを検証する（UT-205 ケース 92。
// 根拠: NFR-010 / IMP-113）。
func TestRender_MathOpenCodeLong(t *testing.T) {
	n := longCount(10000)
	tests := []struct {
		name, in string
		want     int // 数式の数
	}{
		{"閉じたもの", strings.Repeat("<div><code>x\n\n$a$</code></div>\n\n$b$\n\n", n), n},
		{"入れ子が深すぎて、木にできないもの", strings.Repeat("<div><code>x\n\n$a$\n\n", n), n},
		{"code だけを閉じ忘れたもの", strings.Repeat("x <code>y\n\n$a$\n\n", 200), 0},
		{"項目ごとの閉じ忘れ", strings.Repeat("- <pre>x\n\n  後\n", n) + "\n後 $a$", 1},
		{"1 つの範囲に多くの $", "<div><code>x\n\n" + strings.Repeat("$a$ ", n) + "\n\n</code></div>", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			res, err := New().Render([]byte(tt.in), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった", d)
			}
			if got := len(mathTeX(res.HTML)); got != tt.want {
				t.Errorf("数式 = %d 個, want %d", got, tt.want)
			}
		})
	}
}
