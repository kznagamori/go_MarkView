package renderer

import (
	"regexp"
	"strings"
	"testing"
)

// TestRender_Mermaid は Mermaid ブロックの出力を検証する
// （UT-207。根拠: MD-080 / IMP-115）。
//
// **4.116.0 から原文（pre.mermaid-source）の各行が span.line で包まれる**（UT-207 のケース 3・4・8。IMP-129）。
// 原文の中身は HTML の文字列ではなく文字で比べる（TestRender_MermaidSourceLines）。
func TestRender_Mermaid(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		contains    []string
		notContains []string
	}{
		// UT-207 ケース 7: math は Mermaid ではない（境界値を先に。UT-013）
		{
			name:        "math のコードブロックは Mermaid にしない",
			in:          "```math\na+b\n```",
			contains:    []string{"math-block"},
			notContains: []string{"data-mermaid", "mermaid-source"},
		},
		{
			name:        "通常のコードブロック",
			in:          "```go\nx := 1\n```",
			notContains: []string{"data-mermaid", "mermaid-source", "data-source"},
		},

		// UT-207 ケース 1・2（ケース 3 の原文は TestRender_MermaidSourceLines）
		{
			name: "Mermaid ブロック",
			in:   "```mermaid\ngraph TD\n```",
			contains: []string{
				`data-lang="mermaid"`,
				`data-mermaid="1"`,
				`data-source="graph TD"`,
				`<pre class="mermaid-source">`,
			},
			notContains: []string{"chroma"},
		},

		// UT-207 ケース 4: エスケープ（原文の span.cl の中身は TestRender_MermaidSourceLines）
		{
			name: "記号を含むソース",
			in:   "```mermaid\nA-->B & \"q\" <x>\n```",
			contains: []string{
				`data-source="A--&gt;B &amp; &#34;q&#34; &lt;x&gt;"`,
				"A--&gt;B &amp; &#34;q&#34; &lt;x&gt;",
			},
			notContains: []string{"<x>"},
		},

		// UT-090 に従って追加した境界値
		{
			name: "複数行のソースは属性で &#10; になる",
			in:   "```mermaid\ngraph TD\n  A-->B\n```",
			contains: []string{`data-source="graph TD
  A--&gt;B"`},
		},
		{
			name:     "言語名が大文字",
			in:       "```MERMAID\ngraph TD\n```",
			contains: []string{`data-mermaid="1"`},
		},
		{
			name:     "空の Mermaid ブロック",
			in:       "```mermaid\n```",
			contains: []string{`data-source=""`, `<pre class="mermaid-source"></pre>`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)

			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("出力に %q が含まれていない\n出力: %s", want, got)
				}
			}
			for _, ng := range tt.notContains {
				if strings.Contains(got, ng) {
					t.Errorf("出力に %q が含まれている\n出力: %s", ng, got)
				}
			}
		})
	}
}

// TestRender_MermaidStructure は IMP-115 が固定した構造そのものを検証する。
//
// **原文（pre.mermaid-source）の中身は … に置き換えて比べる**——4.116.0 から各行が span.line で包まれ、
// 最後の行の終わりの改行を span.cl に入れるかを UT-207 は問わない（ケース 3）。中身は
// TestRender_MermaidSourceLines が文字で見る。
//
// 期待値はサニタイズ後の形、つまりフロントエンドが実際に受け取る HTML である。
// 最後段のサニタイズ（IMP-116）が数値文字参照を実体へ戻すため、属性中の
// &#10; は生の改行として現れる。値として改行が保たれていればよい。
//
// data-source はフロントエンドの生命線である。Mermaid は描画後に <pre> が SVG へ
// 置き換わり、DOM から原文が失われる。属性名が変わるとコピーボタン（FR-060）と
// テーマ切り替え時の再描画（IMP-231）が同時に壊れる。
func TestRender_MermaidStructure(t *testing.T) {
	const want = `<div class="code-block" data-lang="mermaid" data-mermaid="1" data-source="graph TD
  A--&gt;B">
<pre class="mermaid-source">…</pre>
</div>
`

	got := sourceBody.ReplaceAllString(render(t, "```mermaid\ngraph TD\n  A-->B\n```"), "${1}…${2}")
	if got != want {
		t.Errorf("出力が構造と一致しない\n got: %q\nwant: %q", got, want)
	}
}

