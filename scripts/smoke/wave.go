package main

import (
	"fmt"
	"strings"
)

// WaveDrom の描画の検査（BR-054, E2E-109 の 14, FR-150, MD-088, MD-089, NFR-030, IMP-234, DSP-274, UT-825）。
//
// ページは本番の wave.js（lazy.js が再 export する）に、smoke.md の WaveDrom のブロックを **Light と Dark の両方で**
// 描かせ、ブロックごとの事実を返すだけである。期待する値はここにリテラルで持つ（UT-031）。**waveskin.js の置き換えの
// 表から読み取らない**——読み取ると、表から行が消えたときに期待も一緒に消える。

// 検証用文書（testdata/smoke.md）の GFM の WaveDrom のブロックの名前。**testdata/smoke.md と一致させる。**
const (
	waveSignal     = "signal"     // 標準の形の波形
	waveNarrow     = "narrow"     // config.skin が narrow の波形
	waveReg        = "reg"        // ビットの配置
	waveAssign     = "assign"     // 論理回路
	waveExpression = "expression" // 式で書いた原文（描けない）
	waveTooLarge   = "toolarge"   // 大きさの上限を超える原文（描けない）
)

// waveDrawable は描ける 4 つ。**減らさない**——narrow を外すと、Dark の色の置き換えの表（DSP-274）を 1 度も通らない
// まま合格する（標準の形の Dark は、WaveDrom の dark スキンをそのまま使う）。
var waveDrawable = []string{waveSignal, waveNarrow, waveReg, waveAssign}

// waveBlockName は原文からブロックの名前を返す。分からなければ空。**順に見る**（後ろほど広い条件）。
func waveBlockName(source string) string {
	for _, rule := range []struct{ mark, name string }{
		{"smokeWaveProbe", waveExpression},
		{"period: 1000000", waveTooLarge},
		{`skin: "narrow"`, waveNarrow},
		{"{ signal:", waveSignal},
		{"{ reg:", waveReg},
		{"{ assign:", waveAssign},
	} {
		if strings.Contains(source, rule.mark) {
			return rule.name
		}
	}

	return ""
}

// 理由の文言（MD-088, IMP-290）。
const (
	waveSyntaxPrefix = "WaveDrom: invalid character"
	waveSyntaxSuffix = "JavaScript expressions are not supported."
	waveLargeReason  = "This diagram is too large to draw."

	waveSrcPrefix = "data:image/svg+xml" // img の src の頭（MD-089 の 2）
)

// WaveDrom の標準の色と、Dark で使う色（DSP-274）。どれも小文字の 6 桁で書く（normalizeColor）。
var waveBrightFills = []string{"#ffffb4", "#ffe0b9", "#b9e0ff", "#ccfdfe", "#cdfdc5", "#f0c1fb", "#f5c2c0"}

// waveArrowOrigins は矢印のもとの色。先のある線と、先の無い線（#00f）で違う。
var waveArrowOrigins = []string{"#0041c4", "#0000ff"}

const (
	waveDarkArrow = "#58a6ff"
	waveDarkText  = "#ffffff"
)

// waveReport は WaveDrom の描画の結果（collectwave.js と対になる）。
type waveReport struct {
	Imported bool   `json:"imported"` // lazy.js が WaveDrom の描画の関数を持つか
	Error    string `json:"error"`    // 無かった理由

	// ProbeBefore は描く前に window.smokeWaveProbe が undefined だったか、Probe は描いた後の値（undefined なら空）。
	ProbeBefore bool   `json:"probeBefore"`
	Probe       string `json:"probe"`

	Light []waveBlock `json:"light"`
	Dark  []waveBlock `json:"dark"`
}

// waveBlock は WaveDrom のブロック 1 つの事実。
type waveBlock struct {
	Block  int    `json:"block"`  // 図のブロックの一覧（refReport.Blocks）の何番目か。無ければ -1
	Source string `json:"source"` // data-source の値

	Images int    `json:"images"` // 図の器の中の img の数
	Src    string `json:"src"`    // src の頭
	Width  int    `json:"width"`  // naturalWidth
	Height int    `json:"height"` // naturalHeight
	Error  string `json:"error"`  // 理由の行の文字

	// InlineSVG は図の器（.wavedrom-rendered）の中の svg の数。**ブロックの全体では数えない**——右上のボタンの
	// 絵柄も svg である。
	InlineSVG int `json:"inlineSvg"`

	Colors waveColors  `json:"colors"`
	Curves []waveCurve `json:"curves"` // data: URL を解いた SVG の曲線（wavecurve.go。BUG-130。4.187.0）
}

