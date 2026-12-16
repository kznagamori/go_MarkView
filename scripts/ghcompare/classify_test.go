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

// withSrc は、生 HTML の src を持つ写しを返す。
func withSrc(e element, src string) element {
	e.Attrs = map[string]string{"src": src}
	return e
}

// TestClassify_Check は、受け入れてはいけない違いが「確かめるもの」になることを検証する
// （UT-831 の classify のケース 1・2・4・6・7）。
func TestClassify_Check(t *testing.T) {
	p := element{Tag: "p", Text: "本文"}

	tests := []struct {
		name string
		d    difference
	}{
		{"ケース 1: 段落の行の高さ", styled(p, "line-height", "24px", "25.6px")},
		{"ケース 1: 段落の大きさ", between(sizeDiffers, p, p)},
		{"ケース 2: 見出しの下線の色", styled(element{Tag: "h2", Text: "概要"}, "border-bottom-color", "rgba(209, 217, 224, 0.7)", "rgb(223, 228, 233)")},
		{"ケース 2: 表の見出しのセルの地の色", styled(element{Tag: "th", Text: "項目", In: []string{"table"}}, "background-color", "rgba(0, 0, 0, 0)", "rgb(246, 248, 250)")},

		// **「コードの中だから」で広く受け入れない。** 拾い漏らし（BUG-069）が二度と出てこなくなる
		{"ケース 4: コードの単語の太さ", styled(codeWord, "font-weight", "400", "700")},
		{"ケース 4: コードの単語の地の色", styled(codeWord, "background-color", "rgba(0, 0, 0, 0)", "rgb(255, 235, 233)")},
		{"ケース 4: コードブロックの地の色", styled(codeBox, "background-color", "rgb(246, 248, 250)", "rgba(0, 0, 0, 0)")},
		{"ケース 4: コードブロックのタブの幅（BUG-069 の 4）", styled(codeBox, "tab-size", "4", "8")},
		{"ケース 4: コードブロックそのものの文字の色（BUG-069 の 6）", styled(codeBox, "color", "rgb(31, 35, 40)", "rgb(89, 99, 110)")},
		{"ケース 4: PlantUML のブロックの地の色", styled(umlBox, "background-color", "rgb(246, 248, 250)", "rgba(0, 0, 0, 0)")},
		{"ケース 4: PlantUML の原文の単語の太さ", styled(umlWord, "font-weight", "400", "700")},
		{"ケース 4: PlantUML のブロックそのものの文字の色", styled(umlBox, "color", "rgb(31, 35, 40)", "rgb(89, 99, 110)")},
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
		{"ケース 7: 同じ位置の、違う要素", between(tagDiffers, p, element{Tag: "div", Text: "本文"})},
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
	link := element{Tag: "a", Text: "www.example.com", In: []string{"inline-html"}}

	tests := []struct {
		name string
		d    difference
	}{
		{"GitHub では読めている画像を、MarkView だけが読めていない（BUG-033 の形）", between(tagDiffers, liveImg, frame)},
		{"GitHub では読めている画像で、パスに制限は無い", between(tagDiffers, withSrc(liveImg, "img/a.png"), frame)},
		{"表示しないはずのパスの画像の、枠ではない違い", styled(withSrc(liveImg, "C:/img/a.png"), "border-top-width", "0px", "1px")},

		{"GitHub の側にだけある文字が、消すタグで始まらない", gitHubOnly(element{Tag: "#text", Text: "説明 <script>alert(1)</script>"})},
		{"GitHub の側にだけある文字が、似た名前のタグ", gitHubOnly(element{Tag: "#text", Text: "<scripts>"})},
		{"消すタグを除いても、残りの文字が違う", between(textDiffers, element{Tag: "p", Text: "前 <script>a()</script> 後"}, element{Tag: "p", Text: "前 中"})},
		{"MarkView の側にもタグの文字がある", between(textDiffers, element{Tag: "p", Text: "前 <script>a()</script>"}, element{Tag: "p", Text: "前 <script>b()</script>"})},
		{"消すタグだけの段落に、MarkView では別の文字がある", between(textDiffers, element{Tag: "p", Text: "<iframe src=x></iframe>"}, element{Tag: "p", Text: "別の文"})},
		{"コードの中の <script> が MarkView で消えた", between(textDiffers, element{Tag: "code", Text: "<script>"}, element{Tag: "code", Text: ""})},
		{"消さないタグの文字", between(textDiffers, element{Tag: "p", Text: "前 <xmp>a</xmp> 後"}, element{Tag: "p", Text: "前 後"})},

		{"描けなかった図の表示が片方だけ（片方では描けている）", markViewOnly(failure)},
		{"描けなかった図の表示が GitHub の側だけ", gitHubOnly(failure)},

		{"両側に Front Matter の表があり、MarkView のセルが 1 つ多い", markViewOnly(fmTD)},
		{"Front Matter の値の、書き方ではない違い", between(textDiffers, fmTD, withText(fmTD, "公開"))},
		{"Front Matter の 10 進の数が違う", between(textDiffers, withText(fmTD, "158"), withText(fmTD, "157"))},
		{"Front Matter の時差の付いた日時が違う", between(textDiffers, withText(fmTD, "2021-03-21 00:00:00 +0900"), withText(fmTD, "2021-03-21T00:00:00+09:00"))},
		{"Front Matter の時差の無い日時が、GitHub でも時差なしで出て値が違う", between(textDiffers, withText(fmTD, "2018-11-10 16:00:00"), withText(fmTD, "2018-11-11 00:00:00"))},
		{"Front Matter の日付だけの値が違う", between(textDiffers, withText(fmTD, "2020-01-14 00:00:00 +0000"), withText(fmTD, "2020-01-14"))},
		{"Front Matter の外の表の、数の書き方", between(textDiffers, withText(plainTD, "31"), withText(plainTD, "0x1F"))},
		{"Front Matter のセルの余白", styled(fmTD, "padding-left", "13px", "6px")},

		{"タグで囲まない www. のリンク（GitHub でもリンクになる）", markViewOnly(element{Tag: "a", Text: "www.example.com"})},
		{"www. で始まらないリンク", markViewOnly(withText(link, "example.com"))},
		{"www. のリンクが GitHub の側にだけある", gitHubOnly(link)},
		{"囲んだ www. の、リンクではない要素", markViewOnly(element{Tag: "em", Text: "www.example.com", In: []string{"inline-html"}})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.d); got != "" {
				t.Errorf("classify() = %q, want 確かめるもの（空）", got)
			}
		})
	}
}

