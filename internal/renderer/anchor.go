package renderer

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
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
	// 生 HTML の見出しがあれば、合わせて文書の順に番号を付けるため、ここでは印を入れるだけにする（rawheading.go。BUG-139）。
	var marks *headingMarks
	if raw, _ := pc.Get(hasRawHeadingKey).(bool); raw {
		marks = newHeadingMarks()
		pc.Set(headingMarksKey, marks)
	}

	// ast.Walk はここでは失敗しない。walker がエラーを返さないため。
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}

		plain, slugSource := headingText(h, source)
		if marks != nil {
			if !containsRawHeading(h, source) { // `## <h3>A</h3>` の中身は、内側の見出しのもの（ブラウザは外側をそこで閉じる）
				h.SetAttributeString("id", []byte(marks.id(len(headings))))
				marks.slugs = append(marks.slugs, slugSource)
				headings = append(headings, Heading{Level: h.Level, Text: plain})
			}
			return ast.WalkSkipChildren, nil
		}

		// 重複の判定と連番はスラッグで行い、接頭辞は id 属性へ書くときに
		// ここ 1 か所で付ける（IMP-117 の 6）。Slug の中で付けると UT-202 が
		// 見ているスラッグそのものが変わり、2 か所で付けると二重になる。
		// **スラッグが接頭辞で始まっていても必ず付ける**（`## user-content-foo`）。
		// 「二重に付けない」は生 HTML の id だけの規則である（IMP-116）。
		var id string
		if slug := s.Slug(slugSource); slug != "" {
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

// lineBreakTag は、生 HTML の改行のタグ。
var lineBreakTag = regexp.MustCompile(`(?i)^<br[\s/>]`)

// headingText は見出しからインライン記法を除いた文字を組み立てる（IMP-117 の 1）。
// plain は Heading.Text（アウトライン）に、slug はスラッグの元に使う。
//
// 強調・リンク・コードスパンは、いずれも内側に文字列ノードを持つため、
// それらを拾えば記法だけが落ちる。自動リンクは子を持たないため、
// 表示されるラベルを直接取る。**生 HTML のタグ（RawHTML）は拾わない**ため、
// `<del>` や文字色の `<span>` を付けても中の文字だけが残る（MD-021 の 1。修飾
// （FR-146, FR-147）でアンカーが変わらない。UT-202 のケース 14）。
//
// **エスケープと文字参照は解く**（MD-021 の 1。`## A &amp; B` は plain が `A & B`、スラッグが
// `a--b`。`## a\*b` は plain が `a*b`。UT-202 のケース 15、UT-203 のケース 8）。goldmark の文字の
// ノードは、どちらも書かれたとおりの綴りで持ち、描画のときに解く（実測）。解かずに使うと、
// アウトラインに `&amp;` や `\*` が出て、スラッグも `a-amp-b` になり GitHub と食い違う。
// 解き方は見える文字（IMP-123）と同じ decodeText である。
// **インラインコードの中は解かない**（“ `&amp;` “ は文字どおり `&amp;` と表示される）。
//
// **2 つの文字が違うのは次の 4 つだけ**（4.199.0。BUG-138。slug は GitHub の公開ファイルで確かめた）。画像の
// 代替テキスト（HTML で書いた `<img alt="…">` も。4.215.0。BUG-154）は plain にだけ入り、それも**ほかに文字が無いとき
// だけ**（outlineText）。脚注の番号は slug にだけ入る。絵文字のショートコードは、plain には絵文字の字、slug には
// 名前が入る。行の改行（`<br>` を含む）は、plain では画面と同じく区切りとして半角空白 1 つ、slug では何も残さない
// （4.201.0。BUG-140）。
//
// **文字で出すタグ（tagfilter の 9 つ。MD-072）は、画面に出るタグの文字を両方に入れる**（4.299.0。BUG-222）。生 HTML の
// 見出し（rawheading.go）は出来上がった HTML から文字を集めるので、初めから入っている。
//
// 画像の代替テキストの中は、`alt` 属性に出る文字と同じにする。goldmark は、画像の記法の中の数式と生 HTML のタグを
// `alt` に書かないので、どちらにも入れない。
func headingText(n ast.Node, source []byte) (plain, slug string) {
	var words, all, s strings.Builder // words は代替テキストを除いた文字、all は代替テキストも入れた文字
	images := 0                       // いま中にいる画像の数。0 でなければ、文字は代替テキスト

	show := func(text string) {
		all.WriteString(text)
		if images == 0 {
			words.WriteString(text)
		}
	}
	write := func(text string) {
		show(text)
		if images == 0 {
			s.WriteString(text)
		}
	}

	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, ok := c.(*ast.Image); ok {
			if entering {
				images++
			} else {
				images--
			}
			return ast.WalkContinue, nil
		}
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
					write(strings.ReplaceAll(string(tv.Segment.Value(source)), "\n", " "))
				case *ast.String:
					write(string(tv.Value))
				}
			}
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			if v.IsRaw() { // 裸の URL の中（IMP-138）。綴りのまま表示される
				write(string(v.Segment.Value(source)))
			} else {
				write(decodedString(v.Segment.Value(source)))
			}
			if v.SoftLineBreak() || v.HardLineBreak() {
				show(" ")
			}
		case *ast.String:
			write(string(v.Value))
		case *ast.RawHTML:
			raw := v.Segments.Value(source)
			switch {
			case lineBreakTag.Match(raw):
				show(" ")
			case images > 0: // 代替テキストには、生 HTML のタグを書かない
			case isFilteredTag(raw, 0):
				write(filteredTagText(raw))
			default:
				all.WriteString(rawImageAlt(raw))
			}
		case *ast.AutoLink:
			write(string(v.Label(source)))
		case *shortcode: // 画像の代替テキストの中には無い（文字のまま。IMP-147）
			show(v.emoji)
			s.WriteString(v.name)
		case *mathInline:
			if images == 0 {
				write(strings.ReplaceAll(string(v.tex(source)), "\n", " ")) // 下線の見出しでは、行をまたぐことがある（BUG-145）
			}
		case *extast.FootnoteLink:
			if images == 0 {
				s.WriteString(strconv.Itoa(v.Index))
			}
		}
		return ast.WalkContinue, nil
	})

	return outlineText(words.String(), all.String()), s.String()
}

