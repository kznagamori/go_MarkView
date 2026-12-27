package renderer

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kznagamori/go_MarkView/internal/localurl"

	"golang.org/x/net/html"
)

// 本ファイルは、生 HTML の画像の大きさと <picture> の出し分け（UT-209 のケース 83〜88、UT-210 のケース 25〜31。4.172.0。
// BUG-100）と、TOML の Front Matter がある文書の画像（UT-210 のケース 22〜24。BUG-097）を検証する。

// TestRender_Sanitize_ImageSize は、生 HTML の画像の大きさの値を検証する
// （UT-209 のケース 83・84・106。根拠: MD-072, FR-022 / IMP-116。BUG-100・BUG-148）。
//
// **両方向である。** 83 と 106 だけなら値を縛らない実装が、84 だけなら `v1.2.0-rc.6` までの「数字だけ」の実装が通る。
//
// 106 は、頭の数の後ろに余分な文字がある値である。GitHub は値をそのまま残し、ブラウザは頭の数だけを読む（`50 %` は 50px、
// `50.%` は 50 %。W1 と L1 のエンジンで測った）。`100px;`・`280em`・`128"` は、公開ファイルに例がある。
func TestRender_Sanitize_ImageSize(t *testing.T) {
	var cases []attrCase
	for _, attr := range []string{"width", "height"} {
		for _, v := range []string{"50%", "200px", "200", "12.5%", "99999", "50%/"} {
			cases = append(cases, attrCase{"83 img の " + attr + "=" + v, `<img src="a.png" ` + attr + `="` + v + `">`, "img", attr, v, false})
		}
		for _, v := range []string{"100px;", "100;", "50%;", "280em", `128"`, "100 px", "50 %", " 50%", "1.2345%", "33.333333%", "50.%", "100.", "100px\n;"} {
			cases = append(cases, attrCase{"106 img の " + attr + "=" + v, `<img src="a.png" ` + attr + `='` + v + `'>`, "img", attr, v, false})
		}
		for _, v := range []string{"100000", "100000px;", "-5", "+5", ".5", "50*", "%", "%50", "", " ", "auto", "５０", "calc(50%)"} {
			cases = append(cases, attrCase{"84 img の " + attr + "=" + v, `<img src="a.png" ` + attr + `="` + v + `">`, "img", attr, "", true})
		}
	}
	// 引用符の無い `width=50%/>` も、GitHub と同じく効く（属性の値に `/` が入る形。83 の最後の値）
	cases = append(cases,
		attrCase{"83 引用符の無い width=50%/>", "<img src=a.png width=50%/>\n", "img", "width", "50%/", false},
	)
	checkAttrCases(t, cases, Options{})
}

// pictureSource は、<picture> の中の <source>（attrs を書いたもの）1 つと、img を持つ文書を返す。
func pictureSource(attrs string) string {
	return `<picture><source ` + attrs + `><img src="l.png" alt="l"></picture>` + "\n"
}

