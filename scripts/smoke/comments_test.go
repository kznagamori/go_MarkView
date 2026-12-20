package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// コメントの位置の判定（UT-836。根拠: FR-160, FR-161, FR-162, MD-093, NFR-030, BR-054 / IMP-281, IMP-139。4.172.0）。

// okComments は、決めたコメントがどれも期待のとおりに求まった結果を組み立てる。
func okComments() commentsReport {
	results := func() []commentResult {
		var out []commentResult
		for _, p := range commentProbes {
			r := commentResult{Line: p.Line, Lost: p.Lost}
			if p.Comment.Kind == "text" && !p.Lost {
				r.Text = p.Comment.Quote
			}
			out = append(out, r)
		}
		return out
	}
	round := func() []commentsLocate {
		return []commentsLocate{{"hidden", results()}, {"table", results()}, {"source", results()}}
	}
	got := commentsReport{
		Imported: true, Lines: 36, Drawn: 2, Before: round(), After: round(),
		CanHighlight: true, Highlights: []string{"mv-comment", "mv-comment-current"},
	}
	for _, s := range commentSelections {
		made := commentMade{Name: s.Name}
		if s.Want != nil {
			a := *s.Want
			made.Anchor, made.Located = &a, a.Line
		}
		got.Selections = append(got.Selections, made)
	}
	for _, l := range commentLines {
		a := l.Want
		got.Anchors = append(got.Anchors, commentMade{Name: l.Name, Anchor: &a, Located: a.Line})
	}
	return got
}

// same は、Go の書く形を通しても控えが変わらない（UT-836 のケース 8 の合格する側）。
func same(a commentAnchor) (commentAnchor, error) { return a, nil }

// probeAt は、記号で始まる決めたコメントの番号を返す。
func probeAt(t *testing.T, mark string) int {
	t.Helper()

	i := slices.IndexFunc(commentProbes, func(p commentProbe) bool { return strings.HasPrefix(p.Mark, mark) })
	if i < 0 {
		t.Fatalf("前提: 決めたコメント %q が無い", mark)
	}
	return i
}

