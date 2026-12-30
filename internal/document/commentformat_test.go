package document

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// TestParseComments はコメントの読み取りを検証する
// （UT-124。根拠: FR-160, MD-093, NFR-030 / IMP-139。4.172.0）。
//
// どのケースも、段落と空行の後ろに注釈を置いた文書を Locate に通し、その Comments を渡す。**注釈がどこにあれば
// 読むかは renderer の UT-233 が見る。** ここで見るのは、注釈の中身の読み方である。
//
// **読まないもの（1〜5）と読むもの（6〜17）は両方向である。** 形を緩く読むと、書き手のほかの注釈に●が付くだけで
// なく、「すべて削除」（FR-162）が書き手の注釈を消す。
func TestParseComments(t *testing.T) {
	r := renderer.New()

	parse := func(t *testing.T, notes ...string) ([]Comment, []int) {
		t.Helper()
		text := []byte("本文\n\n" + strings.Join(notes, "\n") + "\n")
		locs, err := r.Locate(text)
		if err != nil {
			t.Fatalf("前提: Locate がエラーを返した: %v", err)
		}
		if len(locs.Comments.Items) != len(notes) {
			t.Fatalf("前提: 注釈のブロックの数 = %d, want %d", len(locs.Comments.Items), len(notes))
		}
		return ParseComments(text, locs.Comments)
	}

	// 読まないもの（UT-013）。ほかの形の注釈として扱う（MD-093 の「読み方」の 2・3）。
	ignored := []struct{ name, note string }{
		{"1: TODO", "<!-- TODO: x -->"},
		{"1: 中身が無い", "<!-- -->"},
		{"1: 文が無い", "<!-- L3 -->"},
		{"2: 行番号が 0", "<!-- L0: x -->"},
		{"2: 行番号が負", "<!-- L-1: x -->"},
		{"2: 行番号が数字でない", "<!-- Lx: x -->"},
		{"2: 小文字の l", "<!-- l3: x -->"},
		{"2: 行番号が int に収まらない", "<!-- L99999999999999999999: x -->"},
		{"3: 前の空白が無い", "<!--L3: x-->"},
		{"3: 前の空白が 2 つ", "<!--  L3: x -->"},
		{"3: : の前に空白", "<!-- L3 : x -->"},
		{"3: : の後ろに空白が無い", "<!-- L3:x -->"},
		{"3: 文が空", "<!-- L3: -->"},
		{"3: 文が空白だけ", "<!-- L3:   -->"},
		{"4: \" が閉じていない", `<!-- L3 "a: x -->`},
		{"4: 控えた文字が空", `<!-- L3 "": x -->`},
		{"4: : の前に余分な文字", `<!-- L3 "a"x: y -->`},
		{"5: [ だけ", `<!-- L3 "a[b": x -->`},
		{"5: ] だけ", `<!-- L3 "a]b": x -->`},
		{"5: 組が 2 つ", `<!-- L3 "a[b]c[d]": x -->`},
		{"5: 組の中が空", `<!-- L3 "a[]b": x -->`},
	}
	for _, tt := range ignored {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := parse(t, tt.note); len(got) != 0 {
				t.Errorf("ParseComments = %+v, want 無し", got)
			}
		})
	}

	read := []struct {
		name string
		note string
		want Comment
	}{
		{"6: 行番号だけ", "<!-- L38: コメント -->", Comment{Line: 38, Text: "コメント"}},
		{"7: 選んだ文字", `<!-- L38 "選んだ文字": コメント -->`,
			Comment{Line: 38, Kind: AnchorText, Quote: "選んだ文字", Text: "コメント"}},
		{"8: 前後を添えたもの", `<!-- L38 "日本語の[選んだ文字]を書く": コメント -->`,
			Comment{Line: 38, Kind: AnchorText, Before: "日本語の", Quote: "選んだ文字", After: "を書く", Text: "コメント"}},
		{"9: 行の頭の文字", `<!-- L38 "行の頭の文字…": コメント -->`,
			Comment{Line: 38, Kind: AnchorLine, Quote: "行の頭の文字", Text: "コメント"}},
		{"10: … で終わる選んだ文字", `<!-- L38 "[続きは…]": コメント -->`,
			Comment{Line: 38, Kind: AnchorText, Quote: "続きは…", Text: "コメント"}},
		{"11: \\ の付いた \" と [ ]", `<!-- L38 "a\"b\\c\[d\]e": x -->`,
			Comment{Line: 38, Kind: AnchorText, Quote: `a"b\c[d]e`, Text: "x"}},
		{"19: ほかの文字の前の \\ は、書かれたまま", `<!-- L38 "C:\dir\\\"x": y -->`,
			Comment{Line: 38, Kind: AnchorText, Quote: `C:\dir\"x`, Text: "y"}},
		{"12: 引用の終わりは最初の \"", `<!-- L38 "a": b "c": d -->`,
			Comment{Line: 38, Kind: AnchorText, Quote: "a", Text: `b "c": d`}},
		{"13: 文の中の改行と空行", "<!-- L38: 1 行目\n\n3 行目 -->",
			Comment{Line: 38, Text: "1 行目\n\n3 行目"}},
		{"14: --&gt;", "<!-- L3: a --&gt; b -->", Comment{Line: 3, Text: "a --> b"}},
		{"14: --!&gt;", "<!-- L3: a --!&gt; b -->", Comment{Line: 3, Text: "a --!> b"}},
		{"14: --&amp;gt;", "<!-- L3: a --&amp;gt; b -->", Comment{Line: 3, Text: "a --&gt; b"}},
		{"14: &amp;amp;", "<!-- L3: a &amp;amp; b -->", Comment{Line: 3, Text: "a &amp; b"}},
		{"15: 手で書いた &gt;", "<!-- L3: a &gt; b -->", Comment{Line: 3, Text: "a &gt; b"}},
		{"15: 手で書いた &lt;b&gt;", "<!-- L3: a &lt;b&gt; -->", Comment{Line: 3, Text: "a &lt;b&gt;"}},
		{"15: 手で書いた &", "<!-- L3: a & b -->", Comment{Line: 3, Text: "a & b"}},
		{"16: 全角の空白と改行しない空白", "<!-- L3 \"a\u3000b\u00a0c\": x -->",
			Comment{Line: 3, Kind: AnchorText, Quote: "a\u3000b\u00a0c", Text: "x"}},
	}
	for _, tt := range read {
		t.Run(tt.name, func(t *testing.T) {
			got, at := parse(t, tt.note)
			sameComments(t, got, []Comment{tt.want})
			if fmt.Sprint(at) != "[0]" {
				t.Errorf("at = %v, want [0]", at)
			}
		})
	}

	t.Run("17: ファイルに書かれた順と、飛ばしたものも数えた番号", func(t *testing.T) {
		got, at := parse(t, "<!-- L9: a -->", "<!-- TODO -->", "<!-- L2: b -->")
		sameComments(t, got, []Comment{{Line: 9, Text: "a"}, {Line: 2, Text: "b"}})
		if fmt.Sprint(at) != "[0 2]" {
			t.Errorf("at = %v, want [0 2]", at)
		}
	})

	t.Run("18: 1 つも無ければ空スライス", func(t *testing.T) {
		for name, notes := range map[string][]string{
			"注釈の無い文書": nil, "形の合わない注釈だけ": {"<!-- TODO -->", "<!-- L3 -->"},
		} {
			got, _ := parse(t, notes...)
			if got == nil || len(got) != 0 {
				t.Errorf("%s: ParseComments = %#v, want 空スライス（nil でない。画面の走査が止まる。IMP-302）", name, got)
			}
		}
	})
}

