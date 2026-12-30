package renderer

import (
	"bytes"
	"strconv"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、題（<summary>）から始まらない折りたたみに題を足す（MD-026, IMP-116。4.274.0。BUG-200）。
//
// 題の無い `<details>` には、WebView が自前の題を出す。その言葉は環境で違い（日本語の Windows では「詳細」）、画面の文字では
// ないので、検索にも選択にも入らない。GitHub は `Details` という題を足して出す。
//
// クラスは、足した題を画面の側が見分けるためのもの（見える文字に数えない。IMP-123, IMP-266）。サニタイズの後に足すので、
// 書き手が同じクラスを書いても残らない。
const detailsTitle = `<summary class="details-title">Details</summary>`

// addDetailsTitles は、サニタイズの後の本文の、needsTitle が真の details の開始タグのすぐ後ろに題を足す。木にできなければ足さない。
func addDetailsTitles(body []byte) []byte {
	if !bytes.Contains(body, []byte("<details")) {
		return body
	}
	skeleton, tags := numberedSkeleton(body, func(name []byte, _ *html.Tokenizer, _ bool) bool {
		return string(name) == "details"
	})
	root := skeletonTree(skeleton)
	if root == nil {
		return body
	}

	untitled := make([]bool, len(tags))
	added := map[*html.Node]bool{}      // 題を足した details と、その中の要素
	for n := range root.Descendants() { // 外側から順に出る
		added[n] = added[n.Parent]
		if n.Type != html.ElementNode || n.DataAtom != atom.Details || !needsTitle(n, added[n]) {
			continue
		}
		added[n] = true
		for _, a := range n.Attr {
			if i, err := strconv.Atoi(a.Val); err == nil && a.Key == numberAttr && i < len(untitled) {
				untitled[i] = true
			}
		}
	}

	var out bytes.Buffer
	out.Grow(len(body))
	done := 0
	for i, s := range tags {
		if !untitled[i] {
			continue
		}
		out.Write(body[done:s.Stop])
		out.WriteString(detailsTitle)
		done = s.Stop
	}
	out.Write(body[done:])
	return out.Bytes()
}

// needsTitle は、details に題を足すかを返す。inside は、題を足した details の中か。
//
// **GitHub は、初めの子の要素が題でなければ、題が後ろにあっても足す。ただし、足した折りたたみの中のものには足さない**（公開ファイルの
// 描画 9,568 個で確かめた）。足した中では、じかの子に題が 1 つも無いものにだけ足す——GitHub のままにすると、WebView の自前の題が出る。
func needsTitle(details *html.Node, inside bool) bool {
	first := true
	for c := range details.ChildNodes() {
		if c.Type != html.ElementNode || isLineMark(c) {
			continue
		}
		if c.DataAtom == atom.Summary && (first || inside) {
			return false
		}
		first = false
	}
	return true
}

func isLineMark(n *html.Node) bool {
	return len(n.Attr) > 0 && n.Attr[0].Key == lineMarkAttr
}
