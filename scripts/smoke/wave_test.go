// WaveDrom の描画の判定に対するテスト（UT-825 の checkWaveDrom）。
//
// **色と文言は、判定の側の定数を使わずに書く**（UT-031）。定数を書き換えたときに、テストも一緒に通ってしまわない
// ようにするためである。
package main

import "testing"

// waveSource は検証用文書（testdata/smoke.md）の原文の、見分けに使う所だけを残したもの。
func waveSource(name string) string {
	return map[string]string{
		"signal":     `{ signal: [ { name: "clk", wave: "p" } ] }`,
		"narrow":     `{ signal: [ { name: "clk", wave: "p" } ], config: { skin: "narrow" } }`,
		"reg":        `{ reg: [ { bits: 7 } ] }`,
		"assign":     `{ assign: [ ["out", "a"] ] }`,
		"expression": `{ signal: (window.smokeWaveProbe = "executed", []) }`,
		"toolarge":   `{ signal: [{ name: "a", wave: "p", period: 1000000 }] }`,
	}[name]
}

// waveDrawnBlock は描けたブロック 1 つの事実を作る。
func waveDrawnBlock(name string, colors waveColors) waveBlock {
	return waveBlock{
		Source: waveSource(name), Images: 1, Src: "data:image/svg+xml;charset=utf-8",
		Width: 400, Height: 90, Colors: colors, Curves: waveCurvesOK(),
	}
}

// waveBlocks は 1 つのテーマの、正しく描けたときの結果を作る（文書の順）。**色は、同梱の 3.11.1 を決めた規則
// （DSP-274）で描いたときの実測である。** reg と assign には矢印が無く、文字の規則の色も波形と違う。
func waveBlocks(dark bool) []waveBlock {
	signal := waveColors{
		Marks:  []string{"#000", "#ffffb4", "#ffe0b9", "#b9e0ff", "#ccfdfe", "#cdfdc5", "#f0c1fb", "#f5c2c0"},
		Styles: []string{"#0041c4", "#00F", "#ffffff"},
	}

	if dark {
		signal = waveColors{
			Marks:  []string{"#fff", "#0010c0", "#2d6500", "#870500", "#007a80", "#680066", "#5f5f5f", "#2e005e"},
			Text:   "#FFF",
			Styles: []string{"#58a6ff", "#0d1117"},
		}
	}

	return []waveBlock{
		waveDrawnBlock("signal", signal),
		waveDrawnBlock("narrow", signal),
		waveDrawnBlock("reg", waveColors{}),
		waveDrawnBlock("assign", waveColors{}),
		{
			Source: waveSource("expression"),
			Error:  "WaveDrom: invalid character '(' at 1:11. JavaScript expressions are not supported.",
		},
		{Source: waveSource("toolarge"), Error: "This diagram is too large to draw."},
	}
}

// waveOK は正しい実装の結果を作る（UT-825 のケース 1・9・12）。
func waveOK() waveReport {
	return waveReport{Imported: true, ProbeBefore: true, Light: waveBlocks(false), Dark: waveBlocks(true)}
}

