package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、行き先が空か `#` だけのリンク（UT-209 のケース 89〜92。4.175.0。BUG-106）と、改行の無い文書の終わりで書きかけに
// なった生 HTML（UT-209 のケース 93〜96。4.175.0。BUG-107）、閉じていない注釈のある文書の脚注の一覧（UT-209 のケース 103〜105。
// 4.189.0。BUG-132）を見る。

// TestRender_Sanitize_EmptyHref は、行き先が空か `#` だけのリンクの href が残ることを見る（UT-209 のケース 89〜91。
// 根拠: MD-070, FR-050 / IMP-116。BUG-106）。
func TestRender_Sanitize_EmptyHref(t *testing.T) {
	link := func(name, source, want string) attrCase { return attrCase{name, source, "a", "href", want, false} }
	none := func(name, source string) attrCase { return attrCase{name, source, "a", "href", "", true} }
	checkAttrCases(t, []attrCase{
		link("89 空の記法", "[文字]()\n", ""),
		link("89 山括弧", "[文字](<>)\n", ""),
		link("89 参照リンク", "[文字][r]\n\n[r]: <>\n", ""),
		link("89 題のある空の記法", "[文字](<> \"題\")\n", ""),
		link("89 生 HTML", `<a href="">文字</a>`+"\n", ""),
		link("89 生 HTML の空白だけ", `<a href="  ">文字</a>`+"\n", ""),
		link("89 生 HTML の値なし", "<a href>文字</a>\n", ""),
		link("89 生 HTML のある文書の記法", "<b>x</b>\n\n[文字]()\n", ""),
		link("90 # だけの記法", "[先頭へ](#)\n", "#"),
		link("90 生 HTML", `<a href="#">先頭へ</a>`+"\n", "#"),
		link("90 生 HTML のある文書の記法", "<b>x</b>\n\n[先頭へ](#)\n", "#"),
		link("90 画像を囲んだもの", "[![x](https://example.com/b.png)](#)\n", "#"),
		none("91 href の無い a", `<a name="x">文字</a>`+"\n"),
		none("91 通さないスキーム", `<a name="x" href="javascript:alert(1)">文字</a>`+"\n"),
		link("91 見出しへ", "[文字](#x)\n", "#x"),
		link("91 名前の付いた URL", "[文字](https://example.com/?a=1)\n", "https://example.com/?a=1"),
	}, Options{BaseDir: t.TempDir(), RefKey: testRefKey})
}

// TestRender_Sanitize_EmptyHref_NoMark は、サニタイズを通すための印が出力のどこにも残らず、2 回変換しても同じ出力に
// なることを見る（UT-209 のケース 92。根拠: IMP-116。BUG-106。印は変換ごとの乱数である）。
func TestRender_Sanitize_EmptyHref_NoMark(t *testing.T) {
	for _, source := range []string{
		"[文字]()\n\n[先頭へ](#)\n",
		"<div>\n<a href=\"\">文字</a> <a href=\"#\">先頭へ</a>\n</div>\n\n[文字]()\n\n<textarea>[x]()</textarea>\n\n<title><a href=\"\">x</a></title>\n",
		"+++\na = \"[文字]() <a href=''>x</a>\"\n+++\n\n[先頭へ](#)\n",
	} {
		dir := t.TempDir()
		first, second := renderBaseKey(t, source, dir), renderBaseKey(t, source, dir)
		if first != second {
			t.Errorf("変換ごとに出力が違う:\n%s\n----\n%s", first, second)
		}
		if strings.Contains(first, "#mv-") {
			t.Errorf("印が残っている:\n%s", first)
		}
	}
}

// TestRender_UnfinishedHTMLAtEnd は、文書の終わりに書きかけのタグや閉じていない注釈があっても、脚注の一覧が残ることを見る
// （UT-209 のケース 93〜96。根拠: MD-072, MD-051 / IMP-111。BUG-107）。
func TestRender_UnfinishedHTMLAtEnd(t *testing.T) {
	const doc = "本文[^1]\n\n[^1]: 注の文\n\n<div>\n"
	tests := []struct {
		name, source string
		want         string
		not          string // 空なら見ない
	}{
		{"93 script", doc + "<script", "&lt;script", "<script"},
		{"93 title", doc + "<title", "&lt;title", "<title"},
		{"93 閉じのタグ", doc + "</xmp", "&lt;/xmp", ""},
		{"94 改行のある同じ文書", doc + "<script\n", "&lt;script", "<script"},
		// 95: 閉じていない注釈で終わる。後ろの脚注の一覧が注釈の続きとして読まれ、消えていた
		{"95 閉じていない注釈", "本文[^1]\n\n[^1]: 注の文\n\n<!-- 書きかけ", "本文", "書きかけ"},
		{"95 改行で終わる", "本文[^1]\n\n[^1]: 注の文\n\n<!-- 書きかけ\n\n続き\n", "本文", "書きかけ"},
		{"95 終わりのハイフン 2 つ", "本文[^1]\n\n[^1]: 注の文\n\n<!-- 書きかけ --\n", "本文", "書きかけ"},
		{"95 ブロックの途中から", doc + "文字 <!-- 書きかけ\n", "文字", "書きかけ"},
		{"95 文字にしたタグの後ろ", "本文[^1]\n\n[^1]: 注の文\n\n<title><!-- 書きかけ\n", "&lt;title", "書きかけ"},
		{"95 処理命令", "本文[^1]\n\n[^1]: 注の文\n\n<?php 書きかけ\n", "本文", "書きかけ"},
		{"96 閉じた注釈", "本文[^1]\n\n[^1]: 注の文\n\n<!-- 注釈 -->\n", "本文", "--&gt;"},
		{"96 属性の値の中の形", doc + "<b title=\"<!-- x\">文字</b>\n", "文字</b>", ""},
		{"94 書き終えた生 HTML", doc + "文字</div>", "文字</div>", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderBaseKey(t, tt.source, t.TempDir())
			for _, want := range []string{tt.want, `class="footnotes"`, "注の文"} {
				if !strings.Contains(out, want) {
					t.Errorf("%q が無い:\n%s", want, out)
				}
			}
			if tt.not != "" && strings.Contains(out, tt.not) {
				t.Errorf("%q がある:\n%s", tt.not, out)
			}
		})
	}

	// 96: 引用の中の閉じていない注釈には手を付けない（書かれたとおりに出す。後ろの本文も注釈の続きになる）
	t.Run("96 引用の中", func(t *testing.T) {
		if out := renderBaseKey(t, "> <!-- 書きかけ\n\n後ろの段落\n", t.TempDir()); strings.Contains(out, "後ろの段落") {
			t.Errorf("注釈を閉じている:\n%s", out)
		}
	})
}

