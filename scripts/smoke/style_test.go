package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// 図の見た目の設定の判定（UT-835。根拠: FR-073, MD-088, MD-092, FR-072, BR-054 / IMP-235, IMP-236, IMP-234, DSP-275。
// 4.172.0）。
//
// 合格する結果を組み立て、1 か所だけを変えて落ちることを見る。**組み立てる側の色も、判定の表とは別にリテラルで書く**——
// 表を使い回すと、表の値を取り違えたときに両方が一緒に変わる（UT-031）。

// testPalette は DSP-275 の 5 色（箱の地・箱の枠・線・箱の中の文字・箱の外の文字）。
var testPalette = map[string][5]string{
	"light/indigo": {"#eef2ff", "#4f46e5", "#6366f1", "#1e1b4b", "#1e1b4b"}, "dark/indigo": {"#23254a", "#8a8ff5", "#c7d2fe", "#e0e7ff", "#e0e7ff"},
	"light/emerald": {"#ecfdf5", "#059669", "#059669", "#064e3b", "#064e3b"}, "dark/emerald": {"#06281f", "#34d399", "#6ee7b7", "#d1fae5", "#d1fae5"},
	"light/rose": {"#fff1f2", "#e0095f", "#e11d48", "#881337", "#881337"}, "dark/rose": {"#3b0a1d", "#fb7185", "#fda4af", "#ffe4e6", "#ffe4e6"},
	"light/amber": {"#fffbeb", "#d97706", "#d97706", "#78350f", "#78350f"}, "dark/amber": {"#33210a", "#fbbf24", "#fcd34d", "#fef3c7", "#fef3c7"},
	"light/midnight": {"#0f172a", "#38bdf8", "#0284c7", "#f8fafc", "#0f172a"}, "dark/midnight": {"#0f172a", "#38bdf8", "#38bdf8", "#f8fafc", "#f8fafc"},
}

// canvasOf はページの地。
func canvasOf(dark bool) string {
	if dark {
		return "#0d1117"
	}
	return "#ffffff"
}

// boxFigure は、箱 1 つと線 1 本と、箱の中と外の文字を 1 つずつ持つ図。
func boxFigure(canvas string, c [5]string) styleFigure {
	return styleFigure{
		Boxes: []styleBox{{Fill: c[0], Alpha: 100, Stroke: c[1]}},
		Lines: []string{c[2]},
		Texts: []styleText{{Text: "in", Color: c[3], Ground: c[0], Base: "rect"}, {Text: "out", Color: c[4], Ground: canvas, Base: "canvas"}},
	}
}

