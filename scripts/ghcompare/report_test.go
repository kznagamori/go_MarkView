package main

import (
	"slices"
	"strings"
	"testing"
)

// TestReport_Unseen は、受け入れる違いのうち、この比較で 1 度も起きなかった行の名前を出すことを検証する
// （UT-831 の report。根拠: BR-055, MD-003）。
//
// **0 件の行を黙っていると、見本の無い行と、GitHub が変わって違いでなくなった行に気づけない。** 4.73.0 に誤った前提で
// 受け入れた「タグで囲んだ www. の URL」は、見本が無いまま、4.160.0 まで誰も実物と比べなかった（BUG-089）。
func TestReport_Unseen(t *testing.T) {
	run := func(diffs ...difference) string {
		var b strings.Builder
		report(&b, "light", page{}, page{}, nil, diffs)
		return b.String()
	}
	const heading = "受け入れる違いのうち、この文書で起きなかったもの"
	after := func(s string) []string { // 見出しの行の後ろの、字下げした行
		_, rest, ok := strings.Cut(s, heading)
		if !ok {
			t.Fatalf("出力に「%s」が無い:\n%s", heading, s)
		}
		var rows []string
		for _, line := range strings.Split(rest, "\n")[1:] {
			if !strings.HasPrefix(line, "  ") {
				break
			}
			rows = append(rows, strings.TrimSpace(line))
		}
		return rows
	}

	// 起きた違いは「コードの色」だけ。ほかの 6 行は、どれも名前で出る
	got := after(run(styled(codeWord, "color", "rgb(207, 34, 46)", "rgb(31, 35, 40)")))
	want := []string{"PlantUML の原文の色", "読めない画像", "Mermaid の図の操作のボタンと、描けなかった図の表示", "Front Matter の値の書き方", "読めない Front Matter のエラーの位置", "数式の中の _ や * が作る斜体"}
	if !slices.Equal(got, want) {
		t.Errorf("起きなかった行 = %q\nwant %q", got, want)
	}

	// すべて起きたら「なし」
	var all []difference
	for _, e := range acceptedExamples {
		all = append(all, e.d)
	}
	if got := after(run(all...)); !slices.Equal(got, []string{"なし"}) {
		t.Errorf("起きなかった行 = %q, want [なし]", got)
	}
}
