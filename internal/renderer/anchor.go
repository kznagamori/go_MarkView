package renderer

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// headingsKey は変換 1 回分の見出し一覧を parser.Context へ置くための鍵。
//
// Renderer は複数のゴルーチンから同時に使われる（IMP-024）。AST 変換器
// そのものは状態を持たせず、結果は Render ごとに作る Context 側へ置く。
// 変換器にスライスを持たせると、同時に走る変換どうしが干渉する。
var headingsKey = parser.NewContextKey()

// DocumentIDPrefix は文書から生まれる id に付ける接頭辞（AR-053, IMP-117, IMP-111）。
//
// 見出し・脚注・生 HTML の id をこれで始め、画面（index.html）と同梱資産の id と
// 名前空間を分ける。付けないと、`## Tooltip` のような見出しが画面の要素を乗っ取る
// （BUG-011）。GitHub と同じ接頭辞である。
const DocumentIDPrefix = "user-content-"

// headingTransformer は見出しへ ID を付与し、一覧を集める（IMP-117, FR-040）。
//
// goldmark の parser.WithAutoHeadingID() は使わない。GitHub 互換のスラッグ
// 規則（MD-021）と生成結果が異なり、GitHub の README に書かれた `#見出し`
// 形式のリンクが MarkView で外れてしまうためである（IMP-111）。
type headingTransformer struct{}

// Transform は parser.ASTTransformer を満たす。
func (headingTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	source := reader.Source()
	s := newSlugger()
	// 空スライスへの変換は Render が行う（UT-203 ケース 5）。ここでは追加した分だけを持つ。
	var headings []Heading

	// ast.Walk はここでは失敗しない。walker がエラーを返さないため。
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}

		plain := plainText(h, source)

		// 重複の判定と連番はスラッグで行い、接頭辞は id 属性へ書くときに
		// ここ 1 か所で付ける（IMP-117 の 6）。Slug の中で付けると UT-202 が
		// 見ているスラッグそのものが変わり、2 か所で付けると二重になる。
		// **スラッグが接頭辞で始まっていても必ず付ける**（`## user-content-foo`）。
		// 「二重に付けない」は生 HTML の id だけの規則である（IMP-116）。
		var id string
		if slug := s.Slug(plain); slug != "" {
			id = DocumentIDPrefix + slug
			h.SetAttributeString("id", []byte(id))
		}
		// スラッグが空なら id 属性も Heading.ID も空にする。接頭辞だけの
		// `user-content-` を並べない（IMP-117 の 6、UT-219 ケース 10）。
		headings = append(headings, Heading{Level: h.Level, Text: plain, ID: id})

		// 見出しの中に見出しは現れない。子を辿る必要はない。
		return ast.WalkSkipChildren, nil
	})

	pc.Set(headingsKey, headings)
}

// plainText はノードからインライン記法を除いたプレーンテキストを組み立てる
// （IMP-117 の 1）。得られた文字列は Heading.Text とスラッグの両方に使う。
//
// 強調・リンク・コードスパンは、いずれも内側に文字列ノードを持つため、
// それらを拾えば記法だけが落ちる。自動リンクは子を持たないため、
// 表示されるラベルを直接取る。**生 HTML のタグ（RawHTML）は拾わない**ため、
// `<del>` や文字色の `<span>` を付けても中の文字だけが残る（MD-021 の 1。修飾
// （FR-146, FR-147）でアンカーが変わらない。UT-202 のケース 14）。
//
// **エスケープと文字参照は解く**（MD-021 の 1。`## A &amp; B` は Text が `A & B`、スラッグが
// `a--b`。`## a\*b` は Text が `a*b`。UT-202 のケース 15、UT-203 のケース 8）。goldmark の文字の
// ノードは、どちらも書かれたとおりの綴りで持ち、描画のときに解く（実測）。解かずに使うと、
// アウトラインに `&amp;` や `\*` が出て、スラッグも `a-amp-b` になり GitHub と食い違う。
// 解き方は見える文字（IMP-123）と同じ decodeText である。
// **インラインコードの中は解かない**（“ `&amp;` “ は文字どおり `&amp;` と表示される）。
func plainText(n ast.Node, source []byte) string {
	var b strings.Builder

	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := c.(type) {
		case *ast.CodeSpan:
			// 中の文字は書かれたとおりに表示される。文字参照を解かない。行の改行は半角空白 1 つにする
			// （CommonMark のコードスパン。変換器が code の中に書く文字と同じ。見える文字の addRaw と
			// 同じ。4.86.0。独立したレビューの指摘——改行のまま残していた）。
			for t := v.FirstChild(); t != nil; t = t.NextSibling() {
				switch tv := t.(type) {
				case *ast.Text:
					b.WriteString(strings.ReplaceAll(string(tv.Segment.Value(source)), "\n", " "))
				case *ast.String:
					b.Write(tv.Value)
				}
			}
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			if v.IsRaw() { // 裸の URL の中（IMP-138）。綴りのまま表示される
				b.Write(v.Segment.Value(source))
			} else {
				b.WriteString(decodedString(v.Segment.Value(source)))
			}
		case *ast.String:
			b.Write(v.Value)
		case *ast.AutoLink:
			b.Write(v.Label(source))
		}
		return ast.WalkContinue, nil
	})

	return b.String()
}

