package renderer

import (
	"bytes"
	"encoding/base64"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// allowedElements は MD-072 が許可する要素。**ハードコードし、設定で緩めない。**
//
// 任意の第三者から受け取った Markdown を開くという利用形態を前提とした
// 必須の安全対策である（NFR-030）。ここにない要素は黙って取り除かれる。
//
// svg を**追加してはならない**。Alerts のアイコンは Go 側で出さず、
// フロントエンドが後処理で付与する（IMP-112, IMP-225）。
//
// strike は 4.74.0 で加えた（手書きの取り消し線として読む。IMP-124）。s / del と同じく残す。
var allowedElements = []string{
	"a", "b", "i", "strong", "em", "u", "s", "del", "strike", "ins", "mark", "small",
	"sub", "sup", "br", "hr", "p", "div", "span", "blockquote", "pre", "code",
	"kbd", "samp", "var",
	"h1", "h2", "h3", "h4", "h5", "h6",
	"ul", "ol", "li", "dl", "dt", "dd",
	"table", "thead", "tbody", "tfoot", "tr", "th", "td", "caption",
	"colgroup", "col",
	"img", "picture", "source",
	"details", "summary", "figure", "figcaption",
	"abbr", "cite", "q", "time", "ruby", "rt", "rp",
}

// ownClasses は本アプリと goldmark が出力するクラス名（IMP-116）。
//
// chroma のトークンクラスは数が多く更新もされるため、ここには並べず
// chroma.StandardTypes から組み立てる（classPattern）。
var ownClasses = []string{
	"code-block",
	"markdown-alert",
	"markdown-alert-title",
	"markdown-alert-(?:note|tip|important|warning|caution)",
	"math-inline",
	"math-block",
	"mermaid-source",
	"plantuml-source",
	"wavedrom-source",

	// goldmark の脚注拡張が出すクラス（MD-050）。
	"footnotes",
	"footnote-ref",
	"footnote-backref",

	// 画像ファイルの表示（IMP-128。4.75.0）。
	"image-file",

	// 生 HTML のブロックの前に置く行番号の目印（span。IMP-129。4.116.0）と、Front Matter の器（div。IMP-125。
	// 4.116.0）。行を包む line / cl は chroma のクラスとして通る（chroma.StandardTypes の Line / CodeLine）。
	"line-mark",
	"front-matter",
	"front-matter-table",
	"front-matter-source",

	// **文字色のクラス（md-color-red など）は入れない**。サニタイズの後の走査だけが、
	// 許可した style を書いた span に付ける（colorToClass。IMP-116）。
}

// Policy は MD-072 の許可リストを実装した bluemonday ポリシーを返す（IMP-116）。
//
// 変換パイプラインの最後段に固定で置き、迂回経路を作らない（AR-031）。
// html.WithUnsafe()（IMP-111）とこのサニタイズは対で意味を持つ。
// **片方だけを変更してはならない。**
func Policy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	p.AllowElements(allowedElements...)

	// URL は http / https / mailto と相対パス（#アンカー、/__local/ を含む）のみ。
	// javascript: や vbscript: は通らない（MD-072）。
	p.RequireParseableURLs(true)
	p.AllowRelativeURLs(true)
	p.AllowURLSchemes("http", "https", "mailto")

	// data: は画像に限って許可する（MD-072）。
	//
	// bluemonday の AllowDataURIImages は使わない。**あれは image/svg+xml も
	// 許可する。** MD-072 はインライン SVG を除去対象としており、data URI 経由で
	// SVG を持ち込めるのは同じ規定の抜け道になる。
	p.AllowURLSchemeWithCustomPolicy("data", allowDataImage)

	p.AllowAttrs("href", "title").OnElements("a")
	p.AllowAttrs("src", "alt", "title").OnElements("img")
	// abbr は title がなければ意味を持たない（MD-072 の許可要素）。
	// 値は平文であり、ツールチップとして表示されるだけである。
	p.AllowAttrs("title").OnElements("abbr")
	p.AllowAttrs("width", "height").Matching(regexp.MustCompile(`^[0-9]+$`)).OnElements("img")

	// 折りたたみを開いた状態で出す指定（MD-026, MD-072。BUG-081）。**details にだけ許す。** 値は見ない——HTML では、書いて
	// あれば値が "false" でも開く（GitHub も値を見ずに通す）。ontoggle などのイベントは、どの要素でも許可していない。
	p.AllowAttrs("open").OnElements("details")

	// クラスは許可した語の並びだけを通す。任意のクラス名は通さない。
	p.AllowAttrs("class").Matching(classPattern()).
		OnElements("a", "p", "div", "span", "pre", "code", "ol", "li", "sup")

	// 見出しアンカー（MD-021）と脚注の相互リンク（MD-050）に使う。
	p.AllowAttrs("id").Matching(regexp.MustCompile(`^\S+$`)).
		OnElements("h1", "h2", "h3", "h4", "h5", "h6", "li", "sup", "div")

	// Mermaid・PlantUML・WaveDrom の描画とコピーボタンが使う（IMP-115, IMP-119）。
	//
	// **data-puml-error を落としてはならない。** これが消えると、取り込み指令で
	// 拒んだブロックが描画対象と区別できなくなり、フロントエンドが外部を取りに
	// 行く図を処理系へ渡してしまう（MD-084, NFR-032）。
	p.AllowAttrs("data-lang", "data-mermaid", "data-source",
		"data-plantuml", "data-puml-error", "data-wavedrom").OnElements("div")

	// ```math のブロック数式の印（IMP-113。4.146.0）。GitHub view が下の余白を合わせるだけで、値は 1 だけを通す。
	p.AllowAttrs("data-fence").Matching(regexp.MustCompile(`^1$`)).OnElements("div")

	// Front Matter の器（IMP-125。4.116.0）。種類は yaml / toml、読めないときの行は数か空文字。
	// **hidden は許可しない**——表と原文を隠すのはフロントエンドであり（IMP-268）、許すと書き手が生 HTML で
	// 本文の一部を隠せる（検索に当たるのに見えない文字を作れる。UT-209 のケース 45）。
	p.AllowAttrs("data-format").Matching(regexp.MustCompile(`^(?:yaml|toml)$`)).OnElements("div")
	p.AllowAttrs("data-error").Matching(regexp.MustCompile(`^[0-9]*$`)).OnElements("div")

	// 表の桁揃え（MD-024）。style 属性を許可せずに済ませるため、goldmark には
	// align 属性で出力させている（IMP-111）。
	//
	// 生 HTML の寄せ（README でよく書かれる <p align="center"> など）にも、同じ 3 つの値だけを許す
	// （MD-072, IMP-116。BUG-041。4.105.0）。**値を 3 つの語に絞るため、style と違い、配置や大きさを
	// 変えて画面の要素（チェックボックス・セル）に重ねることには使えない。** 要素と値を広げない。
	p.AllowAttrs("align").Matching(alignPattern).
		OnElements("th", "td", "p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "img", "table",
			"tr", "thead", "tbody", "tfoot")

	// 表の属性は GitHub が通すものにそろえる（MD-072 の表。4.131.0）。**GFM の表には付かない**（Go が出す
	// のは align だけ）ため、並べ替え（FR-130）とセルの編集（FR-142）の「1 つのセルは 1 行 1 列」は崩れない。
	p.AllowAttrs("colspan").Matching(colspanPattern).OnElements("th", "td")
	p.AllowAttrs("rowspan").Matching(rowspanPattern).OnElements("th", "td")
	p.AllowAttrs("valign").Matching(valignPattern).
		OnElements("th", "td", "tr", "thead", "tbody", "tfoot")
	p.AllowAttrs("width", "height").Matching(tableSizePattern).OnElements("table", "th", "td")

	// タスクリスト（MD-022）のチェックボックス。**MD-072 の許可要素には input が
	// 含まれていない**が、含めないとタスクリストが描画されない。読み取り専用の
	// チェックボックスに限れば、スクリプトを伴わず操作もできない。
	//
	// bluemonday では属性を許可した要素がそのまま許可要素になるため、
	// allowedElements には足さず、例外をこの 1 か所に閉じ込めている。
	// type を持たない input や type="text" の input は通らない。
	//
	// **属性を 1 つでも許可した要素は、その属性だけで残る**（bluemonday v1.0.27）。
	// `<input disabled>` は type が落ちて文字の入力欄として残るため、type="checkbox"
	// を持たない input はサニタイズの後に取り除く（sanitizeAfter。IMP-116）。
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")

	// 編集・並べ替え・図の目印（IMP-120）。値の形を正規表現で縛り、要素を限る。
	//
	// **形を縛っても偽装は防げない**（書き手は同じ形を書ける）。防ぐのは変換ごとの
	// 鍵であり、照合はフロントエンドの refs.js と Go 側の EditSession が行う
	// （IMP-260, IMP-109）。形を縛るのは、目印以外の用途で属性を通さないためである。
	p.AllowAttrs("data-ref").Matching(editRefPattern).OnElements("input", "table", "th", "td")
	p.AllowAttrs("data-ref").Matching(blockRefPattern).OnElements("div")
	p.AllowAttrs("data-ref").Matching(textRefPattern).
		OnElements("p", "h1", "h2", "h3", "h4", "h5", "h6", "li")
	p.AllowAttrs("data-link").Matching(linkRefPattern).OnElements("a")

	// 行番号の目印（IMP-129。4.116.0）。付ける要素（IMP-129 の表）に限り、行は 1 以上の数（先頭に 0 を
	// 付けない）。偽装を防ぐのは鍵であり、形を縛る理由は data-ref と同じ。
	p.AllowAttrs("data-line").Matching(lineRefPattern).
		OnElements("p", "h1", "h2", "h3", "h4", "h5", "h6", "li", "hr", "thead", "tr", "div", "span")

	// 編集できないコードブロックの印（IMP-115, IMP-122。4.75.0）。値は 1 だけ、div に限る。
	p.AllowAttrs("data-locked").Matching(regexp.MustCompile(`^1$`)).OnElements("div")

	// 文字色（FR-147）。**span の color だけを、値が一覧の色（TextColors の Light）のときに限って
	// 通す**（MD-072, IMP-116。4.75.0）。color 以外の宣言を含む style は、サニタイズの前に
	// style ごと落としてある（dropUncoloredStyles）。残った style はサニタイズの後に
	// md-color-<名前> の class へ置き換える（colorToClass）。
	p.AllowStyles("color").MatchingHandler(isTextColorValue).OnElements("span")

	// 支援技術向けの役割。goldmark の脚注が出す doc-* だけを通す。
	p.AllowAttrs("role").Matching(regexp.MustCompile(`^doc-[a-z]+$`)).
		OnElements("a", "div", "li", "sup")

	return p
}

