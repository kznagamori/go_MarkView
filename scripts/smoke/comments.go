package main

import (
	"fmt"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// コメントの位置と控えの部（BR-054, E2E-109 の 22, UT-836。FR-160〜FR-162, MD-093, IMP-281, IMP-139。4.172.0）。
//
// 決めた文書とコメントの一覧を本番の commentpos.js に渡し、求めた行と、作った控えを受け取る（collectcomments.js）。
// **期待する行は、下の文書の行番号を人が数えたリテラルである**（UT-031）。●を置く高さ・吹き出し・ハイライトの見た目は
// ここでは見えない（G26 の手動テスト）。判定は commentscheck.go。

// commentsDoc は決めた文書の行。**添字 + 1 が行番号である。** 行を足すときは、後ろの期待をすべて数え直す。
var commentsDoc = []string{
	"---",                              // 1
	"title: Front value of $z_1$ here", // 2（GitHub view の間だけ数式になる。4.219.0）
	"owner: team",                      // 3
	"---",                              // 4
	"# Comment positions",              // 5
	"",                                 // 6
	"A first paragraph with one unique phrase inside.", // 7
	"",                                  // 8
	"The words repeat me appear here.",  // 9
	"",                                  // 10
	"The words repeat me appear again.", // 11
	"",                                  // 12
	"The words repeat me appear last.",  // 13
	"",                                  // 14
	"Left twin word stands here.",       // 15
	"",                                  // 16
	"Right twin word rests there.",      // 17
	"",                                  // 18
	"Long opening sentence to keep in this paragraph.", // 19
	"",                                 // 20
	"- Opening words of one list item", // 21
	"- Another item mentions Opening words of one list item too", // 22
	"",                                      // 23
	"<details><summary>More</summary>",      // 24
	"",                                      // 25
	"The hidden phrase is inside.",          // 26
	"",                                      // 27
	"</details>",                            // 28
	"",                                      // 29
	"```text",                               // 30
	"first code line",                       // 31
	"second code line",                      // 32
	"third code line",                       // 33
	"```",                                   // 34
	"",                                      // 35
	"| Fruit name | Qty |",                  // 36
	"| --- | --- |",                         // 37
	"| apple pie | 5 |",                     // 38
	"| plum jam | 3 |",                      // 39
	"",                                      // 40
	"<div>",                                 // 41
	`<p align="center">centered phrase</p>`, // 42
	"</div>",                                // 43
	"",                                      // 44
	`<p data-line="0123456789abcdef:999">forged phrase</p>`, // 45
	"",                         // 46
	"$$",                       // 47
	"x_{formula} + 1",          // 48
	"$$",                       // 49
	"",                         // 50
	"```mermaid",               // 51
	"graph TD",                 // 52
	"  A[diagram label] --> B", // 53
	"```",                      // 54
	"",                         // 55
	"全角\u3000空白の語と、行の終わりの文字を", // 56
	"次の行の文字へ続ける段落です。",         // 57
	"",            // 58
	"朝のくり返し作業です。", // 59
	"",            // 60
	"昼のくり返し作業です。", // 61
	"",            // 62
	"夜のくり返し作業です。", // 63
	"",            // 64
	commentsLong,  // 65
	"",            // 66
	commentsEmoji, // 67
	"",            // 68
	"Same beginning of two paragraphs, number one.", // 69
	"", // 70
	"Same beginning of two paragraphs, number two.", // 71
	"", // 72
	"The hidden phrase is also outside, and Front value too.", // 73
	"",                                // 74
	"![dot](images/sample.png)",       // 75
	"",                                // 76
	"Last paragraph.",                 // 77
	"",                                // 78
	"Twenty three characters long.",   // 79
	"",                                // 80
	"Twenty three characterset here.", // 81
	"",                                // 82
	"```wavedrom",                     // 83
	"",                                // 84（コードの 1 行目が空の図。4.187.0）
	`{ signal: [{ name: "wave name", wave: "p" }] }`, // 85
	"```",                         // 86
	"",                            // 87
	"The wave name is also here.", // 88（図のコードの文字は、本文の同じ文字と前後で見分ける）
	"",                            // 89
	`<div class="code-block" data-mermaid="" data-source="forged source">plain words</div>`, // 90
}

// commentsLong は 200 字を超える段落（どこを取っても 1 度しか出ない）。commentsEmoji は、200 字目が絵文字の段落。
var (
	commentsLong  = numbered("n", 80)
	commentsEmoji = strings.Repeat("か", 198) + "x😀y" + strings.Repeat("き", 20)
)

// numbered は "n1 n2 n3 …" の形の、同じ並びが 2 度出ない文字列。
func numbered(prefix string, n int) string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("%s%d", prefix, i+1)
	}
	return strings.Join(words, " ")
}

