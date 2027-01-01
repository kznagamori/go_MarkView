package document

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// commentmark_test.go は、コメントの色と完了の印（`[red, done]`）を検証する（FR-163, MD-093 / IMP-139。4.187.0。灰と、
// 黄を省かずに書くことは 4.317.0）。
//
//	UT-124 のケース 20〜26（読み取り）・UT-125 のケース 12〜14（書く形）・UT-126 のケース 21・22 と
//	UT-127 のケース 22〜27（付ける・直す）・UT-129 のケース 19〜23（完了したものの削除とまとめ直し）・UT-132

// markedForms は、印の後ろに続く 4 つの形（行番号だけ・選んだ文字・前後を添えたもの・行の頭の文字）と、その読み。
var markedForms = []struct {
	name, rest string
	c          Comment
}{
	{"行番号だけ", ": コメント", Comment{Line: 38, Text: "コメント"}},
	{"選んだ文字", ` "選んだ文字": コメント`, Comment{Line: 38, Kind: AnchorText, Quote: "選んだ文字", Text: "コメント"}},
	{"前後", ` "日本語の[選んだ文字]を書く": コメント`,
		Comment{Line: 38, Kind: AnchorText, Before: "日本語の", Quote: "選んだ文字", After: "を書く", Text: "コメント"}},
	{"行の頭の文字", ` "行の頭の文字…": コメント`, Comment{Line: 38, Kind: AnchorLine, Quote: "行の頭の文字", Text: "コメント"}},
}

// markForm は、行番号のすぐ後ろに書く印（written）と、その色と完了。
type markForm struct {
	color   CommentColor
	done    bool
	written string
}

// marks は、書く印 10 通り（色 5 つと、完了か。FR-163）。**黄も省かない**（4.317.0）。
var marks = []markForm{
	{ColorYellow, false, " [yellow]"},
	{ColorRed, false, " [red]"},
	{ColorBlue, false, " [blue]"},
	{ColorGreen, false, " [green]"},
	{ColorGray, false, " [gray]"},
	{ColorYellow, true, " [yellow, done]"},
	{ColorRed, true, " [red, done]"},
	{ColorBlue, true, " [blue, done]"},
	{ColorGreen, true, " [green, done]"},
	{ColorGray, true, " [gray, done]"},
}

// oldMarks は、v1.2.0-rc.8 までに書いた、色の無い形。**読むだけで、もう書かない**（黄として読む。MD-093）。
var oldMarks = []markForm{
	{ColorYellow, false, ""},
	{ColorYellow, true, " [done]"},
}