// TestRender_Sanitize_Picture は、<picture> の <source> の属性を検証する
// （UT-209 のケース 85〜88。根拠: MD-072, FR-022, NFR-030 / IMP-116。BUG-100）。
func TestRender_Sanitize_Picture(t *testing.T) {
	// want は残る属性（srcset は別に見る）。nil なら <source> が要素ごと落ちる。
	tests := []struct {
		name  string
		attrs string
		want  map[string]string
	}{
		{"85 明暗の条件と種類", `media="(prefers-color-scheme: dark)" srcset="d.png" type="image/png"`,
			map[string]string{"media": "(prefers-color-scheme: dark)", "type": "image/png"}},
		{"86 幅の条件の組み合わせ", `media="(min-width: 600px) and (max-width: 900px)" srcset="d.png"`,
			map[string]string{"media": "(min-width: 600px) and (max-width: 900px)"}},
		{"86 大文字の種類", `srcset="d.png" type="IMAGE/SVG+XML"`, map[string]string{"type": "IMAGE/SVG+XML"}},

		// **属性だけが落ちると、条件の無い source になって、いつも選ばれる**（IMP-116）
		{"87 形の合わない media", `media="url(x);{" srcset="d.png"`, nil},
		{"87 長すぎる media", `media="` + strings.Repeat("a", 201) + `" srcset="d.png"`, nil},
		{"87 空の media", `media="" srcset="d.png"`, nil},
		{"87 画像でない type", `type="text/html" srcset="d.png"`, nil},
		{"87 種類の無い type", `type="image/" srcset="d.png"`, nil},

		{"88 ほかの属性は落とす", `srcset="d.png" sizes="50vw" width="100" onload="alert(1)"`, map[string]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderBase(t, pictureSource(tt.attrs), "/docs")
			els := scanElements(t, out)
			if len(byTag(els, "picture")) != 1 {
				t.Errorf("picture が 1 つでない\n出力: %s", out)
			}
			onlyImg(t, out) // img は残る

			sources := byTag(els, "source")
			if tt.want == nil {
				if len(sources) != 0 {
					t.Errorf("source が %d 個, want 0（要素ごと落とす）\n出力: %s", len(sources), out)
				}
				return
			}
			if len(sources) != 1 {
				t.Fatalf("source が %d 個, want 1\n出力: %s", len(sources), out)
			}
			if v, _ := sources[0].Attr("srcset"); v == "" {
				t.Errorf("srcset が無い\n出力: %s", out)
			}
			for name, v := range sources[0].Attrs {
				if want, ok := tt.want[name]; name != "srcset" && (!ok || v != want) {
					t.Errorf("source の %s = %q, want %q（有無 %v）\n出力: %s", name, v, want, ok, out)
				}
			}
			for name := range tt.want {
				if _, ok := sources[0].Attr(name); !ok {
					t.Errorf("source の %s が落ちた\n出力: %s", name, out)
				}
			}
		})
	}

	// GitHub も img の srcset を落とす（MD-072）
	checkAttrCases(t, []attrCase{
		{"88 img の srcset", `<img src="a.png" srcset="b.png 2x" sizes="50vw">`, "img", "srcset", "", true},
		{"88 img の sizes", `<img src="a.png" srcset="b.png 2x" sizes="50vw">`, "img", "sizes", "", true},
	}, Options{})
}

// srcsetOf は、srcset が v の <source> を変換した後の、候補（場所と添え書き）を返す。source が無ければ ok は偽。
// 場所がローカルなら、指すファイルのパスに直す。
func srcsetOf(t *testing.T, v, baseDir string) (got []string, ok bool, out string) {
	t.Helper()

	out = renderBase(t, pictureSource(`srcset="`+v+`"`), baseDir)
	if src, _ := onlyImg(t, out).Attr("src"); localPathOf(t, src) != baseDir+"/l.png" {
		t.Errorf("img の src = %q, want %s/l.png を指すもの\n出力: %s", src, baseDir, out)
	}
	sources := byTag(scanElements(t, out), "source")
	if len(sources) == 0 {
		return nil, false, out
	}
	value, _ := sources[0].Attr("srcset")
	for _, c := range strings.Split(value, ",") {
		f := strings.Fields(c)
		if len(f) == 0 {
			continue
		}
		if strings.HasPrefix(f[0], localurl.Prefix) {
			f[0] = localPathOf(t, f[0])
		}
		got = append(got, strings.Join(f, " "))
	}
	return got, true, out
}

