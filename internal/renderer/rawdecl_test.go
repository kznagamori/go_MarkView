package renderer

import (
	"slices"
	"strings"
	"testing"
)

// 本ファイルは、文の途中に書いた宣言（`<!DOCTYPE>`）を、GitHub と同じ決まりで文字とタグに分けることを検証する
// （4.218.0。BUG-157）。
//
// GitHub（cmark-gfm）が文の途中で宣言と読むのは、`<!` の後ろに大文字の名前があり、その後ろに空白が続くものだけである
// （`<!DOCTYPE html>`）。宣言と読んだものは画面に出ない。`<!DOCTYPE>` のように空白の無いものは、ただの文字になる。goldmark は
// 空白を見ないので、どちらも消えていた。

// TestRender_BareDeclaration は、空白の続かない宣言が文字で出て、空白の続くものは出ないことを検証する
// （UT-209 のケース 114〜116。根拠: MD-072, MD-002 / IMP-111。BUG-157）。
//
// **114 と 115 は両方向である。** 114 だけなら、大文字の宣言をどれも文字で出す実装が通り、GitHub で見えない
// `<!DOCTYPE html>` が画面に出る。115 だけなら、v1.0.0 からの「どれも消す」実装が通る。
func TestRender_BareDeclaration(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		// ケース 114: 文字で出る
		{"114 段落の中", "文 <!DOCTYPE> 文", "<p>文 &lt;!DOCTYPE&gt; 文</p>"},
		{"114 リンクの文字", "[<!DOCTYPE>](https://example.com/)", `>&lt;!DOCTYPE&gt;</a>`},
		{"114 太字の中", "**<!DOCTYPE>**", "<strong>&lt;!DOCTYPE&gt;</strong>"},
		{"114 表のセル", "| a |\n| --- |\n| <!DOCTYPE> |", ">&lt;!DOCTYPE&gt;</td>"},
		{"114 1 字の名前", "文 <!X> 文", "<p>文 &lt;!X&gt; 文</p>"},
		{"114 名前の後ろに記号と数字", "文 <!AB-C d> と <!A1 b> 文", "<p>文 &lt;!AB-C d&gt; と &lt;!A1 b&gt; 文</p>"},
		{"114 名前の後ろに小文字", "文 <!DOCTYPEhtml> 文", "<p>文 &lt;!DOCTYPEhtml&gt; 文</p>"},
		{"114 名前の後ろに全角の空白", "文 <!DOCTYPE　html> 文", "<p>文 &lt;!DOCTYPE　html&gt; 文</p>"},
		{"114 中の Markdown は効く", "文 <!DOCTYPE*b*> 文", "<p>文 &lt;!DOCTYPE<em>b</em>&gt; 文</p>"},
		{"114 閉じていないもの", "文 <!DOCTYPE", "<p>文 &lt;!DOCTYPE</p>"},

		// ケース 115: 出ない（まわりの文字は残る）
		{"115 半角の空白", "文 <!DOCTYPE html> 文", "<p>文  文</p>"},
		{"115 空白だけ", "文 <!DOCTYPE > 文", "<p>文  文</p>"},
		{"115 タブ", "文 <!DOCTYPE\thtml> 文", "<p>文  文</p>"},
		{"115 改行", "文 <!DOCTYPE\nhtml> 文", "<p>文  文</p>"},
		{"115 中の Markdown は効かない", "文 <!DOCTYPE a *b* c> 文", "<p>文  文</p>"},

		// ケース 116: 前から同じもの——小文字の宣言は文字で、注釈・処理命令・CDATA は出ない
		{"116 小文字", "文 <!doctype html> と <!here> 文", "<p>文 &lt;!doctype html&gt; と &lt;!here&gt; 文</p>"},
		{"116 注釈と処理命令と CDATA", "文 <!--A--> 文 <?php a ?> 文 <![CDATA[A]]> 文", "<p>文  文  文  文</p>"},
		{"116 エスケープ", `文 \<!DOCTYPE html> 文`, "<p>文 &lt;!DOCTYPE html&gt; 文</p>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := render(t, tt.in+"\n")
			if !strings.Contains(out, tt.want) {
				t.Errorf("出力に %q が無い\n出力: %s", tt.want, out)
			}
		})
	}

	// ケース 116: 行の頭（空白 3 つまで）から始まる宣言は、空白が続かなくても HTML のブロックで、GitHub でも出ない。後ろに
	// 続けた文字は、囲みの無い文字として出る
	t.Run("116 行の頭", func(t *testing.T) {
		for _, in := range []string{"<!DOCTYPE> 後", "前\n<!DOCTYPE> 後", "> <!DOCTYPE> 後", "- <!DOCTYPE> 後", "<div><!DOCTYPE> 後</div>"} {
			out := render(t, in+"\n")
			if strings.Contains(out, "DOCTYPE") || !strings.Contains(out, "後") {
				t.Errorf("%q: 宣言が残っているか、後ろの文字が無い\n出力: %s", in, out)
			}
		}
	})
}

