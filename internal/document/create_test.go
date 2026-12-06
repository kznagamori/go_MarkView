package document

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestCreate_Refuses は、作らないことを先に確かめる
// （UT-122 のケース 1〜6・10。根拠: FR-123, NFR-031, NFR-033 / IMP-107。4.118.0）。
//
// 図の PNG 保存（FR-123）が、置き先に何も無いときに使う（何かあれば Replace。UT-112。どちらを選ぶかは
// pngsave.Plan。UT-823）。**ケース 1〜3 は、上書きを Create で行わないことを見る**（IMP-107）。
// ケース 3・5・10 は Windows では Skip し、Linux の CI で必ず実行する（BR-052）。5・10 は root でも Skip する（UT-035）。
func TestCreate_Refuses(t *testing.T) {
	t.Run("1: 置き先に通常のファイルがある", func(t *testing.T) {
		dir := t.TempDir()
		p := writeFile(t, dir, "a.png", "original")

		if err := Create(p, []byte("new")); !errors.Is(err, ErrExists) {
			t.Errorf("エラー = %v, want ErrExists", err)
		}
		if got := readString(t, p); got != "original" {
			t.Errorf("内容が変わった: %q", got)
		}
		if left := tempLeftovers(t, dir, "a.png"); len(left) != 0 { // ケース 6
			t.Errorf("6: 一時ファイルが残っている: %v", left)
		}
	})

	t.Run("2: 置き先にディレクトリがある", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "a.png")
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}

		if err := Create(p, []byte("new")); !errors.Is(err, ErrExists) {
			t.Errorf("エラー = %v, want ErrExists", err)
		}
		if n := countEntries(t, p); n != 0 {
			t.Errorf("ディレクトリの中に %d 個のエントリができた, want 0", n)
		}
		if left := tempLeftovers(t, dir, "a.png"); len(left) != 0 { // ケース 6
			t.Errorf("6: 一時ファイルが残っている: %v", left)
		}
	})

	t.Run("3: 置き先に宛先の無いシンボリックリンクがある", func(t *testing.T) {
		skipUnlessLinux(t, "シンボリックリンクの作成に Windows では権限が要る")

		dir := t.TempDir()
		target := filepath.Join(dir, "gone.png")
		link := filepath.Join(dir, "a.png")
		if err := os.Symlink(target, link); err != nil {
			t.Fatalf("シンボリックリンクを作れない: %v", err)
		}

		// リンクも「ある」とする（os.Lstat。IMP-107 の手順 1）
		if err := Create(link, []byte("new")); !errors.Is(err, ErrExists) {
			t.Errorf("エラー = %v, want ErrExists", err)
		}
		if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("リンクの宛先にファイルを作った: Lstat のエラー = %v", err)
		}
		if left := tempLeftovers(t, dir, "a.png"); len(left) != 0 { // ケース 6
			t.Errorf("6: 一時ファイルが残っている: %v", left)
		}
	})

	t.Run("4: 置き先のディレクトリが無い", func(t *testing.T) {
		parent := t.TempDir()
		p := filepath.Join(parent, "nosuch", "a.png")

		if err := Create(p, []byte("new")); !errors.Is(err, ErrNotFound) {
			t.Errorf("エラー = %v, want ErrNotFound", err)
		}
		if n := countEntries(t, parent); n != 0 { // 何も作らない（ディレクトリも作らない。ケース 6）
			t.Errorf("%d 個のエントリができた, want 0", n)
		}
	})

	t.Run("5: 置き先のディレクトリに書き込めない", func(t *testing.T) {
		skipUnlessLinux(t, "ディレクトリの権限 0555 は Windows で再現できない")
		skipIfRoot(t)

		dir := filepath.Join(t.TempDir(), "locked")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatalf("ディレクトリの権限を落とせない: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

		if err := Create(filepath.Join(dir, "a.png"), []byte("new")); !errors.Is(err, ErrPermission) {
			t.Errorf("エラー = %v, want ErrPermission", err)
		}
		if n := countEntries(t, dir); n != 0 { // 何も作らない（一時ファイルも残さない。ケース 6）
			t.Errorf("%d 個のエントリができた, want 0", n)
		}
	})

	// ケース 10: 手順 1 の os.Lstat が「存在しない」以外の理由で失敗したら ErrExists にしない（4.120.0）
	t.Run("10: 辿れないディレクトリの中", func(t *testing.T) {
		skipUnlessLinux(t, "ディレクトリの権限 0000 は Windows で再現できない")
		skipIfRoot(t)

		dir := filepath.Join(t.TempDir(), "closed")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o000); err != nil {
			t.Fatalf("ディレクトリの権限を落とせない: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

		err := Create(filepath.Join(dir, "a.png"), []byte("new"))
		if !errors.Is(err, ErrPermission) || errors.Is(err, ErrExists) {
			t.Errorf("エラー = %v, want ErrPermission（ErrExists ではない）", err)
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if n := countEntries(t, dir); n != 0 { // 何も作らない
			t.Errorf("%d 個のエントリができた, want 0", n)
		}
	})
}

// TestCreate_Writes は新しいファイルの作成を検証する（UT-122 のケース 7・8。根拠: FR-123, NFR-031 / IMP-107）。
//
// 権限ビット（ケース 9）は Linux でだけ確かめる（create_umask_linux_test.go）。
func TestCreate_Writes(t *testing.T) {
	t.Run("7: 何も無い名前", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "a.png")
		data := []byte("\x89PNG\r\n\x1a\nbody")

		if err := Create(p, data); err != nil {
			t.Fatalf("Create がエラーを返した: %v", err)
		}
		if got := readString(t, p); got != string(data) {
			t.Errorf("内容 = %q, want %q", got, data)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != "a.png" {
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			t.Errorf("ディレクトリの中身 = %v, want [a.png] だけ（一時ファイルが残っていない）", names)
		}
	})

	t.Run("8: 空のバイト列", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "empty.png")

		if err := Create(p, []byte{}); err != nil {
			t.Fatalf("Create がエラーを返した: %v", err)
		}
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatalf("ファイルができていない: %v", err)
		}
		if !fi.Mode().IsRegular() || fi.Size() != 0 {
			t.Errorf("Mode = %v、大きさ = %d, want 空の通常のファイル", fi.Mode(), fi.Size())
		}
	})
}
