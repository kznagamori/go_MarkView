package renderer

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// linesBasicDoc は UT-230 の「基本の文書」（34 行。行番号は仕様の表のとおり）。
const linesBasicDoc = "# 見出し\n" + // 1
	"\n" + // 2
	"段落の 1 行目\n" + // 3
	"段落の 2 行目\n" + // 4
	"\n" + // 5
	"- 項目 a\n" + // 6
	"- 項目 b\n" + // 7
	"\n" + // 8
	"> 引用の段落\n" + // 9
	"\n" + // 10
	"> [!NOTE]\n" + // 11
	"> 中の段落\n" + // 12
	"\n" + // 13
	"| h1 | h2 |\n" + // 14
	"| --- | --- |\n" + // 15
	"| a | b |\n" + // 16
	"| c | d |\n" + // 17
	"\n" + // 18
	"```go\n" + // 19
	"x := 1\n" + // 20
	"\n" + // 21
	"y := 2\n" + // 22
	"```\n" + // 23
	"\n" + // 24
	"---\n" + // 25
	"\n" + // 26
	"<div>生 HTML</div>\n" + // 27
	"\n" + // 28
	"Setext 見出し\n" + // 29
	"===\n" + // 30
	"\n" + // 31
	"本文[^1]\n" + // 32
	"\n" + // 33
	"[^1]: 脚注の段落\n" // 34

// lineMark は data-line を持つ要素の名前（div と span は最初の class を添える）と行。
type lineMark struct {
	what string
	line int
}

// lineMarks は出力の要素のうち data-line を持つものを、文書の順に返す。
func lineMarks(els []element) []lineMark {
	var got []lineMark
	for _, e := range els {
		n, ok := elementLine(e)
		if !ok {
			continue
		}
		what := e.Tag
		if e.Tag == "div" || e.Tag == "span" {
			if cls, _ := e.Attr("class"); cls != "" {
				what += "." + strings.Fields(cls)[0]
			}
		}
		got = append(got, lineMark{what, n})
	}
	return got
}

// renderLines は鍵を渡して変換する（修飾の目印は付けない）。
func renderLines(t *testing.T, source string) (Result, []element) {
	t.Helper()
	return renderWithKey(t, source, testRefKey)
}

// wantLineMarks は data-line を持つ要素の並びが want と一致することを確かめる。
func wantLineMarks(t *testing.T, res Result, els []element, want []lineMark) {
	t.Helper()

	if got := lineMarks(els); !reflect.DeepEqual(got, want) {
		t.Errorf("行の目印 = %v\nwant      %v\n出力: %s", got, want, res.HTML)
	}
}

// spanLinesIn は木の要素 n の中の span.line の数を返す。
func spanLinesIn(n *html.Node) int { return len(domByClass(n, "span", "line")) }

