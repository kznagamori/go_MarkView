package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/document"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// コメントの色とまとめ方の判定（BR-054, UT-839。FR-163, FR-164, UI-059, IMP-282。4.187.0）。
//
// 決めた一覧を **Go が文書に書いて読み直し**、本番の commentstate.js に渡す。ファイルに書く語（red・done）と、画面が色を選ぶ値が
// 食い違うと、付けた本人の画面では正しく見え、開き直したときにだけ黄に戻る。
//
// ●・吹き出し・メニューの見た目と、F8 で画面が動くことは、ここでは見えない（E2E-469 ほか）。

// stateComment は、画面が受け取るコメントの色と完了の分（CommentDTO の一部。IMP-304）。
type stateComment struct {
	Line  int    `json:"line"`
	Color string `json:"color"`
	Done  bool   `json:"done"`
}

// stateComments は決めた一覧。**完了したものに、いちばん重い赤を混ぜる**——完了を見ない実装は、完了だけの●や、軽い色の●を赤くする。
var stateComments = []stateComment{
	{Line: 1},                             // 0 黄
	{Line: 3, Color: "green"},             // 1
	{Line: 3, Color: "red", Done: true},   // 2
	{Line: 5, Color: "blue"},              // 3
	{Line: 7, Color: "red"},               // 4
	{Line: 9, Color: "green", Done: true}, // 5
	{Line: 9, Done: true},                 // 6
	{Line: 11},                            // 7 黄
}

// stateGroups は、1 つの●にまとめたコメントの番号と、その●の色（IMP-282 の heaviest。"" は黄）。
var stateGroups = []struct {
	Items []int
	Want  string
}{
	{[]int{0}, ""},
	{[]int{1, 3}, "blue"},         // 青 > 緑
	{[]int{1, 0, 3}, ""},          // 黄 > 青 > 緑
	{[]int{0, 4, 1}, "red"},       // 赤がいちばん重い
	{[]int{2, 1}, "green"},        // 完了した赤は数えない
	{[]int{2, 5, 6}, "done"},      // すべて完了
	{[]int{5}, "done"},            // 1 つでも同じ
	{[]int{2, 5, 6, 7}, ""},       // 未完了が 1 つでもあれば、その色
	{[]int{5, 6, 3, 2}, "blue"},   // 並びの順に左右されない
	{[]int{4, 0, 1, 3, 7}, "red"}, // 先頭の色ではなく、重さで決める（2 つ目の書き順）
}

// statePlace は、●を出せるコメント 1 つの、本文ペインの内容での縦の位置（IMP-282 の「移動」）。
type statePlace struct {
	Item int     `json:"item"`
	Y    float64 `json:"y"`
	Rank int     `json:"rank,omitempty"` // 閉じた折りたたみの中での、文書の順（1 から）。中に無ければ 0
	Done bool    `json:"done"`
}

// stateFrom は、移り始める所。開いている●があればその位置と番号、無ければ本文ペインの端（番号は、どの番号よりも手前か後ろ）。
type stateFrom struct {
	Y    float64 `json:"y"`
	Item int     `json:"item"`
}

const (
	beforeAll = -1            // 同じ高さなら、どのコメントよりも手前
	afterAll  = 1_000_000_000 // 同じ高さなら、どのコメントよりも後ろ
)

// statePlaces は●を出せるもの。**番号の順と、画面の上から下の順を変えてある**（脚注や、表の並べ替えの後の形）。1 と 3 は同じ
// 高さ（ファイルに書かれた順にする）。4 は●を出せない（隠した Front Matter の中）ので、入っていない。
var statePlaces = []statePlace{
	{Item: 3, Y: 300}, {Item: 0, Y: 100}, {Item: 5, Y: 400, Done: true}, {Item: 7, Y: 50}, {Item: 2, Y: 200, Done: true}, {Item: 1, Y: 300},
}

// foldPlaces は、閉じた折りたたみの中のものを持つ並び（4.196.0）。4 は折りたたみの見出しの行、0・1・2 は中（文書の順では 1 → 0 → 2。
// 高さはどれも見出しの下端）、3 は折りたたみの後ろ。
var foldPlaces = []statePlace{
	{Item: 0, Y: 60, Rank: 2}, {Item: 1, Y: 60, Rank: 1}, {Item: 2, Y: 60, Rank: 3}, {Item: 3, Y: 90}, {Item: 4, Y: 50},
}

