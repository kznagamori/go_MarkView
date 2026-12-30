package document

import (
	"regexp"
	"slices"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// commentmove.go はコメントの取り除き方と、まとめ直し・すべて削除を持つ（IMP-139。FR-162, MD-093。4.170.0）。

// PlanMoveComments は、途中のコメントを末尾へ移し、すべての行番号を書き直し、色の無いものに黄の印を書き足す（FR-162。
// 色は 4.317.0）。
// lines は一覧の順に、いま●が出ている行の番号（書く前の内容での行）。moved は移した数。
func PlanMoveComments(r *renderer.Renderer, raw []byte, lines []int) (ch Change, moved int, changed bool, err error) {
	d, err := openComments(r, raw)
	if err != nil {
		return nil, 0, false, err
	}
	return d.move(r, lines)
}

// PlanDeleteAllComments は、すべてのコメントを取り除く（FR-162）。n は消した数。形の合わない注釈は残す。
// onlyDone が真なら、完了したものだけを取り除く（FR-163。4.186.0。残るコメントの行番号は、1 つ消すときと同じに直す）。
func PlanDeleteAllComments(r *renderer.Renderer, raw []byte, onlyDone bool) (ch Change, n int, err error) {
	d, err := openComments(r, raw)
	if err != nil {
		return nil, 0, err
	}
	return d.deleteAll(r, onlyDone)
}

// emptyNote は、取り除いた所に残す中身の無い注釈（MD-093 の「取り除き方」の 2）。どのブロックの間にあっても見え方を
// 変えない。
const emptyNote = "<!-- -->"

// removal は、注釈を取り除く書き換えと、行番号の対応。
type removal struct {
	edits []textEdit
	gaps  []lineGap // 上から順
	lines int       // 取り除いた後の行数
}

// lineGap は、元の first〜last 行目が、put 行（0 か 1）に替わったこと。
type lineGap struct{ first, last, put int }

// newLine は、元の行 n の、取り除いた後の番号を返す（IMP-139 の「まとめ直し」の 5）。
// 取り除く行そのものを指していれば、その下の最初に残る行（無ければ、最後に残る行）とする。
func (rm removal) newLine(n int) int {
	delta := 0
	for _, g := range rm.gaps {
		if n < g.first {
			break
		}
		if n <= g.last {
			return max(1, min(min(n, g.first+g.put)+delta, rm.lines))
		}
		delta += g.put - (g.last - g.first + 1)
	}
	return n + delta
}

// remove は、marked（注釈のブロックごとの印）の注釈を取り除く書き換えを返す（MD-093 の「取り除き方」の表）。
// keep が真なら、どれも中身の無い注釈に替える（ただ取り除くと見え方が変わるときの落とし先）。
func (d *commentDoc) remove(marked []bool, keep bool) removal {
	items := d.locs.Comments.Items
	total := CountLines(d.text)
	rm := removal{lines: total}
	for i := 0; i < len(items); i++ {
		if !marked[i] {
			continue
		}
		// 間が空白だけのものは、ひとまとまりにして当てはめる
		j := i
		for j+1 < len(items) && marked[j+1] && isBlank(d.text[items[j].Span.Stop:items[j+1].Span.Start]) {
			j++
		}
		top, bottom := d.lineAt(items[i].Span.Start), d.lineAt(items[j].Span.Stop)
		first, last := top, bottom
		next := last + 1 // まとまりの後ろの、空行でない最初の行
		for next <= total && isBlank(d.line(next)) {
			next++
		}

		put, stay := 0, "" // put が 1 なら、まとまりを stay の 1 行に替える（stay が空なら空行）
		above, below := first == 1 || isBlank(d.line(first-1)), next > last+1
		switch {
		case keep:
			put, stay = 1, emptyNote
		case next > total: // 1: ファイルの末尾。直前の空行も 1 つ取り除く
			if first > 1 && above {
				first--
			}
		case d.separates(items[i], d.line(next)): // 2: 前後のブロックを区切る役目を残す
			put, stay = 1, emptyNote
		case above && below: // 3: 空行が 2 つ続かないようにする。**取り除くのは後ろの空行**（前の行の番号が動かない）
			last++
		case !above && !below:
			// 3: 空行を 1 つ残す。隣がほかの注釈なら、区切りは要らない
			hidden := i > 0 && d.lineAt(items[i-1].Span.Stop) == first-1 ||
				j+1 < len(items) && d.lineAt(items[j+1].Span.Start) == last+1
			if !hidden {
				put = 1
			}
		}

		e := textEdit{from: d.starts[first-1], to: len(d.text), new: []byte(stay)}
		if put == 1 {
			e.to = items[j].Span.Stop // 行末の改行は、元のものを残す
		} else if last < len(d.starts) {
			e.to = d.starts[last]
		}
		if d.joinsNewlines(e) {
			first, last, put = top, bottom, 1
			e = textEdit{from: d.starts[top-1], to: items[j].Span.Stop, new: []byte(emptyNote)}
		}
		rm.edits = append(rm.edits, e)
		rm.gaps = append(rm.gaps, lineGap{first: first, last: last, put: put})
		rm.lines += put - (last - first + 1)
		i = j
	}
	return rm
}

// joinsNewlines は、e を当てると、前の行の CR だけの改行と後ろの LF が、1 つの CRLF につながるかを返す（CR と LF の混ざった
// 文書だけで起きる）。つながると行が 1 つ減り、前後のブロックもつながりうる。
func (d *commentDoc) joinsNewlines(e textEdit) bool {
	from, to := d.m.toRaw(e.from), d.m.toRaw(e.to)
	return len(e.new) == 0 && from > 0 && d.raw[from-1] == '\r' && to < len(d.raw) && d.raw[to] == '\n'
}

// line は n 行目（1 起点）の中身を、改行を除いて返す。
func (d *commentDoc) line(n int) []byte {
	if n == len(d.starts) {
		return d.text[d.starts[n-1]:]
	}
	return d.text[d.starts[n-1] : d.starts[n]-1]
}

// listMarker は、リストの項目の頭（`-` `*` `+` か、1〜9 桁の数字と `.` か `)`。後ろが空白か行末）。
var listMarker = regexp.MustCompile(`^(?:[-*+]|[0-9]{1,9}[.)])(?:[ \t]|$)`)

// separates は、注釈 b が前後のブロックを区切る役目を持つかを返す（MD-093 の「取り除き方」の 2）。next は次の空行でない行。
//
// 空白で始まる行は前のリストの中へ入りうる。前がリストで次もリストなら 1 つのリストになる。**どちらも空行を残すだけ
// では防げず、ブロックの並びの比較（verify）でも見つからない形がある**（間の空いたリストの後ろの、字下げした段落）。
// 前に何も無ければ（文書の頭か Front Matter の直後）、つながる相手が無い。
func (d *commentDoc) separates(b renderer.CommentBlock, next []byte) bool {
	if isBlank(d.text[d.locs.Body:b.Span.Start]) {
		return false
	}
	return next[0] == ' ' || next[0] == '\t' || b.AfterList && listMarker.Match(next)
}

// planRemoval は、marked の注釈を取り除く Change を作って確かめる。rest は、取り除いた後の行番号の対応から、ほかの
// 書き換えと、書いた後の一覧を作る。
//
// 確かめに通らなければ、**取り除くものをすべて中身の無い注釈に替えて、もう一度確かめる**（IMP-139）。
func (d *commentDoc) planRemoval(r *renderer.Renderer, marked []bool, rest func(rm removal) ([]textEdit, []Comment)) (ch Change, err error) {
	for _, keep := range []bool{false, true} {
		rm := d.remove(marked, keep)
		edits, want := rest(rm)
		ch = chain(d.patches(append(rm.edits, edits...)))
		if err = d.verify(r, ch, want); err == nil {
			return ch, nil
		}
	}
	return nil, err
}

// removeComments は、target が真を返すコメントを取り除き、残りの行番号を直す Change を作る。
func (d *commentDoc) removeComments(r *renderer.Renderer, target func(i int) bool) (Change, error) {
	marked := make([]bool, len(d.locs.Comments.Items))
	for i := range d.list {
		marked[d.at[i]] = target(i)
	}
	return d.planRemoval(r, marked, func(rm removal) (edits []textEdit, want []Comment) {
		for i, c := range d.list {
			if !target(i) {
				c.Line = rm.newLine(c.Line)
				edits, want = d.renumber(edits, i, c.Line), append(want, c)
			}
		}
		return edits, want
	})
}

// deleteAll は PlanDeleteAllComments の本体。
func (d *commentDoc) deleteAll(r *renderer.Renderer, onlyDone bool) (Change, int, error) {
	target := func(i int) bool { return !onlyDone || d.list[i].Done }
	n := 0
	for i := range d.list {
		if target(i) {
			n++
		}
	}
	if n == 0 {
		return nil, 0, nil
	}
	ch, err := d.removeComments(r, target)
	if err != nil {
		return nil, 0, err
	}
	return ch, n, nil
}

// move は PlanMoveComments の本体（IMP-139 の「まとめ直し」）。
func (d *commentDoc) move(r *renderer.Renderer, lines []int) (ch Change, moved int, changed bool, err error) {
	total := CountLines(d.text)
	if len(lines) != len(d.list) || slices.ContainsFunc(lines, func(n int) bool { return n < 1 || n > total }) {
		return nil, 0, false, ErrBadComment
	}

	// 動かさないもの: ファイルの最後まで、形の合うコメントだけが続いている部分。list[moved:] がそれになる
	blocks := d.locs.Comments
	moved = len(d.list)
	for last := len(blocks.Items) - 1; moved > 0 && last >= blocks.Tail && d.at[moved-1] == last; last-- {
		moved--
	}
	marked := make([]bool, len(blocks.Items))
	for _, at := range d.at[:moved] {
		marked[at] = true
	}

	if moved == 0 && slices.EqualFunc(d.list, lines, func(c Comment, n int) bool { return c.Line == n }) && !d.lacksColor() {
		return nil, 0, false, nil
	}
	ch, err = atEnd(func(blank bool) (Change, error) {
		return d.planRemoval(r, marked, func(rm removal) ([]textEdit, []Comment) {
			return d.placeAtEnd(rm, lines, moved, blank)
		})
	})
	if err != nil {
		return nil, 0, false, err
	}
	return ch, moved, true, nil
}

// lacksColor は、色がファイルに書かれていないコメントがあるかを返す。
func (d *commentDoc) lacksColor() bool {
	for i := range d.list {
		if _, ok := d.colorEdit(i); ok {
			return true
		}
	}
	return false
}

// placeAtEnd は、list[:moved] を動かさないものの直前（無ければファイルの末尾）へ書き、すべての行番号を lines に直し、
// 色の無いものに黄の印を書き足す書き換えと、書いた後の一覧を返す。
//
// **注釈の原文のバイト列をそのまま移し、替えるのは行番号の数字と、色の無い印だけとする**——組み立て直すと、手で書いたものの中身が
// 変わりうる。**行の頭の空白だけは移さない**（MD-093 の「行の頭から書く」）。字下げしたままでは、リストで終わる文書の
// 末尾で、リストの中へ入る。blank は appendNotes へ渡す。
func (d *commentDoc) placeAtEnd(rm removal, lines []int, moved int, blank bool) (edits []textEdit, want []Comment) {
	eol := lastNewline(d.raw)
	want = slices.Clone(d.list)
	var notes []byte
	for i := range want {
		want[i].Line = rm.newLine(lines[i])
		mark, uncolored := d.colorEdit(i)
		if i >= moved {
			edits = d.renumber(edits, i, want[i].Line)
			if uncolored {
				edits = append(edits, mark)
			}
			continue
		}
		number := d.numberEdit(i, want[i].Line)
		notes = append(notes, commentHead...)
		notes = append(notes, number.new...)
		rest := number.to
		if uncolored { // 印は、数字のすぐ後ろにある
			notes, rest = append(notes, mark.new...), mark.to
		}
		notes = append(notes, d.raw[d.m.toRaw(rest):d.m.toRaw(d.span(i).Stop)]...)
		notes = append(notes, eol...)
	}
	switch {
	case moved == 0:
	case moved < len(want):
		at := d.span(moved).Start
		edits = append(edits, textEdit{from: at, to: at, new: notes})
	default:
		// 取り除くまとまりの後ろには必ず本文かほかの注釈があるので、ファイルの終わり方は変わらない
		edits = append(edits, d.appendNotes(string(notes), eol, blank))
	}
	return edits, want
}
