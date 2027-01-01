package main

import (
	"fmt"
	"strings"
)

// 目印の照合の検査（BR-054, E2E-109 の 10, FR-061, FR-063, FR-130, FR-141,
// FR-142, MD-084, NFR-030, IMP-120, IMP-229, IMP-260, BUG-014）。
//
// ページは本番の refs.js / tablesort.js / lazy.js を呼んだ結果を、要素の種類
// ごとに文書の順で返すだけである。**どの要素がどの由来かは、ここにリテラルで
// 持つ**（smokeRefLayout）。文書の側に印を足さない——サニタイズを通る属性で
// 印を付けると、その印自体が照合の結果に影響しうる。

// 要素の由来（UT-815）。
const (
	originGFM      = "gfm"           // GFM の要素・Go 側が出した図のブロック
	originWrongKey = "raw-wrong-key" // 生 HTML で別の鍵を書いた目印
	originNoKey    = "raw-no-key"    // 目印の無い生 HTML
	originBadShape = "raw-bad-shape" // 形の崩れた目印

	// originGFMNone は GFM が出すが、その種類の目印を持たない要素（4.78.0）。Alerts の見出しの p・
	// 広いリストと脚注の li（目印は中の p に付く）・字下げ形式のコードブロック・脚注の参照と戻りリンクなど、
	// **要素を種類で集めると必ず混ざるもの**であり、どの種類で照合しても偽（null）が正しい。
	originGFMNone = "gfm-none"
)

// allOrigins は、種類ごとの一覧が必ず含む由来（UT-815 のケース 9）。gfm-none は、それを持つ種類にだけある。
var allOrigins = []string{originGFM, originWrongKey, originNoKey, originBadShape}

// refKinds は isOwnRef の種類（IMP-260）。ページはどの要素にも 9 種類すべてで呼ぶ。
// **code と text は v1.2.0 で書き換えの対象になった**（FR-145, FR-146。4.77.0。UT-815 のケース 19〜24）。
// **frontmatter は Front Matter の器**（FR-029, IMP-125。4.118.0。UT-815 のケース 24・29〜31）——コードブロックと
// 図と器は同じ div であり、種類でしか分けられない。**wavedrom は WaveDrom のブロック**（FR-150, IMP-115。4.133.0。
// UT-815 のケース 33〜35）。
var refKinds = []string{"task", "table", "cell", "mermaid", "plantuml", "wavedrom", "code", "text", "frontmatter"}

// 図のブロックの種類（blockSpec.Kind）。code は data-source だけを持つコードブロック。
const (
	blockMermaid  = "mermaid"
	blockPlantUML = "plantuml"
	blockWaveDrom = "wavedrom"
	blockCode     = "code"
)

// linkSpec はリンク 1 つの由来と、GFM のリンクなら書かれたとおりのリンク先。
type linkSpec struct {
	Origin string
	Target string
}

// blockSpec は図のブロック 1 つの由来と種類。
type blockSpec struct {
	Origin string
	Kind   string

	// Undrawable は、**描けないことが決まっている** GFM のブロック（式で書いた WaveDrom・上限を超える WaveDrom・取り込み
	// 指令で拒んだ PlantUML。4.133.0）。目印は合い、原文も返るが、図の器ができないのが正しい。
	Undrawable bool
}

// refLayout は検証用文書の中の要素の並び（種類ごとの出現順）。
type refLayout struct {
	Checkboxes []string
	Tables     []string
	Cells      []string
	Links      []linkSpec
	Blocks     []blockSpec

	// v1.2.0（4.77.0）。Codes は図でない div.code-block（data-mermaid / data-plantuml / data-puml-error /
	// data-source を持たないもの）、Texts は p / h1〜h6 / li（図の器と svg の子孫を除く）。
	Codes []string
	Texts []string

	// 4.118.0（marks.go）。Lines は data-line を持つ要素（図の器と svg の子孫を除く）の由来で、gfm と
	// raw-wrong-key だけ（形の崩れた値はサニタイズが落とし、鍵の無い要素は data-line を持たない）。
	// FrontMatters は div.front-matter の由来（Go の器 1 つと、生 HTML の器 3 つ）。
	Lines        []string
	FrontMatters []string
}

