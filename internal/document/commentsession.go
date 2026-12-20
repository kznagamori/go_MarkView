package document

// commentsession.go は、編集の判断（EditSession。IMP-109）のうち、コメントの分を持つ（FR-160〜FR-162。4.169.0）。

// CanComment は doc にコメントを書けるかを返す（FR-161）。shown は、コメントペインを出す設定か
// （App.cfg.CommentsVisible）。doc が Markdown で、CanStart が真で、shown が真のとき。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-131 のケース 2 が赤）。
func (s *EditSession) CanComment(doc *Document, showing, shown bool) bool {
	return false
}

// CommentRev はコメントの一覧の版を返す（IMP-302 の CommentRev）。一覧が変わりうるたびに増える。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-131 のケース 13 ほかが赤）。
func (s *EditSession) CommentRev() uint64 {
	return 0
}
