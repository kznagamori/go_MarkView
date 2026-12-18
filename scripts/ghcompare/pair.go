package main

import (
	"errors"
	"fmt"
	"slices"
)

// 本ファイルは、GitHub の本文と MarkView の本文の要素を順に対応させる（BR-055, UT-831）。

// diffKind は違いの種類。
type diffKind string

const (
	sameElement  diffKind = ""              // 対応している（スタイルと大きさは別に比べる）
	tagDiffers   diffKind = "tag"           // 同じ位置で要素が違う
	textDiffers  diffKind = "text"          // 同じ位置で文字が違う
	onlyGitHub   diffKind = "only-github"   // GitHub の側にだけある
	onlyMarkView diffKind = "only-markview" // MarkView の側にだけある
	styleDiffers diffKind = "style"         // 対応した要素の、計算後のスタイルの値が違う
	sizeDiffers  diffKind = "size"          // 対応した要素の大きさが違う
)

// pairing は対応付けの結果 1 件。片方にだけあるものは、もう片方が nil になる。
type pairing struct {
	kind     diffKind
	github   *element
	markview *element

	// frontMatterOnly は、Front Matter の表が MarkView の側にだけあり、**GitHub の側には 1 つも無い**ことを
	// 表す（GitHub は TOML と、別名を使った YAML を表にしない。MD-073）。両側に表があって 1 つのセルだけが
	// 多いときと見分けるために、並びの全体を持つ pair が決める。
	frontMatterOnly bool
}

// errNoElements は、比べる要素が無いことを表す番兵エラー（IMP-021）。
//
// **違い 0 件として終わらせない**（UT-831 の pair のケース 5）。ページを開けなかったか、本文を見つけられていない。
var errNoElements = errors.New("本文の要素が 1 つも無い")

// 対応付けの費用。合計が最も小さい並べ方を選ぶ。
//
// **片方にだけあるものを 2、位置は同じで文字か要素の片方だけが違うものを 3 とする。** 片方にだけあるもの
// 2 つ（4）よりは安く、1 つずらせば同じ要素どうしが対応するとき（2）よりは高い。途中に 1 つ増えた要素は、
// 後ろをずらさず 1 件だけになる（UT-831 の pair のケース 3）。
const (
	costGap      = 2
	costMismatch = 3
	costParts    = 1 // 同じ部品どうし（読めない画像・描けなかった図）。文字も要素も違ってよい
)

// pair は 2 つの本文の要素を、上から順に対応させる。戻り値は本文の順に並ぶ。
//
// 決めた部品（見出しのアンカーと、読み上げのための脚注の見出しと、notCompared に挙げた部品）と、図と数式の中身は、対応させる前に両側から
// 除く。**文字か要素の片方でも違えば、対応させたうえで違いとして出す**（黙って対応させない。ケース 4）。
// 両方が違うものは対応させず、片方にだけあるもの 2 件にする。
func pair(github, markview []element) ([]pairing, error) {
	gh, mv := compared(github), compared(markview)
	if len(gh) == 0 {
		return nil, fmt.Errorf("GitHub の側に%w（受け取った要素は %d 件）", errNoElements, len(github))
	}
	if len(mv) == 0 {
		return nil, fmt.Errorf("MarkView の側に%w（受け取った要素は %d 件）", errNoElements, len(markview))
	}

	hasFrontMatter := slices.ContainsFunc(gh, func(e *element) bool { return e.in(inFrontMatter) })
	pairs := align(gh, mv)
	for i := range pairs {
		p := &pairs[i]
		p.frontMatterOnly = p.kind == onlyMarkView && p.markview.in(inFrontMatter) && !hasFrontMatter
	}
	return pairs, nil
}

// compared は、比べないもの（決めた部品と、図と数式の中身）を除く。
//
// **Mermaid の図の中身は、どの場合も比べない**（4.160.0。BR-055）——GitHub は図を別のページ（iframe）で描き、中を読めない。
// 4.159.0 までは MD-003 の表の行（ラベルの HTML・シーケンス図の行の間隔）に結び付けていたが、2 つの行を表から外したため、
// 表の行と切り離した。
func compared(elements []element) []*element {
	var out []*element
	for i := range elements {
		if e := &elements[i]; !e.is(partHeadingAnchor) && !e.is(partFootnoteLabel) && !e.in(inDiagram) && !excluded(e) {
			out = append(out, e)
		}
	}
	return out
}

// match は、2 つの要素を対応させたときの違いの種類と費用を返す。対応させられなければ ok が偽。
func match(g, m *element) (kind diffKind, cost int32, ok bool) {
	sameTag, sameText := g.Tag == m.Tag, g.Text == m.Text

	kind = sameElement
	switch {
	case !sameTag:
		kind = tagDiffers
	case !sameText:
		kind = textDiffers
	}

	switch {
	case sameTag && sameText:
		return kind, 0, true
	case g.Part != "" && g.Part == m.Part:
		return kind, costParts, true
	case sameTag || sameText:
		return kind, costMismatch, true
	}
	return kind, 0, false
}

// align は費用の合計が最も小さい並べ方を選ぶ（編集距離と同じ動的計画法）。
func align(gh, mv []*element) []pairing {
	// cost[i][j] は、gh[i:] と mv[j:] を対応させる費用。後ろから埋め、前から順に取り出す。
	cost := make([][]int32, len(gh)+1)
	for i := range cost {
		cost[i] = make([]int32, len(mv)+1)
	}
	for i := len(gh); i >= 0; i-- {
		for j := len(mv); j >= 0; j-- {
			switch {
			case i == len(gh):
				cost[i][j] = int32(len(mv)-j) * costGap
				continue
			case j == len(mv):
				cost[i][j] = int32(len(gh)-i) * costGap
				continue
			}
			best := min(cost[i+1][j], cost[i][j+1]) + costGap
			if _, c, ok := match(gh[i], mv[j]); ok {
				best = min(best, c+cost[i+1][j+1])
			}
			cost[i][j] = best
		}
	}

	var pairs []pairing
	i, j := 0, 0
	for i < len(gh) && j < len(mv) {
		kind, c, ok := match(gh[i], mv[j])
		switch {
		case ok && cost[i][j] == c+cost[i+1][j+1]:
			pairs = append(pairs, pairing{kind: kind, github: gh[i], markview: mv[j]})
			i++
			j++
		case cost[i][j] == costGap+cost[i+1][j]:
			pairs = append(pairs, pairing{kind: onlyGitHub, github: gh[i]})
			i++
		default:
			pairs = append(pairs, pairing{kind: onlyMarkView, markview: mv[j]})
			j++
		}
	}
	for ; i < len(gh); i++ {
		pairs = append(pairs, pairing{kind: onlyGitHub, github: gh[i]})
	}
	for ; j < len(mv); j++ {
		pairs = append(pairs, pairing{kind: onlyMarkView, markview: mv[j]})
	}
	return pairs
}
