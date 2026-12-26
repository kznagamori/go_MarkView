package desktop

import "github.com/kznagamori/go_MarkView/internal/document"

// 本ファイルはコメントのバインドメソッドを持つ（IMP-199, IMP-310, IMP-324, FR-161〜FR-163。4.169.0）。
//
// **編集モードかどうかは見ない。** 代わりに、コメントペインを出す設定と、見ていた一覧の版を確かめる（IMP-109 の Check）。
// 書き込みの手順は編集モードと同じ（editwrite.go の write）で、**本文の行番号が動かないときは描き直さず、新しい一覧を
// 戻り値で返す**（FR-161）。
//
// **書き込み先のパスを受け取らない**（FR-143, IMP-300）。書くのは表示中のファイルの、決まった形の注釈だけである。
// **読むだけの操作（吹き出しを開くなど）は Go を呼ばない**——一覧は DocumentDTO.Comments で届いている。

// AddComment はコメントを付ける（FR-161）。書く所は、いつもファイルの末尾である（MD-093）。
func (a *App) AddComment(req CommentRequestDTO) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{Kind: document.OpAddComment, Comment: req.Comment.comment(), CommentRev: req.Rev})
}

// UpdateComment は、一覧の index 番目（0 起点。ファイルに書かれた順）のコメントを直す（FR-161）。
func (a *App) UpdateComment(index int, req CommentRequestDTO) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{
		Kind: document.OpUpdateComment, Index: index, Comment: req.Comment.comment(), CommentRev: req.Rev,
	})
}

// DeleteComment は、一覧の index 番目のコメントを消す（FR-161）。rev は見ていた一覧の版。
func (a *App) DeleteComment(index int, rev uint64) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{Kind: document.OpDeleteComment, Index: index, CommentRev: rev})
}

// MoveCommentsToEnd は、途中のコメントを末尾へ移し、行番号を lines に書き直す（FR-162。4.170.0）。
//
// lines は、一覧の順に、いま●が出ている行の番号。**どのコメントが途中にあるかは Go 側が決める**（IMP-310）。
func (a *App) MoveCommentsToEnd(lines []int, rev uint64) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{Kind: document.OpMoveComments, Lines: lines, CommentRev: rev})
}

// DeleteAllComments は、すべてのコメントを消す（FR-162。4.170.0）。形の合わない注釈は残す（MD-093）。
func (a *App) DeleteAllComments(rev uint64) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{Kind: document.OpDeleteAllComments, CommentRev: rev})
}

// MarkComment は、一覧の index 番目のコメントの色と完了だけを変える（FR-163。4.186.0）。
//
// **文と控えた文字は受け取らない**——ファイルにあるものを、そのまま残す（IMP-139 の PlanMarkComment）。
func (a *App) MarkComment(index int, color string, done bool, rev uint64) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{
		Kind: document.OpMarkComment, Index: index, CommentRev: rev,
		Comment: document.Comment{Color: document.CommentColor(color), Done: done},
	})
}

// DeleteDoneComments は、完了したコメントをまとめて消す（FR-163。4.186.0）。
func (a *App) DeleteDoneComments(rev uint64) (res CommentResultDTO) {
	defer a.recoverComment(&res)

	return a.writeComment(document.Op{Kind: document.OpDeleteDoneComments, CommentRev: rev})
}

// writeComment は write の結果を CommentResultDTO へ写す（IMP-324）。**呼び出し元は ioMu を持たないこと。**
func (a *App) writeComment(op document.Op) CommentResultDTO {
	w := a.write(op)

	return CommentResultDTO{
		Changed: w.changed, Stale: w.stale, Error: w.err,
		Redraw: w.changed && w.list == nil, Count: w.count, List: w.list,
	}
}
