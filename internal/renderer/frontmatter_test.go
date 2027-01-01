package renderer

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは Front Matter の区間（UT-211）と器（UT-227）を検証する（4.116.0〜4.120.0。
// 根拠: MD-073, FR-029, UI-057 / IMP-111, IMP-125。BUG-042）。表の形と値の書き方は
// frontmatteryaml_test.go（UT-228）と frontmattertoml_test.go（UT-229）が見る。

// bodyTags は出力の要素の名前を文書の順に返す（鍵が空の変換の「本文に何が出るか」を見る）。
func bodyTags(els []element) []string {
	tags := make([]string, len(els))
	for i, e := range els {
		tags[i] = e.Tag
	}
	return tags
}

// TestRender_FrontMatterRegion は Front Matter の区間の決め方を、本文に何が出るかで検証する
// （UT-211 のケース 1〜22。根拠: MD-073, FR-029 / IMP-111, IMP-125。BUG-042, BUG-171）。
//
// 鍵は空文字とする（Front Matter の器を出さない。器は UT-227）。**Front Matter とみなさないケースを
// 先に書く**（UT-013）。ケース 1〜7 を欠くと、どの `---` でも Front Matter にする実装が通る——1 行目の
// 水平線や、`---` で始まる文書の本文が消える。BUG-042 の (a) はケース 10、(b) は 2、(c) は 11、(d) は 12。
func TestRender_FrontMatterRegion(t *testing.T) {
	tests := []struct {
		name string
		in   string
		tags []string // 本文の要素の名前（文書の順）
		text []string // 本文に出る文字（出力の文字に含まれること）
		none []string // 本文に出ない文字
	}{
		// ケース 1: 閉じの区切りが無ければ本文として描く。4.116.0 から前処理は先頭に空行を足さない
		// （位置のずれは 0。UT-218 のケース 7）。
		{"1 閉じが無い", "---\na: 1", []string{"hr", "p"}, []string{"a: 1"}, nil},
		// ケース 2: 1 行目が - 4 つ（BUG-042 の (b)。v1.2.0-rc.4 は Front Matter として読んだ）。
		{"2 1行目がハイフン4つ", "----\na: 1\n---\n# T", []string{"hr", "h2", "h1"}, []string{"a: 1", "T"}, nil},
		// ケース 3: 行頭に空白 1 つ（行頭の空白は許さない。MD-073）。
		{"3 行頭に空白", " ---\na: 1\n---", []string{"hr", "h2"}, []string{"a: 1"}, nil},
		// ケース 4: ... と、文字の数の違う ---- は閉じの区切りではない。閉じが無いので本文に出る。
		{"4 閉じがドット3つ", "---\na: 1\n...\n# T", []string{"hr", "p", "h1"}, []string{"a: 1"}, nil},
		{"4 閉じがハイフン4つ", "---\na: 1\n----\n# T", []string{"hr", "h2", "h1"}, []string{"a: 1"}, nil},
		// ケース 5: 開きと閉じが違う。
		{"5 開きと閉じが違う", "+++\na = 1\n---\n# T", []string{"h2", "h1"}, []string{"+++", "a = 1"}, nil},
		// ケース 6: 開きの区切りは 1 行目だけ。
		{"6 1行目が空行", "\n---\na: 1\n---", []string{"hr", "h2"}, []string{"a: 1"}, nil},
		// ケース 7: 文書の途中の --- は水平線。
		{"7 途中の水平線", "# H\n\npara\n\n---\n\npara2", []string{"h1", "p", "hr", "p"}, []string{"para2"}, nil},
		// ケース 15: 文字の数の違いと行頭の空白を区切りとしない規則は TOML にも当てる（4.120.0）。
		{"15 プラス4つ", "++++\na = 1\n++++\n# T", []string{"p", "h1"}, []string{"a = 1"}, nil},
		{"15 プラスの行頭に空白", " +++\na = 1\n+++\n# T", []string{"p", "h1"}, []string{"a = 1"}, nil},

		// ケース 8・9: Front Matter の行が本文に現れない。本文は h1 だけ。
		{"8 YAML", "---\ntitle: t\n---\n# T", []string{"h1"}, []string{"T"}, []string{"title"}},
		{"9 TOML", "+++\ntitle = \"t\"\n+++\n# T", []string{"h1"}, []string{"T"}, []string{"title"}},
		// ケース 10: 読めない YAML でも本文に出さない（BUG-042 の (a)）。
		{"10 読めないYAML", "---\na: [1\n---\n# T", []string{"h1"}, []string{"T"}, []string{"a:", "[1"}},
		// ケース 11: 中の - だけの行で閉じない（BUG-042 の (c)）。Front Matter は 1〜4 行目。
		{"11 中にハイフンだけの行", "---\n-\na: 1\n---\n# T", []string{"h1"}, []string{"T"}, []string{"a: 1"}},
		// ケース 12: 区切りの後ろの空白は開きも閉じも許す（BUG-042 の (d)。Claude の案）。
		{"12 区切りの後ろの空白", "--- \t\na: 1\n---  \n# T", []string{"h1"}, []string{"T"}, []string{"a: 1"}},
		// ケース 12 の 2 つ目: 開きの行が --- ちょうどで、閉じの行の後ろだけに空白がある形（4.121.0）。
		// v1.2.0-rc.4 は、この形で閉じの行の空白を許さず本文に出した（BUG-042 の (d)）。1 つ目の入力は
		// 開きの行にも空白があるため、v1.2.0-rc.4 でも Front Matter になり、(d) を捕まえない。
		{"12 閉じの行の後ろだけに空白", "---\na: 1\n---  \n# T", []string{"h1"}, []string{"T"}, []string{"a: 1"}},
		// ケース 13: TOML も区切りの後ろの空白を許す。
		{"13 TOMLの区切りの後ろの空白", "+++ \na = 1\n+++\t\n# T", []string{"h1"}, []string{"T"}, []string{"a = 1"}},
		// ケース 14・16〜19: 一番外が対応表でなければ、水平線と本文（4.242.0。BUG-171）。
		{"14 中身が無い", "---\n---\n# T", []string{"hr", "hr", "h1"}, []string{"T"}, nil},
		{"14 空行だけ", "---\n\n  \n---\n# T", []string{"hr", "hr", "h1"}, []string{"T"}, nil},
		{"16 文字", "---\n\nhello\nworld\n\n---\n# T", []string{"hr", "p", "hr", "h1"}, []string{"hello\nworld"}, nil},
		{"16 表", "---\nT | D\n-- | --\na | b\n---\n# U", []string{"hr", "table", "thead", "tr", "th", "th", "tbody", "tr", "td", "td", "hr", "h1"}, []string{"a"}, nil},
		{"16 引用符の中のコロン", "---\n\n\"a: 1\"\n\n---", []string{"hr", "p", "hr"}, []string{"a: 1"}, nil},
		{"17 リスト", "---\n- a: 1\n- b: 2\n---\n# T", []string{"hr", "ul", "li", "li", "hr", "h1"}, []string{"a: 1", "b: 2"}, nil},
		{"18 注釈だけ", "---\n# 注釈だけ\n---\n# T", []string{"hr", "h1", "hr", "h1"}, []string{"注釈だけ"}, nil},
		{"19 HTML のブロック", "---\n\n<div align=\"center\">\n  <h1>題</h1>\n</div>\n\n---\n\n本文", []string{"hr", "div", "h1", "hr", "p"}, []string{"題", "本文"}, nil},
		// ケース 20: 対応表なら、値が空でも、注釈や空行が前にあっても、中が空でも Front Matter。
		{"20 値が空", "---\na:\n---\n# T", []string{"h1"}, nil, []string{"a:"}},
		{"20 前に空行と注釈", "---\n\n# 注釈\na: 1\n---\n# T", []string{"h1"}, nil, []string{"注釈", "a: 1"}},
		{"20 空の対応表", "---\n{}\n---\n# T", []string{"h1"}, nil, []string{"{}"}},
		// ケース 21: 読めないものは、今どおり本文に出さない。
		{"21 読めない文字", "---\n\n**a**: b: c\n\n---\n# T", []string{"h1"}, nil, []string{"a", "b: c"}},
		// ケース 22: TOML は、中身を見ない。
		{"22 中身の無い TOML", "+++\n+++\n# T", []string{"h1"}, nil, []string{"+++"}},
		{"22 注釈だけの TOML", "+++\n# 注釈\n+++\n# T", []string{"h1"}, nil, []string{"注釈"}},

		// UT-090 に従って足した境界値（4.115.0 までのテストから引き継いだもの）。
		{"区切りだけの文書", "---", []string{"hr"}, nil, nil},
		{"Front Matter だけの文書", "---\ntitle: T\n---\n", nil, nil, []string{"title"}},
		{"閉じの無い TOML", "+++\ntitle = \"T\"\n\n# H", []string{"p", "h1"}, []string{"+++", "title"}, nil},
		{"区切りの後ろに文字", "+++x\ntitle = \"T\"\n+++\n\n# H", []string{"p", "h1"}, []string{"+++x"}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			els := scanElements(t, got)

			if tags := bodyTags(els); !reflect.DeepEqual(tags, tt.tags) && !(len(tags) == 0 && len(tt.tags) == 0) {
				t.Errorf("本文の要素 = %v, want %v\n出力: %s", tags, tt.tags, got)
			}
			text := html.UnescapeString(stripTags(got))
			for _, want := range tt.text {
				if !strings.Contains(text, want) {
					t.Errorf("本文に %q が無い\n出力: %s", want, got)
				}
			}
			for _, ng := range tt.none {
				if strings.Contains(text, ng) {
					t.Errorf("本文に %q が出た（Front Matter の行を本文に出さない）\n出力: %s", ng, got)
				}
			}
		})
	}
}

