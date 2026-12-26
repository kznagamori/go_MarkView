package document

import (
	"errors"
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// TestPlanMoveComments は、まとめ直しを検証する
// （UT-129 のケース 1・2・4〜12・15〜18。根拠: FR-162, MD-093, FR-143, FR-110 / IMP-139。4.172.0）。
//
// 基本の文書は commentBase（UT-127 と同じ）。lines は一覧の順に、いま●が出ている行の番号である。
func TestPlanMoveComments(t *testing.T) {
	r := renderer.New()

	refused := []struct {
		name string
		doc  string
		at   []int
		want error
	}{
		{"1: 数が足りない", commentBase, []int{3, 7}, ErrBadComment},
		{"1: 数が多い", commentBase, []int{3, 7, 9, 9}, ErrBadComment},
		{"1: 0 を含む", commentBase, []int{0, 7, 9}, ErrBadComment},
		{"1: 行数を超える値を含む", commentBase, []int{3, 7, 13}, ErrBadComment},
		{"2: 閉じていないコードブロックで終わる文書",
			lines("p1", "", "<!-- L1: c -->", "", "p2", "", "```", "x"), []int{1}, ErrNoCommentPlace},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			ch, _, changed, err := PlanMoveComments(r, []byte(tt.doc), tt.at)
			if !errors.Is(err, tt.want) {
				t.Errorf("エラー = %v, want %v", err, tt.want)
			}
			if changed || len(ch) != 0 {
				t.Errorf("changed = %v, Change = %+v, want 何も返さない", changed, ch)
			}
		})
	}

	// 途中にコメントが無い文書（1〜9 行目は commentBase から a を除いたもの）
	tailOnly := lines("# T", "", "p1", "", "p2", "", "p3", "", `<!-- L5 "p2": b -->`, `<!-- L7 "p3": c -->`)

	t.Run("4: 動かすものも、違う番号も無い", func(t *testing.T) {
		_, moved, changed, err := PlanMoveComments(r, []byte(tailOnly), []int{5, 7})
		if err != nil || changed || moved != 0 {
			t.Errorf("moved = %d, changed = %v, err = %v, want 0, false, nil", moved, changed, err)
		}
	})

	tests := []struct {
		name  string
		doc   string
		at    []int
		moved int
		want  string
	}{
		{"5: 番号の 1 つだけが違う", tailOnly, []int{5, 3}, 0,
			strings.Replace(tailOnly, `<!-- L7 "p3": c -->`, `<!-- L3 "p3": c -->`, 1)},
		{"6: 途中の 1 つを、末尾の並びの先頭へ", commentBase, []int{3, 7, 9}, 1,
			lines("# T", "", "p1", "", "p2", "", "p3", "",
				`<!-- L3 "p1": a -->`, `<!-- L5 "p2": b -->`, `<!-- L7 "p3": c -->`)},
		{"7: 動かさないものの番号も直す", commentBase, []int{3, 7, 3}, 1,
			lines("# T", "", "p1", "", "p2", "", "p3", "",
				`<!-- L3 "p1": a -->`, `<!-- L5 "p2": b -->`, `<!-- L3 "p3": c -->`)},
		{"8: 取り除く行を指す番号は、その下の最初に残る行", commentBase, []int{3, 5, 9}, 1,
			lines("# T", "", "p1", "", "p2", "", "p3", "",
				`<!-- L3 "p1": a -->`, `<!-- L5 "p2": b -->`, `<!-- L7 "p3": c -->`)},
		{"9: 末尾にコメントが無い",
			lines("p1", "", "<!-- L1: a -->", "", "p2", "", "<!-- L5: b -->", "", "p3"), []int{1, 5}, 2,
			lines("p1", "", "p2", "", "p3", "", "<!-- L1: a -->", "<!-- L3: b -->")},
		{"10: <!-- --> が残る（1 行）",
			lines("- a", "", "<!-- L1: x -->", "- b", "", "p", "", `<!-- L6 "p": y -->`), []int{1, 6}, 1,
			lines("- a", "", "<!-- -->", "- b", "", "p", "", "<!-- L1: x -->", `<!-- L6 "p": y -->`)},
		{"10: <!-- --> が残る（2 行にわたるもの）",
			lines("- a", "", "<!-- L1: x", "x2 -->", "- b", "", "p", "", `<!-- L7 "p": y -->`), []int{1, 7}, 1,
			lines("- a", "", "<!-- -->", "- b", "", "p", "", "<!-- L1: x", "x2 -->", `<!-- L6 "p": y -->`)},
		{"11: 末尾に形の合わない注釈が混ざる",
			lines("p", "", "<!-- L1: a -->", "<!-- TODO -->", "<!-- L1: b -->"), []int{1, 1}, 1,
			lines("p", "", "<!-- TODO -->", "<!-- L1: a -->", "<!-- L1: b -->")},
		{"18: 字下げした注釈を、リストで終わる文書の末尾へ",
			lines("p1", "", "  <!-- L1: a -->", "", "- b"), []int{1}, 1,
			lines("p1", "", "- b", "", "<!-- L1: a -->")},
		{"24: リストの中の閉じていないコードで終わる文書は、空行を挟まずに足す",
			lines("<!-- L1: a -->", "", "- ```", "  a"), []int{3}, 1,
			lines("- ```", "  a", "<!-- L1: a -->")},
		{"25: 脚注と、引用の中の閉じていない注釈",
			lines("<!-- L1: a -->", "", "p[^1]", "", "[^1]: n", "", "> <!-- x", "", "q"), []int{3}, 1,
			lines("p[^1]", "", "[^1]: n", "", "> <!-- x", "", "q", "", "<!-- L1: a -->")},
		{"12: 原文のバイト列のまま（手で書いた &lt; と、2 行の文）",
			lines("# T", "", "p1", "", `<!-- L9 "p1": a &lt;b&gt; -->`, "", "p2", "", `<!-- L9 "p2": b1`, "b2 &lt;c&gt; -->", "", "p3"),
			[]int{3, 7}, 2,
			lines("# T", "", "p1", "", "p2", "", "p3", "", `<!-- L3 "p1": a &lt;b&gt; -->`, `<!-- L5 "p2": b1`, "b2 &lt;c&gt; -->")},
	}
	for _, tt := range tests {
		for _, v := range []struct{ name, doc, want string }{
			{"LF", tt.doc, tt.want},
			{"BOM と CRLF", bom + crlf(tt.doc), bom + crlf(tt.want)}, // ケース 17
		} {
			t.Run(tt.name+"/"+v.name, func(t *testing.T) {
				ch, moved, changed, err := PlanMoveComments(r, []byte(v.doc), tt.at)
				if err != nil || !changed {
					t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
				}
				if moved != tt.moved {
					t.Errorf("moved = %d, want %d", moved, tt.moved)
				}
				after := spliceAll(t, []byte(v.doc), ch)
				if string(after) != v.want {
					t.Errorf("結果 = %q\nwant %q", after, v.want)
				}
				sameBody(t, r, []byte(v.doc), after, renderer.Options{}) // ケース 15
				checkInverse(t, []byte(v.doc), ch)                       // ケース 16
			})
		}
	}
}

