package renderer

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// obj は 1 文字と数える部品（数式・画像・脚注の参照）の文字 U+FFFC（IMP-123。4.77.0。利用者の判断）。
const obj = "￼"

// backlink は脚注の戻りリンクの 2 文字（U+00A0 と ↩（U+21A9））。変換器が前に &#160; を書く。
const backlink = " ↩"

// visible は text:<index> の見える文字を求める。失敗した時点で打ち切る。
func visible(t *testing.T, source string, target TextTarget) *TextBlock {
	t.Helper()

	tb, err := New().Visible([]byte(source), target)
	if err != nil {
		t.Fatalf("Visible(%q, %+v) がエラーを返した: %v", source, target, err)
	}
	if tb == nil {
		t.Fatalf("Visible(%q, %+v) が nil を返した", source, target)
	}
	return tb
}

// text は修飾できるブロックの指定（text:<n>）を作る。
func textN(n int) TextTarget { return TextTarget{Index: n} }

// coveredByAtom は見える文字の位置 i が、いずれかの部品の区間に含まれるかを返す。
func coveredByAtom(tb *TextBlock, i int) bool {
	for _, a := range tb.Atoms {
		if a.Start <= i && i < a.Stop {
			return true
		}
	}
	return false
}

// hasAtom は部品の区間に want があるかを返す。
func hasAtom(tb *TextBlock, want Span) bool {
	for _, a := range tb.Atoms {
		if a == want {
			return true
		}
	}
	return false
}

// inlinesOf は Kind が kind のインラインの要素を返す。
func inlinesOf(tb *TextBlock, kind string) []InlineSpan {
	var got []InlineSpan
	for _, in := range tb.Inlines {
		if in.Kind == kind {
			got = append(got, in)
		}
	}
	return got
}

