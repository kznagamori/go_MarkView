package renderer

import (
	"strings"
	"testing"
)

// cell は、生 HTML の 1 行 1 列の表の td に属性 attrs を書いたもの。headCell は th。
func cell(attrs string) string     { return "<table><tr><td " + attrs + ">x</td></tr></table>" }
func headCell(attrs string) string { return "<table><tr><th " + attrs + ">x</th></tr></table>" }

// fullTable は thead / tbody / tfoot を持つ表を、tag の開始タグにだけ属性 attrs を書いて組み立てる
// （検査する要素が 1 つに決まるよう、th は thead に、tr と td は 1 つだけ属性を持つ）。
func fullTable(tag, attrs string) string {
	open := func(t string) string {
		if t == tag {
			return "<" + t + " " + attrs + ">"
		}
		return "<" + t + ">"
	}
	return "<table>" + open("thead") + open("tr") + open("th") + "h</th></tr></thead>" +
		open("tbody") + "<tr>" + open("td") + "b</td></tr></tbody>" +
		open("tfoot") + "<tr><td>f</td></tr></tfoot></table>"
}

// TestRender_Sanitize_TableAttrs は、GitHub が通す表の属性を、要素と値の形で縛って通すことを検証する
// （UT-209 のケース 47〜51・53〜55。根拠: MD-072, MD-003, NFR-030 / IMP-116。4.133.0・4.134.0）。
//
// **47・50・53 と 48・49・51・54・55 は両方向である。** 通す側だけなら「どの要素のどの値も通す」実装が、
// 落とす側だけなら `v1.2.0-rc.5` までの「表の属性をすべて落とす」実装が通る。**48 と 54 の値の境界を
// 欠くと、桁数を絞らない正規表現が通り**、極端な値のセルを並べた文書で表の組み立てが重くなる。
//
// 落ちるのは属性だけで、要素とその中身は残る。落とす側を先に置く（UT-013）。寄せ（align）は
// TestRender_Sanitize_Align が見る（ケース 37〜39・46・52）。
func TestRender_Sanitize_TableAttrs(t *testing.T) {
	type attrCase struct {
		name, in, tag, attr string
		want                string // 残るべき値。drop が真なら見ない
		drop                bool
	}
	tests := []attrCase{
		// ケース 49: colspan / rowspan を通すのは th と td だけ。
		{"49 table の colspan", `<table colspan="2"><tr><td>x</td></tr></table>`, "table", "colspan", "", true},
		{"49 tr の rowspan", `<table><tr rowspan="2"><td>x</td></tr></table>`, "tr", "rowspan", "", true},
		{"49 p の colspan", `<p colspan="2">x</p>`, "p", "colspan", "", true},
		{"49 col の colspan", `<table><colgroup><col colspan="2"></colgroup><tr><td>x</td></tr></table>`, "col", "colspan", "", true},

		// ケース 51: 一覧に無い値・前後に空白のある値・通さない要素。**前後の空白は、正規表現の囲みの括弧を
		// 忘れた実装（^top|middle|…$）だけを捕まえる**（4.134.0）。
		{"51 td の super", cell(`valign="super"`), "td", "valign", "", true},
		{"51 td の空白の付いた middle", cell(`valign=" middle"`), "td", "valign", "", true},
		{"51 table の valign", `<table valign="top"><tr><td>x</td></tr></table>`, "table", "valign", "", true},
		{"51 p の valign", `<p valign="top">x</p>`, "p", "valign", "", true},

		// ケース 54: tr と p には通さない（通す値はケース 53・107）。**img の 50% は、落ちることを
		// 正しい動きとしていたのでここから外した**（4.172.0。BUG-100。img はケース 83・84）。
		{"54 tr の width", `<table><tr width="50"><td>x</td></tr></table>`, "tr", "width", "", true},
		{"54 p の height", `<p height="50">x</p>`, "p", "height", "", true},

		// ケース 55: GitHub の実物で見た目が変わらないか、GitHub が落とすもの（MD-072）。nowrap は 4.160.0 から通す（ケース 67。BUG-085）。
		{"55 table の cellpadding", `<table cellpadding="8" cellspacing="0" border="1"><tr><td>x</td></tr></table>`, "table", "cellpadding", "", true},
		{"55 table の cellspacing", `<table cellpadding="8" cellspacing="0" border="1"><tr><td>x</td></tr></table>`, "table", "cellspacing", "", true},
		{"55 table の border", `<table cellpadding="8" cellspacing="0" border="1"><tr><td>x</td></tr></table>`, "table", "border", "", true},
		{"55 th の scope", headCell(`scope="col" headers="h1"`), "th", "scope", "", true},
		{"55 th の headers", headCell(`scope="col" headers="h1"`), "th", "headers", "", true},
		{"55 td の bgcolor", cell(`bgcolor="red"`), "td", "bgcolor", "", true},

		// ケース 47: 境界値。rowspan="0" は「その区画の終わりまで」（MD-072 の表）。
		{"47 td の colspan 1", cell(`colspan="1"`), "td", "colspan", "1", false},
		{"47 th の colspan 1000", headCell(`colspan="1000"`), "th", "colspan", "1000", false},
		{"47 td の rowspan 0", cell(`rowspan="0"`), "td", "rowspan", "0", false},
		{"47 th の rowspan 99999", headCell(`rowspan="99999"`), "th", "rowspan", "99999", false},

		// ケース 53: 整数の部分は 4 桁まで。境界値。
		{"53 table の 100%", `<table width="100%"><tr><td>x</td></tr></table>`, "table", "width", "100%", false},
		{"53 td の 1", cell(`width="1"`), "td", "width", "1", false},
		{"53 th の高さ 9999%", headCell(`height="9999%"`), "th", "height", "9999%", false},
		{"53 td の 9999", cell(`width="9999"`), "td", "width", "9999", false},
	}

	// ケース 48: 値の範囲の外（1〜1000 の外・先頭の 0・負・小数・数でない・空文字）は落ちる。
	for _, v := range []string{"0", "1001", "01", "-1", "2.5", "x", ""} {
		tests = append(tests, attrCase{"48 colspan " + v, cell(`colspan="` + v + `"`), "td", "colspan", "", true})
	}
	for _, v := range []string{"100000", "-1", "x", ""} {
		tests = append(tests, attrCase{"48 rowspan " + v, cell(`rowspan="` + v + `"`), "td", "rowspan", "", true})
	}
	// ケース 54: 5 桁・負・数で始まらない値・数のすぐ後ろの *・空文字は落ちる。
	for _, v := range []string{"10000", "10000%", "10000.5%", "-5", ".5", "50*", "%", "%50", "auto", ""} {
		tests = append(tests, attrCase{"54 td の " + v, cell(`width="` + v + `"`), "td", "width", "", true})
	}
	// ケース 107: 頭が数なら、続きに何が付いていても残る（4.210.0。BUG-149）。GitHub は値をそのまま残し、ブラウザは頭の数だけを
	// 読む。14.28% は貢献者の一覧の表（7 列）の形、300px は公開ファイルに例がある。
	for _, v := range []string{"14.28%", "300px", "1.5", "33.333333%", "50%;", "100px;", "20em", "50 %", " 50%", "50.%", "9999.9%"} {
		tests = append(tests,
			attrCase{"107 td の width " + v, cell(`width="` + v + `"`), "td", "width", v, false},
			attrCase{"107 th の height " + v, headCell(`height="` + v + `"`), "th", "height", v, false},
			attrCase{"107 table の width " + v, `<table width="` + v + `"><tr><td>x</td></tr></table>`, "table", "width", v, false})
	}
	// ケース 50: 4 つの語を th / td / tr / thead / tbody / tfoot に。
	for _, tag := range []string{"th", "td", "tr", "thead", "tbody", "tfoot"} {
		for _, v := range []string{"top", "middle", "bottom", "baseline"} {
			tests = append(tests, attrCase{"50 " + tag + " の " + v, fullTable(tag, `valign="`+v+`"`), tag, "valign", v, false})
		}
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := render(t, tt.in)
			els := byTag(scanElements(t, html), tt.tag)
			if len(els) == 0 {
				t.Fatalf("%s が出力に無い（要素は残す）\n出力: %s", tt.tag, html)
			}

			got, ok := els[0].Attr(tt.attr)
			switch {
			case tt.drop && ok:
				t.Errorf("%s の %s=%q が残っている（落とすこと）\n出力: %s", tt.tag, tt.attr, got, html)
			case !tt.drop && (!ok || got != tt.want):
				t.Errorf("%s の %s = %q（有無 %v）, want %q\n出力: %s", tt.tag, tt.attr, got, ok, tt.want, html)
			}
			// セルの中身は残る（落とすのは属性だけ）。
			if (tt.tag == "td" || tt.tag == "th") && strings.TrimSpace(els[0].Text) == "" {
				t.Errorf("%s の中身が消えた\n出力: %s", tt.tag, html)
			}
		})
	}

	// ケース 50: 大文字と小文字を区別しない。残ることだけを見る（align のケース 46 と同じ）。
	t.Run("50 大文字の TOP", func(t *testing.T) {
		html := render(t, cell(`valign="TOP"`))
		els := byTag(scanElements(t, html), "td")
		if len(els) != 1 {
			t.Fatalf("td が %d 個, want 1\n出力: %s", len(els), html)
		}
		if got, ok := els[0].Attr("valign"); !strings.EqualFold(got, "top") {
			t.Errorf("td の valign = %q（有無 %v）, want %q（大文字小文字は問わない）\n出力: %s", got, ok, "top", html)
		}
	})
}
