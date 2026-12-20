package desktop

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"

	"github.com/kznagamori/go_MarkView/internal/document"
)

// 本ファイルは、表示中のファイルへの書き込みの手順（IMP-195 の表の 1〜8, IMP-199）を持つ。編集モード（editmode.go）と
// コメント（comment.go）のバインドメソッドが共に使う（400 行の目安。IMP-011）。
//
// **錠を取ること、ファイルを読み書きする関数を呼ぶこと、イベントを送ることだけを行う。** 書いてよいかの判断は
// document.EditSession（IMP-109）、書き換えの組み立てと確かめは document が持つ（IMP-012）。

// writeResult は書き込みの処理（write）の結果。戻り値の型（EditResultDTO / CommentResultDTO）へは、呼び出し元が写す。
//
// どれも空なのは、「内容が変わらなかった」または「取り消すものが無かった」ことを表す（FR-142, FR-144）。
type writeResult struct {
	changed bool      // ファイルを書き換えた
	stale   bool      // 指示を作った描画か一覧が古かった（FR-143）。通知しない
	err     *ErrorDTO // 書き込まなかった理由
	notice  string    // 成功したが知らせること（format-widened。FR-146）
	count   int       // まとめ直しで移した数・すべて削除で消した数（FR-162）

	// list は、本文を描き直さなかったとき（コメントだけの操作で、行番号が動かない。FR-161）の新しい一覧。描き直すときは
	// nil（一覧は document:changed で届く。IMP-199 の 8）
	list *CommentListDTO
}

// write は書き込みの処理（IMP-195 の表の 1〜8）を行う。**呼び出し元は ioMu を持たないこと。**
//
// **順序を変えない。** 番号は IMP-109 の判断の番号と揃えている。編集モードの書き込みとコメントの書き込み（IMP-199）は
// 同じ手順で、**違うのは判断（Check / Plan。EditSession が持つ）と、8 で描き直すかどうかだけ**である。
func (a *App) write(op document.Op) writeResult {
	a.ioMu.Lock()
	defer a.ioMu.Unlock()

	// 1, 2. **省かない。** フロントエンドは見た目を先に変えてから呼ぶ（IMP-261）ため、呼び出しは
	// 描画より遅れて届きうる。その間にドロップなどで文書が切り替わっていると、current は既に
	// 別の文書を指している——鍵の照合がそれを止める（FR-143）。Stale は通知しない。
	current, showing, shown := a.shownDocument()
	if a.edit.Check(current, showing, shown, op) != nil {
		return writeResult{stale: true}
	}

	// 3. 実体のパスを求めて読む。解決・読み込みの失敗は edit-failed。大きすぎるなら ErrChanged。
	real, raw, err := readForEdit(current.Path)
	if err != nil && !errors.Is(err, document.ErrChanged) {
		return writeResult{err: newEditErrorDTO(current.Path, err)}
	}

	// 4, 5. 把握している内容と一致するかを確かめ、書き換えを作る（IMP-109 の Plan）。
	// 構文解析は mu の外で行う（ioMu の内側ではある）。
	// 種類は表示中の文書のもの（コードブロックと図の書き換えが Markdown と図のファイルで分かれる）。
	var entry document.Entry
	changed, widened := false, false
	if err == nil {
		entry, changed, widened, err = a.edit.Plan(a.renderer, raw, current.Kind, op)
	}
	switch {
	case errors.Is(err, document.ErrChanged):
		return writeResult{err: a.resolveConflict(current)}
	case errors.Is(err, document.ErrStale):
		return writeResult{stale: true}
	case err != nil:
		// 確かめで拒んだ（ErrRejected / ErrLocked / ErrCannotFormat / ErrNoCommentPlace）・不正なバイト列や
		// 位置の食い違い（ErrNotEditable）。**黙って戻すと確定した入力が通知も無く消える**
		// （FR-142, FR-110）。種別は newEditErrorDTO が分ける（IMP-315）。
		return writeResult{err: newEditErrorDTO(current.Path, err)}
	case !changed:
		// 内容が変わらない・取り消すものが無い。何も書かない（FR-142, FR-144）。
		return writeResult{}
	}

	// 6. 新しい内容を作り、**3 で解決した実体のパスへ**書く。Replace の中で改めて解決すると、
	// その間にリンク先が変わった場合に、読んだファイルと書くファイルが食い違う。
	after, err := entry.Change.Apply(raw)
	if errors.Is(err, document.ErrChanged) {
		return writeResult{err: a.resolveConflict(current)}
	}
	if err == nil {
		err = document.Replace(real, after)
	}
	if err != nil {
		// **Commit を呼ばない**（履歴を動かさない。IMP-108）。
		return writeResult{err: newEditErrorDTO(current.Path, err)}
	}

	// 7. 履歴を確定する。手書きの取り消し線を全体で外したら、成功のうえで知らせる（FR-146。警告）。
	a.edit.Commit(op, entry, after)
	res := writeResult{changed: true, count: entry.Count}
	if widened {
		res.notice = errKindFormatWidened
	}

	// 8（描き直さないとき）. コメントだけの操作（その取り消しとやり直しも）で本文の行番号が動かなければ、current の
	// 要約と一覧だけを合わせ、document:changed を送らない（FR-161, IMP-199 の 8）。
	if entry.Comment && !entry.Reflow {
		if res.list = a.adoptComments(current, after); res.list != nil {
			return res
		}
	}

	// 8. **監視のイベントを待たずに読み直して送る**（FR-014, AR-061）。内容が書き込んだものと
	// 一致すれば鍵を引き継ぐ（IMP-102）——引き継がないと、画面の目印が古くなって続けてクリック
	// した指示が Stale で黙って戻る（FR-143）。同意は開く処理が引き継ぐ（FR-016）。
	// 150 ms 後に届く監視のイベントは、内容が同じなので送らない（IMP-192）。
	a.reloadAfterEdit(current, openRequest{
		path:         current.Path,
		src:          openFromReload,
		trigger:      triggerEdit,
		refKey:       current.RefKey,
		expectDigest: sha256.Sum256(after),
	})

	return res
}

