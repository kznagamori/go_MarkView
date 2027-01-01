// GitHub view の切り替えの判定に対するテスト（UT-826）。
//
// **入れた時点と切った後を、必ず両方見る**（UT-826 の IMPORTANT）。入れた時点だけなら、切っても図が戻らない実装が
// 通る。
package main

import (
	"strings"
	"testing"
)

// githubTestLayout は小さな文書の、図のブロックの並び。
var githubTestLayout = refLayout{Blocks: []blockSpec{
	{Origin: originGFM, Kind: blockMermaid},                    // 0
	{Origin: originGFM, Kind: blockPlantUML},                   // 1
	{Origin: originGFM, Kind: blockPlantUML, Undrawable: true}, // 2 取り込み指令で拒んだもの
	{Origin: originGFM, Kind: blockWaveDrom},                   // 3
	{Origin: originGFM, Kind: blockWaveDrom, Undrawable: true}, // 4 式で書いたもの
	{Origin: originWrongKey, Kind: blockWaveDrom},              // 5 生 HTML で偽装したもの
}}

// 4 つの時点の位置。
const (
	firstOn = iota
	firstOff
	secondOn
	secondOff
)

// ブロックの位置（githubStage.Blocks の中）。
const (
	pumlView = iota
	pumlRejectedView
	waveView
	waveExpressionView
	waveFakeView
)

// githubStageOK は 1 つの時点の、正しい実装の結果を作る。
func githubStageOK(on bool, resources ...string) githubStage {
	// 生 HTML で偽装したブロックは、どちらの表示でも原文のまま出る。
	fake := sourceView{Block: 5, Kind: "wavedrom", Sources: 1}

	// 4.163.0: 裸の URL の広い範囲と、生 HTML で偽装したもの（どちらの表示でも変わらない）。
	a, b := rangeLink{"https://example.com/a", "https://example.com/a", "https://example.com/a"}, rangeLink{"https://example.com/b", "https://example.com/b", "https://example.com/b"}
	const wide = "https://example.com/aとhttps://example.com/bを見る"
	ranges := []linkRange{{Own: true, Text: wide, Links: []rangeLink{a, b}}, {Text: "fake wide range", Links: []rangeLink{{Text: "wide", Href: "https://example.com/wide"}}}}

	if on {
		ranges[0].Links = []rangeLink{{wide, "https://example.com/a%E3%81%A8https://example.com/b%E3%82%92%E8%A6%8B%E3%82%8B", wide}}
		return githubStage{
			On: true, Settled: true, ItemMarks: itemMarksOK(), ItemHeads: itemHeadsOK(true), Resources: resources, Links: ranges, Texts: githubTextsOK(true), OwnLines: ownLinesOK(true), TeX: mathTeXOK(true), Only: mathOnlyOK(true), NoLinks: noLinksOK(true), Markers: markerLinesOK(), Empties: emptyCodesOK(true), Headings: headingMathsOK(true), Spaces: mathSpacesOK(true), MathItems: mathItemsOK(true),
			Blocks: []sourceView{
				{Block: 1, Kind: "plantuml", Sources: 1},
				{Block: 2, Kind: "plantuml", Sources: 1},
				{Block: 3, Kind: "wavedrom", Sources: 1},
				{Block: 4, Kind: "wavedrom", Sources: 1},
				fake,
			},
			Math:    []mathView{{MathMLWidth: 60, MathMLHeight: 20}},
			Mermaid: []diagramBlock{{Block: 0, Head: "flowchart TD", SVG: 1, Width: 400, Height: 300, Text: 5, Nodes: []string{githubNode}, Shadows: []string{githubShade}, Filtered: 4, EdgeBoxes: []string{"none"}, Actors: 4, Linked: []linkedNode{githubLinked}, Tinted: []linkedNode{githubTinted}, shadowForms: shadowForms{SeeThrough: 1, Drops: []string{"1 2 2"}}}},
			// 4.160.0（UT-816 のケース 15〜17）
			Labels: []string{"div", "p", "span"}, Frames: []frameSize{{Holder: 300, SVG: 300}, {Holder: 180, SVG: 70}},
		}
	}

	return githubStage{
		Settled: true, ItemMarks: itemMarksOK(), ItemHeads: itemHeadsOK(false), Resources: resources, Links: ranges, Texts: githubTextsOK(false), OwnLines: ownLinesOK(false), TeX: mathTeXOK(false), Only: mathOnlyOK(false), NoLinks: noLinksOK(false), Markers: markerLinesOK(), Empties: emptyCodesOK(false), Headings: headingMathsOK(false), Spaces: mathSpacesOK(false), MathItems: mathItemsOK(false),
		Blocks: []sourceView{
			{Block: 1, Kind: "plantuml", Figures: 1},
			{Block: 2, Kind: "plantuml", Sources: 1, Reason: true},
			{Block: 3, Kind: "wavedrom", Figures: 1},
			{Block: 4, Kind: "wavedrom", Sources: 1, Reason: true},
			fake,
		},
		// **MathML の側は、KaTeX の CSS が 1 × 1 px に切り取って隠す**（ケース 14）。
		Math:    []mathView{{MathMLWidth: 1, MathMLHeight: 1, HTMLWidth: 60, HTMLHeight: 20}},
		Mermaid: []diagramBlock{{Block: 0, Head: "flowchart TD", SVG: 1, Width: 400, Height: 300, Text: 5, Nodes: []string{defaultNode}, Shadows: []string{defaultShade}, Filtered: 4, EdgeBoxes: []string{"rgb(31, 34, 64)"}, Actors: 4, ActorShadows: 4, Linked: []linkedNode{defaultLinked}, Tinted: []linkedNode{defaultTinted}, shadowForms: shadowForms{Copies: 4, SeeThrough: 1, Drops: []string{"4 4 0"}}}},
		Labels:  []string{"div", "p", "span", "u"}, Frames: []frameSize{{Holder: 300, SVG: 300}, {Holder: 70, SVG: 70}},
	}
}