// okStyle は、どの検査も通る結果を組み立てる。
func okStyle() styleReport {
	got := styleReport{Imported: true}
	holder := 0
	var before []string // 前の段の器
	for _, stage := range styleStages() {
		_, kind, _ := strings.Cut(stage.Name, "/")
		canvas := canvasOf(stage.Dark)
		base := [5]string{"#f0f1fe", "#6a6fdc", "#1f2240", "#1f2240", "#1f2240"} // Default の色なし
		classic := [5]string{"#ececff", "#9370db", "#333333", "#333333", "#333333"}
		mono := [5]string{"#ffffff", "#28253d", "#000000", "#28253d", "#28253d"}
		if stage.Dark {
			base = [5]string{"#16141f", "#8a8ff6", "#e8e9f7", "#e8e9f7", "#e8e9f7"}
			classic = [5]string{"#1f2020", "#cccccc", "#d3d3d3", "#cccccc", "#cccccc"}
			mono = [5]string{"#111113", "#ffffff", "#cccccc", "#e0dfdf", "#cccccc"}
		}

		result := styleStageResult{Name: stage.Name}
		for i, d := range styleDiagrams {
			colors := base
			switch kind {
			case stageMono:
				colors = mono
			case stageClassic, stageGitHub, stageView:
				colors = classic
			default:
				if v, ok := testPalette[stage.Name]; ok {
					colors = v
				}
			}
			f := boxFigure(canvas, colors)
			if kind == stageMono && d.Group != groupNone { // Mono の入れ物（ケース 29）。状態の入れ物の枠はテーマのまま
				group := styleBox{Fill: "#f6f8fa", Alpha: 100, Stroke: "#8c959f"}
				if stage.Dark {
					group = styleBox{Fill: "#161b22", Alpha: 100, Stroke: "#8b949e"}
				}
				if d.Name == "stateDiagram" {
					group.Stroke = colors[1]
				}
				f.Boxes = append(f.Boxes, group)
			}
			if _, colored := testPalette[stage.Name]; colored && d.Group != groupNone { // 色を選んだ図の入れ物（ケース 45）
				f.Boxes = append(f.Boxes, styleBox{Fill: testGrounds[stage.Name], Alpha: 100, Stroke: colors[2]})
			}

			switch d.Role {
			case roleChart:
				f.Boxes = nil
				fills := []string{"#9aa4ae", "#eaeef2", "#c4ccd4", "#7d8793"} // Mono の円グラフの灰色（Light）
				if stage.Dark {
					fills = []string{"#57606a", "#21262d", "#444c56", "#161b22"}
				}
				for _, fill := range fills {
					f.Boxes = append(f.Boxes, styleBox{Fill: fill, Alpha: 100, Stroke: "#000000"})
				}
				f.Texts = f.Texts[1:]
			case roleFixed, roleKept:
				f = boxFigure(canvas, base)
			case roleOwn:
				f = boxFigure(canvas, [5]string{ownBox, ownBorder, ownLine, "#1f2240", "#1f2240"})
			case rolePart:
				f.Boxes = append(f.Boxes, styleBox{Fill: ownBox, Alpha: 100, Stroke: ownBorder})
			case roleError:
				f = styleFigure{Words: "PlantUML version 1.2026.10\n[From textarea (line 3) ]\nSyntax Error?", Texts: []styleText{{Text: "x", Color: "#33ff02", Ground: canvas}}}
			case roleWave, roleWaveSkin:
				f = styleFigure{Width: 280, Lines: []string{"#888888"}, Texts: []styleText{{Text: "a", Color: "#000000", Ground: "#ffffff"}}}
				if stage.Dark {
					f.Texts[0] = styleText{Text: "a", Color: "#ffffff", Ground: canvas}
				}
				if d.Role == roleWaveSkin {
					f.Width = 160
				}
				cells := []string{"#000000", "#ffffb4", "#ffe0b9", "#b9e0ff"}
				if stage.WaveDromTheme == "mono" {
					cells = []string{"#606060", "#eaeaea", "#d7d7d7", "#c0c0c0"}
					if stage.Dark {
						cells = []string{"#c9d1d9", "#1c2128", "#2d333b", "#373e47"}
					}
				}
				for _, c := range cells[1:] {
					f.Boxes = append(f.Boxes, styleBox{Fill: c, Alpha: 100})
				}
				f.Lines = append(f.Lines, cells[0])
			case roleWaveReg:
				f = styleFigure{Width: 800, Texts: []styleText{{Text: "op", Color: "#000000", Ground: "#ffffff"}}}
				if stage.Dark {
					f.Texts[0] = styleText{Text: "op", Color: "#ebe8df", Ground: canvas}
				}
				for k, c := range []string{"#ff0000", "#aaff00", "#00ffd5", "#ffbf00", "#00ff19", "#006aff"} {
					box := styleBox{Fill: c, Alpha: 10}
					if stage.WaveDromTheme == "mono" {
						box = styleBox{Fill: map[bool]string{false: "#000000", true: "#ffffff"}[stage.Dark], Alpha: 5 + 6*k}
					}
					f.Boxes = append(f.Boxes, box)
				}
			}

			// PlantUML の Classic は、Dark でも Light と同じ色で、白い地の上に描く
			if d.Lang == "plantuml" && d.Role != roleError && d.Role != roleKept && stage.PlantUMLTheme == "classic" {
				f = boxFigure("#ffffff", [5]string{"#fefece", "#a80036", "#000000", "#000000", "#000000"})
				if d.Role == rolePart {
					f.Boxes = append(f.Boxes, styleBox{Fill: ownBox, Alpha: 100, Stroke: ownBorder})
				}
				f.LightGround = stage.Dark
			}
			// GitHub view の図と、設定の GitHub の図（Mermaid）
			if d.Lang == "mermaid" && (kind == stageGitHub || kind == stageView) {
				f.Shadows, f.Tags, f.Height = []string{"drop-shadow(rgb(185, 185, 185) 1px 2px 2px)"}, []string{"b", "div"}, 330
				f.Frames = okFrames(d.Name, stage.Dark)
			}

			if d.Solid { // 開始の丸
				ink := colors[2]
				if kind == stageMono {
					ink = map[bool]string{false: "#1f2328", true: "#e6edf3"}[stage.Dark]
				}
				if stage.PlantUMLTheme != "classic" {
					f.Boxes = append(f.Boxes, styleBox{Fill: ink, Alpha: 100, Stroke: ink})
				}
			}
			f.Kind, f.SVG = d.Lang, 1
			if d.Role == roleLink {
				f.Texts = okLinkTexts(d.Name, stage)
			}
			if d.Name == clickFlow {
				f.Texts = okClickTexts(f.Texts[0], f.Texts[1])
			}
			if len(d.Lifelines) > 0 {
				f.Words = strings.Join(slices.Concat(d.Lifelines, d.Lifelines), " ") // シーケンス図の、上と下の名前の箱
			}
			if stage.View && d.Lang != "mermaid" {
				f = styleFigure{Kind: d.Lang} // GitHub view の間は見えない
			}
			// 描き直した図の器は新しくなる。Mermaid だけを替えた github の段では、ほかの種類は前のまま
			if kind == stageGitHub && d.Lang != "mermaid" {
				f.Holder = before[i]
			} else {
				holder++
				f.Holder = fmt.Sprint(holder)
			}
			result.Figures = append(result.Figures, f)
		}
		before = before[:0]
		for _, f := range result.Figures {
			before = append(before, f.Holder)
		}
		got.Stages = append(got.Stages, result)
	}
	return got
}

