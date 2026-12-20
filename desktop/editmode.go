package desktop

import (
	"errors"

	"github.com/kznagamori/go_MarkView/internal/document"
	"github.com/kznagamori/go_MarkView/internal/mdfile"
)

// 本ファイルは編集モードのバインドメソッドを持つ（IMP-195, IMP-316, FR-140〜FR-144）。
//
// **ここに書くのは、錠を取ること、ファイルを読み書きする関数を呼ぶこと、イベントを送ること
// だけとする。** 編集モードの状態と、書き込んでよいかの判断は document.EditSession（IMP-109）が
// 持つ（IMP-012）。desktop は単体テストの対象外であり（UT-002）、判断をここに書くと
// 書き込みの安全性を担う部分が検証されない。外部エディタ（editor.go）と混ぜない。
//
// **全体を ioMu で包む**（IMP-190）。edit は ioMu が守る。**ioMu を持ったまま読み直すため、
// open ではなく openLocked を呼ぶ**——sync.Mutex は再入できず、open を呼ぶと止まる。
//
// **書き込みの戻り値に DocumentDTO を載せない**（AR-061）。表示は document:changed だけで届き、
// 戻り値とイベントの到着順は決まっていない（IMP-261）。
//
// 書き込みの手順（IMP-195 の表の 1〜8）は、コメントの書き込み（comment.go）と共に editwrite.go の write を使う。

// SetEditMode は編集モードを始める・終える（IMP-310, IMP-195, FR-140）。
//
// **開始できなかった場合も失敗として通知しない**（ボタンは淡色のはずである。UI-021）。結果の
// 状態と版を返し、フロントエンドはそれを写す（IMP-260）。
//
// **編集モードを始めたら（編集モードでない状態から始めたとき）、表示中の文書が Markdown なら、同じ
// ioMu の内側で修飾の目印付きで描き直し、document:changed を送る**（IMP-195, IMP-120。4.75.0。利用者の
// 判断）。openLocked（trigger は reload）を呼び、**鍵は引き継がない**（描き直しは自分の書き込みでは
// ない。FR-143）。描き直しが届くまでの間に押したチェックボックスは Stale で戻る（通知しない）。
// **図のファイルでは描き直さない**——修飾の目印を付けない（FR-146 の対象外）ため、図を描き直すだけに
// なる。読み直しに失敗したら、書き込みと同じく error イベントを送る（reloadAfterEdit）。
// **編集モードを終えても描き直さない**（利用者の判断。残った修飾の目印は次の再描画で消え、編集モード
// でない指示は Go 側が拒む。IMP-109 の 1）。
func (a *App) SetEditMode(on bool) (res EditModeDTO) {
	defer a.recoverEditMode(&res)

	// 取らないと、文書を開く処理が edit を決めてから document:changed を送るまでの間に
	// 割り込み、状態が食い違う（IMP-195）。
	a.ioMu.Lock()
	defer a.ioMu.Unlock()

	if on {
		current, showing, _ := a.shownDocument()
		// Start は既に編集モードの間も真を返す（ボタンの二重押しで履歴を消さない。IMP-109）。
		// 描き直すのは、いま始めたときだけにする。
		wasOn := a.edit.On()
		if a.edit.Start(current, showing) && !wasOn && current.Kind == mdfile.KindMarkdown {
			// TextRefs は開く処理が決める（編集モードの間・表示中・同じファイル。IMP-192）。
			a.reloadAfterEdit(current, openRequest{path: current.Path, src: openFromReload, trigger: triggerReload})
		}
	} else {
		a.edit.Stop()
	}

	return EditModeDTO{On: a.edit.On(), Seq: a.edit.Seq()}
}