// TestRender_LineMarkers は行番号の目印を検証する
// （UT-230 のケース 1〜22。根拠: FR-028, NFR-030, AR-031, FR-150, FR-151 / IMP-129, IMP-111, IMP-112, IMP-113,
// IMP-115, IMP-119, IMP-125, IMP-126, IMP-127, IMP-128。4.118.0〜4.120.0。WaveDrom は 4.133.0）。
//
// 鍵は testRefKey とし、期待の行は data-line の値の : の後ろを書く。入力は正規化後の LF のテキストである
// （BOM と CRLF / CR の数え方は UT-101 と UT-103 が見る）。**付かないことを確かめるケースを先に書く**
// （UT-013）。ケース 1・2 と 3 は両方向である——3 だけなら「すべての要素に付ける」実装が、1・2 だけなら
// 「付けない」実装が通る。3 の Alert の中の p が 12 であることが、段落の行を Pos() で求める実装を捕まえる。
func TestRender_LineMarkers(t *testing.T) {
	// ケース 1: 鍵が空なら付けない。
	t.Run("1 鍵が空", func(t *testing.T) {
		got := render(t, linesBasicDoc)
		if strings.Contains(got, "data-line") || strings.Contains(got, "line-mark") {
			t.Errorf("鍵が空なのに行の目印がある\n出力: %s", got)
		}
	})

	// ケース 2: 付かない要素と、画面に行が無い行（表の区切り・囲い・Setext 見出しの下線）。
	t.Run("2 付かないもの", func(t *testing.T) {
		res, els := renderLines(t, linesBasicDoc)
		for _, e := range byTag(els, "blockquote") {
			if _, ok := elementLine(e); ok {
				t.Errorf("blockquote に data-line がある（中の段落に付ける）\n出力: %s", res.HTML)
			}
		}
		// 脚注の定義の li（div.footnotes の中の li。本文の li は 6・7 行目）には付けない。
		for _, e := range byTag(els, "li") {
			if id, _ := e.Attr("id"); strings.HasPrefix(id, "user-content-fn") {
				if _, ok := elementLine(e); ok {
					t.Errorf("脚注の定義の li に data-line がある\n出力: %s", res.HTML)
				}
			}
		}
		for _, m := range lineMarks(els) {
			switch m.line {
			case 15, 19, 23, 30:
				t.Errorf("画面に行の無い %d 行目の目印がある（%s）\n出力: %s", m.line, m.what, res.HTML)
			}
		}
		// 見出しの行の目印は thead に付け、その中の tr には付けない。
		doc := parseDOM(t, res.HTML)
		for _, thead := range domByTag(doc, "thead") {
			for _, tr := range domByTag(thead, "tr") {
				if _, ok := domAttr(tr, "data-line"); ok {
					t.Errorf("thead の中の tr に data-line がある\n出力: %s", res.HTML)
				}
			}
		}
	})

	// ケース 3: 付ける要素と行（FR-028 の表）。Alert は > [!NOTE] の行、中の段落はその次の行。
	// goldmark が脚注の一覧の前に出す hr には付けない。Setext 見出しは文字の行。脚注は文書の末尾。
	t.Run("3 付ける要素と行", func(t *testing.T) {
		res, els := renderLines(t, linesBasicDoc)
		wantLineMarks(t, res, els, []lineMark{
			{"h1", 1}, {"p", 3}, {"li", 6}, {"li", 7}, {"p", 9},
			{"div.markdown-alert", 11}, {"p", 12},
			{"thead", 14}, {"tr", 16}, {"tr", 17},
			{"div.code-block", 20}, {"hr", 25}, {"span.line-mark", 27},
			{"h1", 29}, {"p", 32}, {"p", 34},
		})
	})

	// ケース 4: 生 HTML のブロックの直前に中身の無い span.line-mark。書き手の要素に属性を足さない。
	t.Run("4 生HTMLのブロック", func(t *testing.T) {
		res, els := renderLines(t, linesBasicDoc)
		idx := -1
		for i, e := range els {
			if e.Tag == "div" && e.Text == "生 HTML" {
				idx = i
			}
		}
		if idx < 1 {
			t.Fatalf("生 HTML の div が無い\n出力: %s", res.HTML)
		}
		prev := els[idx-1]
		if cls, _ := prev.Attr("class"); prev.Tag != "span" || cls != "line-mark" {
			t.Errorf("div の直前が span.line-mark ではない（<%s class=%q>）\n出力: %s", prev.Tag, cls, res.HTML)
		}
		if n, ok := elementLine(prev); !ok || n != 27 {
			t.Errorf("span.line-mark の行 = %d（有無 %v）, want 27\n出力: %s", n, ok, res.HTML)
		}
		if prev.Text != "" {
			t.Errorf("span.line-mark に中身 %q がある\n出力: %s", prev.Text, res.HTML)
		}
		if _, ok := elementLine(els[idx]); ok {
			t.Errorf("書き手の div に data-line が付いた\n出力: %s", res.HTML)
		}
	})

	// ケース 5: コードブロックの中の空行も span.line 1 つ（番号は器の行 20 から 20・21・22）。
	t.Run("5 コードブロックの各行", func(t *testing.T) {
		res, _ := renderLines(t, linesBasicDoc)
		blocks := domByClass(parseDOM(t, res.HTML), "div", "code-block")
		if len(blocks) != 1 {
			t.Fatalf("div.code-block が %d 個, want 1\n出力: %s", len(blocks), res.HTML)
		}
		if n := spanLinesIn(blocks[0]); n != 3 {
			t.Errorf("span.line が %d 個, want 3\n出力: %s", n, res.HTML)
		}
	})

	// ケース 6: 図と数式は中身の 1 行目。$$ だけの行で始まるものはその次の行、1 行の $$a$$ はその行。
	for _, tt := range []struct {
		name, src, class string
		line, spans      int // spans は原文の span.line の数（-1 なら見ない）
	}{
		{"Mermaid", "```mermaid\ngraph TD\nA-->B\n```", "code-block", 2, 2},
		{"PlantUML", "```plantuml\n@startuml\na -> b\n@enduml\n```", "code-block", 2, 3},
		{"WaveDrom", "```wavedrom\n{ signal: [\n] }\n```", "code-block", 2, 2},
		{"math のフェンス", "```math\na\n```", "math-block", 2, -1},
		{"$$ の囲い", "$$\na\n$$", "math-block", 2, -1},
		{"1 行の $$a$$", "$$a$$", "math-block", 1, -1},
	} {
		t.Run("6 "+tt.name, func(t *testing.T) {
			res, els := renderLines(t, tt.src)
			wantLineMarks(t, res, els, []lineMark{{"div." + tt.class, tt.line}})
			if tt.spans >= 0 {
				blocks := domByClass(parseDOM(t, res.HTML), "div", tt.class)
				if len(blocks) != 1 || spanLinesIn(blocks[0]) != tt.spans {
					t.Errorf("原文の span.line の数が %d ではない\n出力: %s", tt.spans, res.HTML)
				}
			}
		})
	}

	// ケース 7: 字下げ形式のコードブロックは中身の 1 行目。中身の無いフェンスには付けない。
	t.Run("7 字下げ形式", func(t *testing.T) {
		res, els := renderLines(t, "段落\n\n    a\n    b")
		wantLineMarks(t, res, els, []lineMark{{"p", 1}, {"div.code-block", 3}})
		if blocks := domByClass(parseDOM(t, res.HTML), "div", "code-block"); len(blocks) != 1 || spanLinesIn(blocks[0]) != 2 {
			t.Errorf("span.line が 2 個ではない\n出力: %s", res.HTML)
		}
	})
	t.Run("7 中身の無いフェンス", func(t *testing.T) {
		res, els := renderLines(t, "```\n```")
		wantLineMarks(t, res, els, nil)
		if blocks := domByClass(parseDOM(t, res.HTML), "div", "code-block"); len(blocks) != 1 || spanLinesIn(blocks[0]) != 0 {
			t.Errorf("中身の無いフェンスに span.line がある、または器が無い\n出力: %s", res.HTML)
		}
	})

	// ケース 8: 段落の無い Alert（種別の段落が空になる）。見出しのほかの p が無く、data-line を持つ p も無い。
	// 4.247.0 までは `> [!NOTE]` だけで見ていたが、通常の引用になった（BUG-176。その番号は下の行）。
	t.Run("8 段落の無いAlert", func(t *testing.T) {
		res, els := renderLines(t, "> [!NOTE]\n> ***")
		wantLineMarks(t, res, els, []lineMark{{"div.markdown-alert", 1}, {"hr", 2}})
		for _, p := range byTag(els, "p") {
			if cls, _ := p.Attr("class"); cls != "markdown-alert-title" {
				t.Errorf("見出しのほかに p がある\n出力: %s", res.HTML)
			}
		}
	})

	t.Run("8 本文の無い種別の行", func(t *testing.T) {
		res, els := renderLines(t, "> [!NOTE]")
		wantLineMarks(t, res, els, []lineMark{{"p", 1}})
	})

	// ケース 29〜31: 種別の行に、強制改行・注釈・<br> を付けた Alert（BUG-160）。本文の番号は、本文のある行。
	t.Run("29 種別の行の終わりの\\と注釈", func(t *testing.T) {
		for _, src := range []string{"> [!NOTE]\\\n> a", "> [!NOTE]<br>\n> a", "> [!NOTE]<!-- x -->\n> a"} {
			res, els := renderLines(t, src)
			wantLineMarks(t, res, els, []lineMark{{"div.markdown-alert", 1}, {"p", 2}})
		}
		res, els := renderLines(t, "> [!NOTE]<!-- x\n> y -->\n> a")
		wantLineMarks(t, res, els, []lineMark{{"div.markdown-alert", 1}, {"p", 3}})
	})

	// ケース 30: 本文が種別と同じ行から始まる。同じ番号を 2 か所に出さない（番号は見出しだけに出る）。
	t.Run("30 種別と同じ行の本文", func(t *testing.T) {
		res, els := renderLines(t, "> [!NOTE]<br>a\n> b\n>\n> c")
		wantLineMarks(t, res, els, []lineMark{{"div.markdown-alert", 1}, {"p", 4}})

		res, els = renderLines(t, "> [!NOTE]<hr>a")
		wantLineMarks(t, res, els, []lineMark{{"div.markdown-alert", 1}})
	})

	// ケース 31: 種別の行の後ろが別のブロック（段落が残らない）。
	t.Run("31 種別の行の次がリスト", func(t *testing.T) {
		res, els := renderLines(t, "> [!NOTE]<br>\n> - a")
		wantLineMarks(t, res, els, []lineMark{{"div.markdown-alert", 1}, {"li", 2}})
	})

	// ケース 9: 広いリスト / 入れ子のリスト。
	t.Run("9 広いリスト", func(t *testing.T) {
		res, els := renderLines(t, "- a\n\n- b")
		wantLineMarks(t, res, els, []lineMark{{"li", 1}, {"p", 1}, {"li", 3}, {"p", 3}})
	})
	t.Run("9 入れ子のリスト", func(t *testing.T) {
		res, els := renderLines(t, "- a\n  - b")
		wantLineMarks(t, res, els, []lineMark{{"li", 1}, {"li", 2}})
	})

	// ケース 10: <details> の中で Markdown として解かれた段落。閉じのタグだけのブロックにも目印を書く。
	t.Run("10 details", func(t *testing.T) {
		res, els := renderLines(t, "<details>\n<summary>s</summary>\n\n段落\n\n</details>")
		wantLineMarks(t, res, els, []lineMark{{"span.line-mark", 1}, {"p", 4}, {"span.line-mark", 6}})
		for i, e := range els {
			if e.Tag != "details" {
				continue
			}
			var cls string
			if i > 0 {
				cls, _ = els[i-1].Attr("class")
			}
			if i == 0 || els[i-1].Tag != "span" || cls != "line-mark" {
				t.Errorf("<details> の直前が span.line-mark ではない\n出力: %s", res.HTML)
			}
		}
	})

	// ケース 11: 空行で分かれた生 HTML の表。HTML のブロックごとに 1 つ。Go の出力だけを見る
	// （ブラウザが 2 つ目を <table> の前へ移すのは画面の側。4.118.0。利用者の判断）。
	t.Run("11 空行で分かれた生HTMLの表", func(t *testing.T) {
		res, els := renderLines(t, "<table>\n<tr><td>a</td></tr>\n\n<tr><td>b</td></tr>\n</table>")
		wantLineMarks(t, res, els, []lineMark{{"span.line-mark", 1}, {"span.line-mark", 4}})
		var marks []int
		for i, e := range els {
			if cls, _ := e.Attr("class"); e.Tag == "span" && cls == "line-mark" {
				marks = append(marks, i)
			}
		}
		if len(marks) != 2 {
			t.Fatalf("span.line-mark が %d 個, want 2\n出力: %s", len(marks), res.HTML)
		}
		if next := marks[0] + 1; next >= len(els) || els[next].Tag != "table" {
			t.Errorf("1 つ目の目印の直後が <table> ではない\n出力: %s", res.HTML)
		}
		if next := marks[1] + 1; next+1 >= len(els) || els[next].Tag != "tr" || els[next+1].Text != "b" {
			t.Errorf("2 つ目の目印の直後が 2 つ目の HTML のブロック（<tr><td>b</td></tr>）ではない\n出力: %s", res.HTML)
		}
	})

	// ケース 12: YAML の Front Matter の行も数え、本文の番号はその後から。
	t.Run("12 YAMLのFront Matter", func(t *testing.T) {
		res, els := renderLines(t, "---\na: 1\nb: 2\n---\n# T")
		wantLineMarks(t, res, els, []lineMark{{"div.front-matter", 1}, {"tr", 2}, {"tr", 3}, {"h1", 5}})
		wantSourceLines(t, res, 4)
	})

	// ケース 13: TOML / 読めない YAML（読めないときは器と原文の各行だけ）。
	t.Run("13 TOMLのFront Matter", func(t *testing.T) {
		res, els := renderLines(t, "+++\na = 1\n+++\n# T")
		wantLineMarks(t, res, els, []lineMark{{"div.front-matter", 1}, {"tr", 2}, {"h1", 4}})
	})
	t.Run("13 読めないYAML", func(t *testing.T) {
		res, els := renderLines(t, "---\na: [1\n---\n# T")
		wantLineMarks(t, res, els, []lineMark{{"div.front-matter", 1}, {"h1", 4}})
		wantSourceLines(t, res, 3)
	})

	// ケース 14: PlantUML ファイル。各図の @start… の行。Go が作る各図の見出し h2 には付けない（4.120.0）。
	t.Run("14 PlantUMLファイル", func(t *testing.T) {
		res, els := renderPlantUMLFile(t, "@startuml a\nA -> B\n@enduml\n\n@startuml b\nC -> D\n@enduml", Options{RefKey: testRefKey})
		wantLineMarks(t, res, els, []lineMark{{"div.code-block", 1}, {"div.code-block", 5}})
		for _, pre := range domByClass(parseDOM(t, res.HTML), "pre", "plantuml-source") {
			if n := spanLinesIn(pre); n != 3 {
				t.Errorf("原文の span.line が %d 個, want 3\n出力: %s", n, res.HTML)
			}
		}
	})

	// ケース 15: 図の無い PlantUML ファイルのソースは、コードブロックとして各行。
	t.Run("15 図の無いPlantUMLファイル", func(t *testing.T) {
		res, els := renderPlantUMLFile(t, "Alice -> Bob\nx", Options{RefKey: testRefKey})
		wantLineMarks(t, res, els, []lineMark{{"div.code-block", 1}})
		if blocks := domByClass(parseDOM(t, res.HTML), "div", "code-block"); len(blocks) != 1 || spanLinesIn(blocks[0]) != 2 {
			t.Errorf("span.line が 2 個ではない\n出力: %s", res.HTML)
		}
	})

	// ケース 16: Mermaid ファイルは先頭の空行を除いた最初の行。空白だけのファイルには付けない。
	t.Run("16 Mermaidファイル", func(t *testing.T) {
		res, els := renderMermaidFile(t, "\n  \ngraph TD\nA-->B", Options{RefKey: testRefKey})
		wantLineMarks(t, res, els, []lineMark{{"div.code-block", 3}})
	})
	t.Run("16 空白だけのMermaidファイル", func(t *testing.T) {
		res, _ := renderMermaidFile(t, " \n\t\n", Options{RefKey: testRefKey})
		if strings.Contains(res.HTML, "data-line") || strings.Contains(res.HTML, "line-mark") {
			t.Errorf("空白だけのファイルに行の目印がある\n出力: %s", res.HTML)
		}
	})

	// ケース 17: 画像ファイルには付けない（RenderImageFile は鍵を受け取らない。鍵を渡して目印を付ける
	// 変更をしたときに落ちる確かめ）。
	t.Run("17 画像ファイル", func(t *testing.T) {
		res, _ := renderImageFile(t, filepath.Join(t.TempDir(), "a.png"), "1")
		if strings.Contains(res.HTML, "data-line") || strings.Contains(res.HTML, "line-mark") {
			t.Errorf("画像ファイルに行の目印がある\n出力: %s", res.HTML)
		}
	})

	// ケース 18: 生 HTML の data-line は残る（形だけを縛る）。Go はその値を直さない（偽装を拒むのは画面の lineOf）。
	t.Run("18 生HTMLのdata-line", func(t *testing.T) {
		res, els := renderLines(t, `<p data-line="`+testRefKey+`:99">x</p>`)
		ps := byTag(els, "p")
		if len(ps) != 1 {
			t.Fatalf("p が %d 個, want 1\n出力: %s", len(ps), res.HTML)
		}
		wantAttr(t, "生 HTML の p", ps[0], "data-line", testRefKey+":99", res.HTML)
	})

	// ケース 19: 目印を付けても構文木の形が変わらない（IMP-129 の「目印のノードを差し込まない」。Claude の案）。
	t.Run("19 鍵ありと鍵なしが目印を除いて同じ", testLinesKeepTree)

	// ケース 20: 取り込み指令で拒んだブロックも、描くブロックと同じく包んで目印を付ける（4.120.0）。
	t.Run("20 取り込み指令で拒んだブロック", func(t *testing.T) {
		res, els := renderLines(t, "```plantuml\n@startuml\n!include x.puml\n@enduml\n```")
		wantLineMarks(t, res, els, []lineMark{{"div.code-block", 2}})
		blocks := domFind(parseDOM(t, res.HTML), func(n *html.Node) bool {
			v, ok := domAttr(n, "data-puml-error")
			return ok && v == "include"
		})
		if len(blocks) != 1 {
			t.Fatalf("data-puml-error=\"include\" の器が %d 個, want 1\n出力: %s", len(blocks), res.HTML)
		}
		if pres := domByClass(blocks[0], "pre", "plantuml-source"); len(pres) != 1 || spanLinesIn(pres[0]) != 3 {
			t.Errorf("pre.plantuml-source の span.line が 3 個ではない\n出力: %s", res.HTML)
		}
	})

	// ケース 21: 文字の無い見出しは Lines() に区間が無いため、Pos() の行（goldmark v1.8.5。4.120.0）。
	t.Run("21 文字の無い見出し", func(t *testing.T) {
		res, els := renderLines(t, "a\n\n#\n\nb")
		wantLineMarks(t, res, els, []lineMark{{"p", 1}, {"h1", 3}, {"p", 5}})
	})

	// ケース 22: WaveDrom ファイルは先頭の空行を除いた最初の行。空白だけのファイルには付けない（Mermaid ファイルの
	// ケース 16 と同じ処理。FR-151。4.133.0）。
	t.Run("22 WaveDromファイル", func(t *testing.T) {
		res, els := renderWaveDromFile(t, "\n{ signal: [\n] }", Options{RefKey: testRefKey})
		wantLineMarks(t, res, els, []lineMark{{"div.code-block", 2}})
		if blocks := domByClass(parseDOM(t, res.HTML), "div", "code-block"); len(blocks) != 1 || spanLinesIn(blocks[0]) != 2 {
			t.Errorf("原文の span.line の数が 2 ではない\n出力: %s", res.HTML)
		}
	})
	t.Run("22 空白だけのWaveDromファイル", func(t *testing.T) {
		res, _ := renderWaveDromFile(t, " \n\t\n", Options{RefKey: testRefKey})
		if strings.Contains(res.HTML, "data-line") || strings.Contains(res.HTML, "line-mark") {
			t.Errorf("空白だけのファイルに行の目印がある\n出力: %s", res.HTML)
		}
	})
}

// wantSourceLines は Front Matter の原文の span.line の数を確かめる。
func wantSourceLines(t *testing.T, res Result, want int) {
	t.Helper()

	sources := domByClass(parseDOM(t, res.HTML), "div", "front-matter-source")
	if len(sources) != 1 {
		t.Fatalf("div.front-matter-source が %d 個, want 1\n出力: %s", len(sources), res.HTML)
	}
	if n := spanLinesIn(sources[0]); n != want {
		t.Errorf("原文の span.line が %d 個, want %d\n出力: %s", n, want, res.HTML)
	}
}
