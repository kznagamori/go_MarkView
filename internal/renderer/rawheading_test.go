package renderer

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestRender_RawHeadings は、生 HTML で書いた見出しが、Markdown の見出しと同じ一覧に並び、同じ決まりのアンカーを持つことを
// 確かめる（UT-203 のケース 11〜21。根拠: FR-040, MD-021 / IMP-117。4.200.0。BUG-139）。
//
// 期待値は、GitHub の公開ファイルの生 HTML の見出し（約 1,600 個）で確かめた形を写したもの。
func TestRender_RawHeadings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Heading
	}{
		{"11 寄せた見出し", `<h1 align="center">Foo Bar</h1>`,
			[]Heading{{1, "Foo Bar", "user-content-foo-bar"}}},
		{"11 段落の途中", "a <h3>Foo</h3> b",
			[]Heading{{3, "Foo", "user-content-foo"}}},
		{"11 大文字のタグ", "<H2>Foo</H2>",
			[]Heading{{2, "Foo", "user-content-foo"}}},

		// 連番は、Markdown の見出しと合わせて文書の順に付ける
		{"12 重複の連番", "## Foo\n\n<h2>Foo</h2>\n\n## Foo\n\n<h3>Foo</h3>",
			[]Heading{{2, "Foo", "user-content-foo"}, {2, "Foo", "user-content-foo-1"}, {2, "Foo", "user-content-foo-2"},
				{3, "Foo", "user-content-foo-3"}}},
		{"12 生 HTML が先", "<h1>Foo</h1>\n\n# Foo",
			[]Heading{{1, "Foo", "user-content-foo"}, {1, "Foo", "user-content-foo-1"}}},

		// 改行は消え、字下げの半角空白は 1 つずつハイフンになる。アウトラインの文字は、画面と同じく詰める
		{"13 改行と字下げ", "<h1 align=\"center\">\n  Foo Bar\n</h1>",
			[]Heading{{1, "Foo Bar", "user-content---foo-bar"}}},
		{"13 br", "<h1>Foo<br>\n  Bar<br>Baz</h1>",
			[]Heading{{1, "Foo Bar Baz", "user-content-foo--barbaz"}}},

		{"14 書き手の id", `<h2 id="custom">Foo</h2>`,
			[]Heading{{2, "Foo", "user-content-foo"}}},
		{"14 アンカーと同じ id", `<h2 id="foo">Foo</h2>`,
			[]Heading{{2, "Foo", "user-content-foo"}}},
		{"14 スラッグが空なら書き手の id", `<h2 id="custom">→</h2>`,
			[]Heading{{2, "→", "user-content-custom"}}},

		{"15 要素の中", "<details><summary><h3>A</h3></summary>\n\n## B\n\n</details>\n\n<table><tr><td><h4>C</h4></td></tr></table>\n\n" +
			"<a href=\"https://example.com\"><h2>D</h2></a>\n\n> <h5>E</h5>\n\n- <h6>F</h6>",
			[]Heading{{3, "A", "user-content-a"}, {2, "B", "user-content-b"}, {4, "C", "user-content-c"}, {2, "D", "user-content-d"},
				{5, "E", "user-content-e"}, {6, "F", "user-content-f"}}},

		// 文字の無い見出しは、アウトラインに並べない。画像の代替テキストは、Markdown の見出しと同じく文字に数える
		{"16 画像の代替テキスト", `<h1 align="center"><img src="https://example.com/a.png" alt="Logo"> Foo</h1>`,
			[]Heading{{1, "Foo", "user-content--foo"}}}, // 代替テキストは、文字が無いときだけ（4.215.0。BUG-154）
		{"16 画像だけ", `<h1><img src="https://example.com/a.png" alt="Logo"></h1>`,
			[]Heading{{1, "Logo", ""}}},
		{"16 画像が 2 つだけ", "<h1>\n  <img src=\"a.png\" alt=\"a\">\n  <img src=\"b.png\" alt=\"b\">\n</h1>",
			[]Heading{{1, "a b", "user-content-----"}}},
		{"16 代替テキストの無い画像だけ", "<h1>\n  <img src=\"https://example.com/a.png\">\n</h1>", []Heading{}},
		{"16 中身が無い", "<h2></h2>\n\n## Foo", []Heading{{2, "Foo", "user-content-foo"}}},

		{"17 文字参照と中の要素", `<h2>A &amp; <b>b</b> <code>&lt;c&gt;</code></h2>`,
			[]Heading{{2, "A & b <c>", "user-content-a--b-c"}}},
		{"17 絵文字のショートコード", `<h2> :rocket: Foo</h2>`,
			[]Heading{{2, "🚀 Foo", "user-content--rocket-foo"}}}, // 文字は絵文字、アンカーは名前（UT-237。4.207.0）

		// 空行をはさむと、中は Markdown として読まれる
		{"18 Markdown の中身", "<h1 align=\"center\">\n\n**Foo** [bar](https://example.com)\n\n</h1>",
			[]Heading{{1, "Foo bar", "user-content-foo-bar"}}},

		// 見出しの範囲は、ブラウザと同じ決まりで決まる
		{"19 閉じのタグの数字が違う", "<h3>Foo</h2>\n\nbar", []Heading{{3, "Foo", "user-content-foo"}}},
		{"19 閉じていない", "<h2>Foo\n\n## Bar", []Heading{{2, "Foo", "user-content-foo"}, {2, "Bar", "user-content-bar"}}},

		// Markdown の見出しの中の生 HTML の見出しは、ブラウザが外側を閉じるので、内側だけが見出しになる
		{"19 見出しの中の見出し", "## <h2 id=\"faq\">Foo</h2>\n\n## Foo",
			[]Heading{{2, "Foo", "user-content-foo"}, {2, "Foo", "user-content-foo-1"}}},

		{"19 入れ子の見出し", "<h1>A <b><h2>B</h2></b> C</h1>",
			[]Heading{{1, "A C", "user-content-a--c"}, {2, "B", "user-content-b"}}},

		// 見出しとして出ないもの
		{"20 コードと注釈", "```\n<h1>A</h1>\n```\n\n`<h1>B</h1>`\n\n<!-- <h1>C</h1> -->\n\n<h1>D</h1>",
			[]Heading{{1, "D", "user-content-d"}}},

		// Markdown の見出しは、生 HTML の見出しがあっても変わらない（アンカーの元の文字・空の見出し）
		{"21 Markdown の見出し", "<h1>A</h1>\n\n## :rocket: Foo\n\n## ???\n\n## ![logo](a.png) Bar\n\n## 計算量 $O(n)$",
			[]Heading{{1, "A", "user-content-a"}, {2, "🚀 Foo", "user-content-rocket-foo"}, {2, "???", ""},
				{2, "Bar", "user-content--bar"}, {2, "計算量 O(n)", "user-content-計算量-on"}}},
		// 同じ見出しは、どの書き方でも同じ文字になる（ケース 30。4.215.0。BUG-154）
		{"30 画像の書き方", "## <img src=\"a.png\" alt=\"ロゴ\"> A\n\n<h2><img src=\"a.png\" alt=\"ロゴ\"> A</h2>\n\n## ![ロゴ](a.png) A\n\n" +
			"## <img src=\"a.png\" alt=\"ロゴ\">\n\n<h2><img src=\"a.png\" alt=\"ロゴ\"></h2>\n\n## ![ロゴ](a.png)",
			[]Heading{{2, "A", "user-content--a"}, {2, "A", "user-content--a-1"}, {2, "A", "user-content--a-2"},
				{2, "ロゴ", ""}, {2, "ロゴ", ""}, {2, "ロゴ", ""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := mustRender(t, tt.in)
			if !reflect.DeepEqual(res.Headings, tt.want) {
				t.Errorf("Headings = %#v\nwant %#v\n出力: %s", res.Headings, tt.want, res.HTML)
			}

			// 一覧の ID を持つ見出しの要素が、同じ順で本文にある（アウトラインの移動。IMP-224）。
			var got, want []string
			for _, h := range domFind(parseDOM(t, res.HTML), isHeadingElement) {
				if id, ok := domAttr(h, "id"); ok {
					got = append(got, h.Data+"#"+id)
				}
			}
			for _, h := range tt.want {
				if h.ID != "" {
					want = append(want, "h"+string(rune('0'+h.Level))+"#"+h.ID)
				}
			}
			if tt.name == "16 代替テキストの無い画像だけ" {
				want = []string{"h1#user-content---"} // 一覧に並べなくても、アンカーは GitHub と同じく付ける
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("見出しの要素 = %q, want %q\n出力: %s", got, want, res.HTML)
			}
		})
	}
}

