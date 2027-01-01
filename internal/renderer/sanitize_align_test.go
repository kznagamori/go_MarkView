package renderer

import (
	"strings"
	"testing"
)

// 本ファイルは、文字の寄せ（align）を、GitHub と同じ要素と値で通すこと（4.212.0。BUG-151）を検証する。
//
// ブラウザは、どの要素の align も文字の寄せ（text-align）として扱い、中の段落や見出しに受け継ぐ。middle は中央と読む
// （W1 と L1 で測った）。GitHub はどちらも残す（公開ファイルで確かめた）。

// TestRender_Sanitize_AlignElements は、段落・見出し・表のほかの要素でも align が残ることを検証する（UT-209 の
// ケース 110。根拠: MD-072 / IMP-116。BUG-151）。
func TestRender_Sanitize_AlignElements(t *testing.T) {
	// 中に置く場所の決まっている要素は、その親の中に書く。
	wrap := map[string][2]string{
		"li": {"<ul>", "</ul>"}, "dt": {"<dl>", "</dl>"}, "dd": {"<dl>", "</dl>"}, "summary": {"<details>", "</details>"},
		"rt": {"<ruby>", "</ruby>"}, "rp": {"<ruby>", "</ruby>"},
	}
	for _, tag := range strings.Fields("a b i strong em s del strike ins mark sub sup span code kbd samp var q ruby rt rp " +
		"blockquote pre ul ol li dl dt dd details summary") {
		t.Run("110 "+tag, func(t *testing.T) {
			w := wrap[tag]
			out := render(t, "<div>"+w[0]+"<"+tag+` align="center">x</`+tag+">"+w[1]+"</div>\n")
			els := byTag(scanElements(t, out), tag)
			if len(els) != 1 {
				t.Fatalf("%s が %d 個, want 1\n出力: %s", tag, len(els), out)
			}
			if got, _ := els[0].Attr("align"); got != "center" {
				t.Errorf("%s の align = %q, want center\n出力: %s", tag, got, out)
			}
		})
	}

	// 段落の中に書いたものと、中に段落を持つもの（README で使われる形）。
	for _, tt := range []struct{ name, in, tag, want string }{
		{"段落の中の a", `文 <a href="https://example.com/" align="right">x</a> 文`, "a", "right"},
		{"中に段落を持つ strong", "<strong align=\"center\">\n\n段落\n\n</strong>", "strong", "center"},
		{"引用符の無い値", "<strong align=center>x</strong>", "strong", "center"},
		{"li の justify", `<ul><li align="justify">x</li></ul>`, "li", "justify"},
		{"span の LEFT", `文 <span align="LEFT">x</span>`, "span", "LEFT"},
	} {
		t.Run("110 "+tt.name, func(t *testing.T) {
			out := render(t, tt.in+"\n")
			els := byTag(scanElements(t, out), tt.tag)
			if len(els) != 1 {
				t.Fatalf("%s が %d 個, want 1\n出力: %s", tt.tag, len(els), out)
			}
			if got, _ := els[0].Attr("align"); got != tt.want {
				t.Errorf("align = %q, want %q\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_Sanitize_AlignMiddle は、値の middle を通し、寄せにならない値は今までどおり落とすことを検証する
// （UT-209 のケース 111・112。根拠: MD-072 / IMP-116。BUG-151）。
//
// **111 と 112 は両方向である。** 111 だけなら、値を縛らない実装が通る。112 だけなら、4.211.0 までの
// 「middle を落とす」実装が通る。
func TestRender_Sanitize_AlignMiddle(t *testing.T) {
	cell := func(tag, v string) string {
		return "<table><tbody><tr><" + tag + ` align="` + v + `">x</` + tag + "></tr></tbody></table>"
	}
	checkAttrCases(t, []attrCase{
		// ケース 111: 残る
		{"111 p", `<p align="middle">x</p>`, "p", "align", "middle", false},
		{"111 div の MIDDLE", `<div align="MIDDLE">x</div>`, "div", "align", "MIDDLE", false},
		{"111 h2", `<h2 align="middle">x</h2>`, "h2", "align", "middle", false},
		{"111 td", cell("td", "middle"), "td", "align", "middle", false},
		{"111 th", cell("th", "middle"), "th", "align", "middle", false},
		{"111 tr", `<table><tbody><tr align="middle"><td>x</td></tr></tbody></table>`, "tr", "align", "middle", false},
		{"111 pre", `<pre align="middle">x</pre>`, "pre", "align", "middle", false},
		{"111 summary", `<details><summary align="middle">x</summary></details>`, "summary", "align", "middle", false},
		// ケース 112: 落ちる（要素は残る）
		{"112 表そのものの middle", `<table align="middle"><tr><td>x</td></tr></table>`, "table", "align", "", true},
		{"112 pre の top", `<pre align="top">x</pre>`, "pre", "align", "", true},
		{"112 li の空白の付いた center", `<ul><li align=" center">x</li></ul>`, "li", "align", "", true},
		{"112 strong の centre", `<strong align="centre">x</strong>`, "strong", "align", "", true},
		{"112 blockquote の char", `<blockquote align="char">x</blockquote>`, "blockquote", "align", "", true},
		{"112 td の absmiddle", cell("td", "absmiddle"), "td", "align", "", true},
	}, Options{})
}

// TestRender_Sanitize_AlignPreCode は、すぐ中が <code> の <pre> だけ align を落とすことを検証する（UT-209 の
// ケース 113。根拠: MD-072 / IMP-116。BUG-151）。GitHub は、この形の <pre> をコードブロックとして作り直す。
func TestRender_Sanitize_AlignPreCode(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		{"すぐ中が code", `<pre align="center"><code>x</code></pre>`, `<pre><code>x</code></pre>`},
		{"間が空白だけ", "<pre align=\"center\">\n  <code>x</code>\n</pre>", "<pre>\n  <code>x</code>\n</pre>"},
		{"ほかの属性は残る", `<pre dir="rtl" align="center"><code>x</code></pre>`, `<pre dir="rtl"><code>x</code></pre>`},
		{"中が文字", `<pre align="center">x</pre>`, `<pre align="center">x</pre>`},
		{"文字の後ろに code", `<pre align="center">x <code>y</code></pre>`, `<pre align="center">x <code>y</code></pre>`},
		{"間にほかの要素", `<pre align="center"><b><code>y</code></b></pre>`, `<pre align="center"><b><code>y</code></b></pre>`},
		{"空の pre の後ろの code", `<pre align="center"></pre><code>y</code>`, `<pre align="center"></pre><code>y</code>`},
		{"2 つ続く", `<pre align="center"><code>x</code></pre><pre align="right">y</pre>`, `<pre><code>x</code></pre><pre align="right">y</pre>`},
	} {
		t.Run("113 "+tt.name, func(t *testing.T) {
			if out := render(t, tt.in+"\n"); !strings.Contains(out, tt.want) {
				t.Errorf("出力に %q が無い\n出力: %s", tt.want, out)
			}
		})
	}
}
