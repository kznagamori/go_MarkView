package main

import "slices"

// 図の中のリンクの文字が読めることの検査（UT-835 のケース 34〜40。MD-092, DSP-275 / IMP-231, IMP-236。BUG-241。4.331.0）。
//
// 処理系は、PlantUML の [[URL 文字]] と、ガントの URL を付けた項目の名前を、明暗にも見た目の設定にも従わない決まった色で書く。
// **替えすぎも落とす**——明暗だけを見て替えると、書き手が明るい色に塗った箱の中で、読めていた青が読めなくなる。

// 処理系の書く色と、替えた後の色。**人が書いたリテラルにする**（UT-031）。
const (
	pumlLinkColor  = "#0000ff"
	pumlLinkBright = "#79c0ff"
	ganttLinkColor = "#003163"
)

// リンクを持つ図の名前と原文。検査が文字で探すので、リンクの文字は link で終わらせる。
const (
	linkPlantUML  = "リンクのある PlantUML"
	linkGantt     = "リンクのあるガント"
	linkOnlyGantt = "リンクだけのガント"

	linkPlantUMLSource = "@startuml\nclass Box {\n  [[https://example.com/smoke-field field link]]\n}\nclass Painted " + ownBox +
		" {\n  [[https://example.com/smoke-painted painted link]]\n}\nBox --> Painted : [[https://example.com/smoke-arrow arrow link]]\n" +
		"note right of Box : [[https://example.com/smoke-note note link]]\n@enduml"
	linkGanttSource = "gantt\n  dateFormat YYYY-MM-DD\n  section One\n" +
		"  Normal link :a1, 2026-01-01, 20d\n  Normal plain :a2, 2026-01-01, 20d\n" +
		"  Active link :active, a3, 2026-01-01, 20d\n  Active plain :active, a4, 2026-01-01, 20d\n" +
		"  Done link :done, a5, 2026-01-01, 20d\n  Done plain :done, a6, 2026-01-01, 20d\n" +
		"  Crit link :crit, a7, 2026-01-01, 20d\n  Crit plain :crit, a8, 2026-01-01, 20d\n" +
		"  Outside of the bar link :a9, 2026-01-01, 1d\n  Outside of the bar plain :a10, 2026-01-01, 1d\n" +
		"  click a1 href \"https://example.com/smoke-g1\"\n  click a3 href \"https://example.com/smoke-g3\"\n" +
		"  click a5 href \"https://example.com/smoke-g5\"\n  click a7 href \"https://example.com/smoke-g7\"\n" +
		"  click a9 href \"https://example.com/smoke-g9\""
	linkOnlyGanttSource = "gantt\n  dateFormat YYYY-MM-DD\n  section One\n" +
		"  Normal link :b1, 2026-01-01, 20d\n  Done link :done, b2, 2026-01-01, 20d\n" +
		"  click b1 href \"https://example.com/smoke-h1\"\n  click b2 href \"https://example.com/smoke-h2\""
)

// ganttKinds は、リンクのあるガントの、項目の種類（名前は「<種類> link」と「<種類> plain」）。
var ganttKinds = []string{"Normal", "Active", "Done", "Crit", "Outside of the bar"}

// linkColors は、リンクを持つ図の、リンクの文字の色を見る。
func (j *styleJudge) linkColors(stage styleStage, d styleDiagram, f styleFigure) {
	find := func(text string) (styleText, bool) {
		i := slices.IndexFunc(f.Texts, func(t styleText) bool { return t.Text == text })
		if i < 0 {
			j.add(stage.Name, d.Name, "文字 %q が無い（検査が何も見ていない）", text)
			return styleText{}, false
		}
		return f.Texts[i], true
	}
	check := func(link styleText, want string) {
		if link.Color != want {
			j.add(stage.Name, d.Name, "リンクの文字 %q が %s（%s を期待。地は %s。MD-092, DSP-275）", link.Text, link.Color, want, link.Ground)
		}
		if ratio := contrast(link.Color, link.Ground); ratio < minContrast {
			j.add(stage.Name, d.Name, "リンクの文字 %q が読めない（文字 %s・地 %s。コントラスト比 %.1f。MD-092）", link.Text, link.Color, link.Ground, ratio)
		}
	}

	if d.Lang == "plantuml" {
		for _, text := range []string{"field link", "note link", "arrow link", "painted link"} {
			if link, ok := find(text); ok {
				check(link, wantPlantUMLLink(stage, text))
			}
		}
		return
	}

	github := stage.MermaidTheme == "github"
	if d.Name == linkOnlyGantt {
		for _, text := range []string{"Normal link", "Done link"} {
			link, ok := find(text)
			switch {
			case !ok:
			case github || !stage.Dark:
				if link.Color != ganttLinkColor {
					j.add(stage.Name, d.Name, "リンクの文字 %q が %s（%s のままを期待。MD-092）", text, link.Color, ganttLinkColor)
				}
			default: // 写す元の項目が無くても、読める色になる
				check(link, link.Color)
			}
		}
		return
	}
	for _, kind := range ganttKinds {
		link, ok := find(kind + " link")
		plain, plainOK := find(kind + " plain")
		switch {
		case !ok || !plainOK:
		case github: // GitHub の見た目では変えない（Dark では読めないまま。MD-092）
			if link.Color != ganttLinkColor {
				j.add(stage.Name, d.Name, "リンクの文字 %q が %s（GitHub の見た目では %s のままを期待。MD-092）", link.Text, link.Color, ganttLinkColor)
			}
		case stage.Dark || kind == "Crit" && stage.MermaidTheme != "mono": // Light の赤い帯の上も、紺では読みにくい
			check(link, plain.Color)
		default:
			check(link, ganttLinkColor)
		}
	}
}

// wantPlantUMLLink は、PlantUML のリンクの文字の、期待する色。
func wantPlantUMLLink(stage styleStage, text string) string {
	switch {
	case text == "painted link": // 書き手が明るい色に塗った箱の中は、どの設定でも青のまま読める
		return pumlLinkColor
	case stage.PlantUMLTheme == "classic": // Dark でも白い地に描く
		return pumlLinkColor
	case stage.Dark:
		return pumlLinkBright
	case stage.PlantUMLColor == "midnight" && text != "arrow link": // Light でも、箱と note の地が濃い
		return pumlLinkBright
	}
	return pumlLinkColor
}