// TestCheckWaveDrom は UT-825 の表を検証する。
func TestCheckWaveDrom(t *testing.T) {
	// 文書の中の順。
	const (
		signal = iota
		narrow
		reg
		assign
		expression
		toolarge
	)

	without := func(blocks []waveBlock, index int) []waveBlock {
		return append(append([]waveBlock{}, blocks[:index]...), blocks[index+1:]...)
	}

	tests := []struct {
		name   string
		mutate func(*waveReport)
		want   []string
	}{
		{
			name: "2 assign のブロックが無ければ落ちる（1 種類でも文書から消えたら落ちる）",
			mutate: func(r *waveReport) {
				r.Light, r.Dark = without(r.Light, assign), without(r.Dark, assign)
			},
			want: []string{"（Light）: assign: 図が文書に見つからない", "（Dark）: assign: 図が文書に見つからない"},
		},
		{
			name:   "3 reg の img の幅が 0 なら落ちる",
			mutate: func(r *waveReport) { r.Light[reg].Width = 0 },
			want:   []string{"（Light）: reg: img の大きさが 0×90"},
		},
		{
			name:   "4 式が触る値が変わっていれば落ちる（理由の行が出ていても）",
			mutate: func(r *waveReport) { r.Probe = "executed" },
			want:   []string{`原文が JavaScript として実行された（式が触る値が "executed"`},
		},
		{
			name:   "4 描く前から値があれば落ちる（変わったかどうかを見分けられない）",
			mutate: func(r *waveReport) { r.ProbeBefore = false },
			want:   []string{"描く前から undefined でない"},
		},
		{
			name: "5 式の原文に img が出れば落ちる",
			mutate: func(r *waveReport) {
				r.Light[expression].Images = 1
			},
			want: []string{"（Light）: expression: 式で書いた原文に図が出た"},
		},
		{
			name:   "6 上限を超える原文に img が出れば落ちる",
			mutate: func(r *waveReport) { r.Dark[toolarge].Images = 1 },
			want:   []string{"（Dark）: toolarge: 上限を超える原文に図が出た"},
		},
		{
			name:   "6 上限を超える原文の理由が別の文言なら落ちる（大きさの見積もりで止めていない）",
			mutate: func(r *waveReport) { r.Light[toolarge].Error = "This diagram could not be drawn." },
			want:   []string{`（Light）: toolarge: 理由が "This diagram could not be drawn."`},
		},
		{
			name:   "7 図の器の中に svg が直に入っていれば落ちる（img もある）",
			mutate: func(r *waveReport) { r.Light[signal].InlineSVG = 1 },
			want:   []string{"（Light）: signal: 図の器の中に svg が直に 1 個"},
		},
		{
			name:   "8 src が blob: で始まれば落ちる",
			mutate: func(r *waveReport) { r.Light[narrow].Src = "blob:http://127.0.0.1:50000/1" },
			want:   []string{`（Light）: narrow: img の src が "data:image/svg+xml" で始まっていない`},
		},
		{
			name: "10 Dark の narrow に明るいマスの色が残っていれば落ちる（置き換えの表が古い）",
			mutate: func(r *waveReport) {
				r.Dark[narrow].Colors.Marks = []string{"#fff", "#FFFFB4", "#2d6500"}
			},
			want: []string{"（Dark）: narrow: 明るいマスの色 #ffffb4 が残っている"},
		},
		{
			name:   "11 Dark の signal に矢印の色が無ければ落ちる",
			mutate: func(r *waveReport) { r.Dark[signal].Colors.Styles = []string{"#0d1117"} },
			want:   []string{"（Dark）: signal: 矢印の色 #58a6ff が無い"},
		},
		{
			name: "11 矢印の色はあるが、もとの色 #00f が残っていれば落ちる（矢じりだけを直した形）",
			mutate: func(r *waveReport) {
				r.Dark[signal].Colors.Styles = []string{"#58a6ff", "#00f"}
			},
			want: []string{"（Dark）: signal: 矢印のもとの色 #0000ff が残っている"},
		},
		{
			name: "11 もとの色 #0041c4 が残っていても落ちる",
			mutate: func(r *waveReport) {
				r.Dark[narrow].Colors.Styles = []string{"#58a6ff", "#0041C4"}
			},
			want: []string{"（Dark）: narrow: 矢印のもとの色 #0041c4 が残っている"},
		},
		{
			name: "13 wave.js を読めなければ、失敗は 1 件だけ",
			mutate: func(r *waveReport) {
				*r = waveReport{Error: "lazy.js に drawWaveDrom がない"}
			},
			want: []string{"wave.js を読めない: lazy.js に drawWaveDrom がない"},
		},
		{
			name: "14 理由に解析器の JSON5: が残っていれば落ちる",
			mutate: func(r *waveReport) {
				r.Light[expression].Error = "WaveDrom: JSON5: invalid character '(' at 1:11. JavaScript expressions are not supported."
			},
			want: []string{`（Light）: expression: 理由が "WaveDrom: JSON5: invalid`},
		},
		{
			name: "14 理由に「式は使えない」の後半が無ければ落ちる",
			mutate: func(r *waveReport) {
				r.Dark[expression].Error = "WaveDrom: invalid character '(' at 1:11."
			},
			want: []string{"（Dark）: expression: 理由が"},
		},
		{
			name: "15 narrow の signal が無ければ落ちる（色の置き換えの表を 1 度も通らない）",
			mutate: func(r *waveReport) {
				r.Light, r.Dark = without(r.Light, narrow), without(r.Dark, narrow)
			},
			want: []string{"（Light）: narrow: 図が文書に見つからない", "（Dark）: narrow: 図が文書に見つからない"},
		},
		{
			name:   "16 Dark の narrow の文字の規則に色が無ければ落ちる（線が白くても）",
			mutate: func(r *waveReport) { r.Dark[narrow].Colors.Text = "" },
			want:   []string{`（Dark）: narrow: 文字の規則の色が ""`},
		},
		{
			name: "17 Dark の reg に img が無ければ落ちる（Light にはある）",
			mutate: func(r *waveReport) {
				r.Dark[reg].Images, r.Dark[reg].Error = 0, "This diagram could not be drawn."
			},
			want: []string{"（Dark）: reg: 理由の行が出ている", "（Dark）: reg: img が 0 個"},
		},
		{
			name:   "18 Dark の signal のマスの色を 1 つも読み取れなければ落ちる（残っていないことを確かめられない）",
			mutate: func(r *waveReport) { r.Dark[signal].Colors.Marks = nil },
			want:   []string{"（Dark）: signal: マスの色の規則（.s<番号>）を 1 つも読み取れない"},
		},
		{
			// 1・9・12: Light は標準の色のまま（明るいマスの色と矢印のもとの色がある）。reg と assign には、矢印の色も
			// 文字の色も無い。
			name: "1・9・12 正しい実装の結果は合格する（過検出の検査を含む）",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := waveOK()
			if tt.mutate != nil {
				tt.mutate(&got)
			}

			expectExactly(t, checkWaveDrom(got), tt.want)
		})
	}
}

