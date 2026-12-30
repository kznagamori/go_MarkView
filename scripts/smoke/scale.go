package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 表示スケールを変えたときの Mermaid のラベルの検査（BR-054, E2E-109, MD-080, UI-012, IMP-231, UT-834。BUG-083）。
//
// Mermaid 12 は、ラベルの幅を測り、折り返しの幅と**ちょうど等しい**ときだけ折り返した。表示スケールが 175 % などのとき、
// 測った幅にはごく小さな誤差が乗るため、長いラベルが折り返されず、文字が途中で切れた。13 は等しいかどうかで比べないので
// 手当てを外したが（4.168.0）、**検査は残す**。ほかの部は 100 % でしか描かないので、この部だけ 175 % で起動して描く。
//
// **題（title:）のある図も、ここで見る**（BUG-082）。縮めて出す横長の図の題が出ていることも確かめる。
//
// **文書を離れるときに履歴へ記録する位置（IMP-311）も、ここで見る**（BUG-136。4.197.0）。表示スケールが 100 % でないと、
// scrollTop は端数になる。Go の SetScrollTop は int で受けるので、端数のまま渡すと断られ、文書を開く操作まで止まっていた。

// scaleFactor は表示スケール。**Windows の標準の選択肢のうち、誤差が乗るもの**（ほかは 350 %）。
const scaleFactor = 1.75

const (
	// scaleWrapped は、2 行以上に折り返したラベルとみなす高さ（px）。1 行は 24 px 前後、2 行は 48 px 前後。
	scaleWrapped = 36

	// scaleNode は、Mermaid がふつうのノードのラベルに取る幅（px）。これより広い 1 行のラベルは、切れ目の無い語である。
	scaleNode = 120

	// scaleSlack は、文字の大きさが器の大きさを超えてもよい差（px）。器は整数に丸められる。
	scaleSlack = 2

	// scaleShrunk は、縮めて出す図とみなす縮尺。縮めた図は、これより小さく出ていなければ、確かめたことにならない。
	scaleShrunk = 0.5

	// scaleRound は、記録する位置が画面の位置とずれてよい差（px）。整数に丸める分だけ。
	scaleRound = 0.5
)

// scaleDiagram は決めた図 1 つ。**ラベルは英語にする**——CI の Linux に日本語の書体が無くても、折り返す長さになる。
type scaleDiagram struct {
	Name   string
	Title  string // 図の題。mindmap は題を持てない
	Source string
	Shrunk bool // 本文の幅よりずっと広く、縮めて出す図（長いラベルは持たない）
	Word   bool // 切れ目の無い長い語を持つ図（折り返さずに 1 行で出る）
	Keys   int  // ラベルに書いた <kbd> の数
	Codes  int  // ラベルに書いた <code> の数
}

const scaleLabel = "This label is long enough to wrap onto several lines at the width that Mermaid allows"

const scaleKeys = "Press <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>S</kbd> to save, wait, then press <kbd>Enter</kbd>"

const scaleCodes = "Use <code>GET</code>, <code>PUT</code>, <code>POST</code>, <code>HEAD</code>, <code>PATCH</code>, or <code>DELETE</code> here"

