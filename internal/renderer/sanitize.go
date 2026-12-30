package renderer

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark/parser"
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
//
// section は 4.270.0 で加えた（BUG-197）。GitHub が残すので、落とすと、id へのリンクが移れず、文書の終わりの余白と画像の包み
// （wrapRootImages）が GitHub と違う。header・footer・nav・article・aside・main・center などは、GitHub も落とすので加えない。
//
// tt は 4.279.0 で加えた（BUG-205）。GitHub が残し、code と同じ見た目で出す。中の文字の扱いは code と違う（skipTags）。
var allowedElements = []string{
	"a", "b", "i", "strong", "em", "u", "s", "del", "strike", "ins", "mark", "small",
	"sub", "sup", "br", "hr", "p", "div", "span", "blockquote", "pre", "code",
	"kbd", "samp", "tt", "var",
	"h1", "h2", "h3", "h4", "h5", "h6",
	"ul", "ol", "li", "dl", "dt", "dd",
	// caption は 4.160.0 で外した（GitHub と同じくタグを落とし、中の文字はブラウザが表の前へ出す。MD-072。BUG-085）
	"table", "thead", "tbody", "tfoot", "tr", "th", "td",
	"colgroup", "col",
	"img", "picture", "source",
	"details", "summary", "section", "figure", "figcaption",
	"abbr", "cite", "q", "time", "ruby", "rt", "rp",
}

