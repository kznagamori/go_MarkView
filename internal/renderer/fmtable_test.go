package renderer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは Front Matter の表（UT-228 / UT-229）を調べる補助である（4.118.0）。
//
// 表の形を、人が読み書きできる短い文字列に直して比べる（期待は人が書いたリテラル。UT-031）。
//
//	縦の表（一番外。1 キー 1 行の th と td）:   V{キー=値;キー=値}
//	横の表（入れ子の対応表。thead と tbody）:    H[キー,キー|値,値]
//	見出しの無い 1 行の表（リスト）:            R[値,値]
//
// 値は、セルの直下に表があればその表の形、無ければセルの文字（textContent）とする。
// どれにも当たらない形は ?<…> とし、期待と食い違って落ちる。

// fmTopTable は鍵を付けて変換し、div.front-matter-table の直下の表を返す。
func fmTopTable(t *testing.T, source string) (Result, *html.Node) {
	t.Helper()

	res, _, fm := oneFrontMatter(t, source)
	divs := domByClass(fm, "div", "front-matter-table")
	if len(divs) != 1 {
		t.Fatalf("div.front-matter-table が %d 個, want 1\n出力: %s", len(divs), res.HTML)
	}
	tables := domChildren(divs[0], "table")
	if len(tables) != 1 {
		t.Fatalf("div.front-matter-table の直下の table が %d 個, want 1\n出力: %s", len(tables), res.HTML)
	}
	return res, tables[0]
}

// fmUnreadable は鍵を付けて変換し、器が「読めない」（data-error があり表が無い）ことを確かめ、
// data-error の値を返す。
func fmUnreadable(t *testing.T, source string) (Result, string) {
	t.Helper()

	res, _, fm := oneFrontMatter(t, source)
	v, ok := domAttr(fm, "data-error")
	if !ok {
		t.Errorf("読めないはずの器に data-error が無い\n出力: %.2000s", res.HTML)
	}
	if n := len(domByClass(fm, "div", "front-matter-table")); n != 0 {
		t.Errorf("読めないはずの器に div.front-matter-table が %d 個\n出力: %.2000s", n, res.HTML)
	}
	return res, v
}

// tableRowsOf は表の tbody の直下の行を返す（thead の行を含めない）。
func tableRowsOf(table *html.Node) []*html.Node {
	var rows []*html.Node
	for _, tb := range domChildren(table, "tbody") {
		rows = append(rows, domChildren(tb, "tr")...)
	}
	return rows
}

// cellsOf は行の直下のセル（th と td）を順に返す。
func cellsOf(tr *html.Node) []*html.Node {
	return domFind(tr, func(n *html.Node) bool {
		return (n.Data == "th" || n.Data == "td") && n.Parent == tr
	})
}

// describeCell はセルの中身を表の形か文字で返す。
func describeCell(c *html.Node) string {
	if inner := domChildren(c, "table"); len(inner) == 1 {
		return describeTable(inner[0])
	}
	return domText(c)
}

// describeTable は表の形を短い文字列にする（本ファイルの冒頭の書き方）。
func describeTable(table *html.Node) string {
	var parts []string
	if heads := domChildren(table, "thead"); len(heads) == 1 {
		var keys, vals []string
		for _, tr := range domChildren(heads[0], "tr") {
			for _, c := range cellsOf(tr) {
				keys = append(keys, describeCell(c))
			}
		}
		rows := tableRowsOf(table)
		if len(rows) != 1 {
			return "?<" + domRender(table) + ">"
		}
		for _, c := range cellsOf(rows[0]) {
			vals = append(vals, describeCell(c))
		}
		return "H[" + strings.Join(keys, ",") + "|" + strings.Join(vals, ",") + "]"
	}

	rows := tableRowsOf(table)
	vertical := len(rows) > 0
	for _, tr := range rows {
		cells := cellsOf(tr)
		if len(cells) != 2 || cells[0].Data != "th" || cells[1].Data != "td" {
			vertical = false
		}
	}
	if vertical {
		for _, tr := range rows {
			cells := cellsOf(tr)
			parts = append(parts, describeCell(cells[0])+"="+describeCell(cells[1]))
		}
		return "V{" + strings.Join(parts, ";") + "}"
	}
	if len(rows) == 1 {
		for _, c := range cellsOf(rows[0]) {
			if c.Data != "td" {
				return "?<" + domRender(table) + ">"
			}
			parts = append(parts, describeCell(c))
		}
		return "R[" + strings.Join(parts, ",") + "]"
	}
	return "?<" + domRender(table) + ">"
}

// topValue は一番外の縦の表から、キー key の行の値のセルの文字を返す。無ければ ok が偽。
func topValue(table *html.Node, key string) (string, bool) {
	for _, tr := range tableRowsOf(table) {
		cells := cellsOf(tr)
		if len(cells) == 2 && domText(cells[0]) == key {
			return describeCell(cells[1]), true
		}
	}
	return "", false
}

// topRowLines は一番外の縦の表の各行（tr）の data-line の行を返す（無ければ -1）。
func topRowLines(table *html.Node) []int {
	var got []int
	for _, tr := range tableRowsOf(table) {
		if n, ok := domLine(tr); ok {
			got = append(got, n)
		} else {
			got = append(got, -1)
		}
	}
	return got
}

// wantValues は一番外の縦の表の値を、キーごとに確かめる。
func wantValues(t *testing.T, res Result, table *html.Node, want [][2]string) {
	t.Helper()

	for _, kv := range want {
		got, ok := topValue(table, kv[0])
		switch {
		case !ok:
			t.Errorf("キー %q の行が無い\n出力: %s", kv[0], res.HTML)
		case got != kv[1]:
			t.Errorf("キー %q の値 = %q, want %q\n出力: %s", kv[0], got, kv[1], res.HTML)
		}
	}
}
