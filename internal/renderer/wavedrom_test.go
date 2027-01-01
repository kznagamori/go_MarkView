package renderer

import (
	"testing"
)

// waveBlock は WaveJSON の中身 body を言語指定 lang のフェンスで囲む。
func waveBlock(lang, body string) string { return "```" + lang + "\n" + body + "\n```\n" }

// TestRender_WaveDrom は WaveDrom のブロックを検証する
// （UT-231。根拠: FR-150, FR-060, FR-061, FR-028, MD-088, AR-031 / IMP-115, IMP-129。4.133.0）。
//
// **WaveDrom として扱わないものを先に置く**（UT-013）。目印の番号は UT-217、書き換える位置は UT-222、
// NeedsWaveDrom は UT-212、行番号の目印は UT-230 が見る。
//
// **ケース 6 の式を、Go 側で弾こうとしない。** 式を実行しないことは画面の読み方（JSON5 で読む。MD-089）で
// 守り、描画スモーク（UT-825）が見る。Go 側で文字を見て弾くと、正しい WaveJSON（文字列の中の ( など）まで拒む。
func TestRender_WaveDrom(t *testing.T) {
	// oneBlock は変換して、ただ 1 つの div.code-block を返す。
	oneBlock := func(t *testing.T, src string) (string, element) {
		t.Helper()
		html := render(t, src)
		blocks := withClass(byTag(scanElements(t, html), "div"), "code-block")
		wantCount(t, "div.code-block", blocks, 1, html)
		return html, blocks[0]
	}

	// ケース 1: 別名（wavejson / wave / json）は対象にしない（MD-088。利用者の判断）。ケース 2: 前方一致で拾わない。
	for _, tt := range []struct{ name, lang string }{
		{"1 wavejson", "wavejson"},
		{"1 wave", "wave"},
		{"1 json", "json"},
		{"2 wavedrom2", "wavedrom2"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			html, block := oneBlock(t, waveBlock(tt.lang, "{ signal: [] }"))
			wantNoAttr(t, "普通のコードブロック", block, "data-wavedrom", html)
			wantNoAttr(t, "普通のコードブロック", block, "data-source", html)
			if n := len(withClass(scanElements(t, html), "wavedrom-source")); n != 0 {
				t.Errorf("wavedrom-source が %d 個ある\n出力: %s", n, html)
			}
		})
	}

	// ケース 3: wavedrom。ケース 4: 大文字小文字を区別しない（FR-150）。
	for _, tt := range []struct{ name, lang string }{
		{"3 wavedrom", "wavedrom"},
		{"4 WaveDrom", "WaveDrom"},
		{"4 WAVEDROM", "WAVEDROM"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			html, block := oneBlock(t, waveBlock(tt.lang, "{ signal: [] }"))
			wantAttr(t, "WaveDrom のブロック", block, "data-wavedrom", "1", html)
		})
	}

	// ケース 5: data-source は元のソース。原文の文字（textContent）から末尾の改行を除いたものと同じ。
	// ケース 8: 空行も 1 行として包む。data-source はタグを含まない（UT-207 のケース 8 と同じ）。
	t.Run("5・8 原文", func(t *testing.T) {
		const src = "{ signal: [\n\n] }"
		html := render(t, waveBlock("wavedrom", src))
		source, text, lines, _ := diagramSource(t, html, "wavedrom")
		if source != src {
			t.Errorf("data-source = %q, want %q\n出力: %s", source, src, html)
		}
		if text != src {
			t.Errorf("原文の文字 = %q, want %q（data-source と同じ）\n出力: %s", text, src, html)
		}
		if lines != 3 {
			t.Errorf("原文の span.line が %d 個, want 3（空行も包む）\n出力: %s", lines, html)
		}
	})

	// ケース 6: JSON5 として読めないもの・式・空。Go 側は WaveJSON を解かず、正しいかも見ない（AR-031）。
	for _, tt := range []struct{ name, src, want string }{
		{"6 読めないもの", waveBlock("wavedrom", "{ signal: ["), "{ signal: ["},
		{"6 式", waveBlock("wavedrom", "{ signal: (window.x = 1, []) }"), "{ signal: (window.x = 1, []) }"},
		{"6 空", "```wavedrom\n```\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			html, block := oneBlock(t, tt.src)
			wantAttr(t, "WaveDrom のブロック", block, "data-wavedrom", "1", html)
			wantAttr(t, "WaveDrom のブロック", block, "data-source", tt.want, html)
			if n := len(withClass(byTag(scanElements(t, html), "pre"), "wavedrom-source")); n != 1 {
				t.Errorf("pre.wavedrom-source が %d 個, want 1\n出力: %s", n, html)
			}
		})
	}

	// ケース 7: data-source の値と、原文の各 span.cl の中身が、どちらも正しくエスケープされる。
	t.Run("7 エスケープ", func(t *testing.T) {
		const src = `{ signal: [{ name: "a<b>&amp;", wave: "01" }] }`
		html := render(t, waveBlock("wavedrom", src))
		source, text, lines, cls := diagramSource(t, html, "wavedrom")
		if source != src || text != src {
			t.Errorf("data-source / 原文の文字 = %q / %q, want %q\n出力: %s", source, text, src, html)
		}
		if lines != 1 || cls != 1 {
			t.Errorf("原文の span.line / span.cl が %d / %d 個, want 1 / 1\n出力: %s", lines, cls, html)
		}
		if n := len(byTag(scanElements(t, html), "b")); n != 0 {
			t.Errorf("原文の <b> が要素になった\n出力: %s", html)
		}
	})

	// ケース 9: ハイライタに渡らない（pre に chroma のクラスが無い。IMP-111 の登録の順）。
	t.Run("9 ハイライトしない", func(t *testing.T) {
		html := render(t, waveBlock("wavedrom", "{ signal: [] }"))
		pres := byTag(scanElements(t, html), "pre")
		wantCount(t, "pre", pres, 1, html)
		wantAttr(t, "WaveDrom の原文の pre", pres[0], "class", "wavedrom-source", html)
	})
}
