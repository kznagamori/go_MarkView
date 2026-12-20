package renderer

import (
	"strings"
	"testing"
)

// 本ファイルは、行き先が空か `#` だけのリンク（UT-209 のケース 89〜92。4.175.0。BUG-106）を見る。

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
