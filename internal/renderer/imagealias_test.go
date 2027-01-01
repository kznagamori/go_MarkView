package renderer

import (
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/localurl"
)

// 本ファイルは、生 HTML の <image src="…"> を <img> と読むこと（4.211.0。BUG-150）を検証する。
//
// HTML の決まりで、<image> の開始タグは <img> と読まれる（ブラウザも GitHub も画像を出す）。一方、説明の文に
// `docker run <image>` と書かれた <image> は、src を持たない。SVG の <image> も、場所を href に書く。

// TestRender_ImageAlias は、src のある <image> だけを <img> と読むことを検証する（UT-209 のケース 108・109。
// 根拠: MD-072 / IMP-116。BUG-150）。
//
// **108 と 109 は両方向である。** 108 だけなら、<image> をいつも <img> に替える実装が通り、説明の文の <image> の所に
// 空の画像が出る。109 だけなら、v1.0.0 からの「落とす」実装が通る。
func TestRender_ImageAlias(t *testing.T) {
	kept := []struct {
		name, in, src string
		attrs         map[string]string
		parent        string
	}{
		{"段落の中", `文 <image src="https://example.com/a.png" alt="説明" width="30"> 文`, "https://example.com/a.png",
			map[string]string{"alt": "説明", "width": "30"}, "p"},
		{"大文字と自己終了", `文 <IMAGE SRC="https://example.com/a.png" ALIGN="RIGHT" /> 文`, "https://example.com/a.png",
			map[string]string{"align": "RIGHT"}, "p"},
		{"1 行だけ", `<image src="https://example.com/a.png" width="50%">`, "https://example.com/a.png",
			map[string]string{"width": "50%"}, "p"}, // 一番外側の画像なので、p で包む（ケース 97）
		{"HTML のブロックの中", "<div>\n<image src=\"https://example.com/a.png\" height=\"9\">\n</div>", "https://example.com/a.png",
			map[string]string{"height": "9"}, "div"},
		{"リンクの中", `[<image src="https://example.com/a.png">](https://example.com/)`, "https://example.com/a.png", nil, "p>a"},
		{"picture の中", `<picture><source srcset="https://example.com/d.png"><image src="https://example.com/a.png"></picture>`,
			"https://example.com/a.png", nil, "p>picture"},
		{"閉じのタグ", `文 <image src="https://example.com/a.png">後</image> 文`, "https://example.com/a.png", nil, "p"},
	}
	for _, tt := range kept {
		t.Run("108 "+tt.name, func(t *testing.T) {
			out := render(t, tt.in+"\n")
			els := byTag(scanElements(t, out), "img")
			if len(els) != 1 {
				t.Fatalf("img が %d 個, want 1\n出力: %s", len(els), out)
			}
			if got, _ := els[0].Attr("src"); got != tt.src {
				t.Errorf("src = %q, want %q", got, tt.src)
			}
			for k, want := range tt.attrs {
				if got, _ := els[0].Attr(k); got != want {
					t.Errorf("%s = %q, want %q", k, got, want)
				}
			}
			if got := imageParents(t, out); got[0] != tt.parent {
				t.Errorf("img の親 = %q, want %q\n出力: %s", got[0], tt.parent, out)
			}
			if strings.Contains(strings.ToLower(out), "image") {
				t.Errorf("image のタグの文字が残っている\n出力: %s", out)
			}
		})
	}

	t.Run("108 イベントの属性は落ちる", func(t *testing.T) {
		out := render(t, `文 <image src="https://example.com/a.png" onerror="alert(1)" style="position:fixed"> 文`)
		if len(byTag(scanElements(t, out), "img")) != 1 || strings.Contains(out, "alert") || strings.Contains(out, "position") {
			t.Errorf("img が 1 個で、onerror と style が無いこと\n出力: %s", out)
		}
	})

	dropped := []struct{ name, in, text string }{
		{"属性が無い", "docker run <image> bash", "docker run  bash"},
		{"属性の値が無い", "books/<image path.png> です", "books/ です"},
		{"src の無い alt", `前 <image alt="説明"> 後`, "前  後"},
		{"SVG の image", `前 <svg width="9"><image href="https://example.com/a.png" width="9"/></svg> 後`, "前  後"},
		{"名前が違う", `前 <imagex src="https://example.com/a.png"> <image-name src="https://example.com/a.png"> 後`, "前   後"},
		{"危ない場所", `前 <image src="javascript:alert(1)"> 後`, "前  後"},
		{"閉じのタグだけ", "前 </image> 後", "前  後"},
	}
	for _, tt := range dropped {
		t.Run("109 "+tt.name, func(t *testing.T) {
			out := render(t, tt.in+"\n")
			if n := len(byTag(scanElements(t, out), "img")); n != 0 {
				t.Errorf("img が %d 個, want 0\n出力: %s", n, out)
			}
			if !strings.Contains(out, ">"+tt.text+"</p>") {
				t.Errorf("段落の文字が %q でない\n出力: %s", tt.text, out)
			}
		})
	}

	t.Run("109 コードの中", func(t *testing.T) {
		out := render(t, "`<image src=\"a.png\">`\n")
		if len(byTag(scanElements(t, out), "img")) != 0 || !strings.Contains(out, `&lt;image src=`) {
			t.Errorf("コードの中は文字のまま\n出力: %s", out)
		}
	})
}

// TestRender_ImageAliasLocal は、<image> の相対パスも <img> と同じ規則で書き換えることを検証する（UT-210 のケース 32。
// 根拠: MD-072 / IMP-116, IMP-118。BUG-150）。
func TestRender_ImageAliasLocal(t *testing.T) {
	const baseDir = "/docs"
	for _, tt := range []struct{ in, want string }{
		{`文 <image src="a.png"> 文`, "/docs/a.png"},
		{`<image src="./img/a b.png">`, "/docs/img/a b.png"},
	} {
		t.Run("32 "+tt.in, func(t *testing.T) {
			html := renderBase(t, tt.in+"\n", baseDir)
			src, _ := onlyImg(t, html).Attr("src")
			if !strings.HasPrefix(src, localurl.Prefix) {
				t.Fatalf("src = %q, %q で始まらない\n出力: %s", src, localurl.Prefix, html)
			}
			if got := localPathOf(t, src); got != tt.want {
				t.Errorf("src が指すパス = %q, want %q\n出力: %s", got, tt.want, html)
			}
		})
	}
}

// TestVisible_ImageAlias は、画像になる <image> だけを 1 文字と数えることを検証する（UT-220 のケース 33。根拠: FR-146 /
// IMP-123。BUG-150）。画面の数え方（visible.js）は DOM の img を数えるので、画像にならない <image> を 1 文字と数えると、
// その段落で選んだ文字の修飾がすべて断られる。
func TestVisible_ImageAlias(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{`x <image src="a.png"> y`, "x " + string(objectChar) + " y"},
		{`x <IMAGE SRC="a.png"/> y`, "x " + string(objectChar) + " y"},
		{"run <image> y", "run  y"},
		{`x <image alt="a"> y`, "x  y"},
		{`x <svg><image href="a.png"/></svg> y`, "x  y"},
		{"x </image> y", "x  y"},
	} {
		t.Run("33 "+tt.in, func(t *testing.T) {
			if got := string(visible(t, tt.in, textN(0)).Visible); got != tt.want {
				t.Errorf("Visible = %q, want %q", got, tt.want)
			}
		})
	}
}
