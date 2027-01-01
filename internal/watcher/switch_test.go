package watcher

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

// writeNoise は、dir で 4 本のゴルーチンにファイルを書き続けさせ、止める関数を返す（UT-405 ケース 5〜8）。
//
// 監視の対象ではないファイルだけを書く。書き込みに失敗しても続ける（筋書きに要るのは、監視中の
// ディレクトリでイベントが続くことだけである）。止める関数は 2 回以上呼んでよい。
func writeNoise(dir string) (stop func()) {
	done := make(chan struct{})
	var writers sync.WaitGroup
	for g := 0; g < 4; g++ {
		writers.Add(1)
		go func(g int) {
			defer writers.Done()
			for i := 0; ; i++ {
				select {
				case <-done:
					return
				default:
				}
				name := filepath.Join(dir, fmt.Sprintf("noise-%d-%d.txt", g, i%50))
				_ = os.WriteFile(name, []byte{byte(i)}, 0o644)
			}
		}(g)
	}

	var once sync.Once
	return func() {
		once.Do(func() { close(done) })
		writers.Wait()
	}
}

// TestWatch_SwitchClosesOnce は、監視中のディレクトリでイベントが続いている間に監視を切り替えても、
// fsnotify がディレクトリのハンドルを 2 回閉じないことを検証する（UT-405 ケース 6。根拠: FR-111 /
// IMP-140。BUG-134）。
//
// **壊れる筋書きは fsnotify v1.10.1 の Windows 実装の Remove にある。** Remove がハンドルを閉じた後に、
// それより前に済んでいた読み取りの知らせが届くと、閉じたハンドルをもう一度閉じる。番号が別のものに
// 使い回されていれば、それを閉じてしまい、Go のランタイムごと落ちる。使い回されていなければ
// 「無効なハンドル」のエラーが返る——**落ちるのはまれなので、エラーの方を数える。**
//
// 知らせがあふれたこと（ErrEventOverflow）は、書き込みが多いだけで起こりうるため数えない。
func TestWatch_SwitchClosesOnce(t *testing.T) {
	const rounds = 30

	busy := t.TempDir()
	target := filepath.Join(busy, "a.md")
	other := filepath.Join(t.TempDir(), "b.md")
	write(t, target, "x")
	write(t, other, "x")

	w := newWatcher(t)
	var mu sync.Mutex
	var got []error
	w.onError = func(err error) {
		if errors.Is(err, fsnotify.ErrEventOverflow) {
			return
		}
		mu.Lock()
		got = append(got, err)
		mu.Unlock()
	}

	stopWriters := writeNoise(busy)
	defer stopWriters()

	for round := 1; round <= rounds; round++ {
		returnsInTime(t, "書き込みの続くディレクトリへの Watch", func() error { return w.Watch(target) })
		returnsInTime(t, "別のディレクトリへの Watch", func() error { return w.Watch(other) })
		returnsInTime(t, "書き込みの続くディレクトリへの Watch", func() error { return w.Watch(target) })
		returnsInTime(t, "Unwatch", func() error { w.Unwatch(); return nil })
	}

	mu.Lock()
	defer mu.Unlock()
	if len(got) > 0 {
		t.Errorf("%d 巡の切り替えで、fsnotify がエラーを %d 件返した（ハンドルを 2 回閉じている。IMP-140。BUG-134）。1 件目: %v", rounds, len(got), got[0])
	}
}

// TestWatch_GivesUpWaitingForClose は、外した監視が閉じ終わらなくても Watch と Unwatch が戻り、次の監視が
// 効くことを検証する（UT-405 ケース 7。根拠: FR-111 / IMP-140, IMP-024。BUG-134）。
//
// fsnotify v1.10.1 の Windows 実装の Close は、閉じる合図をエラーの送信に取られると戻らない。いつ起きるか
// を決められないため、閉じる呼び出しを、テストが終わるまで戻らないものに差し替える。
func TestWatch_GivesUpWaitingForClose(t *testing.T) {
	first := filepath.Join(t.TempDir(), "a.md")
	second := filepath.Join(t.TempDir(), "b.md")
	write(t, first, "x")
	write(t, second, "x")

	w := newWatcher(t)
	release := make(chan struct{})
	w.closeFSW = func(fsw *fsnotify.Watcher) error {
		<-release
		return fsw.Close()
	}
	t.Cleanup(func() { close(release) })

	returnsInTime(t, "最初の Watch", func() error { return w.Watch(first) })
	returnsInTime(t, "別のディレクトリへの Watch", func() error { return w.Watch(second) })
	returnsInTime(t, "Unwatch", func() error { w.Unwatch(); return nil })
	returnsInTime(t, "Unwatch の後の Watch", func() error { return w.Watch(second) })

	// 閉じ終わっていない前の監視のイベントは届かず、いまの監視のイベントは届く。
	write(t, first, "y")
	expectQuiet(t, w)
	write(t, second, "y")
	if ev := waitEvent(t, w); ev.Kind != Modified || ev.Path != second {
		t.Errorf("イベント = %+v, want Modified の %s", ev, second)
	}
}

// TestWatch_ReleasesOldWatches は、切り替えと解除を繰り返しても、外した監視が残らないことを検証する
// （UT-405 ケース 8。根拠: NFR-020, AR-070 / IMP-140。BUG-134）。
//
// 監視 1 つにつきゴルーチンが 2 本以上ある（読む側と、fsnotify の中）。閉じ忘れると 1 回の切り替えごとに
// 積み上がる。
func TestWatch_ReleasesOldWatches(t *testing.T) {
	const rounds = 30

	first := filepath.Join(t.TempDir(), "a.md")
	second := filepath.Join(t.TempDir(), "b.md")
	write(t, first, "x")
	write(t, second, "x")

	w := newWatcher(t)
	if err := w.Watch(first); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}
	before := runtime.NumGoroutine()

	for range rounds {
		returnsInTime(t, "別のディレクトリへの Watch", func() error { return w.Watch(second) })
		returnsInTime(t, "Unwatch", func() error { w.Unwatch(); return nil })
		returnsInTime(t, "Unwatch の後の Watch", func() error { return w.Watch(first) })
	}

	waitGoroutines(t, before)
}

// TestClose_ReleasesWatch は、監視中に Close したとき、監視のゴルーチンが残らないことを検証する
// （UT-406 ケース 4。根拠: NFR-020, AR-070 / IMP-140, IMP-024）。
func TestClose_ReleasesWatch(t *testing.T) {
	target := filepath.Join(t.TempDir(), "a.md")
	write(t, target, "x")

	before := runtime.NumGoroutine()
	for range 20 {
		w, err := New(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Watch(target); err != nil {
			t.Fatalf("Watch がエラーを返した: %v", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("Close がエラーを返した: %v", err)
		}
		expectClosed(t, w)
	}

	waitGoroutines(t, before)
}

// waitGoroutines は、ゴルーチンの数が before の近くまで戻るのを待つ。
//
// ほかのテストの終わりかけのゴルーチンが before に入りうるため、幅を持たせる。閉じ忘れは 1 回ごとに 2 本
// 以上残り、どちらのケースも 20 回以上外すので、この幅があっても見分けられる。
func waitGoroutines(t *testing.T, before int) {
	t.Helper()
	const margin = 10

	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	deadline := time.After(waitLimit)
	for {
		select {
		case <-tick.C:
			if runtime.NumGoroutine() <= before+margin {
				return
			}
		case <-deadline:
			t.Fatalf("ゴルーチンが %d 本ある（初めは %d 本）。外した監視を閉じていない（NFR-020。BUG-134）", runtime.NumGoroutine(), before)
		}
	}
}
