package watcher

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// waitBuffered は、取り出さないまま通知のチャネルに 1 件たまるのを待つ（IMP-140）。
//
// len でたまったことを確かめる。**バッファの無いチャネルでは len が常に 0 であり、
// 時間内にたまらず失敗する**（v1.0.0 の実装を捕まえる）。time.Sleep で待たず、
// ticker と select で確かめる（UT-037）。
func waitBuffered(t *testing.T, w *Watcher) {
	t.Helper()

	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	deadline := time.After(waitLimit)
	for {
		select {
		case <-tick.C:
			if len(w.Events()) == 1 {
				return
			}
		case <-deadline:
			t.Fatalf("%s 以内に通知のチャネルに 1 件たまらなかった（len = %d）。バッファ 1 で送っていない（IMP-140）", waitLimit, len(w.Events()))
		}
	}
}

// TestWatch_KeepsLatest は、取り出す前に次のイベントが出たら新しい値で置き換えることを
// 検証する（UT-404 ケース 3。根拠: FR-014 / IMP-140, IMP-142）。
//
// 受け手（IMP-192 の読み直し、IMP-195 の削除）が必要とするのは「いまファイルがあるか」の
// 最新の状態だけである。古い値を先に渡すと、削除された文書を読み直しに行く。
func TestWatch_KeepsLatest(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "a.md")
	write(t, target, "x")

	w := newWatcher(t)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	write(t, target, "xy")
	waitBuffered(t, w) // Modified が 1 件たまった

	if err := os.Remove(target); err != nil {
		t.Fatalf("削除できない: %v", err)
	}
	// 削除のデバウンスが済むまで取り出さない（済む前に取り出すと、置き換える前の
	// Modified を受け取り、上書きしない実装と見分けられない）。expectQuiet と同じく
	// select と time.After で待つ。
	<-time.After(quietLimit)

	ev := waitEvent(t, w)
	if ev.Kind != Removed {
		t.Errorf("Kind = %v, want Removed（古い Modified を置き換えていない）", ev.Kind)
	}
	// 置き換えたのだから、後ろに Modified も Removed も続かない。
	expectQuiet(t, w)
}

// TestWatch_DoesNotBlock は、通知を取り出さないまま書き込みを重ねても Watch が戻ることを
// 検証する（UT-405 ケース 4。根拠: FR-111, NFR-020 / IMP-140, IMP-024）。
//
// **止まる筋書きは fsnotify v1.10.1 の Windows 実装にある。** 監視のゴルーチンが送信で
// 止まると fsnotify のイベントを読まなくなり、送信のバッファ（50 件）が埋まると読み取りの
// ゴルーチンが止まる。Add / Remove も同じゴルーチンが処理するため、Watch が戻らない。
// 文書を開く処理は ioMu を持ったまま Watch を呼びうるため、アプリ全体が止まる（IMP-192）。
//
// 200 回の書き込みを読み終える前に Watch を呼ぶと、Watch が錠を持ったまま fsnotify を待つ筋
// （BUG-077）でも落ちる。手元では読み終えてから呼ぶため通り、遅い CI のランナーでだけ落ちていた。
// その筋はケース 5（TestWatch_SwitchWhileBusy）が確実に見る。
func TestWatch_DoesNotBlock(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "a.md")
	other := filepath.Join(dir, "b.md")
	write(t, target, "x")
	write(t, other, "x")

	w := newWatcher(t)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	write(t, target, "0")
	// 1 件目の通知がバッファに入った。取り出さない。
	waitBuffered(t, w)

	// 2 件目の通知を出させる。**止まる実装は、バッファが埋まっているため、デバウンスの後に
	// この送信で止まる。** 止まる前に次へ進むと、監視のゴルーチンがまだ fsnotify のイベントを
	// 読んでおり、筋書きを起こせない（壊して確かめて分かった。T15-3）。
	write(t, target, "1")
	<-time.After(quietLimit)

	// fsnotify の送信のバッファ（50 件）を確実に越えるイベントを起こす。止まる実装では
	// 監視のゴルーチンが読まないため、fsnotify の読み取りのゴルーチンが送信で止まる。
	for i := 0; i < 200; i++ {
		write(t, target, "x"+string(rune('a'+i%26)))
	}

	// 別のディレクトリへ切り替え、Add / Remove を読み取りのゴルーチンに頼らせる。
	moved := filepath.Join(t.TempDir(), "c.md")
	write(t, moved, "x")

	done := make(chan error, 1)
	go func() { done <- w.Watch(moved) }()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Watch がエラーを返した: %v", err)
		}
	case <-time.After(waitLimit):
		t.Fatalf("%s 以内に Watch が戻らなかった（通知の送信か、錠を持ったままの fsnotify の待ちで止まっている。IMP-140。BUG-077）", waitLimit)
	}
}

