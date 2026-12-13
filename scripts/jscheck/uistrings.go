package main

import (
	"errors"
	"fmt"
)

// 本ファイルは「使われていない UI 文言」の判定を持つ（BR-052, IMP-290。UT-830）。

// stringsFile は UI 文言を定義するモジュール（IMP-290）。
const stringsFile = "strings.js"

// errNoStrings は strings.js の S の項目を 1 つも読み取れなかったことを表す番兵エラー（IMP-021）。
//
// **0 件を「違反なし」にしない。** strings.js の書き方が変わって拾えなくなったときに、
// 検査が緑のまま何も見なくなる（UT-830 のケース 7）。
var errNoStrings = errors.New("strings.js の S の項目を読み取れない")

// item は S の項目 1 つ。from から to の手前までが、名前の後ろ（値）の字句の範囲。
type item struct {
	name     string
	line     int
	from, to int
}

// unusedStrings は、S の項目のうちどこからも参照されていないものを、定義の順に返す。
//
// 数えるのは `S.<名前>`（`S?.` と `S["<名前>"]` も同じ）だけとし、strings.js の中の対応表
// （知らせの種別から文言を引く statusText）からのものも数える。数えないのは次の 2 つである。
//
//   - コメントと文字列の中の `S.<名前>`（使う処理を消して説明だけが残った形を見逃さない）
//   - その項目自身の定義の中の参照
//
// **名前を組み立てる参照（`S[key]`）・別名（`import { S as T }`）・分割代入は読めず、使って
// いても違反に出る。** 見逃す側には倒れない。`S.<名前>` の形で書くこと。
func unusedStrings(files []file) ([]finding, error) {
	defs := findFile(files, stringsFile)
	if defs == nil {
		return nil, fmt.Errorf("%w: %s が無い", errNoStrings, stringsFile)
	}
	tokens, err := tokenize(defs.src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", defs.name, err)
	}
	items, err := stringItems(tokens)
	if err != nil {
		return nil, err
	}

	used := map[string]bool{}
	for _, f := range files {
		if f.name == stringsFile {
			continue
		}
		toks, err := tokenize(f.src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.name, err)
		}
		for i := range toks {
			if name, ok := stringRef(toks, i); ok {
				used[name] = true
			}
		}
	}
	for i := range tokens {
		if name, ok := stringRef(tokens, i); ok && !inOwnItem(items, name, i) {
			used[name] = true
		}
	}

	var unused []finding
	for _, it := range items {
		if !used[it.name] {
			unused = append(unused, finding{file: stringsFile, line: it.line, text: it.name})
		}
	}
	return unused, nil
}

// inOwnItem は、字句 i が name という項目自身の値の中にあるかを返す。
func inOwnItem(items []item, name string, i int) bool {
	for _, it := range items {
		if it.name == name && it.from <= i && i < it.to {
			return true
		}
	}
	return false
}

// stringRef は、字句 i から `S.<名前>` が始まっていれば、その名前を返す。
func stringRef(toks []token, i int) (string, bool) {
	if !toks[i].ident("S") || i+2 >= len(toks) {
		return "", false
	}
	// `keys.S.label` の S は、別のオブジェクトの持ち物である。
	if i > 0 && (toks[i-1].is(".") || toks[i-1].is("?.")) {
		return "", false
	}

	next, name := toks[i+1], toks[i+2]
	switch {
	case (next.is(".") || next.is("?.")) && name.kind == kindIdent:
		return name.text, true
	case next.is("[") && name.kind == kindString && i+3 < len(toks) && toks[i+3].is("]"):
		return name.text, true
	}
	return "", false
}

// stringItems は `const S = { … }` の項目を読む。
//
// **読めない形（展開 `...`・計算した名前 `[x]:`・get / set）に当たったらエラーにする。** 飛ばすと、
// その項目だけが検査から外れたことに誰も気づかない。
func stringItems(toks []token) ([]item, error) {
	i := 0
	for ; ; i++ {
		if i+3 >= len(toks) {
			return nil, fmt.Errorf("%w: const S = { … } が見つからない", errNoStrings)
		}
		if toks[i].ident("const") && toks[i+1].ident("S") && toks[i+2].is("=") && toks[i+3].is("{") {
			break
		}
	}
	i += 4

	var items []item
	for i < len(toks) && !toks[i].is("}") {
		key := toks[i]
		named := key.kind == kindIdent || key.kind == kindString || key.kind == kindNumber
		if !named || i+1 >= len(toks) || !endsKey(toks[i+1]) {
			return nil, fmt.Errorf("%w: %d 行目の %q を項目として読めない", errNoStrings, key.line, key.text)
		}

		end := valueEnd(toks, i+1)
		items = append(items, item{name: key.text, line: key.line, from: i + 1, to: end})
		i = end
		if i < len(toks) && toks[i].is(",") {
			i++
		}
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: 項目が 1 つも無い", errNoStrings)
	}
	return items, nil
}

// endsKey は、項目の名前の直後に来てよい字句か（`名前: 値`・`名前(引数) { … }`・`名前,`）を返す。
func endsKey(t token) bool { return t.is(":") || t.is("(") || t.is(",") || t.is("}") }

// valueEnd は、字句 i から始まる項目の値の終わり（区切りの `,` か、S を閉じる `}`）の位置を返す。
func valueEnd(toks []token, i int) int {
	for depth := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.is("(") || t.is("[") || t.is("{"):
			depth++
		case depth == 0 && (t.is(",") || t.is("}")):
			return i
		case t.is(")") || t.is("]") || t.is("}"):
			depth--
		}
	}
	return i
}
