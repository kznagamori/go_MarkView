package renderer

import (
	"strings"
	"testing"
)

// TestRender_AlertSpaceBeforeBlockTag は、種別の後ろに空白をはさんで、段落を終わらせるタグを書いた引用を Alert にすることを検証する
// （UT-204 のケース 62・63。根拠: MD-040 / IMP-112 の判定規則 3。BUG-227）。
//
// `> [!NOTE]<div>` は Alert にし、`> [!NOTE] <div>` は引用にしていた。GitHub はどちらも Alert にする（公開ファイルで確かめた。
// 2026-12-30）。**空白の後ろが `<br>` なら、GitHub でも引用である。** Alert になるケースと引用のままのケースは対で書く——前だけなら
// 「種別の後ろの空白を、いつも無いものとみなす」実装が通る。比べるのは、ブラウザと同じ決まりで組んだ木。
func TestRender_AlertSpaceBeforeBlockTag(t *testing.T) {
	tests := []struct{ name, in, want string }{
		// ケース 62: Alert
		{"62 div", "> [!NOTE] <div>a</div>", "Note{div{a} p{}}"},
		{"62 次の行からの本文", "> [!note] <div align=\"justify\">\n> a\n> </div>", "Note{div{a p{}}}"},
		{"62 空白 2 つ", "> [!NOTE]  <div>a</div>", "Note{div{a} p{}}"},
		{"62 タブ", "> [!NOTE]\t<div>a</div>", "Note{div{a} p{}}"},
		{"62 文字参照の空白（未確認）", "> [!NOTE]&#32;<div>a</div>", "Note{div{a} p{}}"},
		{"62 折りたたみ", "> [!NOTE] <details><summary>a</summary>b</details>", "Note{details{summary{a} b} p{}}"},
		{"62 見出し", "> [!NOTE] <h3>a</h3>", "Note{h3{a} p{}}"},
		{"62 段落", "> [!NOTE] <p>a", "Note{p{a}}"},
		{"62 消えるタグ（未確認）", "> [!NOTE] <article>a</article>", "Note{a p{}}"},
		{"62 空白と注釈（未確認）", "> [!NOTE] <!-- x --><div>a</div>", "Note{div{a} p{}}"},
		{"62 注釈と空白（未確認）", "> [!NOTE]<!-- x --> <div>a</div>", "Note{div{a} p{}}"},
		{"62 注釈を空白で囲む（未確認）", "> [!NOTE] <!-- x --> <!-- y --> <div>a</div>", "Note{div{a} p{}}"},
		{"62 リストの項目の、表のセルの中", "- <table><tr><td>\n\n  > [!NOTE] <div>a</div>\n\n  </td></tr></table>",
			"ul{li{table{tbody{tr{td{Note{div{a} p{}}}}}}}}"},

		// ケース 63: 引用のまま（過検出の検査）
		{"63 br", "> [!NOTE] <br><div>a</div>", "blockquote{p{[!NOTE] br{}} div{a} p{}}"},
		{"63 空白と注釈と br", "> [!NOTE] <!-- x --><br>a", "blockquote{p{[!NOTE] br{} a}}"},
		{"63 注釈と空白と br", "> [!NOTE]<!-- x --> <br>a", "blockquote{p{[!NOTE] br{} a}}"},
		{"63 段落を終わらせないタグ", "> [!NOTE] <kbd>a</kbd>", "blockquote{p{[!NOTE] kbd{a}}}"},
		{"63 太字", "> [!NOTE] **a**", "blockquote{p{[!NOTE] strong{a}}}"},
		{"63 文字とタグ", "> [!NOTE] a<div>b</div>", "blockquote{p{[!NOTE] a} div{b} p{}}"},
		{"63 注釈の後ろに文字とタグ", "> [!NOTE]<!-- x --> a<div>b</div>", "blockquote{p{[!NOTE] a} div{b} p{}}"},
		{"63 空白と注釈と次の行（未確認）", "> [!NOTE] <!-- x -->\n> a", "blockquote{p{[!NOTE] a}}"},
		{"63 注釈と空白と注釈と次の行（未確認）", "> [!NOTE]<!-- x --> <!-- y -->\n> a", "blockquote{p{[!NOTE] a}}"},
		{"63 空白と注釈だけの段落（未確認）", "> [!NOTE] <!-- x -->\n>\n> a", "blockquote{p{[!NOTE]} p{a}}"},
		{"63 文字参照の空白だけの段落（未確認）", "> [!NOTE]&#32;\n>\n> a", "blockquote{p{[!NOTE]} p{a}}"},
		{"63 改行しない空白（未確認）", "> [!NOTE]&nbsp;<div>a</div>", "blockquote{p{[!NOTE]} div{a} p{}}"},
		{"63 種別の前の空白（未確認）", "> &#32;[!NOTE]\n> a", "blockquote{p{[!NOTE] a}}"},
		{"63 知らない種別", "> [!FOO] <div>a</div>", "blockquote{p{[!FOO]} div{a} p{}}"},
		{"63 リストの項目の中", "- > [!NOTE] <div>a</div>", "ul{li{blockquote{p{[!NOTE]} div{a} p{}}}}"},
		{"63 消えるタグだけで、本文が無い", "> [!NOTE] <kbd></kbd>", "blockquote{p{[!NOTE] kbd{}}}"},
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

// TestRender_AlertSpaceBeforeBlockTagMarks は、空白をはさんだ Alert でも、種別の行の番号が 1 つで、後ろの段落の目印の番号が
// ずれないことを検証する（UT-204 のケース 64。根拠: FR-028, FR-146 / IMP-112, IMP-120, IMP-129。BUG-227）。
func TestRender_AlertSpaceBeforeBlockTagMarks(t *testing.T) {
	res, err := New().Render([]byte("> [!NOTE] <div>a</div>\n\nb\n"), Options{RefKey: testRefKey, TextRefs: true})
	if err != nil {
		t.Fatal(err)
	}
	got := res.HTML
	if !strings.Contains(got, `class="markdown-alert markdown-alert-note"`) {
		t.Errorf("Alert になっていない\n出力: %s", got)
	}
	if strings.Contains(got, "line-mark") || strings.Count(got, `data-line="`+testRefKey+`:1"`) != 1 {
		t.Errorf("種別の行の番号が 1 つでない\n出力: %s", got)
	}
	if want := `data-ref="` + testRefKey + `:text:1"`; !strings.Contains(got, want) {
		t.Errorf("後ろの段落の目印 %s が無い\n出力: %s", want, got)
	}
}