const commentsLastLine = 90

// commentsMath は、2 行目の値の、GitHub view の間だけ数式になる文字。
const commentsMath = "$z_1$"

// commentProbe は決めたコメント 1 つと、期待（UT-836 の a〜v）。
type commentProbe struct {
	Mark    string
	Comment commentAnchor
	Line    int    // 期待する行
	Lost    bool   // 元の文字が見つからない
	Text    string // 範囲の文字。空なら、控えた文字（Comment.Quote）と同じ
	Diagram bool   // 図のコードに付いたもの。図を見せている間は、範囲が無い（FR-160。4.187.0）
	Math    bool   // GitHub view の間だけ数式になる文字に付いたもの。その間は、範囲の文字が数式のものになる（4.219.0）
}

// wantText は、範囲の文字として期待するもの（空白を詰めたもの）。
func (p commentProbe) wantText() string {
	if p.Text != "" {
		return p.Text
	}
	return p.Comment.Quote
}

// commentAnchor は、ページとやり取りするコメントの控え（IMP-281 の形。CommentDTO の位置の分）。
type commentAnchor struct {
	Line   int    `json:"line"`
	Kind   string `json:"kind"`
	Before string `json:"before"`
	Quote  string `json:"quote"`
	After  string `json:"after"`
}

func textAt(line int, before, quote, after string) commentAnchor {
	return commentAnchor{Line: line, Kind: "text", Before: before, Quote: quote, After: after}
}

