package main

import "fmt"

// noLink は、GitHub が文字だけで出すリンクの印（data-no-link-github。IMP-120）を持つ a 1 つの、いまの出し方（BUG-178）。
type noLink struct {
	Own    bool   `json:"own"` // 鍵が合うか（生 HTML で装ったものは偽）
	Text   string `json:"text"`
	Href   string `json:"href"`   // 行き先（無ければ空）
	Target string `json:"target"` // Copy link address が渡す文字列（鍵の合う data-link が無ければ空）
	Attrs  string `json:"attrs"`  // 属性の名前を、書かれた順に空白でつないだもの
}

// smokeNoLinks は testdata/smoke.md の、GitHub が文字だけで出すリンクの、切っている間の期待。最後の 1 つは装ったもの。
// **人が書いた値**（UT-031）。shown は、入れている間に残る属性。
var smokeNoLinks = []struct {
	off   noLink
	shown string
}{
	{noLink{true, "図", "#fig:a", "#fig:a", "href title data-link data-no-link-github"}, "data-no-link-github"},
	{noLink{true, "式", "dtw.html#eq:b", "dtw.html#eq:b", "href data-link data-no-link-github"}, "data-no-link-github"},
	{noLink{true, "生", "#fig:c", "", "id href data-no-link-github"}, "id data-no-link-github"},
	{noLink{false, "偽", "#fake", "", "href data-no-link-github"}, "href data-no-link-github"},
}

// checkNoLinks は、GitHub が文字だけで出すリンクが、GitHub view の間だけ行き先を持たず、切ると元の形（属性の順を含む）に戻る
// ことを見る（IMP-269）。
func checkNoLinks(set *failureSet, stage githubStage) {
	if len(stage.NoLinks) != len(smokeNoLinks) {
		set.add(fmt.Sprintf("GitHub が文字だけで出すリンクが %d 個（%d 個を期待）", len(stage.NoLinks), len(smokeNoLinks)), 0)
		return
	}
	for i, link := range stage.NoLinks {
		want := smokeNoLinks[i].off
		if stage.On && want.Own {
			want = noLink{Own: true, Text: want.Text, Attrs: smokeNoLinks[i].shown}
		}
		if link != want {
			set.add(fmt.Sprintf("GitHub が文字だけで出すリンク（目印の鍵が合う: %t）が %+v（%+v を期待。IMP-269）", link.Own, link, want), i)
		}
	}
}