// 生 HTML の寄せと表の属性の値（MD-072 の表, IMP-116。4.131.0）。**値の範囲を絞るのは、極端な値で表の
// 組み立てを重くさせないためでもある。** 寄せの語は大文字と小文字を区別しない（GitHub と同じ）。
var (
	alignPattern     = regexp.MustCompile(`(?i)^(?:left|center|right)$`)
	valignPattern    = regexp.MustCompile(`(?i)^(?:top|middle|bottom|baseline)$`)
	colspanPattern   = regexp.MustCompile(`^(?:1000|[1-9][0-9]{0,2})$`) // 1〜1000
	rowspanPattern   = regexp.MustCompile(`^[0-9]{1,5}$`)               // 0（その区画の終わりまで）〜99999
	tableSizePattern = regexp.MustCompile(`^[0-9]{1,4}%?$`)             // img の width / height は数字だけ
)

// 目印の値の形（IMP-116, IMP-120）。数は符号なしの 10 進数だけを受け付ける
// （document.ParseRef も同じ形に揃える。UT-108 ケース 5）。
//
// 要素と種類の組み合わせを縛る（UT-209 のケース 31・32）: div はコードブロックと図
// （code / mermaid / plantuml / wavedrom。v1.2.0 で code と wavedrom を足した）と Front Matter の器
// （frontmatter。番号を持たない。4.116.0）、p / h1〜h6 / li は修飾の目印（text）。行番号の目印（data-line）は 1 以上の行（IMP-129）。
var (
	editRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:(?:task:[0-9]+|table:[0-9]+|cell:[0-9]+:[0-9]+:[0-9]+)$`)
	blockRefPattern = regexp.MustCompile(`^[0-9a-f]{16}:(?:(?:code|mermaid|plantuml|wavedrom):[0-9]+|frontmatter)$`)
	textRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:text:[0-9]+$`)
	linkRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:`)
	lineRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:[1-9][0-9]*$`)
)

