// 1 つの式の中だけで組になった斜体（文字の中に `$` が無いもの）の振り分けに対するテスト（UT-831 の classify のケース 14・15）。
//
// 根拠: BR-055 / MD-003（2 つ目の表の「数式の中の _ や * が作る斜体」の行）。
//
// **斜体の文字だけを見ても、数式の中かどうかは分からない。** 広く受け入れると、MarkView が普通の斜体を落としたときに
// 気づけない。受け入れてよいのは、MarkView の側が、その斜体を含む `$` から `$` までを文字で出しているときだけである。
// そのため、わずかに外れた形（ケース 15）を先に置く（UT-013）。式を文字で出していることは MarkView の側の並びにしか無いので、
// 対応付けから通して見る。
package main

import (
	"reflect"
	"testing"
)

// around は、GitHub の側の斜体などの要素。inside は、それを含む `$` から `$` までの文字。
func around(tag, text, inside string) element {
	return element{Tag: tag, Text: text, Math: inside}
}

// literal は、MarkView の側が文字で出している式の文字。
func literal(text string) element {
	return element{Tag: "#math-text", In: []string{"math"}, Math: text}
}

// 式は、公開ファイルにある形（`$E_{\tau \sim \pi_\theta}$` の `_` が組になり、間が斜体になる）に倣う。
const (
	formula  = `E{\tau \sim \pi\theta}`
	inside   = `{\tau \sim \pi`
	accepted = "only-github em  → 数式の中の _ や * が作る斜体"
)

// TestMathEmphasis_Check は、数式の中だと言い切れない斜体が「確かめるもの」のままであることを検証する
// （UT-831 の classify のケース 15）。
func TestMathEmphasis_Check(t *testing.T) {
	p := element{Tag: "p", Text: "本文"}
	const check = "only-github em  → 確かめるもの"

	tests := []struct {
		name             string
		github, markview []element
		want             []string
	}{
		{"まわりに $ が無い斜体（文字で出している式は別の所にある）", []element{p, around("em", "普通の斜体", "")}, []element{p, literal(formula)}, []string{check}},
		{"2 つの式の間の、文の中の斜体", []element{p, around("em", "または", "または")}, []element{p, literal("a_i"), literal("b_i")}, []string{check}},
		{"MarkView が、その式を文字で出していない", []element{p, around("em", inside, formula)}, []element{p}, []string{check}},
		{"MarkView が文字で出しているのは、違う式", []element{p, around("em", inside, formula)}, []element{p, literal(`E{\tau \sim \pi\phi}`)}, []string{check}},
		{"MarkView が文字で出している式の、一部だけが同じ", []element{p, around("em", inside, `E{\tau \sim \pi`)}, []element{p, literal(formula)}, []string{check}},
		{"式の中のリンク", []element{p, around("a", inside, formula)}, []element{p, literal(formula)}, []string{"only-github a  → 確かめるもの"}},
		{"MarkView の側にだけある斜体", []element{p}, []element{p, around("em", inside, formula), literal(formula)}, []string{"only-markview em  → 確かめるもの"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judged(t, tt.github, tt.markview); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("振り分け = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestMathEmphasis_Accepted は、文字で出している式の中の斜体・太字・取り消し線を、`$` を含まなくても受け入れることと、
// 文字で出している式そのものは違いに数えないことを検証する（UT-831 の classify のケース 14）。
func TestMathEmphasis_Accepted(t *testing.T) {
	p := element{Tag: "p", Text: "本文"}

	tests := []struct {
		name             string
		github, markview []element
		want             []string
	}{
		{"_ が作る斜体", []element{p, around("em", inside, formula)}, []element{p, literal(formula)}, []string{accepted}},
		{"** が作る太字", []element{p, around("strong", "x", "axb")}, []element{p, literal("axb")}, []string{"only-github strong  → 数式の中の _ や * が作る斜体"}},
		{"~~ が作る取り消し線", []element{p, around("del", "x", "axb")}, []element{p, literal("axb")}, []string{"only-github del  → 数式の中の _ や * が作る斜体"}},
		{"1 つの式に斜体が 2 つ、文字で出している式も 2 つ", []element{p, around("em", "i", "aibici"), around("em", "c", "aibici")}, []element{p, literal("xyz"), literal("aibici")}, []string{accepted, accepted}},
		{"斜体の無い、文字で出している式", []element{p}, []element{p, literal("f(x)")}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judged(t, tt.github, tt.markview); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("振り分け = %q, want %q", got, tt.want)
			}
		})
	}
}
