package renderer

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは、注釈の位置（UT-233。FR-160, FR-161, MD-093 / IMP-139, IMP-121）と、注釈が行番号の目印と確かめの
// 並びに現れないこと（UT-218 のケース 19、UT-230 のケース 23〜28。BUG-098）を検証する（4.172.0）。
//
// **形（MD-093）が合うかは、ここでは見ない**——注釈の中身の読み方は document の UT-124 が見る。

// commentSpans は、注釈の範囲と末尾の並びの始まりを、比べやすい形にする。
func commentSpans(cb CommentBlocks) string {
	s := ""
	for _, it := range cb.Items {
		s += fmt.Sprintf("[%d,%d)", it.Span.Start, it.Span.Stop)
		if it.AfterList {
			s += "L"
		}
		s += " "
	}
	return s + fmt.Sprintf("tail=%d", cb.Tail)
}

// commentsOf は、Render と Locate の両方で注釈の位置を求め、**同じであることを確かめて**返す（UT-233 のケース 11）。
func commentsOf(t *testing.T, source string) CommentBlocks {
	t.Helper()

	locs := locate(t, source)
	res, err := New().Render([]byte(source), Options{RefKey: testRefKey})
	if err != nil {
		t.Fatalf("Render(%q) がエラーを返した: %v", source, err)
	}
	if a, b := commentSpans(locs.Comments), commentSpans(res.Comments); a != b {
		t.Errorf("Locate と Render の結果が違う（読むときと書くときで、別のコメントを指す）\nLocate: %s\nRender: %s\n入力: %q", a, b, source)
	}
	return locs.Comments
}