// alignTextElements は align を文字の寄せとして通す要素（MD-072, IMP-116。値は alignTextPattern）。
//
// ブラウザは、どの要素の align も文字の寄せとして扱い、中の段落や見出しに受け継ぐ。`<strong align="center">` で段落を
// 囲んだ README が GitHub で中央に寄るのは、このためである。4.211.0 までは 1 行目だけで、中央に寄らなかった（BUG-151）。
//
// 入れていないもの: 自前の規則を持つ img・table、文字を寄せない hr・br・col・colgroup・picture・source、GitHub がタグごと
// 落とす u・small・cite・abbr・time・figure・figcaption。
var alignTextElements = []string{
	"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "th", "td", "tr", "thead", "tbody", "tfoot",
	"a", "b", "i", "strong", "em", "s", "del", "strike", "ins", "mark", "sub", "sup", "span", "code", "kbd", "samp", "tt", "var", "q",
	"ruby", "rt", "rp", "blockquote", "pre", "ul", "ol", "li", "dl", "dt", "dd", "details", "summary", "section",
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

	// 脚注の体裁のクラス（MD-050）。**印の付いた名前だけを通す**——書き手が書いた footnotes などは落とす
	// （footnoteclass.go。4.251.0。BUG-179）。
	footnoteMark + "footnotes",
	footnoteMark + "footnote-ref",
	footnoteMark + "footnote-backref",

	// 画像ファイルの表示（IMP-128。4.75.0）。
	"image-file",

	// 生 HTML のブロックの前に置く行番号の目印（span。IMP-129。4.116.0）と、Front Matter の器（div。IMP-125。
	// 4.116.0）。行を包む line / cl は chroma のクラスとして通る（chroma.StandardTypes の Line / CodeLine）。
	"line-mark",
	"front-matter",
	"front-matter-table",
	"front-matter-source",
	"front-matter-body", // TOML の原文を本文として描いたもの（IMP-125。4.160.0。BUG-092）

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

	// 許さない要素のうち、bluemonday が既定で中身ごと飛ばす要素の、中身を残す（MD-072, IMP-116。4.160.0。BUG-084）。
	// 飛ばすと、閉じのタグが無いときに文書の終わりまで消える（frame は閉じを持たないので必ず消えた）。noscript は
	// 書き出すときに名前を読み替えてある（IMP-111）。iframe・noembed・noframes・script・style・title は tagfilter で
	// タグにならず届かないが、飛ばす扱いを残す（万一届いても中身を出さない）。
	p.AllowElementsContent("frame", "frameset", "noscript", "nostyle", "object")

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

	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("src", "alt").OnElements("img")
	p.AllowAttrs("width", "height").Matching(imgSizePattern).OnElements("img")

	// <picture> の出し分け（MD-072。4.171.0。BUG-100）。**srcset の URL は bluemonday が見ない**（v1.0.27 が見るのは src だけ）
	// ので、サニタイズの後の走査で候補を 1 つずつ組み立て直す（rawImages.rewriteSource）。img の srcset は許さない。
	p.AllowAttrs("media").Matching(sourceMediaPattern).OnElements("source")
	p.AllowAttrs("type").Matching(sourceTypePattern).OnElements("source")
	p.AllowAttrs("srcset").OnElements("source")

	// どの要素にも許す属性（MD-072 の「表の外の属性」。4.160.0。BUG-085・BUG-086）。title の値は平文で、ツールチップに
	// 出るだけである（4.159.0 までは a・img・abbr だけ。abbr は title がなければ意味を持たない）。id は見出しのアンカーと
	// 脚注の相互リンクにも使い、サニタイズの後の走査で user-content- を付ける（AR-053。4.159.0 までは h1〜h6・li・sup・div
	// だけ）。a の name も同じ（GitHub と同じ）。
	p.AllowAttrs("title").Globally()
	p.AllowAttrs("id").Matching(idPattern).Globally()
	p.AllowAttrs("name").Matching(idPattern).OnElements("a")
	p.AllowAttrs("dir").Matching(dirPattern).Globally()
	p.AllowAttrs("lang").Matching(langPattern).Globally()

	// 番号付きリストの番号と書き方（MD-022, MD-072。4.160.0。BUG-085）。**Markdown の `3.` で始まるリストも、goldmark が
	// 出す start で振る**（4.159.0 までは落としており、1 から振っていた）。
	p.AllowAttrs("start").Matching(listNumberPattern).OnElements("ol")
	p.AllowAttrs("value").Matching(listNumberPattern).OnElements("li")
	p.AllowAttrs("type").Matching(olTypePattern).OnElements("ol")
	p.AllowAttrs("type").Matching(ulTypePattern).OnElements("ul")

	// GitHub が通して見た目が変わる、そのほかの属性（MD-072 の表。4.160.0。BUG-085）。hspace と hr の width は、本文ペインを
	// 大きく広げさせないよう値を絞る（GitHub は絞らない）。nowrap は値を見ない（書いてあれば効く）。
	p.AllowAttrs("hspace").Matching(hspacePattern).OnElements("img")
	p.AllowAttrs("width").Matching(hrWidthPattern).OnElements("hr")
	p.AllowAttrs("clear").Matching(clearPattern).OnElements("br")
	p.AllowAttrs("nowrap").OnElements("th", "td")
	p.AllowAttrs("frame").Matching(framePattern).OnElements("table")
	p.AllowAttrs("rules").Matching(rulesPattern).OnElements("table")

	// 折りたたみを開いた状態で出す指定（MD-026, MD-072。BUG-081）。**details にだけ許す。** 値は見ない——HTML では、書いて
	// あれば値が "false" でも開く（GitHub も値を見ずに通す）。ontoggle などのイベントは、どの要素でも許可していない。
	p.AllowAttrs("open").OnElements("details")

	// クラスは許可した語の並びだけを通す。任意のクラス名は通さない。
	p.AllowAttrs("class").Matching(classPattern()).
		OnElements("a", "p", "div", "span", "pre", "code", "ol", "li", "sup")

	// Mermaid・PlantUML・WaveDrom の描画とコピーボタンが使う（IMP-115, IMP-119）。
	//
	// **data-puml-error を落としてはならない。** これが消えると、取り込み指令で
	// 拒んだブロックが描画対象と区別できなくなり、フロントエンドが外部を取りに
	// 行く図を処理系へ渡してしまう（MD-084, NFR-032）。
	p.AllowAttrs("data-lang", "data-mermaid", "data-source",
		"data-plantuml", "data-puml-error", "data-wavedrom").OnElements("div")

	// ```math のブロック数式の印（IMP-113。4.146.0）。GitHub view が下の余白を合わせるだけで、値は 1 だけを通す。
	p.AllowAttrs("data-fence").Matching(regexp.MustCompile(`^1$`)).OnElements("div")
	// 段落の中で独立した行に描く $$…$$ の印（IMP-113。4.206.0。BUG-145）。これも見た目にしか効かない。
	p.AllowAttrs(attrDataDisplay).Matching(regexp.MustCompile(`^(?:block|default)$`)).OnElements("span", "div")

	// Front Matter の器（IMP-125。4.116.0）。種類は yaml / toml、読めないときの行は数か空文字。
	// **hidden は許可しない**——表と原文を隠すのはフロントエンドであり（IMP-268）、許すと書き手が生 HTML で
	// 本文の一部を隠せる（検索に当たるのに見えない文字を作れる。UT-209 のケース 45）。
	p.AllowAttrs("data-format").Matching(regexp.MustCompile(`^(?:yaml|toml)$`)).OnElements("div")
	p.AllowAttrs("data-error").Matching(regexp.MustCompile(`^[0-9]*$`)).OnElements("div")
	// 別名を使った YAML の Front Matter の印（IMP-125。4.160.0。BUG-092）。GitHub view の見せ方を決めるのはフロントエンド。
	p.AllowAttrs("data-alias").Matching(regexp.MustCompile(`^1$`)).OnElements("div")
	// GitHub の読み手だけが断るエスケープの位置（行:桁。IMP-125。4.259.0。BUG-187）。文言は frontmatter.js が作る。
	p.AllowAttrs("data-escape").Matching(regexp.MustCompile(`^[1-9][0-9]*:[1-9][0-9]*$`)).OnElements("div")
	// 読めない YAML に GitHub が書く原因の語（IMP-125。4.282.0。BUG-207）。鍵の合う器のものだけを、textContent で出す（IMP-268）。
	p.AllowAttrs("data-problem").Matching(yamlProblemPattern).OnElements("div")
	p.AllowAttrs("data-tail").Matching(regexp.MustCompile(`^[1-9][0-9]{0,3}$`)).OnElements("div")

	// 表の桁揃え（MD-024）。style 属性を許可せずに済ませるため、goldmark には
	// align 属性で出力させている（IMP-111）。
	//
	// 生 HTML の寄せ（README でよく書かれる <p align="center"> など）にも、同じ 3 つの値だけを許す
	// （MD-072, IMP-116。BUG-041。4.105.0）。**値を 3 つの語に絞るため、style と違い、配置や大きさを
	// 変えて画面の要素（チェックボックス・セル）に重ねることには使えない。** 値を縛らずに広げない。
	//
	// 4.160.0 で値を足した（GitHub と同じ。BUG-085）: 文字の並ぶ要素と表のセル・行・区画には justify、img には文字との縦の
	// 位置。table は 3 つのまま。**1 つの要素に align の規則を 2 つ書かない**（どちらかに合えば通るため、値の縛りが緩む）。
	//
	// 4.212.0 で、文字を持つほかの要素（alignTextElements）と値の middle も通した（GitHub と同じ。BUG-151）。
	p.AllowAttrs("align").Matching(alignTextPattern).OnElements(alignTextElements...)
	p.AllowAttrs("align").Matching(alignPattern).OnElements("table")
	p.AllowAttrs("align").Matching(alignImgPattern).OnElements("img")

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
	p.AllowAttrs("data-link", attrDataNoLinkGitHub).Matching(linkRefPattern).OnElements("a")
	// GitHub view の間だけ使うもの（裸の URL の広い範囲。IMP-138。文字のまま出す数式。IMP-146。
	// Front Matter の数式。IMP-125）
	p.AllowAttrs(attrDataLinkGitHub, attrDataMathOnlyGitHub).Matching(linkRefPattern).OnElements("span")
	p.AllowAttrs(attrDataMathGitHub, attrDataTeXGitHub).Matching(linkRefPattern).OnElements("span", "div")

	// 行番号の目印（IMP-129。4.116.0）。付ける要素（IMP-129 の表）に限り、行は 1 以上の数（先頭に 0 を
	// 付けない）。偽装を防ぐのは鍵であり、形を縛る理由は data-ref と同じ。
	p.AllowAttrs("data-line").Matching(lineRefPattern).
		OnElements("p", "h1", "h2", "h3", "h4", "h5", "h6", "li", "hr", "thead", "tr", "div", "span")

	// 編集できないコードブロックの印（IMP-115, IMP-122。4.75.0）。値は 1 だけ、div に限る。
	p.AllowAttrs("data-locked").Matching(regexp.MustCompile(`^1$`)).OnElements("div")

	// 文字色（FR-147）。**span の color だけを、値が一覧の色（TextColors の Light）のときに限って
	// 通す**（MD-072, IMP-116。4.75.0）。color 以外の宣言を含む style は、サニタイズの前に
	// style ごと落としてある（beforeSanitize）。残った style はサニタイズの後に
	// md-color-<名前> の class へ置き換える（colorToClass）。
	p.AllowStyles("color").MatchingHandler(isTextColorValue).OnElements("span")

	// 支援技術向けの役割。goldmark の脚注が出す doc-* だけを通す。
	p.AllowAttrs("role").Matching(regexp.MustCompile(`^doc-[a-z]+$`)).
		OnElements("a", "div", "li", "sup")

	return p
}

