package renderer

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// mathSpans は、出力の中でインラインの数式になった中身を順に返す。
func mathSpans(html string) []string {
	var got []string
	for _, m := range regexp.MustCompile(`<span class="math-inline">([^<]*)</span>`).FindAllStringSubmatch(html, -1) {
		got = append(got, m[1])
	}
	return got
}

// TestRender_MathDollarRule は、どの $ を数式の区切りとみなすかを検証する（UT-205 ケース 11〜16・19。
// 根拠: MD-060 / IMP-113。BUG-142）。
//
// 文字のままにするものの例は、どれも GitHub の公開ファイルで、書いたとおりに出ていた形である。
func TestRender_MathDollarRule(t *testing.T) {
	tests := []struct {
		name string
		in   string
		math []string // 数式になる中身。無ければすべて文字のまま
		text string   // 出力に、このまま残っているべき文字
	}{
		// ケース 11: 閉じの $ の直後が _ ・英字・数字
		{"変数の名前", "$_GET,$_POST,$_COOKIE和$_REQUEST", nil, "$_GET,$_POST,$_COOKIE和$_REQUEST"},
		{"シェルの変数", "$HOME/bin:$PATH を足す", nil, "$HOME/bin:$PATH を足す"},
		{"直後が英字", "a $k$NN graph", nil, "a $k$NN graph"},
		{"直後が大文字", "a $k$Z", nil, "a $k$Z"},
		{"エスケープした _", `$\_GET,$\_POST,$\_COOKIE和$\_REQUEST`, nil, "$_GET,$_POST,$_COOKIE和$_REQUEST"},

		// ケース 12: 金額
		{"金額の範囲", "it costs $5-$10 now", nil, "it costs $5-$10 now"},
		{"括弧の中の金額", "$9.70 per month ($116 annually)", nil, "$9.70 per month ($116 annually)"},
		{"直後が 0", "$1-$0", nil, "$1-$0"},
		{"直後が 9", "$1-$9", nil, "$1-$9"},

		// ケース 13: 閉じられない $ は文字にして、次の $ から見直す
		{"金額の後ろの数式", "$5 and $x$", []string{"x"}, "$5 and "},
		{"変数の後ろの数式", "$HOME,$x$ です", []string{"x"}, "$HOME,"},
		{"空白の後ろの $ の先", "$a $b$ c", []string{"b"}, "$a "},

		// ケース 19: エスケープした $ は、書き手が文字と決めた $ であり、数式を閉じない
		{"エスケープした $ の後ろが空白", `costs $5 or 5\$ today`, nil, "costs $5 or 5$ today"},
		{"エスケープした $ の後ろの数式", `$5\$, $x$`, []string{"x"}, "$5$, "},
		{"\\ で終わる数式", `$a\\$ b`, []string{`a\\`}, " b"},

		// ケース 14: 直後が英数字と _ でなければ数式（どれも実物で数式になっていた隣）
		{"直後が日本語", "変数 $x$は", []string{"x"}, "は"},
		{"直後が全角の記号", "変数 $x$、$y$。", []string{"x", "y"}, "。"},
		{"直後が ASCII の記号", "$a$, $b$. $c$) $d$-names $e$: $f$; $g$'s", []string{"a", "b", "c", "d", "e", "f", "g"}, "-names"},
		{"行の終わり", "$a$\n$b$", []string{"a", "b"}, ""},

		// ケース 15: 続けて書いた数式（区切りの $ が並ぶ。4.86.0）
		{"続けて書いた数式", "$x$$y$", []string{"x", "y"}, ""},

		// ケース 16: 開きの直前は見ない（書き手が数式のつもりで書いたもの。GitHub は文字のまま出す）
		{"直前が日本語", "関数$f(x)$は", []string{"f(x)"}, "関数"},
		{"斜体の中", "*Let $x$ be*", []string{"x"}, "<em>Let "},
		{"直前が英字", "ERL-Re$^2$: x", []string{"^2"}, "ERL-Re"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := mathSpans(res.HTML); !slices.Equal(got, tt.math) {
				t.Errorf("数式 = %q, want %q\n出力: %s", got, tt.math, res.HTML)
			}
			if !strings.Contains(res.HTML, tt.text) {
				t.Errorf("出力に %q が無い\n出力: %s", tt.text, res.HTML)
			}
			// 数式が無ければ KaTeX を読み込まない（MD-061, NFR-013）
			if res.NeedsKaTeX != (tt.math != nil) {
				t.Errorf("NeedsKaTeX = %v\n出力: %s", res.NeedsKaTeX, res.HTML)
			}
		})
	}
}

// TestRender_MathDollarHeading は、見出しの中の数式でない $ が、アウトラインとアンカーに書いたとおりの文字で
// 出ることを検証する（UT-205 ケース 17。根拠: MD-060, MD-021, FR-040）。
func TestRender_MathDollarHeading(t *testing.T) {
	res, err := New().Render([]byte("## $_GET,$_POST の違い"), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	if len(res.Headings) != 1 {
		t.Fatalf("見出しの数 = %d, want 1", len(res.Headings))
	}
	if got, want := res.Headings[0].Text, "$_GET,$_POST の違い"; got != want {
		t.Errorf("見出しの文字 = %q, want %q", got, want)
	}
	if want := `id="user-content-_get_post-の違い"`; !strings.Contains(res.HTML, want) {
		t.Errorf("出力に %s が無い\n出力: %s", want, res.HTML)
	}
}

// TestRender_MathDollarLongLine は、閉じられない $ の並んだ長い 1 行でも、時間が長さの 2 乗に伸びないことを
// 検証する（UT-205 ケース 18。根拠: IMP-113, NFR-010）。
//
// 1 つの $ ごとに行の終わりまで見に行く書き方だと、20 万個で 200 億回になり、テストの時間の上限を超える。
func TestRender_MathDollarLongLine(t *testing.T) {
	n := longCount(200_000)
	for _, unit := range []string{"$a ", "$a,"} {
		t.Run(fmt.Sprintf("%q", unit), func(t *testing.T) {
			res, err := New().Render([]byte(strings.Repeat(unit, n)), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := strings.Count(res.HTML, "$a"); got != n {
				t.Errorf("文字のまま残った $a = %d, want %d", got, n)
			}
			if res.NeedsKaTeX {
				t.Error("数式が無いのに NeedsKaTeX が true")
			}
		})
	}
}
