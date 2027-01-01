package renderer

import (
	"strings"
	"testing"
)

// TestRender_Alerts は GitHub Alerts の変換を検証する
// （UT-204。根拠: MD-040 / IMP-112）。
func TestRender_Alerts(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		contains    []string
		notContains []string
	}{
		// UT-204 ケース 6: 通常の引用は変換しない（境界値を先に置く。UT-013）
		{
			name:        "通常の引用",
			in:          "> text",
			contains:    []string{"<blockquote>", "<p>text</p>"},
			notContains: []string{"markdown-alert"},
		},

		// UT-204 ケース 4: 未知の種別は通常の引用として残す
		{
			name:        "未知の種別",
			in:          "> [!FOO]\n> body",
			contains:    []string{"<blockquote>", "[!FOO]"},
			notContains: []string{"markdown-alert"},
		},

		// UT-204 ケース 1: 基本形
		{
			name: "NOTE",
			in:   "> [!NOTE]\n> body",
			contains: []string{
				`<div class="markdown-alert markdown-alert-note">`,
				`<p class="markdown-alert-title">Note</p>`,
				"<p>body</p>",
			},
			notContains: []string{"<blockquote>", "[!NOTE]"},
		},

		// UT-204 ケース 2: 大文字小文字を区別しない
		{
			name:     "小文字の tip",
			in:       "> [!tip]\n> body",
			contains: []string{"markdown-alert-tip", `<p class="markdown-alert-title">Tip</p>`},
		},
		{
			name:     "大文字小文字が混在",
			in:       "> [!CaUtIoN]\n> body",
			contains: []string{"markdown-alert-caution", `<p class="markdown-alert-title">Caution</p>`},
		},

		// UT-204 ケース 3: 残りの種別
		{
			name:     "IMPORTANT",
			in:       "> [!IMPORTANT]\n> body",
			contains: []string{"markdown-alert-important", `<p class="markdown-alert-title">Important</p>`},
		},
		{
			name:     "WARNING",
			in:       "> [!WARNING]\n> body",
			contains: []string{"markdown-alert-warning", `<p class="markdown-alert-title">Warning</p>`},
		},
		{
			name:     "CAUTION",
			in:       "> [!CAUTION]\n> body",
			contains: []string{"markdown-alert-caution", `<p class="markdown-alert-title">Caution</p>`},
		},

		// UT-204 ケース 5: 本文がない。**4.247.0 までは Alert にしていた**（GitHub は引用のまま出す。BUG-176）。
		// ほかの形はケース 42〜45（TestRender_AlertWithoutBody）
		{
			name:        "マーカーのみ",
			in:          "> [!NOTE]",
			contains:    []string{"<blockquote>", "<p>[!NOTE]</p>"},
			notContains: []string{"markdown-alert"},
		},

		// UT-090 に従って追加した境界値
		{
			name:        "マーカーと同じ行に本文がある場合は変換しない",
			in:          "> [!NOTE] body",
			contains:    []string{"<blockquote>", "[!NOTE] body"},
			notContains: []string{"markdown-alert"},
		},
		{
			name:        "マーカーが 2 行目にある場合は変換しない",
			in:          "> body\n> [!NOTE]",
			contains:    []string{"<blockquote>"},
			notContains: []string{"markdown-alert"},
		},
		{
			name:     "引用記号の後に空白がない",
			in:       ">[!NOTE]\n>body",
			contains: []string{"markdown-alert-note", "<p>body</p>"},
		},
		{
			name:     "本文が複数段落",
			in:       "> [!NOTE]\n> first\n>\n> second",
			contains: []string{"markdown-alert-note", "<p>first</p>", "<p>second</p>"},
		},
		{
			name:     "本文にインライン記法を含む",
			in:       "> [!NOTE]\n> **強調**と`code`",
			contains: []string{"markdown-alert-note", "<strong>強調</strong>", "<code>code</code>"},
		},
		// v1.1.0 の「入れ子の引用の中の Alert」（Alert にする期待値）は、UT-204 のケース 9 で
		// 改めた（BUG-025。4.75.0 で MD-040 を改訂した）。TestRender_AlertsNested が見る。
		{
			name:        "空の種別",
			in:          "> [!]\n> body",
			contains:    []string{"<blockquote>"},
			notContains: []string{"markdown-alert"},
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

			// UT-204 ケース 7: Go 側は SVG を出力しない。
			// アイコンはフロントエンドが後処理で付与する（IMP-112, IMP-225）。
			if strings.Contains(got, "<svg") {
				t.Errorf("出力に <svg> が含まれている。アイコンは Go 側で出力しない\n出力: %s", got)
			}
		})
	}
}

