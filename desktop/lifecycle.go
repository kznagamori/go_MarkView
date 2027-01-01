package desktop

import (
	"context"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/kznagamori/go_MarkView/internal/config"
	"github.com/kznagamori/go_MarkView/internal/session"
)

// 本ファイルは Wails のライフサイクルの関数（IMP-193, IMP-194）と、設定の保存（UI-114）を持つ。
// app.go が 400 行の目安（IMP-011）を超えるため分けた。**ライフサイクルの関数は公開メソッドに
// しない**（desktop.go の Lifecycle）。

// saveDebounce は設定保存を待つ時間（UI-114）。
const saveDebounce = time.Second

// onStartup は Wails がウィンドウ生成後に呼ぶ。
func (a *App) onStartup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	width, height := a.cfg.WindowWidth, a.cfg.WindowHeight
	a.mu.Unlock()

	// 起動したウィンドウを画面に収めてから中央へ置く（UI-011, IMP-193。4.105.0。BUG-035）。
	// wails.Run に渡した大きさ（初回の既定か保存した大きさ）は、画面より大きいことがある。
	// v1.0.0〜v1.2.0-rc.2 は収めていなかった。
	a.fitWindowToScreen(ctx, width, height)

	// ウィンドウはプライマリモニタの作業領域の中央に置く。位置は保存も
	// 復元もしない（UI-011, UI-111）。モニタ構成が変わっても画面外に
	// 出ないようにするための規定である。
	runtime.WindowCenter(ctx)

	// もう 1 つのウィンドウとして開いたときだけ、中央から右下へずらす（FR-054。Windows だけ。cascade_windows.go）。
	a.cascadeWindow(ctx)

	// ドロップの受け口はバインドメソッドではなくコールバックである
	// （IMP-313）。HTML5 の DataTransfer からは絶対パスを得られない。
	runtime.OnFileDrop(ctx, func(_, _ int, paths []string) { a.onFileDrop(paths) })

	a.startWatcher(ctx)
}

// fitWindowToScreen は、ウィンドウの大きさ（width × height。wails.Run に渡したもの）を画面に収める
// （UI-011, IMP-193 の「起動したウィンドウを画面に収める」。4.105.0。BUG-035）。
//
// **縮めるか・どこまで縮めるかは session.FitWindow が決める**（IMP-012）。ここは画面の大きさを読み、
// 結果が変わったときだけ当てる。**Wails v2.15.0 には作業領域を得る API が無いため、画面の大きさ
// （論理ピクセルの Screen.Size。PhysicalSize ではない）に対して収める。** 基準はプライマリの画面、
// 無ければ現在の画面。一覧が 1 つも返らない・どちらも無いときは何もしない。大きさが 0 以下の画面は
// FitWindow がそのまま返す。
//
// **一覧と一緒にエラーが返っても、一覧があれば使う**（IMP-193 の手順 1。4.108.0）。Wails v2.15.0 の
// Windows の実装は、情報か DPI を得られなかったモニタを 0 の Screen{}（IsPrimary も IsCurrent も偽）
// として一覧に入れたうえでエラーを返す。エラーで諦めると、プライマリの画面が取れていても、ほかの
// モニタが 1 つ取れないだけで縮めない。取れなかったモニタは baseScreen で選ばれない。
//
// **Linux では WindowSetSize が GTK をメインスレッドの外から呼ぶ**（Wails v2.15.0 の SetSize は
// gtk_window_resize を呼び出し側の goroutine から直接呼び、onStartup は別の goroutine）。Wails に外から
// 使えるメインスレッドへの回し方が無いためそのまま呼び、L1 で落ちないことを E2E-312 の手順 9 で見る
// （IMP-193。4.108.0）。
//
// **縮めた大きさは、その場で App.cfg に控える**（IMP-193, IMP-194。4.130.0。BUG-049）。届いた resize を待たない
// ——GNOME は、作業領域の 80 % を超える窓を開いた直後に最大化し、最大化の間は captureWindowState が大きさを
// 読まないため、v1.2.0-rc.5 までは画面より大きい保存値が残り続けた。savedCfg は起動時の値のままなので、
// SaveChanges が「変えた項目」として書く。縮めなければ何も変えない。
//
// 画面の API が落ちても起動は続ける（FR-111）。
func (a *App) fitWindowToScreen(ctx context.Context, width, height int) {
	defer recoverQuiet()

	screens, _ := runtime.ScreenGetAll(ctx)
	screen, ok := baseScreen(screens)
	if !ok {
		return
	}

	w, h := session.FitWindow(width, height, screen.Size.Width, screen.Size.Height)
	if w == width && h == height {
		return
	}

	// Wails の呼び出しは錠の外で行う（IMP-192）。
	runtime.WindowSetSize(ctx, w, h)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.cfg.WindowWidth, a.cfg.WindowHeight = w, h
}

