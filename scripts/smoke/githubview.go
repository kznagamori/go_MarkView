package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// GitHub view の切り替えの検査（BR-054, E2E-109 の 15, FR-072, MD-003, MD-090, NFR-013, IMP-230, IMP-269, DSP-024,
// UT-826）。
//
// ページは smoke.md を **GitHub view を入れた状態で**描き、切って、もう一度入れて、また切り、4 つの時点の事実を返す。
// **入れた時点と切った後を、必ず両方見る**——切った後のほうが壊れやすい（描かなかった図を、切ったときに初めて描く）。
// **2 回繰り返す**のは、描き終えた図の器を隠すことと、作り直した原文を取り除くことが、2 回目にしか起きないためである。

// githubStages は見る時点の数（入れる・切るを 2 回ずつ）。
const githubStages = 4

// githubAssets は GitHub view の間に読んではならない資産（URL の末尾）。**4 つとも見る**——1 つだけ見ると、残りを先に
// 読み込む実装が通る。
var githubAssets = []string{
	"vendor/plantuml/plantuml.js",
	"vendor/plantuml/viz-global.js",
	"vendor/wavedrom/wavedrom.unpkg.min.js",
	"vendor/json5/index.min.js",
}

// hiddenMathSide は「見えていない」とみなす大きさ（px）。**KaTeX の CSS は、MathML の側を display: none ではなく
// 1 × 1 px に切り取って隠す**——「0 より大きい」で判定すると、切った後はいつも両方見えていることになる。
const hiddenMathSide = 1

// githubReport は 4 つの時点の結果（collectgithub.js と対になる）。
type githubReport struct {
	Imported bool          `json:"imported"` // githubview.js を読めたか
	Error    string        `json:"error"`
	Stages   []githubStage `json:"stages"`
}

// githubStage は 1 つの時点の事実。
type githubStage struct {
	On      bool `json:"on"`      // GitHub view を入れているか
	Settled bool `json:"settled"` // 図の描画が落ち着いてから集めたか（待ちきれなければ偽）

	Blocks    []sourceView   `json:"blocks"`  // PlantUML と WaveDrom のブロック
	Math      []mathView     `json:"math"`    // 数式
	Mermaid   []diagramBlock `json:"mermaid"` // Mermaid の図（UT-816 の判定へ渡す）
	Resources []string       `json:"resources"`
	Links     []linkRange    `json:"links"`     // 裸の URL の広い範囲（4.163.0。BUG-093）
	Texts     []mathText     `json:"texts"`     // GitHub が文字のまま出す数式（4.204.0。BUG-143）
	OwnLines  []ownLineMath  `json:"ownLines"`  // 独立した行に描く数式（4.206.0。BUG-145）
	TeX       []mathTeX      `json:"tex"`       // GitHub が書いたとおりには渡さない数式（4.213.0。BUG-152）
	Only      []mathOnly     `json:"only"`      // GitHub view の間だけ数式にする文字（4.219.0。BUG-158）
	NoLinks   []noLink       `json:"noLinks"`   // GitHub が文字だけで出すリンク（4.250.0。BUG-178）
	Markers   []markerLine   `json:"markers"`   // リストの項目の中のコードの、印を置く行（4.264.0。BUG-192）
	ItemMarks []itemMark     `json:"itemMarks"` // リストの項目の中の、行番号の目印（4.284.0。BUG-209）
	ItemHeads itemHeads      `json:"itemHeads"` // リストの項目の頭の、印を置く行（4.294.0。BUG-219）
	Empties   []emptyCode    `json:"empties"`   // 中身が空のコードブロックの高さ（4.265.0。BUG-193）
	Headings  []headingMath  `json:"headings"`  // 数式のある見出しの高さ（4.266.0。BUG-194）
	Spaces    []mathSpace    `json:"spaces"`    // 空きを書いた数式（4.305.0。BUG-225）
	Loose     []string       `json:"loose"`     // MathML に、要素の外の文字が残っている数式の TeX（4.305.0。BUG-225）

	MathItems []mathItem `json:"mathItems"` // 式から始まるリストの項目の高さ（4.309.0。BUG-228）

	// GitHub の図のページに合わせたもの（UT-816 のケース 15〜17。4.160.0。BUG-091）。githubmermaid.go が判定する。
	Labels []string    `json:"labels"` // GFM の Mermaid の図のラベル（foreignObject の中）の要素の名前（重複を除く）
	Frames []frameSize `json:"frames"` // GFM の Mermaid の図の器と SVG の高さ
}