// sourceBody は図の原文の pre の中身（UT-207 / UT-215 の構造の比較で … に置き換える）。
var sourceBody = regexp.MustCompile(`(?s)(<pre class="(?:mermaid|plantuml)-source">).*?(</pre>)`)

// diagramSource は、図のブロックの器の data-source と、原文の pre の文字（末尾の改行を除く）と、
// 原文の pre の直下の span.line の数と、span.cl の数を返す。
func diagramSource(t *testing.T, out, kind string) (source, text string, lines, cls int) {
	t.Helper()

	doc := parseDOM(t, out)
	blocks := domByClass(doc, "div", "code-block")
	pres := domByClass(doc, "pre", kind+"-source")
	if len(blocks) != 1 || len(pres) != 1 {
		t.Fatalf("図の器が %d 個・pre.%s-source が %d 個, want 1 / 1\n出力: %s", len(blocks), kind, len(pres), out)
	}
	source, _ = domAttr(blocks[0], "data-source")
	for _, l := range domChildren(pres[0], "span") {
		if domHasClass(l, "line") {
			lines++
		}
	}
	cls = len(domByClass(pres[0], "span", "cl"))
	return source, strings.TrimSuffix(domText(pres[0]), "\n"), lines, cls
}

// TestRender_MermaidSourceLines は、Mermaid のブロックの原文を行ごとに包むことを検証する
// （UT-207 のケース 3・4・8。根拠: FR-028, FR-060 / IMP-115, IMP-129。4.118.0・4.120.0）。
//
// 原文の文字（textContent）から末尾の改行を除いたものが、元のソース（data-source と同じ）である。
// 最後の行の終わりの改行を span.cl に入れるかは問わない。data-source はタグを含まず、末尾の改行は
// 今どおり落とす（描画は data-source を使う）。
func TestRender_MermaidSourceLines(t *testing.T) {
	// ケース 8: 空行も包む。
	t.Run("8 空行を含む", func(t *testing.T) {
		out := render(t, "```mermaid\ngraph TD\n\nA-->B\n```")
		source, text, lines, _ := diagramSource(t, out, "mermaid")
		if source != "graph TD\n\nA-->B" {
			t.Errorf("data-source = %q, want %q\n出力: %s", source, "graph TD\n\nA-->B", out)
		}
		if lines != 3 {
			t.Errorf("原文の span.line が %d 個, want 3\n出力: %s", lines, out)
		}
		// ケース 3: 原文の文字は元のソース。
		if text != source {
			t.Errorf("原文の文字 = %q, want %q（data-source と同じ）\n出力: %s", text, source, out)
		}
	})

	// ケース 4: data-source の値と、原文の各 span.cl の中身が、どちらも正しくエスケープされる。
	t.Run("4 エスケープ", func(t *testing.T) {
		const src = "A-->B & \"q\" <x>"
		out := render(t, "```mermaid\n"+src+"\n```")
		source, text, lines, cls := diagramSource(t, out, "mermaid")
		if source != src || text != src {
			t.Errorf("data-source / 原文の文字 = %q / %q, want %q\n出力: %s", source, text, src, out)
		}
		if lines != 1 || cls != 1 {
			t.Errorf("原文の span.line / span.cl が %d / %d 個, want 1 / 1\n出力: %s", lines, cls, out)
		}
		if n := len(byTag(scanElements(t, out), "x")); n != 0 {
			t.Errorf("原文の <x> が要素になった\n出力: %s", out)
		}
	})
}

// TestRender_NeedsMermaid は遅延ロードの判定を検証する
// （UT-207 ケース 5・6。根拠: MD-080 / IMP-115, NFR-013）。
func TestRender_NeedsMermaid(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"Mermaid を含まない文書", "# H\n\npara", false},
		{"通常のコードブロック", "```go\nx := 1\n```", false},
		{"math のコードブロック", "```math\na+b\n```", false},
		{"mermaid という語を含む本文", "mermaid の話", false},
		{"インラインコードの mermaid", "`mermaid`", false},

		{"Mermaid ブロック", "```mermaid\ngraph TD\n```", true},
		{"言語名が大文字", "```MERMAID\ngraph TD\n```", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if res.NeedsMermaid != tt.want {
				t.Errorf("NeedsMermaid = %v, want %v\n出力: %s", res.NeedsMermaid, tt.want, res.HTML)
			}
		})
	}
}
