package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 見出しの多い文書の速さと、アウトラインの項目を押した後のフォーカスの検査（BR-054, E2E-109 の 18, AR-051, FR-041, IMP-222〜IMP-224,
// UT-829。BUG-043・BUG-243）。
//
// ページは、実行のたびに作る見出し 1,000 個の文書で、本番の outline.js のアウトラインの組み立て（renderOutline）・
// 監視の登録（observeHeadings）・末尾での現在位置の判定（syncActive）を呼び、かかった時間と数を返す。**見出しを
// 1 つ引くたびに本文全体を走査する実装**（v1.0.0〜v1.2.0-rc.5）は、監視の登録と末尾での判定のそれぞれに数秒かかる。

const (
	speedHeadings = 1000 // 見出しの数

	// speedLimitMS は 3 つの時間の合計の上限（ミリ秒。BR-054）。**正しい実装（数 ms）の数十倍に取ってある**——
	// ランナーの速さの違いに埋もれさせないためであり、速さの目標ではない。ちょうどは合格とする。
	speedLimitMS = 1000
)

// speedTailLines は最後の見出しの後に置く段落の数。**表示領域（高さ 900 px ほど）より高くする**——足りないと、末尾まで
// 動かしても最後の見出しが「上から 15 % の線」（FR-042）に届かず、正しい実装でも現在位置が 1,000 番目にならない。
const speedTailLines = 120

// 1 つの節に置く段落の数と、段落の中の強調の数。**節ごとの要素の数を、実際に止まった文書（約 1 MB。BUG-043）と
// 同じくらい（50 個あまり）にする**——1 つ引く手間は、本文の要素の数に比例する。見出しと段落 1 つずつの文書では、
// 直す前の実装でも 0.2 秒で終わり、検査が何も捕まえなかった（実測。4.135.0）。
const (
	speedParagraphs = 5
	speedEmphases   = 10
)

// headingsDoc は見出し 1,000 個の文書を作る。**見出しの文字はどれも違う**（同じにすると id に番号が付くだけで、
// 引く手間は変わらないが、失敗を読みにくくする）。
func headingsDoc() []byte {
	var b strings.Builder

	paragraph := strings.Repeat("**強調** と ", speedEmphases) + "文字。\n\n"

	for i := 1; i <= speedHeadings; i++ {
		fmt.Fprintf(&b, "## 節 %d\n\n", i)
		b.WriteString(strings.Repeat(paragraph, speedParagraphs))
	}

	for i := 1; i <= speedTailLines; i++ {
		fmt.Fprintf(&b, "末尾の段落 %d。\n\n", i)
	}

	return []byte(b.String())
}

// verifyHeadingsDoc は作った文書の見出しの数を見る。
func verifyHeadingsDoc(rendered renderer.Result, path string) error {
	if got := len(rendered.Headings); got != speedHeadings {
		return fmt.Errorf("%s の見出しが %d 個（%d 個を期待）", path, got, speedHeadings)
	}

	return nil
}

// speedReport は計測の結果（collectmisc.js の collectSpeed と対になる）。
type speedReport struct {
	Imported bool   `json:"imported"` // outline.js を読めたか
	Error    string `json:"error"`    // 読めなかった理由

	Headings int `json:"headings"` // 本文の見出しの数
	Items    int `json:"items"`    // アウトラインの項目の数
	Current  int `json:"current"`  // 末尾で決まった現在位置（1 起点の見出しの番号。決まっていなければ 0）

	RenderMS  float64 `json:"renderMs"`  // アウトラインの組み立て
	ObserveMS float64 `json:"observeMs"` // 監視の登録
	SyncMS    float64 `json:"syncMs"`    // 末尾での現在位置の判定

	ClickFocus string `json:"clickFocus"` // アウトラインの項目を押した後に、フォーカスのある要素（id か、無ければ要素の名前。BUG-243）
}

func (s speedReport) total() float64 { return s.RenderMS + s.ObserveMS + s.SyncMS }

// checkHeadings は headings 部の判定。
func checkHeadings(_ renderer.Result, _ goVisible, got report) []string {
	return slices.Concat(checkCommon(got), checkHeadingSpeed(got.Speed), checkPlaces(got.Places))
}

// checkHeadingSpeed は見出しの多い文書の速さを判定する（UT-829）。**空なら合格。**
//
// **速さだけを見ない。** 組み立てていない・末尾へ動かしていない実装は一瞬で終わり、BUG-043 の遅さを測ったことに
// ならない。見出しの数・項目の数・現在位置をすべて見る。
func checkHeadingSpeed(got speedReport) []string {
	if !got.Imported {
		return []string{"見出しの多い文書: outline.js を読めない: " + got.Error}
	}

	var failures []string

	if got.Headings != speedHeadings {
		failures = append(failures,
			fmt.Sprintf("見出しの多い文書: 見出しが %d 個（%d 個を期待）", got.Headings, speedHeadings))
	}

	if got.Items != speedHeadings {
		failures = append(failures,
			fmt.Sprintf("見出しの多い文書: アウトラインの項目が %d 個（%d 個を期待。組み立てていなければ速いのは当たり前である）",
				got.Items, speedHeadings))
	}

	if got.Current != speedHeadings {
		failures = append(failures,
			fmt.Sprintf("見出しの多い文書: 末尾での現在位置が %d 番目（%d 番目を期待。0 は「決まっていない」。FR-042）",
				got.Current, speedHeadings))
	}

	if total := got.total(); total > speedLimitMS {
		failures = append(failures,
			fmt.Sprintf("見出しの多い文書: 合わせて %.0f ms かかった（%d ms 以内。組み立て %.0f・監視の登録 %.0f・末尾での判定 %.0f。AR-051, BUG-043）",
				total, speedLimitMS, got.RenderMS, got.ObserveMS, got.SyncMS))
	}

	if got.ClickFocus != "viewer" {
		failures = append(failures,
			fmt.Sprintf("見出しの多い文書: アウトラインの項目を押した後のフォーカスが %q にある（viewer を期待。PageDown が効かない。FR-041, UI-051, BUG-243）",
				got.ClickFocus))
	}

	return failures
}