// sourceView は PlantUML か WaveDrom のブロック 1 つの見え方（計算後の大きさで見る）。
//
// **原文と図は、見えている数を数える**（4.135.0）。切ったときに作り直した原文を取り除き忘れると、残った原文がもう一度
// 描かれて**図が 2 つ並ぶ**。「見えているか」だけでは、原文が消えて図があるので合格になる。
type sourceView struct {
	Block   int    `json:"block"`   // 図のブロックの一覧（refReport.Blocks）の何番目か
	Kind    string `json:"kind"`    // plantuml / wavedrom
	Sources int    `json:"sources"` // 見えている原文の pre の数
	Figures int    `json:"figures"` // 見えている図の器の数
	Reason  bool   `json:"reason"`  // 理由の行が見えているか
}

// linkRange は、GitHub のほうが広い範囲をリンクにする span 1 つ（IMP-138, IMP-269）。
type linkRange struct {
	Own   bool        `json:"own"` // 鍵が合うか（生 HTML で偽装したものは偽）
	Text  string      `json:"text"`
	Links []rangeLink `json:"links"`
}

type rangeLink struct {
	Text   string `json:"text"`
	Href   string `json:"href"`
	Target string `json:"target"` // Copy link address が渡す文字列（鍵が合わなければ空）
}

// testdata/smoke.md の裸の URL の段落の、広い範囲の期待（UT-826 のケース 18〜22）。**人が書いた値**。
var (
	smokeLinkWide = rangeLink{
		Text:   "https://example.com/aとhttps://example.com/bを見る",
		Href:   "https://example.com/a%E3%81%A8https://example.com/b%E3%82%92%E8%A6%8B%E3%82%8B",
		Target: "https://example.com/aとhttps://example.com/bを見る",
	}
	smokeLinkNarrow = []rangeLink{
		{Text: "https://example.com/a", Href: "https://example.com/a", Target: "https://example.com/a"},
		{Text: "https://example.com/b", Href: "https://example.com/b", Target: "https://example.com/b"},
	}
	smokeLinkFake = []rangeLink{{Text: "wide", Href: "https://example.com/wide"}}
)

// checkLinkRanges は、裸の URL の広い範囲が、入れている間だけ GitHub と同じ 1 つのリンクになることを見る（BUG-093）。
func checkLinkRanges(set *failureSet, stage githubStage) {
	own := 0

	for i, box := range stage.Links {
		want := smokeLinkFake

		if box.Own {
			own++
			want = smokeLinkNarrow

			if stage.On {
				want = []rangeLink{smokeLinkWide}
			}

			if box.Text != smokeLinkWide.Text {
				set.add(fmt.Sprintf("裸の URL の範囲の文字が %q（%q を期待。切り替えで文字は変わらない）", box.Text, smokeLinkWide.Text), i)
			}
		}

		if !slices.Equal(box.Links, want) {
			set.add(fmt.Sprintf("裸の URL の範囲（鍵が合う: %t）のリンクが %+v（%+v を期待。IMP-269）", box.Own, box.Links, want), i)
		}
	}

	if own != 1 || len(stage.Links) != 2 {
		set.add(fmt.Sprintf("裸の URL の範囲が %d 個（うち鍵の合うもの %d 個。2 個のうち 1 個を期待）", len(stage.Links), own), 0)
	}
}

// mathView は数式 1 つの、MathML の側（.katex-mathml）と HTML の側（.katex-html）の計算後の大きさ。
type mathView struct {
	MathMLWidth  float64 `json:"mathmlWidth"`
	MathMLHeight float64 `json:"mathmlHeight"`
	HTMLWidth    float64 `json:"htmlWidth"`
	HTMLHeight   float64 `json:"htmlHeight"`
}

func (m mathView) mathml() bool {
	return m.MathMLWidth > hiddenMathSide && m.MathMLHeight > hiddenMathSide
}
func (m mathView) html() bool { return m.HTMLWidth > 0 && m.HTMLHeight > 0 }

