package renderer

import (
	"strings"
	"testing"
)

// UT-236: 大きく出す絵文字の包み。根拠: MD-010, MD-051, NFR-030, NFR-011 / IMP-145（4.187.0。BUG-115）。
//
// **字はすべて符号位置で書く。** U+FE0F（異体字セレクタ）の有無が判断の分かれ目であり、画面の上では見分けられない。

const (
	warn     = "\u26a0\ufe0f" // ⚠️
	warnText = "\u26a0"       // ⚠（U+FE0F が無い。包まない）
)

// lg は包んだ形を返す。
func lg(emoji string) string { return `<span class="emoji-lg">` + emoji + "</span>" }

// emojiHTML は source を鍵なしで変換した HTML を返す。
func emojiHTML(t *testing.T, source string) string {
	t.Helper()
	res, err := New().Render([]byte(source), Options{})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	return res.HTML
}

// TestRender_LargeEmoji は、包む字と包まない字を検証する（UT-236 のケース 1〜3・6・11）。
//
// **1 と 3 は両方向である。** U+FE0F があれば包む実装は、GitHub が大きくしない ❤️ や ✌️ まで大きくする。
func TestRender_LargeEmoji(t *testing.T) {
	// ケース 1: MD-051 の 26 種
	large := []string{
		"\u26a0", "\u2708", "\u25b6", "\u25c0", "\u23cf", "\u2194", "\u2195", "\u2196", "\u2197", "\u2198", "\u2199",
		"\u2934", "\u2935", "\u203c", "\u2049", "\u2660", "\u2665", "\u2666", "\u2663", "\u263a", "\u2639", "\u24c2",
		"\U0001f170", "\U0001f171", "\U0001f17e", "\U0001f17f",
	}
	if len(large) != 26 {
		t.Fatalf("前提: 字の数 = %d, want 26", len(large))
	}
	for _, c := range large {
		t.Run("1: "+c, func(t *testing.T) {
			if got, want := emojiHTML(t, "x"+c+"\ufe0fy"), "<p>x"+lg(c+"\ufe0f")+"y</p>\n"; got != want {
				t.Errorf("HTML = %q\nwant %q", got, want)
			}
		})
	}

	for _, tt := range []struct{ name, source, want string }{
		{"2: ショートコード", ":warning: :airplane:", lg(warn) + " " + lg("\u2708\ufe0f")},
		// 付いた字と同じ文書に置く。**付いた字の無い文書では、何もせずに戻る実装が、無い字を包むかを見られない**
		{"3: U+FE0F が無い", warnText + " \u2194 " + warn, warnText + " \u2194 " + lg(warn)},
		{"3: 一覧に無い絵文字", "\u2764\ufe0f \u261d\ufe0f \u2139\ufe0f \u270c\ufe0f \u2705", "\u2764\ufe0f \u261d\ufe0f \u2139\ufe0f \u270c\ufe0f \u2705"},
		{"3: 囲み数字", "1\ufe0f\u20e3", "1\ufe0f\u20e3"},
		{"6: つないだ絵文字", "\U0001f9d1\u200d\u2708\ufe0f", "\U0001f9d1\u200d" + lg("\u2708\ufe0f")},
		{"11: 続けて 2 つ", warn + warn, lg(warn) + lg(warn)},
		{"11: 後ろに文字", warn + "a", lg(warn) + "a"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := emojiHTML(t, tt.source), "<p>"+tt.want+"</p>\n"; got != want {
				t.Errorf("HTML = %q\nwant %q", got, want)
			}
		})
	}
}

