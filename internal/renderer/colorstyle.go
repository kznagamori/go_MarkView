package renderer

// このファイルは文字色（FR-147）の span の style の扱いを持つ（IMP-116, IMP-123, IMP-124）。
//
// 色を付けてよいのは、`span` の `style` が「一覧の色（TextColors の Light の値）の color の宣言
// 1 つだけ」のときに限る。**判定はこの 1 つの関数（ColorOfStyle）で行い**、サニタイズの前後の走査
// （IMP-116）と、見える文字の対応付け（IMP-123）と、書き込み（IMP-124）が同じ関数を使う。判定が
// 2 か所に分かれると、画面で色が付くものと Go が色として読むものが食い違い、`Default` を選んでも
// 色が外れない文書ができる。

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// ColorOfStyle は style 属性の値が「一覧の色の color の宣言 1 つだけ」なら、その色の名前を返す
// （IMP-116, IMP-123, IMP-124）。
//
//   - 値は TextColors の Light の値に限る（Dark の値・一覧に無い値は色ではない）
//   - 大文字と小文字、コロンの前後と全体の前後の空白の揺れは許す（bluemonday は `color:#D1242F`
//     を `color: #d1242f` に整える。MD-072）
//   - **末尾の `;` は 1 つだけ許す。`!important` は含めない**（4.77.0）
//   - **`color` 以外の宣言を含むもの・`color` が 2 つあるものは色ではない**（MD-072。4.77.0。
//     利用者の判断）
func ColorOfStyle(style string) (string, bool) {
	s := strings.TrimSpace(style)
	s = strings.TrimSpace(strings.TrimSuffix(s, ";"))

	prop, val, found := strings.Cut(s, ":")
	if !found || !strings.EqualFold(strings.TrimSpace(prop), "color") {
		return "", false
	}

	val = strings.TrimSpace(val)
	for _, c := range TextColors {
		if strings.EqualFold(val, c.Light) {
			return c.Name, true
		}
	}

	return "", false
}

// isTextColorValue は、bluemonday が宣言ごとに渡す color の値（小文字にされたもの）が一覧の色かを返す
// （サニタイズのポリシーが使う。IMP-116）。**判定は ColorOfStyle に任せる**（色の判定を 2 か所に
// 書かない。片方だけ変えると、画面で色が付くものと Go が色と読むものが食い違う）。
func isTextColorValue(v string) bool {
	_, ok := ColorOfStyle("color: " + v)

	return ok
}

// beforeSanitize は、サニタイズの前の 1 回の走査で、属性指定だけでは閉じ込められないものを直す（IMP-116）。
//
//   - `span` の `style` のうち「一覧の色の color の宣言 1 つだけ」でないものを取り除く。**bluemonday は宣言ごとに
//     絞り、許可した宣言だけを残す**（v1.0.27 の sanitizeStyles。`!important` も黙って外す）。そのままでは
//     `color: #d1242f; font-weight: bold` が赤で描かれ、Go が色と読むもの（ColorOfStyle）と食い違う。だから、
//     bluemonday に渡す前に style ごと落とす。`span` 以外の要素の style は、ポリシーが通さないため見ない
//   - `img` の `src` と `a` の `href` の値の前後の空白を除き、中の半角の空白を `%20` に置き換える（MD-072。4.160.0。
//     BUG-087）。bluemonday は `RequireParseableURLs` の下で空白を含む URL を落とす。**スキームの検査は今どおり
//     サニタイズが行う**（置き換えるのは空白だけ）。Go が出した URL は空白を含まないため変わらない
//   - `src` のある `image` を `img` に替える（readImageAlias。4.211.0。BUG-150）
//   - すぐ中が `code` の `pre` の `align` を落とす（preAlign。4.212.0。BUG-151）
//   - 行き先が空か `#` だけの `a` の href を、サニタイズを通る印に替える（emptyLinks。4.175.0。BUG-106）
//   - GitHub が文字だけで出す `a` に、GitHub view の間だけ使う印を付ける（nolink.go。BUG-178）
//   - `media` か `type` が書いてあって形に合わない `source` の `srcset` を消す（dropBadSource。4.171.0。BUG-100）
//
// 直さないトークンは Raw() のバイト列をそのまま書く（出力を変えない）。生 HTML が無い文書では呼ばない（style も
// 空白を含む URL も、生 HTML からしか来ない）。
func beforeSanitize(converted []byte, links emptyLinks, refKey string) []byte {
	var out bytes.Buffer
	out.Grow(len(converted))
	var pre preAlign
	noLink := noLinkMark(refKey)

	z := html.NewTokenizer(bytes.NewReader(converted))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}

		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			pre.skip(tt, z.Raw())
			out.Write(z.Raw())
			continue
		}

		raw := append([]byte(nil), z.Raw()...)
		tok := z.Token()
		pre.see(&out, tok, len(raw))

		changed := readImageAlias(&tok)
		switch tok.Data {
		case "span":
			changed = dropStyleUnlessColor(&tok)
		case "img":
			changed = escapeURLSpaces(&tok, "src") || changed
		case "a":
			spaced := escapeURLSpaces(&tok, "href")
			changed = links.holdTag(&tok) || markNoLink(&tok, noLink) || spaced
		case "source":
			changed = dropBadSource(&tok)
		}
		if !changed {
			out.Write(raw)
			continue
		}
		out.WriteString(tok.String())
	}

	return out.Bytes()
}

