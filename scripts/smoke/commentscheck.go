package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/document"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// コメントの位置と控えの判定（UT-836。BR-054, E2E-109 の 22。決めた文書とコメントは comments.go）。

// frontMatterModes は Front Matter の見せ方（FR-029）。
var frontMatterModes = []string{"hidden", "table", "source"}

func checkComments(_ renderer.Result, _ goVisible, got report) []string {
	failures := append(checkCommon(got), checkCommentPositions(got.Comments, throughFile)...)

	return append(failures, checkCommentState(got.Comments.State, stateInput())...) // commentstate.go
}

// checkCommentPositions は、コメントの位置と控えを判定する（UT-836）。**空なら合格。** through は、控えを Go の書く形に通して
// 読み直す関数（本番は throughFile。単体テストは、判定だけを見るために差し替える）。
func checkCommentPositions(got commentsReport, through func(commentAnchor) (commentAnchor, error)) []string {
	if !got.Imported {
		return []string{"コメントの位置: " + got.Error}
	}
	if got.Error != "" {
		return []string{"コメントの位置: 途中で止まった: " + got.Error}
	}
	if got.Lines == 0 || got.Drawn < 3 {
		return []string{fmt.Sprintf("コメントの位置: 本文の行の目印が %d 個・描けた数式と図が %d 個（検査が何も見ていない）", got.Lines, got.Drawn)}
	}

	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "コメントの位置: "+fmt.Sprintf(format, args...))
	}

	for _, round := range []struct {
		name  string
		modes []commentsLocate
		drawn bool
		view  bool // GitHub view の間か
	}{{"描く前", got.Before, false, false}, {"描いた後", got.After, true, false}, {"GitHub view", got.GitHub, true, true}} {
		if len(round.modes) != len(frontMatterModes) {
			add("%sの結果が %d 件（Front Matter の見せ方 %d つを期待）", round.name, len(round.modes), len(frontMatterModes))
			continue
		}
		for i, mode := range round.modes {
			at := fmt.Sprintf("%s・Front Matter %s", round.name, frontMatterModes[i])
			if len(mode.Results) != len(commentProbes) {
				add("%s: 結果が %d 件（%d 件を期待）", at, len(mode.Results), len(commentProbes))
				continue
			}
			for k, p := range commentProbes {
				r := mode.Results[k]
				if r.Text != "" && p.Comment.Kind == "text" && !p.Lost && !(p.Diagram && round.drawn) && r.Again != p.wantText() {
					add("%s [%s]: 見つけた範囲から作り直した控えが %q（%q を期待。直すたびに、コメントの付いた文字が変わる）", at, p.Mark, r.Again, p.wantText())
				}
				switch {
				case r.Lost != p.Lost:
					add("%s [%s]: 見つからない = %t（%t を期待）。返った行 %d", at, p.Mark, r.Lost, p.Lost, r.Line)
				case r.Line != p.Line:
					add("%s [%s]: %d 行目（%d 行目を期待）", at, p.Mark, r.Line, p.Line)
				case p.Diagram && round.drawn:
					if r.Text != "" {
						add("%s [%s]: 図を見せているのに、範囲の文字 %q がある（見えない所を塗る。IMP-281）", at, p.Mark, r.Text)
					}
				case p.Math && round.view:
					// 数式の要素の文字は書かれたものと違うので、前後の文字と、範囲があることだけを見る
					before, after, _ := strings.Cut(p.wantText(), commentsMath)
					if r.Text == "" || !strings.HasPrefix(r.Text, before) || !strings.HasSuffix(r.Text, after) {
						add("%s [%s]: 範囲の文字が %q（%q で始まり %q で終わることを期待）", at, p.Mark, r.Text, before, after)
					}
				case p.Comment.Kind == "text" && !p.Lost && r.Text != p.wantText():
					add("%s [%s]: 範囲の文字が %q（控えた文字 %q を期待。行は合っていても、別の所をハイライトする）", at, p.Mark, r.Text, p.wantText())
				}
			}
		}
	}
	if len(failures) == 0 && !reflect.DeepEqual(withoutDiagramText(got.Before), withoutDiagramText(got.After)) {
		add("数式と図を描く前と後で、結果が違う")
	}

	failures = append(failures, checkCommentAnchors(got, through)...)

	if !got.CanHighlight {
		add("ハイライトを使えない（IMP-281）")
		return failures
	}
	failures = append(failures, checkMarkLayers(got.Highlights)...)
	return append(failures, checkClearedMarks(got.Cleared)...)
}

