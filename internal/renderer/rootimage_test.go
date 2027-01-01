package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは、一番外側に直に置いた生 HTML の画像を段落で包むこと（UT-209 のケース 97〜102。4.181.0。BUG-113）を検証する。
//
// **期待値は、出力を木にしたときの img の親の並びで書く。** 閉じ忘れのタグや入れ子で「一番外側」が決まるので、
// 文字列の形だけを見ると、開いたタグを数えるだけの実装の取り違えに気づけない。

// imageParents は、出力の img ごとに、本文の根から img までの要素の名前を > でつないで返す（根に直にあれば空）。
// 行番号の目印と、画像の器になる span は含めない（この変換では出ない）。
func imageParents(t *testing.T, out string) []string {
	t.Helper()

	body := domByTag(parseDOM(t, out), "body")
	if len(body) != 1 {
		t.Fatalf("body が %d 個, want 1", len(body))
	}
	var got []string
	for _, img := range domByTag(body[0], "img") {
		var names []string
		for p := img.Parent; p != body[0]; p = p.Parent {
			names = append([]string{p.Data}, names...)
		}
		got = append(got, strings.Join(names, ">"))
	}
	return got
}

// TestRender_RootImage は、一番外側に直に置いた img だけを 1 枚ずつ p で包むことを検証する
// （UT-209 のケース 97〜101。根拠: MD-071, MD-072, MD-002 / IMP-116。BUG-113）。
//
// **97〜99 と 100・101 は両方向である。** 97〜99 だけなら、どの画像も包む実装が通り、<div> や表の中の画像に余計な
// 余白が付く。100・101 だけなら、v1.0.0 からの「包まない」実装が通る。99 は、開いたタグを数えるだけの実装では通らない。
func TestRender_RootImage(t *testing.T) {
	const attached = "https://github.com/user-attachments/assets/a08d23e0-fea6-418d-ba21-69648f3ee95b"
	const a, b = `<img src="https://example.com/a.png" width="20">`, `<img src="https://example.com/b.png">`
	tests := []struct {
		name string
		in   string
		want []string
	}{
		// ケース 97: 画像だけの行。空行で分けたものも、続けて書いたものも、1 枚ずつ包む
		{"97 1 枚", "前\n\n" + a + "\n\n後\n", []string{"p"}},
		{"97 空行で分けた 2 枚", a + "\n\n" + b + "\n", []string{"p", "p"}},
		{"97 続けて書いた 2 枚", a + "\n" + b + "\n", []string{"p", "p"}},
		{"97 寄せを書いた画像", `<img src="a.png" align="right">` + "\n\n文\n", []string{"p"}},
		{"97 自己終了の形", `<img src="a.png" />` + "\n", []string{"p"}},

		// ケース 98: 画像の後ろに文字が続く・許さない要素の中・注釈の直後
		{"98 次の行に文字", a + "\n文字\n", []string{"p"}},
		{"98 center の中", "<center>\n" + a + "\n</center>\n", []string{"p"}},
		{"98 注釈の直後", "<!-- 注釈 -->\n" + a + "\n", []string{"p"}},

		// ケース 99: 閉じ忘れのタグの後ろ。閉じていない p は次の段落の始まりで閉じ、div と b は閉じない
		{"99 閉じていない p の後ろ", "<p align=\"center\">\n" + a + "\n\n文\n\n" + b + "\n", []string{"p", "p"}},
		{"99 閉じていない div の後ろ", "<div>\n\n文\n\n" + a + "\n", []string{"div"}},
		{"99 閉じていない b の後ろ", "<b>\n\n文\n\n" + a + "\n", []string{"b"}},
		{"99 余分な閉じのタグの後ろ", "</div>\n\n" + a + "\n", []string{"p"}},

		// ケース 100: ほかの要素の中は包まない
		{"100 div", "<div>\n" + a + "\n</div>\n", []string{"div"}},
		{"100 p", "<p align=\"center\">\n" + a + "\n" + b + "\n</p>\n", []string{"p", "p"}},
		{"100 引用", "> " + a + "\n", []string{"blockquote"}},
		{"100 リスト", "- 項目\n\n  " + a + "\n", []string{"ul>li"}},
		{"100 details", "<details>\n<summary>s</summary>\n\n" + a + "\n\n</details>\n", []string{"details"}},
		{"100 表", "<table><tr><td>\n\n" + a + "\n\n</td></tr></table>\n", []string{"table>tbody>tr>td"}},
		{"100 複数行のリンク", "<a href=\"https://example.com/\">\n" + a + "\n</a>\n", []string{"a"}},
		{"100 picture", "<picture>\n<source srcset=\"https://example.com/d.png\">\n" + a + "\n</picture>\n", []string{"picture"}},
		{"100 段落の中", "文 " + a + " 文\n", []string{"p"}},
		// 包む画像のある文書でも、中の画像は包まない（中の画像だけの文書では、どれも包む実装を見逃す）
		{"100 一番外側と div の両方", a + "\n\n<div>\n" + b + "\n</div>\n\n" + b + "\n", []string{"p", "div", "p"}},
		{"100 画像の記法", "![x](https://example.com/a.png)\n\n<div>生 HTML</div>\n", []string{"p"}},

		// ケース 101: GitHub に貼り付けて上げた画像だけは、GitHub と同じく包まない。場所の頭で見分ける
		{"101 GitHub に上げた画像", `<img src="` + attached + `" width="70%">` + "\n", []string{""}},
		{"101 並べた 2 枚の片方", `<img src="` + attached + `">` + "\n" + a + "\n", []string{"", "p"}},
		{"101 頭の違う場所", `<img src="https://github.com.example.com/user-attachments/assets/x">` + "\n", []string{"p"}},
		{"101 途中に含む場所", `<img src="https://example.com/?u=` + attached + `">` + "\n", []string{"p"}},
		{"101 前の置き場所", `<img src="https://user-images.githubusercontent.com/1/a.png">` + "\n", []string{"p"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := render(t, tt.in)
			got := imageParents(t, out)
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("img の親 = %q, want %q\n入力: %s\n出力: %s", got, tt.want, tt.in, out)
			}
		})
	}
}