// TestRender_UnclosedCommentAndFootnotes は、本文のどこに閉じていない注釈があっても、脚注の一覧が本文の一番外側に出ることを見る
// （UT-209 のケース 103〜105。根拠: MD-050 / IMP-111。4.189.0。BUG-132）。
func TestRender_UnclosedCommentAndFootnotes(t *testing.T) {
	const doc = "本文[^1]\n\n[^1]: 注の文\n\n"
	const comment = "<!-- L1: c -->\n"

	for _, tt := range []struct {
		name, source string
		shown        bool // 後ろの段落が出るか
	}{
		{"リストの項目の中", doc + "- <!-- 書きかけ\n", false},
		{"引用の中", doc + "> <!-- 書きかけ\n\n後ろの段落\n", false},
		{"入れ子のリストの中", doc + "- a\n  - <!-- 書きかけ\n\n後ろの段落\n", false},
		{"一番外側で、空行の後ろに段落", doc + "<div>x</div>\n<!-- 書きかけ\n\n後ろの段落\n", false},
		{"文の後ろから", doc + "- <div>x <!-- 書きかけ\n\n後ろの段落\n", false},
		// 最初の `>`（引用の閉じのタグの終わり）で終わる注釈として読まれる。後ろの段落は出るが、引用は閉じない
		{"処理命令", doc + "> <?php 書きかけ\n\n後ろの段落\n", true},
	} {
		t.Run("103 "+tt.name, func(t *testing.T) {
			out := renderBaseKey(t, tt.source, t.TempDir())
			if !footnotesAtRoot(t, out) {
				t.Errorf("脚注の一覧が、本文の一番外側に無い:\n%s", out)
			}
			if !strings.Contains(out, "注の文") || strings.Contains(out, "書きかけ") || strings.Contains(out, "後ろの段落") != tt.shown {
				t.Errorf("注の文が無いか、注釈の中の文字がある（後ろの段落が出る: %v）:\n%s", tt.shown, out)
			}
			// 104: 末尾のコメントが注釈を閉じても、同じ HTML になる（空白だけの行を除く）
			dir := t.TempDir()
			before, after := renderBaseKey(t, tt.source, dir), renderBaseKey(t, tt.source+comment, dir)
			if a, b := withoutBlankLines(before), withoutBlankLines(after); a != b {
				t.Errorf("104: 末尾のコメントの有無で HTML が違う:\n%s\n----\n%s", a, b)
			}
		})
	}

	// 105: 閉じていない注釈が無ければ、何も足さない
	for _, tt := range []struct{ name, source, want string }{
		{"引用の中の閉じた注釈", doc + "> <!-- 注釈 -->\n", "</blockquote>\n<div class=\"footnotes\""},
		{"閉じた注釈と、閉じていない <div>", doc + "<!-- 注釈 -->\n\n<div>\n", "</span><div>\n<div class=\"footnotes\""},
	} {
		t.Run("105 "+tt.name, func(t *testing.T) {
			if out := renderBaseKey(t, tt.source, t.TempDir()); !strings.Contains(out, tt.want) {
				t.Errorf("%q が無い:\n%s", tt.want, out)
			}
		})
	}
}

// footnotesAtRoot は、body を木に組んだとき、脚注の一覧の器が一番外側にあるかを返す（ブラウザと同じ決まりで組む）。
func footnotesAtRoot(t *testing.T, body string) bool {
	t.Helper()

	nodes, err := html.ParseFragment(strings.NewReader(body), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		t.Fatalf("木に組めない: %v", err)
	}
	for _, n := range nodes {
		for _, a := range n.Attr {
			if a.Key == "class" && a.Val == "footnotes" {
				return true
			}
		}
	}
	return false
}

// withoutBlankLines は、空白だけの行を除く（注釈の後ろの改行の数だけが違う）。
func withoutBlankLines(s string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}
