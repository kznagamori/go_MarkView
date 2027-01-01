package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは、tagfilter の名前の区切りと noscript の読み替えの境目を検証する（UT-209 のケース 80〜82。根拠: MD-072 /
// IMP-111, IMP-116。4.161.0。BUG-084 の直しのレビューの指摘 K30・K31）。

// rawTextNames は golang.org/x/net/html のトークナイザが中身を文字として読む 10 の名前（tagfilter の 9 つと noscript）。
var rawTextNames = append(append([]string(nil), tagfilterNames...), "noscript")

// TestRender_TagFilter_SlashAfterName は、名前の後ろが `/` と文字の形（`<script/x>`）も、HTML ブロックの中で後ろの本文を
// 消さず、Go の出力を文字にしないことを検証する（UT-209 のケース 80）。**トークナイザは名前を `/` で切る**——GFM の判定
// （`/` の後ろが `>` のときだけ）のままだと、HTML ブロックの続きの行の `<script/x>` は文字にならず、`script` のタグとして
// 後ろを飲み込む。
func TestRender_TagFilter_SlashAfterName(t *testing.T) {
	for _, name := range rawTextNames {
		for _, form := range []string{"<" + name + "/x>", "<" + strings.ToUpper(name) + "/x y=\"1\">"} {
			source := "<div>\n" + form + "\n\n## Next\n\ntext\n"
			t.Run(form, func(t *testing.T) {
				res, _ := renderWithKey(t, source, testRefKey)
				doc := parseDOM(t, res.HTML)
				if h := domByTag(doc, "h2"); len(h) != 1 || domText(h[0]) != "Next" {
					t.Errorf("後ろの見出しが無い（h2 が %d 個）\n出力: %s", len(h), res.HTML)
				}
				if ps := domByTag(doc, "p"); len(ps) != 1 || domText(ps[0]) != "text" {
					t.Errorf("後ろの段落が無い（p の文字 %q）\n出力: %s", texts(ps), res.HTML)
				}
				if n := domByTag(doc, strings.ToLower(name)); len(n) != 0 {
					t.Errorf("%s の要素が %d 個残っている\n出力: %s", name, len(n), res.HTML)
				}
				visible := domText(doc)
				if strings.Contains(visible, testRefKey) || strings.Contains(visible, "<h2") {
					t.Errorf("Go の出力が文字で出ている（鍵か h2 のタグの文字が見える）\n文字: %q\n出力: %s", visible, res.HTML)
				}
				if name != "noscript" && !strings.Contains(visible, form) {
					t.Errorf("タグが文字で出ていない（%q が無い）\n文字: %q", form, visible)
				}
			})
		}
	}

	t.Run("段落の中の <script/x> は今までどおり文字", func(t *testing.T) {
		res := render(t, "a <script/x> b\n\n## After\n")
		doc := parseDOM(t, res)
		if ps := domByTag(doc, "p"); len(ps) != 1 || domText(ps[0]) != "a <script/x> b" {
			t.Errorf("段落の文字 = %q\n出力: %s", texts(ps), res)
		}
		if len(domByTag(doc, "h2")) != 1 {
			t.Errorf("後ろの見出しが無い\n出力: %s", res)
		}
	})
}

// TestRender_Noscript_InAttribute は、属性の値の中の `<noscript>` を読み替えないことを検証する（UT-209 のケース 81）。
// 読み替えると、ツールチップや代替テキストに `<mv-noscript>` が出る。
func TestRender_Noscript_InAttribute(t *testing.T) {
	for _, tt := range []struct{ what, source, tag, attr, want string }{
		{"段落の中の span の title", `a <span title="Use <noscript> here">ns</span> b`, "span", "title", "Use <noscript> here"},
		{"段落の中の img の alt", `a <img src="https://example.com/a.png" alt='<noscript>x</noscript>'> b`, "img", "alt", "<noscript>x</noscript>"},
		{"HTML ブロックの行をまたぐ title", "<div title=\"a\n<noscript> b\">x</div>\n", "div", "title", "a\n<noscript> b"},
		{"HTML ブロックの引用符の無い値", "<div title=<noscript>>x</div>\n", "div", "title", "<noscript"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			res := render(t, tt.source)
			doc := parseDOM(t, res)
			els := domFind(doc, func(n *html.Node) bool { return n.Data == tt.tag && hasAttr(n, tt.attr) })
			if len(els) != 1 {
				t.Fatalf("%s の %s を持つ要素が %d 個, want 1\n出力: %s", tt.tag, tt.attr, len(els), res)
			}
			if got, _ := domAttr(els[0], tt.attr); got != tt.want {
				t.Errorf("%s = %q, want %q\n出力: %s", tt.attr, got, tt.want, res)
			}
		})
	}
}