// TestRender_RawHeadings_AuthorID は、書き手の id でもアンカーでも、同じ見出しへ移れることを確かめる（UT-203 のケース 14。
// MD-021, AR-053）。GitHub は、書き手の id を見出しに残し、アンカーを隣の要素に付ける。
func TestRender_RawHeadings_AuthorID(t *testing.T) {
	t.Run("違う id は、見出しの中の先頭に残す", func(t *testing.T) {
		res := mustRender(t, `<h2 id="cus&quot;tom">Foo</h2>`)
		h := domFind(parseDOM(t, res.HTML), isHeadingElement)[0]
		first := h.FirstChild
		if id, _ := domAttr(first, "id"); first.Data != "span" || id != `user-content-cus"tom` || first.FirstChild != nil {
			t.Errorf("見出しの先頭が、書き手の id を持つ空の span でない\n出力: %s", res.HTML)
		}
		if got := domText(h); got != "Foo" {
			t.Errorf("見出しの文字 = %q, want %q", got, "Foo")
		}
	})
	t.Run("アンカーと同じ id なら、何も足さない", func(t *testing.T) {
		res := mustRender(t, `<h2 id="foo">Foo</h2>`)
		if want := `<h2 id="user-content-foo">Foo</h2>`; !strings.Contains(res.HTML, want) {
			t.Errorf("出力 = %s, want %s を含む", res.HTML, want)
		}
	})
}

