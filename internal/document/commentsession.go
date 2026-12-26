package document

import (
	"errors"

	"github.com/kznagamori/go_MarkView/internal/mdfile"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// commentsession.go は、編集の判断（EditSession。IMP-109）のうち、コメントの分を持つ（FR-160〜FR-163。4.169.0）。

// CanComment は doc にコメントを書けるかを返す（FR-161）。shown は、コメントペインを出す設定か
// （App.cfg.CommentsVisible）。doc が Markdown で、CanStart が真で、shown が真のとき。**編集モードかどうかは見ない。**
func (s *EditSession) CanComment(doc *Document, showing, shown bool) bool {
	return shown && s.CanStart(doc, showing) && doc.Kind == mdfile.KindMarkdown
}

// CommentRev はコメントの一覧の版を返す（IMP-302 の CommentRev）。一覧が変わりうるたびに増える。
//
// **文書をまたいで戻さない**——古い文書の一覧で作った指示が、番号だけ合って別のコメントに当たらないようにする。
func (s *EditSession) CommentRev() uint64 {
	return s.crev
}

// isCommentOp は、op がコメントの 7 つのどれかかを返す（4.186.0。それまでは 5 つ）。
func isCommentOp(op OpKind) bool {
	switch op {
	case OpAddComment, OpUpdateComment, OpDeleteComment, OpMoveComments, OpDeleteAllComments,
		OpMarkComment, OpDeleteDoneComments:
		return true
	}
	return false
}

// planComment は、コメントの 7 つの指示の Entry を作る（IMP-109 の表の 5、IMP-139）。変わらなければ changed は偽。
//
// ErrBadComment は ErrStale に写す（一覧の版の照合を通った後なので、通常は起きない。通知しない）。**ErrNoCommentPlace と
// ErrNotEditable はそのまま返す**（理由を知らせる。FR-110。IMP-315）。
func planComment(r *renderer.Renderer, raw []byte, op Op) (e Entry, changed bool, err error) {
	d, err := openComments(r, raw)
	if err != nil {
		return Entry{}, false, err
	}

	e.Comment, changed = true, true
	switch op.Kind {
	case OpAddComment:
		e.Change, err = d.add(r, op.Comment)
	case OpUpdateComment:
		e.Change, changed, err = d.update(r, op.Index, op.Comment)
	case OpDeleteComment:
		e.Change, err = d.delete(r, op.Index)
	case OpMoveComments:
		e.Change, e.Count, changed, err = d.move(r, op.Lines)
	case OpMarkComment:
		e.Change, changed, err = d.mark(r, op.Index, op.Comment.Color, op.Comment.Done)
	default: // OpDeleteAllComments / OpDeleteDoneComments
		e.Change, e.Count, err = d.deleteAll(r, op.Kind == OpDeleteDoneComments)
		changed = e.Count > 0
	}
	if errors.Is(err, ErrBadComment) {
		err = ErrStale
	}
	if err != nil || !changed {
		return Entry{}, false, err
	}
	e.Reflow = e.Change.Reflows(raw, d.locs.Comments)
	return e, true, nil
}

// touchesComments は、e を当てるとコメントの一覧が変わるかを返す（CommentRev を増やすか）。コメントの操作と、行番号を
// ずらしたコードブロックの書き換え（Patch が 2 つ以上あるのはこれだけ。ShiftComments）。取り消しとやり直しでも同じ。
func touchesComments(e Entry) bool {
	return e.Comment || len(e.Change) > 1
}
