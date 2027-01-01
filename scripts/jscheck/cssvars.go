package main

import (
	"fmt"
	"strings"
)

// 本ファイルは「CSS の変数を書く所」の判定を持つ（BR-052, NFR-012。UT-830。4.186.0）。
//
// **本文の祖先（#viewer・#viewer-frame・#app・:root）に書いた変数は、本文の全体へ受け継がれ、書くたびに本文の体裁を
// 計算し直させる。** 約 1 MB の文書で、ウィンドウの幅を変えると 2 秒以上止まっていた
// （docs/bugs/2026-12-26-bug-121-first-resize-style-recalc.md）。書く相手は字句からは決められないので、ここで見るのは
// 「どのファイルが、どの変数を書いているか」だけとし、増えたときに人が確かめる。

// cssVar は、CSS の変数を書いてよい所 1 つ。
type cssVar struct {
	file string // frontend/js/ からの相対パス
	name string // 変数の名前。`${…}` の所は `*`
	why  string // 本文の全体を計算し直させない理由。**空にしない**
}

// unknownVar は、setProperty の最初の引数が文字列でなく、名前が読み取れないことを表す名前。一覧に書いても通さない。
const unknownVar = "?"

// cssVars は書いてよい所の一覧。
//
// 増やすときは、**書く相手が使う要素に限られているか、`@property` で `inherits: false` にしてあるか**を確かめ、
// 理由を書く（IMP-246）。
var cssVars = []cssVar{
	{"codeedit.js", "--code-editor-max", "編集欄だけに書く"},
	{"codeedit.js", "--code-editor-height", "編集欄だけに書く"},
	{"commentbubble.js", "--comment-input-max", "コメントの入力欄だけに書く"},
	{"commentbubble.js", "--comment-input-height", "コメントの入力欄だけに書く"},
	{"commentbubble.js", "--bubble-top", "コメントの吹き出しだけに書く"},
	{"commentdots.js", "--dot-top", "●だけに書く"},
	{"commentdots.js", "--comment-pane-height", "コメントペインだけに書く"},
	{"commentfloat.js", "--float-left", "選択のそばに出すボタンだけに書く"},
	{"commentfloat.js", "--float-top", "選択のそばに出すボタンだけに書く"},
	{"comments.js", "--overlay-scrollbar-width", "起動のときに 1 回だけ書く"},
	{"decorate.js", "--item-head-drop", "表から始まるリストの項目の、表の器か水平線 1 つだけに書き、値が変わらなければ書かない（IMP-220。L1 だけ）"},
	{"diagramstyle.js", "--ds-*-box", "図の見た目の枚の、色の見本だけに書く"},
	{"diagramstyle.js", "--ds-*-border", "図の見た目の枚の、色の見本だけに書く"},
	{"drawing.js", "--diagram-height", "図のブロック 1 つだけに書く"},
	{"editmode.js", "--viewer-scrollbar-width", "編集モードのラベルだけに書き、値が変わらなければ書かない（IMP-260）"},
	{"expand.js", "--placeholder-width", "拡大画面の間、図の代わりに置く要素だけに書く"},
	{"expand.js", "--placeholder-height", "拡大画面の間、図の代わりに置く要素だけに書く"},
	{"expand.js", "--expand-width", "拡大画面の中だけに書く"},
	{"expand.js", "--expand-height", "拡大画面の中だけに書く"},
	{"expand.js", "--expand-x", "拡大画面の中だけに書く"},
	{"expand.js", "--expand-y", "拡大画面の中だけに書く"},
	{"imageframe.js", "--media-percent", "画像の器 1 つだけに書く"},
	{"imageframe.js", "--media-hspace", "画像の器 1 つだけに書く"},
	{"linenumbers.js", "--line-col-width", "`inherits: false` の変数として宣言し、値が変わらなければ書かない（IMP-267, DSP-130）"},
	{"linenumbers.js", "--line-top", "行番号 1 つだけに書く"},
	{"mediabuttons.js", "--media-actions-top", "画像のボタンの組だけに書く"},
	{"mediasize.js", "--media-natural-width", "画像の器 1 つだけに書く"},
	{"outline.js", "--depth", "アウトラインの項目 1 つだけに書く"},
	{"panes.js", "--pane-*-width", "2 つのペインの、それぞれの要素だけに書き、値が変わらなければ書かない（IMP-240）"},
	{"pngpanel.js", "--pngpanel-left", "図の保存の枚だけに書く"},
	{"pngpanel.js", "--pngpanel-top", "図の保存の枚だけに書く"},
	{"tableexpand.js", "--placeholder-width", "表の拡大画面の間、表の代わりに置く要素だけに書く"},
	{"tableexpand.js", "--placeholder-height", "表の拡大画面の間、表の代わりに置く要素だけに書く"},
	{"tableexpand.js", "--table-zoom", "表の拡大画面の中だけに書く"},
	{"treenodes.js", "--depth", "ツリーの行 1 つだけに書く"},
	{"zoom.js", "--zoom", "本文の文字の大きさそのものであり、本文の全体を計算し直すためにある（FR-081）"},
}

