package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_MathTagCut は、開きと閉じの $ の間にタグの切れ目があるもの（中に閉じのタグがあるか、中で開いたタグを外で閉じるもの）を、
// 数式にせず、書いたとおりの文字とタグで出すことを検証する（UT-205 のケース 113・114。根拠: MD-060, IMP-113。BUG-216）。
//
// 「公開」は、GitHub のファイルの表示で、文字のまま出ることを確かめた形。
func TestRender_MathTagCut(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		// ケース 113: 1 行のもの
		{"113 要素の中から、次の要素の中へ（公開）", "<tt>$NAME</tt>, <tt>${NAME}</tt>\n", "<p><tt>$NAME</tt>, <tt>${NAME}</tt></p>\n"},
		{"113 要素の中から外へ（公開）", "<b>$</b> 3, to <b>$</b> 5\n", "<p><b>$</b> 3, to <b>$</b> 5</p>\n"},
		{"113 中で開いて、外で閉じる（公開）", "lemma “$”: <em>$</em>.\n", "<p>lemma “$”: <em>$</em>.</p>\n"},
		{"113 中で開いて、中で閉じる", "a $x <b>y</b> z$ c\n", "<p>a $x <b>y</b> z$ c</p>\n"},
		{"113 開きの無い閉じのタグ", "a $x</tt>y$ c\n", "<p>a $x</tt>y$ c</p>\n"},
		{"113 名前の大文字と小文字は同じ", "a $x<B>y$ c</b>\n", "<p>a $x<b>y$ c</b></p>\n"},
		{"113 属性のあるタグ", "a $x<span title=\"p > q\">y$ c</span>\n", "<p>a $x<span title=\"p &gt; q\">y$ c</span></p>\n"},
		{"113 見出し", "# <b>$x</b> y$ z\n", "<h1 id=\"user-content-x-y-z\"><b>$x</b> y$ z</h1>\n"},
		{"113 引用の中の項目", "> - <b>$x</b> y$ z\n", "<blockquote>\n<ul>\n<li><b>$x</b> y$ z</li>\n</ul>\n</blockquote>\n"},
		{"113 後ろの数式は、数式のまま", "<b>$5</b> と <b>$6</b> と $x$\n", "<p><b>$5</b> と <b>$6</b> と <span class=\"math-inline\">x</span></p>\n"},
		{"113 2 つ目の段落", "$x<y$\n\n<b>$x</b> y$ z\n", "<p><span class=\"math-inline\">x&lt;y</span></p>\n<p><b>$x</b> y$ z</p>\n"},

		// ケース 114: 行をまたぐもの
		{"114 閉じのタグが、次の行にある", "a $x <b>y$ c\nd</b>\n", "<p>a $x <b>y$ c\nd</b></p>\n"},
		{"114 行をまたいで書いた数式", "a $x <b>y\nz</b> w$ c\n", "<p>a $x <b>y\nz</b> w$ c</p>\n"},
		{"114 タグの中で行が変わる", "a $x <span\ntitle=\"p\">y</span> z$ c\n", "<p>a $x <span title=\"p\">y</span> z$ c</p>\n"},
		{"114 引用の中", "> a $x <b>y\n> z$ c</b>\n", "<blockquote>\n<p>a $x <b>y\nz$ c</b></p>\n</blockquote>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_MathNotTagCut は、タグに見えるだけの不等号や山括弧と、数式の外だけで開いて閉じるタグでは、今までどおり数式にすることを
// 検証する（UT-205 のケース 115・116。根拠: MD-060, IMP-113。BUG-216）。**上と対で書く**——上だけなら「< のある $…$ は、いつも文字に
// する」実装や、「同じ名前の閉じのタグが後ろにあれば文字にする」実装が通る。
func TestRender_MathNotTagCut(t *testing.T) {
	m := func(tex string) string { return "<span class=\"math-inline\">" + tex + "</span>" }
	for _, tt := range []struct{ name, in, want string }{
		// ケース 115: 閉じのタグが無い
		{"115 山括弧", "群 $G/<a>$ と $s^{<t>}$ と $a <b > c$\n", "<p>群 " + m("G/&lt;a&gt;") + " と " + m("s^{&lt;t&gt;}") + " と " + m("a &lt;b &gt; c") + "</p>\n"},
		{"115 不等号", "$x<y$ と $y>z$\n", "<p>" + m("x&lt;y") + " と " + m("y&gt;z") + "</p>\n"},
		{"115 <br>", "$a<br>b$\n", "<p>" + m("a&lt;br&gt;b") + "</p>\n"},
		{"115 閉じのタグの形でないもの", "$a </ b> c$ と $a </b/> c$ と $a </b c$\n", "<p>" + m("a &lt;/ b&gt; c") + " と " + m("a &lt;/b/&gt; c") + " と " + m("a &lt;/b c") + "</p>\n"},
		{"115 エスケープした <", "$a \\</b> c$\n", "<p>" + m("a \\&lt;/b&gt; c") + "</p>\n"},
		{"115 $$ で囲んだもの", "a $$x <b>y</b> z$$ c\n", "<p>a " + m("x &lt;b&gt;y&lt;/b&gt; z") + " c</p>\n"},
		{"115 バッククォートで囲んだもの", "a $`x</b>y`$ c\n", "<p>a " + m("x&lt;/b&gt;y") + " c</p>\n"},

		// ケース 116: 同じ名前の閉じのタグが、数式の中のものを閉じるのではない
		{"116 後ろのリンク", "$G/<a>$ は <a href=\"https://example.com/\">群</a>\n", "<p>" + m("G/&lt;a&gt;") + " は <a href=\"https://example.com/\">群</a></p>\n"},
		{"116 まわりの要素", "<b>値は $x$ と $y$</b>\n", "<p><b>値は " + m("x") + " と " + m("y") + "</b></p>\n"},
		{"116 後ろのコードの中", "$G/<a>$ と `</a>`\n", "<p>" + m("G/&lt;a&gt;") + " と <code>&lt;/a&gt;</code></p>\n"},
		{"116 次の段落", "$G/<a>$\n\n文</a>\n", "<p>" + m("G/&lt;a&gt;") + "</p>\n<p>文</a></p>\n"},
		{"116 隣のセル", "| $G/<a>$ | 文</a> |\n| --- | --- |\n", "<table>\n<thead>\n<tr>\n<th>" + m("G/&lt;a&gt;") + "</th>\n<th>文</a></th>\n</tr>\n</thead>\n</table>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestRender_MathTagCutLong は、タグをはさむ $…$ と、閉じの無い山括弧のある数式が並んでも、時間が長さの 2 乗に伸びないことを検証する
// （UT-205 のケース 117。根拠: NFR-011, IMP-113。BUG-216）。
func TestRender_MathTagCutLong(t *testing.T) {
	n := longCount(20000)
	var ticks strings.Builder // 長さがどれも違うので、どれも閉じられない
	for i := 1; i <= 300; i++ {
		ticks.WriteString(strings.Repeat("`", i) + " ")
	}
	for _, tt := range []struct {
		name, in string
		maths    int
	}{
		{"117 タグをはさむもの", strings.Repeat("<b>$x</b> y$ z ", n), 0},
		{"117 閉じの無い山括弧", strings.Repeat("$G/<a>$ ", n), n},
		{"117 行をまたぐもの", strings.Repeat("$x <b>y\nz</b> w$ c ", n), 0},
		{"117 開いたままのタグと閉じ", strings.Repeat("$<b>$ ", n) + strings.Repeat("</b>", n), 0},
		{"117 閉じの無いコードの記号", strings.Repeat("$<a>$ ", n) + ticks.String(), n},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := render(t, tt.in+"\n")
			if d := time.Since(start); d > longLimit(10*time.Second) {
				t.Errorf("%v かかった。2 乗に伸びていないか", d)
			}
			if c := strings.Count(got, `class="math-inline"`); c != tt.maths {
				t.Errorf("数式が %d 個, want %d", c, tt.maths)
			}
		})
	}
}