// SetEditBoxOpen は、フロントエンドで編集欄（セル・コードブロック）が開いたか閉じたかを受け取る
// （IMP-310, IMP-195, FR-140。4.75.0）。
//
// **ドロップを拒むためにだけある。** 値は App.editBoxOpen に写し、ドロップの受け口（IMP-313）だけが
// 読む。Linux ではドロップが JavaScript を通らずに Go へ届くため、フロントエンドだけでは止められない。
// **書き込みの判断には使わない**（Go 側の判断は IMP-109）。フロントエンドから渡すのは真偽値だけで、
// パスも目印も受け取らない。通知しない（IMP-310）。フロントエンドは前の呼び出しの応答を待ってから
// 次を送る（到着順が入れ替わりうるため。IMP-264）。
func (a *App) SetEditBoxOpen(open bool) {
	defer recoverQuiet()

	a.mu.Lock()
	defer a.mu.Unlock()

	a.editBoxOpen = open
}

// SetTask はチェックボックスを書き換える（IMP-310, FR-141, FR-143）。
func (a *App) SetTask(ref string, checked bool) (res EditResultDTO) {
	defer a.recoverEdit(&res)

	return a.writeEdit(document.Op{Kind: document.OpTask, Ref: ref, Checked: checked})
}

// SetCell は表のセルを書き換える（IMP-310, FR-142, FR-143）。
func (a *App) SetCell(ref string, text string) (res EditResultDTO) {
	defer a.recoverEdit(&res)

	return a.writeEdit(document.Op{Kind: document.OpCell, Ref: ref, Text: text})
}

// SetCode はコードブロック・図の中身を書き換える（IMP-310, FR-145, FR-143）。
//
// text は編集欄の値（前置きを除き、改行は LF。IMP-122）。前置きと改行コードの書き戻し・囲いの延長・
// 確かめは document.PlanCode が行う。
func (a *App) SetCode(ref string, text string) (res EditResultDTO) {
	defer a.recoverEdit(&res)

	return a.writeEdit(document.Op{Kind: document.OpCode, Ref: ref, Text: text})
}

// ApplyFormat は選んだ文字に取り消し線・文字色を付ける・外す（IMP-310, FR-146, FR-147, FR-143）。
//
// start / end はブロックの見える文字の中の **Unicode の符号位置での位置**（半開区間）、visible はその
// ブロックの見える文字の全体（IMP-123, IMP-266, IMP-316）。Go 側が組み立てたものと 1 文字でも違えば
// Stale（FR-146）。style の値の検査は document.PlanFormat が行い、フロントエンドを信頼しない。
// **成功して手書きの取り消し線を全体で外したときは Notice に format-widened を載せる**（writeEdit）。
func (a *App) ApplyFormat(ref string, start, end int, visible string, style FormatStyleDTO) (res EditResultDTO) {
	defer a.recoverEdit(&res)

	return a.writeEdit(document.Op{
		Kind: document.OpFormat,
		Ref:  ref,
		Format: document.FormatOp{
			Start:   start,
			End:     end,
			Visible: visible,
			Style:   document.FormatStyle{Strike: style.Strike, Color: style.Color},
		},
	})
}

// UndoEdit は直前の書き換えを取り消す（IMP-310, FR-144）。
func (a *App) UndoEdit() (res EditResultDTO) {
	defer a.recoverEdit(&res)

	return a.writeEdit(document.Op{Kind: document.OpUndo})
}

// RedoEdit は取り消した書き換えをやり直す（IMP-310, FR-144）。
func (a *App) RedoEdit() (res EditResultDTO) {
	defer a.recoverEdit(&res)

	return a.writeEdit(document.Op{Kind: document.OpRedo})
}