// TestRender_RootImageKeepsRest は、包む p が 1 枚につき 1 つだけで、ほかの出力を変えないことを検証する
// （UT-209 のケース 102。根拠: MD-071 / IMP-116, IMP-129。BUG-113）。
func TestRender_RootImageKeepsRest(t *testing.T) {
	const key = "0123456789abcdef"
	in := "前\n\n<img src=\"https://example.com/a.png\" alt=\"甲&amp;乙\">\n文字 &lt;i&gt;\n\n後\n"
	res, err := New().Render([]byte(in), Options{RefKey: key})
	if err != nil {
		t.Fatal(err)
	}
	// 行番号の目印は p の外（前）に残り、文字は p の中へ入らない
	want := `<span class="line-mark" data-line="` + key + `:3"></span>` +
		`<p><img src="https://example.com/a.png" alt="甲&amp;乙"></p>` + "\n文字 &lt;i&gt;\n"
	if !strings.Contains(res.HTML, want) {
		t.Errorf("出力に %q が無い\n出力: %s", want, res.HTML)
	}

	// 木にしたとき、空の p が残らない（包む p の開きと閉じが対になっている）
	for _, p := range domByTag(parseDOM(t, res.HTML), "p") {
		if p.FirstChild == nil {
			t.Errorf("空の p がある\n出力: %s", res.HTML)
		}
	}
	if n := len(domFind(parseDOM(t, res.HTML), func(n *html.Node) bool { return n.Data == "p" })); n != 3 {
		t.Errorf("p が %d 個, want 3\n出力: %s", n, res.HTML)
	}
}