// resolveConflict は、書き込む前にファイルが変更されていたときの処理（IMP-195 の 4）を行い、
// edit-conflict の ErrorDTO を返す。**呼び出し元は ioMu を持っていること。**
//
// 書き込まず、**取り消し履歴を捨ててから**読み直して document:changed を送る。履歴は読み直しに
// 成功すれば edit.Loaded が作り直す（FR-143, FR-144）。**把握している内容は捨てない**
// （Discard）——読み直しに失敗して描画が古いまま残ったとき、次の書き込みが要約の確かめを
// 通ってしまう。
func (a *App) resolveConflict(current *document.Document) *ErrorDTO {
	a.edit.Discard()
	a.reloadAfterEdit(current, openRequest{path: current.Path, src: openFromReload, trigger: triggerReload})

	return newEditErrorDTO(current.Path, document.ErrChanged)
}

// reloadAfterEdit は書き込みの前後の読み直し（IMP-195 の 4 と 8）を行い、結果をイベントで送る。
// **呼び出し元は ioMu を持っていること**（openLocked を呼ぶ）。
//
// **読み直しに失敗したら error イベントで ErrorDTO を送る**（IMP-320）。状態画面になる失敗
// （しきい値をまたいだ・50 MB を超えた・変換に失敗した）では、openLocked が edit.Left() と
// target の書き換えと監視の解除を済ませており（IMP-192）、**送らないと Go 側だけが状態画面へ
// 移り、画面は編集モードのまま残る**（以後の指示はすべて Stale で黙って戻る）。
func (a *App) reloadAfterEdit(current *document.Document, req openRequest) {
	dto, err := a.openLocked(req)
	switch {
	case err != nil:
		a.emit(eventError, newErrorDTO(current.Path, err))
	case dto != nil:
		a.emit(eventDocumentChanged, dto)
	}
}

// adoptComments は、本文を描き直さない書き込みの後の内容 after に、表示中の文書の要約・大きさ・行数・一覧だけを合わせ、
// 画面へ渡す一覧を返す（IMP-199 の 8）。**呼び出し元は ioMu を持っていること**（current を替えるのは、開く処理とここだけ。
// どちらも ioMu の内側なので、その間に別の文書へ切り替わらない）。
//
// **current は写しに置き換える**——その場で書き換えると、mu の外で current を読んでいる処理と競合する。**要約を新しくする
// ので、150 ms 後に届く監視のイベントは「同じ内容」として送られない**（IMP-192）。解き直せないとき（確かめを通った後なので
// 起きない）は nil を返し、呼び出し元が描き直す。
func (a *App) adoptComments(current *document.Document, after []byte) *CommentListDTO {
	next, err := current.AfterComments(a.renderer, after)
	if err != nil {
		return nil
	}

	a.mu.Lock()
	a.current = next
	a.mu.Unlock()

	return &CommentListDTO{Comments: commentDTOs(next.Comments), Rev: a.edit.CommentRev(), LineCount: next.LineCount}
}

// shownDocument は、表示中の文書と、画面がそれを表示しているか（showing）と、コメントペインを出す設定か（comments。
// FR-161）を控える（IMP-195 の 1）。
func (a *App) shownDocument() (doc *document.Document, showing, comments bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.current, a.showing, a.cfg.CommentsVisible
}

// readForEdit は書き込みの前に表示中ファイルの実体を読む（IMP-195 の 3）。
//
// **大きさが document.MaxSize を超えていれば、読まずに ErrChanged を返す。** 把握している内容は
// MaxSize 以下で読み込んだものであり、一致しえない。解決・大きさの取得・読み込みの失敗は、
// そのままのエラーを返す（呼び出し元が edit-failed、または GetCellSource なら Stale にする）。
func readForEdit(path string) (real string, raw []byte, err error) {
	real, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", nil, err
	}

	info, err := os.Stat(real)
	if err != nil {
		return "", nil, err
	}
	if info.Size() > document.MaxSize {
		return real, nil, document.ErrChanged
	}

	raw, err = os.ReadFile(real)
	if err != nil {
		return "", nil, err
	}

	return real, raw, nil
}
