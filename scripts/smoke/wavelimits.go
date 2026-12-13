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
//
// **見積もりを通った入力は、そのまま WaveDrom に渡して図の木を作り、できた図の大きさを exceedsDrawn で確かめる**
// （4.137.0）。数をそろえずに渡す実装は、ここで返ってこない（表の 24）——検査は打ち切りの時間で落ちる。

// waveLimitCase は UT-825 の表の 1 行のうちの 1 入力。
type waveLimitCase struct {
	Row    int    // UT-825 の表（exceedsLimits の入力）の番号
	Name   string // 失敗の文言に出す呼び名（原文は長いので出さない）
	Source string // JSON5 の原文
	Want   bool   // 描く前の見積もりで上限を超えるか（exceedsLimits）
	Drawn  bool   // できた図で上限を超えるか（exceedsDrawn。Want が真なら呼ばないので見ない）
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

// waveFields は、8 ビットの欄の後ろに 0 ビットの欄を並べて、全部で count 個の欄を持つビットの配置を作る。
func waveFields(count int) string {
	return `{ reg: [{ bits: 8 }, ` + strings.Repeat("{ bits: 0 }, ", count-1) + `] }`
}

// waveEdges は、矢印を count 本持つ波形を作る。
func waveEdges(count int) string {
	return `{ signal: [{ name: "a", wave: "p.....", node: ".a.b." }], edge: [` + strings.Repeat(`"a~>b x", `, count) + `] }`
}

// waveLimitCases は UT-825 の exceedsLimits の表（30 行）。**1 行に入力が複数あるものは入力ごとに分ける。**
var waveLimitCases = []waveLimitCase{
	{Row: 1, Name: "部品の数がちょうど 10,000", Source: `{ signal: [` + waveLanes(20, waveLane(25, ", period: 10")) + `] }`},
	{Row: 2, Name: "部品の数が 10,002", Source: `{ signal: [` + waveLanes(20, waveLane(25, ", period: 10")) + waveLane(1, "") + `] }`, Want: true},
	{Row: 3, Name: "period が文字列の 1e6", Source: `{ signal: [` + waveLane(1, `, period: "1e6"`) + `] }`, Want: true},
	{Row: 4, Name: "period が Infinity", Source: `{ signal: [` + waveLane(1, ", period: Infinity") + `] }`, Want: true},
	{Row: 4, Name: "period が NaN", Source: `{ signal: [` + waveLane(1, ", period: NaN") + `] }`},
	{Row: 5, Name: "負の period と混ぜて打ち消す", Source: `{ signal: [` + waveLanes(40, waveLane(25, ", period: 10")) +
		waveLanes(20, waveLane(25, ", period: -10")) + `] }`, Want: true},
	{Row: 6, Name: "hscale が 1,000（100 に丸める）", Source: `{ signal: [` + waveLane(10, "") + `], config: { hscale: 1000 } }`},
	{Row: 7, Name: "period が読めない文字列", Source: `{ signal: [` + waveLane(10, `, period: "abc"`) + `] }`},
	{Row: 8, Name: "入れ子のグループの中の巨大な period", Source: `{ signal: [["g", ["h", ` + waveLane(1, ", period: 1000000") + `]]] }`, Want: true},
	{Row: 9, Name: "部品の数は内側で、幅が 120,000 px", Source: `{ signal: [` + waveLane(1, ", period: 3000") + `] }`, Want: true},
	{Row: 10, Name: "bits の合計が 4,096", Source: `{ reg: [{ bits: 4000 }, { bits: 96 }] }`},
	{Row: 10, Name: "bits の合計が 4,097", Source: `{ reg: [{ bits: 4000 }, { bits: 97 }] }`, Want: true},
	{Row: 11, Name: "bits が -5,000 と 5,000", Source: `{ reg: [{ bits: -5000 }, { bits: 5000 }] }`, Want: true},
	{Row: 12, Name: "lanes が 512", Source: `{ reg: [{ bits: 8 }], config: { lanes: 512 } }`},
	{Row: 12, Name: "lanes が 513", Source: `{ reg: [{ bits: 8 }], config: { lanes: 513 } }`, Want: true},
	{Row: 13, Name: "hspace が 100,000", Source: `{ reg: [{ bits: 8 }], config: { hspace: 100000 } }`},
	{Row: 13, Name: "hspace が 100,001", Source: `{ reg: [{ bits: 8 }], config: { hspace: 100001 } }`, Want: true},
	{Row: 14, Name: "節が 2,000", Source: waveGate(1996)},
	{Row: 14, Name: "節が 2,001", Source: waveGate(1997), Want: true},
	{Row: 15, Name: "読めない period の隣の巨大な period", Source: `{ signal: [` + waveLane(1, `, period: "abc"`) + ", " +
		waveLane(1, ", period: 1000000") + `] }`, Want: true},
	// 見積もりはちょうど 100,000 px だが、できた図は信号の名前の分だけ広い（4.137.0）
	{Row: 16, Name: "hscale が 100 で wave が 25 文字", Source: `{ signal: [` + waveLane(25, "") + `], config: { hscale: 100 } }`, Drawn: true},
	{Row: 16, Name: "hscale が 100 で wave が 26 文字", Source: `{ signal: [` + waveLane(26, "") + `], config: { hscale: 100 } }`, Want: true},
	{Row: 17, Name: "信号が 3,333 本", Source: `{ signal: [` + waveLanes(3333, waveLane(1, "")) + `] }`},
	{Row: 17, Name: "信号が 3,334 本", Source: `{ signal: [` + waveLanes(3334, waveLane(1, "")) + `] }`, Want: true},
	{Row: 18, Name: "vspace が 1,000 で lanes が 100", Source: `{ reg: [{ bits: 8 }], config: { vspace: 1000, lanes: 100 } }`},
	{Row: 18, Name: "vspace が 1,000 で lanes が 101", Source: `{ reg: [{ bits: 8 }], config: { vspace: 1000, lanes: 101 } }`, Want: true},
	{Row: 19, Name: "lanes が -5 で vspace が 1,000,000", Source: `{ reg: [{ bits: 8 }], config: { vspace: 1000000, lanes: -5 } }`, Want: true},
	{Row: 20, Name: "phase が 4,999", Source: `{ signal: [` + waveLane(1, ", phase: 4999") + `] }`},
	{Row: 20, Name: "phase が 5,000", Source: `{ signal: [` + waveLane(1, ", phase: 5000") + `] }`, Want: true},
	{Row: 21, Name: "hbounds が 1,000,000 から", Source: `{ signal: [` + waveLane(6, "") + `], config: { hbounds: [1000000, 2000000] } }`, Want: true},
	{Row: 21, Name: "hbounds が負の値から", Source: `{ signal: [` + waveLane(6, "") + `], config: { hbounds: [-1000000, 1000000] } }`},
	{Row: 22, Name: "over が 2,500 文字", Source: `{ signal: [` + waveLane(1, `, over: "`+strings.Repeat("12", 1250)+`"`) + `] }`},
	{Row: 22, Name: "over が 2,501 文字", Source: `{ signal: [` + waveLane(1, `, over: "`+strings.Repeat("12", 1250)+`1"`) + `] }`, Want: true},
	{Row: 23, Name: "config.bits が 1,000,000", Source: `{ reg: [{ bits: 8 }], config: { bits: 1000000 } }`, Want: true},
	{Row: 23, Name: "config.bits が 32", Source: `{ reg: [{ bits: 8 }], config: { bits: 32 } }`},
	{Row: 24, Name: "bits が文字列の 99（5 つ）", Source: `{ reg: [` + strings.Repeat(`{ bits: "99", name: "a" }, `, 5) + `] }`},
	{Row: 25, Name: "4,096 ビットの欄に数値の attr が 2 つ", Source: `{ reg: [{ bits: 4096, attr: [1, 1] }] }`},
	{Row: 25, Name: "4,096 ビットの欄に数値の attr が 5 つ", Source: `{ reg: [{ bits: 4096, attr: [1, 1, 1, 1, 1] }] }`, Want: true},
	{Row: 26, Name: "欄が 4,096 個", Source: waveFields(4096)},
	{Row: 26, Name: "欄が 4,097 個", Source: waveFields(4097), Want: true},
	{Row: 27, Name: "20,000 文字の attr が 512 段に出る", Source: `{ reg: [{ bits: 512, attr: "` + strings.Repeat("a", 20000) + `" }], config: { lanes: 512 } }`, Want: true},
	{Row: 28, Name: "矢印が 2,000 本", Source: waveEdges(2000)},
	{Row: 28, Name: "矢印が 9,000 本", Source: waveEdges(9000), Drawn: true},
	{Row: 29, Name: "信号の名前が 100,000 文字", Source: `{ signal: [{ name: "` + strings.Repeat("a", 100000) + `", wave: "p" }] }`, Drawn: true},
	{Row: 30, Name: "period が配列の [1000000]", Source: `{ signal: [` + waveLane(1, ", period: [1000000]") + `] }`},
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

// waveLimitResult は 1 つの入力の結果。
type waveLimitResult struct {
	Value *bool  `json:"value"` // 見積もり（exceedsLimits）。真偽値でなければ nil
	Drawn *bool  `json:"drawn"` // できた図（exceedsDrawn）。見積もりが真なら呼ばないので nil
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

		stage, value, expected := "描く前の見積もり", res.Value, want.Want
		if !want.Want && res.Value != nil && !*res.Value {
			stage, value, expected = "できた図", res.Drawn, want.Drawn
		}

		if value != nil && *value == expected {
			continue
		}

		actual := "真偽値ではない"
		if value != nil {
			actual = fmt.Sprint(*value)
		}

		if res.Error != "" {
			actual = "例外: " + res.Error
		}

		failures = append(failures, fmt.Sprintf("WaveDrom の大きさの見積もり: %s（UT-825 の %d。%s）: 期待 %t、実際 %s（MD-088）",
			want.Name, want.Row, stage, expected, actual))
	}

	return failures
}