// scaleDiagrams は、折り返しの決め方（上の「ちょうど等しい」）を通る図種別を 1 つずつ置く。
var scaleDiagrams = []scaleDiagram{
	{Name: "flowchart", Title: "Titled flowchart", Source: "flowchart LR\n  A[\"" + scaleLabel + "\"] -- \"" + scaleLabel + "\" --> B[ok]"},
	{Name: "stateDiagram", Title: "Titled states", Source: "stateDiagram-v2\n  state \"" + scaleLabel + "\" as s1\n  s1 --> s2 : " + scaleLabel},
	{Name: "classDiagram", Title: "Titled classes", Source: "classDiagram\n  A --> B : " + scaleLabel},
	{Name: "erDiagram", Title: "Titled entities", Source: "erDiagram\n  A ||--o{ B : \"" + scaleLabel + "\""},
	{Name: "mindmap", Source: "mindmap\n  root((root))\n    " + scaleLabel},

	// **切れ目の無い長い語は、箱をその幅に広げて 1 行で出る。** 本文の overflow-wrap を図が引き継ぐと、描いた後に 2 行へ
	// 割れて、下の行が箱からはみ出す（MD-080, IMP-231。4.168.0）。
	{Name: "切れ目の無い語", Title: "Titled word", Source: "flowchart LR\n  A[openFromLinkAndApplyState] --> B[ok]", Word: true},

	// **ラベルの <kbd> に、余白や別の字の大きさを当てない。** 箱の大きさは、それの当たらない所で測るので、描いた後に広がって
	// 切れる。倍率を上げると、余白だけがさらに大きくなった（BUG-206。4.281.0）。
	{Name: "キー表記", Title: "Titled keys", Source: "flowchart LR\n  A[\"" + scaleKeys + "\"] -- \"<kbd>Enter</kbd>\" --> B[\"<kbd>Ctrl</kbd><br><kbd>Shift</kbd><br><kbd>S</kbd>\"]", Keys: 8},

	// **ラベルの <code> にも、余白や別の字の大きさを当てない**（<kbd> と同じ）。短いコードが並ぶと、余白の分だけ行が増える。長い
	// コードは、箱の折り返しの幅より広い（BUG-218。4.293.0）。
	{Name: "コード", Title: "Titled code", Source: "flowchart LR\n  A[\"" + scaleCodes + "\"] --> B[\"Web Desktop<br/><code>localhost:8082/desktop/index.html</code>\"]", Codes: 7},

	// 縮めて出す横長の図。4.158.0〜4.167.0 の、枠と中身を比べる確かめが、縮尺によって題のある正常な図を弾いたことが
	// ある（BUG-082 の 5.3）。丸め方は縮尺で変わるので、縮尺の違う図をいくつか置く。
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
	DPR      float64        `json:"dpr"` // ページの devicePixelRatio
	Diagrams []scaledResult `json:"diagrams"`

	RecordError string         `json:"recordError"` // navigate.js の recordScroll を呼べなかった理由
	Records     []scaledRecord `json:"records"`     // 見出しへ移るたびに、recordScroll を呼んだ結果（見出しの数だけ）
	Refused     string         `json:"refused"`     // Go が断ったときに、recordScroll が投げた例外。無ければ空
}

// scaledRecord は、見出し 1 つへ移って recordScroll を呼んだ結果（BUG-136）。
type scaledRecord struct {
	Shown float64  `json:"shown"` // 画面の scrollTop
	Sent  *float64 `json:"sent"`  // SetScrollTop に渡った値。呼ばれなければ nil
	Error string   `json:"error"` // recordScroll が投げた例外。無ければ空
}

type scaledResult struct {
	SVG    int           `json:"svg"`
	Error  string        `json:"error"`  // .mermaid-error の文言
	Title  string        `json:"title"`  // 図の題の文字
	Scale  float64       `json:"scale"`  // 縮尺（表示の幅 / 図の枠の幅）
	Labels []scaledLabel `json:"labels"` // 文字のある HTML のラベル（foreignObject）
	Keys   int           `json:"keys"`   // ラベルの中の <kbd> の数
	Codes  int           `json:"codes"`  // ラベルの中の <code> の数

	Zoomed []scaledLabel `json:"zoomed"` // 描き直さずに、本文の倍率を 200 % にして測り直したラベル（BUG-206）
}

type scaledLabel struct {
	Width  float64 `json:"width"`  // 器の幅（図の座標）
	Height float64 `json:"height"` // 器の高さ
	Text   float64 `json:"text"`   // 中の文字の幅

	TextHeight float64 `json:"textHeight"` // 中の文字の高さ（図の座標）
	Over       float64 `json:"over"`       // 文字が器の左右の端より外へ出た幅（図の座標。収まっていれば 0 以下）
}

// checkScale は scale 部の判定。
func checkScale(_ renderer.Result, _ goVisible, got report) []string {
	return slices.Concat(checkCommon(got), checkScaledLabels(got.Scale), checkScaledRecords(got.Scale))
}

