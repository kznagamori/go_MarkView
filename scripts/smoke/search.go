package main

import (
	"fmt"
	"strings"
)

// 検索のハイライトの検査（BR-054, E2E-109 の 25, UT-840。FR-080, IMP-241。4.198.0）。
//
// ページは、本番の searchmark.js の highlight / clearHighlights を下の表の HTML と検索語で呼び、包んだ文字を返すだけである
// （collectmisc.js の collectSearch）。**期待は、ここに人が書いたリテラルとして持つ**（UT-031）。移動・件数・見た目は見ない（E2E-271）。

// searchCase は UT-840 の表の 1 行のうちの 1 つの検索。
type searchCase struct {
	Row   int      // UT-840 の表の番号
	HTML  string   // 探す中身
	Query string   // 検索語
	Want  []string // ハイライトする文字（文書の順）
}

// 小文字にすると長さが変わる文字は İ（U+0130）だけで、前後の文字で結果が変わるのは Σ（U+03A3）だけである（BUG-137）。
const (
	turkishText = "İstanbul ISTANBUL istanbul abc"
	greekText   = "ΟΔΟΣ ΟΔΟΣΑ οδος Οδοσ"
)

var searchCases = []searchCase{
	{1, turkishText, "abc", []string{"abc"}},
	{2, "İİİ xyz", "xyz", []string{"xyz"}},
	{3, turkishText, "istanbul", []string{"İstanbul", "ISTANBUL", "istanbul"}},
	{3, turkishText, "İSTANBUL", []string{"İstanbul", "ISTANBUL", "istanbul"}},
	{4, greekText, "ΟΔΟΣ", []string{"ΟΔΟΣ", "ΟΔΟΣ", "οδος", "Οδοσ"}},
	{4, greekText, "οδος", []string{"ΟΔΟΣ", "ΟΔΟΣ", "οδος", "Οδοσ"}},
	{4, greekText, "οδοσα", []string{"ΟΔΟΣΑ"}},
	{4, greekText, "Σ", []string{"Σ", "Σ", "ς", "σ"}},
	{5, `İ <span class="emoji-lg">⚠️</span> DİKKAT abc`, "⚠️ dikkat", []string{"⚠️ DİKKAT"}},
	{6, "Abc aBC <strong>ab</strong>c", "ABC", []string{"Abc", "aBC"}},
	{7, "a.c abc", "a.c", []string{"a.c"}},
	{8, `<span hidden>abc</span><svg><text>abc</text></svg>abc`, "abc", []string{"abc"}},
}

// searchCaseInput はページへ渡す入力（期待は渡さない）。
type searchCaseInput struct {
	HTML  string `json:"html"`
	Query string `json:"query"`
}

func searchCaseInputs() []searchCaseInput {
	inputs := make([]searchCaseInput, len(searchCases))
	for i, c := range searchCases {
		inputs[i] = searchCaseInput{HTML: c.HTML, Query: c.Query}
	}

	return inputs
}

// searchReport は searchmark.js を呼んだ結果（collectmisc.js と対になる）。
type searchReport struct {
	Imported bool           `json:"imported"`
	Error    string         `json:"error"`
	Results  []searchResult `json:"results"`
}

// searchResult は 1 つの検索の結果。
type searchResult struct {
	Query    string   `json:"query"`
	Error    string   `json:"error"`    // 例外で止まった理由
	Hits     []string `json:"hits"`     // ハイライトした文字（文書の順）
	Restored bool     `json:"restored"` // 解いた後に、元の HTML へ戻ったか
}

// checkSearch は、決めた検索が UT-840 の表どおりの文字をハイライトし、解くと元へ戻ることを判定する。
func checkSearch(got searchReport) []string {
	// **読めなければ 1 件だけ報告する**（UT-811 のケース 8 と同じ）。
	if !got.Imported {
		return []string{"検索: searchmark.js を読めない: " + got.Error}
	}

	if len(got.Results) != len(searchCases) {
		return []string{fmt.Sprintf("検索: 結果が %d 件（%d 件を期待。ケースの抜け）", len(got.Results), len(searchCases))}
	}

	var failures []string

	for i, want := range searchCases {
		res := got.Results[i]
		name := fmt.Sprintf("検索: %q（UT-840 の %d）", want.Query, want.Row)

		switch {
		case res.Query != want.Query:
			failures = append(failures, fmt.Sprintf("%s: %q の結果が返った（ページと検査の食い違い）", name, res.Query))
		case res.Error != "":
			failures = append(failures, name+": 例外で止まった: "+res.Error)
		case strings.Join(res.Hits, "\x00") != strings.Join(want.Want, "\x00"):
			failures = append(failures, fmt.Sprintf("%s: 期待 %q、実際 %q", name, want.Want, res.Hits))
		case !res.Restored:
			failures = append(failures, name+": 解いても元の HTML に戻らない")
		}
	}

	return failures
}
