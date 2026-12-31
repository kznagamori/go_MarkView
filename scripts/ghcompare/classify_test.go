// GitHub との違いの振り分けに対するテスト（UT-831 の classify）。
//
// 根拠: BR-055 / MD-002 / MD-003 / DSP-024。対象範囲の扱いは UT-002（ブラウザの起動と GitHub への通信は対象外）。
//
// **合否を出さない道具だが、振り分けを誤ると本当の違いが「受け入れた違い」に紛れ、人が読んでも気づけない。**
// そのため、受け入れてはいけない違い（ケース 1・2・4 と、3〜8 の条件をわずかに外れたもの）を先に置く（UT-013）。
// 行の名前は、道具の一覧を使わずにリテラルで書く（UT-031）。
package main

import (
	"reflect"
	"slices"
	"testing"
)

// styled は、両側にある要素 e の、スタイルの値 1 つの違いを作る。
func styled(e element, prop, github, markview string) difference {
	gh, mv := e, e
	gh.Style = map[string]string{prop: github}
	mv.Style = map[string]string{prop: markview}
	return difference{pairing: pairing{kind: styleDiffers, github: &gh, markview: &mv}, prop: prop}
}

// between は、両側の要素の違い（要素・文字・大きさ）を作る。
func between(kind diffKind, github, markview element) difference {
	return difference{pairing: pairing{kind: kind, github: &github, markview: &markview}}
}

// gitHubOnly / markViewOnly は、片方にだけある要素の違いを作る。
func gitHubOnly(e element) difference {
	return difference{pairing: pairing{kind: onlyGitHub, github: &e}}
}

func markViewOnly(e element) difference {
	return difference{pairing: pairing{kind: onlyMarkView, markview: &e}}
}

// frontMatterOnly は、GitHub の側に Front Matter の表が 1 つも無いときの、MarkView の側の要素の違いを作る。
func frontMatterOnly(e element) difference {
	d := markViewOnly(e)
	d.frontMatterOnly = true
	return d
}

// 入れ物ごとの要素
var (
	codeWord = element{Tag: "#word", Text: "func", In: []string{"code-block"}}
	codeBox  = element{Tag: "pre", Text: "func main()", In: []string{"code-block"}}
	umlWord  = element{Tag: "#word", Text: "participant", In: []string{"code-block", "plantuml"}}
	umlBox   = element{Tag: "pre", Text: "@startuml", In: []string{"code-block", "plantuml"}}
	plainTD  = element{Tag: "td", Text: "左", In: []string{"table"}}
	nowrapTD = element{Tag: "td", Text: "左", In: []string{"table"}, Attrs: map[string]string{"nowrap": ""}}
	paddedTD = element{Tag: "td", Text: "左", In: []string{"table"}, Attrs: map[string]string{"cellpadding": "10"}}
	fmTD     = element{Tag: "td", Text: "下書き", In: []string{"front-matter"}}
	frame    = element{Tag: "span", Text: "図 1", Part: "broken-image"}
	deadImg  = element{Tag: "img", Text: "図 1", Part: "broken-image"}
	liveImg  = element{Tag: "img", Text: "図 1"}
	failure  = element{Tag: "div", Text: "Unable to render rich display", Part: "diagram-error"}
)

// withText は、文字だけを変えた写しを返す。
func withText(e element, text string) element {
	e.Text = text
	return e
}

// mdWord は、Markdown のコードブロックの中の単語（4.222.0）。
func mdWord(text string) element {
	return element{Tag: "#word", Text: text, In: []string{"code-block", "markdown-code"}}
}

// weight は、同じ要素の太さの違い。
func weight(e element, github, markview string) difference {
	return styled(e, "font-weight", github, markview)
}

// ruleIn は、その入れ物の中の、太さを持つ水平線の単語。
func ruleIn(weight string, in ...string) *element {
	return &element{Tag: "#word", Text: "***", In: in, Style: map[string]string{"font-weight": weight}}
}

