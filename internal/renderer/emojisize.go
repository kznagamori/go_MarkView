package renderer

// emojisize.go は、GitHub が大きく出す 26 種の絵文字を <span class="emoji-lg"> で包む
// （IMP-145。MD-051, DSP-121。4.186.0。BUG-115）。

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// emojiSelector は異体字セレクタ U+FE0F。**字のすぐ後ろに付いているときだけ、絵文字として大きく出す**（MD-051）。
const emojiSelector = "\ufe0f"

// largeEmojiChars は、GitHub が <g-emoji> で包む字（MD-051 の 26 種）。U+FE0F の有無は画面では見分けられないため、
// 符号位置で書く。
const largeEmojiChars = "\u26a0\u2708\u25b6\u25c0\u23cf\u2194\u2195\u2196\u2197\u2198\u2199\u2934\u2935" +
	"\u203c\u2049\u2660\u2665\u2666\u2663\u263a\u2639\u24c2\U0001f170\U0001f171\U0001f17e\U0001f17f"

// largeEmoji は、26 種の字と U+FE0F の組を、包んだ形へ替える。
var largeEmoji = newLargeEmoji()

func newLargeEmoji() *strings.Replacer {
	var pairs []string
	for _, c := range largeEmojiChars {
		emoji := string(c) + emojiSelector
		pairs = append(pairs, emoji, `<span class="emoji-lg">`+emoji+`</span>`)
	}
	return strings.NewReplacer(pairs...)
}

// plainEmojiAttr は、骨組みの要素に「中を包まない」ことを控える属性、emojiTextAttr は、文字の番号を控える属性の名前（骨組みは
// 出力に出ない）。
const (
	plainEmojiAttr = "plain"
	emojiTextAttr  = "n"
)

// wrapLargeEmoji は、サニタイズとその後の走査がすべて済んだ src の文字の中の、MD-051 の 26 種の字と U+FE0F の組を包む。
// ほかは元のバイト列のまま返す。U+FE0F が無ければ何もしない（NFR-011）。
//
// **Render の最後に 1 度だけ当てる。** 足したクラスはサニタイズの許可リストに無く、書き手は書けない（NFR-030）。
// IMP-116 の走査には混ぜない（走査をするかは描く前に決まる。walksAround。BUG-097）。
//
// **コードの中かは、ブラウザと同じ決まりで木を組んで確かめる**（wrapRootImages と同じ形の骨組み）。タグを数えるだけでは、閉じ
// 忘れた <kbd>（段落の終わりで閉じる）の後ろを、すべてコードの中とみなす（4.196.0）。
func wrapLargeEmoji(src string) string {
	if !strings.Contains(src, emojiSelector) {
		return src
	}

	var skeleton strings.Builder
	var texts []Span // U+FE0F のある文字の、src の中の区間
	at := 0
	for z := html.NewTokenizer(strings.NewReader(src)); ; {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		start := at
		at += len(z.Raw())
		switch tt {
		case html.TextToken:
			if strings.Contains(src[start:at], emojiSelector) {
				skeleton.WriteString("<wbr " + emojiTextAttr + `="` + strconv.Itoa(len(texts)) + `">`)
				texts = append(texts, Span{Start: start, Stop: at})
			}
		case html.StartTagToken, html.SelfClosingTagToken: // `<div/>` も、ブラウザは開始タグとして読む
			name, hasAttr := z.TagName()
			skeleton.WriteByte('<')
			skeleton.Write(name)
			if keepsEmojiSize(string(name), z, hasAttr) {
				skeleton.WriteString(" " + plainEmojiAttr)
			}
			skeleton.WriteByte('>')
		case html.EndTagToken:
			name, _ := z.TagName()
			skeleton.WriteString("</")
			skeleton.Write(name)
			skeleton.WriteByte('>')
		}
	}

	wraps := emojiTexts(skeleton.String())
	var out strings.Builder
	out.Grow(len(src) + 1024)
	done := 0
	for i, s := range texts {
		if !wraps[i] {
			continue
		}
		out.WriteString(src[done:s.Start])
		_, _ = largeEmoji.WriteString(&out, src[s.Start:s.Stop])
		done = s.Stop
	}
	out.WriteString(src[done:])
	return out.String()
}

// emojiTexts は、骨組みを本文の器（div）の中身として木にし、包んでよい文字の番号を返す。**木にできなければ（入れ子が深すぎる
// 文書など）、どれも包まない**——大きさのために、文書を開けなくしない。
func emojiTexts(skeleton string) map[int]bool {
	nodes, err := html.ParseFragment(strings.NewReader(skeleton), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	wraps := map[int]bool{}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for _, a := range n.Attr {
			if a.Key == plainEmojiAttr {
				return // 中の文字は、どれも包まない
			}
			if i, err := strconv.Atoi(a.Val); err == nil && a.Key == emojiTextAttr {
				wraps[i] = true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return wraps
}

// keepsEmojiSize は、z がいま見ている開きのタグ name の要素の中を包まないかを返す（IMP-145）: コードと、MarkView が出す数式の
// 器（中は KaTeX が読む原文）と、Front Matter の器（GitHub の実物で確かめていない）。
func keepsEmojiSize(name string, z *html.Tokenizer, more bool) bool {
	switch name {
	case "pre", "code", "tt", "kbd", "samp":
		return true
	case "span", "div":
		for more {
			var key, val []byte
			key, val, more = z.TagAttr()
			if string(key) != "class" {
				continue
			}
			switch string(val) {
			case "math-inline", "math-block", "front-matter":
				return true
			}
		}
	}
	return false
}
