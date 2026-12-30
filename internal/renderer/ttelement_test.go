package renderer

import (
	"strings"
	"testing"
)

// TestRender_TTElement は、<tt> を GitHub と同じく残すことを検証する（UT-209 のケース 154。根拠: MD-072 / IMP-116。BUG-205）。
// 見た目（<code> と同じ）は画面で見る（DSP-121）。
func TestRender_TTElement(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		{"文の中（公開）", "a <tt>b</tt> **c**", "<p>a <tt>b</tt> <strong>c</strong></p>"},
		{"中の Markdown と改行（公開）", "<tt>**b**<br>c</tt>", "<p><tt><strong>b</strong><br>c</tt></p>"},
		{"大文字", "<TT>b</TT>", "<p><tt>b</tt></p>"},
		{"見出し（公開）", "# <tt>B</tt> c", `<h1 id="user-content-b-c"><tt>B</tt> c</h1>`},
		{"pre の中（公開）", "<pre><tt>a\nb</tt></pre>", "<pre><tt>a\nb</tt></pre>"},
		{"入れ子の code（公開）", "<code><tt>a</tt></code>", "<p><code><tt>a</tt></code></p>"},
		{"code の中の文字", "`<tt>`", "<p><code>&lt;tt&gt;</code></p>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.TrimSuffix(render(t, tt.in+"\n"), "\n"); got != tt.want {
				t.Errorf("HTML = %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestRender_Sanitize_TTAttrs は、<tt> に残す属性が <samp> と同じことを検証する（UT-209 のケース 155。根拠: MD-072 / IMP-116。
// BUG-205。align・id・dir・lang・title は、公開ファイルで GitHub の描画に残ることを確かめた）。
func TestRender_Sanitize_TTAttrs(t *testing.T) {
	const all = `<tt align="center" id="x" dir="rtl" lang="en" title="t" class="code-block" style="color:red" onclick="a()">b</tt>`
	checkAttrCases(t, []attrCase{
		{"155 align", all, "tt", "align", "center", false},
		{"155 id", all, "tt", "id", "user-content-x", false},
		{"155 dir", all, "tt", "dir", "rtl", false},
		{"155 lang", all, "tt", "lang", "en", false},
		{"155 title", all, "tt", "title", "t", false},
		{"155 class", all, "tt", "class", "", true},
		{"155 style", all, "tt", "style", "", true},
		{"155 onclick", all, "tt", "onclick", "", true},
		{"155 知らない値の align", `<tt align="x">b</tt>`, "tt", "align", "", true},
	}, Options{})
}