// cssVarWrites は、一覧（allowed）に無い所で CSS の変数を書いているものを extra に、一覧にあるのに書いている所が無いものを
// missing に返す。
//
// **missing も失敗にする**——使わなくなった行を残すと、同じ名前を別の要素に書き始めても気づかない。検査が何も拾えなく
// なったときも、ここで分かる（一覧のすべてが missing になる。UT-002 の NOTE）。
func cssVarWrites(files []file, allowed []cssVar) (extra []finding, missing []cssVar, err error) {
	type key struct{ file, name string }
	used := map[key]bool{}
	for _, v := range allowed {
		used[key{v.file, v.name}] = false
	}

	for _, f := range files {
		toks, err := tokenize(f.src)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", f.name, err)
		}
		lines := strings.Split(f.src, "\n")
		for i := range toks {
			name, ok := cssVarWrite(toks, i)
			if !ok {
				continue
			}
			k := key{f.name, name}
			if _, listed := used[k]; listed && name != unknownVar {
				used[k] = true
				continue
			}
			line := toks[i].line
			extra = append(extra, finding{file: f.name, line: line, text: strings.TrimSpace(lines[line-1])})
		}
	}

	for _, v := range allowed {
		if !used[key{v.file, v.name}] {
			missing = append(missing, v)
		}
	}
	return extra, missing, nil
}

// cssVarWrite は、字句 i が CSS の変数を書く setProperty の呼び出しかを返す。name は変数の名前。
//
// 最初の引数が `--` で始まらない文字列（`"width"` など）は、変数ではないので拾わない。**文字列でないもの（名前を変数や
// 三項演算子で渡す形）は、名前が分からないので unknownVar として拾う**——書き方を変えて抜けられないようにする。
func cssVarWrite(toks []token, i int) (name string, ok bool) {
	if !toks[i].ident("setProperty") || i+2 >= len(toks) || !toks[i+1].is("(") {
		return "", false
	}
	end := i + 2
	for depth := 0; end < len(toks); end++ { // 最初の引数の終わりまで
		t := toks[end]
		if depth == 0 && (t.is(",") || t.is(")")) {
			break
		}
		switch {
		case t.is("(") || t.is("[") || t.is("{"):
			depth++
		case t.is(")") || t.is("]") || t.is("}"):
			depth--
		}
	}
	arg := toks[i+2 : end]
	switch {
	case len(arg) == 1 && arg[0].kind == kindString:
		name = arg[0].text
	case len(arg) > 0 && arg[0].kind == kindTemplate:
		name = templateName(arg)
	default:
		return unknownVar, true
	}
	return name, strings.HasPrefix(name, "--") || name == unknownVar
}

// templateName は、テンプレート文字列の `${…}` を `*` に替えた名前を返す。後ろに何かを足した式なら unknownVar。
func templateName(arg []token) string {
	var b strings.Builder
	for i := 0; i < len(arg); i++ {
		switch {
		case arg[i].kind == kindTemplate:
			b.WriteString(arg[i].text)
		case arg[i].is("("):
			b.WriteString("*")
			i = closing(arg, i)
		default:
			return unknownVar
		}
	}
	return b.String()
}