// refReport は照合の結果（harness.js と対になる）。
type refReport struct {
	Imported     bool   `json:"imported"`     // refs.js を読めたか
	Error        string `json:"error"`        // 読めなかった理由
	SortImported bool   `json:"sortImported"` // tablesort.js を読めたか（ボタンの数を見るか）

	Checkboxes []refElement   `json:"checkboxes"`
	Tables     []refElement   `json:"tables"`
	Cells      []refElement   `json:"cells"`
	Links      []linkElement  `json:"links"`
	Blocks     []blockElement `json:"blocks"`
	Codes      []refElement   `json:"codes"` // v1.2.0。図でない div.code-block
	Texts      []refElement   `json:"texts"` // v1.2.0。p / h1〜h6 / li

	// 4.118.0（collectmarks.js と marks.go）。行番号の目印と Front Matter の器。
	MarksImported   bool                 `json:"marksImported"`   // lineOf / ownFrontMatter があったか
	MarksError      string               `json:"marksError"`      // 無かった理由
	Lines           []lineElement        `json:"lines"`           // data-line を持つ要素
	FrontMatters    []frontMatterElement `json:"frontMatters"`    // div.front-matter
	FrontMatterBody int                  `json:"frontMatterBody"` // 本文に対する ownFrontMatter の結果の位置（null は -1、一覧に無い要素は -2）
}

// refElement はチェックボックス・表・セル 1 つの事実。
type refElement struct {
	Own         map[string]bool `json:"own"`         // isOwnRef(element, 種類) の結果
	SortButtons int             `json:"sortButtons"` // 表: attachSortButtons の後のボタンの数
	BodyRows    int             `json:"bodyRows"`    // 表: tbody の行の数
}

// linkElement はリンク 1 つの事実。
type linkElement struct {
	Href   string  `json:"href"`
	Target *string `json:"target"` // ownLinkTarget の結果。null なら nil
}

// blockElement は図のブロック 1 つの事実（data-mermaid / data-plantuml / data-wavedrom /
// data-puml-error / data-source のどれかを持つ div.code-block）。
type blockElement struct {
	Own        map[string]bool `json:"own"`
	Source     *string         `json:"source"`     // ownSource の結果。null なら nil
	DataSource string          `json:"dataSource"` // data-source 属性の値
	Rendered   bool            `json:"rendered"`   // 図の器（.mermaid-rendered / .plantuml-rendered / .wavedrom-rendered）ができたか
}

// failureSet は同じ問題の要素をまとめて 1 行にする。**要素ごとに 1 行を並べると、
// 照合が効いていないときに数十行になり、何が起きたかが読めなくなる。**
type failureSet struct {
	order []string
	items map[string][]string
}

func (f *failureSet) add(message string, index int) {
	if f.items == nil {
		f.items = map[string][]string{}
	}

	if _, ok := f.items[message]; !ok {
		f.order = append(f.order, message)
	}

	f.items[message] = append(f.items[message], fmt.Sprintf("#%d", index))
}

func (f *failureSet) lines() []string {
	lines := make([]string, 0, len(f.order))
	for _, message := range f.order {
		lines = append(lines, message+": "+strings.Join(f.items[message], ", "))
	}

	return lines
}

