package main

// edittables.go — 表の拡大画面・重ねる横スクロールバーの検証用の文書（E2E-012。4.187.0）。
//
//   - generated/edit/wide-tables.md: 画面に収まらない表と収まる表（E2E-254, E2E-357, E2E-358。FR-125, FR-126）
//   - generated/edit/wide-frontmatter.md: 横にも縦にもはみ出す Front Matter（E2E-254）
//   - generated/large-table.md: 12 列 x 3,000 行の表（E2E-358。FR-126, NFR-012）
//
// **表は書き換える手順（E2E-358）があるため、generated/edit/ に置く**（E2E-206）。

import (
	"bufio"
	"fmt"
	"strings"
)

const (
	wideColumns = 12 // 横にはみ出す表の列の数。初期サイズのウィンドウの幅（1280px）でもはみ出す
	wideRows    = 40 // 縦にもはみ出す表の本体の行の数
	tallRows    = 60 // 縦だけにはみ出す表の本体の行の数
	largeRows   = 3000
)

// wideTableHead は、`ID`・`Score`・`C3` 〜 の見出しの 2 行を返す。
func wideTableHead(b *strings.Builder, columns int) {
	b.WriteString("| ID | Score |")
	for c := 3; c <= columns; c++ {
		fmt.Fprintf(b, " Column %d |", c)
	}
	b.WriteString("\n|" + strings.Repeat(" --- |", columns) + "\n")
}

// wideTableRow は r 行目。`Score` は (r * 17) % 41 で、**ファイルの順は昇順でも降順でもない**（並べ替えが見て分かる）。セルの文字は
// 切れ目の無い 1 語にする——折り返せると、拡大画面（ウィンドウの幅いっぱい）では横にはみ出さない。
func wideTableRow(b *strings.Builder, r, columns int) {
	fmt.Fprintf(b, "| R-%04d | %d |", r, (r*17)%41)
	for c := 3; c <= columns; c++ {
		fmt.Fprintf(b, " value_%d_of_row_%d |", c, r)
	}
	b.WriteString("\n")
}

func wideTable(columns, rows int) string {
	var b strings.Builder
	wideTableHead(&b, columns)
	for r := 1; r <= rows; r++ {
		wideTableRow(&b, r, columns)
	}

	return b.String()
}

// withFormula は、table の 5 行目の Column 3 を数式にする。拡大画面を開いたまま再描画されても、数式が原文へ戻らないことを見る
// （E2E-358。IMP-220 の手順 10c。4.196.0）。
func withFormula(table string) string {
	return strings.Replace(table, " value_3_of_row_5 |", " $x_5^2$ |", 1)
}

// tallTable は 3 節の表。幅は収まり、縦だけにはみ出す。1 列目にリンクを 1 つ持つ。
func tallTable() string {
	var b strings.Builder
	b.WriteString("| Step | Note |\n| --- | --- |\n")
	for r := 1; r <= tallRows; r++ {
		if r == 3 {
			b.WriteString("| 3 | [設計メモへのリンク](../../docs/design.md) |\n")
			continue
		}
		fmt.Fprintf(&b, "| %d | note %d |\n", r, r)
	}

	return b.String()
}

