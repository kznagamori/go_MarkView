package filetree

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// TestReadDir_LinkTimes は、シンボリックリンクの日時がリンク先の日時であることを検証する
// （UT-309 のケース 3。根拠: FR-038, UI-034 / IMP-136。4.118.0）。Linux でだけ走る。
//
// リンクは実体の日時を決めた後に作る——リンク自身の日時（作った時刻）を返す実装はここで落ちる。
func TestReadDir_LinkTimes(t *testing.T) {
	root := mkTree(t, "t.md")
	mt := time.Date(2003, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(root, "t.md"), mt, mt); err != nil {
		t.Fatal(err)
	}
	symlink(t, filepath.Join(root, "t.md"), filepath.Join(root, "link.md"))

	if got := nodeNamed(t, readDir(t, root), "link.md").Modified; got != 1041379200000 {
		t.Errorf("link.md の Modified = %d, want 1041379200000（2003-01-01T00:00:00Z。リンク先の日時）", got)
	}
}

// TestReadDir_CreatedLinux は、Linux で作成日時を statx から取ることを検証する
// （UT-309 のケース 5。根拠: FR-038, UI-034 / IMP-136。4.118.0）。Linux でだけ走る。
//
// **値は固定できない**（Linux では作成日時を設定できない）。作る直前と直後に時刻を読み、その間（前後に 1 秒の
// 余裕）にあることを見る。**ファイルシステムが作成日時を返すときは 0 を許さない**——「作成日時をいつも 0 にする」
// 実装を捕まえる（UT-033。4.118.0 の独立したレビュー）。返すかはテストの側で statx に問い合わせて決め、ランナーの
// ファイルシステムを決め打ちしない（UT-035）。
//
// syscall.Stat_t の Ctim（状態の変更日時）を作成日時に使う誤り（IMP-136）は、作ったばかりのファイルでは同じ
// 時刻になり、ここでは見えない。レビューで見る。
func TestReadDir_CreatedLinux(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a.md")

	before := time.Now()
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	after := time.Now()

	var stx unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, p, 0, unix.STATX_BTIME, &stx); err != nil {
		t.Skipf("statx を呼べない（%v）。作成日時を確かめられない（UT-035）", err)
	}
	if stx.Mask&unix.STATX_BTIME == 0 {
		t.Skip("このファイルシステムは作成日時を返さない（UT-035）。CI の Linux のランナー（ext4）では返る")
	}

	got := nodeNamed(t, readDir(t, root), "a.md").Created
	lo := before.Add(-time.Second).UnixMilli()
	hi := after.Add(time.Second).UnixMilli()
	if got == 0 || got < lo || got > hi {
		t.Errorf("Created = %d, want %d〜%d（作る直前と直後の間。0 ではない）", got, lo, hi)
	}
}