// checkScaledRecords は、端数の位置から文書を離れるときに、整数を Go へ渡すことを判定する（UT-834。BUG-136。IMP-311）。
// **空なら合格。** 端数の位置が 1 つも無ければ、確かめたことにならない。
func checkScaledRecords(got scaleReport) []string {
	if got.RecordError != "" {
		return []string{"位置の記録: recordScroll を呼べない: " + got.RecordError}
	}

	if len(got.Records) != len(scaleDiagrams) {
		return []string{fmt.Sprintf("位置の記録: 記録が %d 件（見出しの数の %d 件を期待）", len(got.Records), len(scaleDiagrams))}
	}

	var failures []string

	fractions, bad, first := 0, 0, ""

	for _, r := range got.Records {
		if r.Shown != math.Trunc(r.Shown) {
			fractions++
		}

		if reason := checkRecord(r); reason != "" {
			if bad++; bad == 1 {
				first = reason
			}
		}
	}

	if bad > 0 {
		failures = append(failures, fmt.Sprintf("位置の記録: %d 件のうち %d 件が誤り（初めのもの: %s）", len(got.Records), bad, first))
	}

	if fractions == 0 {
		failures = append(failures, "位置の記録: 端数の位置が 1 つも無い（端数のときを確かめられていない）")
	}

	if got.Refused != "" {
		failures = append(failures, "位置の記録: 記録を断られると例外を投げる（文書を開く操作まで止まる。IMP-311）: "+got.Refused)
	}

	return failures
}

// checkRecord は記録 1 件の理由を返す。問題が無ければ空。
func checkRecord(r scaledRecord) string {
	switch {
	case r.Sent == nil:
		return "Go へ渡していない " + r.Error
	case *r.Sent != math.Trunc(*r.Sent):
		return fmt.Sprintf("整数でない値 %v を渡した（Go は int で受ける。BUG-136）", *r.Sent)
	case math.Abs(*r.Sent-r.Shown) > scaleRound:
		return fmt.Sprintf("画面の位置 %v に、%v を渡した", r.Shown, *r.Sent)
	case r.Error != "":
		return "例外: " + r.Error
	}

	return ""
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
		return fmt.Sprintf("図が出ていない（svg=%d 理由=%q）", got.SVG, got.Error)
	}

	if got.Title != want.Title {
		return fmt.Sprintf("題が %q（%q を期待）", got.Title, want.Title)
	}

	if got.Keys != want.Keys {
		return fmt.Sprintf("ラベルの <kbd> が %d 個（%d 個を期待）", got.Keys, want.Keys)
	}

	if got.Codes != want.Codes {
		return fmt.Sprintf("ラベルの <code> が %d 個（%d 個を期待）", got.Codes, want.Codes)
	}

	if len(got.Zoomed) != len(got.Labels) {
		return fmt.Sprintf("倍率 200 %% で測り直したラベルが %d 個（%d 個を期待）", len(got.Zoomed), len(got.Labels))
	}

	wrapped, words := 0, 0

	for _, label := range got.Labels {
		if reason := clipped(label); reason != "" {
			return reason
		}

		switch {
		case label.Height >= scaleWrapped:
			wrapped++
		case label.Width > scaleNode:
			words++
		}
	}

	for _, label := range got.Zoomed {
		if reason := clipped(label); reason != "" {
			return "倍率 200 %: " + reason + "（図は倍率に従わない。BUG-206）"
		}
	}

	if want.Shrunk {
		if got.Scale <= 0 || got.Scale > scaleShrunk {
			return fmt.Sprintf("縮尺が %.2f（%.2f 以下を期待。縮めた図を確かめられていない）", got.Scale, scaleShrunk)
		}

		return ""
	}

	if want.Word {
		if words == 0 {
			return "1 行の長い語が無い（切れ目の無い語を確かめられていない）"
		}

		return ""
	}

	if wrapped == 0 {
		return "折り返したラベルが無い（折り返しを確かめられていない）"
	}

	return ""
}

// clipped は、ラベル 1 つの文字が器に収まらない理由を返す。収まっていれば空。
func clipped(label scaledLabel) string {
	if label.Text > label.Width+scaleSlack {
		return fmt.Sprintf("ラベルの文字が切れている（器 %.0f px に文字 %.0f px。BUG-083）", label.Width, label.Text)
	}

	if label.Over > scaleSlack {
		return fmt.Sprintf("ラベルの文字が横へずれて、器から %.0f px はみ出している（器 %.0f px に文字 %.0f px。BUG-218）", label.Over, label.Width, label.Text)
	}

	if label.TextHeight > label.Height+scaleSlack {
		return fmt.Sprintf("ラベルの文字が下へはみ出している（器 %.0f px に文字 %.0f px。描いた後に折り返しが増えた。IMP-231）", label.Height, label.TextHeight)
	}

	return ""
}
