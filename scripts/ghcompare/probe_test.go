// Markdown API の 2 つのモードの突き合わせに対するテスト（UT-831 の probe）。
//
// 根拠: BR-055 / MD-002。通信は対象外とし（UT-002）、API が返した HTML を文字列で渡す（どれも 2026-12-19 に実物の API が
// 返したもの）。**食い違いを見落とすと、ファイルの表示と違うものを「GitHub はこうする」と取り違える**（BUG-089）。
// そのため、食い違いとして出さなければならない入力を先に置く（UT-013）。
package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// TestCompareModes_Differ は、ファイルの表示でどちらになるかが分からない食い違いを出すことを検証する（UT-831 の probe の 1〜3）。
func TestCompareModes_Differ(t *testing.T) {
	tests := []struct {
		name, markdown, gfm string
		want                []disagreement
	}{
		{
			"ケース 1: 生 HTML のタグの直後の www.（BUG-089）",
			`<p>a <b><a href="http://www.example.com" rel="nofollow">www.example.com</a></b> b</p>`,
			`<p>a <b>www.example.com</b> b</p>`,
			[]disagreement{{before: "a <b>", markdown: `<a href="http://www.example.com"> www.example.com </a>`, gfm: "www.example.com", after: "</b> b"}},
		},
		{
			"ケース 2: Alert（ファイルの表示は gfm と同じ）",
			"<blockquote>\n<p>[!TIP]\ntop</p>\n</blockquote>",
			`<div class="markdown-alert markdown-alert-tip"><p class="markdown-alert-title"><svg class="octicon octicon-light-bulb mr-2" viewBox="0 0 16 16"><path d="M8 1.5"></path></svg>Tip</p><p>top</p>` + "\n</div>",
			[]disagreement{{markdown: "<blockquote> <p> [!TIP] top </p> </blockquote>", gfm: `<div class="markdown-alert markdown-alert-tip"> <p class="markdown-alert-title"> Tip </p> <p> top </p> </div>`}},
		},
		{
			"ケース 3: 文字になったタグの中の URL と、片方だけが通す <video>",
			`<p>E &lt;iframe src="<a href="https://example.com&quot;&gt;inside" rel="nofollow">https://example.com"&gt;inside</a> iframe&lt;/iframe&gt; F</p><p>m AUD VID n</p>`,
			`<p>E &lt;iframe src="https://example.com"&gt;inside iframe&lt;/iframe&gt; F</p><p>m AUD <video src="x.mp4">VID</video> n</p>`,
			[]disagreement{
				{before: "E <iframe", markdown: `src=" <a href="https://example.com">inside"> https://example.com">inside </a>`, gfm: `src="https://example.com">inside`, after: "iframe</iframe> F"},
				{before: "m AUD", markdown: "VID", gfm: `<video src="x.mp4"> VID </video>`, after: "n </p>"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compareModes(tt.markdown, tt.gfm); !slices.Equal(got, tt.want) {
				t.Errorf("compareModes() =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

// TestCompareModes_Same は、描き方の違いと分かっていて、見た目に関わらない差を出さないことを検証する
// （UT-831 の probe の 4・5）。出すと、どの文書でも食い違いが並び、本当の食い違いが埋もれる。
func TestCompareModes_Same(t *testing.T) {
	tests := []struct{ name, markdown, gfm string }{
		{
			"ケース 4: 見出しのアンカー・段落の中の改行・印のクラスと属性",
			`<div class="markdown-heading"><h2 class="heading-element">概要</h2><a id="user-content-概要" class="anchor" aria-label="Permalink: 概要" href="#概要"><span aria-hidden="true" class="octicon octicon-link"></span></a></div>` +
				"<p>1 行目\n2 行目 <code>x</code></p><table><tbody><tr><td nowrap=\"\">a</td></tr></tbody></table>",
			`<h2>概要</h2>` + "<p>1 行目<br>\n2 行目 <code class=\"notranslate\">x</code></p><table role=\"table\"><tbody><tr><td nowrap=\"nowrap\">a</td></tr></tbody></table>",
		},
		{
			"ケース 5: URL の空白の書き方",
			`<p><a target="_blank" rel="noopener noreferrer" href="a%20b.png"><img src="a%20b.png" alt="s" style="max-width: 100%;"></a></p>`,
			`<p><a target="_blank" rel="noopener noreferrer" href="a b.png"><img src="a b.png" alt="s" style="max-width: 100%;"></a></p>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compareModes(tt.markdown, tt.gfm); len(got) != 0 {
				t.Errorf("compareModes() = %+v, want 食い違い無し", got)
			}
		})
	}
}

// TestProbe は、いつも 2 つのモードの両方で描かせ、食い違いの有無に関わらず「ファイルの表示ではない」と知らせることを
// 検証する（UT-831 の probe の 6〜8）。**どちらか 1 つで足りる形にすると、BUG-089 と同じ取り違えが起きる。**
func TestProbe(t *testing.T) {
	var modes []string
	render := func(gfm string) func(mode, text string) (string, error) {
		modes = nil
		return func(mode, text string) (string, error) {
			modes = append(modes, mode)
			if mode == "gfm" {
				return gfm, nil
			}
			return "<p>a</p>", nil
		}
	}

	t.Run("ケース 6: 食い違いがある", func(t *testing.T) {
		var b strings.Builder
		if err := probe(&b, render("<p>b</p>"), "x"); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(modes, []string{"markdown", "gfm"}) {
			t.Errorf("描かせたモード = %q, want [markdown gfm]", modes)
		}
		for _, want := range []string{"食い違う所 1 件", "どちらも根拠にしない", "ファイルの表示"} {
			if !strings.Contains(b.String(), want) {
				t.Errorf("出力に %q が無い:\n%s", want, b.String())
			}
		}
	})
	t.Run("ケース 7: 食い違いが無くても、確かめたことにしない", func(t *testing.T) {
		var b strings.Builder
		if err := probe(&b, render("<p>a</p>"), "x"); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"食い違う所 0 件", "見当", "ファイルの表示"} {
			if !strings.Contains(b.String(), want) {
				t.Errorf("出力に %q が無い:\n%s", want, b.String())
			}
		}
	})
	t.Run("ケース 8: 片方のモードで描けなければ失敗する", func(t *testing.T) {
		fail := errors.New("429")
		err := probe(&strings.Builder{}, func(mode, _ string) (string, error) {
			if mode == "gfm" {
				return "", fail
			}
			return "<p>a</p>", nil
		}, "x")
		if !errors.Is(err, fail) {
			t.Errorf("err = %v, want %v を包んだもの", err, fail)
		}
	})
	t.Run("ケース 8: 空の出力も失敗とする（食い違い 0 件として終わらない）", func(t *testing.T) {
		if err := probe(&strings.Builder{}, func(string, string) (string, error) { return "\n", nil }, "x"); err == nil {
			t.Error("err = nil, want 失敗")
		}
	})
}