// checkRefMatching は目印の照合を判定する（UT-815）。
//
// **「対象にしないこと」と「対象にすること」の両方を見る。** 生 HTML の側だけ
// なら「すべて偽」、GFM の側だけなら「すべて真」の実装が通る（BR-054）。
func checkRefMatching(layout refLayout, got refReport) []string {
	// **読めなければ 1 件だけ報告する**（UT-811 のケース 8 と同じ）。
	if !got.Imported {
		return []string{"目印の照合: refs.js を読めない: " + got.Error}
	}

	failures := checkLayout(layout)

	var set failureSet

	// チェックボックス・表・セル。
	elementKinds := []struct {
		name    string
		kind    string
		origins []string
		got     []refElement
	}{
		{"チェックボックス", "task", layout.Checkboxes, got.Checkboxes},
		{"表", "table", layout.Tables, got.Tables},
		{"セル", "cell", layout.Cells, got.Cells},
		{"コードブロック", "code", layout.Codes, got.Codes},
		{"修飾できるブロック", "text", layout.Texts, got.Texts},
	}

	for _, ek := range elementKinds {
		if len(ek.got) != len(ek.origins) {
			failures = append(failures,
				fmt.Sprintf("目印の照合: %sが %d 個（一覧は %d 個。testdata/smoke.md と検査の食い違い）",
					ek.name, len(ek.got), len(ek.origins)))

			continue
		}

		for i, el := range ek.got {
			checkOwn(&set, ek.name, ek.kind, ek.origins[i], el.Own, i)
		}
	}

	if len(got.Tables) == len(layout.Tables) && got.SortImported {
		for i, table := range got.Tables {
			origin := layout.Tables[i]

			switch {
			case origin == originGFMNone && table.SortButtons > 0:
				// 表の gfm-none は Front Matter の器の中の表（4.118.0。UT-815 のケース 32）。
				set.add("目印の照合: Front Matter の器の中の表（gfm-none）に並べ替えのボタンがある"+
					"（GFM の表ではない。FR-029, FR-130）", i)
			case origin != originGFM && table.SortButtons > 0:
				set.add(fmt.Sprintf("目印の照合: 生 HTML の表（%s）に並べ替えのボタンがある（FR-130）", origin), i)
			case origin == originGFM && table.BodyRows < 2 && table.SortButtons > 0:
				set.add("目印の照合: 本体が 1 行の GFM の表に並べ替えのボタンがある（FR-130 の「2 行以上」）", i)
			case origin == originGFM && table.BodyRows >= 2 && table.SortButtons == 0:
				set.add("目印の照合: 本体が 2 行以上の GFM の表に並べ替えのボタンが無い（FR-130）", i)
			}
		}
	}

	// リンク。
	if len(got.Links) != len(layout.Links) {
		failures = append(failures,
			fmt.Sprintf("目印の照合: リンクが %d 個（一覧は %d 個。testdata/smoke.md と検査の食い違い）",
				len(got.Links), len(layout.Links)))
	} else {
		for i, link := range got.Links {
			spec := layout.Links[i]

			switch {
			case spec.Origin != originGFM && link.Target != nil:
				set.add(fmt.Sprintf("目印の照合: %sのリンク（%s）に ownLinkTarget が文字列を返した"+
					"（見えているリンク先と違う文字列をコピーする。FR-063, NFR-030）", originLabel(spec.Origin), spec.Origin), i)
			case spec.Origin == originGFM && link.Target == nil:
				set.add("目印の照合: GFM のリンクで ownLinkTarget が null を返した", i)
			case spec.Origin == originGFM && *link.Target != spec.Target:
				set.add(fmt.Sprintf("目印の照合: GFM のリンクで ownLinkTarget が %q を返した（書かれたとおりの %q を期待。FR-063）",
					*link.Target, spec.Target), i)
			}
		}
	}

	// 図のブロック。
	if len(got.Blocks) != len(layout.Blocks) {
		failures = append(failures,
			fmt.Sprintf("目印の照合: 図のブロックが %d 個（一覧は %d 個。testdata/smoke.md と検査の食い違い）",
				len(got.Blocks), len(layout.Blocks)))
	} else {
		for i, block := range got.Blocks {
			checkBlock(&set, layout.Blocks[i], block, i)
		}
	}

	// 行番号の目印と Front Matter の器（4.118.0。marks.go）。
	failures = append(failures, checkMarks(&set, layout, got)...)

	return append(failures, set.lines()...)
}

// checkLayout は一覧そのものが、種類ごとに要る由来（多くは 4 種類。行の目印は gfm と raw-wrong-key の 2 種類。
// 4.118.0）をすべて含むかを見る（UT-815 のケース 9）。**欠けると、その由来に対する照合が一度も行われない。**
func checkLayout(layout refLayout) []string {
	links := make([]string, len(layout.Links))
	for i, link := range layout.Links {
		links[i] = link.Origin
	}

	blocks := make([]string, len(layout.Blocks))
	for i, block := range layout.Blocks {
		blocks[i] = block.Origin
	}

	var failures []string

	for _, kind := range []struct {
		name     string
		origins  []string
		required []string
	}{
		{"チェックボックス", layout.Checkboxes, allOrigins},
		{"表", layout.Tables, allOrigins},
		{"セル", layout.Cells, allOrigins},
		{"リンク", links, allOrigins},
		{"図のブロック", blocks, allOrigins},
		{"コードブロック", layout.Codes, allOrigins},
		{"修飾できるブロック", layout.Texts, allOrigins},
		// 4.118.0。行の目印は gfm と raw-wrong-key だけ（形の崩れた値はサニタイズが落とし、鍵の無い要素は
		// data-line を持たないので集まらない。UT-815）。
		{"行の目印", layout.Lines, lineOrigins},
		{"Front Matter の器", layout.FrontMatters, allOrigins},
	} {
		for _, origin := range kind.required {
			if !containsString(kind.origins, origin) {
				failures = append(failures,
					fmt.Sprintf("目印の照合: %sの一覧に由来 %s が無い（照合が一度も試されない）", kind.name, origin))
			}
		}
	}

	return failures
}