// TestVisible は見える文字の数え方と、ソースとの対応を検証する
// （UT-220 のケース 1〜19・23〜30。ケース 26〜30 は testVisibleMarks。根拠: FR-146, FR-147, AR-031 / IMP-120, IMP-123, IMP-121）。
//
// **画面側（IMP-266）と同じ数え方であることは、ここでは見えない。** 一致は描画スモークが見る
// （UT-817）。ここで見るのは、Go 側が IMP-123 の表どおりに数えることである。
// 期待値は IMP-123 の表から人が書いた（UT-031）。
func TestVisible(t *testing.T) {
	// ケース 1: エスケープと文字参照を解いた文字を、元の区間に対応させる。
	t.Run("1 エスケープと文字参照", func(t *testing.T) {
		const src = `a\*b &amp; c`
		tb := visible(t, src, textN(0))
		if got := string(tb.Visible); got != "a*b & c" {
			t.Fatalf("Visible = %q, want %q", got, "a*b & c")
		}
		want := []Span{{0, 1}, {1, 3}, {3, 4}, {4, 5}, {5, 10}, {10, 11}, {11, 12}}
		if !reflect.DeepEqual(tb.Source, want) {
			t.Errorf("Source = %v, want %v", tb.Source, want)
		}
	})

	// ケース 2: ソフト改行は \n 1 つ。
	t.Run("2 ソフト改行", func(t *testing.T) {
		tb := visible(t, "a\nb", textN(0))
		if got := string(tb.Visible); got != "a\nb" || tb.HardBreaks != 0 {
			t.Errorf("Visible = %q, HardBreaks = %d, want %q, 0", got, tb.HardBreaks, "a\nb")
		}
	})

	// ケース 3: ハード改行（半角空白 2 つ / バックスラッシュ）も \n 1 つで、HardBreaks を数える。
	for _, src := range []string{"a  \nb", "a\\\nb"} {
		t.Run("3 ハード改行 "+src, func(t *testing.T) {
			tb := visible(t, src, textN(0))
			if got := string(tb.Visible); got != "a\nb" || tb.HardBreaks != 1 {
				t.Errorf("Visible = %q, HardBreaks = %d, want %q, 1", got, tb.HardBreaks, "a\nb")
			}
		})
	}

	// ケース 4: インラインコードは中の文字。部品。
	t.Run("4 インラインコード", func(t *testing.T) {
		tb := visible(t, "x `co` y", textN(0))
		if got := string(tb.Visible); got != "x co y" {
			t.Errorf("Visible = %q, want %q", got, "x co y")
		}
		if !hasAtom(tb, Span{2, 4}) {
			t.Errorf("Atoms = %v, want [2, 4) を含む", tb.Atoms)
		}
	})

	// ケース 5: 数式は 1 文字（U+FFFC）。部品。
	t.Run("5 数式", func(t *testing.T) {
		tb := visible(t, "x $a+b$ y", textN(0))
		if got := string(tb.Visible); got != "x "+obj+" y" {
			t.Errorf("Visible = %q, want %q", got, "x "+obj+" y")
		}
		if !hasAtom(tb, Span{2, 3}) {
			t.Errorf("Atoms = %v, want [2, 3) を含む", tb.Atoms)
		}
	})

	// ケース 6: 画像は、生 HTML の <img> も 1 文字。
	for _, src := range []string{"x ![alt](a.png) y", `x <img src="a.png"> y`} {
		t.Run("6 画像 "+src, func(t *testing.T) {
			tb := visible(t, src, textN(0))
			if got := string(tb.Visible); got != "x "+obj+" y" {
				t.Errorf("Visible = %q, want %q", got, "x "+obj+" y")
			}
			if !hasAtom(tb, Span{2, 3}) {
				t.Errorf("Atoms = %v, want [2, 3) を含む", tb.Atoms)
			}
		})
	}

	// ケース 7: 脚注の参照は 1 文字。脚注の段落の戻りリンクは 2 文字で部品、Source は長さ 0。
	t.Run("7 脚注", func(t *testing.T) {
		const src = "本文[^1]\n\n[^1]: 注\n"
		if got := string(visible(t, src, textN(0)).Visible); got != "本文"+obj {
			t.Errorf("text:0 = %q, want %q", got, "本文"+obj)
		}
		tb := visible(t, src, textN(1))
		if got := string(tb.Visible); got != "注"+backlink {
			t.Fatalf("text:1 = %q, want %q", got, "注"+backlink)
		}
		for _, i := range []int{1, 2} {
			if !coveredByAtom(tb, i) {
				t.Errorf("戻りリンクの %d 文字目が部品に入っていない: Atoms = %v", i, tb.Atoms)
			}
			if i < len(tb.Source) && tb.Source[i].Start != tb.Source[i].Stop {
				t.Errorf("戻りリンクの %d 文字目の Source = %v, want 長さ 0（ソースに無い）", i, tb.Source[i])
			}
		}
	})

	// ケース 8: 絵文字ショートコードは絵文字の値（部品）。ZWJ でつないだ絵文字は符号位置で数える。
	t.Run("8 絵文字ショートコード", func(t *testing.T) {
		tb := visible(t, ":sparkles:", textN(0))
		if got := string(tb.Visible); got != "✨" {
			t.Errorf("Visible = %q, want %q", got, "✨")
		}
		if !hasAtom(tb, Span{0, 1}) {
			t.Errorf("Atoms = %v, want [0, 1) を含む", tb.Atoms)
		}
	})
	t.Run("8 ZWJ の絵文字", func(t *testing.T) {
		const family = "\U0001F468‍\U0001F469‍\U0001F467" // 5 符号位置
		tb := visible(t, family, textN(0))
		if len(tb.Visible) != 5 {
			t.Errorf("len(Visible) = %d, want 5（符号位置で数える）", len(tb.Visible))
		}
	})

	// ケース 9: 自動リンクは中の文字。部品。
	for _, tt := range []struct{ src, want string }{
		{"<https://a.b>", "https://a.b"},
		{"www.a.b", "www.a.b"},
		{"https://a.b/?c=1&amp;d", "https://a.b/?c=1&amp;d"}, // 裸の URL の中は綴りのまま（4.163.0。BUG-093）
	} {
		t.Run("9 自動リンク "+tt.src, func(t *testing.T) {
			tb := visible(t, tt.src, textN(0))
			if got := string(tb.Visible); got != tt.want {
				t.Errorf("Visible = %q, want %q", got, tt.want)
			}
			if !hasAtom(tb, Span{0, len([]rune(tt.want))}) {
				t.Errorf("Atoms = %v, want [0, %d) を含む", tb.Atoms, len([]rune(tt.want)))
			}
		})
	}

	// ケース 10: 生 HTML のタグは 0 文字。中の文字は数える。
	t.Run("10 生HTMLのタグ", func(t *testing.T) {
		if got := string(visible(t, "a<b>c</b>d", textN(0)).Visible); got != "acd" {
			t.Errorf("Visible = %q, want %q", got, "acd")
		}
	})

	// ケース 11: チェックボックスは 0 文字で、後ろの空白も数えない（4.76.0）。
	t.Run("11 タスク", func(t *testing.T) {
		if got := string(visible(t, "- [ ] 買い物", textN(0)).Visible); got != "買い物" {
			t.Errorf("Visible = %q, want %q", got, "買い物")
		}
	})

	// ケース 12: 入れ子の手前で止め、文字の後ろの改行を数えない（4.76.0）。
	t.Run("12 入れ子のリスト", func(t *testing.T) {
		const src = "- 親\n  - 子\n"
		if got := string(visible(t, src, textN(0)).Visible); got != "親" {
			t.Errorf("text:0 = %q, want %q", got, "親")
		}
		if got := string(visible(t, src, textN(1)).Visible); got != "子" {
			t.Errorf("text:1 = %q, want %q", got, "子")
		}
	})

	// ケース 13: Alerts の見出しは修飾できるブロックではない。
	t.Run("13 Alerts", func(t *testing.T) {
		if got := string(visible(t, "> [!NOTE]\n> 本文", textN(0)).Visible); got != "本文" {
			t.Errorf("text:0 = %q, want %q", got, "本文")
		}
	})

	// ケース 35: 種別と同じ行に書いた本文（BUG-160）。取り除いた <br> とその後ろの空白を数えず、位置は本文の文字を指す。
	t.Run("35 種別と同じ行の本文", func(t *testing.T) {
		tb := visible(t, "> [!NOTE]<br> ab\n> c", textN(0))
		if got := string(tb.Visible); got != "ab\nc" {
			t.Errorf("text:0 = %q, want %q", got, "ab\nc")
		}
		want := []Span{{14, 15}, {15, 16}, {16, 17}, {19, 20}}
		if len(tb.Source) != len(want) {
			t.Fatalf("Source = %v, want %v", tb.Source, want)
		}
		for i := range want {
			if tb.Source[i] != want[i] {
				t.Errorf("Source[%d] = %v, want %v", i, tb.Source[i], want[i])
			}
		}
	})

	t.Run("35 種別の行の注釈と同じ文字", func(t *testing.T) { // 位置を探し始めるのは本文の頭から
		tb := visible(t, "> [!NOTE]<!-- [^ --><br>[^1]\n\n[^1]: a\n", textN(0))
		if len(tb.Source) != 1 || tb.Source[0] != (Span{24, 28}) {
			t.Errorf("Source = %v, want [{24 28}]", tb.Source)
		}
	})

	// ケース 14: 表のセルも対象（UT-110 の基本の文書の本体 1 行目 1 列目）。
	t.Run("14 表のセル", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| x |\n"
		tb := visible(t, src, TextTarget{Cell: true, Table: 0, Row: 1, Col: 0})
		if got := string(tb.Visible); got != "1" {
			t.Errorf("Visible = %q, want %q", got, "1")
		}
	})

	// ケース 15: インラインの要素の区間（見える文字の上の Text、ソースの上の Open / Close）。
	t.Run("15 インラインの要素", func(t *testing.T) {
		tb := visible(t, "**a**~~b~~[c](u)`d`", textN(0))
		check := func(kind string, want InlineSpan, checkMarks bool) {
			t.Helper()
			got := inlinesOf(tb, kind)
			if len(got) != 1 {
				t.Fatalf("Kind %q のインラインが %d 個, want 1: %+v", kind, len(got), tb.Inlines)
			}
			if got[0].Text != want.Text {
				t.Errorf("%s の Text = %v, want %v", kind, got[0].Text, want.Text)
			}
			if checkMarks && (got[0].Open != want.Open || got[0].Close != want.Close) {
				t.Errorf("%s の Open / Close = %v / %v, want %v / %v", kind, got[0].Open, got[0].Close, want.Open, want.Close)
			}
		}
		check("strong", InlineSpan{Text: Span{0, 1}, Open: Span{0, 2}, Close: Span{3, 5}}, true)
		check("strike", InlineSpan{Text: Span{1, 2}, Open: Span{5, 7}, Close: Span{8, 10}}, true)
		// リンクの閉じは `]` から構文の終わりまで、インラインコードはバッククォートの並び（4.86.0）。
		check("link", InlineSpan{Text: Span{2, 3}, Open: Span{10, 11}, Close: Span{12, 16}}, true)
		check("code", InlineSpan{Text: Span{3, 4}, Open: Span{16, 17}, Close: Span{18, 19}}, true)
	})

	// ケース 16: 生 HTML のタグの対の種類。色は IMP-116 が通すもの（UT-209 のケース 25〜28・35・36）と
	// 同じ判定で読む。
	t.Run("16 生HTMLのタグの対", func(t *testing.T) {
		tests := []struct {
			src   string
			kind  string
			color string
		}{
			{"<del>x</del>", "del", ""},
			{"<s>x</s>", "s", ""},
			{"<strike>x</strike>", "strike-tag", ""},
			{`<span style="color: #d1242f">x</span>`, "color", "red"},
			{`<span style="color:#D1242F">x</span>`, "color", "red"},
			{`<span style="color: #123456">x</span>`, "html", ""},
			{`<span style="color: #d1242f;">x</span>`, "color", "red"},
			{`<span style="color: #d1242f; font-weight: bold">x</span>`, "html", ""},
			{`<span style="color: #d1242f !important">x</span>`, "html", ""},
			{`<span style="color: #d1242f; color: #0969da">x</span>`, "html", ""},
		}
		for _, tt := range tests {
			t.Run(tt.src, func(t *testing.T) {
				tb := visible(t, tt.src, textN(0))
				if len(tb.Inlines) != 1 {
					t.Fatalf("Inlines が %d 個, want 1: %+v", len(tb.Inlines), tb.Inlines)
				}
				if got := tb.Inlines[0]; got.Kind != tt.kind || got.Color != tt.color {
					t.Errorf("Kind / Color = %q / %q, want %q / %q", got.Kind, got.Color, tt.kind, tt.color)
				}
				if tb.Inlines[0].Text != (Span{0, 1}) {
					t.Errorf("Text = %v, want [0, 1)", tb.Inlines[0].Text)
				}
			})
		}
	})

	// ケース 17: 同じブロックの中で開きと閉じがそろったものだけを対にする。
	t.Run("17 そろわないタグ", func(t *testing.T) {
		for _, tt := range []struct {
			src    string
			target int
		}{
			{"a<del>b", 0},
			{"a</del>b", 0},
			{"<del>a\n\nb</del>", 0},
			{"<del>a\n\nb</del>", 1},
			// 開きと閉じの名前が違うものも対にしない（「そろった」は同じ名前のタグ。IMP-123）。
			{"<del>a</s>b", 0},
		} {
			tb := visible(t, tt.src, textN(tt.target))
			for _, kind := range []string{"del", "s"} {
				if got := inlinesOf(tb, kind); len(got) != 0 {
					t.Errorf("%q の text:%d に %s がある: %+v", tt.src, tt.target, kind, got)
				}
			}
		}
	})

	// ケース 18: tagfilter で文字にしたタグは見える文字に数える（画面にもタグの文字が出る。4.160.0。IMP-123。
	// BUG-084。4.159.0 までは 0 文字とし、"a x b" だった）。ほかの生 HTML のタグは 0 文字のまま（サニタイズの結果を
	// 解き直して合わせない。画面と食い違えば、修飾できないだけで済む）。
	t.Run("18 文字にしたタグとサニタイズで消えるもの", func(t *testing.T) {
		if got := string(visible(t, "a <script>x</script> b", textN(0)).Visible); got != "a <script>x</script> b" {
			t.Errorf("Visible = %q, want %q", got, "a <script>x</script> b")
		}
		if got := string(visible(t, `a <TITLE x="&amp;">t</TITLE> b`, textN(0)).Visible); got != `a <TITLE x="&">t</TITLE> b` {
			t.Errorf("Visible = %q, want %q（文字参照だけを解く）", got, `a <TITLE x="&">t</TITLE> b`)
		}
		if tb := visible(t, "a <script>x</script> b", textN(0)); len(inlinesOf(tb, "html")) != 0 {
			t.Errorf("文字にしたタグが対になっている: %+v", tb.Inlines)
		}
		if got := string(visible(t, `<input type="checkbox"> c`, textN(0)).Visible); got != " c" {
			t.Errorf("Visible = %q, want %q", got, " c")
		}
	})

	// ケース 19: 目印と同じく、脚注の変換の後の木で数える（IMP-120, BUG-027）。
	t.Run("19 脚注の定義が本文より前", func(t *testing.T) {
		const src = "[^1]: 脚注の段落\n\n本文の段落[^1]\n"
		if got := string(visible(t, src, textN(0)).Visible); got != "本文の段落"+obj {
			t.Errorf("text:0 = %q, want %q（本文の段落）", got, "本文の段落"+obj)
		}
	})

	// ケース 23: インラインコードの中はエスケープも文字参照も解かず、改行は半角空白 1 つ（4.78.0）。
	t.Run("23 インラインコードの中", func(t *testing.T) {
		if got := string(visible(t, "x `a\\*b&amp;c` y", textN(0)).Visible); got != `x a\*b&amp;c y` {
			t.Errorf("Visible = %q, want %q", got, `x a\*b&amp;c y`)
		}
		if got := string(visible(t, "`a\nb`", textN(0)).Visible); got != "a b" {
			t.Errorf("Visible = %q, want %q", got, "a b")
		}
	})

	// ケース 24: Render・Locate と同じ前処理を使い、ずれを戻す（UT-218 のケース 5〜7 と同じ補正）。
	// YAML の Front Matter は 4.118.0 で足した（4.116.0 から YAML も前処理が除く。IMP-121, IMP-123）。
	for _, tt := range []struct {
		name string
		src  string
		want Span
	}{
		{"TOML", "+++\na = 1\n+++\n会議", Span{14, 17}},
		{"YAML", "---\na: 1\n---\n会議", Span{13, 16}},
		{"閉じの無いYAML", "---\n会議", Span{4, 7}},
		{"対応表でないYAML", "---\n会議\n\n---\n", Span{4, 7}},
	} {
		t.Run("24 Front Matter "+tt.name, func(t *testing.T) {
			tb := visible(t, tt.src, textN(0))
			if got := string(tb.Visible); got != "会議" {
				t.Fatalf("Visible = %q, want %q", got, "会議")
			}
			if tb.Source[0] != tt.want {
				t.Errorf("会 の Source = %v, want %v", tb.Source[0], tt.want)
			}
		})
	}

	// ケース 25: UT-217 のケース 30 の 2 つの項目。
	t.Run("25 リストの項目の2つ目のTextBlock", func(t *testing.T) {
		if got := string(visible(t, listSecondTextBlock, textN(0)).Visible); got != "a" {
			t.Errorf("text:0 = %q, want %q（2 つ目の TextBlock の b を数えない）", got, "a")
		}
	})
	t.Run("25 最初の子がコードブロックの項目", func(t *testing.T) {
		if _, err := New().Visible([]byte(listFirstFence), textN(0)); err == nil {
			t.Error("text: の無い項目で Visible がエラーを返さなかった")
		}
	})

	testVisibleMarks(t)
}

