package renderer

import (
	"bytes"
	"crypto/rand"

	"github.com/yuin/goldmark/ast"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、Alert の中の生 HTML の開きと閉じがそろわないときに、箱の終わりを GitHub と同じにする（MD-040, IMP-112 の判定規則 8。BUG-189）。
//
// GitHub は、引用（`<blockquote>`）のまま木に組んでから、Alert の箱（`<div>`）に替える。箱を初めから `<div>` で書くと、中で閉じ忘れた
// `<div>` に箱の閉じのタグが当たって、後ろの本文がすべて箱の中に入り、余分な `</div>` があれば、箱がそこで終わる。
//
// 食い違う文書だけを、GitHub と同じ順で作り直す。**ほかの文書の出力は、1 バイトも変えない。**

// markUnevenAlerts は、箱を `<div>` で書くと引用として組んだ木と違ってしまう文書で、すべての Alert に、引用のタグで書く印（変換ごとの
// 乱数の鍵）を付け、その鍵を返す。違わなければ空。
func markUnevenAlerts(doc ast.Node, source []byte) string {
	var alerts []ast.Node
	raw := false
	eachAlertPlace(doc, func(n ast.Node) { // リストの項目の中にもある（BUG-224）
		if a, ok := n.(*alert); ok {
			alerts = append(alerts, a)
			raw = raw || hasRawHTML(a)
		}
	})
	if !raw { // 中に生 HTML が無ければ、箱の閉じのタグは必ず箱に当たる
		return ""
	}

	key := rand.Text() // 書き手の書いたタグと見分ける
	skeleton, _ := blockSkeleton(doc, source, alerts, key)
	quoted, boxed := alertTree(skeleton.Bytes(), key, "blockquote"), alertTree(skeleton.Bytes(), key, "div")
	if quoted == nil || bytes.Equal(quoted, boxed) {
		return ""
	}
	for _, a := range alerts {
		a.(*alert).key = key
	}
	return key
}

// hasRawHTML は、n の下に生 HTML があるかを返す。
func hasRawHTML(n ast.Node) (found bool) {
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if k := c.Kind(); entering && (k == ast.KindRawHTML || k == ast.KindHTMLBlock) {
			found = true
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return found
}

// alertTree は、骨組みの Alert のタグ（名前は key）を name に替えて木に組み、箱を `<div>` に替えて書き出す。木にできなければ nil。
func alertTree(skeleton []byte, key, name string) []byte {
	b := bytes.ReplaceAll(skeleton, []byte("</"+key+">"), []byte("</"+name+">"))
	b = bytes.ReplaceAll(b, []byte("<"+key+">"), []byte("<"+name+" "+htmlRunAttr+`="`+key+`">`))
	return boxAlerts(b, key)
}

// boxAlerts は、body をブラウザと同じ決まりで木に組み、鍵 key の付いた要素を Alert の箱（`<div>`）に替えて書き出す。木にできなければ
// （入れ子が深すぎるなど）nil。画面での見え方は、箱のほかは変わらない（closeTags と同じ）。
func boxAlerts(body []byte, key string) []byte {
	root := skeletonTree(bytes.NewBuffer(body))
	if root == nil {
		return nil
	}
	var out bytes.Buffer
	for n := range root.Descendants() {
		if len(n.Attr) > 0 && n.Attr[0].Key == htmlRunAttr && n.Attr[0].Val == key {
			n.Data, n.DataAtom, n.Attr = "div", atom.Div, n.Attr[1:]
		}
	}
	for n := range root.ChildNodes() {
		if html.Render(&out, n) != nil {
			return nil
		}
	}
	return out.Bytes()
}
