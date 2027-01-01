package desktop

import "github.com/kznagamori/go_MarkView/internal/document"

// 本ファイルはコメント（FR-160〜FR-163）の受け渡しに使う型を定める（IMP-324。4.169.0）。処理の中身は comment.go（IMP-199）と
// document（IMP-139）にある。
//
// **位置を渡すのは、Go からフロントエンドへは「書いてある行番号」、フロントエンドから Go へは「いまの行番号」である。**
// いまの位置を求めるのはフロントエンド（IMP-281）で、Go 側はファイルに書かれているものをそのまま返す。**パスを含めない。**

// CommentDTO はコメント 1 つ（document.Comment と同じ。IMP-139）。文字はエスケープを解いたもの。
type CommentDTO struct {
	Line   int    `json:"line"` // 書いてある行番号（1 起点）。いまの位置ではない
	Kind   string `json:"kind"` // "" | "text" | "line"（MD-093 の表）
	Before string `json:"before"`
	Quote  string `json:"quote"`
	After  string `json:"after"`
	Text   string `json:"text"`  // コメントの文。改行は LF
	Color  string `json:"color"` // ""（黄）| "red" | "blue" | "green" | "gray"（FR-163。4.186.0。灰は 4.317.0）
	Done   bool   `json:"done"`  // 完了したか（同上）。AddComment / UpdateComment では見ない（MarkComment で変える）
}

// CommentRequestDTO は AddComment / UpdateComment の引数。
type CommentRequestDTO struct {
	Comment CommentDTO `json:"comment"` // 書く内容。Line はいまの位置の行番号
	Rev     uint64     `json:"rev"`     // 見ていた一覧の版（DocumentDTO.CommentRev ほか）
}

// CommentListDTO はコメントの一覧と、その版。書き込みの後の一覧の全体である（差分にしない）。
type CommentListDTO struct {
	Comments  []CommentDTO `json:"comments"` // 空なら空配列
	Rev       uint64       `json:"rev"`
	LineCount int          `json:"lineCount"` // 書き込んだ後の総行数（UI-060）
}

// CommentResultDTO はコメントの書き込みの結果。
//
// Changed が偽で Stale も Error も無いのは、「内容が変わらなかった」ことを表す（EditResultDTO と同じ。IMP-316）。
type CommentResultDTO struct {
	Changed bool            `json:"changed"` // ファイルを書き換えたか
	Stale   bool            `json:"stale"`   // 見ていた一覧が古かった・ペインを出していない。通知しない
	Error   *ErrorDTO       `json:"error"`   // edit-conflict / edit-failed / comment-rejected
	Redraw  bool            `json:"redraw"`  // 本文の行番号が動き、document:changed で描き直す（IMP-199 の 8。4.170.0）
	Count   int             `json:"count"`   // まとめ直しで移した数・すべて削除と完了の削除で消した数（FR-162, FR-163）
	List    *CommentListDTO `json:"list"`    // 新しい一覧。Changed が真で Redraw が偽のときだけ
}

// commentDTOs は一覧を DTO へ写す。**1 つも無くても nil ではなく空配列にする**（headingsOrEmpty と同じ理由。IMP-302）。
func commentDTOs(list []document.Comment) []CommentDTO {
	dtos := make([]CommentDTO, len(list))
	for i, c := range list {
		dtos[i] = CommentDTO{
			Line: c.Line, Kind: string(c.Kind), Before: c.Before, Quote: c.Quote, After: c.After, Text: c.Text,
			Color: string(c.Color), Done: c.Done,
		}
	}

	return dtos
}

// comment は受け取った内容を document の型へ写す。**値の検査は document が行う**（フロントエンドを信頼できる入力元として
// 扱わない。IMP-300 の 3）。
func (d CommentDTO) comment() document.Comment {
	return document.Comment{
		Line: d.Line, Kind: document.AnchorKind(d.Kind), Before: d.Before, Quote: d.Quote, After: d.After, Text: d.Text,
		Color: document.CommentColor(d.Color), Done: d.Done,
	}
}
