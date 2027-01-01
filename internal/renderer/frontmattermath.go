package renderer

import (
	"bytes"

	"golang.org/x/net/html"
)

// 本ファイルは、Front Matter の中の、`GitHub view` の間だけ数式にする所に目印を付ける（IMP-125。MD-073。4.219.0。BUG-158）。
//
// GitHub は、Front Matter を表（TOML は本文）にした後の HTML から数式を探す。既定の表示は、値を書かれたとおりの文字で出す（利用者の
// 判断）ので、数式の要素（IMP-113）にはせず、文字をそのまま包むだけとし、NeedsKaTeX も立てない。`GitHub view` の間だけ、
// フロントエンドが数式に替える（IMP-269）。
//
// **どこを数式にするかは、HTML のブロックの中の数式と同じ決まり**（IMP-148）。GitHub が文字のまま出すもの（IMP-146）は、包まない。

// attrDataMathOnlyGitHub は、`GitHub view` の間だけ数式にする文字の目印（IMP-120）。値は `<鍵>:<TeX>`。
const attrDataMathOnlyGitHub = "data-math-only-github"

// markGitHubOnlyMath は、fragment（サニタイズの前の、Front Matter の表か、TOML の本文の部分）の文字のうち、GitHub が数式にする所を、
// 目印の付いた span で包む。文字とタグは変えない。
func markGitHubOnlyMath(fragment []byte, key string) []byte {
	if bytes.Count(fragment, []byte("$")) < 2 {
		return fragment
	}
	var out bytes.Buffer
	done := 0
	for _, r := range findHTMLMathRuns(fragment, "") {
		raw := fragment[r.span.Start:r.span.Stop]
		for _, m := range r.place.findMath(raw) {
			if r.place.isGitHubText(m, raw) {
				continue
			}
			tex := []byte(html.UnescapeString(string(m.written(raw))))
			display := ""
			if m.display == mathOwnLineAll {
				tex = addBreaks(tex)
				display = ` ` + attrDataDisplay + `="` + string(m.display) + `"`
			}
			from, to := m.outer()
			out.Write(fragment[done : r.span.Start+from])
			out.WriteString(`<span ` + attrDataMathOnlyGitHub + `="` + key + `:` + html.EscapeString(string(tex)) + `"` + display + `>`)
			out.Write(raw[from:to])
			out.WriteString(`</span>`)
			done = r.span.Start + to
		}
	}
	if done == 0 {
		return fragment
	}
	out.Write(fragment[done:])
	return out.Bytes()
}
