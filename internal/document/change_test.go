package document

import (
	"errors"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// UT-123: 書き換えの並びの適用と逆（Change）。根拠: FR-143, FR-144, FR-145, FR-161, FR-162 / IMP-106, IMP-139（4.172.0）。

// pt は Patch を {Offset, Old, New} の順に書くための短い形。
func pt(offset int, old, new string) Patch {
	return Patch{Offset: offset, Old: []byte(old), New: []byte(new)}
}

// TestChange_Apply は、並べた Patch を前から順に当てることと、その逆を検証する（UT-123 のケース 1〜9・18）。
//
// **後の Patch の位置は、前の Patch を当てた後の内容の上の位置である**（IMP-106）。ケース 1 が要で、元の内容の上の位置と
// して扱う実装は、Patch が 1 つのときと後ろから順に並べたとき（ケース 5）には正しく動き、コードブロックとコメントの
// 行番号を一緒に書くときだけ、ずれた所を書き換える。
func TestChange_Apply(t *testing.T) {
	const base = "aaa\nbbb\nccc\n"

	// 拒むケース（UT-013）。途中まで当てたものを返さない。
	refused := []struct {
		name string
		ch   Change
	}{
		{"1: 2 つ目の位置を元の内容の上で書いたもの", Change{pt(0, "aaa", "a"), pt(4, "bbb", "bb")}},
		{"2: 2 つ目の Offset が負", Change{pt(0, "aaa", "a"), pt(-1, "b", "")}},
		{"2: 2 つ目が長さを超える", Change{pt(0, "aaa", "a"), pt(9, "\nx", "")}},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.ch.Apply([]byte(base))
			if !errors.Is(err, ErrChanged) {
				t.Errorf("Apply のエラー = %v, want ErrChanged", err)
			}
			if got != nil {
				t.Errorf("Apply = %q, want nil（途中まで当てたものを返さない）", got)
			}
		})
	}

	applied := []struct {
		name string
		ch   Change
		want string
	}{
		{"3: Patch が 1 つ", Change{pt(4, "bbb", "B")}, "aaa\nB\nccc\n"},
		{"4: 前から 2 つ", Change{pt(0, "aaa", "a"), pt(2, "bbb", "bb")}, "a\nbb\nccc\n"},
		{"5: 後ろが先", Change{pt(8, "ccc", "c"), pt(0, "aaa", "AAAA")}, "AAAA\nbbb\nc\n"},
		{"6: 同じ所へ続けて足す", Change{pt(12, "", "x\n"), pt(14, "", "y\n")}, "aaa\nbbb\nccc\nx\ny\n"},
		{"7: 空の Change", Change{}, base},
		{"18: 前の Patch が書いた所に重なる", Change{pt(4, "bbb", "xyz"), pt(2, "a\nx", "-"), pt(3, "y", "YY")}, "aa-YYz\nccc\n"},
	}
	for _, tt := range applied {
		t.Run(tt.name, func(t *testing.T) {
			raw := []byte(base)
			got, err := tt.ch.Apply(raw)
			if err != nil {
				t.Fatalf("Apply がエラーを返した: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("Apply = %q, want %q", got, tt.want)
			}

			// ケース 9: 渡したバイト列は変わらない
			if string(raw) != base {
				t.Errorf("渡したバイト列が %q に変わった", raw)
			}

			// ケース 8: 逆を当てると、元のバイト列と一致する
			back, err := tt.ch.Inverse().Apply(got)
			if err != nil {
				t.Fatalf("Inverse の Apply がエラーを返した: %v", err)
			}
			if string(back) != base {
				t.Errorf("Inverse を当てた結果 = %q, want %q", back, base)
			}
		})
	}

	t.Run("8: 逆は並びも逆になる", func(t *testing.T) {
		inv := Change{pt(0, "aaa", "a"), pt(2, "bbb", "bb")}.Inverse()
		if len(inv) != 2 || inv[0].Offset != 2 || string(inv[0].Old) != "bb" || inv[1].Offset != 0 || string(inv[1].Old) != "a" {
			t.Errorf("Inverse = %+v, want {2 bb bbb} {0 a aaa}", inv)
		}
	})
}

// reflowMiddle と reflowTail は、UT-123 のケース 10〜17 の文書 M（途中にコメント）と文書 T（末尾にコメント）。
var (
	reflowMiddle = lines("# T", "", "p1", "", `<!-- L3 "p1": a -->`, "", "p2")
	reflowTail   = lines("# T", "", "p1", "", `<!-- L3 "p1": a -->`, "<!-- L1: b -->")
)

