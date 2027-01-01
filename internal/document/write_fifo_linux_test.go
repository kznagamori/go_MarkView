package document

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestReplace_FIFO は、読み手のいない名前付きパイプに書き込まずに ErrNotFound とすることを検証する
// （UT-112 のケース 13。根拠: FR-143 / IMP-107 の手順 2。4.120.0）。Linux でだけ走る。
//
// **5 秒以内に戻ることも見る。** 手順 2 の mdfile.NotFile を外すと、手順 3 の os.OpenFile（書き込み用）が
// 読み手を待って戻らない。待つのは time.Sleep ではなくチャネルと select（UT-037。UT-106 のケース 7 と同じ）。
func TestReplace_FIFO(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "p.md")
	if err := syscall.Mkfifo(p, 0o600); err != nil {
		t.Skipf("FIFO を作れない: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- Replace(p, []byte("x")) }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("エラー = %v, want ErrNotFound", err)
		}
	case <-time.After(5 * time.Second):
		// 読み手を開いて、止まった書き込み用の open を戻してから失敗にする。
		if r, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = r.Close()
		}
		<-done
		t.Fatal("5 秒以内に Replace が戻らなかった（FIFO を書き込み用に開こうとしている）")
	}
	if left := tempLeftovers(t, dir, "p.md"); len(left) != 0 {
		t.Errorf("一時ファイルが残っている: %v", left)
	}
}