// checkOwn は isOwnRef の結果を由来に照らして見る。
func checkOwn(set *failureSet, name, kind, origin string, own map[string]bool, index int) {
	for _, k := range refKinds {
		switch {
		case origin != originGFM && own[k]:
			set.add(fmt.Sprintf("目印の照合: %sの%s（%s）で isOwnRef(%s) が真（NFR-030）", originLabel(origin), name, origin, k), index)
		case origin == originGFM && k == kind && !own[k]:
			set.add(fmt.Sprintf("目印の照合: GFM の%sで isOwnRef(%s) が偽", name, k), index)
		case origin == originGFM && k != kind && own[k]:
			set.add(fmt.Sprintf("目印の照合: GFM の%sで種類の違う isOwnRef(%s) が真（種類を見ていない）", name, k), index)
		}
	}
}

// checkBlock は図のブロック 1 つを見る。
func checkBlock(set *failureSet, spec blockSpec, block blockElement, index int) {
	checkOwn(set, "図のブロック", spec.Kind, spec.Origin, block.Own, index)

	if spec.Origin != originGFM {
		if block.Source != nil {
			set.add(fmt.Sprintf("目印の照合: 生 HTML のブロック（%s）に ownSource が文字列を返した"+
				"（コピーボタンが見えている内容と違う文字列をコピーする。FR-061, NFR-030, BUG-014）", spec.Origin), index)
		}

		if block.Rendered {
			reason := "Go 側を経ていない図が描かれた。NFR-030, BUG-014"
			if spec.Kind == blockPlantUML {
				reason = "取り込み指令の検査を迂回して描画へ回った。MD-084, IMP-119, BUG-014"
			}

			set.add(fmt.Sprintf("目印の照合: 生 HTML で偽装したブロック（%s）に図の器ができた（%s）", spec.Origin, reason), index)
		}

		return
	}

	switch {
	case block.Source == nil:
		set.add("目印の照合: GFM の図のブロックで ownSource が null を返した", index)
	case *block.Source != block.DataSource:
		set.add("目印の照合: GFM の図のブロックで ownSource が data-source と違う文字列を返した", index)
	}

	switch {
	case !block.Rendered && !spec.Undrawable:
		set.add("目印の照合: GFM の図のブロックに図の器ができていない", index)
	case block.Rendered && spec.Undrawable:
		set.add("目印の照合: 描けないことが決まっているブロックに図の器ができた（FR-024, FR-150）", index)
	}
}

// originLabel は失敗の文言の由来の呼び名を返す。gfm-none は「目印を持たない GFM」（4.78.0。UT-815 のケース 25）。
func originLabel(origin string) string {
	if origin == originGFMNone {
		return "目印を持たない GFM "
	}

	return "生 HTML "
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}

	return false
}

// gfmBlocks は図の描画結果のうち、一覧で GFM の由来のものだけを返す。
//
// **既存の検査（Mermaid 7 種・PlantUML 2 種）を、偽装したブロックで数え違えない
// ためにある。** 偽装したブロックも data-mermaid / data-plantuml を持つため、
// ページはそれらも同じ一覧に入れて返す。WaveDrom は wave.go の gfmWaves。
func gfmBlocks(layout refLayout, blocks []diagramBlock) []diagramBlock {
	var out []diagramBlock

	for _, block := range blocks {
		if block.Block >= 0 && block.Block < len(layout.Blocks) && layout.Blocks[block.Block].Origin == originGFM {
			out = append(out, block)
		}
	}

	return out
}
