package main

import (
	"regexp"
	"slices"
	"strings"
)

// 本ファイルは、違い 1 つを「確かめるもの」か「受け入れた違い」に分ける（BR-055, MD-003, UT-831）。
//
// **迷ったら「確かめるもの」にする。** 合否を出さない道具では、受け入れすぎると本当の違いが「受け入れた」側に
// 紛れ、人が読んでも気づけない。条件は、MD-003 の行が受け入れている値だけに当たるまで絞る——「コードブロックの
// 中だから」「Front Matter だから」のような場所だけの条件にしない。
//
// **MD-003 の 2 つ目の表の行を増減したら、下の 2 つの一覧（acceptedRules / notCompared）と UT-831 の
// ケース 8・9 を同じ変更で直す。** 行の名前は、表の「違い」の列から強調の記号と末尾のかっこ書きを除いたもの。

// difference は、対応付けの結果から取り出した違い 1 つ。
type difference struct {
	pairing // kind が styleDiffers / sizeDiffers のときは、github と markview の両方がある

	prop string // 値の違うプロパティの名前。styleDiffers のときだけ
}

// style は、prop の値の違いかを返す。
func (d difference) style(prop string) bool { return d.kind == styleDiffers && d.prop == prop }

// bothIn は、両側ともその入れ物の中にあるかを返す。
func (d difference) bothIn(container string) bool {
	return d.github.in(container) && d.markview.in(container)
}

// bothAre は、両側ともその部品かを返す。
func (d difference) bothAre(part string) bool { return d.github.is(part) && d.markview.is(part) }

// attr は元の HTML の属性の値を返す。GitHub の側を先に見る（MarkView は許さない属性を落とす）。
func (d difference) attr(name string) (string, bool) {
	for _, e := range []*element{d.github, d.markview} {
		if e == nil {
			continue
		}
		if v, ok := e.Attrs[name]; ok {
			return v, true
		}
	}
	return "", false
}

// rule は受け入れる違いの条件 1 つ。row は MD-003 の 2 つ目の表の行の名前。
type rule struct {
	row    string
	accept func(difference) bool
}

// acceptedRules は受け入れる違いの一覧。上から順に見て、最初に当たった行の名前を使う（狭い条件を先に置く——
// PlantUML の原文はコードブロックの中でもあり、表示しないパスの画像は読めない画像でもある）。
var acceptedRules = []rule{
	{"PlantUML の原文の色", func(d difference) bool { return isWordColor(d, inPlantUML) }},
	{"コードの色", func(d difference) bool { return isWordColor(d, inCodeBlock) }},
	{"生 HTML の画像のうち、ドライブ文字で始まるパスと空白を含むパスのもの", isUnsupportedImagePath},
	{"読めない画像", isBrokenImage},
	{"サニタイズで中身ごと消すタグの文字", isDroppedTagText},
	{"Mermaid の図の操作のボタンと、描けなかった図の表示", func(d difference) bool { return d.bothAre(partDiagramError) }},
	{"Front Matter の表にするもの・値の書き方", isFrontMatter},
	{"www. で始まる裸の URL をタグで囲んだもの", isWrappedBareURL},
	{"生 HTML の表の属性の一部", isTableAttribute},
}

// omission は、比べない違い 1 つ。row は MD-003 の 2 つ目の表の行の名前。
//
// parts と containers は、対応させる前に除く部品と入れ物（pair）。どちらも空なら、計算後の値に差が出ないもの
// であり、除くものは無い。
type omission struct {
	row        string
	parts      []string
	containers []string
}

// notCompared は比べないものの一覧。見出しのアンカーと、読み上げのための脚注の見出しは MD-003 の行ではないため、
// ここには入れない（compared）。
var notCompared = []omission{
	{row: "日本語の書体"}, // どちらも書体を指定しない。値は同じで、描く書体だけがブラウザで決まる
	{row: "一部の数式", containers: []string{inMath}},
	{row: "Mermaid のラベルに書いた HTML の扱い", containers: []string{inDiagram}},
	{row: "Mermaid のシーケンス図の行の間隔", containers: []string{inDiagram}}, // 図の中身は比べない（4.147.0）
	{row: "Mermaid の図の操作のボタンと、描けなかった図の表示", parts: []string{partDiagramButton}},
	{row: "コードブロックの右上のコピーボタンの見た目", parts: []string{partCopyButton}},
}

// classify は、違いが受け入れたものなら MD-003 の 2 つ目の表の行の名前を返す。**空なら「確かめるもの」。**
func classify(d difference) string {
	for _, r := range acceptedRules {
		if r.accept(d) {
			return r.row
		}
	}
	return ""
}

// excluded は、対応させる前に除く要素かを返す。
func excluded(e *element) bool {
	return slices.ContainsFunc(notCompared, func(o omission) bool {
		return slices.ContainsFunc(o.parts, e.is) || slices.ContainsFunc(o.containers, e.in)
	})
}

// isWordColor は、その入れ物の中の**単語の文字の色**の違いかを返す。
//
// 太さ・書体・地の色と、**ブロックそのもの（pre）の文字の色は受け入れない**。ブロックの文字の色は、引用の中の
// コードブロックが引用の薄い色になっていた拾い漏らし（BUG-069 の 6）が現れる所である。
func isWordColor(d difference, container string) bool {
	return d.style("color") && d.github.Tag == wordTag && d.bothIn(container)
}

// isBrokenImage は、読めない画像の見せ方の違いかを返す。
//
// **GitHub の側で読めている画像は受け入れない**——MarkView だけが読めていないなら、MarkView の不具合である
// （BUG-033 の形）。MarkView の側にだけ枠があるときは受け入れる（UT-831 の classify のケース 7）。GitHub の
// 画像と対応しなければ、その画像は「GitHub の側にだけあるもの」として別に出る。
func isBrokenImage(d difference) bool {
	return d.bothAre(partBrokenImage) || d.kind == onlyMarkView && d.markview.is(partBrokenImage)
}

