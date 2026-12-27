package renderer

// このファイルは、サニタイズ（sanitize.go の Policy）が属性の値を縛る正規表現を持つ（MD-072, IMP-116）。sanitize.go が 400 行の
// 目安（IMP-011）を超えたため分けた（4.160.0）。**値を縛らずに許可を広げない。**

import (
	"encoding/base64"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
)

// 生 HTML の寄せと表の属性の値（MD-072 の表, IMP-116。4.131.0）。**値の範囲を絞るのは、極端な値で表の
// 組み立てを重くさせないためでもある。** 寄せの語は大文字と小文字を区別しない（GitHub と同じ）。
// 文字の寄せの justify は 4.160.0、middle（ブラウザは中央と読む）は 4.212.0 で足した（BUG-151）。
var (
	alignPattern     = regexp.MustCompile(`(?i)^(?:left|center|right)$`)
	alignTextPattern = regexp.MustCompile(`(?i)^(?:left|center|middle|right|justify)$`)
	alignImgPattern  = regexp.MustCompile(`(?i)^(?:left|center|right|top|middle|bottom|baseline|texttop|absmiddle|abscenter|absbottom)$`) // 4.160.0
	valignPattern    = regexp.MustCompile(`(?i)^(?:top|middle|bottom|baseline)$`)
	colspanPattern   = regexp.MustCompile(`^(?:1000|[1-9][0-9]{0,2})$`) // 1〜1000
	rowspanPattern   = regexp.MustCompile(`^[0-9]{1,5}$`)               // 0（その区画の終わりまで）〜99999
	// table・th・td の width / height（値の形は sizePattern。4.210.0。BUG-149）
	tableSizePattern = sizePattern(4)
)

// 生 HTML の画像の大きさと、<picture> の出し分けの値（MD-072 の表, IMP-116。4.171.0。BUG-100）。
//
// 画像の大きさは、整数の部分が 5 桁までである（値の形は sizePattern）。
var (
	imgSizePattern     = sizePattern(5)
	sourceMediaPattern = regexp.MustCompile(`^[A-Za-z0-9 ():,.\-/<>=]{1,200}$`)
	sourceTypePattern  = regexp.MustCompile(`(?i)^image/[a-z0-9.+\-]{1,40}$`)
	srcsetWidth        = regexp.MustCompile(`^[0-9]{1,5}w$`)                  // srcset の候補の添え書き（幅）
	srcsetDensity      = regexp.MustCompile(`^[0-9]{1,3}(?:\.[0-9]{1,3})?x$`) // 〃（画素の密度）
)

// sizePattern は、生 HTML の画像と表の `width` / `height` に通す値の正規表現を返す（MD-072, IMP-116。BUG-148・BUG-149）。
//
// **頭が数なら、その後ろに何が付いていても通す。** GitHub は値をそのまま残し、ブラウザは HTML の属性の読み方で頭の数だけを
// 読む——数のすぐ後ろの `%` は割合になり、それ以外（`px`・`px;`・`em`・引用符の無い `width=50%/>` で入る `/`）は読み飛ばされる。
// 数のすぐ後ろの `*` は、エンジンによって読み方が違うので通さない。縛るのは整数の部分の桁数（digits）だけである。
//
// **画像と表で別々に書かない。** 形を 2 か所に書いていたため、画像の値を広げても、表のセルの `14.28%` は落ちたままだった。
func sizePattern(digits int) *regexp.Regexp {
	return regexp.MustCompile(`(?s)^[\t\n\f\r ]*[0-9]{1,` + strconv.Itoa(digits) + `}(?:\.[0-9]*)?(?:[^0-9.*].*)?$`)
}

// 表の外の属性の値（MD-072 の表, IMP-116。4.160.0。BUG-085・BUG-086）。語の値は ol の type を除き大文字と小文字を区別しない。
var (
	idPattern         = regexp.MustCompile(`^\S+$`) // id と a の name
	dirPattern        = regexp.MustCompile(`(?i)^(?:ltr|rtl|auto)$`)
	langPattern       = regexp.MustCompile(`^[A-Za-z]{1,8}(?:-[A-Za-z0-9]{1,8})*$`)
	listNumberPattern = regexp.MustCompile(`^-?[0-9]{1,9}$`) // ol の start と li の value
	olTypePattern     = regexp.MustCompile(`^[1aAiI]$`)
	ulTypePattern     = regexp.MustCompile(`(?i)^(?:disc|circle|square)$`)
	hspacePattern     = regexp.MustCompile(`^[0-9]{1,2}$`)
	hrWidthPattern    = regexp.MustCompile(`^(?:[0-9]{1,3}|(?:100|[0-9]{1,2})%)$`)
	clearPattern      = regexp.MustCompile(`(?i)^(?:left|right|all|both|none)$`)
	framePattern      = regexp.MustCompile(`(?i)^(?:void|above|below|hsides|lhs|rhs|vsides|box|border)$`)
	rulesPattern      = regexp.MustCompile(`(?i)^(?:none|groups|rows|cols|all)$`)
)

// 目印の値の形（IMP-116, IMP-120）。数は符号なしの 10 進数だけを受け付ける
// （document.ParseRef も同じ形に揃える。UT-108 ケース 5）。
//
// 要素と種類の組み合わせを縛る（UT-209 のケース 31・32）: div はコードブロックと図
// （code / mermaid / plantuml / wavedrom。v1.2.0 で code と wavedrom を足した）と Front Matter の器
// （frontmatter。番号を持たない。4.116.0）、p / h1〜h6 / li は修飾の目印（text）。行番号の目印（data-line）は 1 以上の行（IMP-129）。
var (
	editRefPattern = regexp.MustCompile(`^[0-9a-f]{16}:(?:task:[0-9]+|table:[0-9]+|cell:[0-9]+:[0-9]+:[0-9]+)$`)
	// 番号の前の h は、生 HTML の <pre lang> から作ったブロック（IMP-115。4.160.0。BUG-088。書き換えの対象にしない）
	blockRefPattern = regexp.MustCompile(`^[0-9a-f]{16}:(?:(?:code|mermaid|plantuml|wavedrom):h?[0-9]+|frontmatter)$`)
	textRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:text:[0-9]+$`)
	linkRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:`)
	lineRefPattern  = regexp.MustCompile(`^[0-9a-f]{16}:[1-9][0-9]*$`)
)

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
