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
	{"コードの色", func(d difference) bool {
		return isWordColor(d, inCodeBlock) || isMarkdownRule(d) || isUncoloredHeading(d)
	}},
	{"読めない画像", isBrokenImage},
	{"Mermaid の図の操作のボタンと、描けなかった図の表示", func(d difference) bool { return d.bothAre(partDiagramError) }},
	{"Front Matter の値の書き方", isFrontMatter},
	{"読めない Front Matter のエラーの位置", isYAMLErrorPlace},
	{"数式の中の _ や * が作る斜体", isMathEmphasis},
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
	// GitHub は Mermaid 12、MarkView は 13 で描く（4.168.0）。図の中身はどの場合も比べない（compared の inDiagram）
	{row: "Mermaid の図の形の細部"},
	{row: "Mermaid の図の操作のボタンと、描けなかった図の表示", parts: []string{partDiagramButton}},
	// コピーボタンの要素は GitHub の部品（clipboard-copy）と対応しないため比べない。**置き方は、コードブロックと pre の大きさ
	// として比べる**（GitHub view は 4.160.0 から GitHub と同じ置き方。BUG-090）。表の行は、押した後の吹き出しの違い
	{row: "コードブロックのコピーボタンを押した後の Copied! の吹き出し", parts: []string{partCopyButton}},
	// 計算後の値に差が出ないもの（4.160.0 に表へ記録した。GitHub だけが付ける dir="auto" と画像を包むリンクは、見た目に出ない）
	{row: "<video>・<details name>"},
	// 見本に入れていない書き方（公開ファイルで確かめた。4.231.0 に表へ記録した）。入れると、直さない違いが毎回出る
	{row: "GitHub に上げた動画へのリンクだけの段落"},
	// 同じ（公開ファイルと、公開ページの画面で確かめた。4.272.0 に表へ記録した）
	{row: "geojson・topojson・stl のコードブロック"},
	{row: "段落と見出しの dir=\"auto\""},
	{row: "画像を押したとき"},
	// 見本に入れられない書き方（GitHub は後ろの本文を消す。4.161.0 に表へ記録した）
	{row: "生 HTML のブロックの中の <script/x> の形"},
	// 見本に入れていない書き方（Markdown API で見当を付けただけ。4.163.0。BUG-093）
	{row: "裸の URL が飲み込む範囲の中の Markdown の記号"},
	{row: "xmpp: の付いたアドレス"},
	// 見本に入れると、直さない違いが毎回出る（公開ファイルで確かめた。4.243.0。BUG-172）
	{row: "ブロック数式だけの段落に書いた、画像と空のタグ"},
	{row: "閉じていない <!-- のある文書の、脚注の一覧"}, // 見本に入れると、後ろの見本が消える（4.189.0 に表へ記録した）
	// 見本に入れると、後ろの見本の書式がすべて消える（公開ファイルで確かめた。4.280.0 に表へ記録した）
	{row: "閉じていない <select> の後ろの書式"},
	// 見本に入れると、直さない違いが毎回出る（公開ファイルで確かめた。4.297.0 に表へ記録した）
	{row: "表の中の | だけの行"},
	// 同じ。前は見本が当たっていたので、リストを分けた（見本と公開ファイルで確かめた。4.304.0 に表へ記録した）
	{row: "```math と $ の数式が一緒にあるリスト・折りたたみ"},
	// 見本に入れると、直さない違いが毎回出る（testdata/e2e/frontmatter/yaml.md の、器を装った行で確かめた。4.319.0 に表へ記録した）
	{row: "書き手が class に書いた、MarkView の内部の名前"},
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
// 太さ（Markdown の水平線と、色を付けなかったブロックの見出しだけは、下の 2 つ）・書体・地の色と、**ブロックそのもの（pre）の文字の色は受け入れない**。ブロックの文字の色は、引用の中の
// コードブロックが引用の薄い色になっていた拾い漏らし（BUG-069 の 6）が現れる所である。
func isWordColor(d difference, container string) bool {
	return d.style("color") && d.github.Tag == wordTag && d.bothIn(container)
}

// ruleWord は、Markdown の水平線の行をなす単語（同じ記号が 3 つ以上）。
var ruleWord = regexp.MustCompile(`^(?:\*{3,}|-{3,}|_{3,})$`)