// TestParseComments_Marks は、印の読み取りを検証する（UT-124 のケース 20〜26。FR-163, MD-093, NFR-030）。
//
// **読むもの（20〜22・25・26）と読まないもの（23・24）は両方向である。** 緩く読むと、書き手のほかの注釈（`<!-- L3 [TODO]: … -->`）
// を MarkView のコメントとして書き換える。
func TestParseComments_Marks(t *testing.T) {
	r := renderer.New()
	read := func(t *testing.T, note string) []Comment {
		t.Helper()
		return readComments(t, r, "本文\n\n"+note+"\n")
	}

	for _, m := range slices.Concat(marks, oldMarks) {
		for _, f := range markedForms {
			t.Run("20: "+f.name+m.written, func(t *testing.T) {
				want := f.c
				want.Color, want.Done = m.color, m.done
				sameComments(t, read(t, "<!-- L38"+m.written+f.rest+" -->"), []Comment{want})
			})
		}
	}

	for _, tt := range []struct {
		name, mark string
		color      CommentColor
		done       bool
	}{
		{"21: 色の無い完了", "[done]", ColorYellow, true},
		{"21: yellow", "[yellow]", ColorYellow, false},
		{"21: yellow と done", "[yellow, done]", ColorYellow, true},
		{"22: 大文字", "[RED]", ColorRed, false},
		{"22: 語の前後の空白", "[ red ]", ColorRed, false},
		{"22: 順が逆で、空白が無い", "[done,red]", ColorRed, true},
		{"22: 大文字と空白と、逆の順", "[ Done , Blue ]", ColorBlue, true},
		{"22: 灰の大文字と、逆の順", "[Done,GRAY]", ColorGray, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sameComments(t, read(t, "<!-- L38 "+tt.mark+": x -->"),
				[]Comment{{Line: 38, Text: "x", Color: tt.color, Done: tt.done}})
		})
	}

	for _, tt := range []struct{ name, note string }{
		{"23: 知らない語", "<!-- L38 [orange]: x -->"},
		{"23: 灰の別の綴り", "<!-- L38 [grey]: x -->"},
		{"23: 色が 2 つ", "<!-- L38 [red, blue]: x -->"},
		{"23: 赤と灰", "<!-- L38 [red, gray]: x -->"},
		{"23: 黄と灰", "<!-- L38 [yellow, gray]: x -->"},
		{"23: 同じ色が 2 つ", "<!-- L38 [red, red]: x -->"},
		{"23: done が 2 つ", "<!-- L38 [done, done]: x -->"},
		{"23: 空", "<!-- L38 []: x -->"},
		{"23: 空白だけ", "<!-- L38 [ ]: x -->"},
		{"23: 後ろの語が無い", "<!-- L38 [red,]: x -->"},
		{"23: 区切りが無い", "<!-- L38 [red done]: x -->"},
		{"23: 日本語の色", "<!-- L38 [赤]: x -->"},
		{"23: 全角の空白", "<!-- L38 [red\u3000]: x -->"},
		{"23: 語の間に改行", "<!-- L38 [red,\ndone]: x -->"},
		{"24: 前の空白が無い", "<!-- L38[red]: x -->"},
		{"24: 前の空白が 2 つ", "<!-- L38  [red]: x -->"},
		{"24: : の前に空白", "<!-- L38 [red] : x -->"},
		{"24: 引用の前の空白が無い", `<!-- L38 [red]"a": x -->`},
		{"24: 引用の前の空白が 2 つ", `<!-- L38 [red]  "a": x -->`},
		{"24: 引用の後ろ", `<!-- L38 "a" [red]: x -->`},
		{"24: 閉じていない", "<!-- L38 [red: x -->"},
		{"24: 印が 2 組", "<!-- L38 [red] [done]: x -->"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := read(t, tt.note); len(got) != 0 {
				t.Errorf("一覧 = %+v, want 無し", got)
			}
		})
	}

	for _, tt := range []struct {
		name, note string
		want       Comment
	}{
		{"25: 引用の中の [red]", `<!-- L38 "前[red]後": x -->`,
			Comment{Line: 38, Kind: AnchorText, Before: "前", Quote: "red", After: "後", Text: "x"}},
		{"25: 文の頭の [red]", "<!-- L38: [red] x -->", Comment{Line: 38, Text: "[red] x"}},
		{"26: 印と、引用の中の [done]", `<!-- L38 [red] "前[done]後": x -->`,
			Comment{Line: 38, Kind: AnchorText, Before: "前", Quote: "done", After: "後", Text: "x", Color: ColorRed}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sameComments(t, read(t, tt.note), []Comment{tt.want})
		})
	}
}

// TestComment_Encode_Marks は、印を書く形を検証する（UT-125 のケース 12〜14。FR-161, FR-163, MD-093）。
func TestComment_Encode_Marks(t *testing.T) {
	r := renderer.New()

	for _, m := range marks {
		t.Run("12: 行番号だけ"+m.written, func(t *testing.T) {
			c := Comment{Line: 38, Text: "x", Color: m.color, Done: m.done}
			if got, want := c.Encode("\n"), "<!-- L38"+m.written+": x -->"; got != want {
				t.Errorf("Encode = %q, want %q", got, want)
			}
		})
	}
	for _, f := range markedForms[1:] {
		t.Run("13: "+f.name, func(t *testing.T) {
			c := f.c
			c.Color, c.Done = ColorRed, true
			if got, want := c.Encode("\n"), "<!-- L38 [red, done]"+f.rest+" -->"; got != want {
				t.Errorf("Encode = %q, want %q", got, want)
			}
		})
	}

	t.Run("14: 往復", func(t *testing.T) {
		n := 0
		for _, m := range marks {
			for _, text := range []string{"x", "[red] x", `]: "x`, "a --> b"} {
				all := []Comment{{Text: text}}
				for _, q := range []string{"a", "[red]", "done]"} {
					all = append(all,
						Comment{Kind: AnchorText, Quote: q, Text: text},
						Comment{Kind: AnchorText, Before: q, Quote: q, After: q, Text: text},
						Comment{Kind: AnchorLine, Quote: q, Text: text})
				}
				for _, c := range all {
					n++
					c.Line, c.Color, c.Done = 1, m.color, m.done
					note := c.Encode("\n")
					if got := readComments(t, r, "本文\n\n"+note+"\n"); !reflect.DeepEqual(got, []Comment{c}) {
						t.Errorf("読み直した結果 = %+v\nwant %+v\n注釈: %s", got, c, note)
					}
				}
			}
		}
		if n != 400 { // 印 10 × 文 4 ×（控えなし 1 ＋ 控えの形 3 × 控える文字 3）
			t.Fatalf("前提: 組み合わせの数 = %d, want 400", n)
		}
	})
}