// sanitizeAfter はサニタイズの後に、属性指定だけでは閉じ込められないものを直す
// （IMP-116, AR-053）。
//
//   - 生 HTML の id 属性に DocumentIDPrefix を付ける（既に付いている値には付けない）
//   - type="checkbox" を持たない input を取り除く
//   - span の style を外し、色なら class に md-color-<名前> を足す（colorToClass。FR-147）
//   - 生 HTML の img の src を、画像の記法と同じ規則で 1 回だけ書き換える（images。IMP-118。BUG-033）。
//     画像の記法から書き換えた URL は末尾の印を外すだけにする（rawImages.rewrite）
//
// **1 回の走査で行い、開始タグと自己終了タグの両方を見る。** bluemonday は
// `<div id="x"/>` を自己終了タグのまま出し、ブラウザはこれを開始タグとして扱う。
// 開始タグだけを見ると、接頭辞の無い id や入力欄が本文に残る（UT-219 ケース 13、
// UT-209 ケース 23）。
//
// **直さないトークンは Raw() のバイト列をそのまま書く。** 出力を変えない
// （ゴールデンテストに目印と接頭辞以外の差分を出さない。UT-214）。
//
// hasRawHTML が偽なら走査を省く。生 HTML が無ければ、出力の id と input はすべて
// 自分で出したものである（IMP-116。NFR-011）。**数を数えて省いてはならない**——
// bluemonday は object などを中身ごと捨てるため、id や `<input` の数は書き手が
// 合わせられる（UT-219 ケース 12、UT-209 ケース 24）。生 HTML の img も生 HTML が無ければ現れず、
// そのとき画像の記法の URL に印は付いていない（imageTransformer）。
func sanitizeAfter(sanitized []byte, hasRawHTML bool, images rawImages) []byte {
	if !hasRawHTML {
		return sanitized
	}

	var out bytes.Buffer
	out.Grow(len(sanitized) + 64)

	z := html.NewTokenizer(bytes.NewReader(sanitized))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			// 入力はメモリ上のバイト列であり、終わり（io.EOF）以外では止まらない。
			break
		}

		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			raw := z.Raw()
			if tt == html.TextToken && images.mark != "" {
				// 中身を文字として読む要素（textarea / xmp など）の中の画像の記法は img のタグにならず、
				// 書き換えた URL ごと文字のトークンになる（v1.0.0 から同じ）。**印はここにも残さない**
				// （IMP-118。UT-210 のケース 18。4.108.0）——残すと、描くたびに変わる乱数が本文に出る。
				// 印は変換ごとの乱数で書き手は書けないため、取り除いて困る文字は無い。
				raw = bytes.ReplaceAll(raw, []byte(images.mark), nil)
			}
			out.Write(raw)
			continue
		}

		// Raw() は次の Next() で無効になるため、Token() を取る前に写しておく。
		raw := append([]byte(nil), z.Raw()...)
		tok := z.Token()

		if tok.Data == "input" && !isCheckboxInput(tok) {
			// 文字の入力欄として本文に出さない。input は空要素であり、
			// 対になる終了タグは無い。
			continue
		}

		// 書き換えは同じタグに重なりうる（id と style を持つ span、id を持つ img）。すべて当ててから
		// 組み立て直す。
		prefixed := prefixRawID(&tok)
		colored := colorToClass(&tok)
		image := imgUnchanged
		if images.on && tok.Data == "img" {
			image = images.rewrite(&tok)
		}
		if !prefixed && !colored {
			switch image {
			case imgUnchanged:
				out.Write(raw)
				continue
			case imgMarked:
				// 印を外すだけなら、Raw() から印を取り除いて書く（ほかのバイトを変えない。UT-214）。
				// 印は乱数の英数字で、エスケープされず src の値にそのまま現れる。
				out.Write(bytes.ReplaceAll(raw, []byte(images.mark), nil))
				continue
			}
		}
		// 組み立て直すタグだけ、属性値を HTML の属性値としてエスケープし直す
		// （Token.String が行う）。トークンの種類（末尾の /> の有無）は保つ。
		out.WriteString(tok.String())
	}

	return out.Bytes()
}

