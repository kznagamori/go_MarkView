package main

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 図の見た目の設定の判定（FR-073, MD-092, DSP-275, UT-835。4.172.0）。**空なら合格。**
//
// 2 つの見方をする。(1) 選んだ色が、表（stylePalette）のとおりに、箱の地・枠・線・文字へ出ているか。表に無い色が 1 つでも
// 混ざれば落とす（値を渡し忘れた部品を見つける）。(2) **図の中の文字が、その真下の地の上で読めるか**（コントラスト比）。
// 色がすべて表の値でも、濃い箱の地の上に「箱の外の文字」が乗れば読めない。

// minContrast は、文字とその下の地のコントラスト比の下限（UT-835 のケース 22。Claude の案）。
const minContrast = 3.0

// 選んだ色のほかに、図に現れてよい色。
const (
	edgeLabelLight = "#ffffff" // Mermaid の線のラベルの下敷き（箱に数えない）
	edgeLabelDark  = "#13141f"
	pumlDarkPage   = "#1b1b1b" // PlantUML の Dark の、パッケージなどの入れ物の地（処理系の既定。文字は読める）
)

// waveMono は WaveDrom の Mono の、波形の線とデータのマス 3〜5 の灰色（DSP-275）。
var waveMono = map[bool][]string{
	false: {"#606060", "#eaeaea", "#d7d7d7", "#c0c0c0"},
	true:  {"#c9d1d9", "#1c2128", "#2d333b", "#373e47"},
}

func checkStyle(_ renderer.Result, _ goVisible, got report) []string {
	return append(checkCommon(got), checkDiagramStyle(got.Style)...)
}

// styleJudge は、失敗を段と図の名前を付けて貯める。
type styleJudge struct{ failures []string }

func (j *styleJudge) add(stage, figure, format string, args ...any) {
	j.failures = append(j.failures, fmt.Sprintf("図の見た目 [%s] %s: %s", stage, figure, fmt.Sprintf(format, args...)))
}

// checkDiagramStyle は、設定を替えながら描いた図の事実を判定する（UT-835）。
func checkDiagramStyle(got styleReport) []string {
	if !got.Imported {
		return []string{"図の見た目: " + got.Error}
	}
	if got.Error != "" {
		return []string{"図の見た目: 描き直しの途中で止まった: " + got.Error}
	}
	stages := styleStages()
	if len(got.Stages) != len(stages) {
		return []string{fmt.Sprintf("図の見た目: 設定の段が %d 個（%d 個を期待）", len(got.Stages), len(stages))}
	}

	j := &styleJudge{}
	byName := map[string][]styleFigure{}
	for i, stage := range stages {
		figures := got.Stages[i].Figures
		if got.Stages[i].Name != stage.Name || len(figures) != len(styleDiagrams) {
			return []string{fmt.Sprintf("図の見た目: %d 段目が %q で図が %d 個（%q で %d 個を期待）",
				i, got.Stages[i].Name, len(figures), stage.Name, len(styleDiagrams))}
		}
		if !j.drawn(stage, figures) {
			return j.failures // 描けていない図の色を見ても、本当の原因が埋もれる
		}
		byName[stage.Name] = figures
	}

	for _, stage := range stages {
		if stage.View {
			continue // GitHub view は、github の段と比べる相手
		}
		for i, d := range styleDiagrams {
			j.figure(stage, d, byName[stage.Name][i])
		}
	}
	for _, dark := range []bool{false, true} {
		j.compare(dark, byName)
	}
	return j.failures
}

// drawn は、どの図も描けているかを見る（UT-835 のケース 21）。GitHub view の間は Mermaid だけが見える（FR-072）。
func (j *styleJudge) drawn(stage styleStage, figures []styleFigure) bool {
	ok := true
	for i, d := range styleDiagrams {
		if stage.View && d.Lang != "mermaid" {
			continue
		}
		if f := figures[i]; f.SVG != 1 || f.Error != "" {
			j.add(stage.Name, d.Name, "描けていない（SVG %d 個。理由: %s）", f.SVG, orNone(f.Error))
			ok = false
		}
	}
	return ok
}

