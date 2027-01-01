package renderer

import (
	"strings"
	"testing"
)

// TestRender_CodeBlockWrapper はコードブロックのラッパを検証する
// （UT-206。根拠: MD-032 / IMP-115）。
//
// **4.116.0 から言語の無いコードブロックも各行を span.line で包む**（UT-206 のケース 7〜10。IMP-115）。
// 中身は `<pre><code>` の直後の文字ではなく、code の文字（textContent）で比べる。
func TestRender_CodeBlockWrapper(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		contains    []string
		notContains []string
		code        string // code の文字（空なら見ない）
	}{
		// UT-206 ケース 2・3: 言語指定がない経路（境界値を先に。UT-013）
		{
			name:        "言語指定なしのフェンス",
			in:          "```\nplain\n```",
			contains:    []string{`<div class="code-block">`, "<pre><code>"},
			notContains: []string{"data-lang"},
			code:        "plain\n",
		},
		{
			name:        "インデント形式のコードブロック",
			in:          "    indented",
			contains:    []string{`<div class="code-block">`, "<pre><code>"},
			notContains: []string{"data-lang"},
			code:        "indented\n",
		},

		// UT-206 ケース 4: 未知の言語でもエラーにしない
		{
			name:        "未知の言語",
			in:          "```nosuchlang\nabc\n```",
			contains:    []string{`<div class="code-block" data-lang="nosuchlang">`, "<pre><code>"},
			notContains: []string{"chroma"},
			code:        "abc\n",
		},

		// UT-206 ケース 1: 言語指定あり
		{
			name:     "言語指定あり",
			in:       "```go\nx := 1\n```",
			contains: []string{`<div class="code-block" data-lang="go">`, `<pre class="chroma">`},
		},

		// UT-090 に従って追加した境界値
		{
			name:     "言語名のエイリアス",
			in:       "```golang\nx := 1\n```",
			contains: []string{`data-lang="golang"`, "chroma"},
		},
		{
			name:     "言語名が大文字",
			in:       "```GO\nx := 1\n```",
			contains: []string{`data-lang="GO"`, "chroma"},
		},
		{
			name:     "空のコードブロック",
			in:       "```go\n```",
			contains: []string{`<div class="code-block" data-lang="go">`},
		},
		{
			name:        "コード中の HTML をエスケープする",
			in:          "```\n<b>x</b>\n```",
			contains:    []string{"&lt;b&gt;x&lt;/b&gt;"},
			notContains: []string{"<b>x</b>"},
		},
		{
			// goldmark-highlighting は info string の属性から行番号を有効に
			// できるが、MD-032 はそれを許さない。文書側から破れないことを見る。
			name:     "行番号を要求されても出さない",
			in:       "```go {linenos=table}\nx := 1\n```",
			contains: []string{`<div class="code-block" data-lang="go">`},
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
			if tt.code != "" {
				if codes := byTag(scanElements(t, got), "code"); len(codes) != 1 || codes[0].Text != tt.code {
					t.Errorf("code の文字が %q ではない\n出力: %s", tt.code, got)
				}
			}

			// UT-206 ケース 5: 行番号の要素を含まない（MD-032）。
			// 個別の期待値ではなく全ケース共通の検査にする。**行を包む span.line（ケース 7〜10）とは
			// 両立する**——span.line は行を包むだけで数字を持たず、番号は本文の外の列に出る（UT-208 の
			// NOTE。FR-028, IMP-267）。`class="ln"` は閉じの引用符まで含めて探し、line に当てない。
			for _, ng := range []string{"lntable", `class="lnt"`, `class="ln"`, "<table"} {
				if strings.Contains(got, ng) {
					t.Errorf("行番号の要素 %q が出力に含まれている\n出力: %s", ng, got)
				}
			}
		})
	}
}

