package renderer

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestRender_MathReference は、数式の中の文字参照（`&lt;` など）を文字に戻してから KaTeX へ渡すことを検証する（UT-205 ケース 75〜78。
// 根拠: MD-060 / IMP-113。BUG-163）。
//
// ケース 75 のうち、文の中とブロックの `&lt;`・`&gt;`・`&amp;` は、GitHub の公開ファイルで、解いた文字の数式になっていた形である。
func TestRender_MathReference(t *testing.T) {
	form := regexp.MustCompile(`<(?:span class="math-inline"|div class="math-block")[^>]*>([^<]*)</`)
	for _, tt := range []struct {
		name string
		in   string
		want []string // 数式ごとの、KaTeX へ渡す中身
	}{
		{"75 文の中", "$a &lt; b$ と $a &amp; b$ と $x &gt; 0$ と $a < b$", []string{"a < b", "a & b", "x > 0", "a < b"}},
		{"75 ブロック", "$$\na &lt; b\n$$\n\n> $$c &gt; d$$\n\n- $$e &lt; f$$", []string{"a < b", "c > d", "e < f"}},
		{"75 行列の区切り", "$$\n\\begin{matrix} a &amp; b \\\\ c &amp; d \\end{matrix}\n$$", []string{`\begin{matrix} a & b \\ c & d \end{matrix}`}},
		{"75 段落の途中の $$", "式は $$a &lt; b$$ です\n\n文\n$$c &lt; d$$\n続き\n\n$$e &lt; f$$\n$$g$$", []string{"a < b", "c < d", "e < f", "g"}},
		{"75 行をまたぐ", "$a &lt;\nb$", []string{"a <\nb"}},
		{"75 表のセル", "| 量 |\n| --- |\n| $a &lt; b$ |", []string{"a < b"}},
		{"75 数値の参照と名前の参照（未確認）", "$a &#60; b &#x3E; &alpha;$", []string{"a < b > α"}},

		{"76 \\ のエスケープは残す", `$\{x\} &lt; y\,z \\ w$`, []string{`\{x\} < y\,z \\ w`}},
		{"76 記号の & の \\ も残す（未確認）", `$A \&amp; B$`, []string{`A \& B`}},
		{"76 1 回だけ解く（未確認）", "$a &amp;lt; b$\n\n<p>$c &amp;lt; d$</p>", []string{"a &lt; b", "c &lt; d"}},
		{"76 参照でない &", `$a &b; c &lt d &= e$`, []string{`a &b; c &lt d &= e`}},
		{"76 参照で書いた $ は区切りにしない", `&#36;a と $b$`, []string{"b"}},

		{"77 バッククォートと math は書いたとおり（未確認）", "$`a &lt; b`$\n\n```math\nc &lt; d\n```", []string{"a &lt; b", "c &lt; d"}},
		{"77 解くと空白だけになる $$（未確認）", "$$&nbsp;$$\n\n文 $$&nbsp;$$ 文", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := texHTML(t, tt.in+"\n", mathKey)
			var got []string
			for _, m := range form.FindAllStringSubmatch(out, -1) {
				got = append(got, html.UnescapeString(m[1]))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %q、期待は %q\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_MathReferenceHeading は、見出しの中の数式の文字参照を、アウトラインの文字とアンカーでも解くことを検証する（UT-205
// ケース 78。根拠: MD-021, FR-040 / IMP-117。BUG-163）。
func TestRender_MathReferenceHeading(t *testing.T) {
	res, err := New().Render([]byte("## 式 $a &lt; b$ の話\n"), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	if len(res.Headings) != 1 || res.Headings[0].Text != "式 a < b の話" || !strings.HasSuffix(res.Headings[0].ID, "式-a--b-の話") {
		t.Errorf("見出し = %+v、期待は 式 a < b の話（アンカーは 式-a--b-の話）", res.Headings)
	}
}