// TestCommentBlocks は、注釈の集め方と範囲を検証する（UT-233 のケース 1〜11・13〜19）。
func TestCommentBlocks(t *testing.T) {
	// 集めないもの（UT-013）
	none := []struct{ name, source string }{
		{"1: フェンスの中", "```\n<!-- a -->\n```\n"},
		{"1: 字下げのコードの中", "p\n\n    <!-- a -->\n"},
		{"1: リストの項目の中", "- x\n\n  <!-- a -->\n"},
		{"1: 引用の中", "> <!-- a -->\n"},
		{"1: 脚注の定義の中", "p[^1]\n\n[^1]: n\n\n    <!-- a -->\n"},
		{"2: 文の途中", "文 <!-- a -->\n"},
		{"2: 1 行に 2 つ", "<!-- a --><!-- b -->\n"},
		{"2: 後ろに文がある", "<!-- a --> 文\n"},
		{"2: <div> の中", "<div>\n<!-- a -->\n</div>\n"},
		{"3: 閉じの無い注釈", "p\n\n<!-- a\n"},
		// 始まりの `<!--` と終わりの `-->` が重なる。**確かめずに間を切り出すと panic し、文書が開けなくなる**
		{"3: <!-->", "p\n\n<!-->\n"},
		{"3: <!--->", "p\n\n<!--->\n"},
		{"13: 空のファイル", ""},
		{"16: 注釈の後ろに全角の空白", "p\n\n<!-- a -->\u3000\n"},
		{"16: 注釈の後ろに改行しない空白", "p\n\n<!-- a -->\u00a0\n"},
	}
	for _, tt := range none {
		t.Run(tt.name, func(t *testing.T) {
			if got := commentsOf(t, tt.source); len(got.Items) != 0 || got.Tail != 0 {
				t.Errorf("Comments = %s, want 無し（Tail は 0）", commentSpans(got))
			}
		})
	}

	tests := []struct{ name, source, want string }{
		{"3: 中身の無い注釈 <!---->", "p\n\n<!---->\n", "[3,10) tail=0"},
		{"4: 末尾の 1 つ", "p\n\n<!-- a -->\n", "[3,13) tail=0"},
		{"5: 途中の 1 つ（末尾の並びは無い）", "<!-- a -->\n\np\n", "[0,10) tail=1"},
		{"6: 形の合わないものも入り、間と後ろの空行は挟んでよい",
			"<!-- a -->\n\np\n\n<!-- b -->\n\n<!-- TODO -->\n\n", "[0,10) [15,25) [27,40) tail=1"},
		{"7: 3 行にわたり、中に空行がある", "p\n\n<!-- a\n\nb -->\n", "[3,16) tail=0"},
		// **構文木の最後の子だけを見る実装は、後ろに定義があるのに「末尾」とする**（次に付けたコメントが定義の前へ入る）
		{"8: 後ろにリンク参照の定義", "[x]\n\n<!-- a -->\n\n[x]: https://example.com\n", "[5,15) tail=1"},
		{"8: 後ろに脚注の定義", "p[^1]\n\n<!-- a -->\n\n[^1]: n\n", "[7,17) tail=1"},
		{"9: 前の注釈でないブロックがリストか",
			"- a\n\n<!-- a -->\n<!-- b -->\n\np\n\n<!-- c -->\n", "[5,15)L [16,26)L [31,41) tail=2"},
		{"9・13: 注釈だけの文書", "<!-- a -->\n", "[0,10) tail=0"},
		// 頭の空白（3 つまで）は範囲に入る。1 つだけ字下げした注釈は、リストの外
		{"15: 字下げした注釈", "- a\n\n <!-- a -->\n   <!-- b\nc -->  \n", "[5,16)L [17,34)L tail=0"},
		// 全角の空白と NBSP は画面に 1 行分の高さで出る。空白とみなすと、後ろに本文があるのに「末尾」とする
		{"16: 後ろに全角の空白だけの段落", "p\n\n<!-- a -->\n\n\u3000\n", "[3,13) tail=1"},
		{"10: YAML の Front Matter", "---\na: 1\n---\np\n\n<!-- a -->\n", "[16,26) tail=0"},
		{"10: TOML の Front Matter", "+++\na = 1\n+++\np\n\n<!-- a -->\n", "[17,27) tail=0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := commentSpans(commentsOf(t, tt.source)); got != tt.want {
				t.Errorf("Comments = %s, want %s", got, tt.want)
			}
		})
	}

	// 11: 実際の文書でも、Render と Locate の結果が同じ（数そのものは見本を足すと変わるので、1 つ以上だけを見る）
	t.Run("11: testdata/showcase.md", func(t *testing.T) {
		if got := commentsOf(t, string(readShowcase(t))); len(got.Items) == 0 {
			t.Error("注釈が 1 つも無い（見本には、途中と末尾のコメントがある。UT-214）")
		}
	})

	// 17: 本文の始まり。注釈の前に本文があるかを見るのに使う（取り除き方の 2。IMP-139）
	for source, want := range map[string]int{
		"p\n": 0, "---\na: 1\n---\np\n": 13, "+++\na = 1\n+++\np\n": 14, "---\na: 1\n": 0,
	} {
		if got := locate(t, source).Body; got != want {
			t.Errorf("17: %q: Body = %d, want %d", source, got, want)
		}
	}

	// 18: 閉じていない注釈で終わる生 HTML があるか。**両方向である**——いつも真なら、コメントを付けるたびに文書を 2 回描き、
	// 1 MB の文書で 1 秒近くかかる（NFR-012）
	for source, want := range map[string]bool{
		"</div>\n<!-- x\n\ny -->\n":       true,  // 空行でブロックが終わり、注釈が閉じていない
		"- a\n\n  <!-- x\ny -->\n":        true,  // リストの項目の外の行で、ブロックが終わる
		"<title><!-- x\n\ny\n":            true,  // 文字にするタグ（tagfilter）の後ろの注釈も、注釈として読まれる
		"<div title=\"a\n\nb\">\n":        false, // 注釈ではない（タグの途中は見ない）
		"p\n\n<!-- x\n":                   true,
		"</div>\n<!-- x -->\n":            false,
		"<div>\n\np\n\n</div>\n":          false, // 閉じていない要素は、途中ではない
		"<p align=\"center\">a < b</p>\n": false,
		"p <!-- x -->\n":                  false,
		"p\n\n<!-- L1: x -->\n":           false,
	} {
		if got := locate(t, source).OpenComment; got != want {
			t.Errorf("18: %q: OpenComment = %v, want %v", source, got, want)
		}
	}

	// 19: 本文の指紋。注釈のほかが同じなら同じで、種類の並び（Blocks）が同じでも、深さか中身が違えば違う
	digest := func(source string) string { return fmt.Sprintf("%x", locate(t, source).Digest) }
	for _, tt := range []struct {
		name, a, b string
		same       bool
	}{
		{"注釈の有無", "p\n\n<!-- L1: x -->\n\nq\n", "p\n\nq\n", true},
		{"Front Matter の有無", "---\na: 1\n---\np\n", "p\n", true},
		{"段落の文字", "p\n", "q\n", false},
		{"入れ子の深さ", "- a\n\n\n| a |\n| - |\n", "- a\n  | a |\n  | - |\n", false},
		{"コードブロックの空の行", "- ```\n  a\n", "- ```\n  a\n\n\n", false},
		{"中身の無いコードブロックの空の行", "- ```\n", "- ```\n\n\n", false},
		{"図の末尾の空の行", "- ```mermaid\n  graph TD\n", "- ```mermaid\n  graph TD\n\n\n", true},
		{"見出しの段", "# a\n", "## a\n", false},
	} {
		if got := digest(tt.a) == digest(tt.b); got != tt.same {
			t.Errorf("19 %s: 指紋が同じか = %v, want %v", tt.name, got, tt.same)
		}
	}

	t.Run("14: 図と画像のファイル", func(t *testing.T) {
		r := New()
		opts := Options{RefKey: testRefKey}
		files := map[string]func() (Result, error){
			"PlantUML": func() (Result, error) {
				return r.RenderPlantUMLFile([]byte("<!-- L1: x -->\n\n@startuml\nA -> B\n@enduml\n"), opts)
			},
			"Mermaid":  func() (Result, error) { return r.RenderMermaidFile([]byte("<!-- L1: x -->\ngraph TD\n"), opts) },
			"WaveDrom": func() (Result, error) { return r.RenderWaveDromFile([]byte("<!-- L1: x -->\n{ signal: [] }\n"), opts) },
			"画像":       func() (Result, error) { return r.RenderImageFile("/docs/a.png", "v") },
		}
		for name, f := range files {
			res, err := f()
			if err != nil {
				t.Fatalf("%s: エラー = %v", name, err)
			}
			if len(res.Comments.Items) != 0 {
				t.Errorf("%s: Comments = %s, want 無し（コメントを読むのは Markdown だけ。FR-160）", name, commentSpans(res.Comments))
			}
		}
	})
}