// unsupportedImagePath は、MarkView が生 HTML の画像で表示しないパス（MD-072 の制限）。
var unsupportedImagePath = regexp.MustCompile(`^[A-Za-z]:[/\\]|\s`)

func isUnsupportedImagePath(d difference) bool {
	src, _ := d.attr("src")
	return d.markview.is(partBrokenImage) && unsupportedImagePath.MatchString(src)
}

// droppedTags は、GitHub が文字として見せ、MarkView が中身ごと消すタグ（MD-072）。GFM が文字に直すタグのうち、
// bluemonday が中身ごと捨てるものに限る（ほかのタグは、MarkView でも中身の文字が残る）。
const droppedTags = `(?:script|style|iframe|noembed|noframes|title)`

var (
	droppedStart = regexp.MustCompile(`(?i)<` + droppedTags + `(?:[\s/>]|$)`)

	// droppedSpan は始まりから終わりまで。文字の頭（element.Text）は途中で切れるため、終わりが無ければ末尾まで。
	droppedSpan = regexp.MustCompile(`(?i)<` + droppedTags + `(?:$|[\s/>].*?(?:</` + droppedTags + `\s*>|$))`)
)

// isDroppedTagText は、GitHub が見せているタグの文字だけの違いかを返す。
//
// 本文の直下の文字としてまるごと余っているか、要素の中に挟まっていて、**タグを除いた残りの文字が MarkView と
// 同じ**ものに限る。コードの中の `<script>` は、どちらの画面にも文字として出るはずなので受け入れない。
func isDroppedTagText(d difference) bool {
	switch d.kind {
	case onlyGitHub:
		at := droppedStart.FindStringIndex(d.github.Text)
		return d.github.Tag == textTag && at != nil && at[0] == 0
	case textDiffers:
		gh, mv := d.github.Text, d.markview.Text
		if slices.Contains([]string{"pre", "code", wordTag}, d.github.Tag) || !droppedStart.MatchString(gh) || droppedStart.MatchString(mv) {
			return false
		}
		rest := strings.Join(strings.Fields(droppedSpan.ReplaceAllString(gh, "")), " ")
		if rest == "" {
			return mv == ""
		}
		return strings.HasPrefix(mv, rest)
	}
	return false
}

// Front Matter の値の書き方のうち、違いを受け入れるもの（MD-073 の「値の書き方」の表）。左が MarkView
// （書かれたまま）、右が GitHub。
var acceptedValues = []struct{ markview, github *regexp.Regexp }{
	{ // 時差の無い日時。GitHub は自分のサーバーの時刻帯に直し、その時差を付ける
		regexp.MustCompile(`^\d{4}-\d{1,2}-\d{1,2}(?:[Tt]|\s+)\d{1,2}:\d{2}:\d{2}(?:\.\d*)?$`),
		regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} [+-]\d{4}$`),
	},
	{ // 16 進・8 進・区切りのある数・60 進。GitHub は 10 進の数に直す
		regexp.MustCompile(`^[-+]?(?:0[xX][0-9a-fA-F_,]+|0[0-7_,]+|\d[\d_]*(?:[_,]\d[\d_]*)+|\d+(?::[0-5]?\d)+)(?:\.\d*)?$`),
		regexp.MustCompile(`^-?\d+(?:\.\d+)?$`),
	},
}

// isFrontMatter は、Front Matter の表にするものの違いか、値の書き方の違いかを返す。
//
// **表そのものは、GitHub の側に 1 つも無いときだけ受け入れる**（TOML と、別名を使った YAML）。両側に表が
// あるのにセルや行が余っていれば、描き方の違いとして確かめる。
func isFrontMatter(d difference) bool {
	switch d.kind {
	case onlyMarkView:
		return d.frontMatterOnly
	case textDiffers:
		if !d.bothIn(inFrontMatter) || !d.github.isCell() {
			return false
		}
		for _, v := range acceptedValues {
			if v.markview.MatchString(d.markview.Text) && v.github.MatchString(d.github.Text) {
				return true
			}
		}
	}
	return false
}

// isWrappedBareURL は、タグで囲んだ `www.` で始まる裸の URL の、MarkView の側にだけあるリンクかを返す（MD-002）。
//
// タグで囲まない裸の URL は GitHub でもリンクになるため、MarkView の側にだけあれば確かめる。
func isWrappedBareURL(d difference) bool {
	return d.kind == onlyMarkView && d.markview.Tag == "a" && d.markview.in(inInlineHTML) &&
		strings.HasPrefix(d.markview.Text, "www.")
}

// isTableAttribute は、MarkView が通さない表の属性が効いている違いかを返す（MD-072）。
//
// **属性が書かれていることに加えて、GitHub の値がその属性の決める値であることを見る。** 見ないと、属性を書いた
// セルの、関係の無い崩れまで受け入れる。大きさの違いは受け入れない（どの属性のせいかを値から決められない）。
func isTableAttribute(d difference) bool {
	if d.kind != styleDiffers || !d.bothIn(inTable) || !d.github.isCell() {
		return false
	}
	github := d.github.Style[d.prop]
	switch d.prop {
	case "white-space":
		_, nowrap := d.attr("nowrap")
		return nowrap && github == "nowrap"
	case "padding-top", "padding-right", "padding-bottom", "padding-left":
		padding, ok := d.attr("cellpadding")
		return ok && github == padding+"px"
	}
	return false
}
