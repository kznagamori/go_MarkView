package watcher

import (
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/kznagamori/go_MarkView/internal/applog"

	"github.com/fsnotify/fsnotify"
)

// 本ファイルは、fsnotify の監視を作り、読み、外す（IMP-140 の「監視の作り直し」。BUG-134）。
//
// **fsnotify の監視 1 つにつき、Add は 1 回だけ、外すときは監視ごと閉じる。** Remove は使わない。

// closeWait は、外した監視が閉じ終わるのを待つ時間の上限（release を見る）。
//
// 普段は 20 ミリ秒もかからない。戻らないときに、文書を開く操作が 1 度だけこの分遅れる。
const closeWait = 500 * time.Millisecond

// dirWatch は fsnotify の監視 1 つと、それが見張るディレクトリ。
type dirWatch struct {
	fsw    *fsnotify.Watcher
	dir    string      // 見張るディレクトリ（実体の親）。空ならまだ Add していない
	id     os.FileInfo // Add する前に控えた dir。取れなければ nil
	failed atomic.Bool // fsnotify がエラーを返した。receive が立てる
}

// used は、ディレクトリを見張り始めた後かを返す。監視が無ければ（nil）偽である。
func (d *dirWatch) used() bool { return d != nil && d.dir != "" }

// watches は、dir の監視が続いているかを返す（IMP-140 の「監視の付け直し」。BUG-135）。
//
// ディレクトリが消えたり置き換わったりすると、同じ名前でも監視は終わっている（FR-014, AR-070）。
// 次のどれかなら、終わったとみなす。
//
//   - fsnotify がエラーを返した。Windows では、共有フォルダが切れたときなどに、読み取りを頼み直さないまま
//     監視の一覧に残る
//   - fsnotify の監視の一覧が空である。ディレクトリが消えると、fsnotify が自分で一覧から外す
//   - dir が、見張り始めたものとは別のディレクトリである。Windows では、名前を変えたディレクトリの監視が
//     そのまま続く。**これだけでは足りない**——Linux は、消したディレクトリの番号を使い回す
//
// 続いている監視は作り直さない。文書を描き直すたびに呼ばれるので、作り直すと、外してから付けるまでの
// 間の変更を取りこぼす。
func (d *dirWatch) watches(dir string) bool {
	if !d.used() || !samePath(d.dir, dir) || d.failed.Load() || len(d.fsw.WatchList()) == 0 {
		return false
	}
	return d.id == nil || os.SameFile(d.id, identify(dir))
}

// identify は、ディレクトリが置き換わったかを後で比べるための情報を返す。取れなければ nil。
//
// **自分自身と比べて、その場で番号を読ませる。** Windows の os.Stat は番号を読まず、os.SameFile が初めて
// 呼ばれたときに、そのときのパスから読む。後で比べると、どちらも置き換わった後のものになる。
func identify(dir string) os.FileInfo {
	info, err := os.Stat(dir)
	if err != nil || !os.SameFile(info, info) {
		return nil
	}
	return info
}

// add は、新しい監視で dir を見張る。opMu を持って呼ぶ。
func (w *Watcher) add(dir string) error {
	if w.ended {
		return errors.New("the file watcher is closed")
	}
	if w.cur == nil {
		cur, err := w.open()
		if err != nil {
			return err
		}
		w.cur = cur
	}

	// 控えてから付ける。間に置き換わったら、次の Watch が付け直す（逆の順では気づけない）。
	id := identify(dir)
	if err := w.cur.fsw.Add(dir); err != nil {
		w.release()
		return fmt.Errorf("cannot watch the directory: %w", err)
	}
	w.cur.dir, w.cur.id = dir, id
	return nil
}

// open は fsnotify の監視を 1 つ作り、読み始める。
func (w *Watcher) open() (*dirWatch, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("cannot start the file watcher: %w", err)
	}
	d := &dirWatch{fsw: fsw}
	go w.receive(d)
	return d, nil
}

// release はいまの監視を外す。opMu を持って呼ぶ。
//
// **fsnotify の Remove を使わず、監視ごと閉じる**（IMP-140。BUG-134）。fsnotify v1.10.1 の Windows 実装の
// Remove は、ハンドルを閉じた後に、それより前に済んでいた読み取りの知らせが届くと、同じハンドルをもう一度
// 閉じる。番号が別のものに使い回されていれば、それを閉じてしまい、Go のランタイムごと落ちる
// （https://github.com/fsnotify/fsnotify/issues/768）。監視ごと閉じれば、残った知らせは読まれない。
//
// **閉じ終わるのを closeWait まで待ち、過ぎたら待たずに進む。**
//
//   - 待たないと、Linux では閉じきる前に次を作ることが重なり、inotify の数の上限（利用者ごとに 128）に
//     達して、監視を作れなくなる（L1 で UT-405 ケース 5 が落ちて分かった）
//   - 上限が無いと、文書を開く操作が止まりうる（ioMu を持ったまま Watch を呼ぶ。IMP-192）。fsnotify v1.10.1
//     の Windows 実装の Close は、閉じる合図をエラーの送信に取られると戻らない（同じ報告の後半）。戻らなければ
//     ゴルーチンとハンドルが 1 組残るが、receive が読み続けるので、ほかの動きには影響しない
func (w *Watcher) release() {
	old := w.cur
	w.cur = nil
	if old == nil {
		return
	}

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		_ = w.closeFSW(old.fsw)
	}()
	select {
	case <-closed:
	case <-time.After(closeWait):
	}
}

// end は監視を外し、以後の Watch を断る。
func (w *Watcher) end() {
	w.opMu.Lock()
	defer w.opMu.Unlock()

	w.ended = true
	w.release()
}

// receive は fsnotify の監視 1 つを、閉じ終わるまで読み続ける（IMP-140, IMP-141）。
//
// **読むのをやめない。** 読まないと、fsnotify の読み取りのゴルーチンが送信で止まり、頼んだ Add が戻らない
// （BUG-077）。外した監視も、閉じ終わるまで読む——溜めると、Close が戻らないことが増える（release を見る）。
func (w *Watcher) receive(d *dirWatch) {
	events, errs := d.fsw.Events, d.fsw.Errors
	for events != nil || errs != nil {
		select {
		case ev, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			// 親ディレクトリを監視しているため、対象以外のイベントも届く。
			// ツリーの更新契機には使わず、ここで捨てる（IMP-141, FR-035）。
			// 外した監視に残っていたイベントも、新しい対象と名前が合わずに捨てられる。
			if !w.matches(ev.Name) {
				continue
			}
			select {
			case w.changed <- struct{}{}:
			default:
			}

		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			// 監視のエラーで終了はしない。1 つのファイルを見失うだけで、
			// 利用者は再読み込みできる（FR-111）。**そのときに付け直せるよう、控えておく**（watches）。
			// 知らせがあふれただけなら、監視は続いている。
			if !errors.Is(err, fsnotify.ErrEventOverflow) {
				d.failed.Store(true)
			}
			w.onError(err)
		}
	}
}

// logError は fsnotify のエラーを記録する。
//
// 既定では何も出ない。MARKVIEW_DEBUG=1 のときだけ記録する（IMP-023, NFR-041）。判定は applog が持つ。
func logError(err error) {
	applog.New().Error("watcher error", "err", err)
}
