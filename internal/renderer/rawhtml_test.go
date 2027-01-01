package renderer

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kznagamori/go_MarkView/internal/localurl"
)

// 本ファイルは、生 HTML の画像と寄せの指定を検証する（UT-209 のケース 37〜39・46・52、UT-210 のケース 12〜18。
// 4.105.0。BUG-033 / BUG-041）。

// renderBase は baseDir を渡して変換し、出力の HTML を返す。
func renderBase(t *testing.T, source, baseDir string) string {
	t.Helper()

	res, err := New().Render([]byte(source), Options{BaseDir: baseDir})
	if err != nil {
		t.Fatalf("Render(%q) がエラーを返した: %v", source, err)
	}
	return res.HTML
}

// onlyImg は出力の img がちょうど 1 つであることを確かめて返す。
func onlyImg(t *testing.T, html string) element {
	t.Helper()

	imgs := byTag(scanElements(t, html), "img")
	if len(imgs) != 1 {
		t.Fatalf("img が %d 個, want 1\n出力: %s", len(imgs), html)
	}
	return imgs[0]
}

// TestRender_Sanitize_Align は、生 HTML の align を値を限って通すことを検証する
// （UT-209 のケース 37〜39・46・52。根拠: MD-072, MD-024 / IMP-116, IMP-111。BUG-041。46・52 は 4.133.0）。
//
// **ケース 37 と 38・39 も両方向である。** 37 だけなら「align をどの値でも通す」実装が通り、値を絞らないと
// 寄せ以外の指定まで通る。38・39 だけなら v1.0.0〜v1.2.0-rc.2 の「th / td だけ」の実装が通り、README で
// よく書かれる <p align="center"> の中央寄せが効かない（GitHub は寄せる）。39 の表の桁揃えを欠くと、align の
// 許可を作り直したときに GFM の表の桁揃え（MD-024）が消えても気づかない。
func TestRender_Sanitize_Align(t *testing.T) {
	tests := []struct {
		name string
		in   string
		tag  string
		want string // 残るべき align の値。空なら align が落ちること（要素は残る）
	}{
		// ケース 37: left / center / right は、p・div・h1〜h6・img・table で値のまま残る。
		{"37 p の center", `<p align="center">x</p>`, "p", "center"},
		{"37 div の right", `<div align="right">x</div>`, "div", "right"},
		{"37 h1 の center", `<h1 align="center">x</h1>`, "h1", "center"},
		{"37 img の left", `<img src="a.png" align="left">`, "img", "left"},
		{"37 table の center", `<table align="center"><tr><td>x</td></tr></table>`, "table", "center"},

		// ケース 52: tr / thead / tbody / tfoot でも残る（`v1.2.0-rc.5` までは表のセルと table だけ。4.133.0）。
		{"52 tr の center", `<table><tbody><tr align="center"><td>x</td></tr></tbody></table>`, "tr", "center"},
		{"52 thead の center", `<table><thead align="center"><tr><th>x</th></tr></thead></table>`, "thead", "center"},
		{"52 tbody の center", `<table><tbody align="center"><tr><td>x</td></tr></tbody></table>`, "tbody", "center"},
		{"52 tfoot の center", `<table><tfoot align="center"><tr><td>x</td></tr></tfoot></table>`, "tfoot", "center"},

		// ケース 38: 一覧に無い値は落ちる（要素は残る）。前後に空白のある値も通さない（4.134.0）。
		// （4.212.0 で p の middle を外した。ブラウザは中央と読み、GitHub も残す。ケース 111。BUG-151）
		{"38 div の up", `<div align="up">x</div>`, "div", ""},                // 4.160.0 から div の justify は通す（ケース 67。BUG-085）
		{"38 img の justify", `<img src="a.png" align="justify">`, "img", ""}, // img の top は 4.160.0 から通す
		{"38 p の centre", `<p align="centre">x</p>`, "p", ""},
		{"38 p の空白の付いた center", `<p align=" center">x</p>`, "p", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := render(t, tt.in)
			els := byTag(scanElements(t, html), tt.tag)
			if len(els) != 1 {
				t.Fatalf("%s が %d 個, want 1（要素は残す）\n出力: %s", tt.tag, len(els), html)
			}

			got, ok := els[0].Attr("align")
			switch {
			case tt.want == "" && ok:
				t.Errorf("%s の align=%q が残っている（値は left / center / right だけ）\n出力: %s", tt.tag, got, html)
			case tt.want != "" && got != tt.want:
				t.Errorf("%s の align = %q（有無 %v）, want %q\n出力: %s", tt.tag, got, ok, tt.want, html)
			}
		})
	}

	// ケース 46: 値の大文字と小文字を区別しない（GitHub と同じ。`v1.2.0-rc.5` までは小文字だけを通した。
	// 4.133.0）。残ることだけを見る——値を小文字に直すかは仕様が決めていない。
	for _, tt := range []struct{ name, in, tag, want string }{
		{"46 p の CENTER", `<p align="CENTER">x</p>`, "p", "center"},
		{"46 td の Right", `<table><tr><td align="Right">x</td></tr></table>`, "td", "right"},
		{"46 img の LEFT", `<img src="a.png" align="LEFT">`, "img", "left"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			html := render(t, tt.in)
			els := byTag(scanElements(t, html), tt.tag)
			if len(els) != 1 {
				t.Fatalf("%s が %d 個, want 1\n出力: %s", tt.tag, len(els), html)
			}
			if got, ok := els[0].Attr("align"); !strings.EqualFold(got, tt.want) {
				t.Errorf("%s の align = %q（有無 %v）, want %q（大文字小文字は問わない）\n出力: %s", tt.tag, got, ok, tt.want, html)
			}
		})
	}

	// ケース 38 の「他の属性は残る」: img の src は落とさない（align だけを落とす）。
	t.Run("38 img の他の属性は残る", func(t *testing.T) {
		html := render(t, `<img src="a.png" alt="a" align="justify">`)
		img := onlyImg(t, html)
		if _, ok := img.Attr("src"); !ok {
			t.Errorf("img の src が落ちた（落とすのは align だけ）\n出力: %s", html)
		}
		if alt, _ := img.Attr("alt"); alt != "a" {
			t.Errorf("img の alt = %q, want %q\n出力: %s", alt, "a", html)
		}
	})

	// ケース 39: 文字を寄せない要素と、GitHub がタグごと落とす要素の align は落ちる。4.211.0 までは span と li も
	// ここで落ちることを見ていた（GitHub は残す。ケース 110。BUG-151）。
	for _, tt := range []struct{ name, in string }{
		{"39 hr の left", "<hr width=\"50%\" align=\"left\">"},
		{"39 br の center", `x<br align="center">y`},
		{"39 figure の center", `<figure align="center"><figcaption align="center">x</figcaption></figure>`},
		{"39 u の center", `<u align="center">x</u>`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if html := render(t, tt.in); strings.Contains(html, "align=") {
				t.Errorf("align が残っている\n出力: %s", html)
			}
		})
	}

	// ケース 39: GFM の表の桁揃え（:---: と ---:）の th / td は残る（v1.0.0 からの表の桁揃え。IMP-111）。
	t.Run("39 GFM の表の桁揃え", func(t *testing.T) {
		html := render(t, "| a | b |\n| :---: | ---: |\n| 1 | 2 |")
		els := byTag(scanElements(t, html), "th", "td")
		want := []string{"center", "right", "center", "right"}
		if len(els) != len(want) {
			t.Fatalf("th / td が %d 個, want %d\n出力: %s", len(els), len(want), html)
		}
		for i, e := range els {
			if got, _ := e.Attr("align"); got != want[i] {
				t.Errorf("%d 番目の %s の align = %q, want %q\n出力: %s", i, e.Tag, got, want[i], html)
			}
		}
	})
}