// inlineMark はインラインの要素の種類と、ソース上の開きと閉じの記号・タグの区間。
type inlineMark struct {
	kind        string
	open, close Span
}

// inlineMarks は Inlines を、並びの順に mark にする。
func inlineMarks(tb *TextBlock) []inlineMark {
	var got []inlineMark
	for _, in := range tb.Inlines {
		got = append(got, inlineMark{in.Kind, in.Open, in.Close})
	}
	return got
}

// testVisibleMarks は記号・タグの区間とソースの区間を検証する（UT-220 のケース 26〜30。4.86.0。
// 独立したレビューの指摘と、その確かめの中で見つけたもの）。期待値は入力のバイトを数えて人が書いた。
func testVisibleMarks(t *testing.T) {
	// ケース 26: 中身の端が別の要素（強調・リンク・コード・生 HTML のタグ）でも、記号はその要素のもの。
	// 並びは入れ子の外側から（中身が同じなら、記号・タグがソースで先に出る方が外側）。
	for _, tt := range []struct {
		src  string
		want []inlineMark
	}{
		{"x ~~**a**~~ y", []inlineMark{{"strike", Span{2, 4}, Span{9, 11}}, {"strong", Span{4, 6}, Span{7, 9}}}},
		{"x **~~a~~** y", []inlineMark{{"strong", Span{2, 4}, Span{9, 11}}, {"strike", Span{4, 6}, Span{7, 9}}}},
		{"x ~~[a](u)~~ y", []inlineMark{{"strike", Span{2, 4}, Span{10, 12}}, {"link", Span{4, 5}, Span{6, 10}}}},
		{"x **`c`d** y", []inlineMark{{"strong", Span{2, 4}, Span{8, 10}}, {"code", Span{4, 5}, Span{6, 7}}}},
		{"x ~~<del>a</del>~~ y", []inlineMark{{"strike", Span{2, 4}, Span{16, 18}}, {"del", Span{4, 9}, Span{10, 16}}}},
		{"x ~~a `c`~~ y", []inlineMark{{"strike", Span{2, 4}, Span{9, 11}}, {"code", Span{6, 7}, Span{8, 9}}}},
		// インラインコードの閉じは、開きと同じ長さの並び（中の `b` の前の 1 つは閉じではない）。
		{"x ``a`b`` y", []inlineMark{{"code", Span{2, 4}, Span{7, 9}}}},
		{"x ***a*** y", []inlineMark{{"emphasis", Span{2, 3}, Span{8, 9}}, {"strong", Span{3, 5}, Span{6, 8}}}},
		{"<del>**a**</del>", []inlineMark{{"del", Span{0, 5}, Span{10, 16}}, {"strong", Span{5, 7}, Span{8, 10}}}},
	} {
		t.Run("26 記号の区間 "+tt.src, func(t *testing.T) {
			if got := inlineMarks(visible(t, tt.src, textN(0))); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Inlines\n got = %v\nwant = %v", got, tt.want)
			}
		})
	}

	// ケース 27: リンクと画像の閉じは `]` から構文の終わりまで（参照リンクの 3 つの形を含む）。
	// 画像の 1 文字の Source は画像の構文の全体。
	for _, tt := range []struct {
		name, src string
		want      inlineMark
	}{
		{"インライン", "[a](u)", inlineMark{"link", Span{0, 1}, Span{2, 6}}},
		{"空の文字", "[](u)", inlineMark{"link", Span{0, 1}, Span{1, 5}}},
		{"完全な参照", "[x][r]\n\n[r]: /u", inlineMark{"link", Span{0, 1}, Span{2, 6}}},
		{"省略した参照", "[x][]\n\n[x]: /u", inlineMark{"link", Span{0, 1}, Span{2, 5}}},
		{"短い参照", "[x]\n\n[x]: /u", inlineMark{"link", Span{0, 1}, Span{2, 3}}},
		{"画像", `![i](s "t")`, inlineMark{"image", Span{0, 2}, Span{3, 11}}},
	} {
		t.Run("27 リンクと画像 "+tt.name, func(t *testing.T) {
			tb := visible(t, tt.src, textN(0))
			if got := inlineMarks(tb); len(got) != 1 || got[0] != tt.want {
				t.Errorf("Inlines = %v, want [%v]", got, tt.want)
			}
			if tt.want.kind == "image" && (len(tb.Source) != 1 || tb.Source[0] != (Span{0, 11})) {
				t.Errorf("画像の Source = %v, want [[0, 11)]", tb.Source)
			}
		})
	}

	// ケース 28: 閉じの記号の残りは、使われた記号の後ろにある（goldmark は残りの文字のノードの区間を
	// 並びの頭に置いたままにする）。強調の閉じの記号と重ならない。
	for _, tt := range []struct {
		src, visible string
		last         Span
	}{
		{"*a**", "a*", Span{3, 4}},
		{"~a~~", "a~", Span{3, 4}},
		{"***a****", "a*", Span{7, 8}},
	} {
		t.Run("28 閉じの記号の残り "+tt.src, func(t *testing.T) {
			tb := visible(t, tt.src, textN(0))
			if got := string(tb.Visible); got != tt.visible {
				t.Fatalf("Visible = %q, want %q", got, tt.visible)
			}
			if got := tb.Source[len(tb.Source)-1]; got != tt.last {
				t.Errorf("残りの記号の Source = %v, want %v", got, tt.last)
			}
		})
	}
	t.Run("28 閉じの記号の残りと入れ子の強調", func(t *testing.T) {
		want := []inlineMark{{"emphasis", Span{0, 1}, Span{6, 7}}, {"strong", Span{1, 3}, Span{4, 6}}}
		if got := inlineMarks(visible(t, "***a****", textN(0))); !reflect.DeepEqual(got, want) {
			t.Errorf("Inlines = %v, want %v", got, want)
		}
	})

	// ケース 29: 数値の文字参照は描画（goldmark の Writer）と同じ規則で解く——10 進は基数 10（先頭の 0
	// で 8 進にしない）、16 進は 6 桁まで（7 桁は解かずに綴りのまま）、タブは解く、CR は LF（ブラウザが
	// そろえる）。NUL は U+FFFD（描画が置き換える）。
	t.Run("29 数値の文字参照とNUL", func(t *testing.T) {
		tb := visible(t, "x &#065; &#x0000041; &#09;y &#13;z \x00w", textN(0))
		if got, want := string(tb.Visible), "x A &#x0000041; \ty \nz �w"; got != want {
			t.Errorf("Visible = %q, want %q", got, want)
		}
		if tb.Source[2] != (Span{2, 8}) {
			t.Errorf("A の Source = %v, want [2, 8)（&#065; の 6 バイト）", tb.Source[2])
		}
	})

	// ケース 30: 続けて書いたインラインの数式の Source は重ならない（区切りの $ は 1 つずつ）。
	t.Run("30 続けて書いた数式", func(t *testing.T) {
		tb := visible(t, "$x$$y$", textN(0))
		want := []Span{{0, 3}, {3, 6}}
		if !reflect.DeepEqual(tb.Source, want) {
			t.Errorf("Source = %v, want %v", tb.Source, want)
		}
	})

	// ケース 31: $`…`$ は、バッククォートと、途中の改行・引用の記号も含めて 1 つの部品（BUG-144）。
	t.Run("31 バッククォートで囲んだ数式", func(t *testing.T) {
		tb := visible(t, "> a$`x +\n> y`$b", textN(0))
		want := []Span{{2, 3}, {3, 14}, {14, 15}}
		if !reflect.DeepEqual(tb.Source, want) || !hasAtom(tb, Span{Start: 1, Stop: 2}) {
			t.Errorf("Source = %v, want %v（部品 %v）", tb.Source, want, tb.Atoms)
		}
	})

	// ケース 32: 文の途中の $$…$$ と、行をまたぐ $…$ は、前後の区切りと、途中の改行・引用の記号も含めて 1 つの部品（BUG-145）。
	t.Run("32 $$ と行をまたぐ数式", func(t *testing.T) {
		tb := visible(t, "> a$$x$$, $y\n> +z$.", textN(0))
		want := []Span{{2, 3}, {3, 8}, {8, 9}, {9, 10}, {10, 18}, {18, 19}}
		if !reflect.DeepEqual(tb.Source, want) || !hasAtom(tb, Span{Start: 1, Stop: 2}) || !hasAtom(tb, Span{Start: 4, Stop: 5}) {
			t.Errorf("Source = %v, want %v（部品 %v）", tb.Source, want, tb.Atoms)
		}
	})
}

