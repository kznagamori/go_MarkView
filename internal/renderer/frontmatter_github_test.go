package renderer

import (
	"fmt"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestRender_FrontMatterAlias は、別名を使った YAML の器に data-alias を付けることを検証する（UT-227 のケース 12・13。
// 根拠: MD-073 / IMP-125, IMP-116。4.160.0。BUG-092）。表は今どおり出す（見せ方を決めるのはフロントエンド）。
func TestRender_FrontMatterAlias(t *testing.T) {
	for _, src := range []string{
		yamlFM("base: &b {x: 1}\nm: *b"),
		yamlFM("a: &x 1\nb: *x"),
		yamlFM("base: &b {x: 1}\nm: {<<: *b, y: 2}"),
	} {
		t.Run("12 "+src, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, src)
			wantDomAttr(t, "data-alias", fm, "data-alias", "1", res.HTML)
			if len(domByClass(fm, "div", "front-matter-table")) != 1 {
				t.Errorf("表が無い（表は今どおり出す）\n出力: %s", res.HTML)
			}
		})
	}
	// ケース 17: 別名を何重にも広げて表を組めない YAML（上限で読めない。UT-228 のケース 14〜16）にも付ける（4.161.0。
	// レビューの指摘 K33）。GitHub は最初の別名で拒むので、表を組めるかに関わらず別名のエラーになる。表は無く、data-error は付く
	t.Run("17 表を組めない別名", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("a: &a [x, x, x, x, x, x, x, x, x]\n")
		for _, name := range []string{"b", "c", "d", "e", "f"} {
			prev := string(rune(name[0] - 1))
			fmt.Fprintf(&b, "%s: &%s [*%s, *%s, *%s, *%s, *%s, *%s, *%s, *%s, *%s]\n", name, name, prev, prev, prev, prev, prev, prev, prev, prev, prev)
		}
		res, _, fm := oneFrontMatter(t, yamlFM(strings.TrimSuffix(b.String(), "\n")))
		if _, ok := domAttr(fm, "data-error"); !ok {
			t.Fatalf("data-error が無い（上限で読めないはずの入力が読めた）\n出力: %s", res.HTML)
		}
		wantDomAttr(t, "data-alias", fm, "data-alias", "1", res.HTML)
		if n := len(domByClass(fm, "div", "front-matter-table")); n != 0 {
			t.Errorf("表が %d 個ある（読めないので出さない）\n出力: %s", n, res.HTML)
		}
	})

	for _, src := range []string{
		yamlFM("a: &x 1"),
		yamlFM("a: '*x'"),
		yamlFM("title: t") + "# T\n",
		tomlFM("title = \"t\""),
	} {
		t.Run("13 "+src, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, src)
			if v, ok := domAttr(fm, "data-alias"); ok {
				t.Errorf("data-alias = %q が付いた\n出力: %s", v, res.HTML)
			}
		})
	}
}

// TestRender_FrontMatterBody は、TOML の原文を本文として描いたものを器に入れることを検証する（UT-227 のケース 14〜16）。
func TestRender_FrontMatterBody(t *testing.T) {
	t.Run("14 TOML", func(t *testing.T) {
		// TOML の注釈の行は、本文では見出しになる。中の URL は（空白の後ろなので）GFM でもリンクになる。
		// `url = "https://…"` の URL は引用符の後ろで、GFM ではリンクにならない（GitHub の toml.md でも文字のまま）
		src := tomlFM("title = \"t\"\n# 注 https://example.com") + "# T\n"
		res, _, fm := oneFrontMatter(t, src)
		bodies := domByClass(fm, "div", "front-matter-body")
		if len(bodies) != 1 {
			t.Fatalf("div.front-matter-body が %d 個, want 1\n出力: %s", len(bodies), res.HTML)
		}
		body := bodies[0]
		ps := domByTag(body, "p")
		if len(ps) == 0 || !strings.Contains(domText(ps[0]), "+++") || !strings.Contains(domText(ps[0]), `title = "t"`) {
			t.Errorf("区切りと title の段落が無い（段落 %d 個）\n出力: %s", len(ps), res.HTML)
		}
		hs := domByTag(body, "h1")
		if len(hs) != 1 || domText(hs[0]) != "注 https://example.com" {
			t.Fatalf("h1 の「注」が無い\n出力: %s", res.HTML)
		}
		if v, ok := domAttr(hs[0], "id"); ok {
			t.Errorf("TOML の本文の見出しに id = %q が付いた（アウトラインとアンカーに入れない）\n出力: %s", v, res.HTML)
		}
		as := domByTag(body, "a")
		if len(as) != 1 {
			t.Fatalf("a が %d 個, want 1\n出力: %s", len(as), res.HTML)
		}
		if href, _ := domAttr(as[0], "href"); !strings.HasPrefix(href, "https://example.com") {
			t.Errorf("href = %q\n出力: %s", href, res.HTML)
		}
		for _, name := range []string{"data-link", "data-ref", "data-line"} {
			if v, ok := domAttr(as[0], name); ok {
				t.Errorf("TOML の本文の a に %s = %q が付いた（目印を付けない）\n出力: %s", name, v, res.HTML)
			}
		}
		if len(res.Headings) != 1 || res.Headings[0].Text != "T" {
			t.Errorf("Headings = %+v, want 本文の T だけ", res.Headings)
		}
	})
	t.Run("15 YAML には無く、読めない TOML にはある", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, yamlFM("title: t")+"# T\n")
		if n := domByClass(fm, "div", "front-matter-body"); len(n) != 0 {
			t.Errorf("YAML に front-matter-body がある\n出力: %s", res.HTML)
		}
		res, _, fm = oneFrontMatter(t, tomlFM("a = "))
		if n := domByClass(fm, "div", "front-matter-body"); len(n) != 1 {
			t.Errorf("読めない TOML に front-matter-body が無い（GitHub は TOML を読まない）\n出力: %s", res.HTML)
		}
	})
	t.Run("16 サニタイズを通る", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, tomlFM(`a = "<script>x</script><img src=x onerror=alert(1)>"`))
		bodies := domByClass(fm, "div", "front-matter-body")
		if len(bodies) != 1 {
			t.Fatalf("div.front-matter-body が %d 個\n出力: %s", len(bodies), res.HTML)
		}
		if len(domByTag(bodies[0], "script")) != 0 {
			t.Errorf("script の要素が残っている\n出力: %s", res.HTML)
		}
		// 表と原文には同じ綴りが「文字」として出るので、要素の属性として探す
		withHandler := domFind(bodies[0], func(n *html.Node) bool { _, ok := domAttr(n, "onerror"); return ok })
		if len(withHandler) != 0 || len(domByTag(bodies[0], "img")) != 1 {
			t.Errorf("onerror が残っているか、img が無い\n出力: %s", res.HTML)
		}
	})
}