// headingWeight は、Markdown のコードブロックの中の見出しの太さの違い。markview に入れ物の印を足す（4.307.0）。
func headingWeight(prop, github, markview string, githubIn, markviewIn []string) difference {
	word := func(value string, in []string) *element {
		return &element{Tag: "#word", Text: "見出し", In: append([]string{"code-block"}, in...), Style: map[string]string{prop: value}}
	}
	return difference{pairing: pairing{kind: styleDiffers, github: word(github, githubIn), markview: word(markview, markviewIn)}, prop: prop}
}

// withSrc は、生 HTML の src を持つ写しを返す。
func withSrc(e element, src string) element {
	e.Attrs = map[string]string{"src": src}
	return e
}

// TestClassify_Check は、受け入れてはいけない違いが「確かめるもの」になることを検証する
// （UT-831 の classify のケース 1・2・4・6・7・12・13）。
func TestClassify_Check(t *testing.T) {
	p := element{Tag: "p", Text: "本文"}
	rule := element{Tag: "#footnote-rule", Text: "線の上"}
	emoji := element{Tag: "#emoji", Text: "⚠️"}
	md, uncolored := []string{"markdown-code"}, []string{"markdown-code", "uncolored-code"}

	tests := []struct {
		name string
		d    difference
	}{
		{"ケース 1: 段落の行の高さ", styled(p, "line-height", "24px", "25.6px")},
		{"ケース 1: 見出しのアンカー", styled(element{Tag: "h2"}, "anchor", "user-content-第1章概要", "user-content-第1章-概要")},
		{"ケース 1: 段落の大きさ", between(sizeDiffers, p, p)},
		{"ケース 2: 見出しの下線の色", styled(element{Tag: "h2", Text: "概要"}, "border-bottom-color", "rgba(209, 217, 224, 0.7)", "rgb(223, 228, 233)")},
		{"ケース 2: 表の見出しのセルの地の色", styled(element{Tag: "th", Text: "項目", In: []string{"table"}}, "background-color", "rgba(0, 0, 0, 0)", "rgb(246, 248, 250)")},

		// **「コードの中だから」で広く受け入れない。** 拾い漏らし（BUG-069）が二度と出てこなくなる
		{"ケース 4: コードの単語の太さ", styled(codeWord, "font-weight", "400", "700")},
		{"ケース 4: コードの単語の大きさ（BUG-167）", styled(codeWord, "font-size", "13.6px", "11.56px")},
		{"ケース 4: コードの単語の地の色", styled(codeWord, "background-color", "rgba(0, 0, 0, 0)", "rgb(255, 235, 233)")},
		{"ケース 4: コードブロックの地の色", styled(codeBox, "background-color", "rgb(246, 248, 250)", "rgba(0, 0, 0, 0)")},
		{"ケース 4: コードブロックのタブの幅（BUG-069 の 4）", styled(codeBox, "tab-size", "4", "8")},
		{"ケース 4: コードブロックそのものの文字の色（BUG-069 の 6）", styled(codeBox, "color", "rgb(31, 35, 40)", "rgb(89, 99, 110)")},
		{"ケース 4: PlantUML のブロックの地の色", styled(umlBox, "background-color", "rgb(246, 248, 250)", "rgba(0, 0, 0, 0)")},
		{"ケース 4: PlantUML の原文の単語の太さ", styled(umlWord, "font-weight", "400", "700")},
		{"ケース 4: PlantUML のブロックそのものの文字の色", styled(umlBox, "color", "rgb(31, 35, 40)", "rgb(89, 99, 110)")},
		// 4.222.0。受け入れたのは、Markdown のコードの水平線の太さだけ。条件を 1 つずつ外す
		{"ケース 4: Markdown のコードの見出しの行の太さ（画面を GitHub に合わせた）", weight(mdWord("見出し"), "700", "400")},
		{"ケース 4: Markdown のコードの見出しの行の #", weight(mdWord("##"), "700", "400")},
		{"ケース 4: ほかの言語の --- の太さ", weight(withText(codeWord, "---"), "700", "400")},
		{"ケース 4: Markdown のコードの、2 つだけの記号の太さ", weight(mdWord("**"), "700", "400")},
		{"ケース 4: Markdown のコードの、違う記号の混ざった並びの太さ", weight(mdWord("*-*"), "700", "400")},
		{"ケース 4: Markdown のコードの、水平線で始まる単語の太さ", weight(mdWord("---|"), "700", "400")},
		{"ケース 4: Markdown のコードの水平線で、太字なのが MarkView の側", weight(mdWord("***"), "400", "700")},
		{"ケース 4: Markdown のコードの、水平線で終わる単語の太さ", weight(mdWord("|---"), "700", "400")},
		{"ケース 4: Markdown のコードの水平線の、700 でない太さ", weight(mdWord("***"), "600", "400")},
		{"ケース 4: Markdown のコードの水平線で、MarkView の太さが 400 でない", weight(mdWord("***"), "700", "600")},
		{"ケース 4: Markdown のコードの、太さも違う水平線の字の傾き", difference{pairing: pairing{kind: styleDiffers, github: ruleIn("700", "code-block", "markdown-code"), markview: ruleIn("400", "code-block", "markdown-code")}, prop: "font-style"}},
		{"ケース 4: MarkView の側だけが Markdown のコード", difference{pairing: pairing{kind: styleDiffers, github: ruleIn("700", "code-block"), markview: ruleIn("400", "code-block", "markdown-code")}, prop: "font-weight"}},
		{"ケース 4: GitHub の側だけが Markdown のコード", difference{pairing: pairing{kind: styleDiffers, github: ruleIn("700", "code-block", "markdown-code"), markview: ruleIn("400", "code-block")}, prop: "font-weight"}},
		{"ケース 4: Markdown のコードブロックそのものの太さ", weight(element{Tag: "pre", Text: "---", In: []string{"code-block", "markdown-code"}}, "700", "400")},
		// 4.307.0。1 行が長くて色を付けなかったブロックで受け入れるのは、Markdown の見出しの太さだけ。条件を 1 つずつ外す
		{"ケース 4: 色を付けた Markdown のコードの見出しの太さ", headingWeight("font-weight", "700", "400", md, md)},
		{"ケース 4: 色を付けなかった、Markdown でないコードの太さ", headingWeight("font-weight", "700", "400", nil, []string{"uncolored-code"})},
		{"ケース 4: 色を付けなかったコードで、太字なのが MarkView の側", headingWeight("font-weight", "400", "700", md, uncolored)},
		{"ケース 4: 色を付けなかったコードの、700 でない太さ", headingWeight("font-weight", "600", "400", md, uncolored)},
		{"ケース 4: 色を付けなかったコードの、字の大きさ", headingWeight("font-size", "13.6px", "11.56px", md, uncolored)},
		{"ケース 4: 色を付けなかったコードブロックそのものの太さ", difference{pairing: pairing{kind: styleDiffers,
			github:   &element{Tag: "pre", In: []string{"code-block", "markdown-code"}, Style: map[string]string{"font-weight": "700"}},
			markview: &element{Tag: "pre", In: []string{"code-block", "markdown-code", "uncolored-code"}, Style: map[string]string{"font-weight": "400"}}}, prop: "font-weight"}},
		{"コードの外の文字の色", styled(element{Tag: "code", Text: "fmt.Println"}, "color", "rgb(31, 35, 40)", "rgb(89, 99, 110)")},
		{"コードの単語が違う", between(textDiffers, codeWord, withText(codeWord, "main"))},

		{"ケース 6: nowrap を書いたセルの余白", styled(nowrapTD, "padding-left", "13px", "6px")},
		{"ケース 6: nowrap を書いたセルの太さ", styled(nowrapTD, "font-weight", "600", "400")},
		{"ケース 6: 属性を書いていないセルの折り返し", styled(plainTD, "white-space", "nowrap", "normal")},
		{"ケース 6: 折り返しを止めているのが MarkView の側", styled(nowrapTD, "white-space", "normal", "nowrap")},
		{"ケース 6: cellpadding を書いたが、GitHub の余白はその値でない", styled(paddedTD, "padding-left", "13px", "6px")},
		{"ケース 6: 表の外の nowrap", styled(element{Tag: "td", Attrs: map[string]string{"nowrap": ""}}, "white-space", "nowrap", "normal")},

		{"ケース 7: GitHub の側にだけある段落", gitHubOnly(p)},
		{"ケース 7: MarkView の側にだけある段落", markViewOnly(p)},
		{"ケース 7: GitHub の側にだけある読めない画像", gitHubOnly(deadImg)},
		{"ケース 7: GitHub の側にだけある、$ を含まない斜体", gitHubOnly(element{Tag: "em", Text: "普通の斜体"})},
		{"ケース 7: GitHub の側にだけある、$ を含む段落", gitHubOnly(element{Tag: "p", Text: "関数$f$は"})},
		{"ケース 7: 同じ位置の、違う要素", between(tagDiffers, p, element{Tag: "div", Text: "本文"})},

		// 4.187.0。受け入れる行を足さない（どちらも、MarkView が GitHub に合わせるもの。BUG-115・BUG-116）
		{"ケース 12: 脚注の区切り線の上の間隔", between(sizeDiffers, rule, rule)},
		{"ケース 12: 脚注の区切り線の色", styled(rule, "border-top-color", "rgb(209, 217, 224)", "rgb(31, 35, 40)")},
		{"ケース 13: 大きく出す絵文字の大きさ", styled(emoji, "font-size", "20px", "16px")},
		{"ケース 13: GitHub の側だけが大きく出す絵文字", gitHubOnly(emoji)},
		{"ケース 13: MarkView の側だけが大きく出す絵文字", markViewOnly(emoji)},
		{"ケース 13: 表のセルの中の、GitHub の側だけが大きく出す絵文字", gitHubOnly(element{Tag: "#emoji", Text: "⚠️", In: []string{"table"}})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.d); got != "" {
				t.Errorf("classify() = %q, want 確かめるもの（空）", got)
			}
		})
	}
}