// TestCommentBlocks_BodyUnchanged は、末尾にコメントを足しても本文の HTML が変わらないことを検証する
// （UT-233 のケース 12、UT-230 のケース 28、UT-227 のケース 20。FR-161——本文を描き直さなくてよい根拠）。
func TestCommentBlocks_BodyUnchanged(t *testing.T) {
	for _, tt := range []struct{ name, source string }{
		{"段落だけ", "p\n"},
		{"基本の文書（脚注を含む）", linesBasicDoc}, // 脚注の一覧の位置に、注釈の行の番号が出ない（BUG-098）
		{"YAML の Front Matter", "---\ntitle: a\n---\np\n"},
		{"画像のある TOML の文書", tomlFM(`title = "a"`) + "\n![x](a.png)\n"}, // 画像の URL が変わらない（BUG-097）
		{"生 HTML のある文書", "<div align=\"center\">x</div>\n\n<img src=\"a.png\">\n"},
		{"数式と図", "$$\nx\n$$\n\n```mermaid\ngraph TD\n```\n\n```plantuml\nA -> B\n```\n\n$y$\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			squeeze := func(s string) string {
				for strings.Contains(s, "\n\n") {
					s = strings.ReplaceAll(s, "\n\n", "\n")
				}
				return strings.Trim(s, "\n")
			}
			before := squeeze(renderBaseKey(t, tt.source, "/docs"))
			after := squeeze(renderBaseKey(t, tt.source+"\n<!-- L1: x -->\n", "/docs"))
			if before != after {
				t.Errorf("本文の HTML が変わった\n前: %s\n後: %s", before, after)
			}
		})
	}
}

// TestLocate_CommentsNotInBlocks は、確かめに使うブロックの並びに、一番外側の注釈を含めないことを検証する
// （UT-218 のケース 19。根拠: FR-161 / IMP-121, IMP-139）。
func TestLocate_CommentsNotInBlocks(t *testing.T) {
	const table = "| a |\n| - |\n| 1 |\n"
	with := locate(t, "p\n\n<!-- L1: x -->\n\n"+table+"\n<!-- TODO -->\n").Blocks
	without := locate(t, "p\n\n"+table).Blocks
	if len(without) == 0 || !reflect.DeepEqual(with, without) {
		t.Errorf("Blocks = %v, want %v（注釈の 2 行を除いた文書と同じ）", with, without)
	}
	// 対: ほかの生 HTML のブロックは数える（数えないと、書き込みが生 HTML を壊しても気づかない）
	if got := locate(t, "p\n\n<div>x</div>\n").Blocks; !reflect.DeepEqual(got, []string{"Paragraph", "HTMLBlock"}) {
		t.Errorf("Blocks = %v, want [Paragraph HTMLBlock]", got)
	}
}