// TestRender_CodeBlockInfoAttributes は、言語指定の後ろの属性（```go {…}）を読まないことを、鍵が空の
// ときと鍵があるときの両方で検証する（UT-206 のケース 6。根拠: MD-002, MD-032, NFR-030 / IMP-114,
// IMP-115, IMP-120。4.86.0。利用者の判断「常に無視する」）。GitHub は言語指定の最初の語だけを使う。
func TestRender_CodeBlockInfoAttributes(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		contains    []string
		notContains []string
	}{
		// v1.1.0 は {nohl=true} でハイライトを消していた（goldmark-highlighting の独自の書き方）。
		{"nohl", "```go {nohl=true}\nfunc main() {}\n```", []string{`<span class="kd">func</span>`}, nil},
		{"hl_lines", "```go {hl_lines=[1]}\nx := 1\n```", nil, []string{"line hl"}},
		// 言語指定の後ろに書いた目印は、鍵が空でも出さない（鍵が空でないなら refTransformer の値になる）。
		{"目印の偽装", "```go {data-ref=\"" + testRefKey + ":code:7\" data-locked=\"1\"}\nx\n```", nil, []string{"code:7", "data-locked"}},
	}

	for _, key := range []string{"", testRefKey} {
		for _, tt := range tests {
			t.Run(tt.name+" 鍵="+key, func(t *testing.T) {
				res, err := New().Render([]byte(tt.in), Options{RefKey: key})
				if err != nil {
					t.Fatalf("Render がエラーを返した: %v", err)
				}
				for _, want := range tt.contains {
					if !strings.Contains(res.HTML, want) {
						t.Errorf("出力に %q が含まれていない\n出力: %s", want, res.HTML)
					}
				}
				// 属性を読ませないために置くノードの属性（attrCodeBlock）も出さない。
				for _, ng := range append(tt.notContains, attrCodeBlock) {
					if strings.Contains(res.HTML, ng) {
						t.Errorf("出力に %q が含まれている\n出力: %s", ng, res.HTML)
					}
				}
			})
		}
	}
}

// TestRender_Highlight はシンタックスハイライトを検証する
// （UT-208。根拠: MD-030 / IMP-114）。
func TestRender_Highlight(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		contains    []string
		notContains []string
		// noTokens は chroma のトークンの span が無いこと（ハイライトしていない）を見る。行を包む
		// span.line / span.cl（UT-206 のケース 7・8。4.116.0）は除いて見る（P40 の T40-8 で、`<span` が
		// 1 つも無いことを見ていた確かめを、行を包むことと両立する形に直した）。
		noTokens bool
	}{
		// UT-208 ケース 4: 未登録の言語（境界値を先に。UT-013）
		{
			name:        "未登録の言語はハイライトしない",
			in:          "```nosuchlang\nfunc main() {}\n```",
			contains:    []string{"func main() {}"},
			notContains: []string{"chroma"},
			noTokens:    true,
		},
		{
			name:        "言語指定なしはハイライトしない",
			in:          "```\nfunc main() {}\n```",
			contains:    []string{"func main() {}"},
			notContains: []string{"chroma"},
			noTokens:    true,
		},

		// UT-208 ケース 1: クラスによるハイライト
		{
			name:     "Go のコード",
			in:       "```go\nfunc main() {}\n```",
			contains: []string{`<pre class="chroma">`, `<span class=`},
		},

		// UT-208 ケース 3: エイリアス
		{
			name:     "sh",
			in:       "```sh\necho hi\n```",
			contains: []string{`<pre class="chroma">`},
		},
		{
			name:     "bash",
			in:       "```bash\necho hi\n```",
			contains: []string{`<pre class="chroma">`},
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
			if tt.noTokens {
				rest := strings.NewReplacer(`<span class="line"><span class="cl">`, "", "</span></span>", "").Replace(got)
				if strings.Contains(rest, "<span") {
					t.Errorf("行を包む span のほかに span がある（ハイライトされている）\n出力: %s", got)
				}
			}

			// UT-208 ケース 2: style 属性を出さない（WithClasses(true) の確認）。
			// **この 1 行が崩れると FR-070（テーマ切り替え）が成立しなくなる。**
			// 個別の期待値ではなく全ケース共通の検査にする。
			if strings.Contains(got, "style=") {
				t.Errorf("出力に style 属性が含まれている。配色は CSS 側の責務（DSP-013）\n出力: %s", got)
			}
		})
	}
}