func orNone(s string) string {
	if s == "" {
		return "無し"
	}
	return s
}

// figure は、1 つの段の 1 つの図を見る。
func (j *styleJudge) figure(stage styleStage, d styleDiagram, f styleFigure) {
	colors, colored := stylePalette[stage.Name]
	mono := strings.HasSuffix(stage.Name, "/"+stageMono)

	// 見た目の指定を差し込んでも、図の種類は変わらない（UT-835 のケース 24。BUG-103。4.173.0）
	if problem := lifelineProblem(f.Words, d.Lifelines); problem != "" {
		j.add(stage.Name, d.Name, "%s", problem)
	}

	if d.Solid && colored {
		j.solids(stage, d, f, colors.Box, colors.Line)
	} else if d.Solid && mono {
		j.solids(stage, d, f, styleMonoInk[stage.Dark][0], styleMonoInk[stage.Dark][1])
	}

	switch d.Role {
	case roleBox:
		if colored {
			j.palette(stage, d, f, colors)
		}
		if colored && d.Name == clickFlow {
			j.clickLabels(stage, d, f, colors.Box)
		}
	case roleChart:
		if d.Name == "pie" && (colored || mono) {
			j.slices(stage, d, f)
		}
		if d.Name == "pie" && mono {
			for _, c := range styleGrays[stage.Dark] {
				var alphas []int
				for _, box := range f.Boxes {
					if box.Fill == c {
						alphas = append(alphas, box.Alpha)
					}
				}
				// 円と凡例の見本の両方が、透けずに決めた色であること（円だけが透けると、見本と違う濃さになる）
				if len(alphas) == 0 || slices.Min(alphas) < 100 {
					j.add(stage.Name, d.Name, "項目の灰色 %s が無いか、塗りが透けている（%v。DSP-275）", c, alphas)
				}
			}
		}
	case roleOwn:
		if colored {
			for _, c := range []string{colors.Box, colors.Border, colors.Line, colors.Inner, colors.Outer} {
				if slices.Contains(f.colors(), c) {
					j.add(stage.Name, d.Name, "図が自分で見た目を書いているのに、選んだ色 %s が混ざっている（MD-092, FR-073）", c)
				}
			}
		}
	case rolePart:
		for _, c := range d.Own {
			if !slices.Contains(f.colors(), c) {
				j.add(stage.Name, d.Name, "図が書いた色 %s が無い（原文の指定がいつも勝つ。MD-092）", c)
			}
		}
		if colored && !slices.Contains(f.colors(), colors.Line) {
			j.add(stage.Name, d.Name, "部品だけに色を書いた図のほかの所に、選んだ色 %s が無い（MD-092）", colors.Line)
		}
	case roleLink:
		j.linkColors(stage, d, f)
	case roleError:
		if want := fmt.Sprintf("(line %d)", styleErrorLine); !strings.Contains(f.Words, want) {
			j.add(stage.Name, d.Name, "エラー図の行番号が原文のもの %q でない（差し込んだ行の分だけずれた。MD-092）", want)
		}
		if f.LightGround {
			j.add(stage.Name, d.Name, "エラー図に白い地が敷かれている（テーマのままの色で描き直す。IMP-236）")
		}
	}

	if mono && d.Role.followsSetting() {
		for _, c := range f.colors() {
			if vivid(c) {
				j.add(stage.Name, d.Name, "白黒のはずの図に、鮮やかな色 %s がある（MD-092）", c)
			}
		}
	}
	if mono && d.Group != groupNone {
		j.group(stage, d, f)
	}
	if colored && d.Lang == "mermaid" && d.Role.followsSetting() {
		j.container(stage, d, f, colors.Line)
	}
	if mono && d.Role == roleWaveReg {
		j.registers(stage, d, f)
	}
	if mono && (d.Role == roleWave || d.Role == roleWaveSkin) {
		for _, c := range waveMono[stage.Dark] {
			if !slices.Contains(f.colors(), c) {
				j.add(stage.Name, d.Name, "灰色 %s が無い（lowkey の形と、その置き換え。DSP-275, MD-088）", c)
			}
		}
	}

	// 文字が読めるか（UT-835 のケース 22・23）。自分で見た目を書いた図とエラー図などは除く——書いた人と処理系の選んだ色である
	if (colored || mono) && d.Role.followsSetting() {
		if len(f.Texts) == 0 {
			j.add(stage.Name, d.Name, "比べた文字が 1 つも無い（検査が何も見ていない）")
		}
		for _, text := range f.Texts {
			if ratio := contrast(text.Color, text.Ground); ratio < minContrast {
				j.add(stage.Name, d.Name, "文字 %q が読めない（文字 %s・地 %s。コントラスト比 %.1f。%.0f 以上を期待。DSP-275）",
					text.Text, text.Color, text.Ground, ratio, minContrast)
			}
		}
	}
}

