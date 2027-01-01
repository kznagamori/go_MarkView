package main

import "slices"

// element は本文の要素 1 つ（BR-055, UT-831）。**GitHub の側も MarkView の側も同じ形にし**、ページ側の
// スクリプトが本文の上から順に並べた JSON の配列として返す。
//
//	{"tag": "td", "text": "左", "box": {"x": 0, "y": 5369, "width": 64, "height": 37},
//	 "style": {"white-space": "nowrap", "padding-left": "13px"},
//	 "in": ["table"], "attrs": {"nowrap": ""}, "part": ""}
//
// ページ側のスクリプトが守ること:
//
//   - **コードブロックと PlantUML のブロックは、箱を 1 件（tag は "pre"。地の色や余白は、塗っている
//     要素から採る）と、中の単語を 1 件ずつ（tag は wordTag。文字の種類の変わり目と空白で区切る）出す。**
//     中の span は出さない。色を付ける単位の区切り方が GitHub と違い、要素として並べると対応しない。
//   - どの要素にも包まれず本文の直下にある文字は、textTag として **1 行を 1 件ずつ**出す。文字として見えている
//     タグ（`<script>` から `</script>` まで。GitHub は、行の頭から書いたものを段落に包まずに文字として見せる。
//     MD-003）は、前後の文字と分けて 1 件とする。出さない包み（figure など）の中の文字も、本文の直下にあるもの
//     として出す——GitHub はその包みを落とす（BUG-079）。
//   - **大きく出す絵文字の包み（MD-051）は、GitHub の g-emoji も MarkView の span も emojiTag として出す**（4.187.0。BUG-115）。
//   - **脚注の区切り線は、線の上と下の間隔を ruleTag として 1 件ずつ出す**（間隔は大きさの height に入れる。線の太さと色は
//     上の 1 件の style に）。線の作り方が GitHub と違い、線の要素どうしは対応しない（4.187.0。BUG-116）。
//   - 図と数式は、中身の要素に "in" の diagram / math を付ける（pair が除く）。器の要素は出さない。
type element struct {
	Tag string `json:"tag"` // 要素名（小文字）。単語と裸の文字は wordTag / textTag

	// Text は文字の頭。空白の並びを 1 つにならし、前後の空白を除いた先頭の 40 文字（読めない Front Matter のエラーだけ 300 文字。4.282.0）。img は代替テキスト。
	// **中にある別のブロック（表の行やセル・箇条書き・引用の中の段落など）の文字は含めない**——含めると、
	// 1 つのセルの違いが、行・表・その外側の要素のすべての違いとして出る。**数式の中身と、Part を持つ要素の
	// 文字も含めない**（数式を組む処理と読めない画像の見せ方が違い、それを囲む段落まで違って見える）。
	Text string `json:"text"`

	Box box `json:"box"` // 本文の左上から測った位置と大きさ（CSS の px）

	// Style は計算後のスタイル。キーは CSS のプロパティ名（"line-height"）。
	Style map[string]string `json:"style"`

	// In はどの中にあるか（下の in… の値。外側から並べる。当てはまらなければ空）。
	In []string `json:"in"`

	// Attrs は、**生 HTML で書かれた要素の、元の HTML に書かれていた属性**の名前と値（Markdown の記法から
	// 生まれた要素では空）。MarkView は許さない属性を落とすため、画面の要素だけからは分からない（GitHub の側の
	// 要素か、原文から採る）。表のセルには、その表（table）の cellpadding も足す——セルの余白を決めるのは、
	// 表に書かれた属性だからである。
	Attrs map[string]string `json:"attrs"`

	// Part は、文書の中身ではない部品と、読めない画像・描けなかった図の表示の種類（下の part… の値）。
	// どちらでもなければ空。
	Part string `json:"part"`

	// Math は、数式の中の `_` や `*` が作る斜体（MD-003）を見分けるための文字。**`$` から `$` までの間**（`$` は含めず、空白の
	// 並びを 1 つにならす。頭だけに切らない）。
	//
	//   - GitHub の側: em・strong・del の**始まりを含む** `$` から `$` まで。前か後ろに `$` が無ければ空
	//   - MarkView の側: 文字で出している式（data-as-text。BUG-143）。mathTextTag の要素として、"in" に math を付けて出す
	//     （対応付けでは除き、pair が Math だけを読む）
	Math string `json:"math"`
}

type box struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func (b box) bottom() float64 { return b.Y + b.Height }

// holds は、inner の左上が b の中にあるかを返す。
func (b box) holds(inner box) bool {
	return inner.X >= b.X && inner.X < b.X+b.Width && inner.Y >= b.Y && inner.Y < b.bottom()
}

const (
	wordTag = "#word" // コードブロックと PlantUML の原文の中の単語
	textTag = "#text" // 要素に包まれていない文字

	emojiTag = "#emoji"         // 大きく出す絵文字の包み
	ruleTag  = "#footnote-rule" // 脚注の区切り線の上（下）の間隔

	mathTextTag = "#math-text" // MarkView が文字で出している式（Math だけを持つ。対応付けでは除く）
)

// element.In の値。
const (
	inCodeBlock    = "code-block"     // コードブロック
	inMarkdownCode = "markdown-code"  // 言語が markdown のコードブロック。code-block と一緒に付く（4.222.0）
	inUncolored    = "uncolored-code" // 1 行がとても長く、全体に色を付けなかったコードブロック（MarkView の側だけ。4.307.0。BUG-184）
	inPlantUML     = "plantuml"       // PlantUML のブロックの原文。code-block を一緒に付けてもよい
	inTable        = "table"          // 表
	inDiagram      = "diagram"        // 図の中身（Mermaid）
	inMath         = "math"           // 数式の中身
	inFrontMatter  = "front-matter"   // Front Matter の表（GitHub の側も表だけ。読めないときのエラーと原文には付けない）
	inInlineHTML   = "inline-html"    // 生 HTML の行内のタグ（del・s・strike・span）の中
)

// element.Part の値。
const (
	partHeadingAnchor = "heading-anchor" // 見出しのアンカー
	partFootnoteLabel = "footnote-label" // GitHub が脚注の一覧の前に置く、読み上げのためだけの見出し（画面には見えない）
	partCopyButton    = "copy-button"    // コードブロックの右上のコピーボタン
	partDiagramButton = "diagram-button" // 図の操作のボタン（拡大画面など）
	partBrokenImage   = "broken-image"   // 読めない画像。GitHub の側は読み込みに失敗した img、MarkView の側は span.img-broken
	partDiagramError  = "diagram-error"  // 描けなかった図の表示（器を 1 件。"in" に diagram は付けない）
)

func (e *element) in(container string) bool { return e != nil && slices.Contains(e.In, container) }

func (e *element) is(part string) bool { return e != nil && e.Part == part }

func (e *element) isCell() bool { return e != nil && (e.Tag == "td" || e.Tag == "th") }