// githubOK は 4 つの時点の、正しい実装の結果を作る（ケース 1・11・14・15）。資産は、1 回目に切ったときに読み込まれる。
func githubOK() githubReport {
	before := []string{"/vendor/mermaid/mermaid-max.esm.min.mjs", "/vendor/katex/katex.min.js"}
	after := append(append([]string{}, before...),
		"/vendor/plantuml/viz-global.js", "/vendor/plantuml/plantuml.js",
		"/vendor/json5/index.min.js", "/vendor/wavedrom/wavedrom.unpkg.min.js")

	return githubReport{Imported: true, Stages: []githubStage{
		githubStageOK(true, before...),
		githubStageOK(false, after...),
		githubStageOK(true, after...),
		githubStageOK(false, after...),
	}}
}

// TestCheckGitHubView は UT-826 の表を検証する。
func TestCheckGitHubView(t *testing.T) {
	type testCase struct {
		name   string
		mutate func(*githubReport)
		want   []string
	}

	// 1 つの時点の 1 つのブロックを差し替える。
	block := func(stage, index int, view sourceView) func(*githubReport) {
		return func(r *githubReport) {
			view.Block, view.Kind = r.Stages[stage].Blocks[index].Block, r.Stages[stage].Blocks[index].Kind
			r.Stages[stage].Blocks[index] = view
		}
	}

	math := func(stage int, view mathView) func(*githubReport) {
		return func(r *githubReport) { r.Stages[stage].Math[0] = view }
	}

	tests := []testCase{
		{
			name:   "3 入れた時点で PlantUML の図の器が見えていれば落ちる",
			mutate: block(firstOn, pumlView, sourceView{Sources: 1, Figures: 1}),
			want:   []string{"1 回目に入れた時点）: PlantUML の図の器が見えている"},
		},
		{
			name:   "3 入れた時点で WaveDrom の図の器が見えていれば落ちる",
			mutate: block(firstOn, waveView, sourceView{Sources: 1, Figures: 1}),
			want:   []string{"1 回目に入れた時点）: WaveDrom の図の器が見えている"},
		},
		{
			name:   "4 入れた時点で WaveDrom の原文も図も見えなければ落ちる（空白になっている）",
			mutate: block(firstOn, waveView, sourceView{}),
			want:   []string{"1 回目に入れた時点）: WaveDrom の原文が見えない"},
		},
		{
			name:   "5 入れた時点で、数式の HTML の側だけが見えていれば落ちる",
			mutate: math(firstOn, mathView{MathMLWidth: 1, MathMLHeight: 1, HTMLWidth: 60, HTMLHeight: 20}),
			want:   []string{"1 回目に入れた時点）: 数式の HTML の側"},
		},
		{
			name:   "5 入れた時点で、数式がどちらの側も見えなければ落ちる",
			mutate: math(firstOn, mathView{MathMLWidth: 1, MathMLHeight: 1}),
			want:   []string{"1 回目に入れた時点）: 数式がどちらの側も見えない"},
		},
		{
			name:   "5 入れた時点で、数式が両方の側で見えていれば落ちる",
			mutate: math(secondOn, mathView{MathMLWidth: 60, MathMLHeight: 20, HTMLWidth: 60, HTMLHeight: 20}),
			want:   []string{"2 回目に入れた時点）: 数式の HTML の側"},
		},
		{
			name:   "6 切った後に PlantUML の図が出なければ落ちる（原文が見えたまま）",
			mutate: block(firstOff, pumlView, sourceView{Sources: 1}),
			want:   []string{"1 回目に切った後）: PlantUML の図が見えない", "1 回目に切った後）: PlantUML の原文が見えたまま"},
		},
		{
			name:   "6 切った後に WaveDrom の図が出なければ落ちる",
			mutate: block(firstOff, waveView, sourceView{Sources: 1}),
			want:   []string{"1 回目に切った後）: WaveDrom の図が見えない", "1 回目に切った後）: WaveDrom の原文が見えたまま"},
		},
		{
			name:   "7 2 回目に入れた時点で、原文と図の両方が見えていれば落ちる（描き終えた器を隠していない）",
			mutate: block(secondOn, pumlView, sourceView{Sources: 1, Figures: 1}),
			want:   []string{"2 回目に入れた時点）: PlantUML の図の器が見えている"},
		},
		{
			name:   "7 2 回目に切った後に、原文と図の両方が見えていれば落ちる（作り直した原文を取り除いていない）",
			mutate: block(secondOff, waveView, sourceView{Sources: 1, Figures: 1}),
			want:   []string{"2 回目に切った後）: WaveDrom の原文が見えたまま"},
		},
		{
			// 原文が残っていると、切ったときの描画がもう一度描き、図が 2 つ並ぶ（仮の実装を壊して見つけた。4.135.0）。
			name:   "16 2 回目に切った後に、図が 2 つ見えていれば落ちる",
			mutate: block(secondOff, pumlView, sourceView{Figures: 2}),
			want:   []string{"2 回目に切った後）: PlantUML の図が 2 つ以上見えている"},
		},
		{
			name:   "16 2 回目に入れた時点で、原文が 2 つ見えていれば落ちる",
			mutate: block(secondOn, waveView, sourceView{Sources: 2}),
			want:   []string{"2 回目に入れた時点）: WaveDrom の原文が 2 つ以上見えている"},
		},
		{
			name: "8 切った後に、数式の MathML の側が見えたままなら落ちる",
			mutate: math(firstOff,
				mathView{MathMLWidth: 60, MathMLHeight: 20, HTMLWidth: 60, HTMLHeight: 20}),
			want: []string{"1 回目に切った後）: 数式の MathML の側"},
		},
		{
			name: "9 切った後の Mermaid の図が GitHub view の見た目のままなら落ちる（描き直していない）",
			mutate: func(r *githubReport) {
				r.Stages[firstOff].Mermaid = r.Stages[firstOn].Mermaid
			},
			want: []string{
				"1 回目に切った後）: flowchart TD: ノードの色が rgb(236, 236, 255)", "1 回目に切った後）: flowchart TD: 影の色が rgb(185, 185, 185)",
				"1 回目に切った後）: flowchart TD: 線のラベルの箱の枠が none", "1 回目に切った後）: flowchart TD: 登場人物の箱 4 個のうち 0 個にしか",
				"1 回目に切った後）: flowchart TD: URL を付けたノードの影の有無が false", "1 回目に切った後）: flowchart TD: URL を付けたノードの文字が rgb(9, 105, 218)",
				"1 回目に切った後）: flowchart TD: 書き手が色を決めたノードの文字が rgb(185, 28, 28)・下線 true",
				"1 回目に切った後）: 図形の写しで描いた影が 1 つも無い", "1 回目に切った後）: flowchart TD: 影のずれとぼかしが 1 2 2", // 影の描き方（4.314.0）
			},
		},
		{
			name: "9 入れた時点の Mermaid の図のノードが既定の表示の色なら落ちる（UT-816 を GitHub view として呼ぶ）",
			mutate: func(r *githubReport) {
				r.Stages[secondOn].Mermaid[0].Nodes = []string{defaultNode}
			},
			want: []string{"2 回目に入れた時点）: flowchart TD: ノードの色が rgb(240, 241, 254)"},
		},
		{
			// 17: GitHub view の設定で描くのはこの部だけ。look の検査は描けていない図を飛ばすので、別に見る（4.135.0）。
			name: "17 入れた時点で Mermaid の図が描けていなければ落ちる（理由の行がある）",
			mutate: func(r *githubReport) {
				r.Stages[firstOn].Mermaid[0] = diagramBlock{Block: 0, Head: "flowchart TD", Error: "Parse error"}
			},
			want: []string{"1 回目に入れた時点）: flowchart TD: Mermaid の図が描けていない"},
		},
		{
			name:   "17 切った後に Mermaid の図の大きさが 0 なら落ちる",
			mutate: func(r *githubReport) { r.Stages[secondOff].Mermaid[0].Height = 0 },
			want:   []string{"2 回目に切った後）: flowchart TD: Mermaid の図が描けていない"},
		},
		{
			name:   "17 Mermaid のブロックが 0 件なら落ちる",
			mutate: func(r *githubReport) { r.Stages[firstOff].Mermaid = nil },
			want:   []string{"1 回目に切った後）: Mermaid のブロックが 1 つも無い"},
		},
		{
			name: "10 PlantUML のブロックが 0 件なら落ちる（どの時点でも）",
			mutate: func(r *githubReport) {
				for i := range r.Stages {
					r.Stages[i].Blocks = r.Stages[i].Blocks[waveView:]
				}
			},
			want: []string{
				"1 回目に入れた時点）: PlantUML のブロックが 1 つも無い", "1 回目に切った後）: PlantUML のブロックが 1 つも無い",
				"2 回目に入れた時点）: PlantUML のブロックが 1 つも無い", "2 回目に切った後）: PlantUML のブロックが 1 つも無い",
			},
		},
		{
			// 生 HTML で偽装したブロックは数えない——数えると、GFM のブロックが 1 つも無くても通る。
			name: "10 WaveDrom のブロックが、生 HTML で偽装したものだけなら落ちる",
			mutate: func(r *githubReport) {
				blocks := r.Stages[firstOn].Blocks
				r.Stages[firstOn].Blocks = append(append([]sourceView{}, blocks[:waveView]...), blocks[waveFakeView])
			},
			want: []string{"1 回目に入れた時点）: WaveDrom のブロックが 1 つも無い"},
		},
		{
			name:   "10 数式が 0 件なら落ちる",
			mutate: func(r *githubReport) { r.Stages[firstOff].Math = nil },
			want:   []string{"1 回目に切った後）: 数式が 1 つも無い"},
		},
		{
			name:   "11 切った後に、描けないブロックの理由の行が見えなければ落ちる",
			mutate: block(firstOff, pumlRejectedView, sourceView{Sources: 1}),
			want:   []string{"1 回目に切った後）: PlantUML の描けないブロックで"},
		},
		{
			name:   "12 githubview.js を読めなければ、失敗は 1 件だけ",
			mutate: func(r *githubReport) { *r = githubReport{Error: "Failed to fetch"} },
			want:   []string{"githubview.js を読めない: Failed to fetch"},
		},
		{
			name:   "13 1 回目に入れた時点で、描けない WaveDrom の理由の行が見えていれば落ちる",
			mutate: block(firstOn, waveExpressionView, sourceView{Sources: 1, Reason: true}),
			want:   []string{"1 回目に入れた時点）: WaveDrom の理由の行が見えている"},
		},
		{
			name:   "13 2 回目に入れた時点で、拒んだ PlantUML の理由の行が見えていても落ちる",
			mutate: block(secondOn, pumlRejectedView, sourceView{Sources: 1, Reason: true}),
			want:   []string{"2 回目に入れた時点）: PlantUML の理由の行が見えている"},
		},
		{
			name:   "18 入れた時点で、裸の URL の範囲が既定の表示のままなら落ちる",
			mutate: func(r *githubReport) { r.Stages[firstOn].Links[0].Links = r.Stages[firstOff].Links[0].Links },
			want:   []string{"1 回目に入れた時点）: 裸の URL の範囲（鍵が合う: true）のリンクが"},
		},
		{
			name:   "19 切った後も、広いリンクのままなら落ちる",
			mutate: func(r *githubReport) { r.Stages[secondOff].Links[0].Links = r.Stages[secondOn].Links[0].Links },
			want:   []string{"2 回目に切った後）: 裸の URL の範囲（鍵が合う: true）のリンクが"},
		},
		{
			name: "20 偽装した範囲まで広げたら落ちる",
			mutate: func(r *githubReport) {
				r.Stages[secondOn].Links[1].Links = []rangeLink{{Text: "fake wide range", Href: "https://example.com/fake"}}
			},
			want: []string{"2 回目に入れた時点）: 裸の URL の範囲（鍵が合う: false）のリンクが"},
		},
		{
			name:   "21 切り替えで文字が変われば落ちる",
			mutate: func(r *githubReport) { r.Stages[firstOff].Links[0].Text = "https://example.com/a" },
			want:   []string{"1 回目に切った後）: 裸の URL の範囲の文字が"},
		},
		{
			name:   "22 範囲が無ければ落ちる（何も見ないまま通らない）",
			mutate: func(r *githubReport) { r.Stages[firstOn].Links = nil },
			want:   []string{"1 回目に入れた時点）: 裸の URL の範囲が 0 個"},
		},
		{
			name:   "時点が足りなければ落ちる（途中で止まった）",
			mutate: func(r *githubReport) { r.Stages = r.Stages[:2] },
			want:   []string{"時点が 2 個"},
		},
		{
			name:   "切り替えても設定が変わっていなければ落ちる",
			mutate: func(r *githubReport) { r.Stages[firstOff] = r.Stages[firstOn] },
			want:   []string{"1 回目に切った後）: 設定が切り替わっていない"},
		},
		{
			name:   "図の描画が落ち着かなければ落ちる",
			mutate: func(r *githubReport) { r.Stages[secondOff].Settled = false },
			want:   []string{"2 回目に切った後）: 図の描画が時間内に落ち着かなかった"},
		},
		{
			// 1: 入れた時点は原文だけ、切った後は図だけ。11: 描けないブロックは、切った後に原文と理由の行が見える。
			// 14: 切った後の数式の MathML の側は 1 × 1 px。15: 2 回目に入れた時点では、4 つの資産がある。
			name: "1・11・14・15 正しい実装の結果は合格する（過検出の検査を含む）",
		},
	}

	// 2: 描かない図のために資産を読んだ。**1 つずつ試す**（4 つとも見ていること）。
	for _, asset := range []string{
		"/vendor/plantuml/plantuml.js", "/vendor/plantuml/viz-global.js",
		"/vendor/wavedrom/wavedrom.unpkg.min.js", "/vendor/json5/index.min.js",
	} {
		tests = append(tests, testCase{
			name: "2 1 回目に入れた時点で " + asset + " を読み込んでいれば落ちる",
			mutate: func(r *githubReport) {
				r.Stages[firstOn].Resources = append(r.Stages[firstOn].Resources, asset)
			},
			want: []string{"1 回目に入れた時点）: 描かない図のために " + strings.TrimPrefix(asset, "/")},
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := githubOK()
			if tt.mutate != nil {
				tt.mutate(&got)
			}

			expectExactly(t, checkGitHubView(githubTestLayout, got), tt.want)
		})
	}
}

