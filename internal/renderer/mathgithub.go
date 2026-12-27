package renderer

// このファイルは、GitHub が文字のまま出すインラインの数式に目印を付ける（IMP-146, IMP-120, MD-003。4.204.0。BUG-143）。
//
// GitHub は、数式を守らずに Markdown として読み、できた文字の並びの中から `$…$` を探す。そのため `関数$f(x)$は` や斜体の中の
// ものに加えて、`$a_{F}$ と $b_{F}$` のように `_` や `*` が数式をまたいで組になるものも、数式にならない。既定の表示は、書き手が
// 数式のつもりで書いたものとして数式で描く（中身を守る。IMP-113）。
//
// `GitHub view` の切り替えは文書を読み直さない（IMP-269）ため、Go は 1 つの HTML に両方を書く——数式の要素に GitHub が出す文字を
// 持たせ、どちらを見せるかはフロントエンドが決める（githubmath.js）。

import (
	"bytes"
	"slices"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// attrDataMathGitHub は、GitHub が文字のまま出すインラインの数式の目印（IMP-120）。値は `<鍵>:<GitHub が出す文字>`。
const attrDataMathGitHub = "data-math-github"

// newUnguardedParser は、数式を守らない構文解析器を作る。**文字がどう切れるかに関わる拡張だけを、本文と同じに登録する**
// （表のセル・取り消し線・タスク・脚注）。裸の URL と絵文字のショートコードは、公開ファイルに例が無く、確かめていないので入れない。
func newUnguardedParser() parser.Parser {
	return goldmark.New(goldmark.WithExtensions(
		extension.Table, extension.Strikethrough, extension.TaskList, extension.Footnote,
	)).Parser()
}

// plainText は、数式を守らずに読んだ木の、文字のノード 1 つ。
type plainText struct {
	segment text.Segment
	head    bool // 文字の並びの頭か（要素の始まり・要素のすぐ後ろ・行の頭。前の文字のノードと、ソースで続いていない）
	wrapped bool // 前の文字のノードとの間にあるのが、行の折り返しだけか（GitHub の文字の並びは、ここでは切れない。4.206.0）
	wraps   bool // 後ろで行が変わるか
	raw     bool // エスケープと文字参照を解かない（コードの中）
	kept    bool // GitHub が中の数式を探さない要素（斜体・リンク・脚注）の中か
}

// markGitHubMath は、doc のインラインの数式のうち、GitHub が文字のまま出すものに目印を付ける（IMP-146）。
func (r *Renderer) markGitHubMath(doc ast.Node, source []byte, key string) {
	var maths []*mathInline
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if m, ok := n.(*mathInline); ok && entering && !m.code { // $`…`$ は、GitHub でもいつも数式になる
			maths = append(maths, m)
		}
		return ast.WalkContinue, nil
	})
	if len(maths) == 0 {
		return // 数式の無い文書は、もう一度読まない（NFR-010）
	}

	texts := plainTexts(r.unguarded.Parse(text.NewReader(source)))
	var paragraph text.Segment // 前に見た段落（同じ段落に並ぶ数式の数だけ、段落の全体を見直さない）
	unbroken := false
	for _, m := range maths {
		if m.display == mathOwnLineAll {
			if m.paragraph != paragraph {
				paragraph = m.paragraph
				unbroken = !findShown(source, texts, paragraph.Start, paragraph.Stop).cut
			}
			if unbroken {
				continue // GitHub も独立した行に描く
			}
			m.display = mathOwnLine
		}
		from, to := m.outer()
		if shown, ok := gitHubMathText(source, texts, from, to, m.mark); ok {
			m.SetAttributeString(attrDataMathGitHub, append([]byte(key+":"), shown...))
		}
	}
}