// checkGitHub は github 部の判定。
func checkGitHub(_ renderer.Result, _ goVisible, got report) []string {
	failures := append(checkCommon(got), checkGitHubView(smokeRefLayout, got.GitHub)...)

	failures = append(failures, checkCodeTurns(got.CodeView)...) // codeview.go（4.187.0）

	failures = append(failures, checkLinkRing(got.LinkRing)...) // linkring.go（4.326.0）

	failures = append(failures, checkBodyPlace(got.BodyPlace)...) // bodyplace.go（4.329.0）

	failures = append(failures, checkFrontMatter(got.FrontMatter)...) // frontmatter.go（4.335.0）

	return append(failures, checkOverlay(got.Overlay)...) // overlay.go（4.318.0）
}

// checkGitHubView は 4 つの時点の見え方を判定する（UT-826, UT-816）。**空なら合格。**
func checkGitHubView(layout refLayout, got githubReport) []string {
	if !got.Imported {
		return []string{"GitHub view: githubview.js を読めない: " + got.Error}
	}

	if len(got.Stages) != githubStages {
		return []string{fmt.Sprintf("GitHub view: 時点が %d 個（入れる・切るを 2 回ずつの %d 個を期待）", len(got.Stages), githubStages)}
	}

	var failures []string

	for i, stage := range got.Stages {
		name := fmt.Sprintf("%d 回目に切った後", i/2+1)
		if i%2 == 0 {
			name = fmt.Sprintf("%d 回目に入れた時点", i/2+1)
		}

		if on := i%2 == 0; stage.On != on {
			failures = append(failures, fmt.Sprintf("GitHub view（%s）: 設定が切り替わっていない", name))

			continue
		}

		var set failureSet

		checkGitHubStage(&set, layout, stage)

		// **資産の名前は、1 回目に入れた時点だけで判定する**——1 回目に切ると描くために読み込むので、2 回目に入れた
		// 時点ではあるのが正しい（ケース 2・15）。
		if i == 0 {
			checkGitHubResources(&set, stage.Resources)
		}

		for _, line := range set.lines() {
			failures = append(failures, fmt.Sprintf("GitHub view（%s）: %s", name, line))
		}

		look := defaultLook
		if stage.On {
			look = githubLook
		}

		mermaid := gfmBlocks(layout, stage.Mermaid)

		lines := append(checkMermaidDrawn(mermaid), checkMermaidLook(mermaid, look)...)
		lines = append(lines, checkGitHubMermaid(stage)...) // UT-816 のケース 15〜17（4.160.0）
		for _, line := range lines {
			failures = append(failures, fmt.Sprintf("GitHub view（%s）: %s", name, line))
		}
	}

	return failures
}

// checkMermaidDrawn は、GFM の Mermaid の図がどれも描けているかを見る（UT-826 のケース 17。4.135.0）。
//
// **見た目の検査（checkMermaidLook）は、描けていない図を飛ばす**——assets 部では checkMermaid が落とすためだが、
// GitHub view の設定（IMP-231 の GITHUB_DIAGRAM）で描くのはこの部だけであり、ここで見ないと、GitHub view でだけ
// 1 枚も描けない形が通る（独立した照合で見つけた）。種類がそろっていることは assets 部が見る。
func checkMermaidDrawn(blocks []diagramBlock) []string {
	if len(blocks) == 0 {
		return []string{"Mermaid のブロックが 1 つも無い（何も見ないまま通らない）"}
	}

	var failures []string

	for _, block := range blocks {
		if block.Error != "" || block.SVG != 1 || block.Width <= 0 || block.Height <= 0 {
			failures = append(failures, fmt.Sprintf("%s: Mermaid の図が描けていない（SVG %d 個・%d×%d。%s）",
				block.Head, block.SVG, block.Width, block.Height, block.Error))
		} else if block.Text == 0 {
			failures = append(failures, block.Head+": Mermaid の図に文字が 1 つも無い（ラベルを差し込んでいない。IMP-231）")
		}
	}

	return failures
}

