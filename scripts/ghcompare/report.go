package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// 本ファイルは、違いを「確かめるもの」と「受け入れた違い」に分けて出す（BR-055）。**合否は出さない。**
//
// 同じ種類の違い（要素の名前・プロパティ・2 つの値が同じもの）は 1 行にまとめ、件数と文字の頭を 2 つまで添える——要素
// ごとに 1 行にすると、同じ規則の違いが何十行も並び、読めない。

// group は、まとめた違い 1 つ。
type group struct {
	key      string
	count    int
	examples []string
}

func report(w io.Writer, theme string, github, markview page, pairs []pairing, diffs []difference) {
	var check []difference
	accepted := map[string]int{}
	for _, d := range diffs {
		if row := classify(d); row != "" {
			accepted[row]++
			continue
		}
		check = append(check, d)
	}

	fmt.Fprintf(w, "\n== %s: 本文の幅 GitHub %.0fpx / MarkView %.0fpx。対応付けた要素 %d、確かめるもの %d 件、受け入れた違い %d 件\n",
		theme, github.ContentWidth, markview.ContentWidth, len(pairs), len(check), len(diffs)-len(check))

	fmt.Fprintln(w, "確かめるもの（GitHub / MarkView）:")
	groups := groupDiffs(check)
	if len(groups) == 0 {
		fmt.Fprintln(w, "  なし")
	}
	for _, g := range groups {
		fmt.Fprintf(w, "  %s  ×%d  %s\n", g.key, g.count, strings.Join(g.examples, " / "))
	}

	fmt.Fprintln(w, "受け入れた違い（MD-003 の 2 つ目の表）:")
	rows := make([]string, 0, len(accepted))
	for row := range accepted {
		rows = append(rows, row)
	}
	sort.Strings(rows)
	if len(rows) == 0 {
		fmt.Fprintln(w, "  なし")
	}
	for _, row := range rows {
		fmt.Fprintf(w, "  %s: %d 件\n", row, accepted[row])
	}

	// **0 件の行を黙っていない**（4.162.0）。見本が無いか、GitHub が変わって違いでなくなったかのどちらかで、どちらも実物と
	// 比べていない。4.73.0 に誤った前提で受け入れた行は、ここに出ていれば 4.148.0 で気づけた（BUG-089）
	fmt.Fprintln(w, "受け入れる違いのうち、この文書で起きなかったもの（見本が無いか、GitHub と同じになった。根拠は MD-003 の表）:")
	none := true
	for _, r := range acceptedRules {
		if accepted[r.row] == 0 {
			fmt.Fprintf(w, "  %s\n", r.row)
			none = false
		}
	}
	if none {
		fmt.Fprintln(w, "  なし")
	}
}

// groupDiffs は違いをまとめ、件数の多い順に並べる。
func groupDiffs(diffs []difference) []group {
	index := map[string]*group{}
	var order []*group
	for _, d := range diffs {
		key, example := describe(d)
		g, ok := index[key]
		if !ok {
			g = &group{key: key}
			index[key] = g
			order = append(order, g)
		}
		g.count++
		if len(g.examples) < 2 && example != "" {
			g.examples = append(g.examples, "「"+example+"」")
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].count > order[j].count })
	out := make([]group, len(order))
	for i, g := range order {
		out[i] = *g
	}
	return out
}

// describe は違いの見出し（まとめる鍵）と、例に出す文字の頭を返す。
func describe(d difference) (string, string) {
	name := func(e *element) string {
		if e == nil {
			return "-"
		}
		if e.Part != "" {
			return e.Tag + "(" + e.Part + ")"
		}
		return e.Tag
	}
	text := func(e *element) string {
		if e == nil {
			return ""
		}
		return e.Text
	}
	switch d.kind {
	case styleDiffers:
		return fmt.Sprintf("[値] %s %s: %s / %s", d.github.Tag, d.prop, d.github.Style[d.prop], d.markview.Style[d.prop]), d.github.Text
	case sizeDiffers:
		gh, mv := d.github.Box.Width, d.markview.Box.Width
		if d.prop == "height" {
			gh, mv = d.github.Box.Height, d.markview.Box.Height
		}
		return fmt.Sprintf("[大きさ] %s %s: %.1f / %.1f", d.github.Tag, d.prop, gh, mv), d.github.Text
	case onlyGitHub:
		return "[GitHub だけ] " + name(d.github), text(d.github)
	case onlyMarkView:
		return "[MarkView だけ] " + name(d.markview), text(d.markview)
	case tagDiffers:
		return fmt.Sprintf("[要素] %s / %s", name(d.github), name(d.markview)), text(d.github)
	case textDiffers:
		return fmt.Sprintf("[文字] %s「%s」 / 「%s」", d.github.Tag, d.github.Text, d.markview.Text), ""
	}
	return string(d.kind), ""
}