// GetCellSource はセルの編集欄に入れるソースを返す（IMP-310, IMP-195, FR-142）。
//
// 書き込みの 1〜3 と同じ手順を踏む。**ファイルと把握している内容が食い違っていれば、書き込みの
// 4 と同じく edit-conflict として読み直す**——編集欄を開く前に食い違いに気づかせる。
//
// **読めない・古い指示・編集できないセルは Stale を真で返し、通知しない。** edit-failed の文言は
// 「Failed to save: <path>」であり、保存していない操作には合わない。編集欄が開かないだけで済み、
// ファイルの削除や権限の変化は監視と次の書き込みが伝える。
func (a *App) GetCellSource(ref string) (res CellSourceDTO) {
	defer recoverCellSource(&res)

	text, errDTO, stale := a.editSource(document.Op{Kind: document.OpCell, Ref: ref},
		func(_ *document.Document, raw []byte) (string, error) {
			return a.edit.CellSource(a.renderer, raw, ref)
		})

	return CellSourceDTO{Text: text, Stale: stale, Error: errDTO}
}

// GetCodeSource はコードブロック・図の編集欄に入れるソースを返す（IMP-310, IMP-195, FR-145）。
//
// GetCellSource と同じ手順を踏む（食い違えば edit-conflict として読み直す。読めない・古い指示は
// Stale）。**前置きが行ごとに違うブロック（document.ErrLocked）は code-locked を返す**——編集欄を
// 開かず、警告を出す（FR-145）。種類は表示中の文書のもの（Markdown の中のブロックか図のファイルか）。
func (a *App) GetCodeSource(ref string) (res CodeSourceDTO) {
	defer recoverCodeSource(&res)

	text, errDTO, stale := a.editSource(document.Op{Kind: document.OpCode, Ref: ref},
		func(current *document.Document, raw []byte) (string, error) {
			return a.edit.CodeSource(a.renderer, raw, current.Kind, ref)
		})

	return CodeSourceDTO{Text: text, Stale: stale, Error: errDTO}
}

// editSource は編集欄に入れるソースを取り出す（GetCellSource / GetCodeSource。IMP-195）。
// **呼び出し元は ioMu を持たないこと**（ここで取る）。
//
// 書き込みの 1〜3 と同じ手順を踏み、get でソースを取り出す。戻り値は (ソース, 知らせる ErrorDTO, Stale)。
//
//	1, 2. 指示を作った描画がいまの描画でない（Check）              → Stale
//	3.    実体の解決・読み込みの失敗                                → Stale（edit-failed の文言は合わない）
//	4.    把握している内容と一致しない（ErrChanged）                → edit-conflict（読み直す。resolveConflict）
//	      前置きが行ごとに違うコードブロック（ErrLocked）           → code-locked
//	      それ以外の失敗（古い指示・編集できないもの）              → Stale
func (a *App) editSource(op document.Op, get func(*document.Document, []byte) (string, error)) (string, *ErrorDTO, bool) {
	a.ioMu.Lock()
	defer a.ioMu.Unlock()

	// 1, 2. 指示を作った描画がいまの描画か（IMP-109 の Check）。
	current, showing, shown := a.shownDocument()
	if a.edit.Check(current, showing, shown, op) != nil {
		return "", nil, true
	}

	// 3. 実体を読む。
	_, raw, err := readForEdit(current.Path)
	if err != nil && !errors.Is(err, document.ErrChanged) {
		return "", nil, true
	}

	// 4. 把握している内容と一致するかを確かめてから、ソースを取り出す。
	text := ""
	if err == nil {
		text, err = get(current, raw)
	}
	switch {
	case errors.Is(err, document.ErrChanged):
		return "", a.resolveConflict(current), false
	case errors.Is(err, document.ErrLocked):
		return "", newEditErrorDTO(current.Path, err), false
	case err != nil:
		return "", nil, true
	}

	return text, nil, false
}

// writeEdit は write の結果を EditResultDTO へ写す（IMP-316）。**呼び出し元は ioMu を持たないこと。**
//
// Comments が null でないのは、取り消し・やり直しがコメントだけの操作で、本文の行番号が動かなかったときだけである
// （document:changed は届かない。FR-161, IMP-195）。
func (a *App) writeEdit(op document.Op) EditResultDTO {
	w := a.write(op)

	return EditResultDTO{Changed: w.changed, Stale: w.stale, Error: w.err, Notice: w.notice, Comments: w.list}
}