// TestRender_RawHTMLImage は、生 HTML の img の src を画像の記法と同じ規則で 1 回だけ書き換えることを検証する
// （UT-210 のケース 12〜18。根拠: FR-022, AR-042, MD-071, MD-072 / IMP-118, IMP-116, IMP-160。BUG-033）。
//
// **ケース 15 と 16 は対で意味を持つ。** 「/__local/ で始まる src は書き換えない」と見分ける実装は、16 を
// 通っても 15 で書き手の値を素通しし、「すべての src を書き換える」実装は 15 を通っても 16 で画像の記法の
// URL を二重に書き換える。**ケース 17 はサニタイズの後に書き換えることの制限を固定する**——bluemonday は
// 空白を含む URL と、スキームとして読める URL（C:/ は c: のスキーム）を落とすため、その src は走査の時点で
// 無い。画像の記法の書き換えをサニタイズの後へ移す実装は、17 の 4 つ目（画像の記法の C:/img/a.png）で落ちる。
// 期待値は人が書いたリテラルである（UT-031）。
func TestRender_RawHTMLImage(t *testing.T) {
	const baseDir = "/docs"

	// wantLocal は img の src が /__local/ で始まり、want を指すことを確かめる。
	wantLocal := func(t *testing.T, html string, img element, want string) {
		t.Helper()
		src, _ := img.Attr("src")
		if !strings.HasPrefix(src, localurl.Prefix) {
			t.Fatalf("src = %q, %q で始まらない（生 HTML の img を書き換えていない）\n出力: %s", src, localurl.Prefix, html)
		}
		if got := localPathOf(t, src); got != want {
			t.Errorf("src が指すパス = %q, want %q\n出力: %s", got, want, html)
		}
	}

	// ケース 12: 段落の中の img と、HTML ブロックの img。
	t.Run("12 段落の中の img", func(t *testing.T) {
		html := renderBase(t, `段落の <img src="a.png" alt="x"> です`, baseDir)
		img := onlyImg(t, html)
		wantLocal(t, html, img, "/docs/a.png")
		if alt, _ := img.Attr("alt"); alt != "x" {
			t.Errorf("alt = %q, want %q\n出力: %s", alt, "x", html)
		}
	})
	t.Run("12 HTML ブロックの img", func(t *testing.T) {
		html := renderBase(t, `<img src="./img/a.png">`, baseDir)
		wantLocal(t, html, onlyImg(t, html), "/docs/img/a.png")
	})

	// ケース 13: GitHub の README でよく使う形。書き換えるのは src の値だけ。
	t.Run("13 p align の中の img", func(t *testing.T) {
		html := renderBase(t, "<p align=\"center\">\n<img src=\"a.png\" width=\"200\">\n</p>", baseDir)
		img := onlyImg(t, html)
		wantLocal(t, html, img, "/docs/a.png")
		if w, _ := img.Attr("width"); w != "200" {
			t.Errorf("width = %q, want %q（書き換えるのは src だけ）\n出力: %s", w, "200", html)
		}
	})

	// ケース 14: リモートと data: の画像は書き換えない。
	for _, src := range []string{"https://example.com/a.png", "data:image/png;base64,iVBORw0KGgo="} {
		t.Run("14 書き換えない "+src[:5], func(t *testing.T) {
			html := renderBase(t, `<img src="`+src+`">`, baseDir)
			if got, _ := onlyImg(t, html).Attr("src"); got != src {
				t.Errorf("src = %q, want %q（そのまま）\n出力: %s", got, src, html)
			}
		})
	}

	// ケース 15: 書き手が内部の URL の形を書いても、絶対パス /__local/x.png として 1 回だけ書き換える
	// （画像の記法の ![](/__local/x.png) と同じ。Go が出した内部の URL として通さない）。
	t.Run("15 書き手が書いた /__local/", func(t *testing.T) {
		html := renderBase(t, `<img src="/__local/x.png">`, baseDir)
		const want = "/__local/%2F__local%2Fx.png"
		if got, _ := onlyImg(t, html).Attr("src"); got != want {
			t.Errorf("src = %q, want %q（書き手の値を素通ししない）\n出力: %s", got, want, html)
		}
	})

	// ケース 16: 生 HTML の img と画像の記法の画像に、同じ規則で同じ版が付く（二重に書き換えない）。
	t.Run("16 版も同じ規則で 1 回だけ", func(t *testing.T) {
		dir := t.TempDir()
		img := filepath.Join(dir, "a.png")
		if err := os.WriteFile(img, []byte("abc"), 0o644); err != nil {
			t.Fatal(err)
		}
		mtime := time.Unix(1, 0)
		if err := os.Chtimes(img, mtime, mtime); err != nil {
			t.Fatal(err)
		}

		html := renderBase(t, "<img src=\"a.png\">\n\n![](a.png)", dir)
		srcs := imgSrcs(t, html)
		if len(srcs) != 2 {
			t.Fatalf("img が %d 個, want 2\n出力: %s", len(srcs), html)
		}
		for i, src := range srcs {
			path, query, found := strings.Cut(src, "?")
			if !found || query != "v=3b9aca00-3" {
				t.Errorf("%d 番目の src = %q, 末尾が ?v=3b9aca00-3 でない\n出力: %s", i, src, html)
				continue
			}
			if got, want := localPathOf(t, path), filepath.ToSlash(img); got != want {
				t.Errorf("%d 番目の src が指すパス = %q, want %q\n出力: %s", i, got, want, html)
			}
		}
		if srcs[0] != srcs[1] {
			t.Errorf("生 HTML と画像の記法で src が違う: %q / %q", srcs[0], srcs[1])
		}
	})

	// ケース 17: BUG-033 の制限。ドライブ文字で始まる絶対パスは、サニタイズが src を落とすため書き換えられない
	// （img は alt だけで残る）。**空白を含む相対パスは、4.160.0 からサニタイズの前に空白を %20 へ置き換えるため
	// 書き換わる**（MD-072, IMP-116。BUG-087）。
	t.Run("17 src が落ちる C:/img/a.png", func(t *testing.T) {
		html := renderBase(t, `<img src="C:/img/a.png" alt="a">`, baseDir)
		img := onlyImg(t, html)
		if src, ok := img.Attr("src"); ok {
			t.Errorf("src = %q が残っている（BUG-033 の制限。直すときはこのケースを改める）\n出力: %s", src, html)
		}
		if alt, _ := img.Attr("alt"); alt != "a" {
			t.Errorf("alt = %q, want %q\n出力: %s", alt, "a", html)
		}
	})
	t.Run("17 空白を含む相対パスは書き換わる", func(t *testing.T) {
		html := renderBase(t, `<img src="my image.png" alt="b">`, baseDir)
		wantLocal(t, html, onlyImg(t, html), "/docs/my image.png")
	})
	t.Run("17 百分率エンコードした空白は書き換わる", func(t *testing.T) {
		html := renderBase(t, `<img src="my%20image.png">`, baseDir)
		wantLocal(t, html, onlyImg(t, html), "/docs/my image.png")
	})
	t.Run("17 画像の記法のドライブ文字は落ちない", func(t *testing.T) {
		html := renderBase(t, "![a](C:/img/a.png)", baseDir)
		src, _ := onlyImg(t, html).Attr("src")
		if !strings.HasPrefix(src, localurl.Prefix) {
			t.Fatalf("src = %q, %q で始まらない（画像の記法はサニタイズの前に書き換える）\n出力: %s", src, localurl.Prefix, html)
		}
		// 指す先は OS で違う。Windows ではドライブ文字の絶対パスのまま（仕様が値を定めるのは Windows だけ）。
		if runtime.GOOS == "windows" {
			if got := localPathOf(t, src); got != "C:/img/a.png" {
				t.Errorf("src が指すパス = %q, want %q", got, "C:/img/a.png")
			}
		}
	})

	// ケース 18: textarea / xmp で囲んだ画像の記法（4.108.0。4.160.0 で期待を改めた）。**4.160.0 から、2 つのタグは
	// tagfilter で文字になり（MD-072, IMP-111。BUG-084）、間の画像の記法は img 要素になる。** 書き換えは 1 回だけで、
	// 二重の書き換えを避ける手立て（印）を出力のどこにも残さない。**2 回の変換を比べる**のは、変換ごとに変わる値を
	// 手立ての形に頼らずに捕まえるため。
	// **HTML ブロックの続きの行の `<textarea/x>` の形も**（4.161.0。名前の後ろが `/` と文字。レビューの指摘 K29・K30）。
	// 4.160.0 では tagfilter が当たらず、間の画像の記法が書き換えた URL ごと文字のトークンになった。
	for _, tag := range []string{"textarea", "xmp", "textarea/x"} {
		t.Run("18 HTML ブロックの中 "+tag, func(t *testing.T) {
			source := "<div>\n<" + tag + ">\n\n![](a.png)\n\n</" + tag + ">\n</div>\n"
			html := renderBase(t, source, baseDir)
			wantLocal(t, html, onlyImg(t, html), "/docs/a.png")
			if again := renderBase(t, source, baseDir); again != html {
				t.Errorf("2 回の変換で出力が違う（変換ごとに変わる値が出力に出る）\n1 回目: %s\n2 回目: %s", html, again)
			}
		})
	}
	for _, tag := range []string{"textarea", "xmp"} {
		t.Run("18 文字になるタグの間 "+tag, func(t *testing.T) {
			source := "para <" + tag + ">![](a.png)</" + tag + "> end"
			html := renderBase(t, source, baseDir)
			els := scanElements(t, html)
			if tags := byTag(els, tag); len(tags) != 0 {
				t.Fatalf("%s の要素が %d 個, want 0（タグは文字として出す）\n出力: %s", tag, len(tags), html)
			}
			ps := byTag(els, "p")
			if len(ps) != 1 {
				t.Fatalf("p が %d 個, want 1\n出力: %s", len(ps), html)
			}
			if want := "para <" + tag + "></" + tag + "> end"; ps[0].Text != want {
				t.Errorf("本文の文字 = %q, want %q\n出力: %s", ps[0].Text, want, html)
			}
			wantLocal(t, html, onlyImg(t, html), "/docs/a.png")

			if again := renderBase(t, source, baseDir); again != html {
				t.Errorf("2 回の変換で出力が違う（変換ごとに変わる値が出力に出る）\n1 回目: %s\n2 回目: %s", html, again)
			}
		})
	}

	// ケース 18 の続き: 文字のトークンに入った印も取り除くことを直に確かめる（4.161.0。レビューの指摘 K29）。**tagfilter と
	// noscript の読み替えの後は、中身を文字として読む要素が出力に残らず、変換を通しては作れない**ので、サニタイズの後の
	// 走査に文字のトークンを渡して見る。
	t.Run("18 文字のトークンの中の印", func(t *testing.T) {
		mark := imageMarkPrefix + "0123456789abcdef"
		in := `<p>x /__local/C:/docs/a.png` + mark + ` y</p><textarea>/__local/C:/docs/b.png` + mark + `</textarea>`
		got := string(sanitizeAfter([]byte(in), true, rawImages{on: true, baseDir: baseDir, mark: mark}))
		if strings.Contains(got, mark) {
			t.Errorf("印が残っている\n出力: %s", got)
		}
		if want := `<p>x /__local/C:/docs/a.png y</p><textarea>/__local/C:/docs/b.png</textarea>`; got != want {
			t.Errorf("出力 = %q, want %q（印のほかは変えない）", got, want)
		}
	})

	// ケース 33: 引用符を閉じ忘れた属性が、後ろの画像の記法を HTML ごと値として飲み込むとき（4.216.0。BUG-155）。値に
	// 残った文字にも印を残さない。url は、値の中に残る画像の場所
	const url = `<img src="/__local/%2Fdocs%2Fa.png" alt="図">`
	for _, tt := range []struct{ name, source, tag, attr string }{
		{"title", "<p title='\n\n![図](a.png)\n\n'>x</p>\n", "p", "title"},
		{"見出しの title", "<h2 title='\n\n![図](a.png)\n\n'>x</h2>\n", "h2", "title"},
		{"details の open", "<details open='\n\n![図](a.png)\n\n'>x</details>\n", "details", "open"},
		{"HTML ブロックの中の a の title", "<div>\n<a title='\n\n![図](a.png)\n\n'>x</a>\n</div>\n", "a", "title"},
		{"img の alt", "<div>\n<img alt='\n\n![図](a.png)\n\n'>\n</div>\n", "img", "alt"},
		{"id を付け直すタグ", "<p id=\"k\" title='\n\n![図](a.png)\n\n'>x</p>\n", "p", "title"},
		{"空のリンクと絵文字と見出しも飲み込む", "<p title='\n\n## [a]() ![図](a.png)\n\n<b>:rocket: $x$</b>\n\n'>x</p>\n\n<h2>y</h2>\n", "p", "title"},
	} {
		t.Run("33 閉じていない引用符の "+tt.name, func(t *testing.T) {
			html := renderBase(t, tt.source, baseDir)
			els := byTag(scanElements(t, html), tt.tag)
			if len(els) == 0 {
				t.Fatalf("%s が無い\n出力: %s", tt.tag, html)
			}
			if got, _ := els[0].Attr(tt.attr); strings.Count(got, url) != 1 {
				t.Errorf("%s = %q, %q を 1 つ含むはず\n出力: %s", tt.attr, got, url, html)
			}
			if again := renderBase(t, tt.source, baseDir); again != html {
				t.Errorf("2 回の変換で出力が違う（変換ごとに変わる値が出力に出る）\n1 回目: %s\n2 回目: %s", html, again)
			}
		})
	}

	// ケース 34: 飲み込んだのが img の src のとき（4.216.0。BUG-155）。値がまとめて URL としてエスケープされるので、印の中に
	// エスケープされる文字があると、形が変わって取り除けない。
	t.Run("34 閉じていない引用符の src", func(t *testing.T) {
		source := "<div>\n<img src='\n\n![](a.png)![](b.png)'>x\n\n</div>\n"
		html := renderBase(t, source, baseDir)
		img := byTag(scanElements(t, html), "img")
		if len(img) == 0 {
			t.Fatalf("img が無い\n出力: %s", html)
		}
		if src, _ := img[0].Attr("src"); !strings.HasPrefix(src, "/__local/") || !strings.Contains(src, "b.png") {
			t.Fatalf("src = %q, 後ろの画像を飲み込んだ形になっていない\n出力: %s", src, html)
		}
		if again := renderBase(t, source, baseDir); again != html {
			t.Errorf("2 回の変換で出力が違う（変換ごとに変わる値が出力に出る）\n1 回目: %s\n2 回目: %s", html, again)
		}
	})

	// ケース 21: 空白を含むパス（HTML ブロック）と、値の前後の空白（4.160.0。MD-072, IMP-116。BUG-087）。
	for _, tt := range []struct{ source, want string }{
		{"<img src=\"dir/a b.png\">\n", "/docs/dir/a b.png"},
		{`para <img src=" a b.png "> end`, "/docs/a b.png"},
	} {
		t.Run("21 空白を含むパス "+tt.source, func(t *testing.T) {
			html := renderBase(t, tt.source, baseDir)
			wantLocal(t, html, onlyImg(t, html), tt.want)
		})
	}
}