// TestPlanComment_Color は、付けると直すで、色と完了をどう扱うかを検証する
// （UT-126 のケース 21・22、UT-127 のケース 22〜27。FR-161, FR-163）。
//
// **完了は、付けるときも直すときも、渡されたものを見ない**（変えるのは PlanMarkComment だけ）。
func TestPlanComment_Color(t *testing.T) {
	r := renderer.New()

	for _, m := range marks[1:5] { // 赤・青・緑・灰
		t.Run("UT-126 の 21: 付ける"+m.written, func(t *testing.T) {
			ch, err := PlanAddComment(r, []byte("p\n"), Comment{Line: 1, Text: "c", Color: m.color, Done: true})
			if err != nil {
				t.Fatalf("エラー = %v, want nil", err)
			}
			if got, want := string(spliceAll(t, []byte("p\n"), ch)), "p\n\n<!-- L1"+m.written+": c -->\n"; got != want {
				t.Errorf("結果 = %q, want %q", got, want)
			}
		})
	}
	t.Run("UT-126 の 22: 知らない色", func(t *testing.T) {
		if _, err := PlanAddComment(r, []byte("p\n"), Comment{Line: 1, Text: "c", Color: "orange"}); !errors.Is(err, ErrBadComment) {
			t.Errorf("エラー = %v, want ErrBadComment", err)
		}
	})

	// marked は、commentBase の b（1 番）に印を付けた文書。painted は、b の色と完了と文を替えた Comment。
	marked := func(mark, text string) string {
		return strings.Replace(commentBase, `<!-- L7 "p2": b -->`, "<!-- L7"+mark+` "p2": `+text+" -->", 1)
	}
	painted := func(text string, color CommentColor, done bool) Comment {
		c := baseComment(1, text)
		c.Color, c.Done = color, done
		return c
	}
	long := strings.Repeat("あ", 201)
	const far = `<!-- L99 "無い文字": x -->`

	for _, tt := range []struct {
		name  string
		doc   string
		index int
		c     Comment
		want  string // 空なら、変わらない（changed が偽）
	}{
		{"22: 色だけ", commentBase, 1, painted("b", ColorRed, false), marked(" [red]", "b")},
		{"23: 完了は、今のものを保つ", marked(" [red, done]", "b"), 1, painted("b2", ColorBlue, false), marked(" [blue, done]", "b2")},
		{"24: 完了だけが違う", commentBase, 1, painted("b", ColorYellow, true), ""},
		{"25: 手で書いた印で、同じ中身", marked(" [ Done , RED ]", "b"), 1, painted("b", ColorRed, true), ""},
		{"25: 手で書いた印で、文だけ", marked(" [ Done , RED ]", "b"), 1, painted("b2", ColorRed, true), marked(" [red, done]", "b2")},
		{"3・22: 色の無い完了の、文だけ", marked(" [done]", "b"), 1, painted("b2", ColorYellow, true), marked(" [yellow, done]", "b2")},
		{"26: 行数を超える行番号のものの、色だけ", lines("p", "", far), 0,
			Comment{Line: 99, Kind: AnchorText, Quote: "無い文字", Text: "x", Color: ColorRed},
			lines("p", "", `<!-- L99 [red] "無い文字": x -->`)},
		{"26: 控えた文字が 201 字のものの、色だけ", lines("p", "", `<!-- L1 "`+long+`": x -->`), 0,
			Comment{Line: 1, Kind: AnchorText, Quote: long, Text: "x", Color: ColorRed},
			lines("p", "", `<!-- L1 [red] "`+long+`": x -->`)},
	} {
		t.Run("UT-127 の "+tt.name, func(t *testing.T) {
			ch, changed, err := PlanUpdateComment(r, []byte(tt.doc), tt.index, tt.c)
			if err != nil || changed != (tt.want != "") {
				t.Fatalf("changed = %v, err = %v, want %v, nil", changed, err, tt.want != "")
			}
			if !changed {
				return
			}
			if got := string(spliceAll(t, []byte(tt.doc), ch)); got != tt.want {
				t.Errorf("結果 = %q\nwant %q", got, tt.want)
			}
			checkInverse(t, []byte(tt.doc), ch)
		})
	}
	t.Run("UT-127 の 27: 知らない色", func(t *testing.T) {
		if _, _, err := PlanUpdateComment(r, []byte(commentBase), 1, painted("b", "orange", false)); !errors.Is(err, ErrBadComment) {
			t.Errorf("エラー = %v, want ErrBadComment", err)
		}
	})
}