// TestRender_LineMarkers_Comments は、中身が注釈だけのブロックに行の目印を付けないことを検証する
// （UT-230 のケース 23〜27。根拠: FR-028, FR-161 / IMP-129, IMP-139。BUG-098）。
//
// 直す前は、注釈のすぐ後ろの表・リスト・引用の先頭の行番号が、注釈の行の番号になった（後ろの要素の目印が中の要素に
// 付くため、注釈の番号が消えない）。**23〜26 と 27 は両方向である**——27 が無いと、生 HTML のブロックの目印をすべて
// 落とす実装が通る。
func TestRender_LineMarkers_Comments(t *testing.T) {
	// 23・24: 注釈・空行・後ろのブロック。注釈の行（1）が目印に現れず、後ろのブロックの行が合う。
	for _, tt := range []struct {
		name, after string
		want        []lineMark
	}{
		{"23 表", "| a | b |\n| - | - |\n| 1 | 2 |\n", []lineMark{{"thead", 3}, {"tr", 5}}},
		{"24 リスト", "- x\n", []lineMark{{"li", 3}}},
		{"24 引用", "> x\n", []lineMark{{"p", 3}}},
		{"24 見出し", "# x\n", []lineMark{{"h1", 3}}},
		{"24 段落", "x\n", []lineMark{{"p", 3}}},
		{"24 コードブロック", "```go\nx\n```\n", []lineMark{{"div.code-block", 4}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, els := renderLines(t, "<!-- note -->\n\n"+tt.after)
			wantLineMarks(t, res, els, tt.want)
		})
	}

	marksIn := func(t *testing.T, source string) (int, string) {
		t.Helper()
		res, els := renderLines(t, source)
		return len(withClass(byTag(els, "span"), "line-mark")), res.HTML
	}
	for _, tt := range []struct {
		name, source string
		want         int
	}{
		// 25: 一番外側かどうかを見ない
		{"25 リストの項目の中", "- a\n\n  <!-- n -->\n", 0},
		{"25 引用の中", "> <!-- n -->\n>\n> b\n", 0},
		// 26: 注釈と空白だけでできているもの（コメントとして読む形かどうかは見ない）
		{"26 1 行に 2 つ", "<!-- a --><!-- b -->\n", 0},
		{"26 3 行にわたる", "<!-- a\nb\nc -->\n", 0},
		{"26 中身の無い注釈", "<!-- -->\n", 0},
		{"26 <!-->", "<!-->\n", 0},
		{"26 <!--->", "<!--->\n", 0},
		// 27: 注釈のほかに中身があるもの（過検出の検査）
		{"27 後ろに要素", "<!-- a --><b>x</b>\n", 1},
		{"27 要素の中の注釈", "<div><!-- a --></div>\n", 1},
		{"27 後ろに文字", "<!-- a --> 文字\n", 1},
		{"27 後ろに全角の空白", "<!-- a -->\u3000\n", 1}, // 画面では 1 行分の高さを持つ
		{"27 閉じのタグだけ", "</div>\n", 1},
		{"27 サニタイズで消えるタグだけ", "<link>\n", 1}, // E2E-412 の確認内容 7 の検証用データが使う形
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, out := marksIn(t, tt.source); got != tt.want {
				t.Errorf("span.line-mark が %d 個, want %d\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_FrontMatterBody_Links は、TOML の本文の裸の URL を、はじめから GitHub の範囲でリンクにすることを検証する
// （UT-227 のケース 18・19・21。根拠: MD-070, FR-072 / IMP-125, IMP-138。BUG-099）。
//
// この部分は `GitHub view` でしか見せないので、既定の表示の範囲と、それを広げる目印は要らない。
func TestRender_FrontMatterBody_Links(t *testing.T) {
	const (
		url  = "https://example.com/aを見る"
		toml = "# 注 " + url
	)
	isRange := func(n *html.Node) bool { _, ok := domAttr(n, linkAttrGitHub); return ok }

	t.Run("18 TOML の中", func(t *testing.T) {
		_, _, fm := oneFrontMatter(t, tomlFM(toml)+"# T\n")
		bodies := domByClass(fm, "div", "front-matter-body")
		if len(bodies) != 1 {
			t.Fatalf("div.front-matter-body が %d 個, want 1\n%s", len(bodies), domRender(fm))
		}
		as := domByTag(bodies[0], "a")
		if len(as) != 1 || domText(as[0]) != url {
			t.Fatalf("a が %d 個で、文字は %q, want 1 個で %q\n%s", len(as), texts(as), url, domRender(bodies[0]))
		}
		if href, _ := domAttr(as[0], "href"); unescapePath(t, href) != url {
			t.Errorf("href = %q, want %q（百分率エンコードは問わない）", href, url)
		}
		if n := domFind(bodies[0], isRange); len(n) != 0 {
			t.Errorf("%s の目印がある（広げる範囲は無い）\n%s", linkAttrGitHub, domRender(bodies[0]))
		}
	})

	// 21: どの段・どの形の URL でも同じ（1 段目の `www.` と日本語のホスト、2 段目の角括弧と生 HTML の中、範囲の中の 2 つ目の
	// URL）。**18 だけなら、`https://` の 1 段目だけを広げる実装が通る。**
	for _, tt := range []struct{ name, toml, want string }{
		{"21 www.", "# 注 www.example.com/aを見る", "www.example.com/aを見る"},
		{"21 日本語のホスト", "# 注 https://日本語.jp/a を見る", "https://日本語.jp/a"},
		{"21 閉じていない角括弧の後ろ", "# [注 https://example.com/aを見る", url},
		{"21 生 HTML のブロックの中", "a = '''\n\n<div>https://example.com/aを見る</div>\n\n'''", url},
		{"21 範囲の中の 2 つ目の URL", "# https://example.com/aとhttps://example.com/b", "https://example.com/aとhttps://example.com/b"},
		{"21 2 段目でも 2 つ目の URL", "# [注 https://example.com/aとhttps://example.com/b", "https://example.com/aとhttps://example.com/b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, _, fm := oneFrontMatter(t, tomlFM(tt.toml)+"# T\n")
			bodies := domByClass(fm, "div", "front-matter-body")
			if len(bodies) != 1 {
				t.Fatalf("div.front-matter-body が %d 個, want 1\n%s", len(bodies), domRender(fm))
			}
			as := domByTag(bodies[0], "a")
			if len(as) != 1 || domText(as[0]) != tt.want {
				t.Errorf("a が %d 個で、文字は %q, want 1 個で %q\n%s", len(as), texts(as), tt.want, domRender(bodies[0]))
			}
			marked := func(n *html.Node) bool { _, ok := domAttr(n, "data-link"); return ok || isRange(n) }
			if n := domFind(bodies[0], marked); len(n) != 0 {
				t.Errorf("目印がある（TOML の本文には付けない。IMP-125）\n%s", domRender(bodies[0]))
			}
		})
	}

	// **TOML の中の決まりを、本文へ広げない**（UT-235 のケース 12 と同じ）
	t.Run("19 本文の同じ行", func(t *testing.T) {
		_, doc, fm := oneFrontMatter(t, tomlFM(toml)+"\n"+toml+"\n")
		var body []*html.Node
		for _, n := range domFind(doc, isRange) {
			if !domInside(n, func(p *html.Node) bool { return p == fm }) {
				body = append(body, n)
			}
		}
		if len(body) != 1 {
			t.Fatalf("本文の %s の span が %d 個, want 1\n%s", linkAttrGitHub, len(body), domRender(doc))
		}
		if v, _ := domAttr(body[0], linkAttrGitHub); v != testRefKey+":"+url {
			t.Errorf("%s = %q, want %q", linkAttrGitHub, v, testRefKey+":"+url)
		}
		if as := domByTag(body[0], "a"); len(as) != 1 || domText(as[0]) != "https://example.com/a" {
			t.Errorf("既定の表示のリンク = %q, want https://example.com/a の 1 つ", texts(as))
		}
	})
}