// palette は、箱を持つ図が、選んだ色だけでできているかを見る（UT-835 のケース 1〜3・5・6・16）。
func (j *styleJudge) palette(stage styleStage, d styleDiagram, f styleFigure, c styleColors) {
	fills := []string{c.Box, c.Line, edgeLabelLight}
	strokes := []string{"", c.Border, c.Line, c.Box}
	if stage.Dark {
		fills[2] = edgeLabelDark
		if d.Lang == "plantuml" {
			fills = append(fills, pumlDarkPage)
		}
	}
	if stage.Name == "light/midnight" {
		fills, strokes = append(fills, styleContainer), append(strokes, styleContainer)
	} else if d.Group != groupNone {
		fills = append(fills, containerGround(stage))
	}
	add := func(what, color string) {
		j.add(stage.Name, d.Name, "%sに、選んだ色でない %s がある（渡していない値がある。IMP-235, IMP-236, DSP-275）", what, color)
	}

	seen := map[string]bool{}
	once := func(what, color string, allowed []string) {
		if key := what + color; !seen[key] && !slices.Contains(allowed, color) {
			seen[key] = true
			add(what, color)
		}
	}
	for _, box := range f.Boxes {
		once("箱の地", box.Fill, fills)
		once("箱の枠", box.Stroke, strokes)
	}
	for _, line := range f.Lines {
		once("線", line, []string{c.Border, c.Line})
	}
	for _, want := range []struct{ what, color string }{{"箱の地", c.Box}, {"箱の枠", c.Border}, {"線", c.Line}} {
		if !slices.Contains(f.colors(), want.color) {
			j.add(stage.Name, d.Name, "選んだ色の%s %s が、どこにも無い（設定が効いていない）", want.what, want.color)
		}
	}
	// 箱の地の上の文字は「箱の中」、線の色の丸の上の文字（シーケンス図の番号）は箱の地の色、それ以外の地の上の文字は
	// 「箱の外」の色（DSP-275）
	for _, text := range f.Texts {
		want, where := c.Outer, "箱の外"
		switch text.Ground {
		case c.Box:
			want, where = c.Inner, "箱の中"
		case c.Line:
			want, where = c.Box, "線の色の丸の上"
		}
		if text.Color != want {
			j.add(stage.Name, d.Name, "%sの文字 %q が %s（%s を期待。地は %s）", where, text.Text, text.Color, want, text.Ground)
		}
	}
}