// TestClassify_NearMiss は、ケース 8 の条件をわずかに外れた違いが「確かめるもの」になることを検証する
// （UT-831 の classify のケース 8 と 4 の考え方。受け入れるのは、MD-003 の行に当たるものだけ）。
func TestClassify_NearMiss(t *testing.T) {
	tests := []struct {
		name string
		d    difference
	}{
		{"GitHub では読めている画像を、MarkView だけが読めていない（BUG-033 の形）", between(tagDiffers, liveImg, frame)},

		{"描けなかった図の表示が片方だけ（片方では描けている）", markViewOnly(failure)},
		{"描けなかった図の表示が GitHub の側だけ", gitHubOnly(failure)},

		{"両側に Front Matter の表があり、MarkView のセルが 1 つ多い", markViewOnly(fmTD)},
		{"Front Matter の値の、書き方ではない違い", between(textDiffers, fmTD, withText(fmTD, "公開"))},
		{"Front Matter の 10 進の数が違う", between(textDiffers, withText(fmTD, "158"), withText(fmTD, "157"))},
		{"Front Matter の時差の付いた日時が違う", between(textDiffers, withText(fmTD, "2021-03-21 00:00:00 +0900"), withText(fmTD, "2021-03-21T00:00:00+09:00"))},
		{"Front Matter の時差の無い日時が、GitHub でも時差なしで出て値が違う", between(textDiffers, withText(fmTD, "2018-11-10 16:00:00"), withText(fmTD, "2018-11-11 00:00:00"))},
		{"Front Matter の日付だけの値が違う", between(textDiffers, withText(fmTD, "2020-01-14 00:00:00 +0000"), withText(fmTD, "2020-01-14"))},
		{"Front Matter の外の表の、数の書き方", between(textDiffers, withText(plainTD, "31"), withText(plainTD, "0x1F"))},
		// 読めない Front Matter のエラー（4.282.0。BUG-207）。受け入れるのは、GitHub の文から位置を除くと MarkView の文になるものだけ
		{"Front Matter のエラーの原因が違う", between(textDiffers, yamlError("(<unknown>): mapping values are not allowed in this context at line 2 column 19"), yamlError("mapping keys are not allowed in this context"))},
		{"Front Matter のエラーの原因の途中まで同じ", between(textDiffers, yamlError("(<unknown>): did not find expected ',' or ']' while parsing a flow sequence at line 2 column 7"), yamlError("did not find expected"))},
		{"Front Matter のエラーの位置が、位置を出すもので違う（BUG-187）", between(textDiffers, yamlError("(<unknown>): found unknown escape character while parsing a quoted scalar at line 7 column 32"), yamlError("(<unknown>): found unknown escape character while parsing a quoted scalar at line 7 column 31"))},
		{"Front Matter のエラーが MarkView では別名", between(textDiffers, yamlError("(<unknown>): did not find expected key while parsing a block mapping at line 1 column 1"), yamlError("Alias parsing is not enabled."))},
		{"Front Matter のエラーが MarkView の理由の文", between(textDiffers, yamlError("(<unknown>): did not find expected key while parsing a block mapping at line 1 column 1"), element{Tag: "p", Text: "Cannot read the front matter as YAML (ne"})},
		{"Front Matter のエラーが GitHub だけ", gitHubOnly(yamlError("(<unknown>): could not find expected ':' while scanning a simple key at line 8 column 1"))},
		{"Front Matter のセルの余白", styled(fmTD, "padding-left", "13px", "6px")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.d); got != "" {
				t.Errorf("classify() = %q, want 確かめるもの（空）", got)
			}
		})
	}
}

