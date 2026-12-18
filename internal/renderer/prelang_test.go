package renderer

import (
	"strings"
	"testing"
)

// TestRender_PreLang は、生 HTML の <pre lang> をフェンス付きのコードブロックと同じに扱うことを検証する（UT-209 の
// ケース 76〜79。根拠: MD-030, MD-072 / IMP-115, IMP-116, IMP-120。4.160.0。BUG-088）。
func TestRender_PreLang(t *testing.T) {
	// ケース 76: その言語のコードブロックになり、目印は h の番号
	for _, src := range []string{
		`<pre lang="go">fmt.Println(1)</pre>`,
		`<pre lang="GO">fmt.Println(1)</pre>`,
		`<pre lang="go"><code>fmt.Println(1)</code></pre>`,
		"<div>\n<pre lang=\"go\">\nfmt.Println(1)\n</pre>\n</div>\n",
	} {
		t.Run("76 "+src, func(t *testing.T) {
			res, els := renderWithKey(t, src, testRefKey)
			blocks := withClass(byTag(els, "div"), "code-block")
			if len(blocks) != 1 {
				t.Fatalf("div.code-block が %d 個, want 1\n出力: %s", len(blocks), res.HTML)
			}
			wantAttr(t, "data-lang", blocks[0], "data-lang", "go", res.HTML)
			wantAttr(t, "data-ref", blocks[0], "data-ref", ref("code:h0"), res.HTML)
			if len(withClass(els, "chroma")) == 0 {
				t.Errorf("chroma の色付けが無い\n出力: %s", res.HTML)
			}
			if strings.Contains(blocks[0].Text, "\n\n") || !strings.Contains(blocks[0].Text, "fmt.Println(1)") {
				t.Errorf("中の文字 = %q\n出力: %s", blocks[0].Text, res.HTML)
			}
			if pres := byTag(els, "pre"); len(pres) != 1 {
				t.Errorf("pre が %d 個, want 1（元の pre を残さない）\n出力: %s", len(pres), res.HTML)
			}
		})
	}

	// ケース 77: 数式・Mermaid・PlantUML（取り込み指令）・WaveDrom
	t.Run("77 math", func(t *testing.T) {
		res, els := renderWithKey(t, `<pre lang="math">x^2</pre>`, testRefKey)
		blocks := withClass(byTag(els, "div"), "math-block")
		if len(blocks) != 1 || !res.NeedsKaTeX {
			t.Fatalf("div.math-block が %d 個・NeedsKaTeX = %v\n出力: %s", len(blocks), res.NeedsKaTeX, res.HTML)
		}
		wantAttr(t, "data-fence", blocks[0], "data-fence", "1", res.HTML)
	})
	t.Run("77 mermaid", func(t *testing.T) {
		res, els := renderWithKey(t, `<pre lang="mermaid">graph TD; A-->B</pre>`, testRefKey)
		blocks := withClass(byTag(els, "div"), "code-block")
		if len(blocks) != 1 || !res.NeedsMermaid {
			t.Fatalf("div.code-block が %d 個・NeedsMermaid = %v\n出力: %s", len(blocks), res.NeedsMermaid, res.HTML)
		}
		wantAttr(t, "data-ref", blocks[0], "data-ref", ref("mermaid:h0"), res.HTML)
		wantAttr(t, "data-source", blocks[0], "data-source", "graph TD; A-->B", res.HTML) // フェンス付きと同じ（末尾の改行は付かない）
	})
	t.Run("77 plantuml の取り込み指令", func(t *testing.T) {
		res, els := renderWithKey(t, "<pre lang=\"plantuml\">\n@startuml\n!include x.puml\nA -> B\n@enduml\n</pre>\n", testRefKey)
		blocks := withClass(byTag(els, "div"), "code-block")
		if len(blocks) != 1 {
			t.Fatalf("div.code-block が %d 個\n出力: %s", len(blocks), res.HTML)
		}
		if _, ok := blocks[0].Attr("data-puml-error"); !ok {
			t.Errorf("data-puml-error が無い（取り込み指令を拒まない）\n出力: %s", res.HTML)
		}
		wantAttr(t, "data-ref", blocks[0], "data-ref", ref("plantuml:h0"), res.HTML)
	})
	t.Run("77 wavedrom", func(t *testing.T) {
		res, els := renderWithKey(t, `<pre lang="wavedrom">{signal: []}</pre>`, testRefKey)
		blocks := withClass(byTag(els, "div"), "code-block")
		if len(blocks) != 1 || !res.NeedsWaveDrom {
			t.Fatalf("div.code-block が %d 個・NeedsWaveDrom = %v\n出力: %s", len(blocks), res.NeedsWaveDrom, res.HTML)
		}
		wantAttr(t, "data-ref", blocks[0], "data-ref", ref("wavedrom:h0"), res.HTML)
	})

	// ケース 78: 中のタグ・知らない言語・形の崩れた言語・置き換えないもの
	t.Run("78 中のタグと文字参照", func(t *testing.T) {
		res, els := renderWithKey(t, `<pre lang="go"><b>x</b> &amp;&lt;</pre>`, testRefKey)
		blocks := withClass(byTag(els, "div"), "code-block")
		if len(blocks) != 1 || strings.TrimSpace(blocks[0].Text) != "x &<" || len(byTag(els, "b")) != 0 {
			t.Fatalf("中の文字が %q・b の要素が %d 個\n出力: %s", texts2(blocks), len(byTag(els, "b")), res.HTML)
		}
	})
	for _, tt := range []struct{ src, lang string }{
		{`<pre lang="unknownlang">x</pre>`, "unknownlang"},
		{`<pre lang="go linenums">x</pre>`, ""},
	} {
		t.Run("78 "+tt.src, func(t *testing.T) {
			res, els := renderWithKey(t, tt.src, testRefKey)
			blocks := withClass(byTag(els, "div"), "code-block")
			if len(blocks) != 1 {
				t.Fatalf("div.code-block が %d 個\n出力: %s", len(blocks), res.HTML)
			}
			if tt.lang == "" {
				wantNoAttr(t, "data-lang", blocks[0], "data-lang", res.HTML)
			} else {
				wantAttr(t, "data-lang", blocks[0], "data-lang", tt.lang, res.HTML)
			}
			if len(withClass(els, "chroma")) != 0 {
				t.Errorf("色付けがある\n出力: %s", res.HTML)
			}
			wantAttr(t, "data-ref", blocks[0], "data-ref", ref("code:h0"), res.HTML)
		})
	}
	for _, src := range []string{
		`<pre lang="">x</pre>`,
		`<pre>x</pre>`,
		"<pre lang=\"go\">x\n\npara\n",
		"```html\n<pre lang=\"go\">x</pre>\n```\n",
	} {
		t.Run("78 置き換えない "+src, func(t *testing.T) {
			res, els := renderWithKey(t, src, testRefKey)
			for _, b := range withClass(byTag(els, "div"), "code-block") {
				if v, _ := b.Attr("data-ref"); strings.Contains(v, ":h") {
					t.Errorf("h の目印のブロックを作った\n出力: %s", res.HTML)
				}
			}
		})
	}

	// ケース 79: フェンスのブロックの番号を動かさない
	t.Run("79 番号", func(t *testing.T) {
		src := "```go\na\n```\n\n<pre lang=\"go\">b</pre>\n\n```go\nc\n```\n"
		res, els := renderWithKey(t, src, testRefKey)
		var got []string
		for _, b := range withClass(byTag(els, "div"), "code-block") {
			v, _ := b.Attr("data-ref")
			got = append(got, v)
		}
		want := []string{ref("code:0"), ref("code:h0"), ref("code:1")}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("目印 = %q, want %q\n出力: %s", got, want, res.HTML)
		}
	})
}

// texts2 は要素の文字を並べる（失敗の報告のためだけに使う）。
func texts2(els []element) []string {
	out := make([]string, 0, len(els))
	for _, e := range els {
		out = append(out, e.Text)
	}
	return out
}