// TestRender_BareDeclaration_Heading は、見出しの中の宣言が、見出しの文字・アウトライン・アンカーに入ることを検証する
// （UT-203 のケース 31。根拠: FR-040, MD-021 / IMP-110, IMP-111, IMP-117。BUG-157）。期待値は GitHub の公開ファイルの
// `### <!DOCTYPE> declaration` のアンカー（doctype-declaration）。
func TestRender_BareDeclaration_Heading(t *testing.T) {
	for _, tt := range []struct{ in, text, id string }{
		{"### <!DOCTYPE> declaration", "<!DOCTYPE> declaration", "user-content-doctype-declaration"},
		{"### <!DOCTYPE html> declaration", "declaration", "user-content--declaration"},
	} {
		res, err := New().Render([]byte(tt.in+"\n"), Options{})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		hs := res.Headings
		if len(hs) != 1 || hs[0].Text != tt.text || hs[0].ID != tt.id {
			t.Errorf("%q の見出し = %+v, want Text %q, ID %q", tt.in, hs, tt.text, tt.id)
		}
	}
}

// TestRender_BareDeclaration_OtherParsers は、TOML の Front Matter の本文と、GitHub が文字のまま出す数式の見分けも、同じ
// 決まりで読むことを検証する（UT-227 のケース 24, UT-205 のケース 67。根拠: MD-073, MD-003 / IMP-125, IMP-146。BUG-157）。
func TestRender_BareDeclaration_OtherParsers(t *testing.T) {
	t.Run("TOML の本文", func(t *testing.T) {
		res, _, _ := oneFrontMatter(t, "+++\na = \"文 <!DOCTYPE> と <!DOCTYPE html> 文\"\n+++\n\n本文\n")
		out := res.HTML
		_, body, ok := strings.Cut(out, `class="front-matter-body"`)
		if !ok || !strings.Contains(body, "文 &lt;!DOCTYPE&gt; と  文") {
			t.Errorf("本文の部分に宣言の文字が無い\n出力: %s", out)
		}
	})
	t.Run("宣言の中の数式", func(t *testing.T) {
		res, err := New().Render([]byte("文 <!A($x$)> 文\n"), Options{RefKey: mathKey})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		if got := githubMathTexts(t, res.HTML); !slices.Equal(got, []string{""}) {
			t.Errorf("GitHub の文字 = %q, want [\"\"]（数式が 1 つで、目印は無い）\n出力: %s", got, res.HTML)
		}
	})
}

// TestVisible_BareDeclaration は、文字で出る宣言を見える文字に数えることを検証する
// （UT-220 のケース 34。根拠: FR-146 / IMP-123。BUG-157）。
func TestVisible_BareDeclaration(t *testing.T) {
	if got := string(visible(t, "a <!DOCTYPE> b <!DOCTYPE html> c", textN(0)).Visible); got != "a <!DOCTYPE> b  c" {
		t.Errorf("Visible = %q, want %q", got, "a <!DOCTYPE> b  c")
	}
}