// yamlError は、読めない Front Matter のエラーの行を返す。
func yamlError(text string) element { return element{Tag: "div", Text: "Error in user YAML: " + text} }

// acceptedExamples は、MD-003 の 2 つ目の表の行のうち要素の違いとして現れるものと、その行に当たる違い
// （UT-831 の classify のケース 3・5〜8）。
var acceptedExamples = []struct {
	name string
	d    difference
	row  string
}{
	{"ケース 3: コードの単語の色", styled(codeWord, "color", "rgb(207, 34, 46)", "rgb(31, 35, 40)"), "コードの色"},
	{"ケース 3: Markdown のコードの水平線（*）の太さ", weight(mdWord("***"), "700", "400"), "コードの色"},
	{"ケース 3: Markdown のコードの水平線（-）の太さ", weight(mdWord("---"), "700", "400"), "コードの色"},
	{"ケース 3: Markdown のコードの水平線（_）の太さ", weight(mdWord("_____"), "700", "400"), "コードの色"},
	{"ケース 3: 1 行が長くて色を付けなかった Markdown のコードの、見出しの太さ（4.307.0）",
		headingWeight("font-weight", "700", "400", []string{"markdown-code"}, []string{"markdown-code", "uncolored-code"}), "コードの色"},
	{"ケース 3: Markdown のコードの単語の色", styled(mdWord("見出し"), "color", "rgb(5, 80, 174)", "rgb(31, 35, 40)"), "コードの色"},
	{"ケース 5: PlantUML の原文の単語の色", styled(umlWord, "color", "rgb(207, 34, 46)", "rgb(31, 35, 40)"), "PlantUML の原文の色"},
	{"ケース 7: MarkView の側にだけある、読めない画像の枠", markViewOnly(frame), "読めない画像"},
	{"ケース 8: どちらでも読めない画像", between(tagDiffers, deadImg, frame), "読めない画像"},
	{"ケース 8: どちらでも描けなかった図の表示", between(tagDiffers, failure, element{Tag: "p", Text: "Syntax error in text", Part: "diagram-error"}), "Mermaid の図の操作のボタンと、描けなかった図の表示"},
	{"ケース 8: Front Matter の時差の無い日時", between(textDiffers, withText(fmTD, "2018-11-10 16:00:00 -0800"), withText(fmTD, "2018-11-11 00:00:00")), "Front Matter の値の書き方"},
	{"ケース 8: Front Matter の 16 進の数", between(textDiffers, withText(fmTD, "31"), withText(fmTD, "0x1F")), "Front Matter の値の書き方"},
	{"ケース 8: Front Matter の 8 進の数", between(textDiffers, withText(fmTD, "8"), withText(fmTD, "010")), "Front Matter の値の書き方"},
	{"ケース 8: Front Matter の区切りのある数", between(textDiffers, withText(fmTD, "1000"), withText(fmTD, "1,000")), "Front Matter の値の書き方"},
	{"ケース 8: 読めない Front Matter のエラーの位置", between(textDiffers, yamlError("(<unknown>): mapping values are not allowed in this context at line 2 column 19"), yamlError("mapping values are not allowed in this context")), "読めない Front Matter のエラーの位置"},
	{"ケース 8: 読めない Front Matter のエラーの位置（何を読んでいたかも付く）", between(textDiffers, yamlError("(<unknown>): could not find expected ':' while scanning a simple key at line 8 column 1"), yamlError("could not find expected ':'")), "読めない Front Matter のエラーの位置"},
	{"ケース 8: 数式の中の _ が作る斜体", gitHubOnly(element{Tag: "em", Text: "{F}$ と $\\Sigma"}), "数式の中の _ や * が作る斜体"},
	{"ケース 8: 数式の中の ~~ が作る取り消し線", gitHubOnly(element{Tag: "del", Text: "y$ と $z"}), "数式の中の _ や * が作る斜体"},
	{"ケース 8: Front Matter の 60 進の数", between(textDiffers, withText(fmTD, "90"), withText(fmTD, "1:30")), "Front Matter の値の書き方"},
}

