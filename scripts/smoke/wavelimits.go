package main

import (
	"fmt"
	"strings"
)

// WaveDrom の大きさの見積もりの検査（BR-054, E2E-109 の 14, MD-088, IMP-234, UT-825 の checkWaveLimits）。
//
// ページは本番の waveskin.js の exceedsLimits を、下の表の入力で呼んで返すだけである（UT-814 と同じ形）。**すり抜けると、
// WaveDrom の処理は途中で止められず、画面が固まる。** 期待はここにリテラルで持つ（UT-031）。**31 章の UT-825 の表が正
// である。** 入力は JSON5 の原文で持ち、ページで本番と同じ JSON5.parse に通す（Infinity と NaN は JSON で渡せない）。

// waveLimitCase は UT-825 の表の 1 行のうちの 1 入力。
type waveLimitCase struct {
	Row    int    // UT-825 の表（exceedsLimits の入力）の番号
	Name   string // 失敗の文言に出す呼び名（原文は長いので出さない）
	Source string // JSON5 の原文
	Want   bool   // 上限を超えるか
}

// waveLane は信号 1 本の原文を作る。wave は「p」の後ろに「.」を並べて length 文字にする。extra は後ろに足す項目。
func waveLane(length int, extra string) string {
	return fmt.Sprintf(`{ name: "a", wave: "p%s"%s }`, strings.Repeat(".", length-1), extra)
}

// waveLanes は同じ信号を count 本並べる。
func waveLanes(count int, lane string) string {
	return strings.Repeat(lane+", ", count)
}

// waveGate は、入力を inputs 個持つゲート 1 つの論理回路を作る。節の数は inputs + 4（外側の配列の要素 1、その中の
// 出力の名前とゲートの 2、ゲートの記号の 1）。
func waveGate(inputs int) string {
	return `{ assign: [["out", ["&", ` + strings.Repeat(`"a", `, inputs) + `]]] }`
}

// waveLimitCases は UT-825 の exceedsLimits の表（19 行）。**1 行に入力が複数あるものは入力ごとに分ける。**
var waveLimitCases = []waveLimitCase{
	{1, "部品の数がちょうど 50,000", `{ signal: [` + waveLanes(20, waveLane(25, ", period: 50")) + `] }`, false},
	{2, "部品の数が 50,002", `{ signal: [` + waveLanes(20, waveLane(25, ", period: 50")) + waveLane(1, "") + `] }`, true},
	{3, "period が文字列の 1e6", `{ signal: [` + waveLane(1, `, period: "1e6"`) + `] }`, true},
	{4, "period が Infinity", `{ signal: [` + waveLane(1, ", period: Infinity") + `] }`, true},
	{4, "period が NaN", `{ signal: [` + waveLane(1, ", period: NaN") + `] }`, false},
	{5, "負の period と混ぜて打ち消す", `{ signal: [` + waveLanes(40, waveLane(25, ", period: 50")) +
		waveLanes(20, waveLane(25, ", period: -50")) + `] }`, true},
	{6, "hscale が 1,000（100 に丸める）", `{ signal: [` + waveLane(10, "") + `], config: { hscale: 1000 } }`, false},
	{7, "period が読めない文字列", `{ signal: [` + waveLane(10, `, period: "abc"`) + `] }`, false},
	{8, "入れ子のグループの中の巨大な period", `{ signal: [["g", ["h", ` + waveLane(1, ", period: 1000000") + `]]] }`, true},
	{9, "部品の数は内側で、幅が 400,000 px", `{ signal: [` + waveLane(1, ", period: 10000") + `] }`, true},
	{10, "bits の合計が 4,096", `{ reg: [{ bits: 4000 }, { bits: 96 }] }`, false},
	{10, "bits の合計が 4,097", `{ reg: [{ bits: 4000 }, { bits: 97 }] }`, true},
	{11, "bits が -5,000 と 5,000", `{ reg: [{ bits: -5000 }, { bits: 5000 }] }`, true},
	{12, "lanes が 512", `{ reg: [{ bits: 8 }], config: { lanes: 512 } }`, false},
	{12, "lanes が 513", `{ reg: [{ bits: 8 }], config: { lanes: 513 } }`, true},
	{13, "hspace が 100,000", `{ reg: [{ bits: 8 }], config: { hspace: 100000 } }`, false},
	{13, "hspace が 100,001", `{ reg: [{ bits: 8 }], config: { hspace: 100001 } }`, true},
	{14, "節が 2,000", waveGate(1996), false},
	{14, "節が 2,001", waveGate(1997), true},
	{15, "読めない period の隣の巨大な period", `{ signal: [` + waveLane(1, `, period: "abc"`) + ", " +
		waveLane(1, ", period: 1000000") + `] }`, true},
	{16, "hscale が 100 で wave が 25 文字", `{ signal: [` + waveLane(25, "") + `], config: { hscale: 100 } }`, false},
	{16, "hscale が 100 で wave が 26 文字", `{ signal: [` + waveLane(26, "") + `], config: { hscale: 100 } }`, true},
	{17, "信号が 3,333 本", `{ signal: [` + waveLanes(3333, waveLane(1, "")) + `] }`, false},
	{17, "信号が 3,334 本", `{ signal: [` + waveLanes(3334, waveLane(1, "")) + `] }`, true},
	{18, "vspace が 1,000 で lanes が 100", `{ reg: [{ bits: 8 }], config: { vspace: 1000, lanes: 100 } }`, false},
	{18, "vspace が 1,000 で lanes が 101", `{ reg: [{ bits: 8 }], config: { vspace: 1000, lanes: 101 } }`, true},
	{19, "lanes が -5 で vspace が 1,000,000", `{ reg: [{ bits: 8 }], config: { vspace: 1000000, lanes: -5 } }`, true},
}

