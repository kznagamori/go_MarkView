package renderer

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestRender_MathGitHubRawTag は、Markdown の文の中に HTML で書いた em・b・a の中の数式に、GitHub が文字のまま出すという目印を付け、ほかの
// 要素と、要素の外の数式には付けないことを検証する（UT-205 ケース 79〜82。根拠: MD-003, MD-060 / IMP-146。BUG-164）。
//
// GitHub の公開ファイルの描画 2,812 個で、em の中は 2,324 か所（Markdown の斜体を含む）、b は 11 か所、行き先のある a は 15 か所とも文字、
// i・sub・strong・span の中は数式だった。「未確認」と書いたものは、公開ファイルに例が無い。
func TestRender_MathGitHubRawTag(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string // 数式ごとの GitHub の文字。空なら GitHub も数式
	}{
		// ケース 79: em・b・a の中
		{"em", "<em>Let $x$ be</em> a", []string{"$x$"}},
		{"b", "文 <b>$x$</b>", []string{"$x$"}},
		{"属性のある b", `an <b style="color:red">open ball $x$</b>`, []string{"$x$"}},
		{"行き先のある a", `the <a href="https://example.com/">$k$-th value</a>`, []string{"$k$"}},
		{"相対の行き先", `the <a href="docs/a.md" title="t">model of $k$</a>`, []string{"$k$"}},
		{"目印の a（未確認）", `the <a name="k">$k$ value</a>`, []string{"$k$"}},
		{"大文字（未確認）", "文 <B>$x$</B> <Em>$y$</eM>", []string{"$x$", "$y$"}},
		{"行をまたぐ", "Figure: <em>the matrix\n$A$ and\n$B$.</em> $C$", []string{"$A$", "$B$", ""}},
		{"中にほかの要素", "<em>a <strong>b $x$</strong> **$y$** <span>$z$</span></em>", []string{"$x$", "$y$", "$z$"}},
		{"外にほかの要素", "**a <b>$x$</b> $y$** <sub><em>$z$</em></sub>", []string{"$x$", "", "$z$"}},
		{"重ねて書いたもの", "<b><em>$x$</em> $y$</b> $z$", []string{"$x$", "$y$", ""}},
		{"同じ要素を重ねたもの（未確認）", "<b><b>$x$</b> $y$</b> $z$ <em><em>$a$</em> $b$</em> $c$", []string{"$x$", "$y$", "", "$a$", "$b$", ""}},
		{"/ で終わる開きのタグ（未確認）", "文 <b/>$x$</b> $y$", []string{"$x$", ""}},
		{"リスト・見出し・セル・引用", "- <b>$a$</b>\n\n## 式 <em>$b$</em>\n\n|x|y|\n|-|-|\n|<b>$c$</b>|$d$|\n\n> 文 <em>$e$</em>\n", []string{"$a$", "$b$", "$c$", "", "$e$"}},
		{"$$ の書き方", "point <b>$$\\lambda$$, </b> $$b$$", []string{`$$\lambda$$`, ""}},
		{"エスケープと文字参照", `文 <b>$\{a &lt; b\}$</b>`, []string{"${a < b}$"}},

		// ケース 80: 付けないもの
		{"ほかの要素", "<i>$a$</i> <strong>$b$</strong> <sub>$c$</sub> <span>$d$</span>", []string{"", "", "", ""}},
		{"名前の頭が同じ要素（未確認）", "文<br>$a$ <bdi>$b$</bdi> <abbr>$c$</abbr> <embed>$d$", []string{"", "", "", ""}},
		{"閉じた後ろ", "<b>a</b> $x$ <em>b</em> $y$ <a href=\"x.md\">c</a> $z$", []string{"", "", ""}},
		{"行き先の無い a と、落ちる行き先（未確認）", `<a>$a$</a> <a href="javascript:alert(1)">$b$</a>`, []string{"", ""}},
		{"注釈・コード・エスケープの中のタグ", "文 <!-- <b> --> $a$ `<b>` $b$ \\<b> $c$ &lt;b> $d$", []string{"", "", "", ""}},
		{"属性の値の中のタグ", `文 <span title="<b>">$a$</span>`, []string{""}},
		{"バッククォートで囲んだ書き方", "<em>number $`a`$</em> <b>$`b`$</b>", []string{"", ""}},

		// ケース 81: 閉じ忘れと、食い違った入れ子
		{"見出しで開いたままの目印", "# <a name=\"x\"/>The Model\n\nthe notion of $a$ for", []string{""}},
		{"閉じ忘れた段落の中だけ（未確認）", "文 <b>a $x$\n\n文 $y$\n\n- $z$", []string{"$x$", "", ""}},
		{"閉じ忘れたセルの中だけ（未確認）", "|x|y|\n|-|-|\n|<b>$c$|$d$|", []string{"$c$", ""}},
		{"開いていないものを閉じる（未確認）", "文</b> <b>$x$</b> $y$", []string{"$x$", ""}},
		{"Markdown の斜体と食い違う（未確認）", "*a <b>c* $x$</b> $y$", []string{"$x$", ""}},
		{"a の中で a を開く（未確認）", `<a href="x.md">a <a name="y">$x$</a> $y$`, []string{"$x$", ""}},
		{"a の中の Markdown のリンク（未確認）", `<a href="x.md">a $x$ [b](y.md) $y$</a>`, []string{"$x$", ""}},
		{"a の中の自動リンク（未確認）", `<a href="x.md">a $x$ <https://example.com/> $y$</a>`, []string{"$x$", ""}},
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

// TestRender_MathGitHubRawTagDisplay は、自分の行だけの $$…$$ が em の中にあるとき、既定の表示の置き方を変えずに、目印だけを付ける
// ことを検証する（UT-205 ケース 82。根拠: MD-060 / IMP-146）。
func TestRender_MathGitHubRawTagDisplay(t *testing.T) {
	res, err := New().Render([]byte("文 <em>注\n$$a$$\nの式</em>\n"), Options{RefKey: mathKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	for _, want := range []string{`data-display="default"`, `data-math-github="` + mathKey + `:$$a$$"`, ">a</span>"} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("%s が無い\n出力: %s", want, res.HTML)
		}
	}
}

// TestRender_MathGitHubRawTagLong は、要素と数式を多く並べても、時間が 2 乗に伸びないことを検証する（UT-205 ケース 83。根拠: NFR-010 /
// IMP-146）。
func TestRender_MathGitHubRawTagLong(t *testing.T) {
	n := longCount(40000)
	tests := []struct {
		name, in string
		want     int // 目印の数
	}{
		{"閉じたもの", strings.Repeat("<b>$a$</b> $b$ ", n), n},
		{"閉じ忘れたもの", strings.Repeat("<b>$a$ ", n), n},
		{"閉じ忘れた a", strings.Repeat(`<a href="x">$a$ `, n), n},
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
			if got := strings.Count(res.HTML, attrDataMathGitHub+`="`); got != tt.want {
				t.Errorf("目印 = %d 個, want %d", got, tt.want)
			}
		})
	}
}
