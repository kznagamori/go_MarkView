package renderer

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TestRender_FrontMatterRefs は Front Matter の器の目印と、器の中に GFM の目印を付けないことを検証する
// （UT-217 のケース 31・32。根拠: FR-029, NFR-030 / IMP-120, IMP-125。4.118.0）。
//
// **ケース 31 は、Front Matter の表を GFM の表と同じ目印で数える誤りを捕まえる**——数えると、本文の
// 表の番号が 1 つずれ、並べ替えと書き換えが別の表に当たる（IMP-121 の Locate は Front Matter の表を知らない）。
func TestRender_FrontMatterRefs(t *testing.T) {
	// ケース 31: 器に …:frontmatter。器の中（表と原文）に table: / cell: / task: / text: / code: の目印が無く、
	// 本文の GFM の表が table:0、タスクが task:0。
	t.Run("ケース31_器の中に目印を付けない", func(t *testing.T) {
		const src = "---\ntags: [a, b]\nrows: {x: 1}\n---\n" +
			"| h | i |\n| --- | --- |\n| 1 | 2 |\n\n" +
			"- [ ] a\n"
		res, err := New().Render([]byte(src), Options{RefKey: testRefKey, TextRefs: true})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		doc := parseDOM(t, res.HTML)
		fms := domByClass(doc, "div", "front-matter")
		if len(fms) != 1 {
			t.Fatalf("div.front-matter が %d 個, want 1\n出力: %s", len(fms), res.HTML)
		}
		wantDomAttr(t, "器", fms[0], "data-ref", ref("frontmatter"), res.HTML)
		inFM := func(n *html.Node) bool { return domInside(n, func(p *html.Node) bool { return p == fms[0] }) }
		for _, n := range domFind(doc, func(n *html.Node) bool { _, ok := domAttr(n, "data-ref"); return ok }) {
			v, _ := domAttr(n, "data-ref")
			if !inFM(n) {
				continue
			}
			for _, kind := range []string{":table:", ":cell:", ":task:", ":text:", ":code:"} {
				if strings.Contains(v, kind) {
					t.Errorf("器の中の <%s> に目印 %q がある（Front Matter の表を番号に数えない）\n出力: %s", n.Data, v, res.HTML)
				}
			}
		}
		var tables, tasks []string
		for _, n := range domFind(doc, func(n *html.Node) bool { return !inFM(n) }) {
			v, _ := domAttr(n, "data-ref")
			switch n.Data {
			case "table":
				tables = append(tables, v)
			case "input":
				tasks = append(tasks, v)
			}
		}
		if !reflect.DeepEqual(tables, []string{ref("table:0")}) {
			t.Errorf("本文の表の目印 = %q, want [%s]\n出力: %s", tables, ref("table:0"), res.HTML)
		}
		if !reflect.DeepEqual(tasks, []string{ref("task:0")}) {
			t.Errorf("本文のタスクの目印 = %q, want [%s]\n出力: %s", tasks, ref("task:0"), res.HTML)
		}
	})

	// ケース 32: Go が器に目印を付けるのは、前処理が見つけた Front Matter の器だけ。
	t.Run("ケース32_生HTMLの器には付けない", func(t *testing.T) {
		res, els := renderWithKey(t, `<div class="front-matter">x</div>`, testRefKey)
		var found bool
		for _, e := range byTag(els, "div") {
			if e.Text != "x" {
				continue
			}
			found = true
			wantNoAttr(t, "生 HTML の div", e, "data-ref", res.HTML)
		}
		if !found {
			t.Fatalf("生 HTML の div が出力に無い\n出力: %s", res.HTML)
		}
	})
}
