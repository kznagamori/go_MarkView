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
	return append(checkCommon(got), checkCommentPositions(got.Comments, throughFile)...)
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
	if got.Lines == 0 || got.Drawn < 2 {
		return []string{fmt.Sprintf("コメントの位置: 本文の行の目印が %d 個・描けた数式と図が %d 個（検査が何も見ていない）", got.Lines, got.Drawn)}
	}

	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "コメントの位置: "+fmt.Sprintf(format, args...))
	}

	for _, round := range []struct {
		name  string
		modes []commentsLocate
	}{{"描く前", got.Before}, {"描いた後", got.After}} {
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
				switch {
				case r.Lost != p.Lost:
					add("%s [%s]: 見つからない = %t（%t を期待）。返った行 %d", at, p.Mark, r.Lost, p.Lost, r.Line)
				case r.Line != p.Line:
					add("%s [%s]: %d 行目（%d 行目を期待）", at, p.Mark, r.Line, p.Line)
				case p.Comment.Kind == "text" && !p.Lost && r.Text != p.Comment.Quote:
					add("%s [%s]: 範囲の文字が %q（控えた文字 %q を期待。行は合っていても、別の所をハイライトする）", at, p.Mark, r.Text, p.Comment.Quote)
				}
			}
		}
	}
	if len(failures) == 0 && !reflect.DeepEqual(got.Before, got.After) {
		add("数式と図を描く前と後で、結果が違う")
	}

	failures = append(failures, checkCommentAnchors(got, through)...)

	if !got.CanHighlight || !slices.Contains(got.Highlights, "mv-comment") || !slices.Contains(got.Highlights, "mv-comment-current") {
		add("ハイライトが登録されていない（使える = %t、名前 %v。mv-comment と mv-comment-current を期待。IMP-281）", got.CanHighlight, got.Highlights)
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
