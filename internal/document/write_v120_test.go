package document

import (
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// TestReplace_LinkInLockedDir は、シンボリックリンクを置き換えるときの一時ファイルを実体のディレクトリに置くことを
// 検証する（UT-112 のケース 12。根拠: FR-143, FR-123, NFR-031 / IMP-107 の手順 4。4.118.0）。Linux でだけ走る。
//
// **一時ファイルはリンクのあるディレクトリではなく、実体のディレクトリに置く。** 図の PNG の上書きも同じ Replace を
// 使う（FR-123）。リンクのあるディレクトリ（0555）に一時ファイルを作る実装は、ここで ErrPermission になる。
func TestReplace_LinkInLockedDir(t *testing.T) {
	skipUnlessLinux(t, "シンボリックリンクの作成とディレクトリの権限 0555 は Windows で再現できない")
	skipIfRoot(t)

	realDir := t.TempDir()
	realPath := writeFile(t, realDir, "real.md", "original\n")
	linkDir := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(linkDir, "link.md")
	if err := os.Symlink(realPath, link); err != nil {
		t.Fatalf("シンボリックリンクを作れない: %v", err)
	}
	if err := os.Chmod(linkDir, 0o555); err != nil {
		t.Fatalf("ディレクトリの権限を落とせない: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(linkDir, 0o755) })

	if err := Replace(link, []byte("changed\n")); err != nil {
		t.Fatalf("Replace がエラーを返した: %v", err)
	}
	if got := readString(t, realPath); got != "changed\n" {
		t.Errorf("実体の内容 = %q, want %q", got, "changed\n")
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("リンクを Lstat できない: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("リンクがシンボリックリンクでなくなった: mode = %v", info.Mode())
	}
	if left := tempLeftovers(t, realDir, "real.md"); len(left) != 0 {
		t.Errorf("実体のディレクトリに一時ファイルが残っている: %v", left)
	}
	for _, name := range []string{"real.md", "link.md"} {
		if left := tempLeftovers(t, linkDir, name); len(left) != 0 {
			t.Errorf("リンクのディレクトリに一時ファイルが残っている: %v", left)
		}
	}
}

// TestReplace_Socket は、Unix ドメインソケットに書き込まないことを検証する
// （UT-112 のケース 14。根拠: FR-143, FR-123 / IMP-107 の手順 2。4.120.0）。Windows でも実行する。
//
// 手順 2 の mdfile.NotFile を外すと、手順 3 の os.OpenFile が失敗して番兵が ErrPermission に変わる。
// **図の PNG の上書きでは、保存ダイアログで利用者が選んだ既存のパスが渡る**（FR-123）。
// ソケットの作り方とパスの長さの扱いは UT-301 のケース 13（filetree の listenSocket）と同じ——dir へ移って
// 相対の名前で作るため、t.Parallel にしない。
func TestReplace_Socket(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	l, err := net.Listen("unix", "s.png")
	if err != nil {
		t.Fatalf("Unix ドメインソケットを作れない: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })

	p := filepath.Join(dir, "s.png")
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatalf("作ったソケットを調べられない: %v", err)
	}
	if fi.Mode()&fs.ModeSocket == 0 {
		t.Fatalf("%s の Mode = %v, want ソケット（前提が崩れると何も見ないまま緑になる）", p, fi.Mode())
	}

	if err := Replace(p, []byte("x")); !errors.Is(err, ErrNotFound) {
		t.Errorf("エラー = %v, want ErrNotFound", err)
	}
	if left := tempLeftovers(t, dir, "s.png"); len(left) != 0 {
		t.Errorf("一時ファイルが残っている: %v", left)
	}
}

// TestReplace_UntraversableDir は、上位のディレクトリを辿れないときに ErrPermission を返すことを検証する
// （UT-112 のケース 15。根拠: FR-143 / IMP-107。4.120.0）。Linux でだけ走る。
//
// **手順 1 で上位のディレクトリを辿れないときも ErrNotFound にしない**——利用者への通知が実態と違う。
// 0000 のディレクトリは t.Cleanup で 0700 に戻す（UT-308 のケース 14 と同じ）。
func TestReplace_UntraversableDir(t *testing.T) {
	skipUnlessLinux(t, "ディレクトリの権限 0000 は Windows で再現できない")
	skipIfRoot(t)

	dir := filepath.Join(t.TempDir(), "closed")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := writeFile(t, dir, "a.md", "original\n")
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatalf("ディレクトリの権限を落とせない: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	err := Replace(p, []byte("changed\n"))
	if !errors.Is(err, ErrPermission) {
		t.Errorf("エラー = %v, want ErrPermission（ErrNotFound ではない）", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := readString(t, p); got != "original\n" {
		t.Errorf("元のファイルが変わった: %q", got)
	}
}