// waveLimitInputs はページへ渡す入力（**期待値は渡さない**）。
func waveLimitInputs() []string {
	inputs := make([]string, len(waveLimitCases))
	for i, c := range waveLimitCases {
		inputs[i] = c.Source
	}

	return inputs
}

// waveLimitReport は exceedsLimits を呼んだ結果（collectwave.js の collectWaveLimits と対になる）。
type waveLimitReport struct {
	Imported bool              `json:"imported"`
	Error    string            `json:"error"`
	Results  []waveLimitResult `json:"results"`
}

// waveLimitResult は 1 回の呼び出しの結果。
type waveLimitResult struct {
	Value *bool  `json:"value"` // 真偽値でなければ nil
	Error string `json:"error"` // 例外の文言。無ければ空
}

// checkWaveLimits は見積もりが UT-825 の表どおりに答えるかを判定する。**空なら合格。**
func checkWaveLimits(got waveLimitReport) []string {
	if !got.Imported {
		return []string{"WaveDrom の大きさの見積もり: waveskin.js を読めない: " + got.Error}
	}

	// **件数が違えば、それだけを報告する**（順番で突き合わせるため、後ろはどれも意味を持たない）。
	if len(got.Results) != len(waveLimitCases) {
		return []string{fmt.Sprintf("WaveDrom の大きさの見積もり: 結果が %d 件（%d 件を期待。ケースの抜け）",
			len(got.Results), len(waveLimitCases))}
	}

	var failures []string

	for i, want := range waveLimitCases {
		res := got.Results[i]

		if res.Value != nil && *res.Value == want.Want {
			continue
		}

		actual := "真偽値ではない"
		if res.Value != nil {
			actual = fmt.Sprint(*res.Value)
		}

		if res.Error != "" {
			actual = "例外: " + res.Error
		}

		failures = append(failures, fmt.Sprintf("WaveDrom の大きさの見積もり: %s（UT-825 の %d）: 期待 %t、実際 %s（MD-088）",
			want.Name, want.Row, want.Want, actual))
	}

	return failures
}
