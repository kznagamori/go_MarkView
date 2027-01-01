package renderer

import (
	"strings"
	"testing"
)

// renderWaveDromFile は WaveDrom ファイルを変換する。失敗した時点で打ち切る。
func renderWaveDromFile(t *testing.T, source string, opts Options) (Result, []element) {
	t.Helper()

	res, err := New().RenderWaveDromFile([]byte(source), opts)
	if err != nil {
		t.Fatalf("RenderWaveDromFile(%q) がエラーを返した: %v", source, err)
	}
	return res, scanElements(t, res.HTML)
}

// TestRenderWaveDromFile は WaveDrom ファイルの変換を検証する
// （UT-232。根拠: FR-151, FR-040, FR-146, MD-090, MD-091, AR-031, NFR-013 / IMP-115, IMP-127。4.133.0）。
//
// Mermaid ファイル（UT-225）と同じ処理を、種類だけ変えて呼ぶ（IMP-127）。**取り違えを見つけるため、Mermaid の
// 印が出ないことも見る。** Go 側は WaveJSON を解かない（AR-031）。境界を先に置く（UT-013）。
func TestRenderWaveDromFile(t *testing.T) {
	opts := Options{RefKey: testRefKey}

	// oneBlock は変換して、ただ 1 つの div.code-block を返す。
	oneBlock := func(t *testing.T, src string, opts Options) (Result, []element, element) {
		t.Helper()
		res, els := renderWaveDromFile(t, src, opts)
		blocks := withClass(byTag(els, "div"), "code-block")
		wantCount(t, "div.code-block", blocks, 1, res.HTML)
		return res, els, blocks[0]
	}

	// ケース 3: 空白だけのファイル / 空のファイル（MD-091 の 3, NFR-013）。
	for _, src := range []string{" \n\t\n", ""} {
		t.Run("3 空白だけ "+strings.ReplaceAll(src, "\n", "⏎"), func(t *testing.T) {
			res, _ := renderWaveDromFile(t, src, opts)
			if res.HTML != "" || !res.NoDiagrams || res.NeedsWaveDrom {
				t.Errorf("HTML / NoDiagrams / NeedsWaveDrom = %q / %v / %v, want 空 / true / false", res.HTML, res.NoDiagrams, res.NeedsWaveDrom)
			}
		})
	}

	// ケース 1: ファイル全体を 1 つの図とし、Markdown の中の WaveDrom のブロックと同じ形にする。
	t.Run("1 基本", func(t *testing.T) {
		const src = "{ signal: [{ name: 'a', wave: '01' }] }\n"
		res, els, block := oneBlock(t, src, opts)
		wantAttr(t, "図", block, "data-lang", "wavedrom", res.HTML)
		wantAttr(t, "図", block, "data-wavedrom", "1", res.HTML)
		wantAttr(t, "図", block, "data-ref", ref("wavedrom:0"), res.HTML)
		wantAttr(t, "図", block, "data-source", src, res.HTML)
		for _, e := range els {
			wantNoAttr(t, "<"+e.Tag+">", e, "data-mermaid", res.HTML)
		}
		if !res.NeedsWaveDrom || res.NeedsMermaid || res.NoDiagrams {
			t.Errorf("NeedsWaveDrom / NeedsMermaid / NoDiagrams = %v / %v / %v, want true / false / false", res.NeedsWaveDrom, res.NeedsMermaid, res.NoDiagrams)
		}
		if res.Headings == nil || len(res.Headings) != 0 {
			t.Errorf("Headings = %#v, want 長さ 0 の空スライス（nil にしない。IMP-110）", res.Headings)
		}
	})

	// ケース 2: 空白とタブだけの先頭の行を除く。字下げされた最初の行は残す（MD-091 の 2）。
	t.Run("2 先頭の空行と空白だけの行", func(t *testing.T) {
		res, _, block := oneBlock(t, "\n  \n\t{ reg: [] }\n", opts)
		wantAttr(t, "図", block, "data-source", "\t{ reg: [] }\n", res.HTML)
	})

	// ケース 4: 読めない中身・図でない中身でも、ブロックは 1 つ（中身を解かない。理由は画面が出す。MD-088）。
	for _, tt := range []struct{ name, src string }{
		{"4 JSON5として読めない", "{ signal: ["},
		{"4 図でない", "{ a: 1 }"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, _, block := oneBlock(t, tt.src, opts)
			wantAttr(t, "図", block, "data-wavedrom", "1", res.HTML)
			wantAttr(t, "図", block, "data-source", tt.src, res.HTML)
		})
	}

	// ケース 5: 修飾の目印は付けない / 鍵が空なら data-ref が無い。
	t.Run("5 TextRefs", func(t *testing.T) {
		_, els, _ := oneBlock(t, "{ signal: [] }\n", Options{RefKey: testRefKey, TextRefs: true})
		if got := refsOf(els, "text"); len(got) != 0 {
			t.Errorf("text: の目印がある: %v", got)
		}
	})
	t.Run("5 鍵が空", func(t *testing.T) {
		res, els, _ := oneBlock(t, "{ signal: [] }\n", Options{})
		for _, e := range els {
			wantNoAttr(t, "<"+e.Tag+">", e, "data-ref", res.HTML)
		}
	})

	// ケース 6: 原文の < > & は正しくエスケープされる。
	t.Run("6 エスケープ", func(t *testing.T) {
		const src = "{ signal: [{ name: '<b>&amp;', wave: '01' }] }\n"
		res, els, block := oneBlock(t, src, opts)
		wantAttr(t, "図", block, "data-source", src, res.HTML)
		if _, text, _, _ := diagramSource(t, res.HTML, "wavedrom"); text != "{ signal: [{ name: '<b>&amp;', wave: '01' }] }" {
			t.Errorf("原文の文字 = %q\n出力: %s", text, res.HTML)
		}
		if n := len(byTag(els, "b")); n != 0 {
			t.Errorf("原文の <b> が要素になった\n出力: %s", res.HTML)
		}
	})

	// ケース 7: WaveDrom ファイルに Front Matter は無い（IMP-125）。1 行目から --- で始まっても器を作らない。
	t.Run("7 Front Matterを作らない", func(t *testing.T) {
		const src = "---\na: 1\n---\n{ signal: [] }\n"
		res, els, block := oneBlock(t, src, opts)
		for _, e := range byTag(els, "div") {
			if cls, _ := e.Attr("class"); strings.Contains(cls, "front-matter") {
				t.Errorf("WaveDrom ファイルに Front Matter の器（%q）ができた\n出力: %s", cls, res.HTML)
			}
		}
		wantAttr(t, "図", block, "data-source", src, res.HTML)
	})

	// ケース 8: UT-213 の異常入力で panic しない。変換の中の panic は recover がエラーに変える（IMP-022）ため、
	// エラーが返らないことも見る——見ないと、panic しても気づかない。
	for _, tt := range robustInputs() {
		t.Run("8 "+tt.name, func(t *testing.T) {
			var err error
			withinLimit(t, func() { _, err = New().RenderWaveDromFile([]byte(tt.in), opts) })
			if err != nil {
				t.Errorf("RenderWaveDromFile がエラーを返した: %v", err)
			}
		})
	}
}
