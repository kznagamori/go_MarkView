package renderer

// このファイルは、GitHub が数式に渡す TeX を求めて、書いたとおりでないものに目印を付ける（IMP-146, IMP-120, MD-003。4.213.0。
// BUG-152）。
//
// GitHub は、先に Markdown として読み、できた文字を TeX として渡す。そのため `$\{x\}$` の `\{` は `{` になり、波かっこが消える。
// 既定の表示は書いたとおりに渡す（書き手の意図どおり）。

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

// attrDataTeXGitHub は、GitHub が書いたとおりには渡さない数式の目印（IMP-120）。値は `<鍵>:<GitHub が渡す TeX>`。
const attrDataTeXGitHub = "data-tex-github"

// gitHubMarks は、独立した行の数式の中で組になって消えた記号 gap の代わりに、GitHub が TeX に戻す記号を返す。GitHub は、斜体を `_` に
// 戻す（`*` で書いたものも。`e^*` が `e^_` になる）。`~~` は戻さない。**太字の `**` は公開ファイルに例が無く、確かめていない**ので、
// 書いたとおりにする。
func gitHubMarks(gap []byte) []byte {
	var out []byte
	for len(gap) > 0 {
		run := gap[:len(gap)-len(bytes.TrimLeft(gap, string(gap[:1])))] // 同じ記号の続き
		gap = gap[len(run):]
		switch {
		case run[0] == '~':
		case len(run) == 1:
			out = append(out, '_')
		default:
			out = append(out, run...)
		}
	}
	return out
}

// addBreaks は、独立した行に描く TeX の、行の終わりの `\` を 1 つ増やす。Markdown として読むと `\\` が `\` になり、行列や揃えた式の改行が
// 失われるので、GitHub が戻している。**` ```math ` でも同じことをする**（`\\` が `\\\` になる。増えた分は空白 1 つになる）。
func addBreaks(tex []byte) []byte {
	return bytes.ReplaceAll(tex, []byte("\\\n"), []byte("\\\\\n"))
}

// endsWithBreak は、行の終わりの文字 b が、強制改行の `\` で終わるか（`\` が奇数個か）を返す。goldmark は、行の終わりの `\\\` を強制改行と
// 読まず、3 つとも文字にする。GitHub は、CommonMark のとおり、文字の `\` と強制改行と読む。
func endsWithBreak(b []byte) bool {
	return (len(b)-len(bytes.TrimRight(b, "\\")))%2 == 1
}

// gitHubTeX は、数式（両端の mark 個ずつの $ を含む範囲）の、GitHub が渡す TeX を返す。タグ・リンク・コードで切れているものは、GitHub が
// どう出すかを確かめていないので nil を返す。
//
// display は、GitHub が独立した行に描くか（addBreaks）。
func (run shownRun) gitHubTeX(mark int, display bool) []byte {
	if run.cut || len(run.tex) < 2*mark {
		return nil
	}
	tex := run.tex[mark : len(run.tex)-mark]
	if mark == 2 {
		tex = bytes.TrimSpace(tex)
	}
	if display {
		tex = addBreaks(tex)
		if endsWithBreak(tex) { // 最後の行の終わりの `\\` は、GitHub では無くなる
			tex = bytes.TrimSpace(tex[:len(tex)-1])
		}
	}
	return tex
}

// markGitHubTeX は、GitHub が渡す TeX が、書いたとおりの written と空白のほかで違えば、n に目印を付ける。
func markGitHubTeX(n ast.Node, key string, tex, written []byte) {
	if tex != nil && !bytes.Equal(bytes.Join(bytes.Fields(tex), nil), bytes.Join(bytes.Fields(written), nil)) {
		n.SetAttributeString(attrDataTeXGitHub, append([]byte(key+":"), tex...))
	}
}

// writeGitHubMathAttrs は、数式の要素に、GitHub の出し方の目印（あれば、どちらか 1 つ）を書く。
func writeGitHubMathAttrs(w util.BufWriter, n ast.Node) {
	for _, name := range []string{attrDataTeXGitHub, attrDataMathGitHub} {
		if v, ok := n.AttributeString(name); ok {
			_, _ = w.WriteString(` ` + name + `="`)
			_, _ = w.Write(util.EscapeHTML(v.([]byte)))
			_ = w.WriteByte('"')
		}
	}
}