// TestRender_LargeEmoji_Places は、包む所と包まない所を検証する（UT-236 のケース 4・5・7〜10）。
func TestRender_LargeEmoji_Places(t *testing.T) {
	// 包まない所。**同じ文書の段落の絵文字は包まれる**（1 つも包まない実装を通さない）
	for name, source := range map[string]string{
		"4: インラインコード":       "`" + warn + "`",
		"4: コードブロック":        "```go\n// " + warn + "\n```",
		"4: Mermaid の図":     "```mermaid\ngraph TD\nA[" + warn + "]\n```",
		"4: 字下げのコード":        "    " + warn,
		"4: <pre>":          "<pre>\n" + warn + "\n</pre>",
		"4: <kbd> と <samp>": "<kbd>" + warn + "</kbd> <samp>" + warn + "</samp>",
		"4: <tt>":           "<tt>" + warn + "</tt> <tt><b>" + warn + "</b></tt>", // 未確認。ショートコードと同じ扱いにする（4.279.0。BUG-205）
		"4: 入れ子の <kbd> の、内側を閉じた後": "<kbd><kbd>Ctrl</kbd> " + warn + "</kbd>", // 4.188.0
		"4: 行の中の数式":               "$" + warn + "$",
		"4: ブロックの数式":              "$$\n" + warn + "\n$$",
		"9: 画像の代替テキストと題":          "![" + warn + "](a.png \"" + warn + "\")",
		"9: 生 HTML の属性":           `<a href="https://example.com/" title="` + warn + `">x</a>`,
	} {
		t.Run(name, func(t *testing.T) {
			got := emojiHTML(t, source+"\n\n段落 "+warn+"\n")
			if !strings.Contains(got, "<p>段落 "+lg(warn)+"</p>") {
				t.Errorf("段落の絵文字が包まれていない: %q", got)
			}
			if n := strings.Count(got, "emoji-lg"); n != 1 {
				t.Errorf("包んだ数 = %d, want 1（段落の 1 つだけ）: %q", n, got)
			}
			if !strings.Contains(strings.Replace(got, lg(warn), "", 1), warn) {
				t.Errorf("前提: 包まない所の絵文字が出力に無い: %q", got)
			}
		})
	}

	// 14 の逆向き: 閉じ忘れたものの中は、包まない。**<code> の閉じ忘れは、ブラウザも後ろの段落へ引き継ぐ**
	for name, source := range map[string]string{
		"14: 閉じ忘れた <kbd> の中":      "<kbd>Ctrl " + warn,
		"14: 閉じ忘れた <code> の後ろの段落": "<code>a\n\n後ろ " + warn,
		"14: 閉じ忘れた <tt> の後ろの段落":   "<tt>a\n\n後ろ " + warn,
	} {
		t.Run(name, func(t *testing.T) {
			got := emojiHTML(t, warn+" 初め\n\n"+source+"\n")
			if n := strings.Count(got, "emoji-lg"); n != 1 || !strings.HasPrefix(got, "<p>"+lg(warn)) {
				t.Errorf("包んだ数 = %d, want 1（初めの 1 つだけ）: %q", n, got)
			}
		})
	}

	t.Run("5: Front Matter の表と原文", func(t *testing.T) {
		res, err := New().Render([]byte("---\na: "+warn+"\n---\n\n段落 "+warn+"\n"), Options{RefKey: goldenRefKey})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		if n, all := strings.Count(res.HTML, "emoji-lg"), strings.Count(res.HTML, warn); n != 1 || all != 3 {
			t.Errorf("包んだ数 = %d, 絵文字の数 = %d, want 1, 3（表・原文・段落）: %q", n, all, res.HTML)
		}
	})

	for _, tt := range []struct{ name, source, want string }{
		{"7: 表のセル", "<table><tr><td>" + warn + "</td></tr></table>", "<td>" + lg(warn) + "</td>"},
		{"7: 寄せた段落", `<p align="center">` + warn + "</p>", `<p align="center">` + lg(warn) + "</p>"},
		{"7: 折りたたみの見出し", "<details><summary>" + warn + " 注意</summary></details>", "<summary>" + lg(warn) + " 注意</summary>"},
		// 14: 閉じ忘れた <kbd> と <samp> は、画面では、まわりのブロックの終わりで閉じる（4.196.0）
		{"14: 閉じ忘れた <kbd> の後ろの段落", "press <kbd>Ctrl " + warn + "\n\n後ろ " + warn, "<p>後ろ " + lg(warn) + "</p>"},
		{"14: 閉じ忘れた <samp> の後ろの見出し", "<samp>a\n\n## " + warn, lg(warn) + "</h2>"},
		{"14: 閉じ忘れた <kbd> のある項目の次の項目", "- <kbd>a\n- 次 " + warn, "<li>次 " + lg(warn) + "</li>"},
		{"14: 閉じ忘れた <kbd> のあるセルの次のセル", "| <kbd>a | " + warn + " |\n| --- | --- |\n", "<th>" + lg(warn) + "</th>"},
		{"14: 開いた段落の外で閉じた <kbd>", "<p><kbd>a</p>\n<p>" + warn + "</kbd></p>", "<p>" + lg(warn) + "</kbd></p>"}, // バイト列は変えない
		{"8: 書き手の emoji-lg", `<span class="emoji-lg">x</span>`, "<p><span>x</span></p>"},
		{"8: 書き手の emoji-lg の中", `<span class="emoji-lg">` + warn + "</span>", "<p><span>" + lg(warn) + "</span></p>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := emojiHTML(t, tt.source); !strings.Contains(got, tt.want) {
				t.Errorf("HTML = %q\nwant %q を含む", got, tt.want)
			}
		})
	}

	t.Run("10: 見出し", func(t *testing.T) {
		res, err := New().Render([]byte("## "+warn+" 注意\n"), Options{})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		if want := "<h2 id=\"user-content-\ufe0f-注意\">" + lg(warn) + " 注意</h2>\n"; res.HTML != want {
			t.Errorf("HTML = %q, want %q", res.HTML, want)
		}
		if want := (Heading{Level: 2, Text: warn + " 注意", ID: "user-content-\ufe0f-注意"}); len(res.Headings) != 1 || res.Headings[0] != want {
			t.Errorf("Headings = %+v, want %+v だけ", res.Headings, want)
		}
	})
}

