package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// renderStuck は、色付けの部品が回り続けうる文書を描く。終わらなければ、待ち続けずに失敗にする。
func renderStuck(t *testing.T, in string) string {
	t.Helper()
	var (
		res Result
		err error
	)
	withinLimit(t, func() { res, err = New().Render([]byte(in), Options{RefKey: testRefKey}) })
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	return res.HTML
}

// TestRender_HighlightEndless は、色付けの部品（chroma）の規則が同じ所を回り続ける言語でも、文書が開くことを検証する
// （UT-208 のケース 13〜15。根拠: MD-030, FR-111, NFR-011 / IMP-114。4.258.0。BUG-186）。
//
// **回り続けない中身（ふつうの設定）も見る。** jungle と squid は、中身によらず色を付けない（中身から前もって見分けられない）。
// sml は規則の 1 か所だけを直したので、ふつうのコードの色は残る。
func TestRender_HighlightEndless(t *testing.T) {
	fence := func(lang, body string) string { return "# 題\n\n````" + lang + "\n" + body + "\n````\n\n終わり\n" }
	for _, tt := range []struct {
		name, lang, body string
		want             bool // 色が付くか
	}{
		// ケース 13: 直す前は、変換が終わらなかった中身。1 つ目は、公開文書にあった行の形。
		{"13 jungle の引用符の行", "jungle", "round.sourcePath = source\n' 端末ごとの注釈", false},
		{"13 jungle の数字の行", "jungle", "240x240.resourcePath = a", false},
		{"13 squid", "squid", "::|", false},
		{"13 sml の名前の無い exception", "sml", "exception", true},
		{"13 sml の注釈の付いた exception", "sml", "exception (* 名前 *) Empty\nval x = 1", true},
		// ケース 14: 回り続けない中身と、言語の別の書き方。
		{"14 jungle のふつうの行", "jungle", "project.manifest = manifest.xml", false},
		{"14 Jungle", "Jungle", "' a", false},
		{"14 ファイルの名前の jungle", "monkey.jungle", "' a", false},
		{"14 squid のふつうの行", "squid", "http_port 3128", false},
		{"14 squid.conf", "squid.conf", "::|", false},
		{"14 squidconf", "squidconf", "::|", false},
		{"14 sml のふつうの行", "sml", "exception Empty\nfun f x = raise Empty", true},
		// ケース 15: ほかの言語の中に書いたもの。chroma は中のブロックを、その言語の規則に渡す。外側の色は残る。
		{"15 markdown の中の jungle", "markdown", "# 見出し\n\n```jungle\n' a\n```\n\n終わり", true},
		{"15 markdown の中の squid", "md", "# 見出し\n\n```squid\n::|\n```\n\n終わり", true},
		{"15 org の中の jungle", "org", "* 見出し\n\n#+BEGIN_SRC jungle\n' a\n#+END_SRC\n", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := renderStuck(t, fence(tt.lang, tt.body))
			dom := parseDOM(t, got)
			pres := domByTag(dom, "pre")
			if len(pres) != 1 {
				t.Fatalf("pre が %d 個, want 1\n出力: %.500s", len(pres), got)
			}
			if c := isColored(pres[0]); c != tt.want || domHasClass(pres[0], "chroma") != tt.want {
				t.Errorf("色 = %v（pre の chroma のクラス = %v）, want %v\n出力: %.500s", c, domHasClass(pres[0], "chroma"), tt.want, got)
			}
			if s := strings.TrimRight(domText(pres[0]), "\n"); s != strings.TrimRight(tt.body, "\n") {
				t.Errorf("文字が変わった: %q, want %q", s, tt.body)
			}
			if p := domByTag(dom, "p"); len(p) != 1 || domText(p[0]) != "終わり" {
				t.Errorf("後ろの段落が無い\n出力: %.500s", got)
			}
		})
	}

	// ケース 14: sml に足した規則が、名前の続く exception の色を変えない（名前は「型の名前」の色のまま）。
	t.Run("14 sml の名前の色", func(t *testing.T) {
		got := renderStuck(t, fence("sml", "exception Empty\nexception !! of int"))
		for _, want := range []string{`<span class="kr">exception</span> <span class="nc">Empty</span>`, `<span class="kr">exception</span> <span class="nc">!!</span>`} {
			if !strings.Contains(got, want) {
				t.Errorf("%s が無い\n出力: %.500s", want, got)
			}
		}
	})

	// ケース 13: 生 HTML の <pre lang> も同じ goldmark を通る。
	t.Run("13 pre lang", func(t *testing.T) {
		pres := domByTag(parseDOM(t, renderStuck(t, "<pre lang=\"jungle\">\n' a\n</pre>\n")), "pre")
		if len(pres) != 1 || isColored(pres[0]) || !strings.Contains(domText(pres[0]), "' a") {
			t.Errorf("pre が 1 つで、色が無く、文字が残っていない: %d 個", len(pres))
		}
	})
}

// TestRender_HighlightPanic は、色付けの部品が落ちた（パニックした）ブロックだけを色なしで出し、文書の残りは今までどおりに描くことを
// 検証する（UT-208 のケース 16。根拠: MD-030, FR-111 / IMP-022, IMP-114。4.258.0。BUG-186）。
func TestRender_HighlightPanic(t *testing.T) {
	in := "# 題\n\n```yang\n/* a /* b */\nleaf name { type string; }\n```\n\n間\n\n```yang\nleaf name { type string; }\n```\n\n" +
		"````markdown\n# 中\n\n```yang\n/* a /* b */\n```\n````\n\n- 終わり\n"
	dom := parseDOM(t, renderStuck(t, in))
	blocks := domByClass(dom, "div", "code-block")
	if len(blocks) != 3 {
		t.Fatalf("div.code-block が %d 個, want 3", len(blocks))
	}
	for i, want := range []struct {
		colored bool
		lines   int
		text    string
	}{
		{false, 2, "/* a /* b */\nleaf name { type string; }"},
		{true, 1, "leaf name { type string; }"},
		{false, 5, "# 中\n\n```yang\n/* a /* b */\n```"},
	} {
		b := blocks[i]
		if c := isColored(b); c != want.colored {
			t.Errorf("%d 番目の色 = %v, want %v", i, c, want.colored)
		}
		// 途中まで書いた分を残さない: 行の包みは 1 行に 1 つ、pre も 1 つだけ。
		if n := len(domByClass(b, "span", "line")); n != want.lines {
			t.Errorf("%d 番目の span.line が %d 個, want %d", i, n, want.lines)
		}
		if n := len(domByTag(b, "pre")); n != 1 {
			t.Errorf("%d 番目の pre が %d 個, want 1", i, n)
		}
		if s := strings.TrimSpace(domText(b)); s != want.text {
			t.Errorf("%d 番目の文字 = %q, want %q", i, s, want.text)
		}
		wantDomAttr(t, "コードブロック", b, "data-ref", testRefKey+":code:"+string(rune('0'+i)), "")
	}
	if li := domFind(dom, func(n *html.Node) bool { return n.Data == "li" }); len(li) != 1 {
		t.Errorf("後ろのリストが無い")
	}
}
