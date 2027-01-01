package main

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// 本ファイルは、終了要求の前に MarkView の窓が見えるのを待つ（E2E-104 の実行方法。Windows。4.113.0）。
//
// **Wails v2.15.0 は、WebView2 の準備が終わるまで閉じる要求（WM_CLOSE）を捨てる。** Run は WebView2 の
// 準備を待つ自前のメッセージループ（go-webview2 v1.0.22 の Chromium.Embed）を抜けてから OnClose を登録し、
// その前に届いた WM_CLOSE は winc の Form が 0 を返して何もしない。窓を見せるのは最初のページの読み込みが
// 終わったとき（navigationCompleted。メインループの中＝OnClose を登録した後）であるため、**窓が見えて
// いれば終了要求は届く。**
//
// ランナーで最初の起動は、WebView2 の準備に 5 秒を超えることがある（windows-2025-vs2026 20261123.321.1、
// WebView2 157.0.4341.60）。5 秒後の終了要求が失われ、MarkView はその後ふつうに文書を表示して動き続けた
// （v1.2.0-rc.3 のリリース CI で E2E-104 のケース 2 が NG。rc.2 のコードでも同じ。2026-12-03 に一時的な
// workflow で確かめた）。

// windowPollInterval は窓の状態を見る間隔。
const windowPollInterval = 100 * time.Millisecond

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	procEnumWindows        = user32.NewProc("EnumWindows")
	procGetWindowThreadPID = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")

	// **コールバックは 1 つだけ作って使い回す。** syscall.NewCallback で作ったものは解放されず、
	// 作れる数にも上限がある。見る対象の pid は lparam で渡し、結果は enumMu の内側で受け取る。
	enumMu      sync.Mutex
	enumVisible bool
	enumWindows = syscall.NewCallback(func(hwnd, pid uintptr) uintptr {
		var owner uint32

		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&owner)))

		if uintptr(owner) != pid {
			return 1
		}

		if visible, _, _ := procIsWindowVisible.Call(hwnd); visible != 0 {
			enumVisible = true

			return 0 // 見つかったら列挙を止める
		}

		return 1
	})
)

// hasVisibleWindow は、pid のトップレベルの窓のうち見えているものがあるかを返す。
func hasVisibleWindow(pid int) bool {
	enumMu.Lock()
	defer enumMu.Unlock()

	enumVisible = false

	procEnumWindows.Call(enumWindows, uintptr(pid))

	return enumVisible
}

// waitWindowShown は、窓が見えるか、deadline を過ぎるか、プロセスが終わるまで待つ。
//
// **プロセスが終わったときは done を受け取っている**（exited が真）。呼び出し側は cmd.ProcessState を読む。
// 固定時間の sleep で描画の完了を待つのではなく（E2E-020）、「窓が見えているか」という一点を見る。
func waitWindowShown(pid int, started, deadline time.Time, done <-chan error) windowShown {
	ticker := time.NewTicker(windowPollInterval)
	defer ticker.Stop()

	for {
		if hasVisibleWindow(pid) {
			return windowShown{checked: true, shown: true, after: time.Since(started)}
		}

		if !time.Now().Before(deadline) {
			return windowShown{checked: true}
		}

		select {
		case <-done:
			return windowShown{checked: true, exited: true}
		case <-ticker.C:
		}
	}
}