// stripTags は HTML からタグを取り除いた文字を返す（本文に出た文字を見るためだけに使う）。
func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// frontMatterOf は鍵を付けて変換し、出力の木と div.front-matter の一覧を返す。
func frontMatterOf(t *testing.T, source string) (Result, *html.Node, []*html.Node) {
	t.Helper()

	res, err := New().Render([]byte(source), Options{RefKey: testRefKey})
	if err != nil {
		t.Fatalf("Render(%q) がエラーを返した: %v", source, err)
	}
	doc := parseDOM(t, res.HTML)
	return res, doc, domByClass(doc, "div", "front-matter")
}

// oneFrontMatter は div.front-matter が 1 つであることを確かめて返す。
func oneFrontMatter(t *testing.T, source string) (Result, *html.Node, *html.Node) {
	t.Helper()

	res, doc, fms := frontMatterOf(t, source)
	if len(fms) != 1 {
		t.Fatalf("div.front-matter が %d 個, want 1\n出力: %s", len(fms), res.HTML)
	}
	return res, doc, fms[0]
}

// wantDomAttr は木の要素 n の属性 name が want であることを確かめる。
func wantDomAttr(t *testing.T, what string, n *html.Node, name, want, out string) {
	t.Helper()

	got, ok := domAttr(n, name)
	if !ok {
		t.Errorf("%s に %s が無い。want %q\n出力: %s", what, name, want, out)
		return
	}
	if got != want {
		t.Errorf("%s の %s = %q, want %q\n出力: %s", what, name, got, want, out)
	}
}

