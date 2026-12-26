package document

import (
	"bytes"
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// comment.go はコメントを付ける・直す・消す書き換えを作る（IMP-139。FR-161, MD-093。4.169.0）。
// 書いた後に解き直して、本文のブロックの並びとコメントの一覧が書こうとしたとおりかを確かめる。

// PlanAddComment は、c をファイルの末尾に足す書き換えを作る（MD-093 の「置き場所」）。**c.Done は見ない**（新しいコメントは
// いつも未完了。FR-163）。書けない文書は ErrNoCommentPlace、決まりに合わない c は ErrBadComment、不正なバイト列は ErrNotEditable。
func PlanAddComment(r *renderer.Renderer, raw []byte, c Comment) (Change, error) {
	d, err := openComments(r, raw)
	if err != nil {
		return nil, err
	}
	return d.add(r, c)
}

// PlanUpdateComment は、一覧の index 番目のコメントを c に置き換える書き換えを作る。中身が同じなら changed は偽。
// **c.Done は見ず、今の完了を保つ**（変えるのは PlanMarkComment だけ。FR-163）。
// 行数が変わるときは、その下を指しているほかのコメントの行番号も、同じ Change で直す（4.170.0）。
func PlanUpdateComment(r *renderer.Renderer, raw []byte, index int, c Comment) (ch Change, changed bool, err error) {
	d, err := openComments(r, raw)
	if err != nil {
		return nil, false, err
	}
	return d.update(r, index, c)
}

// PlanDeleteComment は、一覧の index 番目のコメントを取り除く書き換えを作る（MD-093 の「取り除き方」）。
func PlanDeleteComment(r *renderer.Renderer, raw []byte, index int) (Change, error) {
	d, err := openComments(r, raw)
	if err != nil {
		return nil, err
	}
	return d.delete(r, index)
}

// commentDoc は、コメントの書き換えに使う、解いた文書（IMP-139 の「付ける・直す・消す」の 1・2）。
//
// 位置は、raw のほかはどれも正規化後のテキスト（text）の上の値である。生バイト列へは change がまとめて移す。
type commentDoc struct {
	raw    []byte
	text   []byte
	m      rawMap
	locs   renderer.Locations
	list   []Comment // いまの一覧（ファイルに書かれた順）
	at     []int     // list[i] が locs.Comments.Items の何番目か
	starts []int     // 各行の頭。末尾が改行なら、その後ろ（len(text)）も入る
	shown  []string  // text を描いた HTML の行（verify が要るときに 1 回だけ求める）
}

// openComments は raw を解き、いまの一覧を読む。不正なバイト列は ErrNotEditable。
func openComments(r *renderer.Renderer, raw []byte) (*commentDoc, error) {
	text, m, locs, err := locate(r, raw)
	if err != nil {
		return nil, err
	}
	d := &commentDoc{raw: raw, text: text, m: m, locs: locs, starts: []int{0}}
	d.list, d.at = ParseComments(text, locs.Comments)
	for i, b := range text {
		if b == '\n' {
			d.starts = append(d.starts, i+1)
		}
	}
	return d, nil
}

// span は list[i] の注釈の範囲を返す（行の頭から、行末の改行の手前まで）。
func (d *commentDoc) span(i int) renderer.Span {
	return d.locs.Comments.Items[d.at[i]].Span
}

// lineAt は位置 pos のある行（1 起点）を返す。行末の改行は、その行のうちとする。
func (d *commentDoc) lineAt(pos int) int {
	return sort.SearchInts(d.starts, pos+1)
}

// textEdit は、正規化後のテキストの from から to までを new に替えること。new の改行は、書く改行コードのもの。
type textEdit struct {
	from, to int
	new      []byte
}

// patches は edits を生バイト列の上へ移す。位置は、どれも元の内容の上の値。
func (d *commentDoc) patches(edits []textEdit) []Patch {
	ps := make([]Patch, len(edits))
	for i, e := range edits {
		from, to := d.m.toRaw(e.from), d.m.toRaw(e.to)
		ps[i] = Patch{Offset: from, Old: bytes.Clone(d.raw[from:to]), New: e.new}
	}
	return ps
}

// chain は、**どれも元の内容の上の位置**で書いた、重ならない ps を、前から順に当てる Change にする
// （後の Patch の位置は、前の Patch を当てた後の内容の上の位置。IMP-106）。ps の順は問わない。
func chain(ps []Patch) Change {
	slices.SortStableFunc(ps, func(a, b Patch) int { return a.Offset - b.Offset })
	delta := 0
	for i := range ps {
		ps[i].Offset += delta
		delta += len(ps[i].New) - len(ps[i].Old)
	}
	return ps
}

// verify は、ch を当てた内容を解き直して確かめる（IMP-139 の「確かめ」）。**どれも要る。**
//
//   - 本文のブロックの種類・深さ・中身の文字（Locations.Digest）が変わらない（段落がつながる・リストが 1 つになる・リストの
//     中の閉じていないコードブロックに空行が入る・後ろの `+++` の段落が Front Matter になる、など）
//   - 読み直した一覧が、書こうとした一覧（want）と同じ（閉じていないコードブロックの中に入ると、一覧に現れない）
//   - 閉じていない注釈で終わる生 HTML がある文書（OpenComment）では、描いた HTML も変わらない（行番号の目印を含む。
//     visibleLines）。**ほかの文書では比べない**——描くのは解き直すのの 4 倍ほどかかり、1 MB の文書で 1 秒近くになる（NFR-012）
func (d *commentDoc) verify(r *renderer.Renderer, ch Change, want []Comment) error {
	after, err := ch.Apply(d.raw)
	if err != nil {
		return err
	}
	got, err := openComments(r, after)
	if err != nil {
		return err
	}
	if !slices.Equal(got.list, want) || got.locs.Digest != d.locs.Digest {
		return ErrNoCommentPlace
	}
	if !d.locs.OpenComment {
		return nil
	}
	if d.shown == nil { // 書き方を変えて何度か確かめるので、元の文書を描くのは 1 回にする
		d.shown = visibleLines(r, d.text)
	}
	if !slices.Equal(visibleLines(r, got.text), d.shown) {
		return ErrNoCommentPlace
	}
	return nil
}

// markKey は、比べるために描くときの目印の鍵（IMP-120）。画面には渡さないので、どの値でもよい。
const markKey = "0000000000000000"

// markNumber は、行番号の目印の、鍵と番号。
var markNumber = regexp.MustCompile(markKey + `:[0-9]+"`)

// visibleLines は、text を描いた HTML の行を、空白だけの行（ブロックの間に残る、注釈の改行と字下げ）を除いて返す。
//
// **行番号の目印（IMP-129）を付けて描き、番号だけを除く**（4.189.0。BUG-133）。前の閉じていない注釈を、取り除いたコメントの
// 代わりに次の注釈の `-->` が閉じると、その前に書いた目印だけが注釈の中に入って消える。番号は、行が減れば変わってよい。
func visibleLines(r *renderer.Renderer, text []byte) []string {
	res, err := r.Render(text, renderer.Options{RefKey: markKey})
	if err != nil {
		return nil // 描けない文書は表示もできないので、ここへは来ない
	}
	body := markNumber.ReplaceAllLiteralString(res.HTML, `"`)
	return slices.DeleteFunc(strings.Split(body, "\n"), func(l string) bool { return isBlank([]byte(l)) })
}

// --- 付ける ---

// add は PlanAddComment の本体。
func (d *commentDoc) add(r *renderer.Renderer, c Comment) (Change, error) {
	c, err := d.checkAnchor(c)
	if err != nil {
		return nil, err
	}
	if c.Text = trimCommentText(c.Text); c.Text == "" || !c.Color.known() {
		return nil, ErrBadComment
	}
	c.Done = false
	eol := lastNewline(d.raw)
	return atEnd(func(blank bool) (Change, error) {
		ch := chain(d.patches([]textEdit{d.appendNotes(c.Encode(eol)+eol, eol, blank)}))
		return ch, d.verify(r, ch, append(slices.Clone(d.list), c))
	})
}

// atEnd は、末尾に注釈を足す書き換え plan を、空行を挟む形で作り、本文の見え方が変わるなら、挟まない形で作り直す
// （MD-093 の「置き場所」の 5。4.189.0。BUG-132）。
//
// リストの項目の中の閉じていないコードブロックで終わる文書では、挟んだ空行がコードの中身になる。行の頭から書いた注釈は、空行が
// 無くてもリストを終わらせる。**一番外側の閉じていないコードブロックでは、どちらでも中に入るので、書かない。**
func atEnd(plan func(blank bool) (Change, error)) (Change, error) {
	ch, err := plan(true)
	if errors.Is(err, ErrNoCommentPlace) {
		ch, err = plan(false)
	}
	if err != nil {
		return nil, err
	}
	return ch, nil
}

// checkAnchor は、新しく書くコメントの行番号と控えた文字を確かめ、続く空白を半角空白 1 つに詰めて返す（FR-161, MD-093）。
// 決まりに合わなければ ErrBadComment。
func (d *commentDoc) checkAnchor(c Comment) (Comment, error) {
	c.Before, c.Quote, c.After = squashSpaces(c.Before), squashSpaces(c.Quote), squashSpaces(c.After)
	fits := func(s string, limit int) bool { return utf8.RuneCountInString(s) <= limit }

	ok := c.Line >= 1 && c.Line <= CountLines(d.text) &&
		fits(c.Quote, MaxQuote) && fits(c.Before, MaxContext) && fits(c.After, MaxContext)
	switch c.Kind {
	case AnchorNone:
		ok = ok && c.Before+c.Quote+c.After == ""
	case AnchorText:
		ok = ok && c.Quote != ""
	case AnchorLine:
		ok = ok && c.Quote != "" && c.Before+c.After == ""
	default:
		ok = false
	}
	if !ok {
		return Comment{}, ErrBadComment
	}
	return c, nil
}

// squashSpaces は、続く空白（MD-093 の 5 つ）を半角空白 1 つに詰める。前後も除かずに 1 つ残す。
func squashSpaces(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(commentSpaces, s[i]) < 0 {
			b.WriteByte(s[i])
		} else if i == 0 || strings.IndexByte(commentSpaces, s[i-1]) < 0 {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// appendNotes は、notes（改行で終わる注釈）をファイルの末尾に足す書き換えを返す（MD-093 の「置き場所」）。
// blank が偽なら、本文との間に空行を挟まない（atEnd）。
func (d *commentDoc) appendNotes(notes, eol string, blank bool) textEdit {
	insert := func(pos int, s string) textEdit { return textEdit{from: pos, to: pos, new: []byte(s)} }

	// ファイルがコメントで終わっていれば、空行を挟まずにその次の行へ書く。後ろに元からあった空行は、そのまま残す。
	// 末尾の並びの最後が形の合わない注釈なら、コメントで終わっているとはしない
	if items := d.locs.Comments.Items; d.locs.Comments.Tail < len(items) && len(d.at) > 0 && d.at[len(d.at)-1] == len(items)-1 {
		stop := items[len(items)-1].Span.Stop
		if stop == len(d.text) {
			return insert(stop, eol+notes)
		}
		return insert(stop+1, notes)
	}

	end := len(d.text)
	if end == 0 {
		return insert(end, notes)
	}
	head := ""
	body, ended := bytes.CutSuffix(d.text, []byte{'\n'})
	if !ended {
		head = eol
	}
	if blank && !isBlank(body[bytes.LastIndexByte(body, '\n')+1:]) { // 最後の行が空行でなければ、空行を 1 つ挟む
		head += eol
	}
	return insert(end, head+notes)
}

// isBlank は、b が空白（MD-093 の 5 つ）だけかを返す。
func isBlank(b []byte) bool {
	return len(bytes.Trim(b, commentSpaces)) == 0
}

// lastNewline は raw の最後の改行コードを返す。改行が 1 つも無ければ LF（MD-093 の「置き場所」の 3）。
func lastNewline(raw []byte) string {
	i := bytes.LastIndexAny(raw, "\r\n")
	if i < 0 {
		return "\n"
	}
	if i > 0 && raw[i] == '\n' && raw[i-1] == '\r' {
		i--
	}
	return newlineAt(raw, i)
}

// --- 直す・消す ---

// update は PlanUpdateComment の本体。
func (d *commentDoc) update(r *renderer.Renderer, index int, c Comment) (Change, bool, error) {
	if index < 0 || index >= len(d.list) {
		return nil, false, ErrBadComment
	}
	if c.Text = trimCommentText(c.Text); c.Text == "" || !c.Color.known() {
		return nil, false, ErrBadComment
	}
	// 行番号と控えた文字が今と同じなら、確かめも空白の詰め直しもしない——元の文字が見つからないもの（手で書いた、行数を
	// 超える番号や長すぎる文字も）は、そのまま残して文と色だけを直す（FR-161。4.171.0）
	old := d.list[index]
	c.Done = old.Done
	sameAnchor := func() bool {
		a := c
		a.Text, a.Color = old.Text, old.Color
		return a == old
	}
	if !sameAnchor() {
		var err error
		if c, err = d.checkAnchor(c); err != nil {
			return nil, false, err
		}
	}
	if sameAnchor() && c.Color == old.Color && c.Text == trimCommentText(old.Text) {
		return nil, false, nil
	}

	// 注釈の行数が変われば、その下を指すコメントの行番号も直す。**直したコメント自身も、渡された番号（書く前の行）が下を
	// 指していれば同じに直す**（FR-161）——図や画像へのコメントは番号だけが頼りで、残すと●が別の行へ移る
	s, eol := d.span(index), lastNewline(d.raw)
	last := d.lineAt(s.Stop)
	newLast := d.lineAt(s.Start) + strings.Count(c.Encode("\n"), "\n")
	c.Line = shiftLine(c.Line, last, newLast)
	edits := []textEdit{{from: s.Start, to: s.Stop, new: []byte(c.Encode(eol))}}
	want := slices.Clone(d.list)
	want[index] = c
	for i := range want {
		if i != index {
			want[i].Line = shiftLine(want[i].Line, last, newLast)
			edits = d.renumber(edits, i, want[i].Line)
		}
	}
	ch := chain(d.patches(edits))
	if err := d.verify(r, ch, want); err != nil {
		return nil, false, err
	}
	return ch, true, nil
}

// delete は PlanDeleteComment の本体。
func (d *commentDoc) delete(r *renderer.Renderer, index int) (Change, error) {
	if index < 0 || index >= len(d.list) {
		return nil, ErrBadComment
	}
	return d.removeComments(r, func(i int) bool { return i == index })
}