// TestCheckCommentPositions は UT-836 のケース 1〜10 を検証する。
func TestCheckCommentPositions(t *testing.T) {
	t.Run("1 合格", func(t *testing.T) {
		expectExactly(t, checkCommentPositions(okComments(), same), nil)
	})

	// 2: どの決めたコメントも、行・見つかるか・範囲の文字のどれか 1 つが違えば、記号を挙げて落ちる
	for i, p := range commentProbes {
		t.Run("2 "+p.Mark, func(t *testing.T) {
			wrongLine := okComments()
			wrongLine.After[2].Results[i].Line++
			expectExactly(t, checkCommentPositions(wrongLine, same), []string{"描いた後・Front Matter source [" + p.Mark + "]"})

			wrongLost := okComments()
			wrongLost.Before[0].Results[i].Lost = !p.Lost
			expectExactly(t, checkCommentPositions(wrongLost, same), []string{"描く前・Front Matter hidden [" + p.Mark + "]: 見つからない"})
		})
	}

	tests := []struct {
		name    string
		mutate  func(*commentsReport)
		through func(commentAnchor) (commentAnchor, error)
		want    []string
	}{
		{"3 描く前と後で範囲の文字だけが違う", func(c *commentsReport) {
			// 見つからないものの範囲の文字は、行と違って 2 では見ない
			c.Before[1].Results[probeAt(t, "g")].Text = "x"
		}, same, []string{"描く前と後で、結果が違う"}},
		{"4 範囲の文字が控えた文字と違う", func(c *commentsReport) {
			c.Before[0].Results[probeAt(t, "d")].Text = "twin wor"
		}, same, []string{`範囲の文字が "twin wor"`}},
		{"5 前と後を片側ずつ足した控え", func(c *commentsReport) {
			c.Selections[1].Anchor.After = ""
		}, same, []string{"コメントの控え [3 か所に出る文字]"}},
		{"5 1 度だけ出る文字に前後が付く", func(c *commentsReport) {
			c.Selections[0].Anchor.Before = "one "
		}, same, []string{"コメントの控え [1 度だけ出る文字]"}},
		{"5 200 字で切っていない", func(c *commentsReport) {
			c.Selections[2].Anchor.Quote += "x"
		}, same, []string{"コメントの控え [201 字を超える選択]"}},
		{"5 2 つ目の段落まで入る", func(c *commentsReport) {
			c.Selections[3].Anchor.Quote += " Right twin"
		}, same, []string{"コメントの控え [2 つの段落にまたがる選択]"}},
		{"5 絵文字が割れる", func(c *commentsReport) {
			c.Selections[4].Anchor.Quote = strings.Replace(c.Selections[4].Anchor.Quote, "😀", "\ufffd", 1)
		}, same, []string{"コメントの控え [絵文字が 200 字目にある選択]"}},
		{"5 Front Matter の表と原文の両方を数える", func(c *commentsReport) {
			c.Selections[5].Anchor.Before, c.Selections[5].Anchor.After = "owner ", " "
		}, same, []string{"コメントの控え [Front Matter の値]"}},
		{"5 図だけの選択に控えを返す", func(c *commentsReport) {
			c.Selections[6].Anchor = ptr(textAt(51, "", "diagram label", ""))
		}, same, []string{"控えられる文字が無いのに"}},
		{"6 24 字で止まる", func(c *commentsReport) {
			c.Anchors[1].Anchor.Quote = "Same beginning of two pa"
		}, same, []string{"コメントの控え [同じ書き出しの段落が 2 つ]"}},
		{"6 画像だけの行に文字がある", func(c *commentsReport) {
			c.Anchors[2].Anchor = &commentAnchor{Line: 75, Kind: "line", Quote: "dot"}
		}, same, []string{"コメントの控え [画像だけの行]"}},
		{"7 作った控えで求め直すと別の行", func(c *commentsReport) { c.Selections[1].Located = 59 },
			same, []string{"作った控えで求め直すと 59 行目"}},
		{"7 作った控えで見つからない", func(c *commentsReport) { c.Anchors[0].Lost = true },
			same, []string{"見つからない = true"}},
		{"9 ハイライトの名前が無い", func(c *commentsReport) { c.Highlights = []string{"mv-comment"} },
			same, []string{"ハイライトが登録されていない"}},
		{"9 使えない", func(c *commentsReport) { c.CanHighlight, c.Highlights = false, nil },
			same, []string{"ハイライトが登録されていない"}},
		{"10 結果が 1 つ足りない", func(c *commentsReport) { c.Before[1].Results = c.Before[1].Results[1:] },
			same, []string{"描く前・Front Matter table: 結果が"}},
		{"10 Front Matter の見せ方が足りない", func(c *commentsReport) { c.After = c.After[:2] },
			same, []string{"描いた後の結果が 2 件"}},
		{"10 選択の結果が足りない", func(c *commentsReport) { c.Selections = c.Selections[1:] },
			same, []string{"コメントの控え [数]"}},
		{"10 本文の目印が 1 つも無い", func(c *commentsReport) { c.Lines = 0 }, same, []string{"行の目印が 0 個"}},
		{"10 数式か図が描けていない", func(c *commentsReport) { c.Drawn = 1 }, same, []string{"描けた数式と図が 1 個"}},
		{"10 本番の関数が無い", func(c *commentsReport) { *c = commentsReport{Error: "not found"} }, same, []string{"not found"}},
		{"10 途中で止まった", func(c *commentsReport) { c.Error = "boom" }, same, []string{"途中で止まった: boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okComments()
			tt.mutate(&got)
			expectExactly(t, checkCommentPositions(got, tt.through), tt.want)
		})
	}

	// 8: Go の書く形を通すと、空白の数え方が違って控えが変わる / 通せない
	t.Run("8 Go の書く形で控えが変わる", func(t *testing.T) {
		through := func(a commentAnchor) (commentAnchor, error) {
			if strings.Contains(a.Quote, "くり返し") {
				a.Quote = "くり返"
			}
			return a, nil
		}
		expectExactly(t, checkCommentPositions(okComments(), through), []string{"コメントの控え [3 か所に出る文字]: Go の書く形を通すと"})

		broken := func(a commentAnchor) (commentAnchor, error) {
			if a.Kind == "" && a.Line == 75 {
				return a, errors.New("boom")
			}
			return a, nil
		}
		expectExactly(t, checkCommentPositions(okComments(), broken), []string{"コメントの控え [画像だけの行]: Go の書く形を通せない: boom"})
	})
}

// TestCommentsDoc は、決めた文書の行番号と、決めたコメントの文字が合っていることを見る（表の健全性。数え間違いで、違う
// 行を正しいとしないため）。
func TestCommentsDoc(t *testing.T) {
	if len(commentsDoc) != commentsLastLine {
		t.Fatalf("文書が %d 行, want %d", len(commentsDoc), commentsLastLine)
	}
	if strings.Count(strings.Join(commentsDoc, "\n"), "\n") != commentsLastLine-1 {
		t.Error("1 つの要素に改行が混ざっている（行番号がずれる）")
	}
	for _, p := range commentProbes {
		// 全体が 1 行に収まる文字だけを確かめる（j・o は行をまたぐ。l は、ブロックの最初の行を指す）
		if p.Lost || p.Comment.Kind != "text" || strings.HasPrefix(p.Mark, "j") || strings.HasPrefix(p.Mark, "l") || strings.Contains(p.Mark, "改行") {
			continue
		}
		if line := commentsDoc[p.Line-1]; !strings.Contains(line, p.Comment.Quote) {
			t.Errorf("%s: %d 行目 %q に %q が無い", p.Mark, p.Line, line, p.Comment.Quote)
		}
	}
	if n := len([]rune(commentsEmoji)); n < 201 || []rune(commentsEmoji)[199] != '😀' {
		t.Errorf("絵文字が 200 字目に無い（%d 字）", n)
	}
}