// TestComment_Encode はコメントを書く形を検証する
// （UT-125 のケース 1〜10。根拠: FR-161, FR-163, MD-093, NFR-030 / IMP-139。4.172.0）。**色を選んでいなくても、黄の印を書く**（4.317.0）。
func TestComment_Encode(t *testing.T) {
	tests := []struct {
		name string
		c    Comment
		want string
	}{
		{"1: 行番号だけ", Comment{Text: "コメント"}, "<!-- L38 [yellow]: コメント -->"},
		{"2: 選んだ文字", Comment{Kind: AnchorText, Quote: "選んだ文字", Text: "コメント"},
			`<!-- L38 [yellow] "選んだ文字": コメント -->`},
		{"3: 前後", Comment{Kind: AnchorText, Before: "日本語の", Quote: "選んだ文字", After: "を書く", Text: "x"},
			`<!-- L38 [yellow] "日本語の[選んだ文字]を書く": x -->`},
		{"3: 前だけ", Comment{Kind: AnchorText, Before: "日本語の", Quote: "選んだ文字", Text: "x"},
			`<!-- L38 [yellow] "日本語の[選んだ文字]": x -->`},
		{"3: 後だけ", Comment{Kind: AnchorText, Quote: "選んだ文字", After: "を書く", Text: "x"},
			`<!-- L38 [yellow] "[選んだ文字]を書く": x -->`},
		{"4: 行の頭の文字", Comment{Kind: AnchorLine, Quote: "行の頭の文字", Text: "コメント"},
			`<!-- L38 [yellow] "行の頭の文字…": コメント -->`},
		{"5: … で終わる選んだ文字", Comment{Kind: AnchorText, Quote: "続きは…", Text: "x"},
			`<!-- L38 [yellow] "[続きは…]": x -->`},
		{"6: \" \\ [ ]", Comment{Kind: AnchorText, Quote: `a"b\c[d]`, Text: "x"},
			`<!-- L38 [yellow] "a\"b\\c\[d\]": x -->`},
		{"7: 文の --> と --!>", Comment{Text: "a --> b --!> c"}, "<!-- L38 [yellow]: a --&gt; b --!&gt; c -->"},
		{"7: 控えた文字の --> と --!>", Comment{Kind: AnchorText, Quote: "a --> b --!> c", Text: "x"},
			`<!-- L38 [yellow] "a --&gt; b --!&gt; c": x -->`},
		{"8: 文の &gt; と &amp;", Comment{Text: "a &gt; b &amp; c"}, "<!-- L38 [yellow]: a &amp;gt; b &amp;amp; c -->"},
		{"8: ほかの記号は変えない", Comment{Text: "<b> a > b a & b"}, "<!-- L38 [yellow]: <b> a > b a & b -->"},
		{"9: 前後の空白と空行", Comment{Text: "\n\n  a\n\nb  \n"}, "<!-- L38 [yellow]: a\n\nb -->"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.c.Line = 38
			if got := tt.c.Encode("\n"); got != tt.want {
				t.Errorf("Encode = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("10: 文の中の改行は newline", func(t *testing.T) {
		got := Comment{Line: 38, Text: "\n\n  a\n\nb  \n"}.Encode("\r\n")
		if want := "<!-- L38 [yellow]: a\r\n\r\nb -->"; got != want {
			t.Errorf("Encode = %q, want %q", got, want)
		}
	})
}

// TestComment_RoundTrip は、書いたものを読み直すと同じコメントになり、注釈が途中で終わらないことを検証する
// （UT-125 のケース 11。FR-161, MD-093, NFR-030）。
//
// **この組み合わせが要である。** 決めた例（1〜10）だけなら、`\` の後ろの `"` や `&amp;gt;` の二重の解き方の漏れが残る。
func TestComment_RoundTrip(t *testing.T) {
	r := renderer.New()

	texts := []string{
		"コメント", "--", "-->", "--!>", "<!--", "&gt;", "&amp;gt;", "&amp;", `]: "x`, "L3: y", "末尾が -", "末尾が --",
		"1 行目\n2 行目\n\n4 行目", "a --> b --!> c <b> &lt; & d", `\`, "…",
	}
	quotes := []string{
		"選んだ文字", `"`, `\`, `\"`, "[", "]", "…", "-->", "--!>", ":", `": `, "😀", "&gt;", "&amp;gt;", "a…", `--\>`, "全角\u3000の空白",
	}

	var all []Comment
	for _, text := range texts {
		all = append(all, Comment{Line: 1, Text: text})
		for _, q := range quotes {
			all = append(all,
				Comment{Line: 1, Kind: AnchorText, Quote: q, Text: text},
				Comment{Line: 1, Kind: AnchorLine, Quote: q, Text: text},
				Comment{Line: 1, Kind: AnchorText, Before: q, Quote: "選んだ文字", Text: text},
				Comment{Line: 1, Kind: AnchorText, Quote: "選んだ文字", After: q, Text: text},
				Comment{Line: 1, Kind: AnchorText, Before: "前", Quote: q, After: q, Text: text},
			)
		}
	}
	if len(all) != 1376 { // 文 16 ×（控えなし 1 ＋ 控えの形 5 × 控える文字 17）
		t.Fatalf("前提: 組み合わせの数 = %d, want 1376", len(all))
	}

	// 前後に空白と空行のある文は、除いたものとして読み直される（ケース 9 の分）
	trimmed := Comment{Line: 1, Text: "\n\n  a\n\nb  \n"}
	doc := "本文\n\n" + trimmed.Encode("\n") + "\n"
	sameComments(t, readComments(t, r, doc), []Comment{{Line: 1, Text: "a\n\nb"}})

	for _, c := range all {
		enc := c.Encode("\n")
		doc := []byte("本文\n\n" + enc + "\n\n後ろの段落\n")
		locs, err := r.Locate(doc)
		if err != nil {
			t.Fatalf("Locate がエラーを返した: %v\n注釈: %s", err, enc)
		}
		got, _ := ParseComments(doc, locs.Comments)
		if !reflect.DeepEqual(got, []Comment{c}) {
			t.Errorf("読み直した結果 = %+v\nwant %+v\n注釈: %s", got, c, enc)
			continue
		}
		// 注釈の後ろの段落が、段落のまま残る（注釈が途中で終わっていない）
		if want := []string{"Paragraph", "Paragraph"}; !reflect.DeepEqual(locs.Blocks, want) {
			t.Errorf("本文のブロック = %v, want %v\n注釈: %s", locs.Blocks, want, enc)
		}
	}
}