// TestRender_FrontMatterContainer は Front Matter の器を検証する
// （UT-227 のケース 1〜11。根拠: FR-029, MD-073, UI-057, FR-060, AR-031, NFR-030 / IMP-125, IMP-111, IMP-116）。
//
// **Go は表と原文の両方を出し、どちらを見せるかはフロントエンドが決める**（IMP-125, IMP-268）。
// **器を出さないケースを先に書く**（UT-013）。ケース 1・2 と 3 は両方向である——1・2 だけなら「器を
// 出さない」実装が、3 だけなら鍵が無くても出す実装が通る。ケース 5 は、器がサニタイズを通ること
// （迂回経路を作らない。AR-031）と対である（UT-209 のケース 45）。
func TestRender_FrontMatterContainer(t *testing.T) {
	const yamlDoc = "---\ntitle: t\n---\n# T"

	// ケース 1: 鍵が空なら器を出さない（目印と同じ。IMP-120）。title は本文にも出ない。
	t.Run("1 鍵が空", func(t *testing.T) {
		got := render(t, yamlDoc)
		if n := len(withClass(byTag(scanElements(t, got), "div"), "front-matter")); n != 0 {
			t.Errorf("鍵が空なのに div.front-matter が %d 個\n出力: %s", n, got)
		}
		if strings.Contains(got, "title") {
			t.Errorf("title が出力に出た\n出力: %s", got)
		}
	})

	// ケース 2: Front Matter の無い文書 / 閉じの区切りの無い文書には器が無い。
	// 一番外が対応表でないもの（BUG-171）も同じ。
	for _, src := range []string{"# T\n\n本文", "---\na: 1", "---\n---", "---\n# 注釈だけ\n---", "---\nhello\n---", "---\n- a\n---"} {
		t.Run("2 器が無い "+strings.ReplaceAll(src, "\n", "⏎"), func(t *testing.T) {
			res, _, fms := frontMatterOf(t, src)
			if len(fms) != 0 {
				t.Errorf("div.front-matter が %d 個, want 0\n出力: %s", len(fms), res.HTML)
			}
		})
	}

	// ケース 3: 出力の先頭に器が 1 つ。目印・種類・行。中に表と原文が 1 つずつ。h1 は 4 行目。
	t.Run("3 YAML の器", func(t *testing.T) {
		res, doc, fm := oneFrontMatter(t, yamlDoc)
		body := domByTag(doc, "body")[0]
		first := body.FirstChild
		for first != nil && first.Type != html.ElementNode {
			first = first.NextSibling
		}
		if first != fm {
			t.Errorf("出力の最初の要素が器ではない（h1 より前に置く）\n出力: %s", res.HTML)
		}
		wantDomAttr(t, "器", fm, "data-ref", ref("frontmatter"), res.HTML)
		wantDomAttr(t, "器", fm, "data-format", "yaml", res.HTML)
		wantDomAttr(t, "器", fm, "data-line", ref("1"), res.HTML)
		tables := domByClass(fm, "div", "front-matter-table")
		sources := domByClass(fm, "div", "front-matter-source")
		if len(tables) != 1 || len(domByTag(tables[0], "table")) == 0 {
			t.Errorf("div.front-matter-table（table を持つ）が %d 個, want 1\n出力: %s", len(tables), res.HTML)
		}
		if len(sources) != 1 || len(domFind(sources[0], func(n *html.Node) bool { return n.Data == "pre" && domHasClass(n, "chroma") })) != 1 {
			t.Errorf("div.front-matter-source（pre.chroma を持つ）が %d 個, want 1\n出力: %s", len(sources), res.HTML)
		}
		h1 := domByTag(doc, "h1")
		if len(h1) != 1 {
			t.Fatalf("h1 が %d 個, want 1\n出力: %s", len(h1), res.HTML)
		}
		// Front Matter の行も数える（FR-028）。
		wantDomAttr(t, "h1", h1[0], "data-line", ref("4"), res.HTML)
	})

	// ケース 4: TOML も同じ形で data-format="toml"。
	t.Run("4 TOML の器", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, "+++\ntitle = \"t\"\n+++")
		wantDomAttr(t, "器", fm, "data-ref", ref("frontmatter"), res.HTML)
		wantDomAttr(t, "器", fm, "data-format", "toml", res.HTML)
		wantDomAttr(t, "器", fm, "data-line", ref("1"), res.HTML)
		if n := len(domByClass(fm, "div", "front-matter-table")); n != 1 {
			t.Errorf("div.front-matter-table が %d 個, want 1\n出力: %s", n, res.HTML)
		}
		if n := len(domByClass(fm, "div", "front-matter-source")); n != 1 {
			t.Errorf("div.front-matter-source が %d 個, want 1\n出力: %s", n, res.HTML)
		}
	})

	// ケース 5: 器の中に hidden が無い（隠すのはフロントエンド。IMP-268）。data-error も無い。
	t.Run("5 hidden が無い", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, yamlDoc)
		for _, n := range append([]*html.Node{fm}, domFind(fm, func(*html.Node) bool { return true })...) {
			if _, ok := domAttr(n, "hidden"); ok {
				t.Errorf("器の中の <%s> に hidden が付いている\n出力: %s", n.Data, res.HTML)
			}
		}
		if v, ok := domAttr(fm, "data-error"); ok {
			t.Errorf("読める Front Matter の器に data-error=%q が付いている\n出力: %s", v, res.HTML)
		}
	})

	// ケース 6: 原文は区切りの行を含めて書かれたとおり。各行が span.line。chroma の色付けで style は無い。
	// コードブロックではない（div.code-block で包まず、code: の目印と data-lang が無い）。
	t.Run("6 原文", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, yamlDoc)
		sources := domByClass(fm, "div", "front-matter-source")
		if len(sources) != 1 {
			t.Fatalf("div.front-matter-source が %d 個, want 1\n出力: %s", len(sources), res.HTML)
		}
		src := sources[0]
		// 閉じの区切りの行の後ろの改行の有無は問わない（IMP-125 は定めていない）。
		if got := strings.TrimSuffix(domText(src), "\n"); got != "---\ntitle: t\n---" {
			t.Errorf("原文 = %q, want %q\n出力: %s", got, "---\ntitle: t\n---", res.HTML)
		}
		if n := len(domByClass(src, "span", "line")); n != 3 {
			t.Errorf("原文の span.line が %d 個, want 3\n出力: %s", n, res.HTML)
		}
		pres := domByTag(src, "pre")
		if len(pres) != 1 || !domHasClass(pres[0], "chroma") {
			t.Errorf("原文の pre に chroma のクラスが無い\n出力: %s", res.HTML)
		}
		for _, n := range append([]*html.Node{fm}, domFind(fm, func(*html.Node) bool { return true })...) {
			if v, ok := domAttr(n, "style"); ok {
				t.Errorf("器の中の <%s> に style=%q がある（IMP-114）\n出力: %s", n.Data, v, res.HTML)
			}
			if v, ok := domAttr(n, "data-lang"); ok {
				t.Errorf("器の中の <%s> に data-lang=%q がある（コードブロックではない）\n出力: %s", n.Data, v, res.HTML)
			}
			if v, _ := domAttr(n, "data-ref"); strings.Contains(v, ":code:") {
				t.Errorf("器の中の <%s> に code: の目印 %q がある\n出力: %s", n.Data, v, res.HTML)
			}
		}
		if n := len(domByClass(fm, "", "code-block")); n != 0 || domInside(fm, func(p *html.Node) bool { return domHasClass(p, "code-block") }) {
			t.Errorf("器が div.code-block で包まれている、または中に code-block がある（FR-029, FR-060, UI-057）\n出力: %s", res.HTML)
		}
	})

	// ケース 7: 値の中の HTML と Markdown を描かない（MD-073）。
	t.Run("7 値の中のHTMLとMarkdown", func(t *testing.T) {
		res, doc, fm := oneFrontMatter(t, "---\ntitle: \"<b>x</b> & **y**\"\n---")
		tds := domByTag(fm, "td")
		if len(tds) != 1 || domText(tds[0]) != "<b>x</b> & **y**" {
			t.Errorf("表のセルの文字が %q でない\n出力: %s", "<b>x</b> & **y**", res.HTML)
		}
		if n := len(domByTag(doc, "b")) + len(domByTag(doc, "strong")); n != 0 {
			t.Errorf("値の中の HTML か Markdown が要素になった（b / strong が %d 個）\n出力: %s", n, res.HTML)
		}
	})

	// ケース 8: 読めない YAML。data-error はファイルの行（2 か 3）。表が無く、原文はある。本文は h1 だけ。
	t.Run("8 読めないYAML", func(t *testing.T) {
		res, doc, fm := oneFrontMatter(t, "---\na: [1\n---\n# T")
		if v, ok := domAttr(fm, "data-error"); !ok || (v != "2" && v != "3") {
			t.Errorf("data-error = %q（有無 %v）, want \"2\" か \"3\"\n出力: %s", v, ok, res.HTML)
		}
		if n := len(domByClass(fm, "div", "front-matter-table")); n != 0 {
			t.Errorf("読めないのに div.front-matter-table が %d 個\n出力: %s", n, res.HTML)
		}
		if n := len(domByClass(fm, "div", "front-matter-source")); n != 1 {
			t.Errorf("div.front-matter-source が %d 個, want 1\n出力: %s", n, res.HTML)
		}
		if n := len(domFind(fm, func(n *html.Node) bool { _, ok := domAttr(n, "data-line"); return n.Data == "tr" && ok })); n != 0 {
			t.Errorf("読めないのに tr の目印が %d 個\n出力: %s", n, res.HTML)
		}
		outside := domFind(domByTag(doc, "body")[0], func(n *html.Node) bool {
			return !domInside(n, func(p *html.Node) bool { return p == fm }) && n != fm
		})
		if len(outside) != 1 || outside[0].Data != "h1" {
			t.Errorf("器の外の要素が h1 だけでない（%d 個）\n出力: %s", len(outside), res.HTML)
		}
	})

	// ケース 9: 読めない TOML。行は toml.Unmarshal の誤りから取る（4.120.0）。
	t.Run("9 読めないTOML", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, "+++\na = \n+++")
		wantDomAttr(t, "器", fm, "data-error", "2", res.HTML)
		if n := len(domByClass(fm, "div", "front-matter-table")); n != 0 {
			t.Errorf("読めないのに div.front-matter-table が %d 個\n出力: %s", n, res.HTML)
		}
	})

	// ケース 10: 中身が無いときは表を出さない。原文は書かれたとおり（4.120.0）。
	for _, tt := range []struct {
		name, src string
		lines     int
	}{
		{"YAMLの空の対応表", "---\n{}\n---", 3},
		{"TOMLの区切りだけ", "+++\n+++", 2},
	} {
		t.Run("10 中身が無い "+tt.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, tt.src)
			if n := len(domByClass(fm, "div", "front-matter-table")); n != 0 {
				t.Errorf("中身が無いのに div.front-matter-table が %d 個\n出力: %s", n, res.HTML)
			}
			if v, ok := domAttr(fm, "data-error"); ok {
				t.Errorf("中身が無いだけで data-error=%q が付いた\n出力: %s", v, res.HTML)
			}
			sources := domByClass(fm, "div", "front-matter-source")
			if len(sources) != 1 {
				t.Fatalf("div.front-matter-source が %d 個, want 1\n出力: %s", len(sources), res.HTML)
			}
			if n := len(domByClass(sources[0], "span", "line")); n != tt.lines {
				t.Errorf("原文の span.line が %d 個, want %d\n出力: %s", n, tt.lines, res.HTML)
			}
		})
	}

	// ケース 11: 器が表と原文の両方の文字を含む。器は本文の構文木に入らない（h1 の id と Headings が、
	// Front Matter の無い # T と同じ）。
	t.Run("11 表と原文と構文木", func(t *testing.T) {
		res, doc, fm := oneFrontMatter(t, yamlDoc)
		var cells []string
		for _, c := range domFind(fm, func(n *html.Node) bool { return n.Data == "th" || n.Data == "td" }) {
			cells = append(cells, domText(c))
		}
		if !reflect.DeepEqual(cells, []string{"title", "t"}) {
			t.Errorf("表のセル = %q, want [title t]\n出力: %s", cells, res.HTML)
		}
		if sources := domByClass(fm, "div", "front-matter-source"); len(sources) != 1 || !strings.Contains(domText(sources[0]), "title: t") {
			t.Errorf("原文に title: t が無い\n出力: %s", res.HTML)
		}

		plain, err := New().Render([]byte("# T"), Options{RefKey: testRefKey})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		plainH1 := domByTag(parseDOM(t, plain.HTML), "h1")
		h1 := domByTag(doc, "h1")
		if len(h1) != 1 || len(plainH1) != 1 {
			t.Fatalf("h1 が %d / %d 個, want 1 / 1\n出力: %s", len(h1), len(plainH1), res.HTML)
		}
		gotID, _ := domAttr(h1[0], "id")
		wantID, _ := domAttr(plainH1[0], "id")
		if gotID != wantID {
			t.Errorf("h1 の id = %q, want %q（Front Matter の無い # T と同じ）", gotID, wantID)
		}
		if !reflect.DeepEqual(res.Headings, plain.Headings) {
			t.Errorf("Headings = %+v, want %+v", res.Headings, plain.Headings)
		}
	})
}
