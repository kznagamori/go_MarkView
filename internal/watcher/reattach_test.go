package watcher

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

// 本ファイルは、同じディレクトリのファイルを Watch し直したときに、監視を付け直すかを見る
// （UT-405 ケース 9〜12。根拠: FR-014, FR-015, AR-070 / IMP-140。BUG-135）。

// remake は、dir を作り直す。Windows では、消した直後は作れないことがあるため、作れるまで試す。
func remake(t *testing.T, dir string) {
	t.Helper()

	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	deadline := time.After(waitLimit)
	for {
		err := os.Mkdir(dir, 0o755)
		if err == nil {
			return
		}
		select {
		case <-tick.C:
		case <-deadline:
			t.Fatalf("ディレクトリを作り直せない: %v", err)
		}
	}
}

// countCloses は、外した監視の数を数えられるようにする。
func countCloses(w *Watcher) *atomic.Int32 {
	var n atomic.Int32
	w.closeFSW = func(fsw *fsnotify.Watcher) error {
		n.Add(1)
		return fsw.Close()
	}
	return &n
}

// expectModified は、target を書き換えると Modified が届くことを確かめる。
func expectModified(t *testing.T, w *Watcher, target, content string) {
	t.Helper()

	write(t, target, content)
	if ev := waitEvent(t, w); ev.Kind != Modified || ev.Path != target {
		t.Errorf("イベント = %+v, want Modified の %s", ev, target)
	}
}

// TestWatch_RecreatedDir は、監視中のディレクトリが消えて作り直された後、同じファイルを Watch し直すと
// 変更が届くことを検証する（UT-405 ケース 9）。
//
// git checkout でブランチを切り替えて戻る、生成ツールが出力フォルダを作り直す、などで起きる。
// ディレクトリが消えた時点で OS の監視は終わっているため、同じ名前だからと付け直さないと、以後の変更が
// 一度も届かない。
func TestWatch_RecreatedDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "docs")
	remake(t, dir)
	target := filepath.Join(dir, "a.md")
	write(t, target, "x")

	w := newWatcher(t)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("ディレクトリを消せない: %v", err)
	}
	if ev := waitEvent(t, w); ev.Kind != Removed {
		t.Fatalf("Kind = %v, want Removed", ev.Kind)
	}

	remake(t, dir)
	write(t, target, "y")
	if err := w.Watch(target); err != nil {
		t.Fatalf("作り直した後の Watch がエラーを返した: %v", err)
	}
	expectModified(t, w, target, "yz")
}

// TestWatch_ReplacedDir は、監視中のディレクトリの名前が変わり、同じ名前の別のディレクトリが置かれた後、
// Watch し直すと、新しいほうの変更だけが届くことを検証する（UT-405 ケース 10）。
//
// Windows では、名前を変えたディレクトリの監視が生き続け、古いほうの変更を元の名前で知らせてくる。
func TestWatch_ReplacedDir(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "docs")
	old := filepath.Join(parent, "docs-old")
	remake(t, dir)
	target := filepath.Join(dir, "a.md")
	write(t, target, "x")

	w := newWatcher(t)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	if err := os.Rename(dir, old); err != nil {
		t.Fatalf("ディレクトリの名前を変えられない: %v", err)
	}
	remake(t, dir)
	write(t, target, "y")
	if err := w.Watch(target); err != nil {
		t.Fatalf("置き換えた後の Watch がエラーを返した: %v", err)
	}

	write(t, filepath.Join(old, "a.md"), "xx")
	expectQuiet(t, w)
	expectModified(t, w, target, "yz")
}

// TestWatch_ReattachesAfterError は、fsnotify がエラーを返した後、同じファイルを Watch し直すと監視を
// 作り直すことを検証する（UT-405 ケース 11）。
//
// Windows の fsnotify は、共有フォルダが切れたときなどに、エラーを返しただけで読み取りを頼み直さない。
// 監視の一覧には残るため、エラーを返したことを覚えておかないと、終わっていることが分からない。
func TestWatch_ReattachesAfterError(t *testing.T) {
	target := filepath.Join(t.TempDir(), "a.md")
	write(t, target, "x")

	w := newWatcher(t)
	reported := make(chan struct{}, 1)
	w.onError = func(error) { reported <- struct{}{} }
	closes := countCloses(w)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	w.cur.fsw.Errors <- errors.New("the specified network name is no longer available")
	select {
	case <-reported:
	case <-time.After(waitLimit):
		t.Fatal("エラーが受け口に届かない")
	}

	if err := w.Watch(target); err != nil {
		t.Fatalf("エラーの後の Watch がエラーを返した: %v", err)
	}
	if n := closes.Load(); n != 1 {
		t.Errorf("外した監視が %d 個, want 1（エラーの後に作り直していない）", n)
	}
	expectModified(t, w, target, "xy")
}

// TestWatch_KeepsHealthyWatch は、監視が続いている間は、同じディレクトリのファイルを Watch しても監視を
// 作り直さないことを検証する（UT-405 ケース 12）。
//
// 文書を描き直すたびに Watch が呼ばれる。毎回作り直すと、外してから付けるまでの間の変更を取りこぼす。
// 知らせがあふれただけなら監視は続いているので、作り直さない。
func TestWatch_KeepsHealthyWatch(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "a.md")
	other := filepath.Join(dir, "b.md")
	write(t, target, "x")
	write(t, other, "x")

	w := newWatcher(t)
	reported := make(chan struct{}, 1)
	w.onError = func(error) { reported <- struct{}{} }
	closes := countCloses(w)
	if err := w.Watch(target); err != nil {
		t.Fatalf("Watch がエラーを返した: %v", err)
	}

	w.cur.fsw.Errors <- fsnotify.ErrEventOverflow
	select {
	case <-reported:
	case <-time.After(waitLimit):
		t.Fatal("エラーが受け口に届かない")
	}

	for _, path := range []string{target, other, target} {
		if err := w.Watch(path); err != nil {
			t.Fatalf("Watch がエラーを返した: %v", err)
		}
	}
	if n := closes.Load(); n != 0 {
		t.Errorf("外した監視が %d 個, want 0（続いている監視を作り直している）", n)
	}
	expectModified(t, w, target, "xy")
}
