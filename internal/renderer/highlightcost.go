package renderer

import (
	"regexp"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

const (
	// longCodeLine は、手間を数える行の長さ（字）。これ以下の行は、どんな書き方でも 1 行に数ミリ秒しかかからない。
	longCodeLine = 200
	// highlightCostLimit は、色を付ける手間の上限。W1 で、YAML なら約 0.6 秒、いちばん遅い Makefile で約 1.2 秒にあたる
	// （100 万あたり 0.15 秒と 0.29 秒）。
	highlightCostLimit = 4_000_000
)

// slowLexers は、字句ごとに行の終わりまで調べ直す規則を持ち、長い行で遅くなる言語（chroma での名前。別名は lexers.Get が
// まとめる——`tsx` は TypeScript）。**ほかの言語には当てない**——JSON や Go は同じ手間でも一瞬で終わり、1 行の長い JSON などから
// 色が消えるため。
var slowLexers = map[string]bool{"YAML": true, "Makefile": true, "Java": true, "TypeScript": true, "PowerShell": true}

// markdownFencePattern は、chroma の Markdown の規則が、中の言語の規則に渡すコードブロック（同じ書き方。1 が言語、2 が中身）。
var markdownFencePattern = regexp.MustCompile("(?m)^```(\\w+)\\n([\\w\\W]*?)^```$")

// slowToHighlight は、コードの色付けに時間がかかりすぎるか（色を付けずに出すか）を返す（IMP-114。4.256.0。BUG-184。
// 4.257.0 で、YAML のほかの遅い言語と、Markdown の中のブロックを足した。BUG-185）。
//
// chroma の遅い言語の規則は、字句ごとに行の終わりまで調べ直すため、字句の多い長い行では、長さの 2 乗の時間がかかる（`[1,1,…]` の
// 1 万字で 7 秒）。**行の長さだけでは決めない**——証明書や鍵の長い行（kubeconfig など）は 1 つの字句であり、遅くない。
//
// 手間は、200 字を超える行の字句ごとに、その行の残りの字数を足したもの。**時間ではなく数で決める**ので、同じ文書はいつも同じ
// 出力になる。字句は順に取り出されるので、上限を超えた所で止めれば、残りを待たない。
func slowToHighlight(lexer chroma.Lexer, code string) bool {
	if lexer == nil {
		return false
	}
	if lexer.Config().Name == "markdown" {
		// 数えるのは中のブロックだけ。文章の長い行は遅くない。
		for _, m := range markdownFencePattern.FindAllStringSubmatch(code, -1) {
			if slowToHighlight(lexers.Get(m[1]), m[2]) {
				return true
			}
		}
		return false
	}
	if !slowLexers[lexer.Config().Name] {
		return false
	}
	text := []rune(code)
	if worstHighlightCost(text) <= highlightCostLimit {
		return false
	}
	it, err := lexer.Tokenise(nil, code)
	if err != nil {
		return false
	}
	pos, end, long, cost := 0, 0, false, 0
	for t := it(); t != chroma.EOF; t = it() {
		for end <= pos && end < len(text) {
			start := end
			end = runeLineStop(text, start)
			long = end-start > longCodeLine+1
		}
		if long {
			if cost += end - pos; cost > highlightCostLimit {
				return true
			}
		}
		pos += len([]rune(t.Value))
	}
	return false
}

// worstHighlightCost は、手間がこれより大きくならない値を返す（どの字からも字句が始まるとしたときの手間）。上限以下なら、字句を
// 取り出して数えるまでもない。長い行の無い、普通の文書はここで終わる。
func worstHighlightCost(text []rune) (cost int) {
	for start := 0; start < len(text); {
		end := runeLineStop(text, start)
		if n := end - start; n > longCodeLine+1 {
			cost += n * (n + 1) / 2
		}
		start = end
	}
	return cost
}

// runeLineStop は、start から始まる行の終わり（改行の次）の位置を返す。
func runeLineStop(text []rune, start int) int {
	for i := start; i < len(text); i++ {
		if text[i] == '\n' {
			return i + 1
		}
	}
	return len(text)
}

// slowYAML は、YAML の Front Matter の原文（IMP-125）について slowToHighlight を返す。
func slowYAML(code []byte) bool { return slowToHighlight(lexers.Get("yaml"), string(code)) }