// TestClassify_Accepted は、受け入れた違いが、当たる行の名前で返ることを検証する
// （UT-831 の classify のケース 3・5〜8）。
func TestClassify_Accepted(t *testing.T) {
	for _, tt := range acceptedExamples {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.d); got != tt.row {
				t.Errorf("classify() = %q, want %q", got, tt.row)
			}
		})
	}
}

// TestRows は、道具が持つ 2 つの一覧の名前を合わせたものが、MD-003 の 2 つ目の表の行の名前と過不足なく一致する
// ことを検証する（UT-831 の classify のケース 9）。
//
// **表に行を足したら、ここと道具の一覧を同じ変更で直す。** 見出しのアンカーは MD-003 の行ではないため、
// 一覧に入れない（pair のケース 2）。
func TestRows(t *testing.T) {
	want := []string{ // MD-003 の 2 つ目の表の「違い」の列（4.134.0。4.147.0 で 1 行足し、4.160.0 で 6 行を外して 4 行を足し、4.161.0・4.163.0・4.168.0・4.183.0・4.189.0・4.204.0・4.231.0・4.272.0・4.280.0・4.282.0・4.297.0・4.304.0・4.319.0 で足した）。強調の記号と末尾のかっこ書きを除く
		"コードの色",
		"日本語の書体",
		"読めない画像",
		"Mermaid の図の形の細部",
		"Mermaid の図の操作のボタンと、描けなかった図の表示",
		"コードブロックのコピーボタンを押した後の Copied! の吹き出し",
		"PlantUML の原文の色",
		"一部の数式",
		"Front Matter の値の書き方",
		"<video>・<details name>",
		"GitHub に上げた動画へのリンクだけの段落",
		"geojson・topojson・stl のコードブロック",
		"段落と見出しの dir=\"auto\"",
		"画像を押したとき",
		"生 HTML のブロックの中の <script/x> の形",
		"裸の URL が飲み込む範囲の中の Markdown の記号",
		"xmpp: の付いたアドレス",
		"ブロック数式だけの段落に書いた、画像と空のタグ",
		"閉じていない <!-- のある文書の、脚注の一覧",
		"閉じていない <select> の後ろの書式",
		"表の中の | だけの行",
		"```math と $ の数式が一緒にあるリスト・折りたたみ",
		"読めない Front Matter のエラーの位置",
		"数式の中の _ や * が作る斜体",
		"書き手が class に書いた、MarkView の内部の名前",
	}

	var got []string
	for _, r := range acceptedRules {
		got = append(got, r.row)
	}
	for _, o := range notCompared {
		if !slices.Contains(got, o.row) { // 図のボタンは比べず、描けなかった図の表示は受け入れる（1 つの行が両方にある）
			got = append(got, o.row)
		}
	}

	slices.Sort(want)
	slices.Sort(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("道具の一覧 = %q\nMD-003 の表  = %q", got, want)
	}
}

