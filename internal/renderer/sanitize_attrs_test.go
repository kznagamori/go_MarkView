package renderer

import (
	"strings"
	"testing"
)

// attrCase は 1 つの要素の 1 つの属性が、残るか（want の値で）落ちるかを表す。
type attrCase struct {
	name, source, tag, attr, want string
	dropped                       bool
}

// checkAttrCases は source を変換し、tag の最初の要素の attr を確かめる。要素そのものは残ること。
func checkAttrCases(t *testing.T, cases []attrCase, opts Options) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.source), opts)
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			els := byTag(scanElements(t, res.HTML), tt.tag)
			if len(els) == 0 && tt.dropped && tt.tag == "a" {
				return // 属性が 1 つも残らない a は、bluemonday がタグを落とす（文字は残る）。属性が無いのと同じ
			}
			if len(els) == 0 {
				t.Fatalf("%s の要素が無い（要素は残す）\n出力: %s", tt.tag, res.HTML)
			}
			got, ok := els[0].Attr(tt.attr)
			switch {
			case tt.dropped && ok:
				t.Errorf("%s の %s = %q が残っている\n出力: %s", tt.tag, tt.attr, got, res.HTML)
			case !tt.dropped && !ok:
				t.Errorf("%s の %s が落ちた\n出力: %s", tt.tag, tt.attr, res.HTML)
			case !tt.dropped && got != tt.want:
				t.Errorf("%s の %s = %q, want %q\n出力: %s", tt.tag, tt.attr, got, tt.want, res.HTML)
			}
		})
	}
}

// TestRender_Sanitize_ListAttrs は、番号付きリストの番号と書き方の属性を検証する（UT-209 のケース 65・66。根拠:
// MD-022, MD-072 / IMP-116。4.160.0。BUG-085）。
func TestRender_Sanitize_ListAttrs(t *testing.T) {
	checkAttrCases(t, []attrCase{
		// ケース 65: 残る
		{"65 Markdown の 3.", "1. a\n\npara\n\n3. c\n", "ol", "start", "", true}, // 1 つ目の ol は start を持たない
		{"65 生 HTML の start", `<ol start="5"><li>x</li></ol>`, "ol", "start", "5", false},
		{"65 負の start", `<ol start="-2"><li>x</li></ol>`, "ol", "start", "-2", false},
		{"65 li の value", `<ol><li value="9">x</li></ol>`, "li", "value", "9", false},
		{"65 ol の type a", `<ol type="a"><li>x</li></ol>`, "ol", "type", "a", false},
		{"65 ol の type I", `<ol type="I"><li>x</li></ol>`, "ol", "type", "I", false},
		{"65 ul の type square", `<ul type="square"><li>x</li></ul>`, "ul", "type", "square", false},
		{"65 ul の type CIRCLE", `<ul type="CIRCLE"><li>x</li></ul>`, "ul", "type", "CIRCLE", false},
		// ケース 66: 落ちる
		{"66 小数の start", `<ol start="1.5"><li>x</li></ol>`, "ol", "start", "", true},
		{"66 文字の start", `<ol start="x"><li>x</li></ol>`, "ol", "start", "", true},
		{"66 10 桁の start", `<ol start="1234567890"><li>x</li></ol>`, "ol", "start", "", true},
		{"66 ul の start", `<ul start="3"><li>x</li></ul>`, "ul", "start", "", true},
		{"66 ol の type b", `<ol type="b"><li>x</li></ol>`, "ol", "type", "", true},
		{"66 ol の type disc", `<ol type="disc"><li>x</li></ol>`, "ol", "type", "", true},
		{"66 ol の type の空白", `<ol type="A "><li>x</li></ol>`, "ol", "type", "", true},
		{"66 ul の type a", `<ul type="a"><li>x</li></ul>`, "ul", "type", "", true},
		{"66 p の type", `<p type="a">x</p>`, "p", "type", "", true},
		{"66 p の value", `<p value="1">x</p>`, "p", "value", "", true},
	}, Options{})

	t.Run("65 段落で区切った後の 3.", func(t *testing.T) {
		res := render(t, "1. a\n\npara\n\n3. c\n")
		ols := byTag(scanElements(t, res), "ol")
		if len(ols) != 2 {
			t.Fatalf("ol が %d 個, want 2\n出力: %s", len(ols), res)
		}
		if v, ok := ols[1].Attr("start"); !ok || v != "3" {
			t.Errorf("2 つ目の ol の start = %q (%v), want \"3\"\n出力: %s", v, ok, res)
		}
	})
}