// withoutDiagramText は、図のコードに付いたものの範囲の文字を除いた写しを返す（描いた後は、範囲が無いのが正しい）。
func withoutDiagramText(modes []commentsLocate) []commentsLocate {
	out := make([]commentsLocate, 0, len(modes))
	for _, mode := range modes {
		results := slices.Clone(mode.Results)
		for k := range results {
			if commentProbes[k].Diagram {
				results[k].Text, results[k].Again = "", ""
			}
		}
		out = append(out, commentsLocate{FrontMatter: mode.FrontMatter, Results: results})
	}
	return out
}

// markLayers は、登録されるはずの名前（IMP-281, DSP-134。4.187.0）。**奥から手前の順**——軽い色の上に重い色を、その上に、
// 吹き出しを開いているものを重ねる。
var markLayers = []string{
	"mv-comment-gray", "mv-comment-green", "mv-comment-blue", "mv-comment-yellow", "mv-comment-red",
	"mv-comment-gray-current", "mv-comment-green-current", "mv-comment-blue-current", "mv-comment-yellow-current", "mv-comment-red-current",
}

// checkMarkLayers は、色ごとの名前と重なりの順を判定する（UT-836 のケース 9・11。4.187.0）。ページは、名前 1 つに範囲を 1 つずつ
// 渡し、**完了して、開いていないもの**も 1 つ混ぜる（塗らない。FR-163）。
func checkMarkLayers(got []markLayer) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "コメントのハイライト: "+fmt.Sprintf(format, args...))
	}

	if len(got) == 0 {
		add("1 つも登録されていない（commentmark.js の showMarks。IMP-281, IMP-282）")
		return failures
	}

	byName := map[string]markLayer{}
	for _, layer := range got {
		byName[layer.Name] = layer
		if !slices.Contains(markLayers, layer.Name) {
			add("知らない名前 %q（CSS に色が無い。DSP-134）", layer.Name)
		}
	}

	last := ""
	for _, name := range markLayers {
		layer, ok := byName[name]
		if !ok {
			add("名前 %s が無い（IMP-281, DSP-134）", name)
			continue
		}
		if layer.Size != 1 {
			add("%s の範囲が %d 個（1 個を期待。別の色か、完了したものを塗っている。FR-163）", name, layer.Size)
		}
		if last != "" && layer.Priority <= byName[last].Priority {
			add("%s（%d）が %s（%d）より手前にない（IMP-282, DSP-134）", name, layer.Priority, last, byName[last].Priority)
		}
		last = name
	}
	return failures
}

// checkClearedMarks は、登録し直す・外すときに、前の範囲を空にしているかを判定する（UT-836 のケース 15〜17。BUG-238。4.323.0）。
//
// **WebKitGTK は、登録から外しただけの範囲を描き直さない**（完了・削除したコメントの色が画面に残る）。Chromium では残らないので、
// 範囲の数で見る（NFR-061）。
func checkClearedMarks(got clearedMarks) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "コメントのハイライト: "+fmt.Sprintf(format, args...))
	}

	if len(got.Again) != len(markLayers) || len(got.Gone) != len(markLayers)+1 {
		add("前に登録したものが %d 個・%d 個（%d 個と %d 個を期待。検査が何も見ていない）", len(got.Again), len(got.Gone), len(markLayers), len(markLayers)+1)
		return failures
	}
	left := func(when string, sizes []int) {
		if slices.Max(sizes) > 0 {
			add("%s、前の範囲が残っている（%v。WebKitGTK で、色が画面に残る。IMP-281, NFR-061）", when, sizes)
		}
	}
	left("登録し直した後に", got.Again)
	left("すべて外した後に", got.Gone)
	if got.Fresh != 1 {
		add("登録し直した後に塗られている範囲が %d 個（1 個を期待。新しく登録したものまで空にしている）", got.Fresh)
	}
	return failures
}