// TestVisibleTexts は、修飾できるすべてのブロックの見える文字を目印ごとに返すことを検証する
// （UT-220 のケース 20。根拠: FR-146, FR-147, BR-054 / IMP-123）。
func TestVisibleTexts(t *testing.T) {
	const src = "段落\n\n# 見出し\n\n| a | b |\n| --- | --- |\n| 1 |\n"
	got, err := New().VisibleTexts([]byte(src))
	if err != nil {
		t.Fatalf("VisibleTexts がエラーを返した: %v", err)
	}
	// 補われたセル（cell:0:1:1）の目印は無い。
	want := map[string]string{
		"text:0":     "段落",
		"text:1":     "見出し",
		"cell:0:0:0": "a",
		"cell:0:0:1": "b",
		"cell:0:1:0": "1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("VisibleTexts = %v, want %v", got, want)
	}
}

// TestVisible_Errors は異常な指定と入力で落ちないことを検証する
// （UT-220 のケース 21・22。根拠: FR-111 / IMP-022, IMP-123）。
func TestVisible_Errors(t *testing.T) {
	// ケース 21: 存在しない text: の番号はエラー。panic しない。
	t.Run("21 存在しない番号", func(t *testing.T) {
		for _, target := range []TextTarget{textN(1), textN(-1), {Cell: true, Table: 3, Row: 0, Col: 0}} {
			if _, err := New().Visible([]byte("段落"), target); err == nil {
				t.Errorf("Visible(%+v) がエラーを返さなかった", target)
			}
		}
	})

	// ケース 22: UT-213 の異常入力で panic しない。
	for _, tt := range robustInputs() {
		t.Run("22 "+tt.name, func(t *testing.T) {
			withinLimit(t, func() {
				_, _ = New().Visible([]byte(tt.in), textN(0))
				_, _ = New().VisibleTexts([]byte(tt.in))
			})
		})
	}
}

// robustInputs は UT-213 の異常入力（Locate・Visible・図のファイルの変換が共有する）。
func robustInputs() []struct{ name, in string } {
	return []struct{ name, in string }{
		{"空入力", ""},
		{"1000 段のネストしたリスト", nestedList(1000)},
		{"1000 段の入れ子引用", strings.Repeat("> ", 1000) + "x"},
		{"閉じていないリンク", strings.Repeat("[", 10000)},
		{"閉じていない HTML", strings.Repeat("<div>", 5000)},
		{"閉じていないコードフェンス", "```go\nx"},
		{"不正な UTF-8", "a\xffb\xfe\xfec"},
		{"1 MB の 1 行", strings.Repeat("a", 1<<20)},
		{"1000 列の表", wideTable(1000)},
		{"NUL バイトを含む", "a\x00b"},
	}
}

// withinLimit は f を別のゴルーチンで走らせ、renderLimit 以内に終わることを確かめる。
// パニックがここまで漏れれば、テストはその時点で失敗する。
func withinLimit(t *testing.T, f func()) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(renderLimit()):
		t.Fatalf("%s 以内に終わらなかった", renderLimit())
	}
}