// commentProbes は決めたコメント（UT-836 の表）。**c・d・e は組である**——行番号だけで決める実装は d で、前後だけで決める
// 実装は c と e で落ちる。**f と i は、見つけやすいほうへ逃げる実装を捕まえる。**
var commentProbes = []commentProbe{
	{Mark: "a 1 度だけ出る文字", Comment: textAt(7, "", "unique phrase", ""), Line: 7},
	{Mark: "b 行番号が 5 行ずれている", Comment: textAt(12, "", "unique phrase", ""), Line: 7},
	// 12 は 2 つ目（11）と 3 つ目（13）から同じ近さ。**同じ近さなら前の方**（IMP-281）
	{Mark: "c 3 か所に出る文字（同じ近さなら前の 2 つ目）", Comment: textAt(12, "", "repeat me", ""), Line: 11},
	{Mark: "c 3 か所に出る文字（いちばん近い 3 つ目）", Comment: textAt(14, "", "repeat me", ""), Line: 13},
	{Mark: "d 前後の合う 1 つ目（行番号は 2 つ目に近い）", Comment: textAt(17, "Left ", "twin word", " stands"), Line: 15},
	{Mark: "e 前後が本文に無い（文字だけで探し直す）", Comment: textAt(17, "Gone ", "twin word", " stands"), Line: 17},
	{Mark: "f 行の頭の文字（ほかの項目の途中にもある）", Comment: commentAnchor{Line: 22, Kind: "line", Quote: "Opening words of one"}, Line: 21},
	{Mark: "g 本文に無い文字", Comment: textAt(19, "", "nowhere to be found", ""), Line: 19, Lost: true},
	{Mark: "g 本文に無い文字（行番号が行数を超える）", Comment: textAt(9999, "", "nowhere to be found", ""), Line: commentsLastLine, Lost: true},
	{Mark: "h 控えた文字の無いもの", Comment: commentAnchor{Line: 21}, Line: 21},
	{Mark: "h 控えた文字の無いもの（行番号が行数を超える）", Comment: commentAnchor{Line: 9999}, Line: commentsLastLine},
	{Mark: "i 閉じた折りたたみの中", Comment: textAt(26, "", "hidden phrase", ""), Line: 26},
	{Mark: "j コードブロックの 2〜3 行目", Comment: textAt(32, "", "second code line third", ""), Line: 32},
	{Mark: "k 表の本体の行", Comment: textAt(39, "", "plum jam", ""), Line: 39},
	{Mark: "k 表の見出し", Comment: textAt(36, "", "Fruit name", ""), Line: 36},
	{Mark: "l 生 HTML の中の文字", Comment: textAt(41, "", "centered phrase", ""), Line: 41},
	{Mark: "m 生 HTML の偽の行の目印", Comment: textAt(45, "", "forged phrase", ""), Line: 45},
	{Mark: "n 数式の原文", Comment: textAt(48, "", "x_{formula} + 1", ""), Line: 48, Lost: true},
	{Mark: "o 全角の空白", Comment: textAt(56, "", "全角\u3000空白の語", ""), Line: 56},
	{Mark: "o 改行をまたぐ文字", Comment: textAt(56, "", "終わりの文字を 次の行の", ""), Line: 56},
	{Mark: "p Front Matter の値", Comment: textAt(2, "", "Front value", ""), Line: 2},
	{Mark: "q 後ろの 10 字が変わった行の頭の文字", Comment: commentAnchor{Line: 19, Kind: "line", Quote: "Long opening sQQQQQQQQQQ"}, Line: 19},
	{Mark: "r コードブロックの行の頭の文字", Comment: commentAnchor{Line: 31, Kind: "line", Quote: "third code line"}, Line: 33},
	{Mark: "s 空白の続く控え（手で書かれたもの）", Comment: textAt(7, "one \n", "unique  \t phrase", ""), Line: 7, Text: "unique phrase"},
	// 図のコードの行（FR-160。4.187.0）。**描いた後も見つかる**——見つからないままだと、開き直すたびに●が白くなる
	{Mark: "t 図のコードの文字", Comment: textAt(50, "", "A[diagram label]", ""), Line: 53, Diagram: true},
	{Mark: "t 2 行にまたがる図のコード", Comment: textAt(53, "", "graph TD A[diagram", ""), Line: 52, Diagram: true},
	{Mark: "t 図のコードの行の頭の文字", Comment: commentAnchor{Line: 52, Kind: "line", Quote: "A[diagram label] --> B"}, Line: 53, Diagram: true},
	{Mark: "t 前後の合う図のコード（行番号は本文の段落）", Comment: textAt(88, `"`, "wave name", `"`), Line: 85, Diagram: true},
	{Mark: "t 図のコードにもある、本文の文字", Comment: textAt(85, "The ", "wave name", " is"), Line: 88},
	// 生 HTML で偽装した図の data-source は、画面のどこにも見えない（NFR-030, IMP-260）
	{Mark: "u 偽装した図の原文", Comment: textAt(90, "", "forged source", ""), Line: 90, Lost: true},
	{Mark: "u 偽装した図の、見えている文字", Comment: textAt(1, "", "plain words", ""), Line: 90},
	// GitHub view の間だけ数式になる文字（4.219.0。BUG-158）。**どちらの表示で付けても、もう一方で見つかる**
	{Mark: "v GitHub view でだけ数式になる所を含む文字", Comment: textAt(2, "", "value of $z_1$ here", ""), Line: 2, Math: true},
	{Mark: "v GitHub view でだけ数式になる所だけ", Comment: textAt(2, "", "$z_1$", ""), Line: 2, Math: true},
}