// waveColors は data: URL を解いた SVG の色。3 つに分けて見る（UT-825。4.134.0）。
type waveColors struct {
	Marks  []string `json:"marks"`  // (a) <style> の .s<番号> の規則の fill と stroke
	Text   string   `json:"text"`   // (b) <style> の text の規則の fill（fill を持つ最後のもの。無ければ空）
	Styles []string `json:"styles"` // (c) 要素の style 属性の fill と stroke（矢印の線と、marker とその中）
}

// gfmWaves は WaveDrom のブロックのうち、一覧で GFM の由来のものだけを返す。生 HTML で偽装したものは目印の照合
// （UT-815 のケース 33〜35）が見る。
func gfmWaves(layout refLayout, blocks []waveBlock) []waveBlock {
	var out []waveBlock

	for _, block := range blocks {
		if block.Block >= 0 && block.Block < len(layout.Blocks) && layout.Blocks[block.Block].Origin == originGFM {
			out = append(out, block)
		}
	}

	return out
}

// checkWaveDrom は WaveDrom の図を判定する（UT-825）。**空なら合格。** blocks は GFM の由来のものだけを渡す。
func checkWaveDrom(got waveReport) []string {
	// **読めなければ 1 件だけ報告する**（UT-825 のケース 13。UT-811 のケース 8 と同じ）。
	if !got.Imported {
		return []string{"WaveDrom: wave.js を読めない: " + got.Error}
	}

	var failures []string

	// **式が実行されていないことを、表示とは別に見る**（MD-089。ケース 4）。理由の行が出ていても、実行された後かも
	// しれない。描く前に undefined でなければ、変わったかどうかを見分けられない。
	switch {
	case !got.ProbeBefore:
		failures = append(failures, "WaveDrom: 式が触る値が、描く前から undefined でない（検査が成り立たない）")
	case got.Probe != "":
		failures = append(failures,
			fmt.Sprintf("WaveDrom: 原文が JavaScript として実行された（式が触る値が %q になった。MD-089, NFR-030）", got.Probe))
	}

	for _, theme := range []struct {
		name   string
		blocks []waveBlock
		dark   bool
	}{{"Light", got.Light, false}, {"Dark", got.Dark, true}} {
		failures = append(failures, checkWaveTheme(theme.name, theme.blocks, theme.dark)...)
	}

	return failures
}

// checkWaveTheme は 1 つのテーマで描いた結果を見る。
func checkWaveTheme(theme string, blocks []waveBlock, dark bool) []string {
	var failures []string

	fail := func(name, format string, args ...any) {
		failures = append(failures, fmt.Sprintf("WaveDrom（%s）: %s: %s", theme, name, fmt.Sprintf(format, args...)))
	}

	byName := map[string]waveBlock{}
	for _, block := range blocks {
		name := waveBlockName(block.Source)
		if name == "" {
			fail("?", "見分けられないブロックがある（testdata/smoke.md と wave.go の食い違い）: %q", block.Source)

			continue
		}

		byName[name] = block
	}

	for _, name := range waveDrawable {
		block, ok := byName[name]
		if !ok {
			fail(name, "図が文書に見つからない")

			continue
		}

		checkWaveDrawn(block, func(format string, args ...any) { fail(name, format, args...) })

		if (name == waveSignal || name == waveNarrow) && block.Images == 1 {
			for _, line := range checkWaveCurves(block.Curves) {
				fail(name, "%s", line)
			}
		}

		if dark && (name == waveSignal || name == waveNarrow) && block.Images == 1 {
			checkWaveDark(block.Colors, func(format string, args ...any) { fail(name, format, args...) })
		}
	}

	if block, ok := byName[waveExpression]; !ok {
		fail(waveExpression, "原文が文書に見つからない")
	} else {
		if block.Images != 0 {
			fail(waveExpression, "式で書いた原文に図が出た（JSON5 で読んでいない。MD-089）")
		}

		if !strings.HasPrefix(block.Error, waveSyntaxPrefix) || !strings.HasSuffix(block.Error, waveSyntaxSuffix) {
			fail(waveExpression, "理由が %q（%q で始まり %q で終わるのを期待。MD-088, IMP-234）",
				block.Error, waveSyntaxPrefix, waveSyntaxSuffix)
		}
	}

	if block, ok := byName[waveTooLarge]; !ok {
		fail(waveTooLarge, "原文が文書に見つからない")
	} else {
		if block.Images != 0 {
			fail(waveTooLarge, "上限を超える原文に図が出た（大きさの見積もりで止めていない。MD-088）")
		}

		if block.Error != waveLargeReason {
			fail(waveTooLarge, "理由が %q（%q を期待。描き始めてから失敗していないか。MD-088）", block.Error, waveLargeReason)
		}
	}

	return failures
}

