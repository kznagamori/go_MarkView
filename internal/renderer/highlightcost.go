package renderer

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

const (
	// yamlLongLine は、手間を数える行の長さ（字）。これ以下の行は、どんな書き方でも 1 行に数ミリ秒しかかからない。
	yamlLongLine = 200
	// yamlCostLimit は、色を付ける手間の上限。W1 で約 0.6 秒にあたる（100 万あたり約 0.15 秒）。
	yamlCostLimit = 4_000_000
)

// slowToHighlight は、コードの色付けに時間がかかりすぎるか（色を付けずに出すか）を返す（IMP-114。4.256.0。BUG-184）。
//
// chroma の YAML の規則は、字句ごとに行の終わりまで調べ直すため、字句の多い長い行では、長さの 2 乗の時間がかかる（`[1,1,…]` の
// 1 万字で 7 秒）。**行の長さだけでは決めない**——証明書や鍵の長い行（kubeconfig など）は 1 つの字句であり、遅くない。
//
// 手間は、200 字を超える行の字句ごとに、その行の残りの字数を足したもの。**時間ではなく数で決める**ので、同じ文書はいつも同じ
// 出力になる。字句は順に取り出されるので、上限を超えた所で止めれば、残りを待たない。
func slowToHighlight(lexer chroma.Lexer, code string) bool {
	if lexer == nil || lexer.Config().Name != "YAML" {
		return false
	}
	text := []rune(code)
	if worstYAMLCost(text) <= yamlCostLimit {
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
			long = end-start > yamlLongLine+1
		}
		if long {
			if cost += end - pos; cost > yamlCostLimit {
				return true
			}
		}
		pos += len([]rune(t.Value))
	}
	return false
}

// worstYAMLCost は、手間がこれより大きくならない値を返す（どの字からも字句が始まるとしたときの手間）。上限以下なら、字句を
// 取り出して数えるまでもない。長い行の無い、普通の文書はここで終わる。
func worstYAMLCost(text []rune) (cost int) {
	for start := 0; start < len(text); {
		end := runeLineStop(text, start)
		if n := end - start; n > yamlLongLine+1 {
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