// outlineText は、アウトラインに出す見出しの文字を決める（FR-040。4.215.0。BUG-154）。words は画像の代替テキストを除いた
// 文字、all は入れた文字。**代替テキストは、ほかに文字が無いときだけ出す**——文字に並べた画像は飾りのことが多く、
// `14.1<img alt="Spacer">An overview` が `14.1SpacerAn overview` になる。Markdown と生 HTML のどの見出しにも使う。
func outlineText(words, all string) string {
	if strings.TrimSpace(words) == "" {
		words = all
	}
	return collapseSpace(words)
}

// rawImageAlt は、生 HTML のタグ 1 つが画像なら、その代替テキストを返す（IMP-117 の 1。4.215.0。BUG-154）。
// 画像でなければ空。画像と読むのは、本文に画像として出るもの（`<img>` と、`src` のある `<image>`。readImageAlias）だけ。
func rawImageAlt(raw []byte) string {
	z := html.NewTokenizer(bytes.NewReader(raw))
	z.Next()
	tok := z.Token() // 閉じのタグと注釈は、属性を持たないので空になる
	readImageAlias(&tok)
	if tok.Data != "img" {
		return ""
	}
	for _, a := range tok.Attr {
		if a.Key == "alt" {
			return a.Val
		}
	}
	return ""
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
// **連続する空白をまとめず、前後の空白も落とさない。** 半角空白 1 つにつきハイフンを 1 つ書く
// （MD-021 の 3）。記号を除いた跡に空白が並ぶことがあり——`要求 → 実装` は
// `→` を落とすと空白が 2 つ並ぶ——まとめると GitHub と違うアンカーになる。
// 本仕様書 90 章の `#903-正引き要求--実装表示` がまさにこれに当たる。
// 前後に残るのは、見出しの中の画像の隣の空白である（`![logo](a.png) Bar` は `-bar`）。
//
// **「非 ASCII なら残す」と書かない**（MD-021 の 4）。全角の括弧・中黒・
// 矢印まで残り、やはり GitHub と食い違う。Unicode の分類で見る。
func slugify(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	// İ（U+0130）の小文字は i と点（U+0307）の 2 文字（MD-021 の 2）。unicode.ToLower は 1 文字の i にする。
	for _, r := range strings.ReplaceAll(s, "İ", "i\u0307") {
		switch r = unicode.ToLower(r); {
		case r == ' ':
			b.WriteByte('-')

		case isSlugRune(r):
			b.WriteRune(r)

		default:
			// MD-021 の 3・4。記号・句読点と、半角空白のほかの空白（全角空白・タブなど）は取り除く。
		}
	}

	return b.String()
}

// isSlugRune はスラッグに残す文字かどうかを返す（MD-021 の 4。4.199.0。BUG-138）。
//
// 日本語の仮名・漢字は「文字」に当たるため残り、`（` `）` `・` `、` `。`
// `→` のような全角の記号・句読点は当たらないため落ちる。**結合文字（M）を落とさない**——
// 異体字セレクタ（`⚠️`）や、タイ語・ヒンディー語の母音がこれに当たる。Nl は `Ⅰ` と `〇`、
// Other_Alphabetic は `Ⓐ`、Pc は `_` と `＿`、Join_Control は絵文字とペルシア語をつなぐ見えない文字。
func isSlugRune(r rune) bool {
	return r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r) ||
		unicode.In(r, unicode.M, unicode.Nl, unicode.Pc, unicode.Other_Alphabetic, unicode.Join_Control)
}
