package renderer

import (
	"bytes"
	"crypto/rand"

	"golang.org/x/net/html"
)

// emptyLinks は、行き先が空か `#` だけのリンク（`[文字]()`・`[先頭へ](#)`・`<a href="">`・`<a href="#">`）の href を、サニタイズに
// 通すための印である（MD-070, FR-050, IMP-116。4.175.0。BUG-106）。
//
// bluemonday は RequireParseableURLs の下で URL を組み立て直し、**結果が空になる href を属性ごと落とす**（`#` も、組み立て
// 直すと空になる）。落ちると、リンクの色が付かず、押しても文書の先頭へ移らない。GitHub はどちらもそのまま残す。**サニタイズの
// 許可は広げず、前に印（ふつうのフラグメント）へ替え、後で戻す。**
//
// 印は変換ごとの乱数なので、書き手が同じ値を書いて別の行き先に化けさせることはできない（画像の URL の印と同じ考え方。
// IMP-118, NFR-030）。画面では、空の行き先は押しても何も起きず、`#` は文書の先頭へ移る（IMP-223）。
type emptyLinks struct {
	blank string // 行き先が空のもの
	top   string // `#` だけのもの
}

// emptyLinkPrefix は印の頭。
const emptyLinkPrefix = "#mv-link-"

func newEmptyLinks() emptyLinks {
	mark := emptyLinkPrefix + rand.Text()
	return emptyLinks{blank: mark + "-blank", top: mark + "-top"}
}

// holdTag は a の href が空か `#` なら印に替え、替えたかを返す（生 HTML のある文書。beforeSanitize の走査から。前後の空白は
// escapeURLSpaces が先に除いている）。値の無い `<a href>` は、空の行き先と同じに扱う（HTML の決まり）。
func (e emptyLinks) holdTag(tok *html.Token) bool {
	for i, a := range tok.Attr {
		if a.Key != "href" {
			continue
		}
		switch a.Val {
		case "":
			tok.Attr[i].Val = e.blank
		case "#":
			tok.Attr[i].Val = e.top
		default:
			return false
		}
		return true
	}
	return false
}

// hold は生 HTML の無い文書（走査しない）の、Markdown のリンクの href を印に替える。**この形のバイト列はタグにしか現れない**
// （goldmark は文字の `<` をエスケープし、リンクを `<a href="` で始める）。
func (e emptyLinks) hold(converted []byte) []byte {
	converted = bytes.ReplaceAll(converted, []byte(`<a href=""`), []byte(`<a href="`+e.blank+`"`))
	return bytes.ReplaceAll(converted, []byte(`<a href="#"`), []byte(`<a href="`+e.top+`"`))
}

// release は印を元の行き先へ戻す。印は英数字と `-` だけで、サニタイズを通っても形が変わらない。
func (e emptyLinks) release(sanitized []byte) []byte {
	if !bytes.Contains(sanitized, []byte(emptyLinkPrefix)) {
		return sanitized
	}
	sanitized = bytes.ReplaceAll(sanitized, []byte(e.blank), nil)
	return bytes.ReplaceAll(sanitized, []byte(e.top), []byte("#"))
}
