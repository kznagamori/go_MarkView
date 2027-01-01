package renderer

import (
	"bytes"
	"strconv"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、一番外側に直に置いた生 HTML の画像を段落で包む（IMP-116。4.181.0。BUG-113）。
//
// `<img …>` だけを書いた行は、Markdown の段落ではなく生 HTML のブロックになり、`<p>` が付かない。そのままでは、空行で
// 分けた画像が横に並び、次の段落との間の余白も無い。GitHub は、**本文の一番外側に直にある `img` を 1 枚ずつ `<p>` で
// 包む**（`<div>`・引用・リスト・表・リンク・`<picture>` の中は包まない）。

// attachedImagePrefix は、GitHub に貼り付けて上げた画像の場所の頭。**GitHub はこの画像だけを包まない**ので、合わせる
// （利用者の判断。公開ファイルで 11 枚中 11 枚）。
const attachedImagePrefix = "https://github.com/user-attachments/assets/"

// numberAttr は、骨組みのタグに番号を控える属性の名前（骨組みは出力に出ない）。
const numberAttr = "n"

// lineMarkAttr は、骨組みの span が行の目印であることを表す属性の名前。
const lineMarkAttr = "m"

// wrapRootImages は、サニタイズの後の本文の、一番外側に直にある img を 1 枚ずつ <p> で包む。
//
// **一番外側かは、ブラウザと同じ決まりで木を組んで確かめる。** 開いたタグを数えるだけでは、閉じ忘れた <p>（次の段落の始まりで
// 閉じる）や、閉じ忘れた <b>（段落を出ても続く）の後ろで取り違える。木にするのはタグの名前だけを写した骨組みで、本文の
// 文字と属性は写さない。包むところに <p> と </p> を差し込むだけで、ほかのバイトは変えない。
func wrapRootImages(body []byte) []byte {
	if !bytes.Contains(body, []byte("<img")) {
		return body
	}

	skeleton, images := numberedSkeleton(body, func(name []byte, z *html.Tokenizer, more bool) bool {
		return string(name) == "img" && !isAttachedImage(z, more)
	})
	root := rootImages(skeleton)
	if len(root) == 0 {
		return body
	}
	var out bytes.Buffer
	out.Grow(len(body) + len(root)*len("<p></p>"))
	done := 0
	for i, s := range images {
		if !root[i] {
			continue
		}
		out.Write(body[done:s.Start])
		out.WriteString("<p>")
		out.Write(body[s.Start:s.Stop])
		out.WriteString("</p>")
		done = s.Stop
	}
	out.Write(body[done:])
	return out.Bytes()
}

// numberedSkeleton は、サニタイズの後の本文 body から、タグの名前だけを写した骨組みを作る。行の目印
// （IMP-129）には、書き手の要素と見分ける印を付ける（lineMarkAttr）。number が真を返した開始タグには番号を
// 控え（numberAttr）、その body の中の区間を、番号の順に返す。
func numberedSkeleton(body []byte, number func(name []byte, z *html.Tokenizer, more bool) bool) (*bytes.Buffer, []Span) {
	skeleton := &bytes.Buffer{}
	var tags []Span
	at := 0
	for z := html.NewTokenizer(bytes.NewReader(body)); ; {
		tt := z.Next()
		if tt == html.ErrorToken {
			return skeleton, tags
		}
		start := at
		at += len(z.Raw())
		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken: // `<div/>` も、ブラウザは開始タグとして読む
			if bytes.HasPrefix(z.Raw(), []byte(lineMarkOpen)) {
				skeleton.WriteString("<span " + lineMarkAttr + ">")
				continue
			}
			name, hasAttr := z.TagName() // 属性を組み立てない（Token を使うより軽い）
			skeleton.WriteByte('<')
			skeleton.Write(name)
			if number(name, z, hasAttr) {
				skeleton.WriteString(" " + numberAttr + `="` + strconv.Itoa(len(tags)) + `"`)
				tags = append(tags, Span{Start: start, Stop: at})
			}
			skeleton.WriteByte('>')
		case html.EndTagToken:
			name, _ := z.TagName()
			skeleton.WriteString("</")
			skeleton.Write(name)
			skeleton.WriteByte('>')
		}
	}
}

// rootImages は、骨組みを本文の器（div）の中身として木にし、根に直にある img の番号を返す。**木にできなければ（入れ子が
// 深すぎる文書など）、どれも包まない**——見た目の余白のために、文書を開けなくしない。
func rootImages(skeleton *bytes.Buffer) map[int]bool {
	nodes, err := html.ParseFragment(skeleton, &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	root := map[int]bool{}
	for _, n := range nodes {
		if n.Type != html.ElementNode || n.DataAtom != atom.Img {
			continue
		}
		for _, a := range n.Attr {
			if i, err := strconv.Atoi(a.Val); err == nil && a.Key == numberAttr {
				root[i] = true
			}
		}
	}
	return root
}

// isAttachedImage は、z がいま見ている img が、GitHub に貼り付けて上げた画像かを返す。
func isAttachedImage(z *html.Tokenizer, more bool) bool {
	for more {
		var key, val []byte
		key, val, more = z.TagAttr()
		if string(key) == "src" {
			return bytes.HasPrefix(val, []byte(attachedImagePrefix))
		}
	}
	return false
}