// checkCommentAnchors は、控えの作り方と、Go の書く形との往復を判定する（UT-836 のケース 5〜8）。
func checkCommentAnchors(got commentsReport, through func(commentAnchor) (commentAnchor, error)) []string {
	var failures []string
	add := func(name, format string, args ...any) {
		failures = append(failures, fmt.Sprintf("コメントの控え [%s]: %s", name, fmt.Sprintf(format, args...)))
	}
	if len(got.Selections) != len(commentSelections) || len(got.Anchors) != len(commentLines) {
		add("数", "選択 %d 件・行 %d 件（%d 件と %d 件を期待）", len(got.Selections), len(got.Anchors), len(commentSelections), len(commentLines))
		return failures
	}

	check := func(made commentMade, want *commentAnchor) {
		switch {
		case want == nil && made.Anchor != nil:
			add(made.Name, "控えられる文字が無いのに %+v を返した", *made.Anchor)
			return
		case want == nil:
			return
		case made.Anchor == nil || *made.Anchor != *want:
			add(made.Name, "控えが %s（%+v を期待。IMP-281）", describeAnchor(made.Anchor), *want)
			return
		}
		// 付けた直後に、別の所へ出ない
		if made.Located != want.Line || made.Lost {
			add(made.Name, "作った控えで求め直すと %d 行目（見つからない = %t。%d 行目を期待）", made.Located, made.Lost, want.Line)
		}
		// **Go と画面の境目**: 画面が作った控えを Go が書き、次に開いたときに Go が読んで画面へ渡す。空白と文字の数え方が
		// 片方だけ違うと、付けた本人の画面では正しく見え、開き直したときにだけ見つからなくなる
		if back, err := through(*made.Anchor); err != nil {
			add(made.Name, "Go の書く形を通せない: %v", err)
		} else if back != *made.Anchor {
			add(made.Name, "Go の書く形を通すと %+v に変わる（MD-093 の「文字の書き方」の 2）", back)
		}
	}
	for i, s := range commentSelections {
		check(got.Selections[i], s.Want)
	}
	for i, l := range commentLines {
		check(got.Anchors[i], &l.Want)
	}
	return failures
}

func describeAnchor(a *commentAnchor) string {
	if a == nil {
		return "無い"
	}
	return fmt.Sprintf("%+v", *a)
}

// throughFile は、控えを持つコメントを文書の末尾に書き、読み直したものの控えを返す（本番の document と同じ手順）。
func throughFile(a commentAnchor) (commentAnchor, error) {
	r := renderer.New()
	raw := []byte(strings.Repeat("line\n\n", a.Line) + "last\n")
	c := document.Comment{Line: a.Line, Kind: document.AnchorKind(a.Kind), Before: a.Before, Quote: a.Quote, After: a.After, Text: "c"}
	ch, err := document.PlanAddComment(r, raw, c)
	if err != nil {
		return commentAnchor{}, err
	}
	after, err := ch.Apply(raw)
	if err != nil {
		return commentAnchor{}, err
	}
	text, _ := document.Normalize(after)
	locs, err := r.Locate(text)
	if err != nil {
		return commentAnchor{}, err
	}
	list, _ := document.ParseComments(text, locs.Comments)
	if len(list) != 1 {
		return commentAnchor{}, fmt.Errorf("読み直したコメントが %d 個", len(list))
	}
	got := list[0]
	return commentAnchor{Line: got.Line, Kind: string(got.Kind), Before: got.Before, Quote: got.Quote, After: got.After}, nil
}