// slugger は 1 文書分の見出しアンカーを生成する（IMP-117）。
//
// 重複の連番は文書ごとに数え直す必要があるため、Renderer ではなく
// 変換 1 回ごとに作る。
type slugger struct {
	used map[string]int
}

func newSlugger() *slugger {
	return &slugger{used: make(map[string]int)}
}

// Slug は GitHub 互換のアンカー文字列を返す（MD-021）。
//
// 同じ slugger の中で重複した場合、2 つ目以降に -1, -2 … を付ける。
// 規則を適用して何も残らない見出し（空、記号のみ）にはアンカーを与えず、
// 空文字を返す。連番も付けない。id="" や id="-1" は利用者が辿れる
// アンカーにならず、UT-202 ケース 10 が許す「空文字」に寄せている。
func (s *slugger) Slug(text string) string {
	base := slugify(text)
	if base == "" {
		return ""
	}

	n := s.used[base]
	s.used[base] = n + 1
	if n == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, n)
}

// slugify は MD-021 の 2〜4 を適用する。
//
// **連続する空白をまとめない。** 空白 1 つにつきハイフンを 1 つ書く
// （MD-021 の 3）。記号を除いた跡に空白が並ぶことがあり——`要求 → 実装` は
// `→` を落とすと空白が 2 つ並ぶ——まとめると GitHub と違うアンカーになる。
// 本仕様書 90 章の `#903-正引き要求--実装表示` がまさにこれに当たる。
//
// **「非 ASCII なら残す」と書かない**（MD-021 の 4）。全角の括弧・中黒・
// 矢印まで残り、やはり GitHub と食い違う。Unicode の「文字」「数字」で見る。
func slugify(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	// 前後の空白は先に落とす（MD-021 の 3）。GitHub の見出しリンクに
	// 前後のハイフンは現れない。
	for _, r := range strings.TrimSpace(strings.ToLower(s)) {
		switch {
		case unicode.IsSpace(r):
			b.WriteByte('-')

		case isSlugRune(r):
			b.WriteRune(r)

		default:
			// MD-021 の 4。記号・句読点は取り除く。
		}
	}

	return b.String()
}

// isSlugRune はスラッグに残す文字かどうかを返す（MD-021 の 4）。
//
// 日本語の仮名・漢字は IsLetter に当たるため残り、`（` `）` `・` `、` `。`
// `→` のような全角の記号・句読点は当たらないため落ちる。
func isSlugRune(r rune) bool {
	return isASCIIAlnum(r) || r == '-' || r == '_' ||
		unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isASCIIAlnum は ASCII の英数字かどうかを返す。
// 呼び出し時点で小文字化されているが、規則そのものは大文字も含めて書く。
func isASCIIAlnum(r rune) bool {
	return ('0' <= r && r <= '9') || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z')
}
