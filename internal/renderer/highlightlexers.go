package renderer

import (
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// uncoloredLexers は、色を付けない言語（chroma での名前。jungle と squid。IMP-114。4.258.0。BUG-186。利用者の判断）。
//
// chroma のこの 2 つの規則は、中身によって、1 文字も進まずに同じ状態を回り続ける（jungle は `'` や数字で始まる行、squid は
// `::|`）。**1 回の呼び出しの中から戻らない**ので、字句を数えて止めることも、外から止めることもできない。文書を開く処理は
// ioMu を持ったまま待つため、その後の文書も開けなくなる。
var uncoloredLexers = map[string]bool{"Jungle": true, "SquidConf": true}

// smlLexer は、規則を 1 つ足して使う言語。**色は残す**——回り続けるのは、`exception` の後ろに名前が無いときだけである。
const smlLexer = "Standard ML"

// replaceEndlessLexers は、chroma の登録簿の、回り続ける言語を差し替える。
//
// **登録簿の側で差し替える**のは、chroma がほかの言語の規則の中からも、名前で引いて使うため（Markdown の中のコードブロック・
// Org Mode の `#+BEGIN_SRC` など）。呼ぶ側で言語の名前を見るだけでは、その中で回り続ける。同じ名前と別名で登録すると、
// 前のものと入れ替わる。
var replaceEndlessLexers = sync.OnceFunc(func() {
	for name := range uncoloredLexers {
		if old := lexers.Get(name); old != nil {
			replaceLexer(old, lexers.PlaintextRules)
		}
	}
	if old, ok := lexers.Get(smlLexer).(*chroma.RegexLexer); ok {
		replaceLexer(old, func() chroma.Rules { return smlRules(old) })
	}
})

// replaceLexer は、同じ設定（名前・別名・ファイル名）で、規則だけが違うものを登録する。規則は使うときに初めて読まれる。
func replaceLexer(old chroma.Lexer, rules func() chroma.Rules) {
	if l, err := chroma.NewLexer(old.Config(), rules); err == nil {
		lexers.Register(l)
	}
}

// smlRules は、Standard ML の規則の `ename`（`exception` の名前を読む状態）の先頭に、**名前の続かない `exception` を予約語として
// 読み進める規則**を足す。元の規則は、名前が続かないと `ename` を抜け、同じ `exception` でまた `ename` に入る。
func smlRules(old *chroma.RegexLexer) chroma.Rules {
	rules, err := old.Rules()
	if err != nil {
		return lexers.PlaintextRules()
	}
	out := rules.Clone()
	out["ename"] = append([]chroma.Rule{{
		Pattern: "\\b(exception)\\b(?!')(?!\\s+[a-zA-Z]|\\s*[!%&$#+\\-/:<=>?@\\\\~`^|*])",
		Type:    chroma.KeywordReserved,
	}}, out["ename"]...)
	return out
}