// waveLimitExpected は「上限を超えるか」の表の期待（UT-825。1 行に入力が複数あるものは入力ごと）。**判定の側の一覧から
// 写さず、31 章の表から人が書き写す**（UT-031）。
//
//	draws  描く（見積もりも、できた図も上限の中）
//	stops  描く前の見積もりで止める
//	late   見積もりは通り、できた図で止める（4.137.0）
var waveLimitExpected = []string{
	"draws",          // 1 部品の数がちょうど 10,000
	"stops",          // 2 10,002
	"stops",          // 3 文字列の 1e6
	"stops", "draws", // 4 Infinity / NaN
	"stops",          // 5 負の値で打ち消す
	"draws",          // 6 hscale 1,000 は 100 に丸める
	"draws",          // 7 読めない period は 1
	"stops",          // 8 グループの中
	"stops",          // 9 幅
	"draws", "stops", // 10 bits 4,096 / 4,097
	"stops",          // 11 -5,000 と 5,000
	"draws", "stops", // 12 lanes 512 / 513
	"draws", "stops", // 13 hspace 100,000 / 100,001
	"draws", "stops", // 14 節 2,000 / 2,001
	"stops",         // 15 NaN の隣の巨大な信号
	"late", "stops", // 16 hscale 100 で 25 / 26 文字
	"draws", "stops", // 17 信号 3,333 / 3,334 本
	"draws", "stops", // 18 vspace 1,000 で lanes 100 / 101
	"stops",          // 19 負の lanes
	"draws", "stops", // 20 phase 4,999 / 5,000
	"stops", "draws", // 21 hbounds 1,000,000 から / 負の値から
	"draws", "stops", // 22 over 2,500 / 2,501 文字
	"stops", "draws", // 23 config.bits 1,000,000 / 32
	"draws",          // 24 文字列の bits
	"draws", "stops", // 25 数値の attr 2 つ / 5 つ
	"draws", "stops", // 26 欄 4,096 / 4,097
	"stops",         // 27 長い attr が 512 段に出る
	"draws", "late", // 28 矢印 2,000 / 9,000 本
	"late",  // 29 名前 100,000 文字
	"draws", // 30 配列の period
}

// waveLimitsOK は表どおりの結果を作る。
func waveLimitsOK() waveLimitReport {
	yes, no := true, false
	results := map[string]waveLimitResult{
		"draws": {Value: &no, Drawn: &no},
		"stops": {Value: &yes}, // 見積もりで止めたら、できた図は無い
		"late":  {Value: &no, Drawn: &yes},
	}

	r := waveLimitReport{Imported: true}
	for _, want := range waveLimitExpected {
		r.Results = append(r.Results, results[want])
	}

	return r
}

