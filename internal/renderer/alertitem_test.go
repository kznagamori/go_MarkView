package renderer

import (
	"strings"
	"testing"
)

// TestRender_AlertInItemCell は、リストの項目の中の、HTML の表のセルに書いた `> [!NOTE]` を Alert にすることを検証する
// （UT-204 のケース 54・55。根拠: MD-040 / IMP-112。BUG-224）。
//
// 4.302.0 まで、リストの項目の中の引用は、表のセルの中でも引用のまま出していた。GitHub は、すぐ外の要素が表のセルなら Alert にする
// （testdata/showcase.md の見本で確かめた。2026-12-30）。**Alert になるケースと引用のままのケースは対で書く**——前だけなら「リストの中も
// すべて Alert」とする実装が、後だけなら直す前の実装が通る。
func TestRender_AlertInItemCell(t *testing.T) {
	const (
		quote = "  > [!NOTE]\n  > body\n"
		open  = "  <table>\n  <tr>\n  <td>\n\n"
		end   = "\n  </td>\n  </tr>\n  </table>\n"
	)
	indent := func(s string) string {
		return "  " + strings.ReplaceAll(strings.TrimSuffix(s, "\n"), "\n", "\n  ") + "\n"
	}

	tests := []struct {
		name, in      string
		alerts, rests int // Alert の数と、[!NOTE] の文字が残った引用の数
	}{
		// ケース 54: 項目の中の、表のセル
		{"54 見本と同じ形", "- text\n\n" + open + quote + end, 1, 0},
		{"54 1 行に書いた表", "- text\n\n  <table><tr><td>\n\n" + quote + "\n  </td></tr></table>", 1, 0},
		{"54 th", "- text\n\n  <table>\n  <tr>\n  <th>\n\n" + quote + "\n  </th>\n  </tr>\n  </table>", 1, 0},
		{"54 表から始まる項目", "- <table>\n  <tr>\n  <td>\n\n" + quote + end, 1, 0},
		{"54 番号の項目", "1. text\n\n" + indent(open+quote+end), 1, 0},
		{"54 入れ子の項目", "- a\n  - text\n\n" + indent(open+quote+end), 1, 0},
		{"54 2 つ目の項目", "- a\n\n- text\n\n" + open + quote + end, 1, 0},
		{"54 1 つのセルに 2 つ", "- text\n\n" + open + quote + "\n  between\n\n" + quote + end, 2, 0},
		{"54 details の中のリスト", "<details>\n\n- text\n\n" + open + quote + end + "\n</details>", 1, 0},
		{"54 項目の中の div の中の表", "- text\n\n  <div>\n\n" + open + quote + end + "\n  </div>", 1, 0},
		{"54 文書の直下の Alert と一緒", "> [!NOTE]\n> body\n\n- text\n\n" + open + quote + end, 2, 0},

		// ケース 55: 表のセルの中でなければ、今までどおり引用のまま
		{"55 項目のすぐ中", "- text\n\n" + quote, 0, 1},
		{"55 生 HTML のある項目のすぐ中", "- <b>text</b>\n\n" + quote, 0, 1},
		{"55 閉じた表の後ろ", "- text\n\n" + open + "  cell\n" + end + "\n" + quote, 0, 1},
		{"55 同じ項目の、セルの中と外", "- text\n\n" + open + quote + end + "\n" + quote, 1, 1},
		{"55 項目の中の div", "- text\n\n  <div>\n\n" + quote + "\n  </div>", 0, 1},
		{"55 項目の中の dd（未確認）", "- text\n\n  <dl>\n  <dd>\n\n" + quote + "\n  </dd>\n  </dl>", 0, 1},
		{"55 セルの中の details", "- text\n\n" + open + "  <details>\n\n" + quote + "\n  </details>\n" + end, 0, 1},
		{"55 セルの中のリスト", "<table>\n<tr>\n<td>\n\n- text\n\n" + quote + "\n</td>\n</tr>\n</table>", 0, 1},
		{"55 引用の中の項目の、セルの中（未確認）", "> - text\n>\n>   <table><tr><td>\n>\n>   > [!NOTE]\n>   > body\n>\n>   </td></tr></table>", 0, 1},
		{"55 項目の中の引用の、セルの中（未確認）", "- > <table><tr><td>\n  >\n  > > [!NOTE]\n  > > body\n  >\n  > </td></tr></table>", 0, 1},
		{"55 脚注の中の項目の、セルの中（未確認）", "a[^1]\n\n[^1]: - text\n\n      <table><tr><td>\n\n      > [!NOTE]\n      > body\n\n      </td></tr></table>", 0, 1},
		{"55 種別だけ", "- text\n\n" + open + "  > [!NOTE]\n" + end, 0, 1},
		{"55 木にできないほど深い入れ子", strings.Repeat("<div>\n\n", 600) + "- text\n\n" + open + quote + end, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			if n := len(withClass(scanElements(t, got), "markdown-alert")); n != tt.alerts {
				t.Errorf("Alert が %d 個、want %d\n出力: %.900s", n, tt.alerts, got)
			}
			if n := strings.Count(got, "[!NOTE]"); n != tt.rests {
				t.Errorf("[!NOTE] の残った引用が %d 個、want %d\n出力: %.900s", n, tt.rests, got)
			}
		})
	}
}