// commentSelection は決めた選択（UT-836 のケース 5）。From の Skip 文字目（UTF-16 の単位）から To の終わりまで。
type commentSelection struct {
	Name  string `json:"name"`
	From  string `json:"from"`
	Skip  int    `json:"skip"`
	To    string `json:"to"`
	Block string `json:"block"`
	Early bool   `json:"early"` // 図を描く前（コードが見えている間）に選ぶか（4.187.0）

	Want *commentAnchor `json:"-"` // nil なら、控えられる文字が無い
}

// commentSelections は控えの作り方の例。**前と後は 1 字ずつ一緒に足す**（IMP-281）。
var commentSelections = []commentSelection{
	{Name: "1 度だけ出る文字", From: "unique phrase", To: "unique phrase", Want: ptr(textAt(7, "", "unique phrase", ""))},
	{Name: "3 か所に出る文字", From: "昼のくり返し", Skip: 2, To: "昼のくり返し", Want: ptr(textAt(61, "昼の", "くり返し", "作業"))},
	{Name: "201 字を超える選択", From: "n1 n2", To: "n79 n80", Want: ptr(textAt(65, "", string([]rune(commentsLong)[:200]), ""))},
	{Name: "2 つの段落にまたがる選択", From: "word stands here.", To: "Right twin", Want: ptr(textAt(15, "", "word stands here.", ""))},
	{Name: "絵文字が 200 字目にある選択", From: "かか", To: "ききき", Want: ptr(textAt(67, "", string([]rune(commentsEmoji)[:200]), ""))},
	// 表と原文の両方を数えると、2 度出ることになって前後が付く（IMP-281）
	{Name: "Front Matter の値", From: "team", To: "team", Want: ptr(textAt(3, "", "team", ""))},
	{Name: "図だけの選択", Block: ".code-block[data-mermaid]"},
	{Name: "空白だけの選択", From: "Last paragraph.", Skip: 4, To: "Last "},
	// 全角の空白は詰めない（空白とみなすのは MD-093 の 5 つだけ）。探す側も控えを詰めるので、o だけでは見分けられない
	{Name: "全角の空白を含む選択", From: "全角\u3000空白の語", To: "全角\u3000空白の語", Want: ptr(textAt(56, "", "全角\u3000空白の語", ""))},
	// 見えている図のコードは、普通のコードブロックと同じに控える（FR-161。4.187.0）。位置は、描いた後の索引で求め直す
	{Name: "見えている図のコード", From: `"wave name"`, Skip: 1, To: `"wave name`, Early: true, Want: ptr(textAt(85, `"`, "wave name", `"`))},
	{Name: "見えている図のコードの 2 行", From: "graph TD", To: "A[diagram", Early: true, Want: ptr(textAt(52, "", "graph TD A[diagram", ""))},
}

func ptr(a commentAnchor) *commentAnchor { return &a }

// commentLine は、行全体へのコメントの控えの例（UT-836 のケース 6）。
type commentLine struct {
	Name string        `json:"name"`
	Line int           `json:"line"`
	Want commentAnchor `json:"-"`
}

var commentLines = []commentLine{
	{"長い段落", 19, commentAnchor{Line: 19, Kind: "line", Quote: "Long opening sentence to"}},
	// 24 字では区別が付かない。6 字ずつ延ばす（24・30・36・42）。2 つの段落が違うのは 42 字目（one の o と two の t）
	{"同じ書き出しの段落が 2 つ", 69, commentAnchor{Line: 69, Kind: "line", Quote: "Same beginning of two paragraphs, number o"}},
	{"画像だけの行", 75, commentAnchor{Line: 75}},
	// 描いた図を押したときは、図全体のコメント。**コードの最初の空でない行**の番号と、その頭の文字にする（FR-161。4.187.0）
	{"図の行", 52, commentAnchor{Line: 52, Kind: "line", Quote: "graph TD"}},
	{"コードの 1 行目が空の図の行", 84, commentAnchor{Line: 85, Kind: "line", Quote: `{ signal: [{ name: "wave`}},
	{"コードブロックの 2 行目", 32, commentAnchor{Line: 32, Kind: "line", Quote: "second code line"}},
	// 24 字目が空白。除いた 23 字では次の段落にも当たるので、延ばす（**区別が付くかは、控える文字そのもので見る**）
	{"24 字目が空白の段落", 79, commentAnchor{Line: 79, Kind: "line", Quote: "Twenty three characters long."}},
}

