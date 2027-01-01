// GitHub の本文と MarkView の本文の要素の対応付けに対するテスト（UT-831 の pair）。
//
// 根拠: BR-055 / MD-002。
//
// **ケース 3 と 5 が、出力が「違いが多すぎて読めない」「違いが無い」のどちらかに崩れるのを防ぐ。**
package main

import (
	"errors"
	"reflect"
	"testing"
)

// summary は対応付けの結果を「種類 GitHub の要素 / MarkView の要素」の並びにする。対応したものは種類が空。
func summary(pairs []pairing) []string {
	name := func(e *element) string {
		if e == nil {
			return "-"
		}
		return e.Tag + " " + e.Text
	}
	var out []string
	for _, p := range pairs {
		out = append(out, string(p.kind)+": "+name(p.github)+" / "+name(p.markview))
	}
	return out
}

// els は「タグ 文字」の並びから要素の一覧を作る。
func els(list ...[2]string) []element {
	var out []element
	for _, e := range list {
		out = append(out, element{Tag: e[0], Text: e[1]})
	}
	return out
}

// TestPair は要素の対応付けを検証する（UT-831 の pair のケース 1・3・4・6）。
func TestPair(t *testing.T) {
	tests := []struct {
		name             string
		github, markview []element
		want             []string
	}{
		{
			name:     "ケース 3: 途中に GitHub の側にだけある要素が 1 つ（後ろの対応がずれない）",
			github:   els([2]string{"h1", "題"}, [2]string{"p", "余り"}, [2]string{"p", "あ"}, [2]string{"p", "い"}, [2]string{"p", "う"}),
			markview: els([2]string{"h1", "題"}, [2]string{"p", "あ"}, [2]string{"p", "い"}, [2]string{"p", "う"}),
			want:     []string{": h1 題 / h1 題", "only-github: p 余り / -", ": p あ / p あ", ": p い / p い", ": p う / p う"},
		},
		{
			name:     "ケース 3: 途中に MarkView の側にだけある要素が 1 つ（後ろの対応がずれない）",
			github:   els([2]string{"h1", "題"}, [2]string{"p", "あ"}, [2]string{"p", "い"}, [2]string{"p", "う"}),
			markview: els([2]string{"h1", "題"}, [2]string{"p", "あ"}, [2]string{"p", "余り"}, [2]string{"p", "い"}, [2]string{"p", "う"}),
			want:     []string{": h1 題 / h1 題", ": p あ / p あ", "only-markview: - / p 余り", ": p い / p い", ": p う / p う"},
		},
		{
			name:     "ケース 3: 先頭と末尾に片方だけの要素がある",
			github:   els([2]string{"p", "前"}, [2]string{"p", "あ"}),
			markview: els([2]string{"p", "あ"}, [2]string{"p", "後"}),
			want:     []string{"only-github: p 前 / -", ": p あ / p あ", "only-markview: - / p 後"},
		},
		{
			name:     "ケース 3: 末尾に GitHub の側にだけある要素がある",
			github:   els([2]string{"p", "あ"}, [2]string{"p", "後"}),
			markview: els([2]string{"p", "あ"}),
			want:     []string{": p あ / p あ", "only-github: p 後 / -"},
		},
		{
			name:     "ケース 4: 同じ位置で要素が違う",
			github:   els([2]string{"h1", "題"}, [2]string{"p", "本文"}, [2]string{"p", "次"}),
			markview: els([2]string{"h1", "題"}, [2]string{"div", "本文"}, [2]string{"p", "次"}),
			want:     []string{": h1 題 / h1 題", "tag: p 本文 / div 本文", ": p 次 / p 次"},
		},
		{
			name:     "ケース 4: 同じ位置で文字が違う",
			github:   els([2]string{"p", "前 <script>a()</script> 後"}, [2]string{"p", "次"}),
			markview: els([2]string{"p", "前 後"}, [2]string{"p", "次"}),
			want:     []string{"text: p 前 <script>a()</script> 後 / p 前 後", ": p 次 / p 次"},
		},
		{
			name:     "ケース 4: 要素も文字も違えば、片方だけのもの 2 件にする",
			github:   els([2]string{"h1", "題"}, [2]string{"p", "本文"}),
			markview: els([2]string{"h1", "題"}, [2]string{"hr", ""}),
			want:     []string{": h1 題 / h1 題", "only-github: p 本文 / -", "only-markview: - / hr "},
		},
		{
			name:     "ケース 6: 大きく出す絵文字は、包む段落とは別の 1 件。片方だけが大きく出しても、段落は対応する",
			github:   els([2]string{"p", "注意 ⚠️"}, [2]string{"#emoji", "⚠️"}, [2]string{"#footnote-rule", "線の上"}, [2]string{"#footnote-rule", "線の下"}),
			markview: els([2]string{"p", "注意 ⚠️"}, [2]string{"#footnote-rule", "線の上"}, [2]string{"#footnote-rule", "線の下"}),
			want: []string{": p 注意 ⚠️ / p 注意 ⚠️", "only-github: #emoji ⚠️ / -", ": #footnote-rule 線の上 / #footnote-rule 線の上",
				": #footnote-rule 線の下 / #footnote-rule 線の下"},
		},
		{
			name:     "ケース 1: 同じ並び",
			github:   els([2]string{"h1", "題"}, [2]string{"p", "本文"}, [2]string{"hr", ""}, [2]string{"p", "本文"}),
			markview: els([2]string{"h1", "題"}, [2]string{"p", "本文"}, [2]string{"hr", ""}, [2]string{"p", "本文"}),
			want:     []string{": h1 題 / h1 題", ": p 本文 / p 本文", ": hr  / hr ", ": p 本文 / p 本文"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pair(tt.github, tt.markview)
			if err != nil {
				t.Fatalf("pair() error = %v", err)
			}
			if !reflect.DeepEqual(summary(got), tt.want) {
				t.Errorf("pair() = %q\nwant %q", summary(got), tt.want)
			}
		})
	}
}