// mergedTable は 4 節の、セルを結合した生 HTML の表（見出しが 2 行）。折り返さない（nowrap）ので、拡大画面でも横にはみ出す。
func mergedTable() string {
	const quarters = 6
	var b strings.Builder
	b.WriteString("<table>\n<thead>\n<tr><th rowspan=\"2\">Item</th>")
	for q := 1; q <= quarters; q++ {
		fmt.Fprintf(&b, "<th colspan=\"2\">Quarter %d</th>", q)
	}
	b.WriteString("</tr>\n<tr>")
	for q := 1; q <= quarters; q++ {
		b.WriteString("<th nowrap>Planned amount</th><th nowrap>Actual amount</th>")
	}
	b.WriteString("</tr>\n</thead>\n<tbody>\n")
	for r := 1; r <= wideRows; r++ {
		fmt.Fprintf(&b, "<tr><td>item %d</td>", r)
		for q := 1; q <= quarters; q++ {
			fmt.Fprintf(&b, "<td nowrap>planned %d-%d</td><td nowrap>actual %d-%d</td>", r, q, r, q)
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n")

	return b.String()
}

// nestedTable は 5 節の、表の中に表のある生 HTML の表。**外側も内側も横にはみ出す**（ボタンは外側だけ。FR-126）。
func nestedTable() string {
	var b strings.Builder
	b.WriteString("<table>\n<tr><th>Outer 1</th><th>Outer 2</th></tr>\n<tr><td>outer cell</td><td>\n<table>\n<tr>")
	for c := 1; c <= wideColumns; c++ {
		fmt.Fprintf(&b, "<th nowrap>Inner column %d</th>", c)
	}
	b.WriteString("</tr>\n<tr>")
	for c := 1; c <= wideColumns; c++ {
		fmt.Fprintf(&b, "<td nowrap>inner value %d</td>", c)
	}
	b.WriteString("</tr>\n</table>\n</td></tr>\n</table>\n")

	return b.String()
}

// broadColumnTable は 6 節の、左の列が広い表。左の列は固定しない（幅がウィンドウの 3 分の 1 を超える。FR-126）。
func broadColumnTable() string {
	var b strings.Builder
	b.WriteString("| Description |")
	for c := 2; c <= wideColumns; c++ {
		fmt.Fprintf(&b, " Column %d |", c)
	}
	b.WriteString("\n|" + strings.Repeat(" --- |", wideColumns) + "\n")
	for r := 1; r <= 5; r++ {
		fmt.Fprintf(&b, "| description_without_any_break_so_that_the_column_stays_very_wide_in_row_%d |", r)
		for c := 2; c <= wideColumns; c++ {
			fmt.Fprintf(&b, " value %d |", c)
		}
		b.WriteString("\n")
	}

	return b.String()
}

// wideCode は 7 節の、横にも縦にもはみ出すコードブロック。
func wideCode() string {
	var b strings.Builder
	b.WriteString("```text\n")
	for r := 1; r <= tallRows; r++ {
		fmt.Fprintf(&b, "line %d: %s end of line %d\n", r, strings.Repeat("0123456789 ", 20), r)
	}
	b.WriteString("```\n")

	return b.String()
}

// wideTablesMD は wide-tables.md。**節の番号は手順が参照する。**
func wideTablesMD() string {
	return `# 画面に収まらない表の検証用の文書

このファイルは scripts/gentestdata が生成したものです（E2E-254, E2E-357, E2E-358）。節の番号と順番を変えないでください。

## 1. 収まる表

| Name | Amount |
| --- | --- |
| cherry | 3 |
| apple | 1 |
| banana | 2 |

## 2. 横にも縦にもはみ出す表

` + withFormula(wideTable(wideColumns, wideRows)) + `
## 3. 縦だけにはみ出す表

` + tallTable() + `
## 4. セルを結合した表

` + mergedTable() + `
## 5. 表の中の表

` + nestedTable() + `
## 6. 左の列が広い表

` + broadColumnTable() + `
## 7. 長いコードブロック

` + wideCode() + `
## 8. スクロールのための本文

` + filler("wide tables", 12)
}

// wideFrontMatterMD は wide-frontmatter.md。キーが 60 個あり、1 つの値が、切れ目の無い長い文字である。
func wideFrontMatterMD() string {
	var b strings.Builder
	b.WriteString("---\ntitle: Wide front matter\n")
	fmt.Fprintf(&b, "long: %s\n", strings.Repeat("abcdefghij", 30))
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "key%02d: value %d\n", i, i)
	}
	b.WriteString("---\n\n# 横にも縦にもはみ出す Front Matter\n\n")
	b.WriteString(filler("wide front matter", 12))

	return b.String()
}

// tableFiles は表の検証用の文書（E2E-012 の表の順）。
func tableFiles() []editFile {
	return []editFile{
		{path: "wide-tables.md", content: wideTablesMD()},
		{path: "wide-frontmatter.md", content: wideFrontMatterMD()},
	}
}

// writeLargeTable は large-table.md（12 列 x 3,000 行）を書く。
func writeLargeTable(w *bufio.Writer) error {
	_, err := w.WriteString(`# 12 列 x 3,000 行の表

このファイルは ` + "`scripts/gentestdata`" + ` が生成したものです（E2E-012）。
表の拡大画面を開くときと閉じるときの待ち時間を見るために使います（E2E-358。FR-126）。

` + wideTable(wideColumns, largeRows) + "\nここが文書の末尾です。\n")

	return err
}