// TestCheckGitHubMermaid は、GitHub の図のページに合わせた 2 つの判定を検証する（UT-816 のケース 15〜17。根拠: MD-080, BR-054 /
// IMP-231, DSP-024, DSP-270。4.160.0。BUG-091）。
func TestCheckGitHubMermaid(t *testing.T) {
	on, off := githubStageOK(true), githubStageOK(false)

	// ケース 15・17（合格）と、切った時点の合格
	for _, tt := range []struct {
		name  string
		stage githubStage
	}{
		{"15・17 入れた時点", on},
		{"15 切った時点", off},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkGitHubMermaid(tt.stage); len(got) != 0 {
				t.Errorf("失敗 %q, want 合格", got)
			}
		})
	}

	// ケース 16・17（失敗）
	for _, tt := range []struct {
		name  string
		stage func() githubStage
		want  string
	}{
		{"16 u が残る", func() githubStage { s := on; s.Labels = []string{"div", "u", "code", "img"}; return s }, "u, code, img"},
		{"17 器が 180px 未満", func() githubStage { s := on; s.Frames = []frameSize{{Holder: 70, SVG: 70}}; return s }, "器の高さが 70.0px"},
		{"17 小さな図が無い", func() githubStage { s := on; s.Frames = []frameSize{{Holder: 300, SVG: 300}}; return s }, "180px 未満の Mermaid の図が無い"},
		{"既定の表示で u が無い", func() githubStage { s := off; s.Labels = []string{"div", "span"}; return s }, "u が無い"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := checkGitHubMermaid(tt.stage())
			if len(got) == 0 || !strings.Contains(strings.Join(got, " / "), tt.want) {
				t.Errorf("失敗 %q, want %q を含む", got, tt.want)
			}
		})
	}
}