// TestRender_RawHeadings_NoTrace は、変換の途中で使う印が出力に残らず、描くたびに同じ HTML になることを確かめる（UT-203 の
// ケース 22。IMP-117。コメントの書き込みの確かめ（IMP-139）は、描いた HTML が同じことに頼る）。
func TestRender_RawHeadings_NoTrace(t *testing.T) {
	for name, in := range map[string]string{
		"ふつうの文書":        "<h1>A</h1>\n\n## B\n\n## ???",
		"見出しが属性の値に入る":   "<h1>A</h1>\n\n<p title='\n\n## B\n\n'>x</p>\n\n## C",
		"見出しが注釈に入る":     "<h1>A</h1>\n\n<p>x <!--\n\n## B\n\n-->\n\n## C",
		"木にできないほど深い入れ子": "<h1>A</h1>\n\n## B\n\n## B\n\n" + strings.Repeat("<div>", 600) + "\n\n## C",
	} {
		t.Run(name, func(t *testing.T) {
			first, second := mustRender(t, in), mustRender(t, in)
			if first.HTML != second.HTML || !reflect.DeepEqual(first.Headings, second.Headings) {
				t.Errorf("2 回の結果が違う\n1 回目: %.300s %v\n2 回目: %.300s %v", first.HTML, first.Headings, second.HTML, second.Headings)
			}
			if strings.Contains(first.HTML, headingMarkPrefix) {
				t.Errorf("印が残っている\n出力: %.600s", first.HTML)
			}
		})
	}

	// 木にできなくても、Markdown の見出しのアンカーは失わない
	res := mustRender(t, "<h1>A</h1>\n\n## B\n\n## B\n\n"+strings.Repeat("<div>", 600)+"\n\nx")
	want := []Heading{{2, "B", "user-content-b"}, {2, "B", "user-content-b-1"}}
	if !reflect.DeepEqual(res.Headings, want) || !strings.Contains(res.HTML, `<h2 id="user-content-b-1">B</h2>`) {
		t.Errorf("Headings = %v, want %v\n出力: %.300s", res.Headings, want, res.HTML)
	}
}

// TestRender_RawHeadings_TOMLBody は、TOML の Front Matter を本文として描いた部分の見出しを、一覧にもアンカーにも入れない
// ことを確かめる（UT-203 のケース 23。IMP-125。`GitHub view` でしか見せない）。
func TestRender_RawHeadings_TOMLBody(t *testing.T) {
	res, err := New().Render([]byte("+++\na = \"<h2>Foo</h2>\"\n+++\n\n<h1>Foo</h1>\n"), Options{RefKey: testRefKey})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Heading{{1, "Foo", "user-content-foo"}}; !reflect.DeepEqual(res.Headings, want) {
		t.Errorf("Headings = %v, want %v\n出力: %s", res.Headings, want, res.HTML)
	}
	for _, h := range domByTag(parseDOM(t, res.HTML), "h2") {
		if id, ok := domAttr(h, "id"); ok {
			t.Errorf("Front Matter の見出しに id=%q が付いている", id)
		}
	}
}

// TestRender_RawHeadings_FakeTOMLBody は、書き手が Front Matter の器のクラスを書いても、中の Markdown の見出しがアンカーを失わない
// ことを確かめる（UT-203 のケース 23。NFR-030）。
func TestRender_RawHeadings_FakeTOMLBody(t *testing.T) {
	res := mustRender(t, "<div class=\"front-matter-body\">\n\n## A\n\n<h2>B</h2>\n\n</div>")
	if want := []Heading{{2, "A", "user-content-a"}}; !reflect.DeepEqual(res.Headings, want) || !strings.Contains(res.HTML, `<h2 id="user-content-a">A</h2>`) {
		t.Errorf("Headings = %v, want %v\n出力: %s", res.Headings, want, res.HTML)
	}
}

func isHeadingElement(n *html.Node) bool {
	return len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6'
}

func mustRender(t *testing.T, in string) Result {
	t.Helper()
	res, err := New().Render([]byte(in), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	return res
}
