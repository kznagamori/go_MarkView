package renderer

// emojisize.go は、GitHub が大きく出す 26 種の絵文字を <span class="emoji-lg"> で包む
// （IMP-145。MD-051, DSP-121。4.186.0。BUG-115）。

import (
	"strings"

	"golang.org/x/net/html"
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

// wrapLargeEmoji は、サニタイズとその後の走査がすべて済んだ src の文字の中の、MD-051 の 26 種の字と U+FE0F の組を包む。
// ほかのトークンは元のバイト列のまま返す。U+FE0F が無ければ何もしない（NFR-011）。
//
// **Render の最後に 1 度だけ当てる。** 足したクラスはサニタイズの許可リストに無く、書き手は書けない（NFR-030）。
// IMP-116 の走査には混ぜない（走査をするかは描く前に決まる。walksAround。BUG-097）。
func wrapLargeEmoji(src string) string {
	if !strings.Contains(src, emojiSelector) {
		return src
	}

	var out strings.Builder
	out.Grow(len(src) + 1024)

	// inside は、中を包まない要素の名前。その要素が閉じるまで、同じ名前の入れ子を depth で数える。
	inside, depth := "", 0

	z := html.NewTokenizer(strings.NewReader(src))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return out.String()
		}
		if tt == html.TextToken && inside == "" {
			_, _ = largeEmoji.WriteString(&out, string(z.Raw()))
			continue
		}

		// 属性を読むと元のバイト列が変わる（名前を小文字にする）ため、先に書く。
		out.Write(z.Raw())

		switch tt {
		case html.StartTagToken:
			tok := z.Token()
			switch {
			case inside == "" && keepsEmojiSize(tok):
				inside, depth = tok.Data, 1
			case tok.Data == inside:
				depth++
			}
		case html.EndTagToken:
			if z.Token().Data != inside {
				continue
			}
			if depth--; depth == 0 {
				inside = ""
			}
		}
	}
}

// keepsEmojiSize は、開きのタグ tok の要素の中を包まないかを返す（IMP-145）: コードと、MarkView が出す数式の器
// （中は KaTeX が読む原文）と、Front Matter の器（GitHub の実物で確かめていない）。
func keepsEmojiSize(tok html.Token) bool {
	switch tok.Data {
	case "pre", "code", "kbd", "samp":
		return true
	case "span", "div":
		for _, a := range tok.Attr {
			if a.Key != "class" {
				continue
			}
			switch a.Val {
			case "math-inline", "math-block", "front-matter":
				return true
			}
		}
	}
	return false
}