// TestAcceptedRules_HaveExample は、受け入れる違いのどの行にも、上の例が 1 つ以上あることを検証する
// （UT-831 の classify のケース 8）。**例の無い行は、条件が壊れても気づけない。**
func TestAcceptedRules_HaveExample(t *testing.T) {
	for _, r := range acceptedRules {
		found := false
		for _, e := range acceptedExamples {
			found = found || e.row == r.row
		}
		if !found {
			t.Errorf("%q に当たる違いの例が無い", r.row)
		}
	}
}

// TestClassify_NoLongerAccepted は、4.160.0 に MD-003 の 2 つ目の表から外した行に当たっていた違いが、「確かめるもの」になる
// ことを検証する（UT-831 の classify のケース 6・8。BUG-084・BUG-085・BUG-087・BUG-092）。GitHub view は、これらを
// GitHub と同じに出すようになった——違いが出れば退行である。www. の URL は、はじめから違いではなかった（BUG-089。4.162.0）。
func TestClassify_NoLongerAccepted(t *testing.T) {
	tests := []struct {
		name string
		d    difference
	}{
		{"ケース 6: nowrap を書いたセルの折り返し", styled(nowrapTD, "white-space", "nowrap", "normal")},
		{"ケース 8: nowrap を書いた見出しのセルの折り返し", styled(element{Tag: "th", In: []string{"table"}, Attrs: map[string]string{"nowrap": ""}}, "white-space", "nowrap", "normal")},
		{"ケース 8: cellpadding を書いた表のセルの余白", styled(paddedTD, "padding-left", "10px", "13px")},
		{"ケース 8: 本文の直下に文字として出た <script>", gitHubOnly(element{Tag: "#text", Text: "<script>alert('このスクリプトは除去されます')</script>"})},
		{"ケース 8: 段落の途中の <script>", between(textDiffers, element{Tag: "p", Text: "前 <script>a()</script> 後"}, element{Tag: "p", Text: "前 後"})},
		{"ケース 8: 文字の頭がタグの途中で切れている", between(textDiffers, element{Tag: "p", Text: "前 <STYLE type=text/css>p { col"}, element{Tag: "p", Text: "前 後の文"})},
		{"ケース 8: 消すタグだけの段落", between(textDiffers, element{Tag: "p", Text: "<iframe src=x></iframe>"}, element{Tag: "p", Text: ""})},
		{"ケース 8: GitHub が表にしない Front Matter", frontMatterOnly(element{Tag: "table", In: []string{"front-matter"}})},
		{"ケース 8: 取り消し線で囲んだ www. の URL", markViewOnly(element{Tag: "a", Text: "www.example.com", In: []string{"inline-html"}})},
		{"ケース 8: 生 HTML の、ドライブ文字で始まるパスの画像", between(tagDiffers, withSrc(liveImg, "C:/img/a.png"), frame)},
		{"ケース 8: 生 HTML の、空白を含むパスの画像（GitHub では読めている）", between(tagDiffers, withSrc(liveImg, "img/my photo.png"), frame)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.d); got != "" {
				t.Errorf("classify() = %q, want 確かめるもの（空）", got)
			}
		})
	}
}
