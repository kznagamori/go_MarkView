package renderer

import (
	"fmt"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// alertKind は GitHub Alerts の種別（IMP-112, MD-040）。alertKinds の添字。
type alertKind int

const (
	alertNote alertKind = iota
	alertTip
	alertImportant
	alertWarning
	alertCaution
)

// alertKinds は種別ごとの記法・CSS クラス・表示ラベル。
//
// ラベルは GitHub と同じ英語表記に固定する（MD-040）。利用者に見える文言を
// 英語のみとする規則（UI-024）にも合う。配色は CSS 側の責務（DSP-260）。
var alertKinds = [...]struct {
	token string // [!TOKEN] の TOKEN。比較は大文字に揃えて行う
	class string // markdown-alert-<class>
	label string
}{
	alertNote:      {"NOTE", "note", "Note"},
	alertTip:       {"TIP", "tip", "Tip"},
	alertImportant: {"IMPORTANT", "important", "Important"},
	alertWarning:   {"WARNING", "warning", "Warning"},
	alertCaution:   {"CAUTION", "caution", "Caution"},
}

// kindAlert は alert ノードの種別。
var kindAlert = ast.NewNodeKind("Alert")

// alert は GitHub Alerts のブロック（IMP-112）。
//
// Blockquote を差し替えるために独自のノードにしている。goldmark の
// Blockquote は必ず <blockquote> として描画されるため、属性を付けるだけでは
// IMP-112 が定める <div> 構造にできない。
type alert struct {
	ast.BaseBlock

	kind alertKind

	// key は、箱を引用のタグで書いておくときの鍵（alertbox.go。空なら、初めから `<div>` で書く）
	key string
	// sameLine は、本文が種別の行と同じ行から始まるか（`> [!NOTE]<br>本文`）。最初の段落か数式に行番号の目印を付けない（IMP-129）。
	sameLine bool
	// noOpen は、最初の段落の開きのタグを書かないか（段落を終わらせるタグから始まる `> [!NOTE]<div>`。BUG-226）。
	noOpen bool
}

func (n *alert) Kind() ast.NodeKind { return kindAlert }

func (n *alert) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Kind": alertKinds[n.kind].token}, nil)
}

// alertExtension は Alerts の変換器と描画器を登録する（IMP-111, IMP-112）。
type alertExtension struct{}

func (alertExtension) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(parser.WithASTTransformers(
		util.Prioritized(alertTransformer{}, 75), // 数式の変換（80）より先。種別の行の後ろが $$…$$ だけかは、外した後でないと分からない（BUG-188）
	))
	md.Renderer().AddOptions(gmrenderer.WithNodeRenderers(
		util.Prioritized(alertRenderer{}, 500),
	))
}

// alertTransformer は Blockquote を alert ノードへ差し替える（IMP-112）。
type alertTransformer struct{}

// Transform は parser.ASTTransformer を満たす。
func (alertTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	source := reader.Source()

	// **見るのは、文書の直下の引用と、リストの項目の中の引用だけである**（IMP-112 の判定規則 1, MD-040。BUG-025）。
	// 引用と脚注の中の引用は、先頭行が `[!NOTE]` の形でも通常の引用として残す（GitHub と同じ。公式文書も「Alerts
	// cannot be nested within other elements.」）。リストの項目の中のものも、HTML の表のセルの中に書いたもの（BUG-224）の
	// ほかは残す（plainQuotes）。v1.0.0 から v1.1.0 までは木全体を辿り、すべての引用を Alert にしていた。
	//
	// 走査しながら木を書き換えないよう、対象を集めてから差し替える。記法でない引用は集めず、通常の引用として
	// 残す（MD-040）。
	var quotes []ast.Node
	markers := map[ast.Node]alertMarker{}
	eachAlertPlace(doc, func(n ast.Node) {
		if q, ok := n.(*ast.Blockquote); ok {
			if m, ok := markerOf(q, source); ok {
				quotes, markers[q] = append(quotes, q), m
			}
		}
	})

	// `<details>` や `<div>` の中に書かれたものなどは、通常の引用として残す（判定規則 6。BUG-175）。
	plain := plainQuotes(doc, source, quotes)
	for _, q := range quotes {
		if !plain[q] {
			convertAlert(q, markers[q], source)
		}
	}
}

