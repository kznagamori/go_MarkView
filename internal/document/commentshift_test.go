package document

import (
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/mdfile"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// shiftBase は UT-130 の基本の文書（12 行）。コードブロックの中身は 2〜3 行目。
var shiftBase = lines(
	"```go",
	"a",
	"b",
	"```",
	"",
	"p1",
	"",
	"<!-- L1: s -->",
	"<!-- L2: t -->",
	"<!-- L3: u -->",
	`<!-- L6 "p1": v -->`,
	`<!-- L99 "L6": w -->`,
)

// TestShiftComments は、コードブロックの書き換えで行数が変わるときの、コメントの行番号の直しを検証する
// （UT-130。根拠: FR-145, FR-161, FR-143 / IMP-139, IMP-122。4.172.0）。
func TestShiftComments(t *testing.T) {
	r := renderer.New()

	// code は、PlanCode が作る Patch と、それに行番号の直しを足した Change を返す。
	code := func(t *testing.T, doc string, text string) (Patch, Change) {
		t.Helper()
		p, changed, err := PlanCode(r, []byte(doc), mdfile.KindMarkdown, codeRef(RefCode, 0), text)
		if err != nil || !changed {
			t.Fatalf("前提: PlanCode = changed %v, err %v", changed, err)
		}
		ch, err := ShiftComments(r, []byte(doc), p)
		if err != nil {
			t.Fatalf("ShiftComments がエラーを返した: %v", err)
		}
		return p, ch
	}

	// onlyPatch は、Change が p だけかを見る。
	onlyPatch := func(t *testing.T, ch Change, p Patch) {
		t.Helper()
		if len(ch) != 1 || ch[0].Offset != p.Offset || string(ch[0].Old) != string(p.Old) || string(ch[0].New) != string(p.New) {
			t.Errorf("Change = %+v, want %+v だけ", ch, p)
		}
	}

	t.Run("1: 行数が変わらない", func(t *testing.T) {
		p, ch := code(t, shiftBase, "x\ny")
		onlyPatch(t, ch, p)
	})

	t.Run("9: コメントの無い文書", func(t *testing.T) {
		p, ch := code(t, lines("```go", "a", "```", "", "<!-- TODO -->"), "x\ny")
		onlyPatch(t, ch, p)
	})

	// grown と shrunk は、ケース 2 と 3 の結果。ケース 4（変わるのは、コードブロックと行番号の数字だけ。控えた文字の
	// L6 は変わらない）も、文書の全体を比べることで見る。
	grown := lines("```go", "a", "b", "c", "d", "```", "", "p1", "",
		"<!-- L1: s -->", "<!-- L2: t -->", "<!-- L3: u -->", `<!-- L8 "p1": v -->`, `<!-- L101 "L6": w -->`)

	tests := []struct {
		name string
		doc  string
		text string
		want string
	}{
		{"2: 4 行に増やす", shiftBase, "a\nb\nc\nd", grown},
		{"3: 1 行に減らす", shiftBase, "x",
			lines("```go", "x", "```", "", "p1", "",
				"<!-- L1: s -->", "<!-- L2: t -->", "<!-- L2: u -->", `<!-- L5 "p1": v -->`, `<!-- L98 "L6": w -->`)},
		{"5: 桁が増える",
			lines("```go", "a", "```", "", "p1", "", "p2", "", "p3", "",
				`<!-- L9 "p3": x -->`, "<!-- L9: y -->", `<!-- L7 "p2": z -->`),
			"a\nb",
			lines("```go", "a", "b", "```", "", "p1", "", "p2", "", "p3", "",
				`<!-- L10 "p3": x -->`, "<!-- L10: y -->", `<!-- L8 "p2": z -->`)},
		{"6: 囲いが延びる", shiftBase, "a\n```\nb\nc",
			lines("````go", "a", "```", "b", "c", "````", "", "p1", "",
				"<!-- L1: s -->", "<!-- L2: t -->", "<!-- L3: u -->", `<!-- L8 "p1": v -->`, `<!-- L101 "L6": w -->`)},
		{"12: 囲いが延びて、閉じの囲いの行も範囲に入る",
			lines("```go", "a", "```", "", "p1", "", "<!-- L3: x -->", "<!-- L5: y -->"), "a\n```\nb",
			lines("````go", "a", "```", "b", "````", "", "p1", "", "<!-- L3: x -->", "<!-- L7: y -->")},
		{"13: 空で、改行なしで終わるコードブロック（囲いの行は動かない）",
			"a\n\n<!-- L5 \"x\": c -->\n\n```", "foo", "a\n\n<!-- L5 \"x\": c -->\n\n```\nfoo"},
		{"15: 中身の無い、閉じたコードブロック", lines("```", "```", "", "p1", "", `<!-- L4 "p1": c -->`), "x",
			lines("```", "x", "```", "", "p1", "", `<!-- L5 "p1": c -->`)},
		{"14: int の上限の行番号",
			lines("```", "a", "```", "", "<!-- L9223372036854775807: c -->", "<!-- L4: d -->"), "a\nb",
			lines("```", "a", "b", "```", "", "<!-- L9223372036854775807: c -->", "<!-- L5: d -->")},
		{"7: 書かれている番号で判断する",
			lines("```go", "a", "b", "```", "", "p1", "", `<!-- L2 "p1": x -->`), "a\nb\nc",
			lines("```go", "a", "b", "c", "```", "", "p1", "", `<!-- L2 "p1": x -->`)},
		{"8: コードブロックの上と下にもコメントがある",
			lines("p0", "", `<!-- L11 "p1": x -->`, "", "```go", "a", "```", "", `<!-- L11 "p1": y -->`, "", "p1", "", `<!-- L11 "p1": z -->`),
			"a\nb",
			lines("p0", "", `<!-- L12 "p1": x -->`, "", "```go", "a", "b", "```", "", `<!-- L12 "p1": y -->`, "", "p1", "", `<!-- L12 "p1": z -->`)},
		{"16: 印のあるもの（4.187.0）",
			strings.Replace(shiftBase, `L6 "p1"`, `L6 [red, done] "p1"`, 1), "a\nb\nc\nd",
			strings.Replace(grown, `L8 "p1"`, `L8 [red, done] "p1"`, 1)},
		{"10: CRLF", crlf(shiftBase), "a\nb\nc\nd", crlf(grown)},
		{"10: CR だけ", strings.ReplaceAll(shiftBase, "\n", "\r"), "a\nb\nc\nd", strings.ReplaceAll(grown, "\n", "\r")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ch := code(t, tt.doc, tt.text)
			if got := string(spliceAll(t, []byte(tt.doc), ch)); got != tt.want {
				t.Errorf("結果 = %q\nwant %q", got, tt.want)
			}
			checkInverse(t, []byte(tt.doc), ch) // ケース 11
		})
	}
}