// slices は、円グラフの項目の色が、どれも違うかを見る（UT-835 のケース 4・11）。**palette と逆を向く**——色分けの並びを、
// グラフにまで渡すと、項目がすべて同じ色になる。
func (j *styleJudge) slices(stage styleStage, d styleDiagram, f styleFigure) {
	var fills []string
	for _, box := range f.Boxes {
		if !slices.Contains(fills, box.Fill) {
			fills = append(fills, box.Fill)
		}
	}
	if len(fills) < 4 {
		j.add(stage.Name, d.Name, "4 つの項目の色が %d 種類しかない（%s。見分けられない。MD-092）", len(fills), strings.Join(fills, ", "))
	}
}

// solids は、塗りだけで形を見せる部品が、線の色で塗られているかを見る（UT-835 のケース 27。4.177.0）。**文字の検査では見つからない**
// ——箱の地の色で塗ると、fork の棒は地に溶け、開始の丸は白抜きになって意味が変わる。
func (j *styleJudge) solids(stage styleStage, d styleDiagram, f styleFigure, box, line string) {
	filled := false
	fork := strings.Contains(d.Source, "\nfork\n") // 状態の箱は、見出しの所を枠の見えない部品で塗るので、棒のある図だけを見る
	for _, b := range f.Boxes {
		filled = filled || b.Fill == line && b.Stroke == line
		if fork && b.Fill == box && (b.Stroke == "" || b.Stroke == box) { // 処理系は、棒の枠を塗りと同じ色で書く
			j.add(stage.Name, d.Name, "枠の見えない部品（fork の棒など）が、箱の地の色 %s で塗られている（地に溶ける。IMP-236）", box)
		}
	}
	if !filled {
		j.add(stage.Name, d.Name, "開始の丸が、線の色 %s で塗りつぶされていない（IMP-236）", line)
	}
}

// registers は、Mono のビットの配置で、欄の種類（type）の色が、どれも違う濃さの黒か白になっているかを見る（UT-835 のケース 25。
// 4.177.0）。1 つの灰色にまとめると、書いた人の付けた区別が消える。
func (j *styleJudge) registers(stage styleStage, d styleDiagram, f styleFigure) {
	ink := map[bool]string{false: "#000000", true: "#ffffff"}[stage.Dark]
	var grades []int
	for _, box := range f.Boxes {
		if box.Fill == ink && !slices.Contains(grades, box.Alpha) {
			grades = append(grades, box.Alpha)
		}
	}
	if len(grades) < styleRegTypes {
		j.add(stage.Name, d.Name, "欄の種類は %d つなのに、濃さが %d 通りしかない（%v。見分けられない。DSP-275）", styleRegTypes, len(grades), grades)
	}
}

