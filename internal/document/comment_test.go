package document

import (
	"errors"
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// sameBody は、本文の HTML が、ブロックの間の改行を除いて同じかを見る（FR-161。本文を描き直さなくてよい根拠）。
func sameBody(t *testing.T, r *renderer.Renderer, before, after []byte, opts renderer.Options) {
	t.Helper()

	a, b := bodyHTML(t, r, before, opts), bodyHTML(t, r, after, opts)
	if a != b {
		t.Errorf("本文の HTML が変わった\n前: %s\n後: %s", a, b)
	}
}

// bodyHTML は raw を変換した本文の HTML を、空行と半角空白だけの行（字下げした注釈が残す）を除いて返す。
func bodyHTML(t *testing.T, r *renderer.Renderer, raw []byte, opts renderer.Options) string {
	t.Helper()

	text, _ := Normalize(raw)
	res, err := r.Render(text, opts)
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	var kept []string
	for _, l := range strings.Split(res.HTML, "\n") {
		if strings.Trim(l, " ") != "" {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}

// TestPlanAddComment_Refuses は、書かないケースを検証する
// （UT-126 のケース 1〜5・19。根拠: FR-161, MD-093, FR-110 / IMP-139。4.172.0）。
func TestPlanAddComment_Refuses(t *testing.T) {
	r := renderer.New()
	c := Comment{Line: 1, Text: "c"}

	t.Run("1: 不正なバイト列", func(t *testing.T) {
		for _, seq := range invalidUTF8 {
			if _, err := PlanAddComment(r, []byte("p"+seq+"\n"), c); !errors.Is(err, ErrNotEditable) {
				t.Errorf("%q: エラー = %v, want ErrNotEditable", seq, err)
			}
		}
	})

	t.Run("2: 文が空", func(t *testing.T) {
		for _, text := range []string{"", " \t\n \n"} {
			if _, err := PlanAddComment(r, []byte("p\n"), Comment{Line: 1, Text: text}); !errors.Is(err, ErrBadComment) {
				t.Errorf("%q: エラー = %v, want ErrBadComment", text, err)
			}
		}
	})

	t.Run("3: 行番号の範囲", func(t *testing.T) {
		const doc = "a\n\nb\n" // 3 行
		for _, line := range []int{0, -1, 4} {
			if _, err := PlanAddComment(r, []byte(doc), Comment{Line: line, Text: "c"}); !errors.Is(err, ErrBadComment) {
				t.Errorf("L%d: エラー = %v, want ErrBadComment", line, err)
			}
		}
		// 行数ちょうどは書ける（境界値）
		ch, err := PlanAddComment(r, []byte(doc), Comment{Line: 3, Text: "c"})
		if err != nil {
			t.Fatalf("L3: エラー = %v, want nil", err)
		}
		if got, want := string(spliceAll(t, []byte(doc), ch)), doc+"\n<!-- L3 [yellow]: c -->\n"; got != want {
			t.Errorf("L3: 結果 = %q, want %q", got, want)
		}
	})

	t.Run("4: 控えた文字の長さ", func(t *testing.T) {
		text := func(n int) string { return strings.Repeat("あ", n) }
		over := []Comment{
			{Line: 1, Kind: AnchorText, Quote: text(201), Text: "c"},
			{Line: 1, Kind: AnchorLine, Quote: text(201), Text: "c"},
			{Line: 1, Kind: AnchorText, Before: text(41), Quote: "q", Text: "c"},
			{Line: 1, Kind: AnchorText, Quote: "q", After: text(41), Text: "c"},
		}
		for i, c := range over {
			if _, err := PlanAddComment(r, []byte("p\n"), c); !errors.Is(err, ErrBadComment) {
				t.Errorf("超えるもの %d: エラー = %v, want ErrBadComment", i, err)
			}
		}
		// ちょうどは書ける。**符号位置で数える**（バイト数でも UTF-16 の単位でもない）
		fits := []Comment{
			{Line: 1, Kind: AnchorText, Before: text(40), Quote: text(200), After: text(40), Text: "c"},
			{Line: 1, Kind: AnchorText, Quote: strings.Repeat("😀", 200), Text: "c"},
		}
		for i, c := range fits {
			ch, err := PlanAddComment(r, []byte("p\n"), c)
			if err != nil {
				t.Errorf("ちょうどのもの %d: エラー = %v, want nil", i, err)
				continue
			}
			sameComments(t, readComments(t, r, string(spliceAll(t, []byte("p\n"), ch))), []Comment{c})
		}
	})

	t.Run("19: 種類と控えた文字が合わない", func(t *testing.T) {
		for i, c := range []Comment{
			{Line: 1, Quote: "q", Text: "c"},
			{Line: 1, Kind: AnchorText, Text: "c"},
			{Line: 1, Kind: AnchorText, Before: "b", Text: "c"},
			{Line: 1, Kind: AnchorLine, Text: "c"},
			{Line: 1, Kind: AnchorLine, Quote: "q", After: "a", Text: "c"},
			{Line: 1, Kind: "other", Quote: "q", Text: "c"},
		} {
			if _, err := PlanAddComment(r, []byte("p\n"), c); !errors.Is(err, ErrBadComment) {
				t.Errorf("%d: エラー = %v, want ErrBadComment", i, err)
			}
		}
	})

	t.Run("5: 書いたコメントが本文に入る文書", func(t *testing.T) {
		for name, doc := range map[string]string{
			"閉じていない ```":   "p\n\n```\nx\n",
			"閉じていない ~~~":   "p\n\n~~~\nx\n",
			"閉じていない <pre>": "p\n\n<pre>\nx\n",
			"閉じていない <!--":  "p\n\n<!-- x\n",
			"リストの後ろの、一番外側の閉じていない ```": "- ```\n  a\n\np\n\n```\nx\n", // リストの中の形だけなら書ける（ケース 23）
		} {
			if _, err := PlanAddComment(r, []byte(doc), c); !errors.Is(err, ErrNoCommentPlace) {
				t.Errorf("%s: エラー = %v, want ErrNoCommentPlace", name, err)
			}
		}
	})
}

// TestPlanAddComment は、書く所と空行・改行コード・空白の詰め方を検証する
// （UT-126 のケース 6〜16・18・20。根拠: FR-161, MD-093, FR-143 / IMP-139。4.172.0）。
func TestPlanAddComment(t *testing.T) {
	r := renderer.New()
	const (
		c = "<!-- L1 [yellow]: c -->"
		x = "<!-- L1: x -->" // 印の無い、v1.2.0-rc.8 までの形。付けた後も書き足さない（MD-093）
	)
	add := func(t *testing.T, doc string, comment Comment) string {
		t.Helper()
		ch, err := PlanAddComment(r, []byte(doc), comment)
		if err != nil {
			t.Fatalf("PlanAddComment がエラーを返した: %v", err)
		}
		// ケース 18: 足すだけの Patch 1 つ（ほかのバイト列を 1 つも変えない。FR-143）
		if len(ch) != 1 || len(ch[0].Old) != 0 {
			t.Errorf("Change = %+v, want Old が空の Patch 1 つ", ch)
		}
		return string(spliceAll(t, []byte(doc), ch))
	}

	tests := []struct{ name, doc, want string }{
		{"6: 段落で終わる", "p\n", "p\n\n" + c + "\n"},
		{"7: 改行で終わらない", "p", "p\n\n" + c + "\n"},
		{"8: 空行で終わる", "p\n\n", "p\n\n" + c + "\n"},
		{"8: 空行 2 つで終わる", "p\n\n\n", "p\n\n\n" + c + "\n"},
		{"9: コメントで終わる", "p\n\n" + x + "\n", "p\n\n" + x + "\n" + c + "\n"},
		{"10: コメントの行が改行で終わらない", "p\n\n" + x, "p\n\n" + x + "\n" + c + "\n"},
		{"11: コメントの後ろの空行を残す", "p\n\n" + x + "\n\n\n", "p\n\n" + x + "\n" + c + "\n\n\n"},
		{"12: 形の合わない注釈で終わる", "p\n\n<!-- TODO -->\n", "p\n\n<!-- TODO -->\n\n" + c + "\n"},
		{"20: コメントの後ろの、形の合わない注釈で終わる", "p\n\n" + x + "\n<!-- TODO -->\n", "p\n\n" + x + "\n<!-- TODO -->\n\n" + c + "\n"},
		{"20: 空のファイル", "", c + "\n"},
		{"20: 改行だけのファイル", "\n", "\n" + c + "\n"},
		{"20: 空白だけの行で終わり、改行が無い", "p\n  ", "p\n  \n" + c + "\n"},
		{"13: 途中にだけコメントがある", x + "\n\np\n", x + "\n\np\n\n" + c + "\n"},
		{"14: CRLF", "p\r\n", "p\r\n\r\n" + c + "\r\n"},
		{"14: CR", "p\r", "p\r\r" + c + "\r"},
		{"14: 最後の改行だけ CRLF", "a\nb\r\n", "a\nb\r\n\r\n" + c + "\r\n"},
		{"14: BOM と CRLF", bom + "p\r\n", bom + "p\r\n\r\n" + c + "\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := add(t, tt.doc, Comment{Line: 1, Text: "c"}); got != tt.want {
				t.Errorf("結果 = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("15: 文の中の改行も最後の改行コード", func(t *testing.T) {
		got := add(t, "p\r\n", Comment{Line: 1, Text: "a\nb"})
		if want := "p\r\n\r\n<!-- L1 [yellow]: a\r\nb -->\r\n"; got != want {
			t.Errorf("結果 = %q, want %q", got, want)
		}
	})

	// 空白とみなすのは、半角空白・タブ・改行・復帰・改ページの 5 つだけ（MD-093）
	for _, tt := range []struct{ name, quote, want string }{
		{"16: 改行と空白 2 つ", "a\n  b", `"a b"`},
		{"16: 全角の空白", "a\u3000b", "\"a\u3000b\""},
		{"16: 改行しない空白", "a\u00a0b", "\"a\u00a0b\""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := add(t, "p\n", Comment{Line: 1, Kind: AnchorText, Quote: tt.quote, Text: "c"})
			if want := "p\n\n<!-- L1 [yellow] " + tt.want + ": c -->\n"; got != want {
				t.Errorf("結果 = %q, want %q", got, want)
			}
		})
	}
}

// TestPlanAddComment_Endings は、どの終わり方の文書にも書けて、本文の HTML が変わらないことを検証する
// （UT-126 のケース 17・18。根拠: FR-161 / IMP-139。4.172.0）。
//
// **ケース 5 と両方向である。** 確かめをブロックの並びの比較だけにすると、閉じていないコードブロックの中に書く形が
// 通ってしまう——コードブロックの中に行が増えても、ブロックの数と種類は変わらない。
func TestPlanAddComment_Endings(t *testing.T) {
	r := renderer.New()
	c := Comment{Line: 1, Text: "c"}

	for _, tt := range []struct{ name, doc string }{
		{"段落", "p\n"},
		{"見出し", "## h\n"},
		{"詰まったリスト", "- a\n- b\n"},
		{"広いリスト", "- a\n\n- b\n"},
		{"入れ子のリスト", "- a\n  - b\n"},
		{"引用", "> a\n"},
		{"表", "| a |\n| - |\n| 1 |\n"},
		{"閉じたフェンス", "```go\na\n```\n"},
		{"字下げのコード", "p\n\n    code\n"},
		{"水平線", "---\n"},
		{"<div> のブロック", "<div>\na\n</div>\n"},
		{"<details>", "<details>\n<summary>s</summary>\n\np\n\n</details>\n"},
		{"脚注の定義", "a[^1]\n\n[^1]: note\n"},
		{"リンク参照の定義", "[a]\n\n[a]: https://example.com\n"},
		{"ブロックの数式", "$$\nx\n$$\n"},
		{"閉じた <pre>", "<pre>\na\n</pre>\n"},
		{"引用の中の閉じていない ```", "> ```\n> a\n"},               // 引用は空行で終わるので、コードに入らない
		{"閉じていない <!-- が隠すものが無い", "</div>\n<!-- x\n\ny\n"}, // ケース 5 の脚注の形と対（確かめが厳しすぎない）
		{"引用の中の空の ```", "> ```\n"},
	} {
		// 最後の改行が無いものも同じに書ける（足した改行で、最後のブロックの中身が変わったとしない）
		checkEnding(t, r, tt.name, tt.doc, c)
		checkEnding(t, r, tt.name+"/改行で終わらない", strings.TrimSuffix(tt.doc, "\n"), c)
	}
}

// TestPlanAddComment_WithoutBlank は、空行を挟むと見え方が変わる文書で、空行を挟まずに書くことを検証する
// （UT-126 のケース 23〜26。根拠: FR-161, MD-093 の「置き場所」の 5 / IMP-139。4.189.0。BUG-132）。
//
// **ケース 23 と 24 は両方向である**——いつも空行を挟む実装は 23 で断り、いつも挟まない実装は 24 で落ちる。一番外側の閉じていない
// コードは、どちらでも書けない（ケース 5）。
func TestPlanAddComment_WithoutBlank(t *testing.T) {
	r := renderer.New()
	c := Comment{Line: 1, Text: "c"}
	const mark = "<!-- L1 [yellow]: c -->\n"

	for _, tt := range []struct{ name, doc, want string }{
		{"23: リストの中の閉じていない ```", "- ```\n  a\n", "- ```\n  a\n" + mark},
		{"23: リストの中の空の ```", "- ```", "- ```\n" + mark},
		{"23: リストの中の閉じていない ~~~", "- ~~~\n  a\n", "- ~~~\n  a\n" + mark},
		{"23: 入れ子のリスト", "- a\n  - ```\n    b\n", "- a\n  - ```\n    b\n" + mark},
		{"23: 中身の途中に空行", "- ```\n  a\n\n  b\n", "- ```\n  a\n\n  b\n" + mark},
		{"23: リストの中の閉じていない <pre>", "- <pre>\n  a\n", "- <pre>\n  a\n" + mark},
		{"23: 脚注の定義の中", "a[^1]\n\n[^1]: ```\n    n\n", "a[^1]\n\n[^1]: ```\n    n\n" + mark},
		{"23: CRLF", "- ```\r\n  a\r\n", "- ```\r\n  a\r\n" + crlf(mark)},
		{"24: もう空行で終わっている", "- ```\n  a\n\n", "- ```\n  a\n\n" + mark},
		{"24: 引用は空行で終わる", "> ```\n> a\n", "> ```\n> a\n\n" + mark},
		{"24: 図は空の行が増えても変わらない", "1. ```mermaid\n   graph TD\n", "1. ```mermaid\n   graph TD\n\n" + mark},
		{"25: 注釈の続きとして隠れているコード", "</div>\n<!-- x\n\ny\n\n- ```\n", "</div>\n<!-- x\n\ny\n\n- ```\n" + mark},
		{"26: 脚注と、リストの中の閉じていない注釈", "a[^1]\n\n[^1]: n\n\n- <!-- x\n", "a[^1]\n\n[^1]: n\n\n- <!-- x\n" + mark},
		{"26: 脚注と、引用の中の閉じていない注釈", "a[^1]\n\n[^1]: n\n\n> <!-- x\n\np\n", "a[^1]\n\n[^1]: n\n\n> <!-- x\n\np\n\n" + mark},
		{"26: 脚注と、一番外側の閉じていない注釈", "</div>\n<!-- x\n\ny\n\na[^1]\n\n[^1]: n\n", "</div>\n<!-- x\n\ny\n\na[^1]\n\n[^1]: n\n\n" + mark},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ch, err := PlanAddComment(r, []byte(tt.doc), c)
			if err != nil {
				t.Fatalf("PlanAddComment がエラーを返した: %v", err)
			}
			if got := string(spliceAll(t, []byte(tt.doc), ch)); got != tt.want {
				t.Errorf("結果 = %q\nwant %q", got, tt.want)
			}
		})
		checkEnding(t, r, tt.name+"/見え方", tt.doc, c)
	}
}

// checkEnding は、doc に c を付けられて、本文の HTML が変わらず、ほかのバイト列に触れないことを見る（UT-126 のケース 17・18）。
func checkEnding(t *testing.T, r *renderer.Renderer, name, doc string, c Comment) {
	t.Helper()

	t.Run(name, func(t *testing.T) {
		ch, err := PlanAddComment(r, []byte(doc), c)
		if err != nil {
			t.Fatalf("PlanAddComment がエラーを返した: %v", err)
		}
		// ケース 18: 足すだけで、ほかのバイト列に触れない
		if len(ch) != 1 || len(ch[0].Old) != 0 {
			t.Fatalf("Change = %+v, want Old が空の Patch 1 つ", ch)
		}
		after := spliceAll(t, []byte(doc), ch)
		if len(after) <= len(doc) {
			t.Fatalf("何も足していない: %q", after)
		}
		// 鍵を渡して描く。**行番号の目印も変わらない**（描き直さなくてよい。FR-161）
		sameBody(t, r, []byte(doc), after, renderer.Options{RefKey: testKey})
		sameComments(t, readComments(t, r, string(after)), []Comment{c})
	})
}

// commentBase は UT-127 と UT-129 の基本の文書（12 行）。途中に a（0 番）、末尾に b（1 番）と c（2 番）。
var commentBase = lines(
	"# T",
	"",
	"p1",
	"",
	`<!-- L3 "p1": a -->`,
	"",
	"p2",
	"",
	"p3",
	"",
	`<!-- L7 "p2": b -->`,
	`<!-- L9 "p3": c -->`,
)

// baseComment は commentBase のコメントを、文だけ（text）を替えて返す（書かれている行番号と控えた文字のまま）。
func baseComment(i int, text string) Comment {
	c := []Comment{
		{Line: 3, Kind: AnchorText, Quote: "p1"},
		{Line: 7, Kind: AnchorText, Quote: "p2"},
		{Line: 9, Kind: AnchorText, Quote: "p3"},
	}[i]
	c.Text = text
	return c
}

// TestPlanUpdateComment は、コメントを直す書き換えを検証する
// （UT-127 のケース 1〜9・14〜16・18・20・21。根拠: FR-161, MD-093, FR-143 / IMP-139。4.172.0）。
func TestPlanUpdateComment(t *testing.T) {
	r := renderer.New()

	t.Run("1: 一覧の外", func(t *testing.T) {
		for _, index := range []int{3, -1} {
			if _, _, err := PlanUpdateComment(r, []byte(commentBase), index, baseComment(0, "x")); !errors.Is(err, ErrBadComment) {
				t.Errorf("index %d: エラー = %v, want ErrBadComment", index, err)
			}
		}
	})

	t.Run("2: 今と同じ中身", func(t *testing.T) {
		_, changed, err := PlanUpdateComment(r, []byte(commentBase), 1, baseComment(1, "b"))
		if err != nil || changed {
			t.Errorf("changed = %v, err = %v, want false, nil", changed, err)
		}
	})

	t.Run("9: 文が空白だけ", func(t *testing.T) {
		if _, _, err := PlanUpdateComment(r, []byte(commentBase), 1, baseComment(1, " \n")); !errors.Is(err, ErrBadComment) {
			t.Errorf("エラー = %v, want ErrBadComment", err)
		}
	})

	t.Run("16: 不正なバイト列", func(t *testing.T) {
		raw := []byte("p\xFF\n\n<!-- L1: a -->\n")
		if _, _, err := PlanUpdateComment(r, raw, 0, Comment{Line: 1, Text: "x"}); !errors.Is(err, ErrNotEditable) {
			t.Errorf("エラー = %v, want ErrNotEditable", err)
		}
	})

	tests := []struct {
		name  string
		doc   string
		index int
		c     Comment
		want  string
	}{
		{"3: 文を直す", commentBase, 1, baseComment(1, "b2"),
			strings.Replace(commentBase, `<!-- L7 "p2": b -->`, `<!-- L7 [yellow] "p2": b2 -->`, 1)},
		{"4: 行番号と控えた文字を直す", commentBase, 1, Comment{Line: 9, Kind: AnchorText, Quote: "p3", Text: "b"},
			strings.Replace(commentBase, `<!-- L7 "p2": b -->`, `<!-- L9 [yellow] "p3": b -->`, 1)},
		{"5: 途中の文を 2 行に（下を指すものも直る）", commentBase, 0, baseComment(0, "a\na2"),
			lines("# T", "", "p1", "", `<!-- L3 [yellow] "p1": a`, "a2 -->", "", "p2", "", "p3", "", `<!-- L8 "p2": b -->`, `<!-- L10 "p3": c -->`)},
		// 直したコメント自身が下の行を指していれば、自身の番号も同じに動く（控えた文字の無いコメントは、番号だけが頼り）
		{"20: 途中の文を 3 行に（自身も下を指す）",
			lines("# T", "", "<!-- L6: one -->", "<!-- L6: other -->", "", "![img](a.png)", "", "p2"), 0,
			Comment{Line: 6, Text: "one\ntwo\nthree"},
			lines("# T", "", "<!-- L8 [yellow]: one", "two", "three -->", "<!-- L8: other -->", "", "![img](a.png)", "", "p2")},
		{"20: 途中の 3 行を 1 行に（自身も下を指す）",
			lines("# T", "", "<!-- L8: one", "two", "three -->", "<!-- L8: other -->", "", "![img](a.png)", "", "p2"), 0,
			Comment{Line: 8, Text: "one"},
			lines("# T", "", "<!-- L6 [yellow]: one -->", "<!-- L6: other -->", "", "![img](a.png)", "", "p2")},
		{"6: 末尾の文を 2 行に（ほかは変わらない）", commentBase, 2, baseComment(2, "c\nc2"),
			strings.Replace(commentBase, `<!-- L9 "p3": c -->`, "<!-- L9 [yellow] \"p3\": c\nc2 -->", 1)},
		{"7: 行数を超える行番号のものの、文だけ", lines("p", "", `<!-- L99 "無い文字": x -->`), 0,
			Comment{Line: 99, Kind: AnchorText, Quote: "無い文字", Text: "y"},
			lines("p", "", `<!-- L99 [yellow] "無い文字": y -->`)},
		{"7: 控えた文字が 201 字のものの、文だけ", lines("p", "", `<!-- L1 "`+strings.Repeat("あ", 201)+`": x -->`), 0,
			Comment{Line: 1, Kind: AnchorText, Quote: strings.Repeat("あ", 201), Text: "y"},
			lines("p", "", `<!-- L1 [yellow] "`+strings.Repeat("あ", 201)+`": y -->`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch, changed, err := PlanUpdateComment(r, []byte(tt.doc), tt.index, tt.c)
			if err != nil || !changed {
				t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
			}
			if got := string(spliceAll(t, []byte(tt.doc), ch)); got != tt.want {
				t.Errorf("結果 = %q\nwant %q", got, tt.want)
			}
			checkInverse(t, []byte(tt.doc), ch) // ケース 15
		})
	}

	// 手で書いた形（控えた文字の中の改行・文の前の余分な空白）。**文のほかを変えないときは、控えた文字を書き直さない**
	t.Run("18: 手で書いた形の、文だけ", func(t *testing.T) {
		raw := []byte(crlf("a\n  b\n\n<!-- L9 \"a\n  b\":  x -->\n"))
		c := Comment{Line: 9, Kind: AnchorText, Quote: "a\n  b", Text: "x"}
		if _, changed, err := PlanUpdateComment(r, raw, 0, c); err != nil || changed {
			t.Errorf("同じ文: changed = %v, err = %v, want false, nil", changed, err)
		}
		c.Text = "y"
		ch, changed, err := PlanUpdateComment(r, raw, 0, c)
		if err != nil || !changed {
			t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
		}
		if got, want := string(spliceAll(t, raw, ch)), crlf("a\n  b\n\n<!-- L9 [yellow] \"a\n  b\": y -->\n"); got != want {
			t.Errorf("結果 = %q\nwant %q", got, want)
		}
	})

	t.Run("21: 空白の数だけが違う控えは、同じ中身", func(t *testing.T) {
		raw := []byte(lines("a b", "", `<!-- L1 "a b": c -->`))
		c := Comment{Line: 1, Kind: AnchorText, Quote: "a  b", Text: "c"}
		if _, changed, err := PlanUpdateComment(r, raw, 0, c); err != nil || changed {
			t.Errorf("changed = %v, err = %v, want false, nil（同じバイト列を書かない。FR-143）", changed, err)
		}
	})

	t.Run("8: 行数を超える行番号を、別の値に", func(t *testing.T) {
		doc := lines("p", "", `<!-- L99 "無い文字": x -->`)
		c := Comment{Line: 98, Kind: AnchorText, Quote: "無い文字", Text: "x"}
		if _, _, err := PlanUpdateComment(r, []byte(doc), 0, c); !errors.Is(err, ErrBadComment) {
			t.Errorf("エラー = %v, want ErrBadComment（今と同じ値のときだけ、範囲を見ない）", err)
		}
	})

	t.Run("14: BOM と CRLF", func(t *testing.T) {
		raw := bom + crlf(commentBase)
		ch, changed, err := PlanUpdateComment(r, []byte(raw), 1, baseComment(1, "b2"))
		if err != nil || !changed {
			t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
		}
		want := strings.Replace(raw, `<!-- L7 "p2": b -->`, `<!-- L7 [yellow] "p2": b2 -->`, 1)
		if got := string(spliceAll(t, []byte(raw), ch)); got != want {
			t.Errorf("結果 = %q\nwant %q", got, want)
		}
	})
}

// TestPlanDeleteComment は、コメントを消す書き換えと、ほかのコメントの行番号の直しを検証する
// （UT-127 のケース 1・10〜17・19。根拠: FR-161, MD-093, FR-143 / IMP-139。4.172.0）。
func TestPlanDeleteComment(t *testing.T) {
	r := renderer.New()

	t.Run("1: 一覧の外", func(t *testing.T) {
		for _, index := range []int{3, -1} {
			if _, err := PlanDeleteComment(r, []byte(commentBase), index); !errors.Is(err, ErrBadComment) {
				t.Errorf("index %d: エラー = %v, want ErrBadComment", index, err)
			}
		}
	})

	t.Run("16: 不正なバイト列", func(t *testing.T) {
		if _, err := PlanDeleteComment(r, []byte("p\xFF\n\n<!-- L1: a -->\n"), 0); !errors.Is(err, ErrNotEditable) {
			t.Errorf("エラー = %v, want ErrNotEditable", err)
		}
	})

	tests := []struct {
		name  string
		doc   string
		index int
		want  string
	}{
		{"10: 末尾の 2 つのうち 1 つ目", commentBase, 1,
			lines("# T", "", "p1", "", `<!-- L3 "p1": a -->`, "", "p2", "", "p3", "", `<!-- L9 "p3": c -->`)},
		{"11: 末尾の最後の 1 つ（直前の空行も）",
			lines("# T", "", "p1", "", `<!-- L3 "p1": a -->`, "", "p2", "", "p3", "", `<!-- L9 "p3": c -->`), 1,
			lines("# T", "", "p1", "", `<!-- L3 "p1": a -->`, "", "p2", "", "p3")},
		{"12: 途中のもの（下を指すものも直る）", commentBase, 0,
			lines("# T", "", "p1", "", "p2", "", "p3", "", `<!-- L5 "p2": b -->`, `<!-- L7 "p3": c -->`)},
		{"13: <!-- --> が残る（1 行）",
			lines("- a", "", "<!-- L1: x -->", "- b", "", "p", "", `<!-- L6 "p": y -->`), 0,
			lines("- a", "", "<!-- -->", "- b", "", "p", "", `<!-- L6 "p": y -->`)},
		{"13: <!-- --> が残る（2 行にわたるもの）",
			lines("- a", "", "<!-- L1: x", "x2 -->", "- b", "", "p", "", `<!-- L7 "p": y -->`), 0,
			lines("- a", "", "<!-- -->", "- b", "", "p", "", `<!-- L6 "p": y -->`)},
		{"19: 取り除く行を指していて、下に残る行が無い",
			lines("p1", "", "<!-- L7: a -->", "", "p2", "", "<!-- L5: b -->"), 1,
			lines("p1", "", "<!-- L5: a -->", "", "p2")},
		{"17: 取り除く行を指すものは、その下の最初に残る行",
			lines("# T", "", "p1", "", `<!-- L3 "p1": a -->`, "", "p2", "", "p3", "", "<!-- L5: b -->", "<!-- L6: c -->"), 0,
			lines("# T", "", "p1", "", "p2", "", "p3", "", "<!-- L5: b -->", "<!-- L5: c -->")},
	}
	for _, tt := range tests {
		for _, v := range []struct{ name, doc, want string }{
			{"LF", tt.doc, tt.want},
			{"BOM と CRLF", bom + crlf(tt.doc), bom + crlf(tt.want)}, // ケース 14
		} {
			t.Run(tt.name+"/"+v.name, func(t *testing.T) {
				ch, err := PlanDeleteComment(r, []byte(v.doc), tt.index)
				if err != nil {
					t.Fatalf("エラー = %v, want nil", err)
				}
				if got := string(spliceAll(t, []byte(v.doc), ch)); got != v.want {
					t.Errorf("結果 = %q\nwant %q", got, v.want)
				}
				checkInverse(t, []byte(v.doc), ch) // ケース 15
			})
		}
	}
}