// TestPlanDeleteAllComments は、すべて削除を検証する
// （UT-129 のケース 3・13〜17。根拠: FR-162, MD-093, FR-143 / IMP-139。4.172.0）。
func TestPlanDeleteAllComments(t *testing.T) {
	r := renderer.New()

	tests := []struct {
		name string
		doc  string
		n    int
		want string
	}{
		{"3: 閉じていないコードブロックで終わる文書も、取り除くだけなら書ける",
			lines("p1", "", "<!-- L1: c -->", "", "p2", "", "```", "x"), 1,
			lines("p1", "", "p2", "", "```", "x")},
		{"13: 基本の文書", commentBase, 3, lines("# T", "", "p1", "", "p2", "", "p3")},
		{"14: 形の合わない注釈は残る",
			lines("p", "", "<!-- L1: a -->", "<!-- TODO -->", "", "q", "", "<!-- L6: b -->"), 2,
			lines("p", "", "<!-- TODO -->", "", "q")},
	}
	for _, tt := range tests {
		for _, v := range []struct{ name, doc, want string }{
			{"LF", tt.doc, tt.want},
			{"BOM と CRLF", bom + crlf(tt.doc), bom + crlf(tt.want)}, // ケース 17
		} {
			t.Run(tt.name+"/"+v.name, func(t *testing.T) {
				ch, n, err := PlanDeleteAllComments(r, []byte(v.doc), false)
				if err != nil || n != tt.n {
					t.Fatalf("n = %d, err = %v, want %d, nil", n, err, tt.n)
				}
				after := spliceAll(t, []byte(v.doc), ch)
				if string(after) != v.want {
					t.Errorf("結果 = %q\nwant %q", after, v.want)
				}
				sameBody(t, r, []byte(v.doc), after, renderer.Options{}) // ケース 15
				checkInverse(t, []byte(v.doc), ch)                       // ケース 16
			})
		}
	}

	t.Run("14: コメントが 1 つも無い", func(t *testing.T) {
		ch, n, err := PlanDeleteAllComments(r, []byte("p\n\n<!-- TODO -->\n"), false)
		if err != nil || n != 0 || len(ch) != 0 {
			t.Errorf("Change = %+v, n = %d, err = %v, want 空, 0, nil", ch, n, err)
		}
	})
}
