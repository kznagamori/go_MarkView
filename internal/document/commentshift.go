package document

import (
	"bytes"
	"math"
	"slices"
	"strconv"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// commentshift.go は、本文の行数が変わる書き換えと、コメントの行番号の関係を持つ（IMP-139。FR-145, FR-161）。

// Reflows は、ch を当てると本文の行番号が動くかを返す（Entry.Reflow。IMP-108。4.170.0）。
// 行数が変わる Patch の後ろに、本文（空白と、末尾に続けて並ぶ注釈のほかのもの）があれば真。
// 末尾の最後のコメントと一緒に直前の空行を取り除くときは、後ろに本文が無いので偽。
func (c Change) Reflows(raw []byte, blocks renderer.CommentBlocks) bool {
	text, m, err := mapRaw(raw)
	if err != nil {
		return true // 位置を対応させられない。描き直すほうに倒す
	}
	if blocks.Tail < len(blocks.Items) {
		text = text[:blocks.Items[blocks.Tail].Span.Start]
	}
	// 本文の終わり（最後の空白でない文字の後ろ）。**Patch の位置は、前の Patch を当てた後の内容の上の値**（IMP-106）なので、
	// 当てるたびに一緒にずらす
	end := m.toRaw(len(bytes.TrimRight(text, commentSpaces)))
	for _, p := range c {
		if p.Offset >= end {
			continue
		}
		if newlines(p.Old) != newlines(p.New) && p.Offset+len(p.Old) < end {
			return true
		}
		end += len(p.New) - len(p.Old)
	}
	return false
}

// newlines は改行の数を返す（LF / CRLF / CR を、どれも 1 つと数える）。
func newlines(b []byte) int {
	return bytes.Count(normalizeNewlines(b), []byte{'\n'})
}

// ShiftComments は、コードブロックの書き換え p（IMP-122）で行数が変わるとき、
// コメントの行番号を直す Patch を足した Change を返す。変わらなければ p だけ。
//
// 行番号は**書かれている番号で判断する**（実際の位置とずれていても。どのみち位置は控えた文字で決まる。FR-160）。
func ShiftComments(r *renderer.Renderer, raw []byte, p Patch) (Change, error) {
	// 中身の無いコードブロックが改行なしで終わるとき、書き換えは開きの囲いの行の終わりから始まる（IMP-122 の 4）。
	// その行も範囲に数える
	midLine := p.Offset > 0 && raw[p.Offset-1] != '\n' && raw[p.Offset-1] != '\r'
	before, after := spannedLines(p.Old, midLine), spannedLines(p.New, midLine)
	if before == after {
		return Change{p}, nil
	}
	d, err := openComments(r, raw)
	if err != nil {
		return nil, err
	}

	first := newlines(raw[:p.Offset]) + 1
	last, newLast := first+before-1, first+after-1
	want := slices.Clone(d.list)
	var edits []textEdit
	for i := range want {
		want[i].Line = shiftLine(want[i].Line, last, newLast)
		edits = d.renumber(edits, i, want[i].Line)
	}
	if len(edits) == 0 {
		return Change{p}, nil
	}
	ch := chain(append(d.patches(edits), p))

	// 本文の確かめは PlanCode が済ませている（IMP-122 の 9）。ここで見るのは、一覧が数字のほか変わらないことだけ
	out, err := ch.Apply(raw)
	if err != nil {
		return nil, err
	}
	got, err := openComments(r, out)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(got.list, want) {
		return nil, ErrRejected
	}
	return ch, nil
}

// spannedLines は、b が占める行の数を返す。midLine は、行の途中から始まるか（始まる行も 1 つと数える。行の頭への挿入なら、
// b が空のとき 0）。
func spannedLines(b []byte, midLine bool) int {
	n := newlines(b)
	if len(b) == 0 && midLine || len(b) > 0 && b[len(b)-1] != '\n' && b[len(b)-1] != '\r' {
		n++
	}
	return n
}

// shiftLine は、last 行目で終わっていた範囲が newLast 行目で終わるようになったときの、行 n の新しい番号を返す
// （IMP-139 の「行番号のずらし」）。範囲より下は差を足し、範囲の中は、新しい範囲の最後の行を超えたときだけ最後の行に直す。
//
// 足すと int に収まらない番号（手で書いた極端なもの。どのみち文書の外を指す）は変えない——あふれると、書き換えの全体が
// 確かめで拒まれる。
func shiftLine(n, last, newLast int) int {
	if n <= last {
		return min(n, max(newLast, 1))
	}
	if delta := newLast - last; delta <= 0 || n <= math.MaxInt-delta {
		return n + delta
	}
	return n
}

// renumber は、list[i] の行番号を n に書き換える編集を edits に足す。今と同じなら何も足さない。
// **替えるのは行番号の数字だけ**で、控えた文字も文も触らない（IMP-139 の「行番号のずらし」）。
func (d *commentDoc) renumber(edits []textEdit, i, n int) []textEdit {
	if d.list[i].Line == n {
		return edits
	}
	return append(edits, d.numberEdit(i, n))
}

// numberEdit は、list[i] の行番号の数字だけを n に替える編集を返す。
func (d *commentDoc) numberEdit(i, n int) textEdit {
	s := d.span(i)
	note := d.text[s.Start:s.Stop]
	from := bytes.Index(note, []byte(commentHead)) + len(commentHead)
	to := from
	for note[to] >= '0' && note[to] <= '9' { // 形は parseComment が確かめてある。後ろに必ず数字でない文字がある
		to++
	}
	return textEdit{from: s.Start + from, to: s.Start + to, new: strconv.AppendInt(nil, int64(n), 10)}
}