// TestCheckWaveLimits は UT-825 の「判定（checkWaveLimits）のケース」の表を検証する。
func TestCheckWaveLimits(t *testing.T) {
	yes, no := true, false

	tests := []struct {
		name   string
		mutate func(*waveLimitReport)
		want   []string
	}{
		{
			// 入力の 2 つ目（UT-825 の表の 2。合計 10,002）
			name:   "2 真のはずが偽なら落ちる（すり抜けて画面が固まる）",
			mutate: func(r *waveLimitReport) { r.Results[1].Value = &no },
			want:   []string{"部品の数が 10,002（UT-825 の 2。描く前の見積もり）: 期待 true、実際 false"},
		},
		{
			// 入力の 1 つ目（合計がちょうど 10,000）
			name:   "2 偽のはずが真なら落ちる（描ける図を止める）",
			mutate: func(r *waveLimitReport) { r.Results[0].Value = &yes },
			want:   []string{"部品の数がちょうど 10,000（UT-825 の 1。描く前の見積もり）: 期待 false、実際 true"},
		},
		{
			name: "2 例外なら落ちる（文言を報告する）",
			mutate: func(r *waveLimitReport) {
				r.Results[2] = waveLimitResult{Error: "TypeError: x"}
			},
			want: []string{"（UT-825 の 3。描く前の見積もり）: 期待 true、実際 例外: TypeError: x"},
		},
		{
			name:   "2 真偽値でなければ落ちる（undefined を偽とみなさない）",
			mutate: func(r *waveLimitReport) { r.Results[0] = waveLimitResult{} },
			want:   []string{"（UT-825 の 1。描く前の見積もり）: 期待 false、実際 真偽値ではない"},
		},
		{
			// 入力の最後から 2 つ目（UT-825 の表の 29。名前が 100,000 文字）
			name:   "5 できた図で止めるはずが止めなければ落ちる（巨大な図が画面に出る）",
			mutate: func(r *waveLimitReport) { r.Results[43].Drawn = &no },
			want:   []string{"信号の名前が 100,000 文字（UT-825 の 29。できた図）: 期待 true、実際 false"},
		},
		{
			name:   "5 描けるはずの図を、できた図で止めたら落ちる",
			mutate: func(r *waveLimitReport) { r.Results[0].Drawn = &yes },
			want:   []string{"部品の数がちょうど 10,000（UT-825 の 1。できた図）: 期待 false、実際 true"},
		},
		{
			name:   "5 できた図を確かめていなければ落ちる（exceedsDrawn が真偽値を返さない）",
			mutate: func(r *waveLimitReport) { r.Results[0].Drawn = nil },
			want:   []string{"（UT-825 の 1。できた図）: 期待 false、実際 真偽値ではない"},
		},
		{
			name:   "3 結果が 1 件足りなければ落ちる",
			mutate: func(r *waveLimitReport) { r.Results = r.Results[:len(r.Results)-1] },
			want:   []string{"結果が 44 件（45 件を期待"},
		},
		{
			name:   "3 結果が 0 件なら落ちる（何も見ないまま通らない）",
			mutate: func(r *waveLimitReport) { r.Results = nil },
			want:   []string{"結果が 0 件（45 件を期待"},
		},
		{
			name:   "4 waveskin.js を読めなければ、失敗は 1 件だけ",
			mutate: func(r *waveLimitReport) { *r = waveLimitReport{Error: "Failed to fetch"} },
			want:   []string{"waveskin.js を読めない: Failed to fetch"},
		},
		{
			name: "1 すべて表どおりなら合格する",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := waveLimitsOK()
			if tt.mutate != nil {
				tt.mutate(&got)
			}

			expectExactly(t, checkWaveLimits(got), tt.want)
		})
	}
}

// TestGFMWaves は、WaveDrom の判定に渡すブロックを GFM の由来だけに絞ることを見る（TestGFMBlocks と同じ考え方）。
// **絞らないと、生 HTML で偽装したブロックが signal として数えられ、描けていないと報告される。**
func TestGFMWaves(t *testing.T) {
	layout := refLayout{Blocks: []blockSpec{
		{Origin: originGFM, Kind: blockWaveDrom},
		{Origin: originWrongKey, Kind: blockWaveDrom},
	}}

	got := gfmWaves(layout, []waveBlock{
		{Block: 0, Source: "own"}, {Block: 1, Source: "fake"}, {Block: -1, Source: "unknown"}, {Block: 2, Source: "outside"},
	})

	if len(got) != 1 || got[0].Source != "own" {
		t.Errorf("gfmWaves = %v、GFM の 1 つだけを期待", got)
	}
}

// TestNormalizeColor は色の書き方をそろえることを見る（UT-825 の「色の値は小文字にそろえ、#fff と #ffffff のような
// 書き方の違いをそろえてから比べる」）。**そろえないと、#00F と書かれたもとの青が「残っていない」になる。**
func TestNormalizeColor(t *testing.T) {
	for in, want := range map[string]string{
		"#FFF":      "#ffffff",
		"#00F":      "#0000ff",
		"#FFFFB4":   "#ffffb4",
		" #58a6ff ": "#58a6ff",
		"none":      "none",
		"":          "",
	} {
		if got := normalizeColor(in); got != want {
			t.Errorf("normalizeColor(%q) = %q、期待 %q", in, got, want)
		}
	}
}