// TestRender_Sanitize_OtherAttrs は、表の外の属性を検証する（UT-209 のケース 67・68。4.160.0。BUG-085）。
func TestRender_Sanitize_OtherAttrs(t *testing.T) {
	const img = `<img src="https://example.com/a.png" `
	checkAttrCases(t, []attrCase{
		// ケース 67: 残る
		{"67 p の dir", `<p dir="rtl">x</p>`, "p", "dir", "rtl", false},
		{"67 span の dir AUTO", `<p><span dir="AUTO">x</span></p>`, "span", "dir", "AUTO", false},
		{"67 td の dir", cell(`dir="ltr"`), "td", "dir", "ltr", false},
		{"67 p の lang", `<p lang="zh-Hant">x</p>`, "p", "lang", "zh-Hant", false},
		{"67 p の title", `<p title="t">x</p>`, "p", "title", "t", false},
		{"67 td の title", cell(`title="t"`), "td", "title", "t", false},
		{"67 span の title", `<p><span title="t">x</span></p>`, "span", "title", "t", false},
		{"67 img の hspace", img + `hspace="20">`, "img", "hspace", "20", false},
		{"67 img の align middle", img + `align="middle">`, "img", "align", "middle", false},
		{"67 img の align ABSMIDDLE", img + `align="ABSMIDDLE">`, "img", "align", "ABSMIDDLE", false},
		{"67 p の justify", `<p align="justify">x</p>`, "p", "align", "justify", false},
		{"67 td の Justify", cell(`align="Justify"`), "td", "align", "Justify", false},
		{"67 hr の 50%", `<hr width="50%">`, "hr", "width", "50%", false},
		{"67 hr の 300", `<hr width="300">`, "hr", "width", "300", false},
		{"67 br の clear", `<p>a<br clear="all">b</p>`, "br", "clear", "all", false},
		{"67 td の nowrap", cell(`nowrap`), "td", "nowrap", "", false},
		{"67 table の frame", `<table frame="box" rules="none"><tr><td>x</td></tr></table>`, "table", "frame", "box", false},
		{"67 table の rules", `<table frame="box" rules="none"><tr><td>x</td></tr></table>`, "table", "rules", "none", false},
		// ケース 68: 落ちる
		{"68 dir の up", `<p dir="up">x</p>`, "p", "dir", "", true},
		{"68 lang の空白", `<p lang="ja jp">x</p>`, "p", "lang", "", true},
		{"68 lang の記号", `<p lang="&lt;x&gt;">x</p>`, "p", "lang", "", true},
		{"68 hspace の 3 桁", img + `hspace="100">`, "img", "hspace", "", true},
		{"68 hspace の px", img + `hspace="2px">`, "img", "hspace", "", true},
		{"68 img の justify", img + `align="justify">`, "img", "align", "", true},
		{"68 table の justify", `<table align="justify"><tr><td>x</td></tr></table>`, "table", "align", "", true},
		{"68 hr の 101%", `<hr width="101%">`, "hr", "width", "", true},
		{"68 hr の 1000", `<hr width="1000">`, "hr", "width", "", true},
		{"68 br の top", `<p>a<br clear="top">b</p>`, "br", "clear", "", true},
		{"68 table の frame x", `<table frame="x" rules="y"><tr><td>x</td></tr></table>`, "table", "frame", "", true},
		{"68 table の rules y", `<table frame="x" rules="y"><tr><td>x</td></tr></table>`, "table", "rules", "", true},
		{"68 img の vspace", img + `vspace="20">`, "img", "vspace", "", true},
		{"68 hr の size", `<hr size="5" noshade>`, "hr", "size", "", true},
		{"68 hr の noshade", `<hr size="5" noshade>`, "hr", "noshade", "", true},
		{"68 dl の compact", `<dl compact><dt>a</dt><dd>b</dd></dl>`, "dl", "compact", "", true},
		{"68 p の hspace", `<p hspace="2">x</p>`, "p", "hspace", "", true},
	}, Options{})
}

// TestRender_Sanitize_LinkSpaces は、生 HTML の a の href の空白を検証する（UT-209 のケース 70・71。根拠: MD-072 /
// IMP-116。4.160.0。BUG-087）。
func TestRender_Sanitize_LinkSpaces(t *testing.T) {
	checkAttrCases(t, []attrCase{
		{"70 相対パスの空白", `<a href="dir/a b.md">x</a>`, "a", "href", "dir/a%20b.md", false},
		{"70 前後の空白", `<a href=" dir/a b.md ">x</a>`, "a", "href", "dir/a%20b.md", false},
		{"70 https の空白", `<a href="https://example.com/a b">x</a>`, "a", "href", "https://example.com/a%20b", false},
		{"70 二重にしない", `<a href="dir/a%20b.md">x</a>`, "a", "href", "dir/a%20b.md", false},
		{"71 java script", `<a href="java script:alert(1)">x</a>`, "a", "href", "", true},
		{"71 前に空白の javascript", `<a href=" javascript:alert(1)">x</a>`, "a", "href", "", true},
		{"71 後ろに文字の javascript", `<a href="javascript:alert(1) x">x</a>`, "a", "href", "", true},
	}, Options{})
}