// readImageAlias は、tok が `src` のある `<image>` の開始タグなら名前を `img` に替え、替えたかを返す（MD-072, IMP-116。
// 4.211.0。BUG-150）。呼ぶのは開始タグ（自己終了を含む）だけ。
//
// HTML の決まりで、`<image>` の開始タグは `<img>` と読まれる（ブラウザも GitHub も画像を出す）。ポリシーの許可に `image`
// を足しても、出力に `image` のタグが残り、後ろの走査（相対パスの書き換え・段落で包む）が画像と見ない。
//
// **`src` の無いものは替えない**——説明の文の `docker run <image>` と、場所を `href` に書く SVG の `<image>` を画像に
// しないため。替えるものは、見える文字の数え方（visitRawHTML。1 文字の部品）と同じでなければならない（IMP-123）。
func readImageAlias(tok *html.Token) bool {
	if tok.Data != "image" {
		return false
	}
	for _, a := range tok.Attr {
		if a.Key == "src" {
			tok.Data = "img"
			tok.DataAtom = atom.Img
			return true
		}
	}
	return false
}

// preAlign は、すぐ中が `<code>` の `<pre>` の `align` を落とすために、直前の `<pre>` を控える（MD-072, IMP-116。4.212.0。
// BUG-151）。
//
// GitHub は、`<pre>` のすぐ中が `<code>`（間は空白だけ）のとき、コードブロックとして `<pre>` を作り直し、書かれた align を
// 落とす。中が文字の `<pre align="center">` では残す（どちらも公開ファイルで確かめた）。
type preAlign struct {
	at, end int    // 控えた <pre> の、出力の上の区間。end が 0 なら控えていない
	bare    string // align を除いた綴り
}

// see は開始タグを読んだときに呼ぶ（out へ書く前）。控えた <pre> のすぐ中が <code> なら align を除いた綴りに書き直し、
// align のある <pre> なら控える。size は、これから out へ書く綴りの長さ。
func (p *preAlign) see(out *bytes.Buffer, tok html.Token, size int) {
	if p.end > 0 && tok.Data == "code" {
		space := append([]byte(nil), out.Bytes()[p.end:]...)
		out.Truncate(p.at)
		out.WriteString(p.bare)
		out.Write(space)
	}
	*p = preAlign{}
	if tok.Data != "pre" {
		return
	}
	attr := make([]html.Attribute, 0, len(tok.Attr))
	for _, a := range tok.Attr {
		if a.Key != "align" {
			attr = append(attr, a)
		}
	}
	if len(attr) == len(tok.Attr) {
		return
	}
	tok.Attr = attr
	*p = preAlign{at: out.Len(), end: out.Len() + size, bare: tok.String()}
}

// skip は開始タグのほかを読んだときに呼ぶ。空白だけの文字なら控えたままにし、ほかは控えを捨てる。
func (p *preAlign) skip(tt html.TokenType, raw []byte) {
	if tt != html.TextToken || len(bytes.Trim(raw, " \t\n\f\r")) > 0 {
		*p = preAlign{}
	}
}

// escapeURLSpaces は属性 name の値の前後の空白（HTML の空白）を除き、中の半角の空白を %20 に置き換える。変えたかを返す。
func escapeURLSpaces(tok *html.Token, name string) bool {
	for i, a := range tok.Attr {
		if a.Key != name {
			continue
		}
		v := strings.ReplaceAll(strings.Trim(a.Val, " \t\n\f\r"), " ", "%20")
		if v == a.Val {
			return false
		}
		tok.Attr[i].Val = v
		return true
	}
	return false
}

// dropStyleUnlessColor は、style が色の宣言 1 つだけでなければ style 属性を取り除き、取り除いたかを返す。
func dropStyleUnlessColor(tok *html.Token) bool {
	for i, a := range tok.Attr {
		if a.Key != "style" {
			continue
		}
		if _, ok := ColorOfStyle(a.Val); ok {
			return false
		}
		tok.Attr = append(tok.Attr[:i], tok.Attr[i+1:]...)
		return true
	}

	return false
}

// colorToClass は、サニタイズの後の `span` の style を外し、色なら class に `md-color-<名前>` を足す
// （IMP-116。sanitizeAfter が 1 回の走査の中で呼ぶ）。書き換えたかを返す。
//
// **色は CSS が与える**——Light は一覧の Light の値、Dark は一覧の Dark の値で描く（FR-147, DSP-010,
// DSP-121）。**インラインの style のままでは、Dark で別の色に描けない**（CSS より style が勝つ）。
// `md-color-*` は class の許可リストに入れない（生 HTML で直接書いた class は落ちる）。色が付くのは
// 許可した style を書いた span だけになり、画面で色が付くものと Go が色として読むものが一致する。
func colorToClass(tok *html.Token) bool {
	if tok.Data != "span" {
		return false
	}

	style := -1
	for i, a := range tok.Attr {
		if a.Key == "style" {
			style = i
			break
		}
	}
	if style < 0 {
		return false
	}

	name, ok := ColorOfStyle(tok.Attr[style].Val)
	tok.Attr = append(tok.Attr[:style], tok.Attr[style+1:]...)
	if !ok {
		return true
	}

	cls := "md-color-" + name
	for i, a := range tok.Attr {
		if a.Key == "class" {
			tok.Attr[i].Val = strings.TrimSpace(a.Val + " " + cls)
			return true
		}
	}
	tok.Attr = append(tok.Attr, html.Attribute{Key: "class", Val: cls})

	return true
}