// baseScreen は、ウィンドウを収める基準の画面（プライマリ、無ければ現在の画面）を返す（IMP-193）。どちらも
// 無ければ ok が偽。大きさの良し悪し（0 以下）は判断しない（session.FitWindow が扱う）。
func baseScreen(screens []runtime.Screen) (screen runtime.Screen, ok bool) {
	for _, s := range screens {
		if s.IsPrimary {
			return s, true
		}
	}
	for _, s := range screens {
		if s.IsCurrent {
			return s, true
		}
	}
	return runtime.Screen{}, false
}

// onBeforeClose は Wails がウィンドウを閉じる直前に呼ぶ（IMP-194）。
//
// **ウィンドウの大きさはここで取り込む。** onShutdown の時点でウィンドウは
// 既に破棄されており、WindowGetSize は DPI を 0 として除算し panic する
// （2026-08-31 に実機で確認）。
//
// **取り込んでから closing を立てる**（4.105.0。BUG-032）。以後の captureWindowState は何もしない。
//
// false を返して閉じる操作をそのまま通す。確認を挟まない（FR-110）。
func (a *App) onBeforeClose(_ context.Context) bool {
	a.captureWindowState()

	a.mu.Lock()
	a.closing = true
	a.mu.Unlock()

	return false
}

// onShutdown は Wails が終了時に呼ぶ（IMP-194）。
//
// 順序は IMP-194 の表のとおり: 保存の予約を止める → **書き込みの途中なら上限つきで待つ**（表示中の文書の
// 書き込みの ioMu と、図の PNG の書き込みの pngMu。4.117.0）→ 監視を閉じる → 設定を保存する。
//
// **ここで Wails のランタイムを呼ばない。** ウィンドウは既に破棄されている。
//
// **失敗しても終了を妨げない。** 設定が書けなくても、次回は既定値で起動する
// だけである（UI-113）。
func (a *App) onShutdown(_ context.Context) {
	a.mu.Lock()
	if a.saveTimer != nil {
		a.saveTimer.Stop()
		a.saveTimer = nil
	}
	w := a.watcher
	a.mu.Unlock()

	a.waitForWrites(shutdownWriteWait)

	if w != nil {
		_ = w.Close()
	}

	// 大きさは onBeforeClose で取り込み済みである。
	a.persistConfig()
}

// 終了時に書き込みの途中を待つ上限と、錠を試す間隔（IMP-194）。
const (
	shutdownWriteWait = 2 * time.Second
	shutdownWritePoll = 20 * time.Millisecond
)

// waitForWrites は、ioMu を取れるまで、取れたら続けて pngMu を取れるまで、合わせて最大 limit だけ待つ
// （IMP-194, FR-143, FR-123, NFR-031）。
//
// **待たずに終わると、document.Replace / Create（IMP-107）の途中でプロセスが終わり、一時ファイルが
// 残りうる。** 上限を設けるのは、読み込みと変換（大きな文書では秒単位）で終了を止めないため
// である。Lock で待つと上限を付けられないため、TryLock を短い間隔で試す。
//
// **図の PNG の書き込み（IMP-197）は ioMu を取らない**ため、ioMu だけを待つと、保存ダイアログを閉じた後の
// 書き込みの途中で終わり、保存先に一時ファイルが残りうる。そこで **ioMu を取れたら、同じ limit の残りの
// 間 pngMu を待つ**（4.117.0）。順序は ioMu → pngMu であり、この後の設定の保存で mu を取る（IMP-190）。
// PNG の書き込みは pngMu を持っている間にほかの錠を取らないので、止まらない。**limit のうちに書き終わら
// ない大きな PNG では待たずに終わる**（終了を止めないことを優先する。ioMu と同じ考え方）。
//
// **取れた錠は解かない。** 待った後に新しい書き込みが始まり、その途中で終わるのを防ぐ。
// この後に ioMu / pngMu を取る呼び出し（監視のイベント・バインドメソッド）は、プロセスの終了まで待つ。
// 上限まで取れなかった場合は、そのまま後の処理へ進む。
func (a *App) waitForWrites(limit time.Duration) bool {
	deadline := time.NewTimer(limit)
	defer deadline.Stop()

	return tryLockUntil(&a.ioMu, deadline.C) && tryLockUntil(&a.pngMu, deadline.C)
}

