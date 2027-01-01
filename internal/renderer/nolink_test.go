package renderer

import (
	"strings"
	"testing"
)

// noLinkCount は、出力の a のうち、GitHub が文字だけで出すものの印（data-no-link-github。IMP-120）に、この変換の鍵が付いた
// ものを数える。
func noLinkCount(els []element) int {
	n := 0
	for _, a := range byTag(els, "a") {
		if strings.HasPrefix(a.Attrs["data-no-link-github"], testRefKey+":") {
			n++
		}
	}
	return n
}

// TestRender_NoLinkOnGitHub は、行き先の最初の `/` より前に `:` があるリンクに、GitHub が文字だけで出すものの印が付くことと、
// 既定の表示のためのリンク（href）が残ることを検証する（UT-217 のケース 35・36。根拠: MD-070, MD-003 / IMP-120。BUG-178）。
func TestRender_NoLinkOnGitHub(t *testing.T) {
	for _, tt := range []struct{ name, in, href string }{
		{"35 見出しの中", "[図](#fig:a)", "#fig:a"},
		{"35 日本語", "[図](#図:1)", "#%E5%9B%B3:1"},
		{"35 後ろに / がある", "[図](#a:b/c)", "#a:b/c"},
		{"35 別の文書", "[式](dtw.html#eq:rec)", "dtw.html#eq:rec"},
		{"35 ? の後ろ", "[式](a.md?q=x:y)", "a.md?q=x:y"},
		{"35 文字参照", "[図](#a&#58;b)", "#a:b"},
		{"35 エスケープ", `[図](#a\:b)`, "#a:b"},
		{"35 参照リンク", "[図][r]\n\n[r]: #fig:a", "#fig:a"},
		{"35 題", "[図](#fig:a \"題\")", "#fig:a"},
		{"35 ドライブ文字", "[a](C:/docs/a.md)", "/C:/docs/a.md"},
		{"35 ドライブ文字と円記号", `[a](c:\docs\a.md)`, "/c:%5Cdocs%5Ca.md"},
		{"36 生 HTML", `x <a href="#fig:a">図</a>`, "#fig:a"},
		{"36 生 HTML のブロック", "<p>\n<a class=\"x\" href=\"#fig:a\">図</a>\n</p>", "#fig:a"},
		{"36 前の空白", `x <a href=" #fig:a">図</a>`, "#fig:a"},
		{"36 別の鍵を書いたもの", `x <a href="#fig:a" data-no-link-github="fedcba9876543210:1">図</a>`, "#fig:a"},
		{"36 生 HTML のある文書の Markdown のリンク", "<b>x</b> [a](C:/docs/a.md)", "/C:/docs/a.md"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, els := renderWithKey(t, tt.in, testRefKey)
			as := byTag(els, "a")
			wantCount(t, "a", as, 1, res.HTML)
			wantAttr(t, "リンク", as[0], "href", tt.href, res.HTML)
			if n := noLinkCount(els); n != 1 {
				t.Errorf("印の付いた a = %d 個, want 1\n出力: %s", n, res.HTML)
			}
		})
	}
}

// TestRender_NoLinkOnGitHub_None は、GitHub もリンクにするもの（`/` が先にある・`:` が無い・許すスキーム・脚注）に印が付かない
// ことを検証する（UT-217 のケース 37〜39。BUG-178）。**脚注の行き先（`#user-content-fn:1`）は goldmark が作り、`:` を含む**——
// 形だけで見分けると、GitHub view で脚注の番号がリンクでなくなる。
func TestRender_NoLinkOnGitHub_None(t *testing.T) {
	for _, tt := range []struct{ name, in string }{
		{"37 / が先にある", "[式](../doc/sds.md#sec:a)"},
		{"37 フラグメントの中の / が先", "[図](#a/b:c)"},
		{"37 % で書いた :", "[図](#a%3Ab)"},
		{"37 全角の ：", "[図](#図：1)"},
		{"37 : が無い", "[図](#fig-a)"},
		{"37 http", "[x](https://example.com/a:b)"},
		{"37 大文字のスキーム", "[x](HTTPS://example.com/)"},
		{"37 mailto", "[x](mailto:a@example.com)"},
		{"37 裸の URL", "https://example.com/#a:b"},
		{"37 生 HTML", `x <a href="./x.md#a:b">x</a> <a href="https://example.com/#a:b">y</a>`},
		{"38 脚注", "本文[^1]\n\n[^1]: 脚注の文"},
		{"38 生 HTML のある文書の脚注", "<b>x</b> 本文[^1]\n\n[^1]: 脚注の文"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, els := renderWithKey(t, tt.in, testRefKey)
			if len(byTag(els, "a")) == 0 {
				t.Fatalf("a が無い\n出力: %s", res.HTML)
			}
			if strings.Contains(res.HTML, "data-no-link-github") {
				t.Errorf("印が付いている\n出力: %s", res.HTML)
			}
		})
	}
	t.Run("39 鍵が空", func(t *testing.T) {
		res, _ := renderWithKey(t, "[図](#fig:a) <a href=\"#fig:a\">図</a>", "")
		if strings.Contains(res.HTML, "data-no-link-github") {
			t.Errorf("印が付いている\n出力: %s", res.HTML)
		}
	})
}

// TestRender_NoLinkOnGitHub_Sanitize は、印を a にだけ、鍵の形のときだけ通すことを検証する（UT-209 のケース 123。BUG-178）。
func TestRender_NoLinkOnGitHub_Sanitize(t *testing.T) {
	res, _ := renderWithKey(t, "x <a href=\"https://example.com/\" data-no-link-github=\"1\">a</a> <b data-no-link-github=\""+testRefKey+":1\">b</b>", testRefKey)
	if strings.Contains(res.HTML, "data-no-link-github") {
		t.Errorf("形の違う値か、a でない要素の印が残っている\n出力: %s", res.HTML)
	}
}

// TestRender_NoLinkOnGitHub_TOML は、TOML の Front Matter の本文の部分（GitHub view でだけ見せる。IMP-125）のリンクにも印が付く
// ことを検証する（UT-227 のケース 31。BUG-178）。
func TestRender_NoLinkOnGitHub_TOML(t *testing.T) {
	out := renderBaseKey(t, tomlFM(`a = "[図](#fig:a)"`)+"本文\n", t.TempDir())
	if n := strings.Count(out, `<a href="#fig:a" data-no-link-github="`); n != 1 {
		t.Errorf("印の付いた a = %d 個, want 1\n出力: %s", n, out)
	}
}