// eachAlertPlace は、n（文書）の直下と、その中のリストの項目の直下（入れ子の項目も）にあるブロックを、書いた順に visit に渡す。Alert は、
// この所にしかできない。
func eachAlertPlace(n ast.Node, visit func(ast.Node)) {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c.(type) {
		case *ast.List, *ast.ListItem:
			eachAlertPlace(c, visit)
		default:
			visit(c)
		}
	}
}

// markerOf は、引用 q が Alerts の記法で始まれば、種別の行を返す（IMP-112 の判定規則 2〜4・7）。
func markerOf(q *ast.Blockquote, source []byte) (alertMarker, bool) {
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return alertMarker{}, false
	}
	m, ok := readAlertMarker(p, source)
	return m, ok && hasAlertBody(p, m, source) // 本文の無いものは、通常の引用のまま（BUG-176）
}

// convertAlert は、種別の行が m の引用 q を、alert ノードに差し替える。
func convertAlert(q ast.Node, m alertMarker, source []byte) {
	p := q.FirstChild().(*ast.Paragraph)
	stripAlertMarker(p, m)

	a := &alert{kind: m.kind, sameLine: m.same}
	// 空の <p> を残さない（BUG-226）。残りが無ければ段落ごと外し、段落を終わらせるタグから始まるなら、開きのタグだけを書かない
	switch headOf(p, source) {
	case headNone:
		q.RemoveChild(q, p)
		a.sameLine = false // 後ろのブロックは、次の行から始まる
	case headCloser:
		a.noOpen = true
	}
	// 引用の位置を写す（行番号の目印は `> [!NOTE]` の行。Alert の見出しの位置に出る。IMP-111, IMP-112, IMP-129。
	// 4.116.0）。**目印のノードを差し込まない**——判定 2（引用の最初の子が段落か）が外れる。
	a.SetPos(q.Pos())
	for c := q.FirstChild(); c != nil; {
		next := c.NextSibling()
		q.RemoveChild(q, c)
		a.AppendChild(a, c)
		c = next
	}
	q.Parent().ReplaceChild(q.Parent(), q, a)
}

// alertRenderer は alert ノードを描画する（IMP-112）。
type alertRenderer struct{}

func (alertRenderer) RegisterFuncs(reg gmrenderer.NodeRendererFuncRegisterer) {
	reg.Register(kindAlert, renderAlert)
	reg.Register(ast.KindParagraph, renderParagraph)
}

// renderAlert は IMP-112 が固定した HTML 構造を出力する。
//
// **アイコンは出力しない。** サニタイズ（MD-072）は svg 要素を除去するため、
// ここで出したインライン SVG は必ず落ちる。アイコンはフロントエンドが後処理で
// 付与する（IMP-225, DSP-260）。サニタイズの許可リストに svg を足して
// 解決してはならない。
func renderAlert(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	tag, mark := "div", ""
	if key := n.(*alert).key; key != "" {
		tag, mark = "blockquote", " "+htmlRunAttr+`="`+key+`"` // 後で箱に替える（boxAlerts。BUG-189）
	}
	if !entering {
		_, _ = w.WriteString("</" + tag + ">\n")
		return ast.WalkContinue, nil
	}

	k := alertKinds[n.(*alert).kind]

	// class と label は上の表の定数であり、文書由来の文字列を含まない。
	_, _ = fmt.Fprintf(w, "<"+tag+mark+" class=\"markdown-alert markdown-alert-%s\"", k.class)
	writeLineAttr(w, lineAttr(n)) // 行番号の目印（IMP-129）
	_, _ = w.WriteString(">\n")
	_, _ = fmt.Fprintf(w, "<p class=\"markdown-alert-title\">%s</p>\n", k.label)

	return ast.WalkContinue, nil
}
