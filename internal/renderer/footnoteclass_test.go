package renderer

import (
	"strings"
	"testing"
)

// 本ファイルは、脚注の体裁のクラスを MarkView が作った脚注にだけ残すことを検証する（MD-050, MD-072 / IMP-111, IMP-116。BUG-179）。

// TestRender_FootnoteClass_Author は、書き手が生 HTML に書いた脚注のクラスを落とすことを検証する（UT-209 のケース 124〜126）。
// 要素と、ほかの属性と、中の文字は残る。
func TestRender_FootnoteClass_Author(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		{"124 ol", "<ol class=\"footnotes\">\n<li>注</li>\n</ol>", "<ol>\n<li>注</li>\n</ol>"},
		{"124 goldmark と同じ綴りの div", "<div class=\"footnotes\" role=\"doc-endnotes\">\n<hr>\n<ol>\n<li>注</li>\n</ol>\n</div>",
			"<div role=\"doc-endnotes\">\n<hr>"},
		{"124 参照", `x <sup><a href="#fn1" class="footnote-ref" role="doc-noteref">1</a></sup>`,
			`<sup><a href="#fn1" role="doc-noteref">1</a></sup>`},
		{"124 sup に書いた参照", `x <sup class="footnote-ref">1</sup>`, `x <sup>1</sup>`},
		{"124 戻るリンク", `x <a href="#r1" class="footnote-backref">戻る</a>`, `x <a href="#r1">戻る</a>`},
		{"125 ほかの語と並べたもの", `x <a href="#r1" class="footnote-ref chroma">1</a>`, `x <a href="#r1">1</a>`},
		{"126 空行で切れたタグ", "<ol class=\"footnotes\"\n\ntitle=x><li>注</li></ol>", "<li>注</li>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, _ := renderWithKey(t, tt.in, testRefKey)
			if !strings.Contains(res.HTML, tt.want) {
				t.Errorf("want %q を含む\n出力: %s", tt.want, res.HTML)
			}
			if strings.Contains(res.HTML, "footnote") {
				t.Errorf("脚注のクラスが残っている\n出力: %s", res.HTML)
			}
		})
	}
}

// TestRender_FootnoteClass_Own は、脚注の記法から作ったものにはクラスが残り、書き手が同じ綴りで書いたものには残らないことと、
// 見分けるための印が出力に残らないことを検証する（UT-209 のケース 127）。
func TestRender_FootnoteClass_Own(t *testing.T) {
	const (
		notes   = "本文[^1]\n\n[^1]: 注\n"
		list    = `<div class="footnotes" role="doc-endnotes">`
		ref     = `<a href="#user-content-fn:1" class="footnote-ref" role="doc-noteref">1</a>`
		backref = `<a href="#user-content-fnref:1" class="footnote-backref" role="doc-backlink">↩</a>`
	)
	for _, tt := range []struct{ name, in string }{
		{"127 生 HTML の無い文書", notes},
		{"127 生 HTML のある文書", "<b>x</b>\n\n" + notes},
		{"127 同じ綴りの生 HTML のある文書", list + "\n<hr>\n<ol>\n<li>" + ref + backref + "</li>\n</ol>\n</div>\n\n" + notes},
		{"127 TOML の Front Matter に書いた文書", "+++\na = 1\n" + list + "\n" + ref + backref + "</div>\n+++\n" + notes},
	} {
		for _, key := range []string{testRefKey, ""} {
			t.Run(tt.name+"/鍵 "+key, func(t *testing.T) {
				res, _ := renderWithKey(t, tt.in, key)
				for _, want := range []string{list, ref, backref} {
					if n := strings.Count(res.HTML, want); n != 1 {
						t.Errorf("%s が %d 個, want 1\n出力: %s", want, n, res.HTML)
					}
				}
				if strings.Contains(res.HTML, "mv-") {
					t.Errorf("印が残っている\n出力: %s", res.HTML)
				}
			})
		}
	}
}

// TestRender_FootnoteClass_Swallowed は、引用符を閉じ忘れた属性の値が脚注の参照を飲み込んでも、値の中に印が残らないことを検証する
// （UT-209 のケース 128）。
func TestRender_FootnoteClass_Swallowed(t *testing.T) {
	res, _ := renderWithKey(t, "<p title='x>\n\n本文[^1]\n\nit's <b>y</b>\n\n[^1]: 注\n", testRefKey)
	for _, want := range []string{`class=&#34;footnote-ref&#34;`, `<div class="footnotes" role="doc-endnotes">`} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("want %q を含む\n出力: %s", want, res.HTML)
		}
	}
	if strings.Contains(res.HTML, "mv-") {
		t.Errorf("印が残っている\n出力: %s", res.HTML)
	}
}