// TestRender_Srcset は、<source> の srcset の候補の書き換えと、落とす候補を検証する
// （UT-210 のケース 25〜31。根拠: FR-022, MD-072 / IMP-116, IMP-118。BUG-100）。
func TestRender_Srcset(t *testing.T) {
	const baseDir = "/docs"

	tests := []struct {
		name, srcset string
		want         []string // nil なら source のタグごと無くなる
	}{
		{"25 候補 1 つ", "d.png", []string{"/docs/d.png"}},
		// **`a.png,` の末尾の `,` を場所に含めない**
		{"26 添え書きの無い候補の後ろに 2x", "a.png, b.png 2x", []string{"/docs/a.png", "/docs/b.png 2x"}},
		{"26 空白の無い区切り", "a.png 1x,b.png 1.5x", []string{"/docs/a.png 1x", "/docs/b.png 1.5x"}},
		{"26 幅の添え書き", "a.png 800w, b.png 1600w", []string{"/docs/a.png 800w", "/docs/b.png 1600w"}},
		{"26 余分な空白", "  a.png  ,  b.png  2x  ", []string{"/docs/a.png", "/docs/b.png 2x"}},
		{"27 リモートと絶対パス", "https://example.com/a.png 2x, /img/b.png", []string{"https://example.com/a.png 2x", "/img/b.png"}},
	}
	// 28: その候補だけが落ち、後ろの b.png が残る / 29: その候補だけなら、source のタグごと無くなる
	for _, bad := range []struct{ name, candidate string }{
		{"data: の URL", "data:image/png;base64,AAAA"}, // 中の `,` は場所の一部（HTML の決まり）
		{"ドライブ文字", "C:/img/a.png"},
		{"画像でない拡張子", "a.txt"},
		{"拡張子が無い", "a"},
		{"知らない添え書き", "a.png 2y"},
		{"桁の多い幅", "a.png 100000w"},
		{"添え書きが 2 つ", "a.png 2x 3x"},
	} {
		tests = append(tests,
			struct {
				name, srcset string
				want         []string
			}{"28 " + bad.name, bad.candidate + " , b.png", []string{"/docs/b.png"}},
			struct {
				name, srcset string
				want         []string
			}{"29 " + bad.name + "だけ", bad.candidate, nil})
	}
	tests = append(tests, struct {
		name, srcset string
		want         []string
	}{"29 空文字", "", nil})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, out := srcsetOf(t, tt.srcset, baseDir)
			if tt.want == nil {
				if ok {
					t.Errorf("source が残っている（候補 %q）\n出力: %s", got, out)
				}
				return
			}
			if !ok || strings.Join(got, " | ") != strings.Join(tt.want, " | ") {
				t.Errorf("候補 = %q（有無 %v）, want %q\n出力: %s", got, ok, tt.want, out)
			}
		})
	}

	t.Run("29 srcset の無い source", func(t *testing.T) {
		out := renderBase(t, pictureSource(`media="(min-width: 1px)"`), baseDir)
		if n := len(byTag(scanElements(t, out), "source")); n != 0 {
			t.Errorf("source が %d 個, want 0\n出力: %s", n, out)
		}
		onlyImg(t, out)
	})

	// 30: スキームを、そのまま通さない（画像の記法と同じく、ローカルのパスとして書き換わるか落ちる）
	t.Run("30 javascript: と file:", func(t *testing.T) {
		// 後ろに b.png を置く（source ごと消えただけの形を、合格にしない）
		got, ok, out := srcsetOf(t, "javascript:alert(1) 2x, b.png", baseDir)
		if !ok || len(got) != 1 || got[0] != "/docs/b.png" || strings.Contains(out, "javascript:") {
			t.Errorf("javascript: の候補 = %q, want /docs/b.png だけ\n出力: %s", got, out)
		}
		got, ok, out = srcsetOf(t, "file:///etc/a.png", baseDir)
		if !ok || len(got) != 1 || got[0] != "/docs/file:/etc/a.png" {
			t.Errorf("file: の候補 = %q, want /docs/file:/etc/a.png（ローカルのパスとして書き換わる）\n出力: %s", got, out)
		}
	})

	// 31: 画像の記法と同じ版が付く（書き換えた画像を F5 で取り直す。BUG-026）
	t.Run("31 版", func(t *testing.T) {
		dir := t.TempDir()
		img := filepath.Join(dir, "a.png")
		if err := os.WriteFile(img, []byte("abc"), 0o644); err != nil {
			t.Fatal(err)
		}
		if mtime := time.Unix(1, 0); os.Chtimes(img, mtime, mtime) != nil {
			t.Fatal("前提: 更新日時を決められない")
		}
		out := renderBase(t, pictureSource(`srcset="a.png 2x"`), dir)
		sources := byTag(scanElements(t, out), "source")
		if len(sources) != 1 {
			t.Fatalf("source が %d 個, want 1\n出力: %s", len(sources), out)
		}
		if v, _ := sources[0].Attr("srcset"); !strings.HasSuffix(v, "?v=3b9aca00-3 2x") {
			t.Errorf("srcset = %q, want ?v=3b9aca00-3 2x で終わる\n出力: %s", v, out)
		}
	})
}