// doneBase は、commentBase の a を完了に、c を赤と完了にした文書（UT-129 のケース 19）。
var doneBase = strings.NewReplacer(`L3 "p1"`, `L3 [done] "p1"`, `L9 "p3"`, `L9 [red, done] "p3"`).Replace(commentBase)

// TestPlanDeleteAllComments_Done は、完了したものだけの削除と、印のあるもののまとめ直しを検証する
// （UT-129 のケース 19〜23。FR-162, FR-163）。
//
// **19・20 と 21 は両方向である。** 20 を落とすと、完了したものが無いのに押しただけで、残っている指摘が全部消える。
func TestPlanDeleteAllComments_Done(t *testing.T) {
	r := renderer.New()
	openOnly := lines("# T", "", "p1", "", "p2", "", "p3", "", `<!-- L5 "p2": b -->`)

	for _, tt := range []struct {
		name string
		doc  string
		only bool
		n    int
		want string
	}{
		{"19: 完了したものだけ", doneBase, true, 2, openOnly},
		{"20: 完了したものが無い", commentBase, true, 0, commentBase},
		{"21: すべて", doneBase, false, 3, lines("# T", "", "p1", "", "p2", "", "p3")},
		{"23: BOM と CRLF", bom + crlf(doneBase), true, 2, bom + crlf(openOnly)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ch, n, err := PlanDeleteAllComments(r, []byte(tt.doc), tt.only)
			if err != nil || n != tt.n {
				t.Fatalf("n = %d, err = %v, want %d, nil", n, err, tt.n)
			}
			if n == 0 && len(ch) != 0 {
				t.Errorf("Change = %+v, want 空", ch)
			}
			after := spliceAll(t, []byte(tt.doc), ch)
			if string(after) != tt.want {
				t.Errorf("結果 = %q\nwant %q", after, tt.want)
			}
			sameBody(t, r, []byte(tt.doc), after, renderer.Options{})
			checkInverse(t, []byte(tt.doc), ch) // ケース 23
		})
	}

	t.Run("22: まとめ直しは、印を書かれたまま移す", func(t *testing.T) {
		doc := strings.Replace(commentBase, `L3 "p1"`, `L3 [DONE , red] "p1"`, 1)
		ch, moved, changed, err := PlanMoveComments(r, []byte(doc), []int{3, 7, 9})
		if err != nil || !changed || moved != 1 {
			t.Fatalf("moved = %d, changed = %v, err = %v, want 1, true, nil", moved, changed, err)
		}
		want := lines("# T", "", "p1", "", "p2", "", "p3", "",
			`<!-- L3 [DONE , red] "p1": a -->`, `<!-- L5 [yellow] "p2": b -->`, `<!-- L7 [yellow] "p3": c -->`)
		if got := string(spliceAll(t, []byte(doc), ch)); got != want {
			t.Errorf("結果 = %q\nwant %q", got, want)
		}
	})
}