// isCheckboxInput は input のトークンが type="checkbox" を持つかを返す。
// サニタイズを通った後の値であり、type は checkbox 以外が既に落ちている。
func isCheckboxInput(tok html.Token) bool {
	for _, a := range tok.Attr {
		if a.Key == "type" && a.Val == "checkbox" {
			return true
		}
	}
	return false
}

// prefixRawID は id 属性が DocumentIDPrefix で始まらなければ付け、書き換えたかを返す。
//
// **「既に付いている値には付けない」はこの走査に必須の規則である。** 見出しと
// 脚注の id は出力の時点で接頭辞が付いており（IMP-117, IMP-111）、付け直すと
// 二重になる。
func prefixRawID(tok *html.Token) bool {
	changed := false
	for i, a := range tok.Attr {
		if a.Key == "id" && !strings.HasPrefix(a.Val, DocumentIDPrefix) {
			tok.Attr[i].Val = DocumentIDPrefix + a.Val
			changed = true
		}
	}
	return changed
}

// hasRawHTMLKey は、構文木に生 HTML があったかを parser.Context へ置く鍵。
var hasRawHTMLKey = parser.NewContextKey()

// rawHTMLTransformer は構文木に生 HTML（HTMLBlock / RawHTML）があるかを調べ、
// Context に置く（sanitizeAfter の走査を省いてよいかの判断。IMP-116）。
type rawHTMLTransformer struct{}

