package renderer

import (
	"slices"
	"strings"
	"testing"
)

// TestRender_MathCode は、$`…`$ と書いた数式（GitHub の公式の書き方の 1 つ）で、バッククォートの中身だけを数式に渡すことを検証する
// （UT-205 ケース 30〜35。根拠: MD-060 / IMP-113。BUG-144）。
//
// 数式にする例は、ケース 34 を除いて、GitHub の公開ファイルで数式になっていた形である（2,977 か所すべてが数式）。
func TestRender_MathCode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		math []string // 数式になる中身。無ければすべて文字とコードのまま
		want string   // 出力に、このまま残っているべき文字
	}{
		// ケース 30: 中身だけを、書いたとおりに渡す（記号・エスケープ・$ を解釈しない）
		{"中身だけ", "式は $`x_1 + x_2 = y_1`$ です", []string{"x_1 + x_2 = y_1"}, "</span> です"},
		{"エスケープ", "$`\\{a\\}\\,\\_b*c*`$", []string{`\{a\}\,\_b*c*`}, ""},
		{"中に $", "$`\\sqrt{\\$4}`$ と $`x`$", []string{`\sqrt{\$4}`, "x"}, " と "},
		{"比較の記号", "$`0<a & b`$", []string{"0&lt;a &amp; b"}, ""},

		// ケース 31: 前後の文字と、まわりの修飾を見ない（$…$ と違い、英数字が続いても数式）
		{"日本語の間", "関数$`f(x)`$は、$`g`$。「$`h`$」", []string{"f(x)", "g", "h"}, "関数"},
		{"英数字が続く", "the $`i`$th and $`x`$2", []string{"i", "x"}, "</span>th and "},
		{"記号の間", "-$`a`$- ($`b`$) /$`c`$/", []string{"a", "b", "c"}, "</span>- ("},
		{"太字の中", "**表$`H`$.** **$`k`$**", []string{"H", "k"}, "<strong>表"},
		{"見出しと表", "# 式 $`a_1`$ の\n\n|x|\n|-|\n|$`b`$|\n", []string{"a_1", "b"}, "<td>"},

		// ケース 32: 改行をはさむものは、改行を空白にする。引用の記号は中身に入れない
		{"改行", "$`a_i +\nb_j`$.", []string{"a_i + b_j"}, "</span>."},
		{"引用の中の改行", "> 式 $`a_i +\n> b_j`$ です", []string{"a_i + b_j"}, "</span> です"},

		// ケース 33: 中身の両端の空白は、コードと同じく 1 つずつ落とす
		{"両端の空白", "$` and `$", []string{"and"}, ""},

		// ケース 34: ``…`` で囲んだもの（コードの書き方からの見立て。公開ファイルに例が無い）
		{"2 つのバッククォート", "$``a`b``$ です", []string{"a`b"}, "</span> です"},

		// ケース 35: 数式ではないもの
		{"閉じの $ が無い", "$`a` と $`b`,", nil, "$<code>a</code> と $<code>b</code>,"},
		{"$ のコードにはさまれた文字", "`$`x`$`", nil, "<code>$</code>x<code>$</code>"},
		{"エスケープした $", "\\$`x`$ と $`y`\\$", nil, "$<code>x</code>$ と $<code>y</code>$"},
		{"片方の端だけがコード", "$`x` y$ です", []string{"`x` y"}, "</span> です"}, // $…$ として読む（4.204.0 までと同じ）
		{"空のもの", "$` `$ です", nil, "$<code> </code>$ です"},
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
			if !strings.Contains(res.HTML, tt.want) {
				t.Errorf("出力に %q が無い\n出力: %s", tt.want, res.HTML)
			}
			if res.NeedsKaTeX != (tt.math != nil) { // 数式が無ければ KaTeX を読み込まない（MD-061, NFR-013）
				t.Errorf("NeedsKaTeX = %v\n出力: %s", res.NeedsKaTeX, res.HTML)
			}
		})
	}
}

// TestRender_MathCodeHeading は、見出しに書いた $`…`$ が、アウトラインに中身だけで出て、アンカーが GitHub と同じになることを
// 検証する（UT-205 ケース 36。根拠: MD-021, FR-040 / IMP-117。BUG-144）。
func TestRender_MathCodeHeading(t *testing.T) {
	res, err := New().Render([]byte("## 式 $`a_1 + b`$ の話"), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	if len(res.Headings) != 1 || res.Headings[0].Text != "式 a_1 + b の話" {
		t.Errorf("見出し = %+v, want 式 a_1 + b の話", res.Headings)
	}
	if want := `id="user-content-式-a_1--b-の話"`; !strings.Contains(res.HTML, want) {
		t.Errorf("出力に %s が無い\n出力: %s", want, res.HTML)
	}
}

// TestRender_MathCodeLongLine は、$ とバッククォートの並んだ長い 1 行でも、時間が長さの 2 乗に伸びないことを検証する
// （UT-205 ケース 37。根拠: IMP-113, NFR-010。BUG-144）。
func TestRender_MathCodeLongLine(t *testing.T) {
	n := longCount(100_000)
	for _, tt := range []struct {
		name, in string
		math     int
	}{
		{"閉じの $ が無い", strings.Repeat("$`a` ", n), 0},
		{"バッククォートの組がずれる", strings.Repeat("$`a ", n), 0},
		{"数式", strings.Repeat("$`a`$は", n), n},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := len(mathSpans(res.HTML)); got != tt.math {
				t.Errorf("数式の数 = %d, want %d", got, tt.math)
			}
		})
	}
}
