package renderer

// このファイルは、生 HTML を書き出すときに当てる GFM の tagfilter（IMP-111, MD-072。4.160.0。BUG-084）を持つ。
//
// GitHub は GFM の仕様の「Disallowed Raw HTML (extension)」を当て、9 つのタグの `<` を `&lt;` にして文字として見せる。
// 4.159.0 までの MarkView はこれを持たず、サニタイズ（bluemonday）が `script`・`style`・`title` などを中身ごと飛ばして
// いた。閉じのタグが無いと、文書の終わりまで飛ばした（文章の中で `<title>` と書くだけで、後ろの見出しが消えた）。

import (
	"bytes"
	"crypto/rand"
	"strings"

	"github.com/yuin/goldmark/ast"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// filteredTags は tagfilter が文字にする 9 つのタグ（GFM の仕様のとおり）。
var filteredTags = []string{"title", "textarea", "style", "xmp", "iframe", "noembed", "noframes", "script", "plaintext"}

// noscriptMark は、noscript のタグの名前の前に付ける印（IMP-111）。付けた名前は、別の名前になる。
//
// **golang.org/x/net/html のトークナイザは、noscript の中身を（上の 9 つと同じく）文字として読む。** サニタイズが
// タグだけを落としても、中の HTML がタグの文字として見え、閉じが無いと後ろの本文がすべて文字になる。中身を HTML と
// して読ませるため、許可リストに無く、トークナイザが特別に扱わない名前に替える（サニタイズはタグを落とし、中を通す）。
//
// 引用符を閉じ忘れた属性は、後ろのブロックのタグを値として飲み込むので、印が値の中に残る。書き手が書けない乱数にしておき、
// サニタイズの後に取り除く（sanitizeAfter）。どこに現れてもエスケープされない文字だけで作る（imageMarkPrefix と同じ）。
var noscriptMark = "mv-" + strings.ToLower(rand.Text()) + "-"

// tagNameAt は b[i] の `<` から始まるタグ（`<name` か `</name`）の名前が name（大文字と小文字を区別しない）で、その
// 後ろが空白・`>`・`/` なら、名前の直後の位置を返す。違えば -1。名前の後ろの文字を見ないと `<scripts>` まで文字にする。
//
// **`/` は、後ろに `>` が続かなくても名前の終わりとみなす**（4.161.0。レビューの指摘 K30）。cmark-gfm の tagfilter
// （is_tag）は `/>` のときだけ当てるが、golang.org/x/net/html のトークナイザは名前を `/` で切る——`<script/x>` は
// `script` のタグとして読まれ、HTML ブロックの続きの行に書くと後ろの本文をすべて飲み込んだ（GitHub でも消える）。
// 行の中の `<script/x>` は goldmark が生 HTML と認めないので、ここへは来ない（GitHub と同じく文字で出る）。
func tagNameAt(b []byte, i int, name string) int {
	j := i + 1
	if j < len(b) && b[j] == '/' {
		j++
	}
	if len(b)-j < len(name) {
		return -1
	}
	for k := 0; k < len(name); k++ {
		c := b[j+k]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != name[k] {
			return -1
		}
	}
	e := j + len(name)
	if e >= len(b) {
		return -1
	}
	switch b[e] {
	case ' ', '\t', '\n', '\v', '\f', '\r', '>', '/':
		return e
	}
	return -1
}

// isFilteredTag は b[i] の `<` から始まるタグが、tagfilter の 9 つのどれかかを返す。
func isFilteredTag(b []byte, i int) bool {
	for _, name := range filteredTags {
		if tagNameAt(b, i, name) >= 0 {
			return true
		}
	}
	return false
}

// filterRawHTML は生 HTML の綴りに tagfilter を当て（`<` を `&lt;` に）、noscript のタグの名前に印を付ける。変える
// ものが無ければ b をそのまま返す。
//
// **tagfilter はタグの中か外かを区別しない**（属性の値や注釈の中の `<script` も当てる。cmark-gfm と同じ。属性の値の
// `&lt;` は `<` に戻るので、見える文字は変わらない）。**noscript の読み替えは、トークナイザがタグとして読む所だけ**
// （noscriptTags。4.161.0。レビューの指摘 K31）——属性の値の中は、書かれた文字である。
func filterRawHTML(b []byte) []byte {
	if bytes.IndexByte(b, '<') < 0 {
		return b
	}
	renames := noscriptTags(b)
	var out []byte
	last := 0
	for i := 0; i < len(b); i++ {
		if b[i] != '<' {
			continue
		}
		if isFilteredTag(b, i) {
			out = append(out, b[last:i]...)
			out = append(out, "&lt;"...)
			last = i + 1
			continue
		}
		if len(renames) > 0 && renames[0] == i {
			renames = renames[1:]
			e := tagNameAt(b, i, "noscript")
			out = append(out, b[last:e-len("noscript")]...)
			out = append(out, noscriptMark...)
			last = e - len("noscript")
		}
	}
	if out == nil {
		return b
	}
	return append(out, b[last:]...)
}

// filteredTagText は、文字で出すタグ 1 つ（isFilteredTag）の、画面に出る文字を返す（IMP-117。4.299.0。BUG-222）。書き出す
// 綴り（filterRawHTML）を HTML として読み、文字だけをつなぐ——属性の値の中に書いたタグは、本文では要素になる。
func filteredTagText(raw []byte) string {
	var b strings.Builder
	z := html.NewTokenizer(bytes.NewReader(filterRawHTML(raw)))
	for tt := z.Next(); tt != html.ErrorToken; tt = z.Next() {
		if tt == html.TextToken {
			b.WriteString(z.Token().Data)
		}
	}
	return b.String()
}

// rawHTMLRenderer は行の中の生 HTML（ast.RawHTML）を、tagfilter を当てて書き出す（IMP-111。4.160.0）。goldmark の既定の
// 描画器（html.WithUnsafe() のとき）は綴りをそのまま書く。htmlBlockRenderer と同じ優先度 500 で上書きする。
type rawHTMLRenderer struct{}

func (rawHTMLRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindRawHTML, renderRawHTML)
}

func renderRawHTML(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	n := node.(*ast.RawHTML)
	var raw []byte
	for i := 0; i < n.Segments.Len(); i++ {
		s := n.Segments.At(i)
		raw = append(raw, s.Value(source)...)
	}
	_, _ = w.Write(filterRawHTML(raw))
	return ast.WalkSkipChildren, nil
}
