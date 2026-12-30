package main

import "testing"

// noLinksOK は 1 つの時点の、正しい実装の結果を作る。
func noLinksOK(on bool) []noLink {
	fake := noLink{Text: "偽", Href: "#fake", Attrs: "href data-no-link-github"}
	if on {
		return []noLink{
			{Own: true, Text: "図", Attrs: "data-no-link-github"}, {Own: true, Text: "式", Attrs: "data-no-link-github"},
			{Own: true, Text: "生", Attrs: "id data-no-link-github"}, fake,
		}
	}
	return []noLink{
		{true, "図", "#fig:a", "#fig:a", "href title data-link data-no-link-github"},
		{true, "式", "dtw.html#eq:b", "dtw.html#eq:b", "href data-link data-no-link-github"},
		{true, "生", "#fig:c", "", "id href data-no-link-github"}, fake,
	}
}

// TestCheckNoLinks は UT-826 のケース 45〜48 を検証する（根拠: MD-070, MD-003 / IMP-120, IMP-269, BR-054。BUG-178）。
func TestCheckNoLinks(t *testing.T) {
	change := func(on bool, i int, f func(*noLink)) []noLink {
		links := noLinksOK(on)
		f(&links[i])
		return links
	}
	tests := []struct {
		name  string
		on    bool
		links []noLink
		want  string
	}{
		{"入れた時点の正しい結果", true, noLinksOK(true), ""},
		{"切った後の正しい結果", false, noLinksOK(false), ""},
		{"45 入れても行き先が残っていれば落ちる", true, change(true, 0, func(l *noLink) { l.Href = "#fig:a" }), "（目印の鍵が合う: true）が {Own:true Text:図 Href:#fig:a"},
		{"45 入れてもリンク先を写せれば落ちる", true, change(true, 1, func(l *noLink) { l.Target = "dtw.html#eq:b" }), "Target:dtw.html#eq:b"},
		{"46 切った後も行き先が無ければ落ちる", false, change(false, 2, func(l *noLink) { l.Href = "" }), "（目印の鍵が合う: true）が {Own:true Text:生 Href: "},
		{"46 切った後に属性の順が変われば落ちる", false, change(false, 0, func(l *noLink) { l.Attrs = "title data-no-link-github href data-link" }), "Attrs:title data-no-link-github href data-link"},
		{"47 装ったものまで文字にしたら落ちる", true, change(true, 3, func(l *noLink) { l.Href = "" }), "（目印の鍵が合う: false）が"},
		{"48 1 つも無ければ落ちる（何も見ないまま通らない）", true, nil, "文字だけで出すリンクが 0 個"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := &failureSet{}
			checkNoLinks(set, githubStage{On: tt.on, NoLinks: tt.links})
			if tt.want == "" {
				wantFailures(t, set.lines(), 0, "")
			} else {
				wantFailures(t, set.lines(), 1, tt.want)
			}
		})
	}
}
