package renderer

import (
	"strings"
	"testing"
)

// TestRender_AlertInHTML は、HTML の要素の中に空行をはさんで書いた `> [!NOTE]` を、すぐ外の要素で見分けることを検証する
// （UT-204 のケース 31〜40。根拠: MD-040 / IMP-112。BUG-175）。
//
// v1.0.0 から、HTML の要素の中の引用も Alert にしていた（構文木では、`<details>` の中の引用も文書の直下にある）。GitHub は、すぐ外が
// `details`・`div`・`li`・`blockquote`・見出しなら引用のまま出し、表のセルや `dd` の中なら Alert にする。**引用になるケースと Alert の
// ままのケースは対で書く**——前だけなら「HTML の中はすべて引用」とする実装が、後だけなら直す前の実装が通る。
func TestRender_AlertInHTML(t *testing.T) {
	const quote = "> [!NOTE]\n> body\n"
	deep := func(open string, n int) string { return strings.Repeat(open+"\n\n", n) }

	tests := []struct {
		name, in      string
		alerts, rests int // Alert の数と、[!NOTE] の文字が残った引用の数
	}{
		// ケース 31: すぐ外の要素で、引用のままになる
		{"31 details", "<details>\n<summary>s</summary>\n\n" + quote + "\n</details>", 0, 1},
		{"31 開いた details", "<details open>\n\n" + quote + "\n</details>", 0, 1},
		{"31 div", "<div align=\"center\">\n\n" + quote + "\n</div>", 0, 1},
		{"31 大文字の DIV", "<DIV>\n\n" + quote + "\n</DIV>", 0, 1},
		{"31 li", "<ul>\n<li>\n\n" + quote + "\n</li>\n</ul>", 0, 1},
		{"31 blockquote", "<blockquote>\n\n" + quote + "\n</blockquote>", 0, 1},
		{"31 h1", "<h1>\n\n" + quote + "\n</h1>", 0, 1},
		{"31 h6", "<h6>\n\n" + quote + "\n</h6>", 0, 1},
		{"31 前に段落がある", "<details>\n\ntext\n\n" + quote + "\ntext\n\n</details>", 0, 1},

		// ケース 32: すぐ外の要素が、Alert を妨げない
		{"32 td", "<table>\n<tr>\n<td>\n\n" + quote + "\n</td>\n</tr>\n</table>", 1, 0},
		{"32 th", "<table>\n<tr>\n<th>\n\n" + quote + "\n</th>\n</tr>\n</table>", 1, 0},
		{"32 dd", "<dl>\n<dd>\n\n" + quote + "\n</dd>\n</dl>", 1, 0},
		{"32 dt", "<dl>\n<dt>\n\n" + quote + "\n</dt>\n</dl>", 1, 0},
		{"32 dl", "<dl>\n\n" + quote + "\n</dl>", 1, 0},
		{"32 section", "<section>\n\n" + quote + "\n</section>", 1, 0},
		{"32 閉じていない span", "<span id=\"x\" />\n\n" + quote, 1, 0},
		{"32 閉じていない em", "<em>\n\n" + quote, 1, 0},
		{"32 サニタイズで消える要素", "<main>\n\n" + quote + "\n</main>", 1, 0},

		// ケース 33: 見るのはすぐ外の要素だけで、離れた祖先は見ない
		{"33 details の中の表のセル", "<details>\n<table>\n<tr>\n<td>\n\n" + quote + "\n</td>\n</tr>\n</table>\n</details>", 1, 0},
		{"33 div の中の表のセル", "<div>\n<table>\n<tr>\n<td>\n\n" + quote + "\n</td>\n</tr>\n</table>\n</div>", 1, 0},
		{"33 表のセルの中の details", "<table>\n<tr>\n<td>\n<details>\n\n" + quote + "\n</details>\n</td>\n</tr>\n</table>", 0, 1},

		// ケース 39: サニタイズで消える要素は、無いものとして外側を見る（GitHub はサニタイズしてから見分ける）
		{"39 details の中の、消える要素", "<details>\n<parameter name=\"summary\"><strong>s</strong></summary>\n\n" + quote + "\n</details>", 0, 1},
		{"39 div の中の center", "<div>\n<center>\n\n" + quote + "\n</center>\n</div>", 0, 1},
		{"39 div の中の section（GitHub の画面に残る。未確認）", "<div>\n<section>\n\n" + quote + "\n</section>\n</div>", 1, 0},
		{"39 一番外側の center", "<center>\n\n" + quote + "\n</center>", 1, 0},

		// ケース 40: 閉じ忘れた a は、次のリンクの前で閉じる（引用の中のリンクでも）
		{"40 閉じ忘れた a と、後ろの Markdown のリンク", "<details>\n\n<a href=\"x\">\n\n[link](y)\n\n" + quote + "\n</details>", 0, 1},
		{"40 閉じ忘れた a と、後ろの裸の URL", "<details>\n\n<a href=\"x\">\n\nhttps://example.com\n\n" + quote + "\n</details>", 0, 1},
		{"40 閉じ忘れた a と、引用の中のリンク", "<details>\n\n<a href=\"x\">\n\n> [!NOTE]\n> [link](y)\n\n</details>", 0, 1},

		// ケース 41: コードの中は引用のまま（公開ファイルは、同じ作者の 2 個だけ）。samp の中は Alert（3 個）
		{"41 details の中の pre と code", "<details><pre><code>\ntext\n\n" + quote + "\n</code></pre></details>", 0, 1},
		{"41 samp", "<samp>\n\n" + quote + "\n</samp>", 1, 0},
		{"41 tt", "<tt>\n\n" + quote + "\n</tt>", 1, 0},
		{"41 div の中の tt", "<div><tt>\n\n" + quote + "\n</tt></div>", 1, 0},

		// ケース 34: 閉じた後ろは、一番外側に戻る
		{"34 閉じた後ろ", "<details>\n\n" + quote + "\n</details>\n\n" + quote, 1, 1},
		{"34 空の div の後ろ", "<div></div>\n\n" + quote, 1, 0},
		{"34 閉じのタグだけ", "</div>\n\n" + quote, 1, 0},
		{"34 コードブロックの中のタグ", "```html\n<details>\n```\n\n" + quote, 1, 0},
		{"34 注釈の中のタグ", "<!--\n<details>\n-->\n\n" + quote, 1, 0},

		// ケース 35: 閉じ忘れた要素は、後ろへ続く（ブラウザと同じ決まりで木に組む）
		{"35 閉じ忘れた div", "<div>\n\n" + quote + "\ntext\n\n" + quote, 0, 2},
		{"35 段落の中で開いた div", "text<div align=\"center\">\n\n" + quote, 0, 1},
		{"35 閉じ忘れた p は続かない", "<p align=\"center\">\ntext\n\n" + quote, 1, 0},
		{"35 閉じ忘れた td の後ろの、表の外", "<table>\n<tr>\n<td>\ntext\n</table>\n\n" + quote, 1, 0},
		{"35 引用の中の閉じ忘れは、引用の外へ出ない", "> <div>\n\n" + quote, 1, 0},

		// ケース 36: Markdown の入れ子は、HTML の要素に関わらず引用のまま（ケース 8〜10 と同じ）
		{"36 リストの項目の中の表のセル（未確認）", "- text\n\n  <table><tr><td>\n\n  > [!NOTE]\n  > body\n\n  </td></tr></table>", 0, 1},
		{"36 Alert の中の表のセル", "> [!TIP]\n> <table><tr><td>\n>\n> > [!NOTE]\n> > body\n>\n> </td></tr></table>", 1, 1},

		// ケース 37: 脚注の中身は文書の終わりに出るので、途中の要素を閉じない
		{"37 脚注の中の閉じのタグ", "<details>\n\ntext[^1]\n\n[^1]: note</details>\n\n" + quote, 0, 1},

		// ケース 38: 木にできないほど深い入れ子では、直す前と同じく Alert にする（落ちない）
		{"38 深すぎる入れ子", deep("<div>", 600) + quote, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)

			if n := len(withClass(scanElements(t, got), "markdown-alert")); n != tt.alerts {
				t.Errorf("Alert が %d 個、want %d\n出力: %.600s", n, tt.alerts, got)
			}
			if n := strings.Count(got, "[!NOTE]"); n != tt.rests {
				t.Errorf("[!NOTE] の残った引用が %d 個、want %d\n出力: %.600s", n, tt.rests, got)
			}
		})
	}
}
