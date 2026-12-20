package renderer

import (
	"bytes"
	"fmt"
	"hash"
	"strconv"

	"github.com/yuin/goldmark/ast"
)

// commentblocks.go は、文書の一番外側に単独で置かれた注釈の位置（IMP-139。FR-160, MD-093）を持つ。
//
// **形（MD-093）が合うかはここで見ない**（中身の読み方は document の ParseComments）。Render と Locate は、同じ関数
// （collectComments）でこれを求める（IMP-121 の「2 か所に書かない」）。

// CommentBlock は、文書の一番外側に単独で置かれた注釈のブロック 1 つ（IMP-139。4.170.0）。
type CommentBlock struct {
	Span      Span // 行の頭から、行末の改行の手前まで（正規化後のテキストの上）
	AfterList bool // 前にある、注釈でない直近のブロックがリストか（取り除き方の 2）
}

// CommentBlocks は、注釈のブロックをファイルに書かれた順に持つ（IMP-139。4.170.0）。
//
// Items[Tail:] は、ファイルの最後まで続けて並ぶもの（形の合わない注釈も含む）。無ければ Tail == len(Items)。
type CommentBlocks struct {
	Items []CommentBlock
	Tail  int
}

// blankChars は、注釈のまわりで空白とみなす文字（MD-093 の 5 つ）。**bytes.TrimSpace を使わない**——全角の空白と NBSP も
// 除いてしまうが、どちらも画面に 1 行分の高さで出る（注釈だけのブロック・注釈だけの末尾とは言えない）。
const blankChars = " \t\n\f\r"

// collectComments は、構文木 doc の注釈のブロックを集める（IMP-139 の「注釈の位置」）。body は doc を作ったソース、
// shift は前処理のずれ（IMP-121）。isComment は、集めたブロックのノード（Locations.Blocks から除くのに使う）。
//
// **一番外側の子だけを見る**（リスト・引用・脚注の中のものは入らない）。コードブロックの中はノードにならない。
func collectComments(doc ast.Node, body []byte, shift int) (blocks CommentBlocks, isComment map[ast.Node]bool) {
	isComment = map[ast.Node]bool{}
	afterList := false
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.HTMLBlock); ok {
			if span, ok := commentSpan(h, body); ok {
				blocks.Items = append(blocks.Items, CommentBlock{Span: span, AfterList: afterList})
				isComment[n] = true
				continue
			}
		}
		afterList = n.Kind() == ast.KindList
	}

	// 末尾の並びは、後ろから**ソースで**確かめる。脚注の定義は末尾の一覧へ移され、ソースの末尾にあっても、構文木の
	// その場所の並びに現れない（UT-233 のケース 8）。
	blocks.Tail = len(blocks.Items)
	for end := len(body); blocks.Tail > 0; blocks.Tail-- {
		last := blocks.Items[blocks.Tail-1].Span
		if len(bytes.Trim(body[last.Stop:end], blankChars)) > 0 {
			break
		}
		end = last.Start
	}

	for i := range blocks.Items {
		blocks.Items[i].Span.Start += shift
		blocks.Items[i].Span.Stop += shift
	}
	return blocks, isComment
}

// commentSpan は、生 HTML のブロック h が注釈 1 つだけでできていれば、その範囲（行の頭から、行末の改行の手前まで）を返す。
//
// **`<!-->` と `<!--->` は注釈と数えない**——始まりの `<!--` と終わりの `-->` が重なっており、間を切り出すと範囲が逆に
// なる（確かめずに切ると panic し、その 1 行があるだけで文書が開けなくなる。4.172.0）。
func commentSpan(h *ast.HTMLBlock, body []byte) (Span, bool) {
	if h.Lines().Len() == 0 {
		return Span{}, false
	}
	span := Span{Start: h.Lines().At(0).Start, Stop: h.Lines().At(h.Lines().Len() - 1).Stop}
	if h.HasClosure() {
		span.Stop = h.ClosureLine.Stop
	}
	if span.Stop > span.Start && body[span.Stop-1] == '\n' {
		span.Stop--
	}

	const open, end = "<!--", "-->"
	raw := bytes.Trim(body[span.Start:span.Stop], blankChars)
	if len(raw) < len(open)+len(end) || !bytes.HasPrefix(raw, []byte(open)) || !bytes.HasSuffix(raw, []byte(end)) {
		return Span{}, false
	}
	// 1 行に 2 つ書いたものは「単独」ではない（MD-093 の「読み方」の 1）
	if bytes.Contains(raw[len(open):len(raw)-len(end)], []byte(end)) {
		return Span{}, false
	}
	return span, true
}

// opensComment は、生 HTML のブロック n が、閉じていない注釈で終わっているかを返す（Locations.OpenComment）。
//
// goldmark は、空行で生 HTML のブロックを終える（`</div>` の次の行の、空行を含む注釈など）。**画面では、そこから後ろの別の
// 注釈の `-->` までが、すべて注釈の続きとして消える**——その注釈を取り除くと、以後の本文が画面から消える。
func opensComment(n *ast.HTMLBlock, body []byte) bool {
	// 描くときと同じく、tagfilter を当てた後で見る（文字にしたタグの後ろの注釈も、注釈として読まれる）
	return unclosedComment(append(filterRawHTML(htmlBlockSource(n, body)), '\n')) != ""
}

// writeBlock は、ブロック n の種類・深さ・中身の文字を h に書く（Locations.Digest）。
//
// **中身は、描く元になる文字で見る**——図と数式は末尾の改行を除いたもの（リストの中の閉じていない図に空行が足されても、
// 描かれる図は変わらない）。ほかは行の数と文字（コードブロックの空の行が増えれば、画面でも増える）。**最後の改行は見ない**
// （改行で終わらない文書の末尾に足すと、最後のブロックの最後の行に改行が付くだけで、見え方は変わらない）。
func writeBlock(h hash.Hash, n ast.Node, body []byte) {
	depth := 0
	for p := n.Parent(); p != nil; p = p.Parent() {
		depth++
	}
	kind, lines := n.Kind().String(), n.Lines().Len()
	var text []byte
	switch b := n.(type) {
	case *ast.HTMLBlock:
		text = htmlBlockSource(b, body)
	case *ast.Heading:
		kind, text = kind+strconv.Itoa(b.Level), b.Lines().Value(body)
	case *mathBlock:
		lines, text = 0, b.value
	case *mermaidBlock:
		lines, text = 0, b.source
	case *plantUMLBlock:
		lines, text = 0, b.source
	case *waveDromBlock:
		lines, text = 0, b.source
	default:
		text = n.Lines().Value(body)
	}
	text = bytes.TrimSuffix(text, []byte{'\n'})
	_, _ = fmt.Fprintf(h, "%d %s %d %d\n", depth, kind, lines, len(text))
	_, _ = h.Write(text)
}