// acceptedExamples は、MD-003 の 2 つ目の表の行のうち要素の違いとして現れるものと、その行に当たる違い
// （UT-831 の classify のケース 3・5〜8）。
var acceptedExamples = []struct {
	name string
	d    difference
	row  string
}{
	{"ケース 3: コードの単語の色", styled(codeWord, "color", "rgb(207, 34, 46)", "rgb(31, 35, 40)"), "コードの色"},
	{"ケース 5: PlantUML の原文の単語の色", styled(umlWord, "color", "rgb(207, 34, 46)", "rgb(31, 35, 40)"), "PlantUML の原文の色"},
	{"ケース 6: nowrap を書いたセルの折り返し", styled(nowrapTD, "white-space", "nowrap", "normal"), "生 HTML の表の属性の一部"},
	{"ケース 8: nowrap を書いた見出しのセルの折り返し", styled(element{Tag: "th", In: []string{"table"}, Attrs: map[string]string{"nowrap": ""}}, "white-space", "nowrap", "normal"), "生 HTML の表の属性の一部"},
	{"ケース 8: cellpadding を書いた表のセルの余白", styled(paddedTD, "padding-left", "10px", "13px"), "生 HTML の表の属性の一部"},
	{"ケース 7: MarkView の側にだけある、読めない画像の枠", markViewOnly(frame), "読めない画像"},
	{"ケース 8: どちらでも読めない画像", between(tagDiffers, deadImg, frame), "読めない画像"},
	{"ケース 8: 本文の直下に文字として出た <script>", gitHubOnly(element{Tag: "#text", Text: "<script>alert('このスクリプトは除去されます')</script>"}), "サニタイズで中身ごと消すタグの文字"},
	{"ケース 8: 段落の途中の <script>", between(textDiffers, element{Tag: "p", Text: "前 <script>a()</script> 後"}, element{Tag: "p", Text: "前 後"}), "サニタイズで中身ごと消すタグの文字"},
	{"ケース 8: 文字の頭がタグの途中で切れている", between(textDiffers, element{Tag: "p", Text: "前 <STYLE type=text/css>p { col"}, element{Tag: "p", Text: "前 後の文"}), "サニタイズで中身ごと消すタグの文字"},
	{"ケース 8: 消すタグだけの段落", between(textDiffers, element{Tag: "p", Text: "<iframe src=x></iframe>"}, element{Tag: "p", Text: ""}), "サニタイズで中身ごと消すタグの文字"},
	{"ケース 8: どちらでも描けなかった図の表示", between(tagDiffers, failure, element{Tag: "p", Text: "Syntax error in text", Part: "diagram-error"}), "Mermaid の図の操作のボタンと、描けなかった図の表示"},
	{"ケース 8: GitHub が表にしない Front Matter", frontMatterOnly(element{Tag: "table", In: []string{"front-matter"}}), "Front Matter の表にするもの・値の書き方"},
	{"ケース 8: Front Matter の時差の無い日時", between(textDiffers, withText(fmTD, "2018-11-10 16:00:00 -0800"), withText(fmTD, "2018-11-11 00:00:00")), "Front Matter の表にするもの・値の書き方"},
	{"ケース 8: Front Matter の 16 進の数", between(textDiffers, withText(fmTD, "31"), withText(fmTD, "0x1F")), "Front Matter の表にするもの・値の書き方"},
	{"ケース 8: Front Matter の 8 進の数", between(textDiffers, withText(fmTD, "8"), withText(fmTD, "010")), "Front Matter の表にするもの・値の書き方"},
	{"ケース 8: Front Matter の区切りのある数", between(textDiffers, withText(fmTD, "1000"), withText(fmTD, "1,000")), "Front Matter の表にするもの・値の書き方"},
	{"ケース 8: Front Matter の 60 進の数", between(textDiffers, withText(fmTD, "90"), withText(fmTD, "1:30")), "Front Matter の表にするもの・値の書き方"},
	{"ケース 8: 取り消し線で囲んだ www. の URL", markViewOnly(element{Tag: "a", Text: "www.example.com", In: []string{"inline-html"}}), "www. で始まる裸の URL をタグで囲んだもの"},
	{"ケース 8: 生 HTML の、ドライブ文字で始まるパスの画像", between(tagDiffers, withSrc(liveImg, "C:/img/a.png"), frame), "生 HTML の画像のうち、ドライブ文字で始まるパスと空白を含むパスのもの"},
	{"ケース 8: 生 HTML の、空白を含むパスの画像", between(tagDiffers, withSrc(deadImg, "img/my photo.png"), frame), "生 HTML の画像のうち、ドライブ文字で始まるパスと空白を含むパスのもの"},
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
	want := []string{ // MD-003 の 2 つ目の表の「違い」の列（4.134.0。4.147.0 で 1 行足した）。強調の記号と末尾のかっこ書きを除く
		"コードの色",
		"日本語の書体",
		"サニタイズで中身ごと消すタグの文字",
		"読めない画像",
		"Mermaid の図の操作のボタンと、描けなかった図の表示",
		"コードブロックの右上のコピーボタンの見た目",
		"PlantUML の原文の色",
		"一部の数式",
		"Front Matter の表にするもの・値の書き方",
		"www. で始まる裸の URL をタグで囲んだもの",
		"生 HTML の表の属性の一部",
		"Mermaid のラベルに書いた HTML の扱い",
		"Mermaid のシーケンス図の行の間隔",
		"生 HTML の画像のうち、ドライブ文字で始まるパスと空白を含むパスのもの",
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
