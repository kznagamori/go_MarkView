package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// isColored は、色の付いた文字（行を包む span.line / span.cl のほかの span）が n の中にあるかを返す。
func isColored(n *html.Node) bool {
	return len(domFind(n, func(c *html.Node) bool {
		return c.Data == "span" && !domHasClass(c, "line") && !domHasClass(c, "cl")
	})) > 0
}

// TestRender_HighlightLongYAML は、長い行のために色付けに時間のかかる YAML を、色を付けずに出すことを検証する
// （UT-208 のケース 5〜9。根拠: MD-030, NFR-011 / IMP-114。4.256.0。BUG-184）。
//
// **両方向を見る。** 遅いものだけを見ると「長い行があれば色を付けない」実装が通り、証明書や鍵の長い行を持つ実際の文書
// （kubeconfig など。遅くない）から色が消える。
//
// 手間は、字句ごとに、行の終わり（改行を含む）までの字数を足したもの。`[` が n 個の行では (n+1)(n+2)/2 になる
// ——2,826 個で 3,997,378、2,827 個で 4,000,206。上限は 400 万である。
func TestRender_HighlightLongYAML(t *testing.T) {
	fence := func(lang, body string) string { return "```" + lang + "\n" + body + "\n```\n" }
	lines := func(line string, n int) string { return strings.TrimSuffix(strings.Repeat(line+"\n", n), "\n") }
	for _, tt := range []struct {
		name, in string
		want     bool // 色が付くか
	}{
		// ケース 5: 上限の両側。
		{"5 上限の手前", fence("yaml", strings.Repeat("[", 2826)), true},
		{"5 上限を超える", fence("yaml", strings.Repeat("[", 2827)), false},
		{"5 数の並び", fence("yaml", "a: 1\nt: ["+strings.Repeat("1,", 1600)+"1]\nb: 2"), false},
		// ケース 6: 長くても遅くない行（証明書や鍵の文字。kubeconfig の形）。
		{"6 証明書の長い行", fence("yaml", "a: 1\nk: "+strings.Repeat("LS0tLS1CRUdJTiBD", 400)), true},
		{"6 長い文章の行", fence("yaml", "k: "+strings.Repeat("長い文章、", 2000)), true},
		// ケース 7: 200 字以下の行は数えない。201 字の行は、何本もの手間を足す。
		{"7 200 字の行が 200 本", fence("yaml", lines(strings.Repeat("[", 200), 200)), true},
		{"7 201 字の行が 200 本", fence("yaml", lines(strings.Repeat("[", 201), 200)), false},
		// ケース 8: YAML の別名と、生 HTML の pre lang。ほかの言語は変えない。
		{"8 yml", fence("yml", strings.Repeat("[", 3000)), false},
		{"8 大文字", fence("YAML", strings.Repeat("[", 3000)), false},
		{"8 pre lang", "<pre lang=\"yaml\">" + strings.Repeat("[", 3000) + "</pre>\n", false},
		{"8 json は変えない", fence("json", strings.Repeat("[", 3000)), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			pres := domByTag(parseDOM(t, got), "pre")
			if len(pres) != 1 {
				t.Fatalf("pre が %d 個, want 1\n出力: %.500s", len(pres), got)
			}
			if c := isColored(pres[0]); c != tt.want || domHasClass(pres[0], "chroma") != tt.want {
				t.Errorf("色 = %v（pre の chroma のクラス = %v）, want %v\n出力: %.500s", c, domHasClass(pres[0], "chroma"), tt.want, got)
			}
		})
	}

	// ケース 9: 10 万字の 1 行。待たせず、文字・言語・目印・行の包みは今までどおり。
	t.Run("9 10 万字の行", func(t *testing.T) {
		body := "a: 1\nt: [" + strings.Repeat("1,", 50000) + "1]\nb: 2"
		var (
			res Result
			err error
		)
		withinLimit(t, func() { res, err = New().Render([]byte(fence("yaml", body)), Options{RefKey: testRefKey}) })
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		blocks := domByClass(parseDOM(t, res.HTML), "div", "code-block")
		if len(blocks) != 1 {
			t.Fatalf("div.code-block が %d 個, want 1\n出力: %.500s", len(blocks), res.HTML)
		}
		wantDomAttr(t, "コードブロック", blocks[0], "data-lang", "yaml", res.HTML[:200])
		wantDomAttr(t, "コードブロック", blocks[0], "data-ref", testRefKey+":code:0", res.HTML[:200])
		if got := strings.TrimSpace(domText(blocks[0])); got != body {
			t.Errorf("文字が変わった（%d 字, want %d 字）: %.80q", len(got), len(body), got)
		}
		if n := len(domByClass(blocks[0], "span", "line")); n != 3 {
			t.Errorf("span.line が %d 個, want 3", n)
		}
		if isColored(blocks[0]) {
			t.Errorf("色が付いた\n出力: %.500s", res.HTML)
		}
	})
}

