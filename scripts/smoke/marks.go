package main

import (
	"fmt"
	"strconv"
	"strings"
)

// 行番号の目印と Front Matter の器の照合の検査（BR-054, E2E-109 の 10, UT-815 のケース 9・26〜31。4.118.0。
// FR-028, FR-029, NFR-030, IMP-125, IMP-129, IMP-260）。
//
// ページ（collectmarks.js）は、data-line を持つ要素ごとの本番の refs.js の lineOf の結果と data-line の値、
// div.front-matter ごとの isOwnRef と「その器の写しだけを子に持つ div に対する ownFrontMatter」の結果、本文に対する
// ownFrontMatter の結果を返すだけである。**どれが Go の出したものかは、ここ（layout.go）にリテラルで持つ。**
// refs.go から分けた（400 行の目安。IMP-011）。

// lineOrigins は行の目印の一覧が必ず含む由来（UT-815 のケース 9）。**形の崩れた値はサニタイズが落とし
// （UT-209 のケース 41）、鍵の無い要素は data-line を持たないので集まらない**——raw-no-key と raw-bad-shape は無い。
var lineOrigins = []string{originGFM, originWrongKey}

// frontMatterBody の特別な値（collectmarks.js と対になる）。
const (
	frontMatterBodyNull    = -1 // 本文に対する ownFrontMatter が null を返した
	frontMatterBodyUnknown = -2 // div.front-matter の一覧に無い要素を返した
)

// lineElement は data-line を持つ要素 1 つの事実。
type lineElement struct {
	Line  int    `json:"line"`  // lineOf の結果。数でなければ -1
	Value string `json:"value"` // data-line に書かれた値（`<鍵>:<行>`）
}

// frontMatterElement は div.front-matter 1 つの事実。
type frontMatterElement struct {
	Own   map[string]bool `json:"own"`   // isOwnRef(element, 種類) の結果
	Alone bool            `json:"alone"` // この器の写しだけを子に持つ、ページに挿さない div に対して ownFrontMatter が器を返したか
}

// writtenLine は data-line の値の最後の `:` の後ろを行として読む。読めなければ 0。
//
// **判定に使う「書かれた行」は値から読む**（UT-815 のケース 26・28）。期待の行を一覧に持たないのは、行が
// testdata/smoke.md の行の増減で一様にずれ、一覧が文書の編集のたびに崩れるためである（由来と数だけを持つ）。
func writtenLine(value string) int {
	i := strings.LastIndex(value, ":")
	if i < 0 {
		return 0
	}

	n, err := strconv.Atoi(value[i+1:])
	if err != nil || n < 1 {
		return 0
	}

	return n
}

// checkMarks は行番号の目印と Front Matter の器を判定する（UT-815 のケース 9・26〜31）。
//
// **「対象にしないこと」と「対象にすること」の両方を見る**（ケース 26〜28 と 29〜31 は両方向）。
// 27・30 だけなら「すべて 0 / null」の実装が、26・29 だけなら「鍵を見ない」実装が通る。
func checkMarks(set *failureSet, layout refLayout, got refReport) []string {
	// **lineOf / ownFrontMatter が無ければ 1 件だけ報告する**（UT-811 のケース 8 と同じ考え方）。
	if !got.MarksImported {
		return []string{"目印の照合: 行の目印と Front Matter の器を照合できない: " + got.MarksError}
	}

	var failures []string

	if len(got.Lines) != len(layout.Lines) {
		failures = append(failures,
			fmt.Sprintf("目印の照合: 行の目印（data-line を持つ要素）が %d 個（一覧は %d 個。testdata/smoke.md と検査の食い違い）",
				len(got.Lines), len(layout.Lines)))
	} else {
		for i, el := range got.Lines {
			checkLine(set, layout.Lines[i], el, i)
		}
	}

	if len(got.FrontMatters) != len(layout.FrontMatters) {
		failures = append(failures,
			fmt.Sprintf("目印の照合: Front Matter の器が %d 個（一覧は %d 個。testdata/smoke.md と検査の食い違い）",
				len(got.FrontMatters), len(layout.FrontMatters)))
	} else {
		for i, el := range got.FrontMatters {
			origin := layout.FrontMatters[i]
			checkOwn(set, "Front Matter の器", "frontmatter", origin, el.Own, i)

			if origin != originGFM && el.Alone {
				set.add(fmt.Sprintf("目印の照合: 生 HTML の器（%s）だけを子に持つ要素に対して ownFrontMatter が器を返した"+
					"（生 HTML で装った器が切り替えの対象になる。FR-029, NFR-030）", origin), i)
			}
		}
	}

	return append(failures, checkFrontMatterBody(layout, got)...)
}

// checkLine は行の目印 1 つを見る（UT-815 のケース 26〜28）。
func checkLine(set *failureSet, origin string, el lineElement, index int) {
	if origin != originGFM {
		switch {
		case el.Line >= 1:
			set.add(fmt.Sprintf("目印の照合: 生 HTML の行の目印（%s）で lineOf が 1 以上を返した"+
				"（生 HTML で偽の番号を出せる。FR-028, NFR-030）", origin), index)
		case el.Line < 0:
			set.add(fmt.Sprintf("目印の照合: 生 HTML の行の目印（%s）で lineOf が数でない値を返した（0 を期待）", origin), index)
		}

		return
	}

	written := writtenLine(el.Value)

	switch {
	case written == 0:
		set.add(fmt.Sprintf("目印の照合: Go の行の目印の data-line（%q）から行を読めない（IMP-129）", el.Value), index)
	case el.Line != written:
		set.add(fmt.Sprintf("目印の照合: Go の行の目印で lineOf が %d を返した（data-line に書かれた %d を期待。"+
			"「すべて 0」か、行を読み違えている）", el.Line, written), index)
	}
}

// checkFrontMatterBody は本文（#markdown）に対する ownFrontMatter を見る（UT-815 のケース 29〜31）。
//
// **Go の器は本文の先頭にある**ため、ここが合格しても「最初の器を返す」実装は見分けられない。それは
// 生 HTML の器の写しに対する alone（checkMarks）が見る。
func checkFrontMatterBody(layout refLayout, got refReport) []string {
	body := got.FrontMatterBody

	switch {
	case body == frontMatterBodyNull:
		return []string{"目印の照合: 本文に対する ownFrontMatter が null を返した（Go の器があるのに。表と原文が切り替わらない。FR-029）"}
	case body == frontMatterBodyUnknown || body < 0:
		return []string{"目印の照合: 本文に対する ownFrontMatter が div.front-matter でない要素を返した（FR-029）"}
	case len(got.FrontMatters) != len(layout.FrontMatters) || body >= len(layout.FrontMatters):
		// 数が食い違うときは由来に写せない（数の食い違いは checkMarks が報告する）。
		return nil
	case layout.FrontMatters[body] != originGFM:
		return []string{fmt.Sprintf("目印の照合: 本文に対する ownFrontMatter が生 HTML の器（%s）を返した"+
			"（生 HTML で装った器が切り替えの対象になる。FR-029, NFR-030）", layout.FrontMatters[body])}
	}

	return nil
}
