package main

import (
	"math"
	"slices"
	"strings"
)

// 本ファイルは、対応付けの結果（pair）から違いを取り出す（BR-055, UT-831 の diff。4.148.0）。
//
// 片方にだけある要素と、要素か文字の違う要素は、そのまま 1 件ずつ出す（値は比べない）。対応した要素は、計算後の
// スタイルの値と大きさを 1 つずつ比べる。**値が違っても見た目に出ないものは違いにしない**——両側とも幅 0 の枠の色・
// 箇条書きでない要素の行頭の記号・下線の無い要素の下線の位置と種類・読めている画像の文字の色・GitHub が読み込んでいない書体。
// 違いにすると、本文の
// ほとんどの要素が「確かめるもの」に出て、本当の違いが埋もれる。

// sizeTolerance は大きさの違いとみなさない幅（px）。文字の描き方の端数を拾わない。
const sizeTolerance = 0.5

// unloadedFonts は、GitHub の書体の並びにあるが、ページが読み込んでいない（または一部の文字だけの）書体（BR-055 の書体の
// 比べ方。2026-12-13 と 2026-12-16 に公開のページの CSS で確かめた）。並びから除いてから比べる。
var unloadedFonts = []string{"Mona Sans VF", "Noto Sans Backtick Fix"}

// diff は、対応付けの結果から違いを本文の順に取り出す。対応した要素の中は、プロパティの名前の順。
func diff(pairs []pairing) []difference {
	var out []difference
	for _, p := range pairs {
		if p.kind != sameElement {
			out = append(out, difference{pairing: p})
			continue
		}
		out = append(out, styleDiffs(p)...)
		out = append(out, sizeDiffs(p)...)
	}
	return out
}

// styleDiffs は対応した要素の、計算後のスタイルの値の違いを返す。
func styleDiffs(p pairing) []difference {
	var props []string
	for name := range p.github.Style {
		props = append(props, name)
	}
	for name := range p.markview.Style {
		if _, ok := p.github.Style[name]; !ok {
			props = append(props, name)
		}
	}
	slices.Sort(props)

	var out []difference
	for _, prop := range props {
		gh, mv := p.github.Style[prop], p.markview.Style[prop]
		if gh == mv || invisible(p, prop) {
			continue
		}
		if prop == "font-family" && fontList(gh, true) == fontList(mv, false) {
			continue
		}
		d := difference{pairing: p, prop: prop}
		d.kind = styleDiffers
		out = append(out, d)
	}
	return out
}

// invisible は、値が違っても見た目に出ないプロパティかを返す。
func invisible(p pairing, prop string) bool {
	gh, mv := p.github.Style, p.markview.Style
	switch {
	case strings.HasPrefix(prop, "border-") && strings.HasSuffix(prop, "-color"):
		width := strings.TrimSuffix(prop, "-color") + "-width"
		return zeroWidth(gh[width]) && zeroWidth(mv[width])
	case prop == "list-style-type":
		return !slices.Contains([]string{"li", "ul", "ol"}, p.github.Tag)
	case prop == "text-underline-offset" || prop == "text-decoration-style":
		return !underlined(gh) && !underlined(mv)
	case prop == "color":
		// 読めている画像の文字の色は見えない（GitHub は画像をリンクで包み、リンクの色を継ぐ）。読めない画像は部品で別に出る
		return p.github.Tag == "img" && p.markview.Tag == "img"
	}
	return false
}

func zeroWidth(v string) bool { return v == "" || v == "0px" }

func underlined(style map[string]string) bool {
	return strings.Contains(style["text-decoration-line"], "underline")
}

// fontList は書体の並びを比べられる形にする（引用符と空白をならす）。github なら unloadedFonts を除く。
func fontList(value string, github bool) string {
	var names []string
	for _, name := range strings.Split(value, ",") {
		name = strings.Trim(strings.TrimSpace(name), `"'`)
		if github && slices.Contains(unloadedFonts, name) {
			continue
		}
		names = append(names, name)
	}
	return strings.Join(names, ",")
}

// sizeDiffs は対応した要素の、幅と高さの違いを返す（sizeTolerance を超えるものだけ）。
func sizeDiffs(p pairing) []difference {
	var out []difference
	for _, s := range []struct {
		prop   string
		gh, mv float64
	}{
		{"width", p.github.Box.Width, p.markview.Box.Width},
		{"height", p.github.Box.Height, p.markview.Box.Height},
	} {
		if math.Abs(s.gh-s.mv) > sizeTolerance {
			d := difference{pairing: p, prop: s.prop}
			d.kind = sizeDiffers
			out = append(out, d)
		}
	}
	return out
}