// TestChange_Reflows は、書き換えで本文の行番号が動くかの判断を検証する（UT-123 のケース 10〜17。FR-161, NFR-012）。
//
// **両方向である。** いつも真を返すと、コメントを 1 つ付けるたびに本文が描き直され、いつも偽を返すと、途中の
// コメントを消した後に行番号が古いまま残る。
func TestChange_Reflows(t *testing.T) {
	r := renderer.New()

	// 文書 M と T の中の注釈の位置は、上の文書のバイト位置を人が数えたもの:
	//   "# T\n\np1\n\n" が 9 バイト。1 つ目の注釈は 9〜27（19 バイト）で、改行は 28。
	const comment = `<!-- L3 "p1": a -->`
	const at = 9
	const tailEnd = 9 + 19 + 1 + 14 + 1 // 文書 T の長さ

	// 文書 M の注釈を 2 行にしたもの（ケース 15 の 2 つ目）
	middle2 := lines("# T", "", "p1", "", `<!-- L3 "p1": a`, `a2 -->`, "", "p2")

	tests := []struct {
		name string
		doc  string
		ch   Change
		want bool
	}{
		{"10: T の最後に注釈を足す", reflowTail, Change{pt(tailEnd, "", "<!-- L3: c -->\n")}, false},
		{"11: T の注釈を 2 つとも、直前の空行ごと取り除く", reflowTail,
			Change{pt(at-1, "\n"+comment+"\n<!-- L1: b -->\n", "")}, false},
		{"12: T の 5 行目の注釈だけを取り除く", reflowTail, Change{pt(at, comment+"\n", "")}, false},
		{"13: T の 5 行目の注釈の文を 2 行にする", reflowTail,
			Change{pt(at, comment, "<!-- L3 \"p1\": a\na2 -->")}, false},
		{"14: M の 5 行目の注釈を行ごと取り除く", reflowMiddle, Change{pt(at, comment+"\n\n", "")}, true},
		{"15: M の 5 行目を <!-- --> に替える（1 行 → 1 行）", reflowMiddle, Change{pt(at, comment, "<!-- -->")}, false},
		{"15: 2 行の注釈を <!-- --> に替える（2 行 → 1 行）", middle2,
			Change{pt(at, "<!-- L3 \"p1\": a\na2 -->", "<!-- -->")}, true},
		{"16: M の 5 行目の注釈の文を 2 行にする", reflowMiddle,
			Change{pt(at, comment, "<!-- L3 \"p1\": a\na2 -->")}, true},
		{"17: M の 5 行目の行番号の数字だけを替える", reflowMiddle, Change{pt(at+6, "3", "1")}, false},
	}
	for _, tt := range tests {
		for _, variant := range []struct {
			name string
			raw  string
			ch   Change
		}{
			{"LF", tt.doc, tt.ch},
			// CRLF と BOM でも同じ判断になる（位置の対応を省くと、後ろの本文を見落とす。MD-093, FR-143）
			{"BOM と CRLF", bom + crlf(tt.doc), crlfChange(tt.doc, tt.ch)},
		} {
			t.Run(tt.name+"/"+variant.name, func(t *testing.T) {
				// 前提: 書き換えが、その文書に当てられるもの（位置の数え間違いで、何も見ないまま通らない）
				spliceAll(t, []byte(variant.raw), variant.ch)

				text, _ := Normalize([]byte(variant.raw))
				locs, err := r.Locate(text)
				if err != nil {
					t.Fatalf("前提: Locate がエラーを返した: %v", err)
				}
				if got := variant.ch.Reflows([]byte(variant.raw), locs.Comments); got != tt.want {
					t.Errorf("Reflows = %v, want %v", got, tt.want)
				}
			})
		}
	}
}

// crlfChange は、LF の文書 doc に対する Patch 1 つの Change を、BOM を付けて CRLF にした文書に対するものに直す。
func crlfChange(doc string, ch Change) Change {
	out := make(Change, 0, len(ch))
	for _, p := range ch {
		before := crlf(doc[:p.Offset])
		out = append(out, Patch{
			Offset: len(bom) + len(before),
			Old:    []byte(crlf(string(p.Old))),
			New:    []byte(crlf(string(p.New))),
		})
	}
	return out
}