// TestRender_Highlight_MD031Languages は MD-031 が列挙する言語がすべて
// ハイライトされることを検証する（根拠: MD-031 / IMP-114, AR-033）。
//
// 登録言語を限定した場合（AR-033）に、一覧から漏れた言語をそのまま
// 見落とさないための一覧である。ハイライトの正しさ自体は chroma の責務
// であり検証しない（UT-034）。ここで見るのは「解決できるか」だけ。
func TestRender_Highlight_MD031Languages(t *testing.T) {
	languages := []string{
		"go", "c", "cpp", "csharp", "java", "kotlin", "swift", "rust",
		"python", "ruby", "php", "javascript", "typescript", "jsx", "tsx",
		"html", "css", "scss", "sql", "shell", "powershell", "batch",
		"dockerfile", "makefile", "yaml", "toml", "json", "xml", "ini",
		"diff", "markdown", "lua", "perl", "r", "scala", "haskell",
		"elixir", "zig", "hcl", "protobuf", "graphql", "vim", "awk",
	}

	// MD-031 が明示するエイリアス。
	aliases := []string{"sh", "bash", "zsh", "py", "yml", "ps1"}

	for _, lang := range append(languages, aliases...) {
		t.Run(lang, func(t *testing.T) {
			got := render(t, "```"+lang+"\nx\n```")

			if !strings.Contains(got, `<pre class="chroma">`) {
				t.Errorf("%q がハイライトされていない（lexer を解決できない）\n出力: %s", lang, got)
			}
			if !strings.Contains(got, `data-lang="`+lang+`"`) {
				t.Errorf("data-lang が %q になっていない\n出力: %s", lang, got)
			}
		})
	}
}

// TestRender_CodeBlockLines は、コードブロックの各行を span.line で包むことを検証する
// （UT-206 のケース 7〜10。根拠: FR-028, MD-032 / IMP-115, IMP-129。4.116.0。利用者の判断）。
//
// **包んでも文字は変わらない**（コピー・検索・編集欄の中身が変わらない）。ケース 7 の textContent を
// 欠くと、包むときに改行を落とす実装が通り、コピーした中身から改行が消える（UT-208 の NOTE。IMP-221）。
func TestRender_CodeBlockLines(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		lines  int  // code の中の span.line の数
		chroma bool // pre に chroma のクラスがあるか
	}{
		// ケース 10: 中身の無いフェンス（境界を先に。UT-013）。
		{"10 中身の無いフェンス", "```\n```", 0, false},
		// ケース 7: 言語指定の無いフェンス。中身の空行も 1 つとして包む。ハイライトしていない印は変えない。
		{"7 言語指定なし", "```\na\n\nb\n```", 3, false},
		// ケース 8: chroma の知らない言語と、字下げ形式。
		{"8 知らない言語", "```nosuchlang\na\n\nb\n```", 3, false},
		{"8 字下げ形式", "    a\n\n    b", 3, false},
		// ケース 9: ハイライトしたブロックも 1 行が span.line 1 つ。
		{"9 ハイライト", "```go\na\n\nb\n```", 3, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			doc := parseDOM(t, got)
			codes := domByTag(doc, "code")
			if len(codes) != 1 {
				t.Fatalf("code が %d 個, want 1\n出力: %s", len(codes), got)
			}
			code := codes[0]

			lines := domChildren(code, "span")
			if len(lines) != tt.lines {
				t.Errorf("code の直下の span が %d 個, want %d\n出力: %s", len(lines), tt.lines, got)
			}
			for i, l := range lines {
				if !domHasClass(l, "line") {
					t.Errorf("code の直下の %d 個目の span に line のクラスが無い\n出力: %s", i+1, got)
				}
				// 行の中身は span.cl（chroma と同じ形）。行の終わりの改行は cl の中。
				if cls := domChildren(l, "span"); len(cls) != 1 || !domHasClass(cls[0], "cl") {
					t.Errorf("%d 行目の span.line の中が span.cl 1 つではない\n出力: %s", i+1, got)
				}
			}

			pres := domByTag(doc, "pre")
			if len(pres) != 1 || domHasClass(pres[0], "chroma") != tt.chroma {
				t.Errorf("pre の chroma のクラスの有無が %v ではない\n出力: %s", tt.chroma, got)
			}

			// ケース 7: 包んでも文字は変わらない。
			if tt.lines == 3 {
				if text := domText(code); text != "a\n\nb\n" {
					t.Errorf("code の文字 = %q, want %q\n出力: %s", text, "a\n\nb\n", got)
				}
			}
		})
	}
}