// TestRender_Noscript_StillRenamed は、引用符・注釈・属性の値の後ろにある本物の noscript のタグは今までどおり読み替え、
// 後ろの本文を文字にしないことを検証する（UT-209 のケース 82。81 と両方向）。
func TestRender_Noscript_StillRenamed(t *testing.T) {
	for _, tt := range []struct{ what, source, text string }{
		{"文の中の引用符の後ろ", "It's \"<noscript>\" z\n\n## After\n", "It's \"\" z"},
		{"属性の値の後ろ", "<div>\n<span title=\"a\">x</span><noscript>y\n\n## After\n", "xy"},
		// 注釈と注釈もどき（`<!` から `>` まで）の中のタグの書きかけは、タグにならない（引用符が閉じていなくても）
		{"注釈の中の書きかけのタグの後ろ", "<div>\n<!-- <a title=\" -->\n<noscript>y\n\n## After\n", "y"},
		{"注釈もどきの中の書きかけのタグの後ろ", "<div>\n<! <a title=\" ><noscript>y\n\n## After\n", "y"},
		{"終了タグの属性の後ろ", "<div>\n</span title=\"a>\"><noscript>y\n\n## After\n", "y"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			res := render(t, tt.source)
			doc := parseDOM(t, res)
			if h := domByTag(doc, "h2"); len(h) != 1 || domText(h[0]) != "After" {
				t.Errorf("後ろの見出しが無い（h2 が %d 個）\n出力: %s", len(h), res)
			}
			if got := domText(doc); !strings.Contains(got, tt.text) || strings.Contains(got, "<h2") || strings.Contains(got, "noscript") {
				t.Errorf("文字 = %q, want %q を含み、タグの文字を含まない\n出力: %s", got, tt.text, res)
			}
		})
	}
}

// hasAttr は要素 n が属性 name を持つかを返す。
func hasAttr(n *html.Node, name string) bool {
	_, ok := domAttr(n, name)
	return ok
}

// TestRender_Noscript_Swallowed は、引用符を閉じ忘れた属性が後ろのブロックの noscript のタグを値として飲み込んでも、読み替えた名前が
// 出力に残らないことを検証する（UT-209 のケース 117。根拠: MD-072 / IMP-111。4.241.0）。
func TestRender_Noscript_Swallowed(t *testing.T) {
	for _, tt := range []struct{ what, source, want string }{
		{"HTML のブロック", "<p title='a\n\n<div><noscript>x</noscript></div>\n\n' >c</p>\n", "<div><noscript>x</noscript></div>"},
		{"段落の中", "<p title='a\n\nb <noscript>x</noscript>\n\n' >c</p>\n", "b <noscript>x</noscript>"},
		{"大文字と属性", "<p title='a\n\n<div><NoScript id=\"n\">x</NOSCRIPT ></div>\n\n' >c</p>\n", "<div><NoScript id=\"n\">x</NOSCRIPT ></div>"},
		{"書き手が書いた mv-noscript", "<p title='a\n\n<div><mv-noscript>x</div>\n\n' >c</p>\n", "<div><mv-noscript>x</div>"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			res := render(t, tt.source)
			els := domFind(parseDOM(t, res), func(n *html.Node) bool { return n.Data == "p" && hasAttr(n, "title") })
			if len(els) != 1 {
				t.Fatalf("title を持つ p が %d 個, want 1\n出力: %s", len(els), res)
			}
			if got, _ := domAttr(els[0], "title"); !strings.Contains(got, tt.want) {
				t.Errorf("title = %q, want %q を含む", got, tt.want)
			}
		})
	}

	// 文字として書いた名前と、URL として書き換えられる値
	res := render(t, "`<mv-noscript>` と mv-noscript\n\n<noscript>\n\nx\n\n</noscript>\n\n<img alt=\"a\" src='b\n\n<div><noscript>x</noscript></div>\n\n'>\n")
	if strings.Count(res, "mv-") != 2 {
		t.Errorf("mv- が %d 個, want 2（書いたものだけ）\n出力: %s", strings.Count(res, "mv-"), res)
	}
}
