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

// bodyHTML は raw を変換した本文の HTML を、続く改行を 1 つに詰めて返す。
func bodyHTML(t *testing.T, r *renderer.Renderer, raw []byte, opts renderer.Options) string {
	t.Helper()

	text, _ := Normalize(raw)
	res, err := r.Render(text, opts)
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	s := res.HTML
	for strings.Contains(s, "\n\n") {
		s = strings.ReplaceAll(s, "\n\n", "\n")
	}
	return strings.Trim(s, "\n")
}

// TestPlanAddComment_Refuses は、書かないケースを検証する
// （UT-126 のケース 1〜5。根拠: FR-161, MD-093, FR-110 / IMP-139。4.172.0）。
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
		if got, want := string(spliceAll(t, []byte(doc), ch)), doc+"\n<!-- L3: c -->\n"; got != want {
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

	t.Run("5: 書いたコメントが本文に入る文書", func(t *testing.T) {
		for name, doc := range map[string]string{
			"閉じていない ```":   "p\n\n```\nx\n",
			"閉じていない ~~~":   "p\n\n~~~\nx\n",
			"閉じていない <pre>": "p\n\n<pre>\nx\n",
			"閉じていない <!--":  "p\n\n<!-- x\n",
		} {
			if _, err := PlanAddComment(r, []byte(doc), c); !errors.Is(err, ErrNoCommentPlace) {
				t.Errorf("%s: エラー = %v, want ErrNoCommentPlace", name, err)
			}
		}
	})
}

// TestPlanAddComment は、書く所と空行・改行コード・空白の詰め方を検証する
// （UT-126 のケース 6〜16・18。根拠: FR-161, MD-093, FR-143 / IMP-139。4.172.0）。
func TestPlanAddComment(t *testing.T) {
	r := renderer.New()
	const (
		c = "<!-- L1: c -->"
		x = "<!-- L1: x -->"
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
		if want := "p\r\n\r\n<!-- L1: a\r\nb -->\r\n"; got != want {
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
			if want := "p\n\n<!-- L1 " + tt.want + ": c -->\n"; got != want {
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
	} {
		t.Run(tt.name, func(t *testing.T) {
			ch, err := PlanAddComment(r, []byte(tt.doc), c)
			if err != nil {
				t.Fatalf("PlanAddComment がエラーを返した: %v", err)
			}
			// ケース 18: 足すだけで、ほかのバイト列に触れない
			if len(ch) != 1 || len(ch[0].Old) != 0 {
				t.Fatalf("Change = %+v, want Old が空の Patch 1 つ", ch)
			}
			after := spliceAll(t, []byte(tt.doc), ch)
			if len(after) <= len(tt.doc) {
				t.Fatalf("何も足していない: %q", after)
			}
			// 鍵を渡して描く。**行番号の目印も変わらない**（描き直さなくてよい。FR-161）
			sameBody(t, r, []byte(tt.doc), after, renderer.Options{RefKey: testKey})
			sameComments(t, readComments(t, r, string(after)), []Comment{c})
		})
	}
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
// （UT-127 のケース 1〜9・14〜16。根拠: FR-161, MD-093, FR-143 / IMP-139。4.172.0）。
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
			strings.Replace(commentBase, `"p2": b -->`, `"p2": b2 -->`, 1)},
		{"4: 行番号と控えた文字を直す", commentBase, 1, Comment{Line: 9, Kind: AnchorText, Quote: "p3", Text: "b"},
			strings.Replace(commentBase, `<!-- L7 "p2": b -->`, `<!-- L9 "p3": b -->`, 1)},
		{"5: 途中の文を 2 行に（下を指すものも直る）", commentBase, 0, baseComment(0, "a\na2"),
			lines("# T", "", "p1", "", `<!-- L3 "p1": a`, "a2 -->", "", "p2", "", "p3", "", `<!-- L8 "p2": b -->`, `<!-- L10 "p3": c -->`)},
		{"6: 末尾の文を 2 行に（ほかは変わらない）", commentBase, 2, baseComment(2, "c\nc2"),
			strings.Replace(commentBase, `"p3": c -->`, "\"p3\": c\nc2 -->", 1)},
		{"7: 行数を超える行番号のものの、文だけ", lines("p", "", `<!-- L99 "無い文字": x -->`), 0,
			Comment{Line: 99, Kind: AnchorText, Quote: "無い文字", Text: "y"},
			lines("p", "", `<!-- L99 "無い文字": y -->`)},
		{"7: 控えた文字が 201 字のものの、文だけ", lines("p", "", `<!-- L1 "`+strings.Repeat("あ", 201)+`": x -->`), 0,
			Comment{Line: 1, Kind: AnchorText, Quote: strings.Repeat("あ", 201), Text: "y"},
			lines("p", "", `<!-- L1 "`+strings.Repeat("あ", 201)+`": y -->`)},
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
		want := strings.Replace(raw, `"p2": b -->`, `"p2": b2 -->`, 1)
		if got := string(spliceAll(t, []byte(raw), ch)); got != want {
			t.Errorf("結果 = %q\nwant %q", got, want)
		}
	})
}

// TestPlanDeleteComment は、コメントを消す書き換えと、ほかのコメントの行番号の直しを検証する
// （UT-127 のケース 1・10〜17。根拠: FR-161, MD-093, FR-143 / IMP-139。4.172.0）。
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