// TestPair_Parts は、決めた部品と、図と数式の中身を除いてから対応させることを検証する
// （UT-831 の pair のケース 2 と、classify のケース 9 の「比べないもの」）。
func TestPair_Parts(t *testing.T) {
	github := []element{
		{Tag: "a", Text: "", Part: "heading-anchor"},
		{Tag: "h1", Text: "題"},
		{Tag: "pre", Text: "func main()", In: []string{"code-block"}},
		{Tag: "button", Text: "Copy", In: []string{"code-block"}, Part: "copy-button"},
		{Tag: "p", Text: "式は"},
		{Tag: "mjx-container", Text: "E=mc2", In: []string{"math"}},
		{Tag: "p", Text: "次"},
		{Tag: "h2", Text: "Footnotes", Part: "footnote-label"}, // 読み上げのためだけの見出し（4.135.0）
	}
	markview := []element{
		{Tag: "h1", Text: "題"},
		{Tag: "pre", Text: "func main()", In: []string{"code-block"}},
		{Tag: "button", Text: "Expand", Part: "diagram-button"},
		{Tag: "foreignobject", Text: "開く", In: []string{"diagram"}},
		{Tag: "p", Text: "式は"},
		{Tag: "p", Text: "次"},
	}

	got, err := pair(github, markview)
	if err != nil {
		t.Fatalf("pair() error = %v", err)
	}
	want := []string{": h1 題 / h1 題", ": pre func main() / pre func main()", ": p 式は / p 式は", ": p 次 / p 次"}
	if !reflect.DeepEqual(summary(got), want) {
		t.Errorf("pair() = %q\nwant %q", summary(got), want)
	}
}

// TestPair_SameParts は、読めない画像と描けなかった図の表示が、要素も文字も違っても対応することを検証する
// （UT-831 の classify のケース 8。対応しなければ、片方だけのもの 2 件として「確かめるもの」に出る）。
func TestPair_SameParts(t *testing.T) {
	github := []element{
		{Tag: "p", Text: "図"},
		{Tag: "section", Text: "Unable to render rich display", Part: "diagram-error"},
		{Tag: "img", Text: "図 1", Part: "broken-image"},
	}
	markview := []element{
		{Tag: "p", Text: "図"},
		{Tag: "div", Text: "Syntax error in text", Part: "diagram-error"},
		{Tag: "span", Text: "図 1", Part: "broken-image"},
	}

	got, err := pair(github, markview)
	if err != nil {
		t.Fatalf("pair() error = %v", err)
	}
	want := []string{": p 図 / p 図", "tag: section Unable to render rich display / div Syntax error in text", "tag: img 図 1 / span 図 1"}
	if !reflect.DeepEqual(summary(got), want) {
		t.Errorf("pair() = %q\nwant %q", summary(got), want)
	}
}

// TestPair_FrontMatterOnly は、Front Matter の表が GitHub の側に 1 つも無いことを、表が両側にある文書と
// 見分けることを検証する（UT-831 の classify のケース 8 の `Front Matter の表にするもの・値の書き方`）。
func TestPair_FrontMatterOnly(t *testing.T) {
	cell := func(text string) element { return element{Tag: "td", Text: text, In: []string{"front-matter"}} }
	body := element{Tag: "p", Text: "本文"}
	extra := element{Tag: "p", Text: "余り"}

	tests := []struct {
		name             string
		github, markview []element
		want             []bool // pair の結果ごとの frontMatterOnly
	}{
		{"GitHub の側に表が無い", []element{body}, []element{cell("題"), cell("日付"), body}, []bool{true, true, false}},
		{"両側に表があり、MarkView のセルが 1 つ多い", []element{cell("題"), body}, []element{cell("題"), cell("日付"), body}, []bool{false, false, false}},
		{"表の外の余りには付けない", []element{body}, []element{body, extra}, []bool{false, false}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pairs, err := pair(tt.github, tt.markview)
			if err != nil {
				t.Fatalf("pair() error = %v", err)
			}
			var got []bool
			for _, p := range pairs {
				got = append(got, p.frontMatterOnly)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("frontMatterOnly = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestPair_NoElements は、どちらかの要素が 0 個なら失敗することを検証する（UT-831 の pair のケース 5）。
// **違い 0 件として終わらない**——ページを開けなかったか、本文を見つけられていない。
func TestPair_NoElements(t *testing.T) {
	some := els([2]string{"p", "本文"})
	onlyParts := []element{{Tag: "a", Part: "heading-anchor"}, {Tag: "button", Part: "copy-button"}}

	tests := []struct {
		name             string
		github, markview []element
	}{
		{"GitHub の側が 0 個", nil, some},
		{"MarkView の側が 0 個", some, nil},
		{"どちらも 0 個", nil, nil},
		{"GitHub の側に、除く部品しか無い", onlyParts, some},
		{"MarkView の側に、除く部品しか無い", some, onlyParts},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pair(tt.github, tt.markview)
			if !errors.Is(err, errNoElements) {
				t.Errorf("pair() = %q, %v, want errNoElements", summary(got), err)
			}
		})
	}
}