// figureAt は、段と図の名前で、組み立てた結果の中の図を返す（書き換えてよい）。
func figureAt(t *testing.T, got *styleReport, stage, name string) *styleFigure {
	t.Helper()

	i := slices.IndexFunc(styleDiagrams, func(d styleDiagram) bool { return d.Name == name })
	for s := range got.Stages {
		if got.Stages[s].Name == stage && i >= 0 {
			return &got.Stages[s].Figures[i]
		}
	}
	t.Fatalf("前提: 段 %q か図 %q が無い", stage, name)
	return nil
}

// TestCheckDiagramStyle は、図の見た目の判定を検証する（UT-835）。
func TestCheckDiagramStyle(t *testing.T) {
	t.Run("1・7・9・12・14・17・18 合格", func(t *testing.T) {
		if got := checkDiagramStyle(okStyle()); len(got) != 0 {
			t.Errorf("失敗 = %q, want 無し", got)
		}
	})

	const (
		seq    = "sequenceDiagram"
		class  = "classDiagram"
		puml   = "PlantUML のシーケンス図"
		errFig = "誤りのある図"
		wave   = "WaveDrom（形の指定なし）"
		narrow = "WaveDrom（narrow）"
		reg    = "WaveDrom（ビットの配置）"
	)
	tests := []struct {
		name        string
		stage, figs string
		mutate      func(f *styleFigure)
		want        string // 失敗の文に含まれる語
	}{
		{"2 箱の地が既定のまま", "light/indigo", "flowchart", func(f *styleFigure) {
			f.Boxes[0].Fill, f.Texts[0].Ground = "#f0f1fe", "#f0f1fe"
		}, "#f0f1fe"},
		{"2 枠だけが既定の色", "light/indigo", "flowchart", func(f *styleFigure) { f.Boxes[0].Stroke = "#6a6fdc" }, "#6a6fdc"},
		{"2 線だけが既定の色", "light/indigo", "flowchart", func(f *styleFigure) { f.Lines[0] = "#1f2240" }, "#1f2240"},
		{"3 シーケンス図の 2 人目の箱", "light/indigo", seq, func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#f0fdfa", Alpha: 100, Stroke: "#4f46e5"})
		}, "#f0fdfa"},
		{"3 黄色のままの Note", "light/indigo", seq, func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#fff5ad", Alpha: 100, Stroke: "#4f46e5"})
		}, "#fff5ad"},
		{"3 クラス図の 2 つ目の箱", "dark/indigo", class, func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#1e1a2e", Alpha: 100, Stroke: "#8a8ff5"})
		}, "#1e1a2e"},
		{"4 円グラフの項目が同じ色", "light/rose", "pie", func(f *styleFigure) { f.Boxes[1].Fill = f.Boxes[0].Fill }, "見分けられない"},
		{"5 Dark に Light の値", "dark/rose", "flowchart", func(f *styleFigure) {
			*f = withFacts(*f, boxFigure("#0d1117", testPalette["light/rose"]))
		}, "#fff1f2"},
		{"5 Midnight は線と箱の外の文字で見分ける", "dark/midnight", "flowchart", func(f *styleFigure) {
			*f = withFacts(*f, boxFigure("#0d1117", testPalette["light/midnight"]))
		}, "#0284c7"},
		{"6 箱の中の文字が箱の地と同じ色", "light/midnight", class, func(f *styleFigure) { f.Texts[0].Color = "#0f172a" }, "読めない"},
		{"7 選んだ色が 1 つでもある", "light/emerald", "theme: forest", func(f *styleFigure) { f.Boxes[0].Fill = "#ecfdf5" }, "混ざっている"},
		{"8 Classic の設定で classic の色", "light/classic", "themeVariables", func(f *styleFigure) { f.Texts[0].Color = "#333333" }, "Default の色なしと違う"},
		{"8 Mono の設定で redux の色", "dark/mono", "themeVariables", func(f *styleFigure) { f.Texts[0].Color = "#e0dfdf" }, "Default の色なしと違う"},
		{"9 書いた色が無い", "light/indigo", "classDef", func(f *styleFigure) { f.Boxes = f.Boxes[:1] }, ownBox},
		{"9 ほかの所に選んだ色が無い", "light/indigo", "classDef", func(f *styleFigure) { f.Lines = nil }, "#6366f1"},
		{"10 Mono に鮮やかな色", "light/mono", "erDiagram", func(f *styleFigure) { f.Boxes[0].Stroke = "#6a6fdc" }, "鮮やかな色"},
		{"10 WaveDrom の Mono に元の色", "light/mono", wave, func(f *styleFigure) { f.Boxes[0].Fill = "#ffffb4" }, "鮮やかな色"},
		{"10 WaveDrom の Mono に信号の名前の青", "light/mono", wave, func(f *styleFigure) {
			f.Texts = append(f.Texts, styleText{Text: "clk", Color: "#0041c4", Ground: "#ffffff"})
		}, "#0041c4"},
		{"10 WaveDrom の Mono に矢印の青（Dark）", "dark/mono", wave, func(f *styleFigure) { f.Lines = append(f.Lines, "#58a6ff") }, "#58a6ff"},
		{"11 決めた灰色でない", "light/mono", "pie", func(f *styleFigure) { f.Boxes[0].Fill = "#57606a" }, "#9aa4ae"},
		{"11 塗りが透けている（凡例の見本と違う濃さになる）", "dark/mono", "pie", func(f *styleFigure) { f.Boxes[0].Alpha = 70 }, "透けている"},
		{"11 Mono の円グラフ（Light）", "light/mono", "pie", func(f *styleFigure) { f.Boxes[1].Fill = f.Boxes[0].Fill }, "見分けられない"},
		{"11 Mono の円グラフ（Dark）", "dark/mono", "pie", func(f *styleFigure) { f.Boxes[3].Fill = f.Boxes[2].Fill }, "見分けられない"},
		{"12 GitHub と GitHub view の色が違う", "dark/github", "flowchart", func(f *styleFigure) { f.Boxes[0].Fill = "#222222" }, "GitHub view の図と違う"},
		{"12 影が違う", "light/github", "flowchart", func(f *styleFigure) { f.Shadows = nil }, "影"},
		{"12 線のラベルの箱の枠が残る", "light/github", "flowchart", func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#e8e8e8", Alpha: 50, Stroke: "#333333"})
		}, "GitHub view の図と違う"},
		{"12 器が低い", "light/github", "flowchart", func(f *styleFigure) { f.Height = 120 }, "器の高さ"},
		{"12 ラベルの中の要素が違う", "light/github", "flowchart", func(f *styleFigure) { f.Tags = []string{"b", "div", "u"} }, "ラベルの中の要素"},
		{"14 Dark の Classic が Dark の色", "dark/classic", puml, func(f *styleFigure) { f.Boxes[0].Fill = "#2e2e2e" }, "Light と違う"},
		{"14 白い地の印が無い", "dark/classic", puml, func(f *styleFigure) { f.LightGround = false }, "白い地の印が無い"},
		{"14 エラー図に白い地の印", "dark/classic", errFig, func(f *styleFigure) { f.LightGround = true }, "エラー図に白い地"},
		{"15 選んだ色が skinparam に勝つ", "light/amber", "skinparam の図", func(f *styleFigure) { f.Boxes = f.Boxes[:1] }, ownBox},
		{"24 色を当てたシーケンス図が、前のクラス図の種類で描かれる", "light/rose", "@startuml を省いたブロック", func(f *styleFigure) {
			f.Words = "CAliceCBobno start linereply"
		}, "シーケンス図になっていない"},
		{"16 @startuml を省いたブロックに効かない", "light/rose", "@startuml を省いたブロック", func(f *styleFigure) {
			*f = withFacts(*f, boxFigure("#ffffff", [5]string{"#e2e2f0", "#181818", "#181818", "#000000", "#000000"}))
		}, "#e2e2f0"},
		{"17 エラー図の行番号がずれる", "light/indigo", errFig, func(f *styleFigure) {
			f.Words = strings.Replace(f.Words, "(line 3)", "(line 18)", 1)
		}, "行番号"},
		{"18 narrow が lowkey の幅になる", "light/mono", narrow, func(f *styleFigure) { f.Width = 280 }, "幅の形のまま"},
		{"18 灰色の置き換えが無い", "dark/mono", narrow, func(f *styleFigure) { f.Boxes[1].Fill = "#333333" }, "#2d333b"},
		{"19 前の設定が残る", "light/default-again", "flowchart", func(f *styleFigure) { f.Boxes[0].Stroke = "#e0095f" }, "前の設定が残っている"},
		{"20 PlantUML まで描き直す", "dark/github", puml, func(f *styleFigure) { f.Holder = "9999" }, "描き直された"},
		{"21 図が無い", "light/amber", seq, func(f *styleFigure) { f.SVG = 0 }, "描けていない"},
		{"21 理由の行がある", "light/amber", puml, func(f *styleFigure) { f.Error = "Failed to render." }, "描けていない"},
		{"22 読めない文字", "light/midnight", seq, func(f *styleFigure) {
			f.Texts = append(f.Texts, styleText{Text: "Bob", Color: "#f8fafc", Ground: "#ffffff", Base: "canvas"})
		}, "Bob"},
		{"22 線の色の丸の上の番号が、丸と見分けられない", "light/amber", seq, func(f *styleFigure) {
			f.Texts = append(f.Texts, styleText{Text: "1", Color: "#2688f9", Ground: "#d97706", Base: "circle"})
		}, "線の色の丸の上"},
		{"27 開始の丸が白抜き", "light/indigo", "PlantUML の状態遷移図", func(f *styleFigure) { f.Boxes = f.Boxes[:1] }, "塗りつぶされていない"},
		{"27 fork の棒が地に溶ける", "dark/mono", "PlantUML のアクティビティ図", func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#0d1117", Alpha: 100, Stroke: "#0d1117"})
		}, "地に溶ける"},
		{"27 棒に枠が無い", "light/rose", "PlantUML のアクティビティ図", func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#fff1f2", Alpha: 100})
		}, "地に溶ける"},
		{"28 !theme の図に選んだ色", "light/rose", "!theme の図", func(f *styleFigure) { f.Boxes[0].Fill = "#fff1f2" }, "設定を当てないはず"},
		{"28 !theme の図に Classic の白い地", "dark/classic", "!theme の図", func(f *styleFigure) { f.LightGround = true }, "設定を当てないはず"},
		{"28 差し込んだ行が文字として出る", "dark/mono", "creole の図", func(f *styleFigure) { f.Words = "<style>root {" + f.Words }, "<style>root"},
		{"28 中身の無い図が空になる", "light/indigo", "中身の無い図", func(f *styleFigure) { *f = styleFigure{Kind: f.Kind, SVG: 1, Holder: f.Holder} }, "設定を当てないはず"},
		{"26 効かないはずの図に色が付く", "dark/indigo", "PlantUML の salt", func(f *styleFigure) { f.Boxes[0].Fill = "#23254a" }, "見た目の指定を見ないはず"},
		{"14 効かない図も、Dark の Classic では白い地", "dark/classic", "PlantUML の salt", func(f *styleFigure) { f.LightGround = false }, "白い地の印が無い"},
		{"25 欄の種類が 1 つの灰色になる", "dark/mono", reg, func(f *styleFigure) {
			for i := range f.Boxes {
				f.Boxes[i].Alpha = 20
			}
		}, "濃さが 1 通り"},
		{"25 欄に元の色が残る", "light/mono", reg, func(f *styleFigure) { f.Boxes[2] = styleBox{Fill: "#00ffd5", Alpha: 10} }, "#00ffd5"},
		{"29 サブグラフの地がテーマの紫のまま", "dark/mono", "flowchart", func(f *styleFigure) { f.Boxes[len(f.Boxes)-1].Fill = "#1e1a2e" }, "入れ物の地 #161b22"},
		{"29 名前空間の枠がテーマの紫のまま", "light/mono", class, func(f *styleFigure) { f.Boxes[len(f.Boxes)-1].Stroke = "#bdbccc" }, "入れ物の枠 #8c959f"},
		{"29 灰色の枠があるのは、名前空間ではない箱", "light/mono", class, func(f *styleFigure) {
			f.Boxes[len(f.Boxes)-1].Stroke, f.Boxes[0].Stroke = "#bdbccc", "#8c959f"
		}, "入れ物の枠 #8c959f"},
		{"29 入れ子を持つ状態の地に Dark の値", "light/mono", "stateDiagram", func(f *styleFigure) { f.Boxes[len(f.Boxes)-1].Fill = "#161b22" }, "入れ物の地 #f6f8fa"},
		{"29 入れ子の中の状態の地だけがテーマの紫のまま", "dark/mono", "stateDiagram", func(f *styleFigure) {
			f.Boxes = append(f.Boxes, styleBox{Fill: "#16141f", Alpha: 100, Stroke: "#ffffff"})
		}, "テーマの紫がかった #16141f"},
		{"22 Mono のグラフの読めない文字", "dark/mono", "pie", func(f *styleFigure) {
			f.Texts = append(f.Texts, styleText{Text: "40%", Color: "#cccccc", Ground: "#91979f", Base: "path"})
		}, "40%"},
		{"23 比べた文字が無い", "light/mono", "xychart", func(f *styleFigure) { f.Texts = nil }, "1 つも無い"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okStyle()
			tt.mutate(figureAt(t, &got, tt.stage, tt.figs))
			failures := checkDiagramStyle(got)
			if len(failures) == 0 {
				t.Fatal("失敗が無い")
			}
			if joined := strings.Join(failures, "\n"); !strings.Contains(joined, tt.want) || !strings.Contains(joined, tt.stage) || !strings.Contains(joined, tt.figs) {
				t.Errorf("失敗 = %s\nwant 段 %q・図 %q と %q を挙げること", joined, tt.stage, tt.figs, tt.want)
			}
			for _, f := range failures {
				if !strings.Contains(f, tt.figs) {
					t.Errorf("変えていない図まで落ちた: %s", f)
				}
			}
		})
	}

	t.Run("13 Classic の色が Default と同じ", func(t *testing.T) {
		// グラフも見る（色で項目を見分ける図だけが、黙って既定に戻ることもある）
		for _, name := range []string{"flowchart", "pie"} {
			got := okStyle()
			*figureAt(t, &got, "light/classic", name) = *figureAt(t, &got, "light/default", name)
			if failures := checkDiagramStyle(got); len(failures) != 1 || !strings.Contains(failures[0], name+": Classic の色が Default と同じ") {
				t.Errorf("%s: 失敗 = %q, want Classic の 1 件", name, failures)
			}
		}
	})

	t.Run("21 段か図が足りない・途中で止まった・未実装", func(t *testing.T) {
		missing := okStyle()
		missing.Stages = missing.Stages[1:]
		short := okStyle()
		short.Stages[3].Figures = short.Stages[3].Figures[1:]
		stopped := okStyle()
		stopped.Error = "boom"
		for name, got := range map[string]styleReport{
			"段が足りない": missing, "図が足りない": short, "途中で止まった": stopped, "未実装": {Error: "lazy.js に switchDiagramStyle がない"},
		} {
			if failures := checkDiagramStyle(got); len(failures) != 1 {
				t.Errorf("%s: 失敗 = %q, want 1 件", name, failures)
			}
		}
	})
}

// withFacts は、描けている図の、色の事実だけを差し替える。
func withFacts(f, facts styleFigure) styleFigure {
	f.Boxes, f.Lines, f.Texts = facts.Boxes, facts.Lines, facts.Texts
	return f
}

// TestContrast は、コントラスト比の計算を、よく知られた値で確かめる（UT-835 のケース 22。WCAG 2.1）。
func TestContrast(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#ffffff", 1},
		{"#767676", "#ffffff", 4.54}, // AA の境目としてよく挙げられる灰色
		{"", "#ffffff", 1},           // 読めない色は、読めない文字として落とす
	} {
		if got := contrast(tt.a, tt.b); got < tt.want-0.01 || got > tt.want+0.01 {
			t.Errorf("contrast(%q, %q) = %.2f, want %.2f", tt.a, tt.b, got, tt.want)
		}
	}
}