// plainTexts は、木の文字のノードを、ソースの位置の順に返す。
func plainTexts(doc ast.Node) []plainText {
	var texts []plainText
	kept := 0
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch v := n.(type) {
		case *ast.Text:
			if entering {
				prev, ok := v.PreviousSibling().(*ast.Text)
				texts = append(texts, plainText{
					segment: v.Segment,
					head:    !ok || prev.Segment.Stop != v.Segment.Start,
					wrapped: ok && prev.SoftLineBreak() && !prev.HardLineBreak(),
					wraps:   v.SoftLineBreak() || v.HardLineBreak(),
					raw:     v.IsRaw(),
					kept:    kept > 0,
				})
			}
			return ast.WalkContinue, nil
		case *ast.Emphasis:
			if v.Level != 1 {
				return ast.WalkContinue, nil
			}
		case *ast.Link, *extast.Footnote:
		default:
			return ast.WalkContinue, nil
		}
		if entering {
			kept++
		} else {
			kept--
		}
		return ast.WalkContinue, nil
	})
	slices.SortStableFunc(texts, func(a, b plainText) int { return a.segment.Start - b.segment.Start }) // 脚注は末尾へ移っている
	return texts
}

// shownRun は、ソースのある範囲にかかる文字のノード。
type shownRun struct {
	first, end int    // texts の中の範囲
	shown      []byte // その範囲で画面に出る文字。改行は空白にする
	whole      bool   // 範囲の全体が、1 つの文字の並びに収まるか（`_` や `*` の組・タグ・リンクで切れていない）
	cut        bool   // `_` や `*` の組のほかの、タグ・リンク・コードで切れているか
	kept       bool   // GitHub が中の数式を探さない要素の中か
}

// findShown は、ソースの from から to までにかかる文字のノードを集める。
func findShown(source []byte, texts []plainText, from, to int) shownRun {
	i, found := slices.BinarySearchFunc(texts, from, func(t plainText, at int) int { return t.segment.Start - at })
	if !found && i > 0 {
		i--
	}

	run := shownRun{first: i, whole: true}
	at := from
	for ; i < len(texts) && texts[i].segment.Start < to; i++ {
		t := texts[i]
		start, stop := max(from, t.segment.Start), min(to, t.segment.Stop)
		if stop < start || stop == from {
			continue // 範囲の手前で終わっている
		}
		if start != at && !t.wrapped {
			run.whole = false
			run.cut = run.cut || len(bytes.Trim(source[at:max(at, start)], "_*~")) > 0
		}
		run.kept = run.kept || t.kept
		at = stop
		if piece := source[start:stop]; t.raw {
			run.shown = append(run.shown, piece...)
		} else {
			runes, _ := decodeText(piece, 0) // GitHub は、エスケープと文字参照を解いて出す
			run.shown = append(run.shown, string(runes)...)
		}
		if t.wraps && stop < to {
			run.shown = append(run.shown, ' ')
		}
	}
	run.end = i
	run.whole = run.whole && at == to
	return run
}

// gitHubMathText は、ソースの from から to まで（両端の mark 個ずつの $ を含む）のインラインの数式を、GitHub が文字のまま出すかと、
// そのときの文字を返す。**公開ファイルで確かめた形だけを文字とする**（MD-003）——確かめていない形（取り消し線の中など）は、数式の
// ままにする。
func gitHubMathText(source []byte, texts []plainText, from, to, mark int) ([]byte, bool) {
	run := findShown(source, texts, from, to)
	if !run.whole || run.kept {
		return run.shown, true
	}

	// 開きの $ の直前が、並びの頭・半角の空白・( のどれでもないもの
	if t := texts[run.first]; !t.head || t.segment.Start < from {
		if !bytes.ContainsRune([]byte(" \t("), rune(source[from-1])) {
			return run.shown, true
		}
	}

	if mark == 2 {
		// $$ のすぐ後ろが空白か改行のものと、中に $ があるもの（4.206.0。BUG-145）。$…$ は、この形なら Go も数式にしていない
		if util.IsSpace(source[from+2]) || bytes.IndexByte(source[from+2:to-2], '$') >= 0 {
			return run.shown, true
		}
	} else if last := run.end - 1; texts[last].segment.Stop > to || run.end < len(texts) && texts[run.end].segment.Start == to && !texts[run.end].head {
		// 閉じの $ が同じ記号にはさまれているもの（`…)$)`・`…-$-`）。$$ には当たらない。**すぐ後ろの字は、同じ並びの中だけを
		// 見る**——`**$p^*$**` の後ろの * は、GitHub が数式を探すときには太字の終わりになっている
		if c := source[to]; util.IsPunct(c) && c == source[to-2] {
			return run.shown, true
		}
	}
	return run.shown, bytes.Contains(source[from:to], []byte(`\begin{`))
}