// TestPlanMarkComment は、色と完了だけを変える書き換えを検証する（UT-132。FR-163, MD-093, FR-143 / IMP-139）。
func TestPlanMarkComment(t *testing.T) {
	r := renderer.New()

	// refuse と keep は、書かないケース（1〜4）。
	refuse := func(name, doc string, index int, color CommentColor, want error) {
		t.Run(name, func(t *testing.T) {
			ch, changed, err := PlanMarkComment(r, []byte(doc), index, color, false)
			if !errors.Is(err, want) || changed || len(ch) != 0 {
				t.Errorf("Change = %+v, changed = %v, err = %v, want 空, false, %v", ch, changed, err, want)
			}
		})
	}
	refuse("1: 不正なバイト列", "p\xFF\n\n<!-- L1: a -->\n", 0, ColorRed, ErrNotEditable)
	refuse("2: 一覧の外", commentBase, 3, ColorRed, ErrBadComment)
	refuse("2: 負の番号", commentBase, -1, ColorRed, ErrBadComment)
	refuse("3: 知らない色", commentBase, 1, "orange", ErrBadComment)
	refuse("3: 大文字の色", commentBase, 1, "RED", ErrBadComment)

	for _, tt := range []struct {
		name, mark string
		color      CommentColor
		done       bool
	}{
		{"4: 印が無い", "", ColorYellow, false},
		{"4: 手で書いた赤と完了", " [ Done , RED ]", ColorRed, true},
		{"4: 手で書いた黄", " [yellow]", ColorYellow, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			doc := strings.Replace(commentBase, `L7 "p2"`, "L7"+tt.mark+` "p2"`, 1)
			if ch, changed, err := PlanMarkComment(r, []byte(doc), 1, tt.color, tt.done); err != nil || changed || len(ch) != 0 {
				t.Errorf("Change = %+v, changed = %v, err = %v, want 空, false, nil", ch, changed, err)
			}
		})
	}

	// mark は、書き換えた結果を返す。**どの結果でも、替わるのは 1 か所で、本文の HTML と行番号は変わらず、元へ戻せる**（12）。
	mark := func(t *testing.T, doc string, index int, color CommentColor, done bool) string {
		t.Helper()
		raw := []byte(doc)
		ch, changed, err := PlanMarkComment(r, raw, index, color, done)
		if err != nil || !changed {
			t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
		}
		if len(ch) != 1 {
			t.Errorf("Patch の数 = %d, want 1", len(ch))
		}
		after := spliceAll(t, raw, ch)
		sameBody(t, r, raw, after, renderer.Options{RefKey: testKey})
		checkInverse(t, raw, ch)

		text, _ := Normalize(raw)
		locs, err := r.Locate(text)
		if err != nil {
			t.Fatalf("前提: Locate がエラーを返した: %v", err)
		}
		if ch.Reflows(raw, locs.Comments) {
			t.Error("Reflows が真（行数は変わらない）")
		}
		return string(after)
	}
	same := func(t *testing.T, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("結果 = %q\nwant %q", got, want)
		}
	}

	for _, f := range []struct{ name, rest string }{
		{"行番号だけ", ": b -->"}, {"選んだ文字", ` "p2": b -->`}, {"前後", ` "前[p2]後": b -->`}, {"行の頭の文字", ` "p2…": b -->`},
	} {
		doc := func(written string) string {
			return strings.Replace(commentBase, `L7 "p2": b -->`, "L7"+written+f.rest, 1)
		}
		t.Run("5・6: "+f.name, func(t *testing.T) {
			at := doc("")
			for _, step := range []struct {
				color CommentColor
				done  bool
				want  string
			}{
				{ColorRed, false, " [red]"}, {ColorRed, true, " [red, done]"}, {ColorBlue, true, " [blue, done]"},
				{ColorGray, true, " [gray, done]"}, {ColorYellow, true, " [yellow, done]"}, {ColorYellow, false, " [yellow]"},
			} {
				at = mark(t, at, 1, step.color, step.done)
				same(t, at, doc(step.want))
			}
		})
		t.Run("11: BOM と CRLF・"+f.name, func(t *testing.T) {
			same(t, mark(t, bom+crlf(doc("")), 1, ColorRed, false), bom+crlf(doc(" [red]")))
		})
	}

	t.Run("7: 手で書いた形を、書かれたまま残す", func(t *testing.T) {
		doc := func(written string) string {
			return crlf(lines("a", "  b", "", "<!-- L007"+written+` "a`, `  b":  x &lt;y&gt; -->`))
		}
		same(t, mark(t, doc(" [ Done , RED ]"), 0, ColorBlue, false), doc(" [blue]"))
	})

	t.Run("8: 見つからないものと、控えた文字が長いもの", func(t *testing.T) {
		same(t, mark(t, lines("p", "", `<!-- L99 "無い文字": x -->`), 0, ColorYellow, true),
			lines("p", "", `<!-- L99 [yellow, done] "無い文字": x -->`))
		long := strings.Repeat("あ", 201)
		same(t, mark(t, lines("p", "", `<!-- L1 "`+long+`": x -->`), 0, ColorRed, false),
			lines("p", "", `<!-- L1 [red] "`+long+`": x -->`))
	})

	t.Run("9: 途中の、文が 3 行のもの", func(t *testing.T) {
		doc := func(written string) string {
			return strings.Replace(commentBase, `L3 "p1": a -->`, "L3"+written+" \"p1\": a\na2\na3 -->", 1)
		}
		same(t, mark(t, doc(""), 0, ColorGreen, true), doc(" [green, done]"))
	})

	t.Run("10: 閉じていないコードブロックで終わる文書", func(t *testing.T) {
		same(t, mark(t, lines("p1", "", "<!-- L1: c -->", "", "```", "x"), 0, ColorRed, false),
			lines("p1", "", "<!-- L1 [red]: c -->", "", "```", "x"))
	})
}