// stateStep は、F8（Back なら Shift+F8）を 1 回押したときの、移る先。
type stateStep struct {
	Name   string       `json:"name"`
	Places []statePlace `json:"places"`
	From   stateFrom    `json:"from"`
	Back   bool         `json:"backwards"`

	Want int `json:"-"` // 一覧の番号。無ければ -1
}

var stateSteps = []stateStep{
	{Name: "先頭から", Places: statePlaces, From: stateFrom{0, beforeAll}, Want: 7},
	{Name: "見えている範囲の上端から", Places: statePlaces, From: stateFrom{60, beforeAll}, Want: 0},
	{Name: "上端ちょうどにあるもの", Places: statePlaces, From: stateFrom{100, beforeAll}, Want: 0},
	{Name: "開いているものの次", Places: statePlaces, From: stateFrom{50, 7}, Want: 0},
	{Name: "完了を飛ばす", Places: statePlaces, From: stateFrom{100, 0}, Want: 1},
	{Name: "同じ高さはファイルの順", Places: statePlaces, From: stateFrom{300, 1}, Want: 3},
	{Name: "終わりで反対の端へ回る", Places: statePlaces, From: stateFrom{300, 3}, Want: 7},
	{Name: "後ろへ: 下端から", Places: statePlaces, From: stateFrom{350, afterAll}, Back: true, Want: 3},
	{Name: "後ろへ: 同じ高さ", Places: statePlaces, From: stateFrom{300, 3}, Back: true, Want: 1},
	{Name: "後ろへ: 完了を飛ばす", Places: statePlaces, From: stateFrom{300, 1}, Back: true, Want: 0},
	{Name: "後ろへ: 先頭で反対の端へ回る", Places: statePlaces, From: stateFrom{50, 7}, Back: true, Want: 3},
	{Name: "折りたたみの中は文書の順", Places: foldPlaces, From: stateFrom{50, 4}, Want: 1},
	{Name: "後ろへ: 折りたたみの中は文書の順", Places: foldPlaces, From: stateFrom{90, 3}, Back: true, Want: 2},
	{Name: "未完了が 1 つだけなら、同じものへ", Places: statePlaces[3:4], From: stateFrom{50, 7}, Want: 7},
	{Name: "未完了が 1 つも無い", Places: []statePlace{{Item: 5, Y: 400, Done: true}}, From: stateFrom{0, beforeAll}, Want: -1},
	{Name: "●が 1 つも無い", Places: []statePlace{}, From: stateFrom{0, beforeAll}, Want: -1},
}

// commentStateInput はページへ渡す入力。**期待する色と移る先は渡さない。**
type commentStateInput struct {
	Comments []stateComment `json:"comments"` // Go が書いて読み直したもの
	Groups   [][]int        `json:"groups"`
	Steps    []stateStep    `json:"steps"`

	Err error `json:"-"` // Go が書けなかった・読めなかった理由
}

func stateInput() commentStateInput {
	in := commentStateInput{Steps: stateSteps}
	in.Comments, in.Err = writtenStates()
	for _, g := range stateGroups {
		in.Groups = append(in.Groups, g.Items)
	}
	// **読み直した数が違っても、ページの側で落とさない**（理由が埋もれる）。判定は checkCommentState が行う
	if len(in.Comments) != len(stateComments) {
		in.Comments = stateComments
		if in.Err == nil {
			in.Err = fmt.Errorf("読み直したコメントの数が違う")
		}
	}
	return in
}

// writtenStates は、決めた一覧を文書の末尾に書き、完了の印を付けてから、読み直す（本番の document と同じ手順）。
func writtenStates() ([]stateComment, error) {
	r := renderer.New()
	raw := []byte(strings.Repeat("line\n\n", 6))

	apply := func(ch document.Change, err error) error {
		if err != nil {
			return err
		}
		raw, err = ch.Apply(raw)
		return err
	}
	for i, c := range stateComments {
		add := document.Comment{Line: c.Line, Text: "c", Color: document.CommentColor(c.Color)}
		if err := apply(document.PlanAddComment(r, raw, add)); err != nil {
			return nil, fmt.Errorf("コメント %d を書けない: %w", i, err)
		}
		if !c.Done {
			continue
		}
		ch, _, err := document.PlanMarkComment(r, raw, i, add.Color, true)
		if err := apply(ch, err); err != nil {
			return nil, fmt.Errorf("コメント %d に完了の印を付けられない: %w", i, err)
		}
	}

	text, _ := document.Normalize(raw)
	locs, err := r.Locate(text)
	if err != nil {
		return nil, err
	}
	list, _ := document.ParseComments(text, locs.Comments)

	var out []stateComment
	for _, c := range list {
		out = append(out, stateComment{Line: c.Line, Color: string(c.Color), Done: c.Done})
	}
	return out, nil
}