// TestWatch_SwitchWhileBusy は、監視中のディレクトリでイベントが続いている間に監視を切り替えても、
// Watch と Unwatch が戻ることを検証する（UT-405 ケース 5。根拠: FR-111, NFR-020 / IMP-140, IMP-024。
// BUG-077）。
//
// **止まる筋書きは fsnotify v1.10.1 の Windows 実装にある。** Add / Remove は読み取りのゴルーチンに
// 頼まれ、返事が来るまで戻らない。Watch / Unwatch が監視のゴルーチンの取る錠を持ったまま待つと、
// 監視のゴルーチンはイベントの照合でその錠を待って読むのをやめ、読み取りのゴルーチンは送信で止まり、
// 頼まれた Add / Remove に戻れない。対象以外のファイルのイベントも照合を通る（IMP-141）。
//
// ケース 4 と違い、書き込みを続けたまま何度も切り替える——読み終えるのを待たないため、遅い
// ランナーでなくても筋書きが起きる。イベントは取り出さない（送出はバッファを上書きして止まらない。
// ケース 4）。
//
// 1 巡で止まるのは 1 割ほどである（直す前の実装を W1 で 20 回回し、15 巡では 4 回通った）。
// 巡の数は、止まる実装を確実に捕まえるためのものである。
const switchRounds = 100

func TestWatch_SwitchWhileBusy(t *testing.T) {
	busy := t.TempDir()
	target := filepath.Join(busy, "a.md")
	other := filepath.Join(t.TempDir(), "b.md")
	write(t, target, "x")
	write(t, other, "x")

	w := newWatcher(t)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	// 監視中のディレクトリで、対象以外のファイルを書き続ける。失敗しても続ける（止まる実装の
	// 筋書きに要るのはイベントの数だけである）。
	stop := make(chan struct{})
	var writers sync.WaitGroup
	for g := 0; g < 4; g++ {
		writers.Add(1)
		go func(g int) {
			defer writers.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				name := filepath.Join(busy, fmt.Sprintf("noise-%d-%d.txt", g, i%50))
				_ = os.WriteFile(name, []byte{byte(i)}, 0o644)
			}
		}(g)
	}
	stopWriters := func() {
		select {
		case <-stop:
		default:
			close(stop)
		}
		writers.Wait()
	}
	defer stopWriters()

	steps := []struct {
		name string
		call func() error
	}{
		{"別のディレクトリへの Watch", func() error { return w.Watch(other) }},
		{"元のディレクトリへの Watch", func() error { return w.Watch(target) }},
		{"Unwatch", func() error { w.Unwatch(); return nil }},
		{"Unwatch の後の Watch", func() error { return w.Watch(target) }},
	}
	for round := 1; round <= switchRounds; round++ {
		for _, s := range steps {
			returnsInTime(t, fmt.Sprintf("%d 巡目の%s", round, s.name), s.call)
		}
	}

	// 切り替えの後も、最後に監視した対象のイベントが届く。
	stopWriters()
	write(t, target, "y")
	ev := waitEvent(t, w)
	if ev.Kind != Modified || ev.Path != target {
		t.Errorf("イベント = %+v, want Modified の %s（切り替えの後に監視が効いていない）", ev, target)
	}
}

// returnsInTime は、call が waitLimit 以内に戻り、エラーを返さないことを確かめる。
//
// 戻らなければ、呼び出しのゴルーチンは止まったまま残る（テストは失敗で終わる）。
func returnsInTime(t *testing.T, what string, call func() error) {
	t.Helper()

	done := make(chan error, 1)
	go func() { done <- call() }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%s がエラーを返した: %v", what, err)
		}
	case <-time.After(waitLimit):
		t.Fatalf("%s 以内に %s が戻らなかった（錠を持ったまま fsnotify を待っている。IMP-140。BUG-077）", waitLimit, what)
	}
}