// tryLockUntil は、m を取れるか deadline が来るまで、TryLock を短い間隔で試す（IMP-194）。
// 取れたら真を返す（錠は持ったまま）。
func tryLockUntil(m *sync.Mutex, deadline <-chan time.Time) bool {
	if m.TryLock() {
		return true
	}

	poll := time.NewTicker(shutdownWritePoll)
	defer poll.Stop()

	for {
		select {
		case <-deadline:
			return false
		case <-poll.C:
			if m.TryLock() {
				return true
			}
		}
	}
}

// saveConfig はウィンドウの状態を取り込んでから設定を保存する（IMP-194）。
//
// **ウィンドウが生きている間にだけ呼ぶ。** 保存の予約（UI-114）から使う。
func (a *App) saveConfig() {
	a.captureWindowState()
	a.persistConfig()
}

// persistConfig は現在の設定をディスクへ書く（UI-112, UI-115, IMP-152, IMP-194）。
//
// **このインスタンスが前回の保存（起動時の読み込み）から変えた項目だけを書く**（config.SaveChanges。
// 4.97.0）。保存の直前にファイルを読み直し、変えていない項目は他のインスタンスが書いた値を残す。
// 読み直した値は cfg へ反映しない（実行中に他のインスタンスへ追従しない。UI-115）。v1.2.0-rc.1 までは
// cfg をまるごと書いており、Light を選ぶ前から開いていたウィンドウを選んだ後に閉じると、テーマが
// 戻った（BUG-031）。
//
// 履歴・表示中パス・ツリールートは保存しない（NFR-042）。構造体にフィールドが
// 存在しないため、ここで気をつける必要はない（IMP-150）。
func (a *App) persistConfig() {
	a.mu.Lock()
	cur, base := a.cfg, a.savedCfg
	a.mu.Unlock()

	// 失敗しても動作は続ける（UI-113）。base を残し、次の保存で書き直す。
	if config.SaveChanges(base, cur) != nil {
		return
	}

	a.mu.Lock()
	a.savedCfg = cur
	a.mu.Unlock()
}

// captureWindowState はウィンドウの大きさを設定へ取り込む（IMP-194, UI-110）。
//
// これはフロントエンドから通知されない（ConfigDTO に含まれない。IMP-303）ため、Wails のランタイム
// から読み出す。呼ぶのは OnBeforeClose と、保存の予約と、**ウィンドウの大きさが変わったとき**
// （NoteWindowSize。4.104.0）である。保存の直前だけでは、大きさを変えてから最大化して閉じると、
// 変えた大きさを一度も読まないまま終わる（v1.2.0-rc.2 まで。BUG-032）。
//
// **最大化中と最小化中のサイズは取り込まない。** 最大化中は画面いっぱいの値が返るため、保存すると
// 次回のウィンドウが画面いっぱいの大きさで開く。最小化中は最小化した窓の大きさが返り、利用者が
// 選んだ大きさではない（4.105.0）。幅と高さはその前の値を保つ。
//
// 最大化・最小化しているかどうかも読むが、これは**保存しないと決めるための判定**であって、保存する
// 値ではない。最大化状態そのものを保存しないため、次回は常に通常状態で開く（UI-111, UI-115）。
//
// **終了の処理を始めた後（closing）は読まない**（4.105.0）。**Wails の呼び出しは錠の外で行い**
// （IMP-192）、状態の変更は mu の内側で行う（IMP-190。NoteWindowSize は UpdateConfig と同時に
// 走りうる）。ioMu は取らない。
//
// ウィンドウ位置と最大化状態は保存しない。構造体にフィールドが存在しない
// （IMP-150, UI-111）。
func (a *App) captureWindowState() {
	// ウィンドウの状態を読む API は、ウィンドウの生存に依存する。取りこぼしても
	// 保存そのものは続ける（FR-111, IMP-022）。
	defer recoverQuiet()

	a.mu.Lock()
	ctx, closing := a.ctx, a.closing
	a.mu.Unlock()

	if ctx == nil || closing {
		return
	}

	if runtime.WindowIsMaximised(ctx) || runtime.WindowIsMinimised(ctx) {
		return
	}

	width, height := runtime.WindowGetSize(ctx)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.cfg.WindowWidth, a.cfg.WindowHeight = width, height
}

// scheduleSave は設定の保存を予約する（UI-114）。
//
// **呼び出し側は mu を保持していること。**
//
// 変更から 1 秒間さらに変更がなければ書く。ペイン幅のドラッグ中は変更が
// 続くため、実際に書かれるのはドラッグを終えたあとになる。
func (a *App) scheduleSave() {
	if a.saveTimer != nil {
		a.saveTimer.Stop()
	}

	a.saveTimer = time.AfterFunc(saveDebounce, a.saveConfig)
}