// TestRender_AlertStructure は IMP-112 が固定した HTML 構造そのものを検証する。
//
// クラス名と要素の並びは、CSS（DSP-260）とフロントエンドのアイコン付与
// （IMP-225）の両方が前提にしている。部分一致では並びの入れ替わりを
// 見逃すため、ここだけは出力全体を突き合わせる。
func TestRender_AlertStructure(t *testing.T) {
	const want = `<div class="markdown-alert markdown-alert-warning">
<p class="markdown-alert-title">Warning</p>
<p>本文</p>
</div>
`

	if got := render(t, "> [!WARNING]\n> 本文"); got != want {
		t.Errorf("出力が構造と一致しない\n got: %q\nwant: %q", got, want)
	}
}

// TestRender_AlertHeadings は、Alert の中の見出しも抽出されることを検証する
// （IMP-112 と IMP-117 の組み合わせ）。
//
// Alert への差し替えで Blockquote が別のノードに変わるため、見出しの走査が
// 途切れていないかを見る。
func TestRender_AlertHeadings(t *testing.T) {
	res, err := New().Render([]byte("> [!NOTE]\n> # 見出し"), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}

	want := []Heading{{Level: 1, Text: "見出し", ID: "user-content-見出し"}}
	if len(res.Headings) != 1 || res.Headings[0] != want[0] {
		t.Errorf("Headings = %+v, want %+v", res.Headings, want)
	}
}

// TestRender_AlertsNested は、文書の一番外側の引用だけを Alert にすることを検証する
// （UT-204 のケース 8〜11。根拠: MD-040, MD-023 / IMP-112。BUG-025）。
//
// GitHub は入れ子の引用を Alert として描かない（「Alerts cannot be nested within other elements.」）。
// v1.0.0 から、入れ子の引用も Alert にしていた。**ケース 11 と対で書く**——8〜10 だけなら
// 「Alert を一切作らない」実装が通る。
func TestRender_AlertsNested(t *testing.T) {
	// ケース 8〜10 の入れ子の形。
	const (
		inList     = "- > [!NOTE]\n  > 本文\n"
		inQuote    = "> > [!NOTE]\n> > 本文\n"
		inFootnote = "本文[^1]\n\n[^1]: 注\n\n    > [!TIP]\n    > 中身\n"
	)

	tests := []struct {
		name       string
		in         string
		blockquote int // 通常の <blockquote> の数
	}{
		// ケース 8: リストの項目の中の引用。[!NOTE] の文字が本文に残る。
		{"8 リストの項目の中", inList, 1},
		// ケース 9: 引用の中の引用。外側も内側も通常の <blockquote>。
		{"9 引用の中の引用", inQuote, 2},
		// ケース 10: 本文から参照する脚注の定義の中の引用（参照されていない定義は goldmark が除く）。
		{"10 脚注の定義の中", inFootnote, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			els := scanElements(t, got)

			if n := len(withClass(els, "markdown-alert")); n != 0 {
				t.Errorf("入れ子の引用が Alert になった（%d 個）\n出力: %s", n, got)
			}
			if n := len(byTag(els, "blockquote")); n != tt.blockquote {
				t.Errorf("<blockquote> が %d 個、want %d\n出力: %s", n, tt.blockquote, got)
			}
			if !strings.Contains(got, "[!") {
				t.Errorf("[!種別] の文字が本文に残っていない\n出力: %s", got)
			}
		})
	}

	// ケース 11: 8〜10 と同じ文書の、文書の一番外側の > [!WARNING] は Alert になる（過検出の検査）。
	t.Run("11 一番外側の引用は Alert", func(t *testing.T) {
		doc := inList + "\n" + inQuote + "\n> [!WARNING]\n> 外側\n\n" + inFootnote
		got := render(t, doc)
		els := scanElements(t, got)

		alerts := withClass(els, "markdown-alert")
		if len(alerts) != 1 {
			t.Fatalf("Alert が %d 個、want 1（一番外側の WARNING だけ）\n出力: %s", len(alerts), got)
		}
		if len(withClass(els, "markdown-alert-warning")) != 1 {
			t.Errorf("一番外側の WARNING が Alert になっていない\n出力: %s", got)
		}
		// 入れ子の 3 つは通常の引用のまま（リスト 1・引用の中 2・脚注 1）。
		if n := len(byTag(els, "blockquote")); n != 4 {
			t.Errorf("<blockquote> が %d 個、want 4\n出力: %s", n, got)
		}
	})
}