// TestRender_AlertBoxInItem は、項目の中の Alert でも、箱の終わりが引用の終わりにそろうことを検証する（UT-204 のケース 56。
// 根拠: MD-040 / IMP-112 の判定規則 8。BUG-189・BUG-224）。比べるのは、ブラウザと同じ決まりで組んだ木である（TestRender_AlertBox と同じ）。
func TestRender_AlertBoxInItem(t *testing.T) {
	const open, end = "- <table>\n  <tr>\n  <td>\n\n", "\n  </td>\n  </tr>\n  </table>\n"
	tests := []struct{ name, in, want string }{
		{"56 閉じ忘れた div", open + "  > [!NOTE]\n  > <div>\n  >\n  > a\n\n  b\n" + end + "\nc",
			"ul{li{table{tbody{tr{td{Note{div{p{a}}} p{b}}}}}}} p{c}"},
		{"56 余分な </div>", open + "  > [!NOTE]\n  > a\n  >\n  > </div>\n  >\n  > b\n" + end + "\nc",
			"ul{li{table{tbody{tr{td{Note{p{a} p{b}}}}}}}} p{c}"},
		{"56 文書の直下の Alert の閉じ忘れと一緒", "> [!TIP]\n> <div>\n>\n> t\n\n" + open + "  > [!NOTE]\n  > a\n" + end + "\nc",
			"Tip{div{p{t}}} ul{li{table{tbody{tr{td{Note{p{a}}}}}}}} p{c}"},
		// 引用のままのものの中で開いたままの表は、後ろの Alert を引用に変えない（直す前と同じ）
		{"56 項目の引用の中で閉じない表と、後ろの Alert（未確認）", "- > [!NOTE]\n  > <table><tr><td>\n\n> [!TIP]\n> a",
			"ul{li{blockquote{p{[!NOTE]} table{tbody{tr{td{Tip{p{a}}}}}}}}}"},
		{"56 折りたたみの中の引用の中で閉じない表と、後ろの引用（未確認）", "<details>\n\n> [!NOTE]\n> <table><tr><td>\n\n> [!TIP]\n> a",
			"details{summary{Details} blockquote{p{[!NOTE]} table{tbody{tr{td{blockquote{p{[!TIP] a}}}}}}}}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := mustRender(t, tt.in).HTML
			if got := outline(parseDOM(t, res)); got != tt.want {
				t.Errorf("木 = %s\nwant %s\n出力: %s", got, tt.want, res)
			}
		})
	}
	// 開きと閉じがそろっていれば、作り直さない（書いていない tbody が付かない）
	if got := render(t, open+"  > [!NOTE]\n  > <div>a</div>\n"+end); !strings.Contains(got, "markdown-alert-note") || strings.Contains(got, "tbody") {
		t.Errorf("そろっている文書を作り直した、または Alert になっていない: %s", got)
	}
}

// TestRender_AlertItemLines は、項目の中の Alert の行番号の目印が、`> [!NOTE]` の行と本文の行に付くことを検証する（UT-204 のケース 57。
// 根拠: MD-040, FR-028 / IMP-112, IMP-129。BUG-224）。
func TestRender_AlertItemLines(t *testing.T) {
	const in = "- text\n\n  <table>\n  <tr>\n  <td>\n\n  > [!NOTE]\n  > body\n\n  </td>\n  </tr>\n  </table>\n"
	res, err := New().Render([]byte(in), Options{RefKey: testRefKey})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<div class="markdown-alert markdown-alert-note" data-line="` + testRefKey + `:7">`,
		`<p data-line="` + testRefKey + `:8">body</p>`,
	} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("%s が無い\n出力: %s", want, res.HTML)
		}
	}
}