// sanitizeAfter はサニタイズの後に、属性指定だけでは閉じ込められないものを直す
// （IMP-116, AR-053）。
//
//   - 生 HTML の id 属性に DocumentIDPrefix を付ける（既に付いている値には付けない）
//   - type="checkbox" を持たない input を取り除く
//   - span の style を外し、色なら class に md-color-<名前> を足す（colorToClass。FR-147）
//   - 生 HTML の img の src を、画像の記法と同じ規則で 1 回だけ書き換える（images。IMP-118。BUG-033）。
//     画像の記法から書き換えた URL には触らず（rawImages.rewrite）、末尾の印を最後に取り除く
//   - source の srcset の候補を組み立て直し、1 つも残らなければタグごと取り除く（rawImages.rewriteSource。BUG-100）
//
// **1 回の走査で行い、開始タグと自己終了タグの両方を見る。** bluemonday は
// `<div id="x"/>` を自己終了タグのまま出し、ブラウザはこれを開始タグとして扱う。
// 開始タグだけを見ると、接頭辞の無い id や入力欄が本文に残る（UT-219 ケース 13、
// UT-209 ケース 23）。
//
// **直さないトークンは Raw() のバイト列をそのまま書く。** 出力を変えない
// （ゴールデンテストに目印と接頭辞以外の差分を出さない。UT-214）。
//
// walk（walksAround）が偽なら走査を省く。生 HTML も TOML の本文も無ければ、出力の id と input はすべて
// 自分で出したものである（IMP-116。NFR-011）。**数を数えて省いてはならない**——
// 生 HTML の <pre lang> の置き換え（prelang.go）は開きと閉じの間に Go が出したタスクと見出しを
// 飲み込むため、id や `<input` の数は書き手が合わせられる（UT-219 ケース 12、UT-209 ケース 24。
// 4.160.0 までは bluemonday が object などを中身ごと捨てることで合わせられた。4.161.0）。
// 生 HTML の img もそのときは現れず、画像の記法の URL に印は付いていない（imageTransformer が同じ関数で決める）。
func sanitizeAfter(sanitized []byte, walk bool, images rawImages) []byte {
	if !walk {
		return dropFootnoteMark(sanitized)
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
			out.Write(z.Raw())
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
		rewritten := false
		switch {
		case tok.Data == "img" && images.on:
			rewritten = images.rewrite(&tok)
		case tok.Data == "source":
			if !images.rewriteSource(&tok) {
				continue // source も空要素
			}
			rewritten = true
		}
		if !prefixed && !colored && !rewritten {
			out.Write(raw)
			continue
		}
		// 組み立て直すタグだけ、属性値を HTML の属性値としてエスケープし直す
		// （Token.String が行う）。トークンの種類（末尾の /> の有無）は保つ。
		out.WriteString(tok.String())
	}

	// **印は、出力のどこにも残さない**（IMP-118。UT-210 のケース 18・33）。img の src だけでなく、文字の中と、ほかの属性の
	// 値の中（引用符を閉じ忘れた `<p title='` は、後ろの画像の記法を HTML ごと値として飲み込む。BUG-155）にも現れるので、
	// 場所を選ばずに最後に 1 回で取り除く。印は乱数で書き手は書けないため、取り除いて困る文字は無い。どこに現れても
	// エスケープされない文字だけでできている（imageMarkPrefix）。noscript の名前の印（IMP-111）と脚注のクラスの印も同じ。
	result := dropFootnoteMark(bytes.ReplaceAll(out.Bytes(), []byte(noscriptMark), nil))
	if images.mark != "" {
		result = bytes.ReplaceAll(result, []byte(images.mark), nil)
	}
	return result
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

// prefixRawID は id 属性と、a の name 属性（4.160.0。BUG-086）が DocumentIDPrefix で始まらなければ付け、書き換えたかを
// 返す。
//
// **「既に付いている値には付けない」はこの走査に必須の規則である。** 見出しと
// 脚注の id は出力の時点で接頭辞が付いており（IMP-117, IMP-111）、付け直すと
// 二重になる。
func prefixRawID(tok *html.Token) bool {
	changed := false
	for i, a := range tok.Attr {
		named := a.Key == "id" || (a.Key == "name" && tok.Data == "a")
		if named && !strings.HasPrefix(a.Val, DocumentIDPrefix) {
			tok.Attr[i].Val = DocumentIDPrefix + a.Val
			changed = true
		}
	}
	return changed
}

// hasRawHTMLKey は、構文木に生 HTML があったかを parser.Context へ置く鍵。
var hasRawHTMLKey = parser.NewContextKey()

// tomlBodyKey は、TOML の Front Matter を本文として描いた部分（IMP-125 の front-matter-body）を出すかを
// parser.Context へ置く鍵（Render が変換の前に置く）。
var tomlBodyKey = parser.NewContextKey()

// walksAround は、サニタイズの前と後の走査（beforeSanitize / sanitizeAfter）を行うかを返す（IMP-116）。行うのは、構文木に
// 生 HTML があるときと、TOML の Front Matter があるとき（別の goldmark で描くため、この構文木からは中が分からない）。
//
// **画像の記法の URL に印を付けるか（imageTransformer）と、走査するか（Render）を、必ずこの 1 つの関数で決める**
// （IMP-118。BUG-097）。走査だけを行うと、印の無い画像の記法の URL をもう一度書き換えて、画像が壊れる。
//
// 生 HTML の有無は rawHTMLTransformer（優先度 90）が決めている。値が無ければ、有るとみなす。
func walksAround(pc parser.Context) bool {
	raw, known := pc.Get(hasRawHTMLKey).(bool)
	toml, _ := pc.Get(tomlBodyKey).(bool)
	return raw || !known || toml
}
