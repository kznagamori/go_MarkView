package main

import (
	"fmt"
	"math"
)

// markerLine は、リストの項目の中のコードの器 1 つの、項目の印（黒丸と番号）を置く行の、計算後の値（DSP-250。BUG-192）。
//
// WebKitGTK は、項目の印を最初の行がある器の中に置く。それが横に動く器（pre）だと、はみ出した印が切り取られる。器の先頭（pre の外）に
// 高さ 0 の行を置けば、印はそこに付く。**描画スモークは WebKitGTK で動かないので、画面ではなく、原因の CSS を見る**（BUG-174 と同じ）。
type markerLine struct {
	Text   string  `json:"text"`   // コードの文字
	Line   bool    `json:"line"`   // 器の先頭に、高さ 0 の行があるか
	Clips  bool    `json:"clips"`  // 器が、はみ出したものを切り取るか
	Offset float64 `json:"offset"` // 行の真ん中と、コードの 1 行目の文字の真ん中の差（px）
	Indent float64 `json:"indent"` // 器の左端から pre の左端まで（px）
}

// smokeMarkerLines は testdata/smoke.md の、リストの項目の中のコードの文字の並び。**人が書いた値**（UT-031）。
var smokeMarkerLines = []string{"fenced", "nested", "raw code", "raw text"}

// maxMarkerOffset は、印の高さと左端のずれの、受け入れる大きさ（px）。
const maxMarkerOffset = 1

// checkMarkerLines は、コードから始まる項目の印が、切り取られない所に、1 行目の文字と同じ高さで置かれることを見る。
func checkMarkerLines(set *failureSet, stage githubStage) {
	if len(stage.Markers) != len(smokeMarkerLines) {
		set.add(fmt.Sprintf("リストの項目の中のコードが %d 個（%d 個を期待）", len(stage.Markers), len(smokeMarkerLines)), 0)
		return
	}
	for i, marker := range stage.Markers {
		switch want := smokeMarkerLines[i]; {
		case marker.Text != want:
			set.add(fmt.Sprintf("リストの項目の中のコードが %q（%q を期待）", marker.Text, want), i)
		case !marker.Line:
			set.add(fmt.Sprintf("コード %q の器の先頭に、項目の印を置く行が無い", want), i)
		case marker.Clips:
			set.add(fmt.Sprintf("コード %q の器が、項目の印を切り取る（overflow が visible でない）", want), i)
		case math.Abs(marker.Offset) > maxMarkerOffset:
			set.add(fmt.Sprintf("コード %q の印の高さが、1 行目の文字と %.1fpx ずれている", want, marker.Offset), i)
		case math.Abs(marker.Indent) > maxMarkerOffset:
			set.add(fmt.Sprintf("コード %q が、器の左端から %.1fpx ずれている", want, marker.Indent), i)
		}
	}
}

// itemMark は、リストの項目の中の行番号の目印（span.line-mark。IMP-129）1 つの、計算後の値（DSP-121。BUG-209）。
//
// WebKitGTK は、目印が空でも、そこに項目の印の行を作り、すぐ後ろの表を 1 行分下へ押す。**描画スモークは WebKitGTK で動かないので、空きではなく、
// 目印が場所を取るかを見る。**
type itemMark struct {
	Text string `json:"text"` // 目印のある項目の文字
	Out  bool   `json:"out"`  // 場所を取らないか（position が absolute）
}

// smokeItemMarks は testdata/smoke.md の、リストの項目の中の目印の並び。**人が書いた値**（UT-031）。場所を取らないのは、項目の頭で表の前に
// あるものだけである。後ろが文字の目印は、行番号の高さをその位置で測る（IMP-267）。
var smokeItemMarks = []itemMark{
	{Text: "生 HTML の前の項目の文字 項目の中の生 HTML"}, {Text: "強調 を含む項目の文字 もう 1 つの生 HTML"},
	{Text: "raw code"}, {Text: "raw text"},
	{Text: "table", Out: true}, {Text: "wrapped", Out: true}, {Text: "no table"}, {Text: "captiontext first"},
}