// compare は、段どうしを比べる（明暗ごと）。
func (j *styleJudge) compare(dark bool, byName map[string][]styleFigure) {
	at := func(name string) []styleFigure { return byName[stageName(dark, name)] }
	label := func(name string) string { return stageName(dark, name) }

	for i, d := range styleDiagrams {
		none, classic, back := at(stageNone)[i], at(stageClassic)[i], at(stageBack)[i]

		// ケース 19: 色なしの Default に戻せば、はじめと同じになる
		if !sameColors(none, back) {
			j.add(label(stageBack), d.Name, "色なしの Default に戻しても、はじめの色と違う（前の設定が残っている）")
		}

		switch d.Role {
		case roleFixed:
			// ケース 26: 効かない図は、どの設定でもエラーにならず、元の見た目のまま
			for _, name := range append([]string{stageMono}, styleColorNames...) {
				if !sameColors(none, at(name)[i]) {
					j.add(label(name), d.Name, "処理系が見た目の指定を見ないはずの図が変わった（利用者向け文書の「効かない図」を見直す。MD-092）")
				}
			}
		case roleKept:
			// ケース 28: 設定を当てない図は、Classic でも、Default の色なしとまったく同じ（差し込んだ行も出ない）
			for _, name := range append([]string{stageMono, stageClassic}, styleColorNames...) {
				if f := at(name)[i]; !sameColors(none, f) || f.Words != none.Words || f.LightGround {
					j.add(label(name), d.Name, "設定を当てないはずの図が、Default の色なしと違う（MD-092）。図の中の文字は %.80q", f.Words)
				}
			}
		case roleOwn:
			// ケース 8: 図が自分で見た目を書いていれば、ほかの所は Default の色なしと同じ（github のときは見分けない）
			for _, name := range append([]string{stageMono, stageClassic}, styleColorNames...) {
				if !sameColors(none, at(name)[i]) {
					j.add(label(name), d.Name, "図が自分で見た目を書いているのに、Default の色なしと違う（書いた人の色と設定の色が混ざる。MD-092）")
				}
			}
		case roleBox, roleChart:
			// ケース 13（グラフも。自分で見た目を書いた図とエラー図だけを除く）: 資産の更新で classic や skin rose が無くなると、エラーを出さずに見た目だけが既定に戻る
			if sameColors(none, classic) {
				j.add(label(stageClassic), d.Name, "Classic の色が Default と同じ（classic のテーマか skin rose が効いていない）")
			}
		case roleWave:
			// ケース 18: lowkey の形は標準と同じ幅
			if w := at(stageMono)[i].Width; w != none.Width {
				j.add(label(stageMono), d.Name, "幅が %.0f（標準の形と同じ %.0f を期待）", w, none.Width)
			}
		case roleWaveSkin:
			if w := at(stageMono)[i].Width; w != none.Width || w == at(stageMono)[i-1].Width {
				j.add(label(stageMono), d.Name, "幅が %.0f（原文の指定した幅の形のまま %.0f を期待。MD-088）", w, none.Width)
			}
		}

		// ケース 14: PlantUML の Classic は、Dark でも Light と同じ色で描き、白い地を敷く（エラー図は figure が見る）
		if dark && d.Lang == "plantuml" && d.Role != roleError && d.Role != roleKept {
			if !sameColors(byName[stageName(false, stageClassic)][i], classic) {
				j.add(label(stageClassic), d.Name, "Dark の Classic の色が Light と違う（この見た目に暗い色の版は無い。MD-092）")
			}
			if !classic.LightGround {
				j.add(label(stageClassic), d.Name, "Dark の Classic に白い地の印が無い（線と文字が Dark の地に沈む。DSP-272）")
			}
		}

		// ケース 20: Mermaid の設定だけを替えたとき、ほかの種類の図を描き直さない
		if github := at(stageGitHub)[i]; d.Lang != "mermaid" && github.Holder != classic.Holder {
			j.add(label(stageGitHub), d.Name, "Mermaid の設定だけを替えたのに、描き直された（IMP-230, NFR-012）")
		}
	}

	// ケース 12: 設定の GitHub と、GitHub view の図が同じ（2 つの「GitHub」が別の見た目にならない。FR-073）
	github, view := at(stageGitHub)[0], at(stageView)[0]
	name := styleDiagrams[0].Name
	switch {
	case !sameColors(github, view):
		j.add(label(stageGitHub), name, "色が GitHub view の図と違う（FR-073, IMP-235）")
	case !reflect.DeepEqual(github.Shadows, view.Shadows):
		j.add(label(stageGitHub), name, "影 %v が GitHub view の図 %v と違う", github.Shadows, view.Shadows)
	case !reflect.DeepEqual(github.Tags, view.Tags):
		j.add(label(stageGitHub), name, "ラベルの中の要素 %v が GitHub view の図 %v と違う（許可リストの絞り込み。DSP-024）", github.Tags, view.Tags)
	case github.Height+frameSlack < githubMinFrame || math.Abs(github.Height-view.Height) > frameSlack:
		j.add(label(stageGitHub), name, "器の高さが %.0fpx（GitHub view の図は %.0fpx。最低 %dpx。DSP-024）", github.Height, view.Height, githubMinFrame)
	}
	if len(github.Shadows) == 0 {
		j.add(label(stageGitHub), name, "影が 1 つも無い（比べる検査が何も見ていない）")
	}
	j.linkFrames(dark, at)
}
