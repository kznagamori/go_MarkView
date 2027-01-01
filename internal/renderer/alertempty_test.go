package renderer

import (
	"strings"
	"testing"
)

// TestRender_AlertNoEmptyParagraph は、種別の行のすぐ後ろから本文の要素が始まる Alert に、中身の無い段落が残らないことを検証する
// （UT-204 のケース 58〜60。根拠: MD-040 / IMP-112 の判定規則 5。BUG-226）。
//
// `> [!NOTE]<div>` を `<p><div>…` と書いていた（4.221.0 から。次の行の `<hgroup>` は rc.7 でも）。`<div>` は開いたばかりの `<p>` を閉じるので、箱の頭に空の段落が残る。GitHub は
// 種別の段落ごと外すので残らない（公開ファイルの Alert 529 個で確かめた。後ろの `</p>` が作る空の段落は、GitHub にもある）。
// **比べるのは、ブラウザと同じ決まりで組んだ木である**——出力の文字列には、空の段落が見えない。
func TestRender_AlertNoEmptyParagraph(t *testing.T) {
	tests := []struct{ name, in, want string }{
		// ケース 58: 段落を終わらせるタグから始まる本文
		{"58 div", "> [!NOTE]<div>a</div>", "Note{div{a} p{}}"},
		{"58 間に br", "> [!NOTE]<br><div>a</div>", "Note{div{a} p{}}"},
		{"58 間に注釈", "> [!NOTE]<!-- x --><div>a</div>", "Note{div{a} p{}}"},
		{"58 間に br と注釈（未確認）", "> [!NOTE]<br><!-- x --><div>a</div>", "Note{div{a} p{}}"},
		{"58 見出し", "> [!NOTE]<h4>a</h4>", "Note{h4{a} p{}}"},
		{"58 中の段落", "> [!NOTE]<p>a</p>", "Note{p{a} p{}}"},
		{"58 水平線の後ろに文字", "> [!NOTE]<hr>a", "Note{hr{} a p{}}"},
		{"58 表", "> [!NOTE]<br><table><tr><td>a</td></tr></table>", "Note{table{tbody{tr{td{a}}}} p{}}"},
		{"58 サニタイズで消えるタグ", "> [!NOTE]<article>a</article>", "Note{a p{}}"},
		{"58 次の行の、段落に割り込まないタグ", "> [!NOTE]\n> <hgroup><h4>a</h4></hgroup>", "Note{h4{a} p{}}"},
		{"58 閉じ忘れた div", "> [!NOTE]<div>\n>\n> a\n\nb", "Note{div{p{} p{a}}} p{b}"},
		{"58 リストの項目の、表のセルの中", "- <table><tr><td>\n\n  > [!NOTE]<div>a</div>\n\n  </td></tr></table>",
			"ul{li{table{tbody{tr{td{Note{div{a} p{}}}}}}}}"},

		// ケース 59: 種別の段落に、画面に残るものが無い（未確認。GitHub は、サニタイズの後に見分ける）
		{"59 注釈だけ", "> [!NOTE]<br><!-- x -->\n>\n> a", "Note{p{a}}"},
		{"59 消えるタグだけ", "> [!NOTE]<br><meta>\n>\n> a", "Note{p{a}}"},

		// ケース 60: 画面に残るものが前にあれば、段落のまま（過検出の検査）
		{"60 文字", "> [!NOTE]<br>a<div>b</div>", "Note{p{a} div{b} p{}}"},
		{"60 2 つ目の br", "> [!NOTE]<br><br><div>b</div>", "Note{p{br{}} div{b} p{}}"},
		{"60 空の要素（未確認）", "> [!NOTE]<br><span></span><div>b</div>", "Note{p{span{}} div{b} p{}}"},
		{"60 段落を終わらせないタグ", "> [!NOTE]<br><kbd>a</kbd>", "Note{p{kbd{a}}}"},
		{"60 2 つ目の段落の div", "> [!NOTE]\n> a\n>\n> b<div>c</div>", "Note{p{a} p{b} div{c} p{}}"},
		{"60 普通の引用", "> <kbd>a</kbd><div>b</div>", "blockquote{p{kbd{a}} div{b} p{}}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := mustRender(t, tt.in).HTML
			if got := outline(parseDOM(t, res)); got != tt.want {
				t.Errorf("木 = %s\nwant %s\n出力: %s", got, tt.want, res)
			}
		})
	}
}

// TestRender_AlertNoEmptyParagraphMarks は、段落の開きのタグを書かなくても、行番号の目印が消えず、後ろの段落の書き換えの目印の番号が
// ずれないことを検証する（UT-204 のケース 61。根拠: FR-028, FR-146 / IMP-112, IMP-120, IMP-129。BUG-226）。
func TestRender_AlertNoEmptyParagraphMarks(t *testing.T) {
	renderMarks := func(in string) string {
		t.Helper()
		res, err := New().Render([]byte(in), Options{RefKey: testRefKey, TextRefs: true})
		if err != nil {
			t.Fatal(err)
		}
		return res.HTML
	}

	// 次の行から始まるものは、その行に番号を出す（生 HTML のブロックと同じ、中身の無い目印）
	got := renderMarks("> [!NOTE]\n> <hgroup>a</hgroup>\n\nb\n")
	mark := `<span class="line-mark" data-line="` + testRefKey + `:2"></span>`
	if strings.Count(got, mark) != 1 || strings.Count(got, `data-line="`+testRefKey+`:2"`) != 1 {
		t.Errorf("2 行目の目印 %s が 1 つでない\n出力: %s", mark, got)
	}
	// 種別と同じ行から始まるものには付けない（同じ番号が 2 つ出る）
	got = renderMarks("> [!NOTE]<div>a</div>\n\nb\n")
	if strings.Contains(got, "line-mark") || strings.Count(got, `data-line="`+testRefKey+`:1"`) != 1 {
		t.Errorf("種別の行の番号が 1 つでない\n出力: %s", got)
	}
	// 種別の段落ごと外したら、その次の段落には、いつもどおり番号を付ける
	got = renderMarks("> [!NOTE]<br><!-- x -->\n>\n> a\n")
	if want := `<p data-line="` + testRefKey + `:3" `; !strings.Contains(got, want) {
		t.Errorf("次の段落の目印 %s が無い\n出力: %s", want, got)
	}
	// 書き換えの目印は、段落を 1 つと数えたまま（Locate と同じ数え方）
	got = renderMarks("> [!NOTE]<div>a</div>\n\nb\n")
	if want := `data-ref="` + testRefKey + `:text:1"`; !strings.Contains(got, want) {
		t.Errorf("後ろの段落の目印 %s が無い\n出力: %s", want, got)
	}
}
