package renderer

import (
	"strings"
	"testing"
)

// TestRender_NestedStrong は、太字のすぐ内側の太字のタグを出さず、間に別の要素があるものは残すことを検証する
// （UT-201 のケース 20〜22。根拠: MD-025, MD-073 / IMP-111, IMP-125。BUG-208）。
//
// **外すものと、残すものを対で書く**——外すものだけなら「太字の中の太字をすべて外す」実装が、残すものだけなら何もしない実装が通る。
// GitHub のファイルの表示で確かめた形は、名前の後ろに「公開」と書いた。ほかは cmark-gfm の作りから見当を付けたもの。
func TestRender_NestedStrong(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		// ケース 20: すぐ内側のものは外す
		{"20 文字の間（公開）", "**外 **内** 外**\n", "<p><strong>外 内 外</strong></p>"},
		{"20 記号が 4 つ", "****文字****\n", "<p><strong>文字</strong></p>"},
		{"20 3 段", "**一 **二 **三** 二** 一**\n", "<p><strong>一 二 三 二 一</strong></p>"},
		{"20 下線の記号", "**外 __内__ 外**\n", "<p><strong>外 内 外</strong></p>"},
		{"20 並んだ 2 つ", "**外 **一** 間 **二** 外**\n", "<p><strong>外 一 間 二 外</strong></p>"},
		{"20 中の書式は残る", "**外 **内 `c` *斜* [文](#x)** 外**\n", `<p><strong>外 内 <code>c</code> <em>斜</em> <a href="#x"`},

		// ケース 21: 残すもの
		{"21 1 つの太字", "**太字** と **太字**\n", "<p><strong>太字</strong> と <strong>太字</strong></p>"},
		{"21 間にリンク（公開）", "**外 [文 **内** 文](#x) 外**\n", "文 <strong>内</strong> 文</a>"},
		{"21 間に斜体（公開）", "**外 *斜 **内** 斜* 外**\n", "<p><strong>外 <em>斜 <strong>内</strong> 斜</em> 外</strong></p>"},
		{"21 生 HTML どうし（公開）", "外 <strong>外 <strong>内</strong> 外</strong>\n", "<p>外 <strong>外 <strong>内</strong> 外</strong></p>"},
		{"21 生 HTML の内側", "**外 <strong>内</strong> 外**\n", "<p><strong>外 <strong>内</strong> 外</strong></p>"},
		{"21 生 HTML の外側", "<strong>外 **内** 外</strong>\n", "<p><strong>外 <strong>内</strong> 外</strong></p>"},
		{"21 斜体の中の斜体（公開）", "*外 *内* 外*\n", "<p><em>外 <em>内</em> 外</em></p>"},
		{"21 斜体と太字", "***文字***\n", "<p><em><strong>文字</strong></em></p>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); !strings.Contains(got, tt.want) {
				t.Errorf("HTML に %q が無い:\n%s", tt.want, got)
			}
		})
	}
}

// TestRender_NestedStrongTOML は、TOML の原文を本文として描く goldmark でも同じになることを検証する（UT-201 のケース 22）。
func TestRender_NestedStrongTOML(t *testing.T) {
	res, _ := renderOpts(t, "+++\na = \"**外 **内** 外**\"\n+++\n\n本文\n", Options{RefKey: "0123456789abcdef"})
	_, body, ok := strings.Cut(res.HTML, `class="front-matter-body"`)
	if !ok {
		t.Fatalf("front-matter-body が無い:\n%s", res.HTML)
	}
	if !strings.Contains(body, "<strong>外 内 外</strong>") {
		t.Errorf("TOML の本文に 1 つの太字が無い:\n%s", body)
	}
}