// TestRender_HighlightLongLine は、YAML のほかの遅い言語と、Markdown のコードブロックの中のブロックも、同じ決まりで色を付けないことを
// 検証する（UT-208 のケース 10〜12。根拠: MD-030, NFR-011 / IMP-114。4.257.0。BUG-185）。
func TestRender_HighlightLongLine(t *testing.T) {
	fence := func(lang, body string) string { return "````" + lang + "\n" + body + "\n````\n" }
	inner := func(lang, body string) string {
		return "# 見出し\n\n```" + lang + "\n" + body + "\n```\n\n終わり"
	}
	for _, tt := range []struct {
		name, in string
		want     bool // 色が付くか
	}{
		// ケース 10: 遅い言語。どれも 1 行が 3,000 字ほどで、1 字か 2 字ごとに字句になる。
		{"10 makefile", fence("makefile", strings.Repeat("{", 3000)), false},
		{"10 java", fence("java", strings.Repeat("1 ", 1500)), false},
		{"10 typescript", fence("typescript", strings.Repeat("a.", 1500)), false},
		{"10 tsx", fence("tsx", strings.Repeat("a.", 1500)), false},
		{"10 powershell", fence("ps1", strings.Repeat("[", 3000)), false},
		// ケース 11: 長くても遅くない行。
		{"11 java の長い注釈", fence("java", "// "+strings.Repeat("長い注釈、", 1200)), true},
		{"11 makefile の短い行", fence("makefile", strings.TrimSuffix(strings.Repeat("a: b c\n\techo $(X)\n", 300), "\n")), true},
		// ケース 12: Markdown のコードブロックの中のブロック。数えるのは中のブロックだけで、文章の長い行は数えない。
		{"12 中の yaml", fence("markdown", inner("yaml", strings.Repeat("[", 3000))), false},
		{"12 中の java", fence("md", inner("java", strings.Repeat("1 ", 1500))), false},
		{"12 中の yaml の証明書", fence("markdown", inner("yaml", "k: "+strings.Repeat("LS0tLS1CRUdJTiBD", 400))), true},
		{"12 中の json は変えない", fence("markdown", inner("json", strings.Repeat("[", 3000))), true},
		{"12 文章の長い行", fence("markdown", "# T\n\n"+strings.Repeat("a b ", 2000)), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			pres := domByTag(parseDOM(t, got), "pre")
			if len(pres) != 1 {
				t.Fatalf("pre が %d 個, want 1\n出力: %.500s", len(pres), got)
			}
			if c := isColored(pres[0]); c != tt.want || domHasClass(pres[0], "chroma") != tt.want {
				t.Errorf("色 = %v（pre の chroma のクラス = %v）, want %v\n出力: %.500s", c, domHasClass(pres[0], "chroma"), tt.want, got)
			}
		})
	}
}

// TestRender_FrontMatterLongYAML は、Front Matter の原文も同じ決まりで色を付けないことを検証する
// （UT-227 のケース 32。根拠: MD-073, NFR-011 / IMP-125, IMP-114。4.256.0。BUG-184）。表は変わらない。
func TestRender_FrontMatterLongYAML(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value string
		want  bool
	}{
		{"遅い行", strings.Repeat("-", 100000), false},
		{"長くても遅くない行", strings.Repeat("LS0tLS1CRUdJTiBD", 400), true},
	} {
		t.Run("32 "+tt.name, func(t *testing.T) {
			source := yamlFM("a: 1\nt: " + tt.value)
			var (
				res Result
				err error
			)
			withinLimit(t, func() { res, err = New().Render([]byte(source), Options{RefKey: testRefKey}) })
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			doc := parseDOM(t, res.HTML)
			src := domByClass(doc, "div", "front-matter-source")
			if len(src) != 1 {
				t.Fatalf("div.front-matter-source が %d 個, want 1", len(src))
			}
			if got := strings.TrimSpace(domText(src[0])); got != strings.TrimSpace(source) {
				t.Errorf("原文が変わった（%d 字, want %d 字）: %.80q", len(got), len(source), got)
			}
			if n := len(domByClass(src[0], "span", "line")); n != 4 {
				t.Errorf("原文の span.line が %d 個, want 4", n)
			}
			if c := isColored(src[0]); c != tt.want {
				t.Errorf("原文の色 = %v, want %v\n出力: %.500s", c, tt.want, res.HTML)
			}
			if tables := domByClass(doc, "div", "front-matter-table"); len(tables) != 1 || !strings.Contains(domText(tables[0]), tt.value) {
				t.Errorf("表に値が出ない（表 %d 個）", len(tables))
			}
		})
	}
}
