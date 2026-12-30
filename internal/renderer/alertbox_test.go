package renderer

import (
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// TestRender_AlertBox は、Alert の中の生 HTML の開きと閉じがそろわなくても、箱の終わりが GitHub と同じになることを検証する
// （UT-204 のケース 46〜53。根拠: MD-040 / IMP-112。BUG-189）。
//
// v1.0.0 から、`> [!NOTE]` の中で `<div>` を閉じ忘れると、後ろの本文がすべて箱の中に入っていた（箱も `<div>` なので、ブラウザは箱の
// 閉じのタグを、閉じ忘れたほうに当てる）。**比べるのは、ブラウザと同じ決まりで組んだ木である**——出力の文字列に閉じのタグがあるかを
// 見ても、どちらを閉じたかは分からない。
func TestRender_AlertBox(t *testing.T) {
	tests := []struct{ name, in, want string }{
		// ケース 46: 閉じ忘れた div は、箱の終わりで閉じる
		{"46 閉じ忘れた div（公開）", "> [!TIP]\n> <div align=\"justify\">\n>\n> a\n\n## b\n\nc",
			"Tip{div{p{a}}} h2{b} p{c}"},
		{"46 種別と同じ行（公開）", "> [!NOTE]<div>\n\n## b", "Note{p{} div{p{}}} h2{b}"},
		{"46 2 つ重ねて閉じ忘れる", "> [!NOTE]\n> <div><div>\n>\n> a\n\nb", "Note{div{div{p{a}}}} p{b}"},
		{"46 2 つの Alert で閉じ忘れる", "> [!NOTE]\n> <div>\n>\n> a\n\nb\n\n> [!TIP]\n> <div>\n>\n> c\n\nd",
			"Note{div{p{a}}} p{b} Tip{div{p{c}}} p{d}"},

		// ケース 47: 1 つの表を 3 つの引用に分けて書いたもの。2 つ目は表のセルの中に入り、GitHub は通常の引用にする
		{"47 分けて書いた表（公開）", "> [!NOTE]\n> <table>\n> <tr>\n> <td>\n\n> [!TIP]\n> a\n\n> </td>\n> </tr>\n> </table>\n\n## b",
			"Note{table{tbody{tr{td{blockquote{p{[!TIP] a}} blockquote{}}}}}} h2{b}"},

		// ケース 48: 余分な閉じのタグ
		{"48 余分な </div>（公開）", "> [!NOTE]\n> a\n>\n> </div>\n>\n> b\n\nc", "Note{p{a} p{b}} p{c}"},
		{"48 余分な </blockquote>（未確認）", "> [!NOTE]\n> a\n>\n> </blockquote>\n>\n> b\n\nc", "Note{p{a}} p{b} p{c}"},

		// ケース 49: 今までどおりのもの
		{"49 閉じた div", "> [!NOTE]\n> <div>\n>\n> a\n>\n> </div>\n>\n> b\n\nc", "Note{div{p{a}} p{b}} p{c}"},
		{"49 閉じ忘れた details", "> [!NOTE]\n> <details>\n>\n> a\n\nb", "Note{details{summary{Details} p{a}}} p{b}"},
		{"49 閉じ忘れた b は、後ろへ続く", "> [!NOTE]\n> <b>a\n\nb", "Note{p{b{a}} b{}} b{p{b}}"},
		{"49 通常の引用の中の閉じ忘れ", "> <div>\n>\n> a\n\nb", "blockquote{div{p{a}}} p{b}"},
		{"49 どこでも閉じない表（未確認）", "> [!NOTE]\n> <table><tr><td>\n>\n> a\n\nb", "Note{table{tbody{tr{td{p{a} p{b}}}}}}"},
		{"49 Alert の外の閉じ忘れ", "> [!NOTE]\n> a\n\n<div>\n\nb", "Note{p{a}} div{p{b}}"},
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

// ケース 50: 箱を直した文書でも、後ろの処理（見出しの番号・画像の段落・絵文字・数式・行番号の目印・脚注）が、直さない文書と同じに働く。
func TestRender_AlertBoxPipeline(t *testing.T) {
	const box, tail = "> [!NOTE]\n> <div>\n>\n> :tada: $x$\n", "\n## b\n\n<img src=\"https://example.com/a.png\">\n\n:+1: $y$[^1]\n\n```go\nx := \"1\"\n```\n\n<td>https://example.com/ :tada: $z$</td>\n\n[^1]: n\n"
	res, err := New().Render([]byte(box+tail), Options{RefKey: testRefKey})
	if err != nil {
		t.Fatal(err)
	}
	fixed, err := New().Render([]byte(box+"> </div>\n"+tail), Options{RefKey: testRefKey})
	if err != nil {
		t.Fatal(err)
	}
	// 閉じのタグを書いた文書は、行が 1 つ多い。行番号のほかは同じ木になる
	got, want := outline(parseDOM(t, stripMarkers(t, res.HTML))), outline(parseDOM(t, stripMarkers(t, fixed.HTML)))
	if got != want {
		t.Errorf("木 = %s\nwant %s", got, want)
	}
	for _, part := range []string{"Note{div{p{🎉 span{x}}}} h2{b} p{img{}}", "👍"} {
		if !strings.Contains(got, part) {
			t.Errorf("%q が無い: %s", part, got)
		}
	}
	if !slices.Equal(res.Headings, fixed.Headings) || len(res.Headings) != 1 {
		t.Errorf("見出し = %v, want %v", res.Headings, fixed.Headings)
	}
	root := parseDOM(t, res.HTML)
	for _, tt := range []struct{ tag, line string }{{"div", testRefKey + ":1"}, {"h2", testRefKey + ":6"}} {
		if ns := domFind(root, func(n *html.Node) bool { v, _ := domAttr(n, "data-line"); return n.Data == tt.tag && v == tt.line }); len(ns) != 1 {
			t.Errorf("行番号の目印 %s が %s に無い\n出力: %s", tt.line, tt.tag, res.HTML)
		}
	}
	if again, _ := New().Render([]byte(box+tail), Options{RefKey: testRefKey}); again.HTML != res.HTML {
		t.Errorf("描くたびに HTML が違う\n1 回目: %s\n2 回目: %s", res.HTML, again.HTML)
	}
}

// ケース 51: 直す所が多くても、時間が 2 乗に伸びない。木にできないほど深い入れ子でも落ちない。
func TestRender_AlertBoxLarge(t *testing.T) {
	n := longCount(5000)
	start := time.Now()
	res := mustRender(t, strings.Repeat("> [!NOTE]\n> <div>\n>\n> a\n\nb\n\n", n)).HTML
	if d := time.Since(start); d > longLimit(10*time.Second) {
		t.Errorf("%d 個で %v かかった", n, d)
	}
	if got := strings.Count(outline(parseDOM(t, res)), "Note{div{p{a}}} p{b}"); got != n {
		t.Errorf("箱の外の段落が %d 個, want %d", got, n)
	}
	if deep := mustRender(t, strings.Repeat("<section>\n\n", 600)+"> [!NOTE]\n> <div>\n>\n> a\n").HTML; !strings.Contains(deep, `<div class="markdown-alert markdown-alert-note">`) {
		t.Errorf("深い入れ子の後ろの Alert が無い: %.300s", deep[max(0, len(deep)-300):])
	}
}

// ケース 52・53: 作り直さない文書の出力は変えない（作り直すと、書いていない `<tbody>` が付く）。数式の置き方も、同じ箱の終わりで決める。
func TestRender_AlertBoxElsewhere(t *testing.T) {
	const table = "<table><tr><td>a</td></tr></table>"
	if res := mustRender(t, "> [!NOTE]\n> "+table+"\n\nb").HTML; !strings.Contains(res, table) {
		t.Errorf("52 そろっている文書の HTML が変わった\n出力: %s", res)
	}
	// 余分な </div> は箱を終わらせないので、数式は折りたたみの中のまま（GitHub は独立した行に描かない。MD-060）
	res, err := New().Render([]byte("> [!NOTE]\n> <details>\n>\n> </div>\n>\n> $$x$$\n"), Options{RefKey: testRefKey}) // 印は、鍵があるときだけ付く
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, `data-display="default"`) {
		t.Errorf("53 箱の中の折りたたみの数式が、外のものとして置かれた\n出力: %s", res.HTML)
	}
}

// outline は、木を `名前{中身}` の 1 行にする。Alert の箱は見出しの文字を名前にし、空白だけの文字は出さない。
func outline(n *html.Node) string {
	if n.Type == html.DocumentNode {
		n = domFind(n, func(c *html.Node) bool { return c.DataAtom == atom.Body })[0]
	}
	var parts []string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		class, _ := domAttr(c, "class")
		switch {
		case c.Type == html.TextNode:
			if s := strings.Join(strings.Fields(c.Data), " "); s != "" {
				parts = append(parts, s)
			}
		case c.Type != html.ElementNode, class == "markdown-alert-title":
		case c.DataAtom == atom.Div && strings.HasPrefix(class, "markdown-alert "):
			parts = append(parts, strings.TrimSpace(domText(domByClass(c, "p", "markdown-alert-title")[0]))+"{"+outline(c)+"}")
		default:
			parts = append(parts, c.Data+"{"+outline(c)+"}")
		}
	}
	return strings.Join(parts, " ")
}