// isMarkdownRule は、Markdown のコードブロックの中の水平線を、GitHub だけが太字にしている違いかを返す（4.222.0）。chroma は
// 水平線を見分けないため、画面では合わせられない。
//
// **見出しの行の太さは受け入れない**——画面を GitHub に合わせた（DSP-013）ので、違えば退行である。
func isMarkdownRule(d difference) bool {
	return d.style("font-weight") && d.github.Tag == wordTag && d.bothIn(inMarkdownCode) &&
		d.github.Style["font-weight"] == "700" && d.markview.Style["font-weight"] == "400" && ruleWord.MatchString(d.github.Text)
}

// isUncoloredHeading は、1 行がとても長くて MarkView が全体に色を付けなかった Markdown のコードブロックで、GitHub だけが見出しを
// 太字にしている違いかを返す（4.307.0。利用者の判断。BUG-184）。色付けの手間の上限で決めたことなので、画面は変えない。
//
// **色を付けたブロックの見出しは受け入れない**——画面を GitHub に合わせた（DSP-013）ので、違えば退行である。
func isUncoloredHeading(d difference) bool {
	return d.style("font-weight") && d.github.Tag == wordTag && d.bothIn(inMarkdownCode) && d.markview.in(inUncolored) &&
		d.github.Style["font-weight"] == "700" && d.markview.Style["font-weight"] == "400"
}

// isBrokenImage は、読めない画像の見せ方の違いかを返す。
//
// **GitHub の側で読めている画像は受け入れない**——MarkView だけが読めていないなら、MarkView の不具合である
// （BUG-033 の形）。MarkView の側にだけ枠があるときは受け入れる（UT-831 の classify のケース 7）。GitHub の
// 画像と対応しなければ、その画像は「GitHub の側にだけあるもの」として別に出る。
//
// **段落の高さの違いも、その全部が中の読めない画像の高さで説明できるときだけ受け入れる**（brokenImageOnly。BUG-114）。
// MarkView の枠は GitHub の印と代替テキストより高く、画像だけの段落も同じだけ高くなる。段落のほかの値（幅・行の高さ・余白）と、
// 文字と一緒に並ぶ画像の段落は受け入れない——「読めない画像の段落だから」で広く受け入れると、行の高さや余白の拾い漏らしが隠れる。
func isBrokenImage(d difference) bool {
	return d.bothAre(partBrokenImage) || d.kind == onlyMarkView && d.markview.is(partBrokenImage) ||
		d.kind == sizeDiffers && d.prop == "height" && d.brokenImageOnly
}

// isMathEmphasis は、GitHub が数式の中の `_` や `*`（`~~`）を強調の記号として読み、数式をまたいで作った要素かを返す（BUG-143）。
//
// 文字（記号が消えること）は GitHub view でも同じにしている。受け入れるのは、`$` を含むもの（数式をまたいで組になったもの）と、
// **MarkView の側が文字で出している式の中で始まるもの**（inMathText。1 つの式の中だけで組になると、文字の中に `$` は無い。
// 4.232.0）だけである。どちらでもなければ、MarkView が普通の斜体を落としたのかもしれない。
func isMathEmphasis(d difference) bool {
	return d.kind == onlyGitHub && slices.Contains([]string{"em", "strong", "del"}, d.github.Tag) &&
		(d.inMathText || strings.Contains(d.github.Text, "$"))
}

// gitHubYAMLError は、GitHub が読めない Front Matter に書く文。原因の後ろに、何を読んでいたか（ある場合だけ）と位置が付く。
var gitHubYAMLError = regexp.MustCompile(`^Error in user YAML: \(<unknown>\): (.+?)(?: while [a-z ]+)? at line \d+ column \d+$`)

// isYAMLErrorPlace は、読めない Front Matter のエラーの、位置を出すかどうかだけの違いかを返す（MD-073。4.282.0。BUG-207）。
// **原因の語は同じでなければならない**——違えば、YAML の読み手のどちらかが変わっている。
func isYAMLErrorPlace(d difference) bool {
	if d.kind != textDiffers {
		return false
	}
	m := gitHubYAMLError.FindStringSubmatch(d.github.Text)
	return m != nil && d.markview.Text == "Error in user YAML: "+m[1]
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

// isFrontMatter は、Front Matter の値の書き方の違いかを返す。
//
// **表そのものの有無は受け入れない**（4.160.0。BUG-092）——GitHub view は、別名を使った YAML と TOML を GitHub と同じに
// 出す。MarkView の側にだけ表があれば、確かめるもの（frontMatterOnly は今も対応付けが付ける）。
func isFrontMatter(d difference) bool {
	switch d.kind {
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
