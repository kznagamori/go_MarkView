package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// tagfilterNames は GFM の tagfilter が文字にする 9 つのタグ（MD-072, IMP-111。4.160.0）。
var tagfilterNames = []string{"title", "textarea", "style", "xmp", "iframe", "noembed", "noframes", "script", "plaintext"}

// TestRender_TagFilter は、9 つのタグをタグごと文字として出すことを検証する（UT-209 のケース 61。根拠: MD-072 /
// IMP-111, IMP-116。4.160.0。BUG-084）。
func TestRender_TagFilter(t *testing.T) {
	for _, name := range tagfilterNames {
		for _, tt := range []struct{ what, source, text string }{
			{"段落の中", "A <" + name + ">x</" + name + "> B", "A <" + name + ">x</" + name + "> B"},
			{"大文字", "A <" + strings.ToUpper(name) + " a=\"1\">x</" + strings.ToUpper(name) + "> B", "A <" + strings.ToUpper(name) + " a=\"1\">x</" + strings.ToUpper(name) + "> B"},
		} {
			t.Run(name+" "+tt.what, func(t *testing.T) {
				res, err := New().Render([]byte(tt.source), Options{})
				if err != nil {
					t.Fatalf("Render がエラーを返した: %v", err)
				}
				doc := parseDOM(t, res.HTML)
				if n := domByTag(doc, name); len(n) != 0 {
					t.Fatalf("%s の要素が %d 個残っている（タグは文字として出す）\n出力: %s", name, len(n), res.HTML)
				}
				ps := domByTag(doc, "p")
				if len(ps) != 1 || domText(ps[0]) != tt.text {
					t.Fatalf("段落の文字が %q, want %q\n出力: %s", texts(ps), tt.text, res.HTML)
				}
			})
		}
	}

	t.Run("HTML ブロックの style", func(t *testing.T) {
		res := render(t, "<style>\np { color: red }\n</style>\n\nafter\n")
		doc := parseDOM(t, res)
		if n := domByTag(doc, "style"); len(n) != 0 {
			t.Fatalf("style の要素が残っている\n出力: %s", res)
		}
		if got := domText(doc); !strings.Contains(got, "<style>") || !strings.Contains(got, "p { color: red }") || !strings.Contains(got, "</style>") {
			t.Errorf("文字 = %q, タグと中身が文字で出ていない\n出力: %s", got, res)
		}
	})
}

// TestRender_TagFilter_KeepsRest は、閉じの無いタグや中身を飛ばしていた要素の後ろの本文が残ることを検証する
// （UT-209 のケース 62。4.159.0 までは文書の終わりまで消えた）。
func TestRender_TagFilter_KeepsRest(t *testing.T) {
	for _, tt := range []struct{ what, source string }{
		{"文の中の title と style", "HTML の <title> 要素と <style> 要素について書きます。\n\n## 次の節\n\n本文の続き。\n"},
		{"frame", "<frame>\n\n## 次の節\n\n本文の続き。\n"},
		{"閉じの無い noscript", "<noscript>\n\n## 次の節\n\n本文の続き。\n"},
		{"閉じの無い object", "<object>\n\n## 次の節\n\n本文の続き。\n"},
		{"閉じの無い frameset", "<frameset>\n\n## 次の節\n\n本文の続き。\n"},
		{"段落の中の閉じの無い noscript", "a <noscript> b\n\n## 次の節\n\n本文の続き。\n"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			res, err := New().Render([]byte(tt.source), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			doc := parseDOM(t, res.HTML)
			if h := domByTag(doc, "h2"); len(h) != 1 || domText(h[0]) != "次の節" {
				t.Errorf("後ろの見出しが無い（h2 が %d 個）\n出力: %s", len(h), res.HTML)
			}
			if !strings.Contains(domText(doc), "本文の続き。") {
				t.Errorf("後ろの段落が無い\n出力: %s", res.HTML)
			}
			if len(res.Headings) != 1 {
				t.Errorf("Headings が %d 件, want 1", len(res.Headings))
			}
		})
	}
}

// TestRender_TagFilter_KeepsContent は、tagfilter の外の許さない要素がタグだけを落とし、中を残すことを検証する
// （UT-209 のケース 63）。中の要素もサニタイズされる。
func TestRender_TagFilter_KeepsContent(t *testing.T) {
	for _, tt := range []struct{ what, source, text, tag string }{
		{"object", "<object>x <b>y</b></object>", "x y", "object"},
		{"noscript", "<noscript><b>y</b></noscript>", "y", "noscript"},
		{"frameset", "<frameset>z</frameset>", "z", "frameset"},
		{"nostyle", "<nostyle>w</nostyle>", "w", "nostyle"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			res := render(t, tt.source)
			doc := parseDOM(t, res)
			if n := domByTag(doc, tt.tag); len(n) != 0 {
				t.Errorf("%s の要素が残っている\n出力: %s", tt.tag, res)
			}
			if got := strings.TrimSpace(domText(doc)); got != tt.text {
				t.Errorf("文字 = %q, want %q\n出力: %s", got, tt.text, res)
			}
			if strings.Contains(tt.source, "<b>") && len(domByTag(doc, "b")) != 1 {
				t.Errorf("中の b の要素が無い（中を HTML として通す）\n出力: %s", res)
			}
		})
	}
	t.Run("noscript の中のイベント", func(t *testing.T) {
		res := render(t, `<noscript><img src="a.png" onerror="alert(1)"></noscript>`)
		if strings.Contains(res, "onerror") || strings.Contains(res, "&lt;img") {
			t.Errorf("onerror が残るか、img が文字になっている\n出力: %s", res)
		}
	})
}

// TestRender_TagFilter_NameBoundary は、名前の後ろが空白・>・/> のときだけ文字にすることを検証する（UT-209 の
// ケース 64。61〜63 と両方向）。
func TestRender_TagFilter_NameBoundary(t *testing.T) {
	for _, src := range []string{"a <scripts>x</scripts> b", "a <scriptx> b", "a <script-a> b", "a <titles> b"} {
		t.Run(src, func(t *testing.T) {
			res := render(t, src)
			if strings.Contains(res, "&lt;script") || strings.Contains(res, "&lt;title") {
				t.Errorf("名前の違うタグを文字にした\n出力: %s", res)
			}
		})
	}
	t.Run("s は取り消し線のまま", func(t *testing.T) {
		res := render(t, "a <s>x</s> b")
		if !strings.Contains(res, "<s>x</s>") {
			t.Errorf("s の要素が無い\n出力: %s", res)
		}
	})
}

// TestRender_CaptionDropped は、caption のタグを落とし、中の文字を残すことを検証する（UT-209 のケース 69。
// 根拠: MD-072 / IMP-116。4.160.0。BUG-085）。
func TestRender_CaptionDropped(t *testing.T) {
	res := render(t, "<table><caption>cap</caption><tr><td>a</td></tr></table>")
	doc := parseDOM(t, res)
	if n := domByTag(doc, "caption"); len(n) != 0 {
		t.Errorf("caption の要素が残っている\n出力: %s", res)
	}
	if !strings.Contains(domText(doc), "cap") {
		t.Errorf("caption の文字が消えた\n出力: %s", res)
	}
}

// texts は要素の文字を並べる（失敗の報告のためだけに使う）。
func texts(ns []*html.Node) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		out = append(out, domText(n))
	}
	return out
}