// TestRender_TOMLImage は、TOML の Front Matter がある文書でも、画像の URL を 1 回だけ書き換えることを検証する
// （UT-210 のケース 22〜24。根拠: MD-071, FR-022 / IMP-118, IMP-116, IMP-125。BUG-097）。
//
// **22 だけが要である**——直す前は、TOML の Front Matter があって生 HTML の無い文書でだけ、`/__local/` が 2 度重なった。
func TestRender_TOMLImage(t *testing.T) {
	const image = "\n![x](a.png)\n"
	for _, tt := range []struct{ name, source string }{
		{"22 TOML の Front Matter、生 HTML なし", tomlFM(`title = "a"`) + image},
		{"23 YAML の Front Matter", yamlFM("title: a") + image},
		{"23 TOML と生 HTML", tomlFM(`title = "a"`) + image + "\n<p>q</p>\n"},
		{"23 Front Matter なし", image},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// 鍵を渡す（アプリは必ず渡す。**鍵が無いと Front Matter の器が出ず、この不具合の形にならない**）
			out := renderBaseKey(t, tt.source, "/docs")
			src, _ := onlyImg(t, out).Attr("src")
			if got := localPathOf(t, src); got != "/docs/a.png" {
				t.Errorf("src が指すパス = %q, want /docs/a.png（/__local/ が 2 度重ならない）\nsrc: %s", got, src)
			}
		})
	}

	t.Run("24 TOML の本文の中の画像の記法と生 HTML", func(t *testing.T) {
		source := tomlFM("# ![x](b.png)\na = \"<img src='c.png'>\"") + "# T\n"
		_, _, fm := oneFrontMatterBase(t, source, "/docs")
		bodies := domByClass(fm, "div", "front-matter-body")
		if len(bodies) != 1 {
			t.Fatalf("div.front-matter-body が %d 個, want 1\n%s", len(bodies), domRender(fm))
		}
		var paths []string
		for _, n := range domByTag(bodies[0], "img") {
			src, _ := domAttr(n, "src")
			paths = append(paths, localPathOf(t, src))
		}
		if strings.Join(paths, " ") != "/docs/b.png /docs/c.png" {
			t.Errorf("画像が指すパス = %q, want /docs/b.png と /docs/c.png（どちらも 1 回だけ書き換える）\n%s", paths, domRender(bodies[0]))
		}
		// 二重の書き換えを避ける手立て（変換ごとの値）を、出力のどこにも残さない（ケース 18 と同じ見方）
		a, b := renderBaseKey(t, source, "/docs"), renderBaseKey(t, source, "/docs")
		if a != b {
			t.Errorf("2 回の変換で出力が違う\n1 回目: %s\n2 回目: %s", a, b)
		}
		if raw, err := url.PathUnescape(a); err == nil && strings.Contains(raw, imageMarkPrefix) {
			t.Errorf("印が出力に残っている\n出力: %s", a)
		}
	})
}

// renderBaseKey は、目印の鍵を決めて変換する（Front Matter の器は鍵があるときだけ出る）。
func renderBaseKey(t *testing.T, source, baseDir string) string {
	t.Helper()

	res, err := New().Render([]byte(source), Options{BaseDir: baseDir, RefKey: testRefKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	return res.HTML
}

// oneFrontMatterBase は、baseDir を渡して変換し、ただ 1 つの Front Matter の器を返す。
func oneFrontMatterBase(t *testing.T, source, baseDir string) (string, *html.Node, *html.Node) {
	t.Helper()

	out := renderBaseKey(t, source, baseDir)
	doc := parseDOM(t, out)
	fms := domByClass(doc, "div", "front-matter")
	if len(fms) != 1 {
		t.Fatalf("div.front-matter が %d 個, want 1\n出力: %s", len(fms), out)
	}
	return out, doc, fms[0]
}

// unescapePath は百分率エンコードを解く。
func unescapePath(t *testing.T, s string) string {
	t.Helper()

	v, err := url.PathUnescape(s)
	if err != nil {
		t.Fatalf("%q を解けない: %v", s, err)
	}
	return v
}
