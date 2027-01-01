package main

import (
	"errors"
	"fmt"
	"strings"
)

// 本ファイルは「Tab キーの判定の場所」の判定を持つ（BR-052, IMP-244, NFR-061。UT-830）。

const (
	utilFile   = "util.js"  // isTabKey を置くモジュール（IMP-244）
	tabKeyFunc = "isTabKey" // event.key を "Tab" と比べてよい、ただ 1 つの関数
	tabKeyName = "Tab"
)

// errNoTabKey は、util.js の isTabKey の中に event.key と "Tab" の比較が見つからないことを表す番兵エラー（IMP-021）。
//
// **違反が 0 件でも通さない。** 判定が消えたか、書き方が変わって拾えていないかのどちらかであり、
// どちらも「Tab の判定は 1 か所だけ」を確かめられていない（UT-830 のケース 6）。
var errNoTabKey = errors.New("util.js の isTabKey に event.key と \"Tab\" の比較が見つからない")

// errNoTabCode は、isTabKey が event.code を "Tab" と比べていないことを表す番兵エラー（IMP-021）。
//
// **場所が 1 か所に集まっていても、key だけの判定は Linux で働かない**——WebKitGTK は Shift+Tab の key を
// "Unidentified" で届ける（IMP-244, NFR-061。BUG-052）。場所だけを見ると、直しが半分でも緑になる（UT-830 の
// ケース 9。4.135.0）。
var errNoTabCode = errors.New("util.js の isTabKey が event.code を \"Tab\" と比べていない（WebKitGTK の Shift+Tab で働かない）")

// tabKeyUses は、"Tab" との比較のうち util.js の isTabKey の外にあるものを、ファイルの順に返す。
//
// isTabKey の中では、event.key との比較を 1 回だけ認める。**event.code との比較は、isTabKey の中では
// 数えず、外では違反にする**（判定を 1 か所に集める。UT-830 のケース 1・5・7）。
//
// 違反とエラーは両方返ることがある（isTabKey がまだ無く、各所に散らばっている形）。
func tabKeyUses(files []file) ([]finding, error) {
	var found []finding
	inFunc := 0      // isTabKey の中の、event.key との比較の数
	hasCode := false // isTabKey の中に、event.code との比較があるか

	for _, f := range files {
		toks, err := tokenize(f.src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.name, err)
		}

		from, to := 0, 0 // isTabKey の範囲。util.js のほかでは空
		if f.name == utilFile {
			from, to = funcRange(toks, tabKeyFunc)
		}
		lines := strings.Split(f.src, "\n")

		for i := range toks {
			operand, ok := tabComparison(toks, i)
			if !ok {
				continue
			}
			if from <= i && i < to {
				if operand == "code" {
					hasCode = true

					continue
				}
				inFunc++
				if inFunc == 1 {
					continue
				}
			}
			line := toks[i].line
			found = append(found, finding{file: f.name, line: line, text: strings.TrimSpace(lines[line-1])})
		}
	}

	switch {
	case inFunc == 0:
		return found, errNoTabKey
	case !hasCode:
		return found, errNoTabCode
	}

	return found, nil
}

// tabComparison は、字句 i が何かと比べられている "Tab" かを返す。operand は比べる相手の末尾の名前
// （`event.code === "Tab"` なら "code"）で、分からなければ空文字。
//
// **比べ方の書き方を変えて抜けられないようにする**（UT-830 のケース 3）。`==` / `!=` / `===` / `!==` の
// 左右どちらにあっても、switch の case でも、配列に並べて includes / indexOf で探す形でも拾う。
// 比較でない "Tab"（ツールチップや aria-label の文言）は拾わない（ケース 4）。
func tabComparison(toks []token, i int) (operand string, ok bool) {
	if toks[i].kind != kindString || toks[i].text != tabKeyName {
		return "", false
	}
	if i > 0 {
		switch prev := toks[i-1]; {
		case isEquality(prev):
			if i > 1 && toks[i-2].kind == kindIdent {
				operand = toks[i-2].text
			}
			return operand, true
		case prev.ident("case"):
			return "", true
		}
	}
	if i+1 < len(toks) && isEquality(toks[i+1]) {
		return lastName(toks, i+2), true
	}
	if arg := searchedArray(toks, i); arg > 0 {
		return lastName(toks, arg), true
	}
	return "", false
}

func isEquality(t token) bool { return t.is("===") || t.is("!==") || t.is("==") || t.is("!=") }

// lastName は、字句 i から始まる `a.b.c` の末尾の名前を返す。
func lastName(toks []token, i int) string {
	name := ""
	for ; i < len(toks); i++ {
		switch {
		case toks[i].kind == kindIdent:
			name = toks[i].text
		case toks[i].is(".") || toks[i].is("?."):
		default:
			return name
		}
	}
	return name
}

// searchedArray は、文字列 i が `["Tab", …].includes(x)`（indexOf も）の配列の要素なら、引数の位置を返す。
// そうでなければ 0。
func searchedArray(toks []token, i int) int {
	for i++; i < len(toks); i++ {
		switch t := toks[i]; {
		case t.is(",") || t.kind == kindString:
		case t.is("]"):
			if i+3 < len(toks) && toks[i+1].is(".") && (toks[i+2].ident("includes") || toks[i+2].ident("indexOf")) && toks[i+3].is("(") {
				return i + 4
			}
			return 0
		default:
			return 0
		}
	}
	return 0
}

// funcRange は `function name(…) { … }` の本体の字句の範囲を返す。無ければ空の範囲。
func funcRange(toks []token, name string) (from, to int) {
	for i := 0; i+2 < len(toks); i++ {
		if !toks[i].ident("function") || !toks[i+1].ident(name) || !toks[i+2].is("(") {
			continue
		}
		params := closing(toks, i+2)
		if params+1 < len(toks) && toks[params+1].is("{") {
			return params + 1, closing(toks, params+1)
		}
	}
	return 0, 0
}

// closing は、字句 i の開きかっこに対応する閉じかっこの位置を返す。
func closing(toks []token, i int) int {
	for depth := 0; i < len(toks); i++ {
		switch t := toks[i]; {
		case t.is("(") || t.is("[") || t.is("{"):
			depth++
		case t.is(")") || t.is("]") || t.is("}"):
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(toks)
}
