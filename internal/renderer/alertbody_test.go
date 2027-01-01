package renderer

import (
	"strings"
	"testing"
)

// TestRender_AlertWithoutBody は、画面に出る本文の無い `> [!NOTE]` を通常の引用のまま出すことを検証する
// （UT-204 のケース 42〜45。根拠: MD-040 / IMP-112 の判定規則 7。BUG-176）。
//
// **ケース 42・43 と、44・45 は対で書く**——前だけなら「種別の次の行がタグなら引用」とする実装が通る。GitHub で確かめた
// 形は、名前の後ろに「公開」（公開ファイル）と書いた。ほかは同じ決まりで読まれると見立てたもの。
func TestRender_AlertWithoutBody(t *testing.T) {
	quotes := []struct{ name, in, keep string }{
		// ケース 42: 種別の行のほかに何も無い
		{"42 空の行だけ（公開）", ">[!WARNING]\n>\n>", "<p>[!WARNING]</p>"},
		{"42 空白だけの行（公開）", "> [!NOTE]\n> \n", "<p>[!NOTE]</p>"},
		{"42 後ろに、引用でない段落", "> [!NOTE]\n\nbody", "<p>[!NOTE]</p>"},
		{"42 後ろに、空行をはさんだ別の引用", "> [!NOTE]\n\n> body", "<p>[!NOTE]</p>"},
		{"42 小文字と、行の終わりの空白", "> [!note]  \n>\n", "<p>[!note]</p>"},

		// ケース 43: 画面に出ないものしか無い
		{"43 消えるタグ meta（公開）", "> [!NOTE]\n> <meta charset=\"utf-8\" />", "[!NOTE]"},
		{"43 消えるタグ base（公開）", "> [!NOTE]\n> <base href=\"https://example.com/\" />", "<p>[!NOTE]</p>"},
		{"43 <br> と消えるタグ（公開）", "> [!NOTE]<br><meta charset=\"utf-8\" />", "[!NOTE]<br>"},
		{"43 中身の無い、消える要素", "> [!NOTE]\n> <font color=\"red\"></font>", "[!NOTE]"},
		{"43 空白だけの、消える要素", "> [!NOTE]\n> <font> </font>", "[!NOTE]"},
		{"43 文字参照で書いた空白", "> [!NOTE]\n> &#32;", "[!NOTE]"},
		{"43 中身の無い、ブロックの消える要素", "> [!NOTE]\n> <center>\n> </center>", "<p>[!NOTE]</p>"},
		{"43 次の行の注釈", "> [!NOTE]\n> <!-- TODO -->", "<p>[!NOTE]</p>"},
		{"43 空行の後ろの、2 行の注釈", "> [!NOTE]\n>\n> <!-- a\n> b -->\n> <!-- c -->", "<p>[!NOTE]</p>"},
		{"43 <br> と、次の行の注釈", "> [!NOTE]<br>\n> <!-- TODO -->", "[!NOTE]<br>"},
		{"43 \\ と、次の行の消える要素", "> [!NOTE]\\\n> <font></font>", "[!NOTE]<br>"},
		{"43 相手の無い閉じのタグ", "> [!NOTE]\n> </div>", "<p>[!NOTE]</p>"},
		{"43 リンクの定義", "> [!NOTE]\n>\n> [x]: https://example.com", "<p>[!NOTE]</p>"},
		{"43 脚注の定義", "text[^1]\n\n> [!NOTE]\n>\n> [^1]: note", "<p>[!NOTE]</p>"},
	}
	for _, tt := range quotes {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			if strings.Contains(got, "markdown-alert") || !strings.Contains(got, "<blockquote>") {
				t.Errorf("入力 %q が普通の引用でない\n出力: %s", tt.in, got)
			}
			if !strings.Contains(got, tt.keep) {
				t.Errorf("入力 %q の出力に %q が無い\n出力: %s", tt.in, tt.keep, got)
			}
		})
	}

	alerts := []struct{ name, in, body string }{
		// ケース 44: 文字の無い本文でも、画面に残るものがあれば Alert（過検出の検査）
		{"44 <br> が 2 つ（公開）", "> [!NOTE]<br><br>", "<br>"},
		{"44 <br> と \\ と、見えないもの", "> [!NOTE]<br>\\\n> <font></font>", "<br>"},
		{"44 GitHub の画面に残る section", "> [!NOTE]\n> <section></section>", "<section>"},
		{"44 GitHub の画面に残る tt", "> [!NOTE]\n> <tt></tt>", ""},
		{"44 <hr>（公開）", "> [!NOTE]\n> <hr />", "<hr"},
		{"44 空の見出し（公開）", "> [!NOTE]<h6></h6>", "<h6"},
		{"44 同じ行の、段落を終わらせる消えるタグ（公開）", "> [!NOTE]<main>", ""},
		{"44 次の行の <br>", "> [!NOTE]\n> <br>", "<br>"},
		{"44 画像の記法", "> [!NOTE]\n> ![](x.png)", "<img"},
		{"44 <img>", "> [!NOTE]\n> <img src=\"x.png\">", "<img"},
		{"44 <image>（img と読まれる）", "> [!NOTE]\n> <image src=\"x.png\">", "<img"},
		{"44 空の <div>", "> [!NOTE]\n> <div></div>", "<div></div>"},
		{"44 相手の無い </p>（空の段落になる）", "> [!NOTE]\n> </p>", "</p>"},
		{"44 空の項目", "> [!NOTE]\n>\n> -", "<li></li>"},
		{"44 空のコードブロック", "> [!NOTE]\n> ```\n> ```", "<pre"},
		{"44 改行しない空白", "> [!NOTE]\n> &nbsp;", "\u00a0"},
		{"44 文字にするタグ", "> [!NOTE]\n> <script>", "&lt;script"},

		// ケース 45: 見えないものに続く本文（過検出の検査）
		{"45 消えるタグと文字（公開）", "> [!NOTE]\n> <meta charset=\"utf-8\">body", "body"},
		{"45 消える要素の中の文字", "> [!NOTE]\n> <font color=\"red\">body</font>", "body"},
		{"45 ブロックの消える要素の中の文字", "> [!NOTE]\n> <center>body</center>", "body"},
		{"45 注釈の次の段落", "> [!NOTE]\n> <!-- TODO -->\n>\n> body", "<p>body</p>"},
		{"45 注釈と同じ行の文字", "> [!NOTE]\n> <!-- TODO --> body", "body"},
		{"45 <br> と注釈と、次の段落", "> [!NOTE]<br><!-- x -->\n>\n> body", "<p>body</p>"},
		{"45 リンクの定義と段落", "> [!NOTE]\n>\n> [x]: https://example.com\n>\n> body", "<p>body</p>"},
		{"45 数式だけ", "> [!NOTE]\n> $a$", "math"},
	}
	for _, tt := range alerts {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)
			if !strings.Contains(got, `<div class="markdown-alert markdown-alert-note">`) || strings.Contains(got, "[!NOTE]") {
				t.Errorf("入力 %q が Alert でない\n出力: %s", tt.in, got)
			}
			if !strings.Contains(got, tt.body) {
				t.Errorf("入力 %q の出力に %q が無い\n出力: %s", tt.in, tt.body, got)
			}
		})
	}
}