// TestRender_AlertMarkerLine は、種別の行を「解いた後の文字」で見ることを検証する
// （UT-204 のケース 12〜30。根拠: MD-040 / IMP-112。BUG-160）。
//
// v1.0.0 から、行を書かれたままの文字で見ており、行の終わりに `\`・`<br>`・注釈を付けた Alert や、`\[!NOTE]` と
// 書いた Alert が、普通の引用で出ていた。**ケース 12〜22 とケース 23〜30 は対で書く**——前だけなら「種別で始まれば
// Alert」とする実装が通る。
func TestRender_AlertMarkerLine(t *testing.T) {
	const (
		head = "<div class=\"markdown-alert markdown-alert-note\">\n<p class=\"markdown-alert-title\">Note</p>\n"
		body = head + "<p>body</p>\n</div>\n"
	)

	alerts := []struct{ name, in, want string }{
		{"12 強制改行の \\", "> [!NOTE]\\\n> body", body},
		{"12 小文字と \\", "> [!note]\\\n> body", body},
		{"13 行の終わりの空白 2 つ", "> [!NOTE]  \n> body", body},
		{"13 行の終わりの空白 1 つ", "> [!NOTE] \n> body", body},
		{"13 行の終わりのタブ", "> [!NOTE]\t\n> body", body},
		{"13 行の終わりのタブ 2 つ", "> [!NOTE]\t\t\n> body", body},
		{"13 行の終わりの空白とタブ", "> [!NOTE]  \t\n> body", body},
		{"14 <br> と行の終わりのタブ 2 つ", "> [!NOTE]<br>\t\t\n> body", body},
		{"16 注釈と行の終わりのタブ 2 つ", "> [!NOTE]<!-- x -->\t\t\n> body", body},
		{"14 <br> と行の終わりの空白", "> [!NOTE]<br> \n> body", body},
		{"16 注釈と行の終わりの空白", "> [!NOTE]<!-- x --> \n> body", body},
		{"14 <br>", "> [!NOTE]<br>\n> body", body},
		{"14 <br/>", "> [!NOTE]<br/>\n> body", body},
		{"14 <BR />", "> [!NOTE]<BR />\n> body", body},
		{"14 属性のある <br>", "> [!NOTE]<br class=\"x\">\n> body", body},
		{"15 <br> と同じ行の本文", "> [!NOTE]<br>body", body},
		{"15 <br> と空白と同じ行の本文", "> [!NOTE]<br>  body", body},
		{"15 同じ行の本文と次の行", "> [!NOTE]<br> body\n> next", head + "<p>body\nnext</p>\n</div>\n"},
		{"16 注釈", "> [!NOTE]<!-- x -->\n> body", body},
		{"16 2 行にわたる注釈", "> [!NOTE]<!-- x\n> y -->\n> body", body},
		{"16 注釈と \\", "> [!NOTE]<!-- x -->\\\n> body", body},
		{"16 注釈と <br>", "> [!NOTE]<!-- x --><br>body", body},
		{"17 \\[", "> \\[!NOTE]\n> body", body},
		{"17 \\[ と \\", "> \\[!NOTE]\\\n> body", body},
		{"17 \\]", "> [!NOTE\\]\n> body", body},
		{"17 文字参照", "> &#91;!NOTE&#93;\n> body", body},
		// 取り除く改行は 1 つだけ（GitHub と同じ）
		{"18 <br> が 2 つ", "> [!NOTE]<br><br>body", head + "<p><br>body</p>\n</div>\n"},
		{"18 \\ の次の行の <br>", "> [!NOTE]\\\n> <br>body", head + "<p><br>body</p>\n</div>\n"},
		{"18 <br> の後ろの \\", "> [!NOTE]<br>\\\n> body", head + "<p><br>\nbody</p>\n</div>\n"},
		// 段落を終わらせるタグ。前の <p> は書かない（空の段落になる。BUG-226）。後ろの </p> は残す——ブラウザが空の段落を補い、GitHub の
		// 木と同じになる
		{"19 <hr>", "> [!NOTE]<hr>body", head + "<hr>body</p>\n</div>\n"},
		{"19 <h4>", "> [!NOTE]<h4>body</h4>", head + "<h4 id=\"user-content-body\">body</h4></p>\n</div>\n"},
		{"19 <div>", "> [!NOTE]<div align=\"center\">body</div>", head + "<div align=\"center\">body</div></p>\n</div>\n"},
		// サニタイズで消えるタグでも、段落は終わる（<article>。GitHub と同じ）。<section> は 4.270.0 で残すようにした（BUG-197。
		// 公開ファイルの Alert でも GitHub に残る）
		{"19 <article>", "> [!NOTE]<article>body</article>", head + "body</p>\n</div>\n"},
		{"19 <section> と <h4>", "> [!NOTE]<section><h4>body</h4></section>", head + "<section><h4 id=\"user-content-body\">body</h4></section></p>\n</div>\n"},
		// 本文がほかのブロック（空の段落を残さない）
		{"20 <br> の次がリスト", "> [!NOTE]<br>\n> - body", head + "<ul>\n<li>body</li>\n</ul>\n</div>\n"},
		{"20 注釈の次がリスト", "> [!NOTE]<!-- x -->\n> - body", head + "<ul>\n<li>body</li>\n</ul>\n</div>\n"},
		{"20 空行の後ろの段落", "> [!NOTE]<br>\n>\n> body", body},
		// 本文の書き出しは、種別の行の後ろだけから決まる
		{"21 本文が太字", "> [!NOTE]\\\n> **body**", head + "<p><strong>body</strong></p>\n</div>\n"},
		{"22 本文の中の改行は残す", "> [!NOTE]\\\n> body\\\n> next", head + "<p>body<br>\nnext</p>\n</div>\n"},
	}
	for _, tt := range alerts {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}

	// ケース 23〜30: 普通の引用のまま（過検出の検査）。種別の文字が残る。
	quotes := []struct{ name, in, keep string }{
		{"23 \\ だけで終わる（改行にならない）", "> [!NOTE]\\", "[!NOTE]\\"},
		{"23 \\ の次がリスト（改行にならない）", "> [!NOTE]\\\n> - body", "[!NOTE]\\"},
		{"24 <br> だけ", "> [!NOTE]<br>", "[!NOTE]<br>"},
		{"24 注釈だけ", "> [!NOTE]<!-- x -->", "[!NOTE]"},
		{"25 \\ の後ろに文字", "> [!NOTE]\\ body\n> next", "[!NOTE]\\ body"},
		{"25 注釈の後ろに文字", "> [!NOTE]<!-- x --> body\n> next", "[!NOTE] body"},
		{"26 空白と <br>", "> [!NOTE] <br>body", "[!NOTE] <br>body"},
		{"26 注釈と空白と <br>", "> [!NOTE]<!-- x --> <br>body", "[!NOTE] <br>body"},
		{"27 太字", "> [!NOTE]**body**\n> next", "[!NOTE]<strong>body</strong>"},
		{"27 <strong>", "> [!NOTE]<strong>body</strong><br>\n> next", "[!NOTE]<strong>body</strong>"},
		{"27 コード", "> [!NOTE]`body`\n> next", "[!NOTE]<code>body</code>"},
		{"28 種別が太字の中", "> **[!NOTE]**\\\n> body", "<strong>[!NOTE]</strong>"},
		{"28 種別の前に <br>", "> <br>[!NOTE]<br>body", "<br>[!NOTE]<br>body"},
		{"29 未知の種別と \\", "> [!FOO]\\\n> body", "[!FOO]<br>"},
		{"29 未知の種別と <br>", "> [!FOO]<br>body", "[!FOO]<br>body"},
		{"30 消えるタグの後ろに文字", "> [!NOTE]<meta charset=\"utf-8\">body", "[!NOTE]body"},
		{"30 リストの項目の中", "- > [!NOTE]\\\n  > body", "[!NOTE]<br>"},
		{"30 引用の中の引用", "> > [!NOTE]<br>body", "[!NOTE]<br>body"},
	}
	for _, tt := range quotes {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			if strings.Contains(got, "markdown-alert") || !strings.Contains(got, "<blockquote>") {
				t.Errorf("入力 %q が普通の引用でない\n出力: %s", tt.in, got)
			}
			if !strings.Contains(got, tt.keep) {
				t.Errorf("入力 %q の出力に %q が無い\n出力: %s", tt.in, tt.keep, got)
			}
		})
	}
}