// TestRender_Sanitize_IDAndName は、生 HTML の id と a の name を検証する（UT-209 のケース 72・73。根拠: MD-072,
// AR-053 / IMP-116。4.160.0。BUG-086）。接頭辞の付き方は UT-219。
func TestRender_Sanitize_IDAndName(t *testing.T) {
	checkAttrCases(t, []attrCase{
		{"72 a の id", `<a id="readme-top"></a>`, "a", "id", "user-content-readme-top", false},
		{"72 a の name", `<a name="nm">x</a>`, "a", "name", "user-content-nm", false},
		{"72 span の id", `<p><span id="s">x</span></p>`, "span", "id", "user-content-s", false},
		{"72 p の id", `<p id="p">x</p>`, "p", "id", "user-content-p", false},
		{"72 img の id", `<img src="https://example.com/a.png" id="i">`, "img", "id", "user-content-i", false},
		{"72 td の id", cell(`id="c"`), "td", "id", "user-content-c", false},
		{"73 span の name", `<p><span name="x">x</span></p>`, "span", "name", "", true},
		{"73 p の name", `<p name="x">x</p>`, "p", "name", "", true},
		{"73 a の空白を含む name", `<a name="a b">x</a>`, "a", "name", "", true},
	}, Options{})
}

// TestRender_Sanitize_NewMarkers は、4.160.0 で足した目印の属性の形を検証する（UT-209 のケース 74・75・129・130・144・145。根拠:
// NFR-030 / IMP-116, IMP-115, IMP-120, IMP-125。BUG-088・BUG-092・BUG-187・BUG-199）。生 HTML で書いても形は通る——偽装を
// 防ぐのは鍵である（IMP-120）。
func TestRender_Sanitize_NewMarkers(t *testing.T) {
	checkAttrCases(t, []attrCase{
		{"74 code の h", `<div data-ref="0123456789abcdef:code:h0">x</div>`, "div", "data-ref", "0123456789abcdef:code:h0", false},
		{"74 mermaid の h", `<div data-ref="0123456789abcdef:mermaid:h12">x</div>`, "div", "data-ref", "0123456789abcdef:mermaid:h12", false},
		{"74 data-alias", `<div data-alias="1">x</div>`, "div", "data-alias", "1", false},
		{"74 front-matter-body", `<div class="front-matter-body">x</div>`, "div", "class", "front-matter-body", false},
		{"129 data-escape", `<div data-escape="7:32">x</div>`, "div", "data-escape", "7:32", false},
		{"130 data-escape の数だけ", `<div data-escape="7">x</div>`, "div", "data-escape", "", true},
		{"130 data-escape の 0", `<div data-escape="0:1">x</div>`, "div", "data-escape", "", true},
		{"130 data-escape の後ろの文字", `<div data-escape="7:32 x">x</div>`, "div", "data-escape", "", true},
		{"130 span の data-escape", `<p><span data-escape="7:32">x</span></p>`, "span", "data-escape", "", true},
		{"156 data-problem", `<div data-problem="did not find expected ',' or ']'">x</div>`, "div", "data-problem", "did not find expected ',' or ']'", false},
		{"156 data-problem の記号", `<div data-problem="did not find expected &lt;document start&gt;">x</div>`, "div", "data-problem", "did not find expected <document start>", false},
		{"157 data-problem の空", `<div data-problem="">x</div>`, "div", "data-problem", "", true},
		{"157 data-problem の日本語", `<div data-problem="読めない">x</div>`, "div", "data-problem", "", true},
		{"157 data-problem の長い文", `<div data-problem="` + strings.Repeat("a", 101) + `">x</div>`, "div", "data-problem", "", true},
		{"157 span の data-problem", `<p><span data-problem="a">x</span></p>`, "span", "data-problem", "", true},
		{"144 data-tail", `<div data-tail="12">x</div>`, "div", "data-tail", "12", false},
		{"145 data-tail の 0", `<div data-tail="0">x</div>`, "div", "data-tail", "", true},
		{"145 data-tail の 5 桁", `<div data-tail="10000">x</div>`, "div", "data-tail", "", true},
		{"145 data-tail の後ろの文字", `<div data-tail="2 x">x</div>`, "div", "data-tail", "", true},
		{"145 span の data-tail", `<p><span data-tail="2">x</span></p>`, "span", "data-tail", "", true},
		{"75 h だけ", `<div data-ref="0123456789abcdef:code:h">x</div>`, "div", "data-ref", "", true},
		{"75 text の h", `<div data-ref="0123456789abcdef:text:h0">x</div>`, "div", "data-ref", "", true},
		{"75 hh", `<div data-ref="0123456789abcdef:code:hh0">x</div>`, "div", "data-ref", "", true},
		{"75 data-alias の true", `<div data-alias="true">x</div>`, "div", "data-alias", "", true},
		{"75 span の data-alias", `<p><span data-alias="1">x</span></p>`, "span", "data-alias", "", true},
	}, Options{})
}