// checkItemMarks は、HTML の表から始まる項目の目印だけが、場所を取らないことを見る。
func checkItemMarks(set *failureSet, stage githubStage) {
	if len(stage.ItemMarks) != len(smokeItemMarks) {
		set.add(fmt.Sprintf("リストの項目の中の目印が %d 個（%d 個を期待）", len(stage.ItemMarks), len(smokeItemMarks)), 0)
		return
	}
	for i, mark := range stage.ItemMarks {
		switch want := smokeItemMarks[i]; {
		case mark.Text != want.Text:
			set.add(fmt.Sprintf("目印のある項目が %q（%q を期待）", mark.Text, want.Text), i)
		case want.Out && !mark.Out:
			set.add(fmt.Sprintf("表から始まる項目 %q の目印が、場所を取っている", want.Text), i)
		case !want.Out && mark.Out:
			set.add(fmt.Sprintf("表から始まらない項目 %q の目印が、場所を取っていない", want.Text), i)
		}
	}
}

// itemHead は、項目の頭の印（data-item-head）1 つの事実（DSP-121。BUG-219）。
//
// WebKitGTK は、項目の印（黒丸と番号）を最初の行のある器に置き、表の中の行・行の無い水平線・文字の前に中身の無い要素がある器を飛ばす。
// 高さ 0 の行を足せばそこに付くが、Chromium では足さない（1 行目の高い表で、印の位置が変わる）。
type itemHead struct {
	Text string `json:"text"` // 項目の文字
	Kind string `json:"kind"` // table / text / rule（表の前の、行の無い p は blank）
	Idle bool   `json:"idle"` // そのままの画面で、行が出ているか
	Made bool   `json:"made"` // 要るエンジンのつもりで #app に印を付けたとき、行が出るか
}

// itemHeads は、項目の頭の印の並びと、起動時の測定（decorate.js の initItemMarker）の結果。
type itemHeads struct {
	Measured string     `json:"measured"` // 測定が #app に付けた印。描画スモークのブラウザ（Chromium）では空
	Heads    []itemHead `json:"heads"`
	Drops    []float64  `json:"drops"` // 印の行を下げた長さ（px）。1 行目が文字 1 行の表・2 行の表・水平線の後ろの表（4.300.0。BUG-223）

	Figures []itemFigure `json:"figures"` // 描いた図から始まる項目（4.340.0。BUG-249）
}

// itemFigure は、描いた図から始まる項目 1 つの、項目の印（黒丸と番号）を置く行の事実（DSP-250。BUG-249）。
//
// 行が無いと、印は図を置いた行の下端に付く。Chromium でも起きるが、印の位置は読めないので、原因の CSS を見る。
type itemFigure struct {
	Kind  string  `json:"kind"`  // mermaid / plantuml / wavedrom
	Line  bool    `json:"line"`  // 器の先頭に、高さ 0 の行があるか
	Look  string  `json:"look"`  // その行の、書体の並びの先頭 / 文字の大きさ / 行の高さ
	Text  string  `json:"text"`  // 項目の文字の行の、同じ値
	Shift float64 `json:"shift"` // 行があることで、図の上端が動いた長さ（px）
	Grow  float64 `json:"grow"`  // 行があることで、項目の高さが増えた長さ（px）
}

// smokeItemFigures は、見る図の種類の並び。maxFigureShift は、図の位置と項目の高さの差の許容（px。計算の丸めの分）。
var smokeItemFigures = []string{"mermaid", "plantuml", "wavedrom"}

const maxFigureShift = 0.1