// emojiEverywhere は、ところどころに mark を置いた文書を返す（ケース 12・13）。注釈・属性の引用符の違い・文字参照・裸の URL を含む。
func emojiEverywhere(mark string) string {
	return strings.ReplaceAll(`---
title: x
---

# @ 見出し

段落 @ と **@ 太字** と [@ リンク](https://example.com/?a=1&b=2)、&amp; &nbsp; &#34; "引用符" https://example.com/x 。

- [ ] @ タスク
- @
  - 入れ子 @

| @ | b |
| :-- | --: |
| 1 @ | 2 |

> 引用 @

> [!WARNING]
> 注意 @

`+"```go\nfmt.Println(1)\n```\n\n```mermaid\ngraph TD\nA-->B\n```\n\n$$\nx^2\n$$\n"+`
脚注[^1]と $y$ と :rocket: 。

![代替](a.png "題")

<!-- 注釈 -->
<div align='center'>
<img src=a.png width=10 alt='x "y"'> @ <br> &lt;b&gt;
</div>

<details><summary>@</summary>

中 @

</details>

[^1]: 脚注 @
`, "@", mark)
}

// TestRender_LargeEmoji_OnlyWraps は、包みのほかを 1 バイトも変えないことと、見える文字の数え方が変わらないことを検証する
// （UT-236 のケース 12・13。NFR-030, IMP-123）。
func TestRender_LargeEmoji_OnlyWraps(t *testing.T) {
	r := New()
	opts := Options{BaseDir: goldenBaseDir, RefKey: goldenRefKey, TextRefs: true}
	big, plain := emojiEverywhere(warn), emojiEverywhere(warnText)

	html := func(source string) string {
		res, err := r.Render([]byte(source), opts)
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		// 画像の URL の版（?v=）は、ファイルが無いので付かない。残りは同じ入力なら同じ出力になる
		return res.HTML
	}
	got, want := html(big), html(plain)
	if n := strings.Count(got, lg(warn)); n != 15 { // 上の文書の @ の数（人が数えた）
		t.Errorf("包んだ数 = %d, want 15", n)
	}
	// 見出しの id には、異体字セレクタが残る（MD-021 の 4。4.199.0。BUG-138）。包みではなく、見出しの文字の違いから来る
	const id, plainID = `id="user-content-` + "\ufe0f" + `-見出し"`, `id="user-content--見出し"`
	if n := strings.Count(got, id); n != 1 {
		t.Errorf("異体字セレクタの残る id = %d 個, want 1", n)
	}
	got = strings.Replace(strings.ReplaceAll(got, lg(warn), warnText), id, plainID, 1)
	if got != want {
		t.Errorf("包みのほかが変わった\n%s", firstDiff([]byte(want), []byte(got)))
	}

	texts, err := r.VisibleTexts([]byte(big))
	if err != nil {
		t.Fatalf("VisibleTexts がエラーを返した: %v", err)
	}
	plainTexts, err := r.VisibleTexts([]byte(plain))
	if err != nil {
		t.Fatalf("VisibleTexts がエラーを返した: %v", err)
	}
	if len(texts) == 0 || len(texts) != len(plainTexts) {
		t.Fatalf("目印の数 = %d と %d, want 同じで 1 以上", len(texts), len(plainTexts))
	}
	for ref, text := range texts {
		if strings.ReplaceAll(text, warn, warnText) != plainTexts[ref] {
			t.Errorf("%s: 見える文字 = %q, want %q に U+FE0F を足したもの", ref, text, plainTexts[ref])
		}
	}
}
