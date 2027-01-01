package main

import "strings"

// Mermaid の図の影の描き方の検査（BR-054, E2E-109 の 11, MD-080, NFR-012, IMP-231, UT-816 のケース 27〜31。BUG-230。4.314.0）。
//
// ぼかしの無い影は図形の写しで、ぼかしのある影と透けた図形の影は <filter> で描く。**WebKitGTK は <filter> の付いた図形を
// 動かすたびに描き直す**ので、拡大画面のドラッグが遅くなる。Chromium では見た目も速さも変わらず、ここで見られるのは
// 描き方だけである（NFR-061）。

// shadowForms は、1 つの図の影の描き方（collectshadow.js の collectShadows）。
type shadowForms struct {
	Copies           int      `json:"copies"`           // 図形の写しで描いた影
	FlatFilters      int      `json:"flatFilters"`      // 透けていない図形の、ぼかしの無い影で、<filter> で描いたもの
	SeeThrough       int      `json:"seeThrough"`       // 透けた図形に付いた影（描き方を問わない）
	SeeThroughCopies int      `json:"seeThroughCopies"` // そのうち、写しで描いたもの
	BadCopies        []string `json:"badCopies"`        // 影になっていない写しの、違う所（重複を除く）
	Drops            []string `json:"drops"`            // 影の「横のずれ 縦のずれ ぼかし」（重複を除く）
}

// checkShadowForms は、図 1 つの影の描き方を見る。
func checkShadowForms(block diagramBlock, want mermaidLook, add func(string, ...any)) {
	for _, drop := range block.Drops {
		if drop != want.drop {
			add("影のずれとぼかしが %s（%sは %s を期待。0 なら図形に隠れて見えない。DSP-270, DSP-024）", drop, want.name, want.drop)
		}
	}

	if block.FlatFilters > 0 {
		add("ぼかしの無い影が <filter> のまま %d 個ある（WebKitGTK で、拡大画面のドラッグが遅くなる。NFR-012, IMP-231）", block.FlatFilters)
	}

	if want.blurred() && block.Copies > 0 {
		add("影 %d 個が写しになっている（ぼかしのある影は <filter> で描く。MD-080, IMP-231）", block.Copies)
	}

	if block.SeeThroughCopies > 0 {
		add("透けた図形の影 %d 個が写しになっている（濃さが変わる。<filter> で描く。MD-080, IMP-231）", block.SeeThroughCopies)
	}

	if len(block.BadCopies) > 0 {
		add("影の写しが正しくない: %v（IMP-231）", block.BadCopies)
	}
}

// blurred は、その表示の影にぼかしがあるかを返す。
func (l mermaidLook) blurred() bool { return !strings.HasSuffix(l.drop, " 0") }

// missingShadowForms は、描き方の検査が何も見ていないことを見つける（ケース 30）。copies と seeThrough は、すべての図の合計。
func missingShadowForms(copies, seeThrough int, blurred bool) []string {
	var failures []string

	if !blurred && copies == 0 {
		failures = append(failures, "図形の写しで描いた影が 1 つも無い（影の描き方の検査が何も見ていない。IMP-231）")
	}

	if seeThrough == 0 {
		failures = append(failures, "透けた図形に付いた影が 1 つも無い（写しにしない影の検査が何も見ていない。IMP-231）")
	}

	return failures
}