// checkWaveDrawn は描けるはずのブロック 1 つを見る（ケース 1・2・3・7・8・17）。
func checkWaveDrawn(block waveBlock, fail func(string, ...any)) {
	// **SVG を本文へ直に入れない**（MD-089 の 2）。WaveDrom の SVG は `text { … }` のような規則を持ち、本文やほかの
	// 図の見た目まで変える。img があっても見る。
	if block.InlineSVG != 0 {
		fail("図の器の中に svg が直に %d 個入っている（img で出す。MD-089）", block.InlineSVG)
	}

	if block.Error != "" {
		fail("理由の行が出ている: %s", block.Error)
	}

	if block.Images != 1 {
		fail("img が %d 個（1 個を期待）", block.Images)

		return
	}

	if !strings.HasPrefix(block.Src, waveSrcPrefix) {
		fail("img の src が %q で始まっていない（%q。MD-089）", waveSrcPrefix, block.Src)
	}

	if block.Width <= 0 || block.Height <= 0 {
		fail("img の大きさが %d×%d（大きさの無い画像は描けたとは言えない）", block.Width, block.Height)
	}
}

// checkWaveDark は Dark の波形の色を見る（DSP-274, MD-088, IMP-234。ケース 9〜11・16・18）。
func checkWaveDark(colors waveColors, fail func(string, ...any)) {
	marks, styles := normalizeColors(colors.Marks), normalizeColors(colors.Styles)

	// **色を 1 つも読み取れていなければ、「残っていない」も確かめられない**（ケース 18。4.135.0）。
	if len(marks) == 0 {
		fail("マスの色の規則（.s<番号>）を 1 つも読み取れない（SVG の形が変わった。色の検査が何も見ていない）")
	}

	for _, bright := range waveBrightFills {
		if containsString(marks, bright) {
			fail("明るいマスの色 %s が残っている（白地に白い文字のマスができる。DSP-274 の置き換えの表が古い）", bright)
		}
	}

	if got := normalizeColor(colors.Text); got != waveDarkText {
		fail("文字の規則の色が %q（%s を期待。信号の名前が暗い地で読めない。IMP-234）", colors.Text, waveDarkText)
	}

	if !containsString(styles, waveDarkArrow) {
		fail("矢印の色 %s が無い（WaveDrom のままの青は、暗い地でほとんど見えない。MD-088）", waveDarkArrow)
	}

	// **もとの色が残っていないことも見る**——矢印の色は矢じりの定義にも現れるので、あることだけを見ると、線が濃い
	// 青のまま残っても通る。
	for _, origin := range waveArrowOrigins {
		if containsString(styles, origin) {
			fail("矢印のもとの色 %s が残っている（DSP-274）", origin)
		}
	}
}

// normalizeColor は色の書き方をそろえる（小文字にし、#abc を #aabbcc に広げる）。WaveDrom のスキンは両方の書き方を
// 持つ。**16 進の色でないもの（none・white など）は小文字にするだけで返す。**
func normalizeColor(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	if len(value) != 4 || value[0] != '#' {
		return value
	}

	out := []byte{'#'}
	for i := 1; i < 4; i++ {
		out = append(out, value[i], value[i])
	}

	return string(out)
}

func normalizeColors(values []string) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = normalizeColor(value)
	}

	return out
}
