package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestRender_TOMLBody_Closed は、TOML の Front Matter の値の中に、開きと閉じのそろわない生 HTML があっても、文書の本文が
// 消えず、Front Matter の器（既定では隠れている）の中にも入らないことを見る（UT-227 のケース 22・23。根拠: MD-073,
// FR-029 / IMP-125。4.175.0。BUG-111）。
//
// 器の中の front-matter-body は TOML の原文を Markdown として描いたもので、書き手の生 HTML をそのまま含む。
func TestRender_TOMLBody_Closed(t *testing.T) {
	const body = "# 本文の見出し\n\n本文の段落\n"
	for _, tt := range []struct{ name, toml string }{
		{"22 閉じていない注釈", "a = '''\n<!-- x\n'''"},
		{"22 閉じていない div", "a = '''\n<div>\n'''"},
		{"22 行の中の b", `title = "a <b>x"`},
		{"22 閉じていない details", "a = '''\n<details><summary>s\n'''"},
		{"22 閉じのタグが多い", "a = '''\n</div></div></div>\n'''"},
		{"22 書きかけのタグ", "a = '''\n<script\n'''"},
		{"23 そろっている生 HTML", "a = '''\n\n<div>x</div>\n\n'''"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := renderBaseKey(t, tomlFM(tt.toml)+body, t.TempDir())
			doc, err := html.Parse(strings.NewReader("<article>" + out + "</article>"))
			if err != nil {
				t.Fatal(err)
			}
			article := domByTag(doc, "article")[0]
			for _, tag := range []string{"h1", "p"} {
				found := false
				for c := article.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && c.Data == tag && strings.HasPrefix(domText(c), "本文の") {
						found = true
					}
				}
				if !found {
					t.Errorf("本文の %s が、器の外の一番上に無い:\n%s", tag, out)
				}
			}
			if n := len(domByClass(article, "div", "front-matter")); n != 1 {
				t.Errorf("div.front-matter が %d 個, want 1", n)
			}
			// 逆に、Front Matter の中身が本文へ漏れない（閉じのタグが多いと、器が先に閉じる。既定では隠している。FR-029）
			for c := article.FirstChild; c != nil; c = c.NextSibling {
				if v, _ := domAttr(c, "class"); v != "front-matter" && strings.Contains(domText(c), "+++") {
					t.Errorf("Front Matter の中身が器の外に出ている:\n%s", out)
				}
			}
		})
	}
}