// checkItemFigures は、図から始まる項目の印が、文字から始まる項目と同じ高さに置かれ、図を動かさないことを見る。
func checkItemFigures(set *failureSet, stage githubStage) {
	if len(stage.ItemHeads.Figures) != len(smokeItemFigures) {
		set.add(fmt.Sprintf("図から始まる項目が %d 個（%d 個を期待）", len(stage.ItemHeads.Figures), len(smokeItemFigures)), 0)
		return
	}
	for i, figure := range stage.ItemHeads.Figures {
		switch want := smokeItemFigures[i]; {
		case figure.Kind != want:
			set.add(fmt.Sprintf("図から始まる項目が %q（%q を期待）", figure.Kind, want), i)
		case !figure.Line:
			set.add(fmt.Sprintf("%s の図から始まる項目に、項目の印を置く行が無い（印が図の下端に出る。BUG-249）", want), i)
		case figure.Look != figure.Text:
			set.add(fmt.Sprintf("%s の図から始まる項目の印の行が %q（文字の行と同じ %q を期待）", want, figure.Look, figure.Text), i)
		case math.Abs(figure.Shift) > maxFigureShift || math.Abs(figure.Grow) > maxFigureShift:
			set.add(fmt.Sprintf("%s の図から始まる項目の印の行が、図を %.1fpx、項目の高さを %.1fpx 変えている", want, figure.Shift, figure.Grow), i)
		}
	}
}

// smokeItemHeads は testdata/smoke.md の、項目の頭の印の並び。**人が書いた値**（UT-031）。
var smokeItemHeads = []itemHead{
	{Text: "table", Kind: "table"}, {Text: "wrapped", Kind: "table"}, {Text: "captiontext first", Kind: "text"},
	{Text: "after empty", Kind: "text"}, {Text: "", Kind: "rule"},
}

// itemDropsWant は、印の行を下げる長さ（px）。**人が書いた値**（UT-031）: 2 行の表は、文字 1 行（既定の表示は 25.6、GitHub view は 24）、
// 水平線の後ろの表は、水平線の太さと下の余白（1 + 24）。画面の側が切り上げるので、1.5 までの差を許す。
var itemDropsWant = map[bool][]float64{false: {0, 25.6, 25}, true: {0, 24, 25}}

// checkItemDrops は、1 行目の高い表と水平線の後ろの表で、印の行が表の 1 行目まで下がることを見る（BUG-223）。
func checkItemDrops(set *failureSet, stage githubStage) {
	want := itemDropsWant[stage.On]
	if len(stage.ItemHeads.Drops) != len(want) {
		set.add(fmt.Sprintf("印の行を下げた長さが %d 個（%d 個を期待）", len(stage.ItemHeads.Drops), len(want)), 0)
		return
	}
	for i, name := range []string{"1 行目が文字 1 行の表", "1 行目が 2 行の表", "水平線の後ろの表"} {
		if got := stage.ItemHeads.Drops[i]; math.Abs(got-want[i]) > 1.5 {
			set.add(fmt.Sprintf("%sで、印の行を %.1fpx 下げている（%.1fpx を期待）", name, got, want[i]), i)
		}
	}
}

// checkItemHeads は、印の行が要る項目だけに印が付き、行を足すのが要るエンジンだけであることを見る。
func checkItemHeads(set *failureSet, stage githubStage) {
	if got := stage.ItemHeads.Measured; got != "" {
		set.add(fmt.Sprintf("Chromium で、項目の印の行を足すと決めた（%q）", got), 0)
	}
	if len(stage.ItemHeads.Heads) != len(smokeItemHeads) {
		set.add(fmt.Sprintf("項目の頭の印が %d 個（%d 個を期待）", len(stage.ItemHeads.Heads), len(smokeItemHeads)), 0)
		return
	}
	for i, head := range stage.ItemHeads.Heads {
		switch want := smokeItemHeads[i]; {
		case head.Text != want.Text || head.Kind != want.Kind:
			set.add(fmt.Sprintf("項目の頭の印が %q の %q（%q の %q を期待）", head.Text, head.Kind, want.Text, want.Kind), i)
		case head.Idle:
			set.add(fmt.Sprintf("項目 %q に、要らないエンジンで印の行を足している", want.Text), i)
		case !head.Made:
			set.add(fmt.Sprintf("項目 %q に、要るエンジンでも印の行が出ない", want.Text), i)
		}
	}
}