// commentStateReport はページから返る事実（collectcomments.js の collectCommentState と対になる）。
type commentStateReport struct {
	Imported bool           `json:"imported"`
	Error    string         `json:"error"`
	Colors   []string       `json:"colors"` // 「値=名前」。COLORS の順
	Heaviest []string       `json:"heaviest"`
	Count    commentCount   `json:"count"`
	Next     []int          `json:"next"`
	Visible  []visibleState `json:"visible"` // はじめ・Hide done を入れた後・もう一度切った後
}

type commentCount struct {
	Open    int            `json:"open"`
	Done    int            `json:"done"`
	ByColor map[string]int `json:"byColor"` // 未完了の、色ごとの数
}

type visibleState struct {
	Hidden bool  `json:"hidden"`
	Items  []int `json:"items"` // 一覧の番号
	Same   bool  `json:"same"`  // 番号と、返ったコメントが合っているか
}

var (
	wantColors = []string{"red=Must fix", "=Comment", "blue=Question", "green=Suggestion"}
	wantCount  = commentCount{Open: 5, Done: 3, ByColor: map[string]int{"red": 1, "": 2, "blue": 1, "green": 1}}

	wantAll  = []int{0, 1, 2, 3, 4, 5, 6, 7}
	wantOpen = []int{0, 1, 3, 4, 7}
)

// checkCommentState は、色・数・隠し方・移る先を判定する（UT-839。**空なら合格**）。
func checkCommentState(got commentStateReport, in commentStateInput) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "コメントの色とまとめ方: "+fmt.Sprintf(format, args...))
	}

	if in.Err != nil {
		add("Go の書く形を通せない: %v（MD-093, IMP-139）", in.Err)
	} else if !slices.Equal(in.Comments, stateComments) {
		add("Go が書いて読み直した一覧が %+v（%+v を期待。MD-093, IMP-139）", in.Comments, stateComments)
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	if !slices.Equal(got.Colors, wantColors) {
		add("色の並びと名前が %q（%q を期待。FR-163, UI-059）", got.Colors, wantColors)
	}
	if len(got.Heaviest) != len(stateGroups) || len(got.Next) != len(stateSteps) || len(got.Visible) != 3 {
		add("結果の数が %d・%d・%d（%d・%d・3 を期待）", len(got.Heaviest), len(got.Next), len(got.Visible), len(stateGroups), len(stateSteps))
		return failures
	}
	for i, g := range stateGroups {
		if got.Heaviest[i] != g.Want {
			add("まとめた● %v の色が %q（%q を期待。未完了のうち、いちばん重い色。DSP-134）", g.Items, got.Heaviest[i], g.Want)
		}
	}
	if got.Count.Open != wantCount.Open || got.Count.Done != wantCount.Done || !reflect.DeepEqual(got.Count.ByColor, wantCount.ByColor) {
		add("数が %+v（%+v を期待。内訳は未完了だけを数える。UI-059）", got.Count, wantCount)
	}
	for i, s := range stateSteps {
		if got.Next[i] != s.Want {
			add("移る先 [%s] が %d（%d を期待。FR-164, IMP-282）", s.Name, got.Next[i], s.Want)
		}
	}
	for i, want := range []visibleState{{false, wantAll, true}, {true, wantOpen, true}, {false, wantAll, true}} {
		if v := got.Visible[i]; v.Hidden != want.Hidden || !slices.Equal(v.Items, want.Items) || !v.Same {
			add("Hide done の %d 回目の一覧が %+v（%+v を期待。番号は元のまま。IMP-282）", i, v, want)
		}
	}
	return failures
}
