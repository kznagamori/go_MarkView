package main

import (
	"fmt"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 表示スケールを変えたときの Mermaid のラベルの検査（BR-054, E2E-109, MD-080, UI-012, IMP-231, UT-834。BUG-083）。
//
// Mermaid は、ラベルの幅を測り、折り返しの幅と**ちょうど等しい**ときだけ折り返す。表示スケールが 175 % などのとき、
// 測った幅にはごく小さな誤差が乗るため、長いラベルが折り返されず、文字が途中で切れた。ほかの部は 100 % でしか
// 描かないので、この部だけ、ブラウザを 175 % で起動して描く。
//
// **題（title:）のある図も、ここで見る**（BUG-082）。描き終えた図の枠と中身を比べる確かめ（IMP-231 の 2 段目）が、
// 題を中身に数えないと、題のある正常な図をすべて「描けなかった」に変えてしまう。

// scaleFactor は表示スケール。**Windows の標準の選択肢のうち、誤差が乗るもの**（ほかは 350 %）。
const scaleFactor = 1.75

const (
	// scaleWrapped は、2 行以上に折り返したラベルとみなす高さ（px）。1 行は 24 px 前後、2 行は 48 px 前後。
	scaleWrapped = 36

	// scaleSlack は、文字の幅が器の幅を超えてもよい差（px）。器の幅は整数に丸められる。
	scaleSlack = 2

	// scaleShrunk は、縮めて出す図とみなす縮尺。縮めた図は、これより小さく出ていなければ、確かめたことにならない。
	scaleShrunk = 0.5
)

// scaleDiagram は決めた図 1 つ。**ラベルは英語にする**——CI の Linux に日本語の書体が無くても、折り返す長さになる。
type scaleDiagram struct {
	Name   string
	Title  string // 図の題。mindmap は題を持てない
	Source string
	Shrunk bool // 本文の幅よりずっと広く、縮めて出す図（長いラベルは持たない）
}

const scaleLabel = "This label is long enough to wrap onto several lines at the width that Mermaid allows"

// scaleDiagrams は、折り返しの決め方（上の「ちょうど等しい」）を通る図種別を 1 つずつ置く。
var scaleDiagrams = []scaleDiagram{
	{Name: "flowchart", Title: "Titled flowchart", Source: "flowchart LR\n  A[\"" + scaleLabel + "\"] -- \"" + scaleLabel + "\" --> B[ok]"},
	{Name: "stateDiagram", Title: "Titled states", Source: "stateDiagram-v2\n  state \"" + scaleLabel + "\" as s1\n  s1 --> s2 : " + scaleLabel},
	{Name: "classDiagram", Title: "Titled classes", Source: "classDiagram\n  A --> B : " + scaleLabel},
	{Name: "erDiagram", Title: "Titled entities", Source: "erDiagram\n  A ||--o{ B : \"" + scaleLabel + "\""},
	{Name: "mindmap", Source: "mindmap\n  root((root))\n    " + scaleLabel},

	// **題は SVG の文字なので、縮めて出すと高さが画面の画素に丸められる。** 枠と中身の余白の差を図の座標で見ると、
	// 縮尺によって正常な図を弾く（BUG-082 の 5.3）。丸め方は縮尺で変わるので、縮尺の違う図をいくつか置く。
	{Name: "縮めた flowchart（12 段）", Title: "Titled chain", Source: scaleChain(12), Shrunk: true},
	{Name: "縮めた flowchart（16 段）", Title: "Titled chain", Source: scaleChain(16), Shrunk: true},
	{Name: "縮めた flowchart（24 段）", Title: "Titled chain", Source: scaleChain(24), Shrunk: true},
	{Name: "縮めた flowchart（32 段）", Title: "Titled chain", Source: scaleChain(32), Shrunk: true},
	{Name: "縮めた flowchart（40 段）", Title: "Titled chain", Source: scaleChain(40), Shrunk: true},
	{Name: "縮めた flowchart（60 段）", Title: "Titled chain", Source: scaleChain(60), Shrunk: true},
}

// scaleChain は、n 個のノードを横 1 列につないだ flowchart を作る。
func scaleChain(n int) string {
	var b strings.Builder

	b.WriteString("flowchart LR\n  N0")

	for i := 1; i < n; i++ {
		fmt.Fprintf(&b, " --> N%d", i)
	}

	return b.String()
}

// scaleDoc は決めた図を並べた文書を作る。
func scaleDoc() []byte {
	var b strings.Builder

	for _, d := range scaleDiagrams {
		fmt.Fprintf(&b, "## %s\n\n```mermaid\n", d.Name)

		if d.Title != "" {
			fmt.Fprintf(&b, "---\ntitle: %s\n---\n", d.Title)
		}

		b.WriteString(d.Source + "\n```\n\n")
	}

	return []byte(b.String())
}

// verifyScaleDoc は作った文書の図の数を見る。
func verifyScaleDoc(rendered renderer.Result, path string) error {
	if got := strings.Count(rendered.HTML, "data-mermaid"); got != len(scaleDiagrams) {
		return fmt.Errorf("%s の Mermaid の図が %d 個（%d 個を期待）", path, got, len(scaleDiagrams))
	}

	return nil
}

// scaleReport は描いた結果（collectmisc.js の collectScale と対になる）。
type scaleReport struct {
	DPR      float64        `json:"dpr"`     // ページの devicePixelRatio
	Snapped  int            `json:"snapped"` // 幅の誤差を直した回数（freshmeasure.js の stats）。表示するだけで、合否に使わない
	Checked  int            `json:"checked"` // 枠と中身を比べた図の数（同上。IMP-231 の 2 段目）
	Diagrams []scaledResult `json:"diagrams"`
}

type scaledResult struct {
	SVG    int           `json:"svg"`
	Error  string        `json:"error"`  // .mermaid-error の文言
	Title  string        `json:"title"`  // 図の題の文字
	Scale  float64       `json:"scale"`  // 縮尺（表示の幅 / 図の枠の幅）
	Labels []scaledLabel `json:"labels"` // 文字のある HTML のラベル（foreignObject）
}

type scaledLabel struct {
	Width  float64 `json:"width"`  // 器の幅（図の座標）
	Height float64 `json:"height"` // 器の高さ
	Text   float64 `json:"text"`   // 中の文字の幅
}

// checkScale は scale 部の判定。
func checkScale(_ renderer.Result, _ goVisible, got report) []string {
	return append(checkCommon(got), checkScaledLabels(got.Scale)...)
}

// checkScaledLabels は、175 % で描いた図のラベルが折り返されて、文字が切れていないことを判定する（UT-834）。
// **空なら合格。** 切れていないことだけでなく、**折り返したラベルがあること**も見る——ラベルが短ければ、何も測らずに通る。
func checkScaledLabels(got scaleReport) []string {
	if got.DPR != scaleFactor {
		return []string{fmt.Sprintf("表示スケール: devicePixelRatio が %v（%v を期待。ブラウザが表示スケールの指定を受け付けていない）",
			got.DPR, scaleFactor)}
	}

	if len(got.Diagrams) != len(scaleDiagrams) {
		return []string{fmt.Sprintf("表示スケール: 図が %d 個（%d 個を期待）", len(got.Diagrams), len(scaleDiagrams))}
	}

	var failures []string

	// **1 種類でも確かめていなければ落とす**——Mermaid が図種別の名前（aria-roledescription）を変えると、その種類は
	// 確かめられないまま通る。
	if got.Checked != len(scaleDiagrams) {
		failures = append(failures, fmt.Sprintf("表示スケール: 枠と中身を比べた図が %d 個（%d 個を期待。図種別の名前が変わったなら freshmeasure.js の FITTED を見直す）",
			got.Checked, len(scaleDiagrams)))
	}

	for i, want := range scaleDiagrams {
		if reason := checkScaled(want, got.Diagrams[i]); reason != "" {
			failures = append(failures, "表示スケール: "+want.Name+": "+reason)
		}
	}

	return failures
}

// checkScaled は図 1 つの理由を返す。問題が無ければ空。
func checkScaled(want scaleDiagram, got scaledResult) string {
	if got.Error != "" || got.SVG != 1 {
		return fmt.Sprintf("図が出ていない（svg=%d 理由=%q）。題のある正常な図を弾いていないか（BUG-082）", got.SVG, got.Error)
	}

	if got.Title != want.Title {
		return fmt.Sprintf("題が %q（%q を期待）", got.Title, want.Title)
	}

	wrapped := 0

	for _, label := range got.Labels {
		if label.Text > label.Width+scaleSlack {
			return fmt.Sprintf("ラベルの文字が切れている（器 %.0f px に文字 %.0f px。BUG-083）", label.Width, label.Text)
		}

		if label.Height >= scaleWrapped {
			wrapped++
		}
	}

	if want.Shrunk {
		if got.Scale <= 0 || got.Scale > scaleShrunk {
			return fmt.Sprintf("縮尺が %.2f（%.2f 以下を期待。縮めた図を確かめられていない）", got.Scale, scaleShrunk)
		}

		return ""
	}

	if wrapped == 0 {
		return "折り返したラベルが無い（折り返しを確かめられていない）"
	}

	return ""
}