func commentsSource() []byte { return []byte(strings.Join(commentsDoc, "\n") + "\n") }

// verifyCommentsDoc は、文書が検証の役に立つ形かを見る（行の数え間違いで、何も見ないまま通らない）。
func verifyCommentsDoc(rendered renderer.Result, path string) error {
	if len(commentsDoc) != commentsLastLine || !rendered.NeedsMermaid || !rendered.NeedsKaTeX {
		return fmt.Errorf("%s が %d 行（%d 行を期待）、Mermaid %t、数式 %t", path, len(commentsDoc), commentsLastLine, rendered.NeedsMermaid, rendered.NeedsKaTeX)
	}
	return nil
}

// commentsConfig はページへ渡す入力。**期待する行と控えは渡さない。**
type commentsConfig struct {
	Comments   []commentAnchor    `json:"comments"`
	Selections []commentSelection `json:"selections"`
	Lines      []commentLine      `json:"lines"`
	State      commentStateInput  `json:"state"`
}

func commentsInput() commentsConfig {
	c := commentsConfig{Selections: commentSelections, Lines: commentLines, State: stateInput()}
	for _, p := range commentProbes {
		c.Comments = append(c.Comments, p.Comment)
	}
	return c
}

// commentsReport はページから返る事実（collectcomments.js と対になる）。
type commentsReport struct {
	Imported bool             `json:"imported"`
	Error    string           `json:"error"`
	Lines    int              `json:"lines"`  // 本文の行の目印の数
	Drawn    int              `json:"drawn"`  // 描けた数式と図の数
	Before   []commentsLocate `json:"before"` // 数式と図を描く前
	After    []commentsLocate `json:"after"`  // 描き終えた後
	GitHub   []commentsLocate `json:"gitHub"` // 描き終えた後、GitHub view の間だけの数式も描いたもの（4.219.0。BUG-158）

	Selections   []commentMade `json:"selections"`
	Anchors      []commentMade `json:"anchors"`
	CanHighlight bool          `json:"canHighlight"`
	Highlights   []markLayer   `json:"highlights"`
	Cleared      clearedMarks  `json:"cleared"` // 登録し直した後と、外した後（4.323.0。BUG-238）

	State commentStateReport `json:"state"` // 色と完了（commentstate.go。UT-839。4.187.0）
}

// markLayer は、CSS.highlights に登録された 1 つの名前（IMP-281, DSP-134）。
type markLayer struct {
	Name     string `json:"name"`
	Priority int    `json:"priority"` // 重なったときに、大きいほうが手前になる
	Size     int    `json:"size"`     // 塗る範囲の数
}

// clearedMarks は、前に登録した Highlight の範囲の数（UT-836 のケース 15〜17）。
type clearedMarks struct {
	Again []int `json:"again"` // 1 つだけの一覧で登録し直した後の、前の 10 個
	Fresh int   `json:"fresh"` // そのとき新しく塗られている範囲の数
	Gone  []int `json:"gone"`  // すべて外した後の、前の 10 個と、登録し直した 1 個
}

// commentsLocate は、Front Matter の見せ方 1 つでの結果（commentProbes と同じ並び）。
type commentsLocate struct {
	FrontMatter string          `json:"frontMatter"`
	Results     []commentResult `json:"results"`
}

type commentResult struct {
	Line  int    `json:"line"`
	Lost  bool   `json:"lost"`
	Text  string `json:"text"`  // 選んだ文字のコメントの、範囲の文字（空白を詰めたもの）
	Again string `json:"again"` // その範囲から作り直した控えの文字（4.219.0）
}

// commentMade は作った控えと、それを使って求め直した行。
type commentMade struct {
	Name    string         `json:"name"`
	Anchor  *commentAnchor `json:"anchor"`
	Located int            `json:"located"`
	Lost    bool           `json:"lost"`
}