func (rawHTMLTransformer) Transform(doc *ast.Document, _ text.Reader, pc parser.Context) {
	found := false
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.Kind() {
		case ast.KindHTMLBlock, ast.KindRawHTML:
			found = true
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	pc.Set(hasRawHTMLKey, found)
}

// classPattern は class 属性に許可する値の正規表現を組み立てる（IMP-116）。
//
// クラスは空白区切りで複数指定できるため、許可した語の並びとして検査する。
// chroma のトークンクラス（`k` `s2` `nf` など）は接頭辞を持たず、数も多い。
// 値を書き写すと chroma の更新で取りこぼし、コードが無色になる。そのため
// chroma.StandardTypes から組み立て、一覧の維持を不要にしている。
func classPattern() *regexp.Regexp {
	words := make([]string, len(ownClasses))
	copy(words, ownClasses)

	var chromaClasses []string
	for _, cls := range chroma.StandardTypes {
		if cls != "" {
			chromaClasses = append(chromaClasses, regexp.QuoteMeta(cls))
		}
	}
	sort.Strings(chromaClasses) // 生成結果を実行ごとに変えない
	words = append(words, chromaClasses...)

	word := "(?:" + strings.Join(words, "|") + ")"
	return regexp.MustCompile("^" + word + "(?: " + word + ")*$")
}

// dataImagePrefix は data: URL のうち許可する種別（MD-072）。
// **svg+xml を加えてはならない。** 生 HTML の svg を除去している意味がなくなる。
var dataImagePrefix = regexp.MustCompile(`^image/(?:gif|jpeg|png|webp);base64,`)

// allowDataImage は data: URL が許可された画像かどうかを判定する。
//
// 種別の申告を信じるだけでなく base64 として復号できることも確かめる。
// 復号できない値は画像として読めず、置いておく理由がない。
func allowDataImage(u *url.URL) bool {
	if u.RawQuery != "" || u.Fragment != "" {
		return false
	}

	prefix := dataImagePrefix.FindString(u.Opaque)
	if prefix == "" {
		return false
	}

	_, err := base64.StdEncoding.DecodeString(u.Opaque[len(prefix):])
	return err == nil
}
