package renderer

import (
	"strings"

	"golang.org/x/net/html"
)

// このファイルは、GitHub が文字だけで出すリンクの印を持つ（MD-070, MD-003, IMP-120。BUG-178）。
//
// GitHub は、行き先の最初の `/` より前に `:` があると、そこまでをスキームと読み、許すスキームでなければリンクにしない
// （`[図](#fig:a)`・`[式](dtw.html#eq:rec)`・`[a](C:/docs/a.md)`）。MarkView の既定の表示では、押すと移れるのでリンクのまま出し、
// **`GitHub view` の間だけ、画面が印を見て文字にする**（IMP-269）。印を付けるのは、既定の表示でリンクになるものだけである
// （`topic:a` のような知らないスキームは、どちらの表示でもサニタイズが落とす）。
//
// **画面の側で行き先の形から見分けない**——脚注の行き先（`#user-content-fn:1`。goldmark が作る）にも `:` がある。

// attrDataNoLinkGitHub は印の属性。値は `<鍵>:1`（鍵の合わないものを、画面は使わない。NFR-030）。
const attrDataNoLinkGitHub = "data-no-link-github"

// noLinkMark は印の値を返す。鍵が空なら空（印を付けない）。
func noLinkMark(key string) string {
	if key == "" {
		return ""
	}
	return key + ":1"
}

// isTextOnGitHub は、行き先 dest のリンクを、GitHub が文字だけで出すかを返す。既定の表示でもリンクにならないものは偽。
func isTextOnGitHub(dest string) bool {
	i := strings.IndexAny(dest, ":/")
	if i < 0 || dest[i] != ':' {
		return false
	}
	return strings.ContainsAny(dest[:i], "#?") || isDrivePath(dest)
}

// markNoLink は、生 HTML で書いた a の開始タグ tok に印を付け、変えたかを返す（beforeSanitize の走査から。mark は noLinkMark の
// 値）。Markdown のリンクには、構文木で付けてある（setEditRefs）。書き手が書いた印は、鍵が違うので取り除いて付け直す。
func markNoLink(tok *html.Token, mark string) bool {
	if mark == "" {
		return false
	}
	href, footnote, at := "", false, -1
	for i, a := range tok.Attr {
		switch a.Key {
		case "href":
			href = a.Val
		case "role":
			footnote = a.Val == "doc-noteref" || a.Val == "doc-backlink"
		case attrDataNoLinkGitHub:
			if a.Val == mark {
				return false
			}
			at = i
		}
	}
	if !isTextOnGitHub(href) || footnote && strings.HasPrefix(href, "#"+DocumentIDPrefix+"fn") {
		return false
	}
	if at >= 0 {
		tok.Attr = append(tok.Attr[:at], tok.Attr[at+1:]...)
	}
	tok.Attr = append(tok.Attr, html.Attribute{Key: attrDataNoLinkGitHub, Val: mark})
	return true
}