// checkGitHubStage は 1 つの時点の、PlantUML・WaveDrom のブロックと数式の見え方を見る。
func checkGitHubStage(set *failureSet, layout refLayout, stage githubStage) {
	if !stage.Settled {
		set.add("図の描画が時間内に落ち着かなかった", 0)
	}

	counts := map[string]int{}

	for i, block := range stage.Blocks {
		if block.Block < 0 || block.Block >= len(layout.Blocks) {
			set.add("図のブロックの一覧に無いブロックがある（testdata/smoke.md と検査の食い違い）", i)

			continue
		}

		spec := layout.Blocks[block.Block]

		// 生 HTML で偽装したブロックは、どちらの表示でも描かれず、原文のまま出る（UT-815 が見る）。
		if spec.Origin != originGFM {
			continue
		}

		counts[block.Kind]++

		name := diagramName(block.Kind)

		if stage.On {
			checkSourceShown(set, name, block, i)
		} else {
			checkFigureShown(set, name, spec, block, i)
		}
	}

	for _, kind := range []string{blockPlantUML, blockWaveDrom} {
		if counts[kind] == 0 {
			set.add(diagramName(kind)+" のブロックが 1 つも無い（何も見ないまま通らない）", 0)
		}
	}

	checkLinkRanges(set, stage)
	checkMathTexts(set, stage)
	checkOwnLineMaths(set, stage)
	checkMathTeX(set, stage)
	checkMathOnly(set, stage)
	checkNoLinks(set, stage)
	checkMarkerLines(set, stage)
	checkItemMarks(set, stage)
	checkItemHeads(set, stage)
	checkItemDrops(set, stage)
	checkItemFigures(set, stage)
	checkEmptyCodes(set, stage)
	checkHeadingMaths(set, stage)
	checkMathSpaces(set, stage)
	checkMathItems(set, stage)

	if len(stage.Math) == 0 {
		set.add("数式が 1 つも無い（何も見ないまま通らない）", 0)
	}

	for i, math := range stage.Math {
		mathml, html := math.mathml(), math.html()

		switch {
		case !mathml && !html:
			set.add("数式がどちらの側も見えない", i)
		case stage.On && html:
			set.add("数式の HTML の側（.katex-html）が見えている（GitHub は MathML で出す。DSP-024）", i)
		case !stage.On && mathml:
			set.add("数式の MathML の側（.katex-mathml）が見えたまま（DSP-024, DSP-271）", i)
		}
	}
}

// checkSourceShown は GitHub view の間のブロックを見る。**原文だけが見える**（FR-072, IMP-269）。
func checkSourceShown(set *failureSet, name string, block sourceView, index int) {
	switch {
	case block.Sources == 0:
		set.add(name+" の原文が見えない", index)
	case block.Sources > 1:
		set.add(name+" の原文が 2 つ以上見えている（IMP-269）", index)
	}

	if block.Figures > 0 {
		set.add(name+" の図の器が見えている（GitHub は描かない。FR-072）", index)
	}

	if block.Reason {
		set.add(name+" の理由の行が見えている（GitHub view の間は出さない。IMP-230, IMP-269）", index)
	}
}

// checkFigureShown は既定の表示（切った後）のブロックを見る。描けるものは図だけ、描けないものは原文と理由が見える。
func checkFigureShown(set *failureSet, name string, spec blockSpec, block sourceView, index int) {
	if spec.Undrawable {
		if block.Sources != 1 || !block.Reason || block.Figures > 0 {
			set.add(name+" の描けないブロックで、原文と理由の行だけが見えているのではない（FR-024, FR-150）", index)
		}

		return
	}

	switch {
	case block.Figures == 0:
		set.add(name+" の図が見えない（切ったときに描いていない。IMP-269 の手順 7）", index)
	case block.Figures > 1:
		set.add(name+" の図が 2 つ以上見えている（作り直した原文をもう一度描いた。IMP-269）", index)
	}

	if block.Sources > 0 {
		set.add(name+" の原文が見えたまま（作り直した原文の pre を取り除いていない。IMP-269）", index)
	}

	if block.Reason {
		set.add(name+" の理由の行が見えている", index)
	}
}

// checkGitHubResources は、描かない図のために資産を読んでいないことを見る（MD-090, NFR-013）。
func checkGitHubResources(set *failureSet, resources []string) {
	for _, asset := range githubAssets {
		for i, resource := range resources {
			if strings.HasSuffix(resource, asset) {
				set.add("描かない図のために "+asset+" を読み込んだ（MD-090, NFR-013）", i)
			}
		}
	}
}

// diagramName は図の種類の呼び名を返す。
func diagramName(kind string) string {
	switch kind {
	case blockPlantUML:
		return "PlantUML"
	case blockWaveDrom:
		return "WaveDrom"
	default:
		return kind
	}
}
