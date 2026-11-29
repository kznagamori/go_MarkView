package filetree

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/mdfile"
)

// listenSocket は dir に Unix ドメインソケット name を作り、そのパスを返す（UT-301 のケース 13、
// UT-308 のケース 25。4.107.0）。
//
// Windows 10（1803）以降でも作れ、Go はどちらの OS でも fs.ModeSocket を返す——名前付きパイプと
// デバイスは Windows ではディレクトリの中に作れないため、ファイルとして扱えないものの代表をソケットにする。
// **ソケットのパスには長さの上限（およそ 108 バイト）がある**ため、dir へ移って（t.Chdir）相対の名前で
// 作る。t.TempDir() の絶対パスは Windows で上限を超えうる。t.Chdir はプロセス全体に効くため、これを
// 呼ぶテストを t.Parallel にしない。
func listenSocket(t *testing.T, dir, name string) string {
	t.Helper()

	t.Chdir(dir)
	l, err := net.Listen("unix", name)
	if err != nil {
		t.Fatalf("Unix ドメインソケットを作れない: %v", err)
	}
	// 後始末は登録の逆順に走る。作業ディレクトリを戻す前に閉じる（閉じるとソケットを相対の名前で消す）。
	t.Cleanup(func() { _ = l.Close() })

	// 前提を確かめる。ソケットにならなければ、テストは何も見ないまま緑になる。
	p := filepath.Join(dir, name)
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatalf("作ったソケットを調べられない: %v", err)
	}
	if fi.Mode()&fs.ModeSocket == 0 {
		t.Fatalf("%s の Mode = %v, want ソケット", p, fi.Mode())
	}
	return p
}

// TestReadDir_Socket は、ファイルとして扱えないものをツリーに出さないことを検証する
// （UT-301 のケース 13。根拠: FR-031 / IMP-131, IMP-135。4.107.0）。
//
// 名前は開ける拡張子（s.md）にする。要素の型が通常のファイルでないものは Classify に回し、
// mdfile.NotFile で決める——名前だけで種類を決める実装と、Classify が NotFile を当てない実装
// （ディレクトリだけを分ける）を捕まえる。Windows でも実行する。
func TestReadDir_Socket(t *testing.T) {
	root := mkTree(t, "a.md")
	listenSocket(t, root, "s.md")

	if got := names(readDir(t, root)); fmt.Sprint(got) != fmt.Sprint([]string{"a.md"}) {
		t.Errorf("結果 = %v, want [a.md]（ソケットの s.md を出さない）", got)
	}
}

// TestCheck_Socket は、ソケットを種類なしとし、どの操作でも受け付けないことを検証する
// （UT-308 のケース 25。根拠: FR-036, NFR-030, NFR-035 / IMP-135。4.107.0）。
//
// ディレクトリを先に分け、残りに mdfile.NotFile を当てる（IMP-135 の Classify）。NotFile を当てない
// 実装は s.md を Markdown とみなし、開く・エディタで開く・パスのコピーを受け付ける。
func TestCheck_Socket(t *testing.T) {
	root, _, _ := checkFixture(t)
	p := listenSocket(t, root, "s.md")

	for _, tt := range []struct {
		name string
		want Want
	}{
		{"WantOpenable", WantOpenable},
		{"WantText", WantText},
		{"WantAny", WantAny},
	} {
		if _, err := Check(root, p, defaultShow, tt.want, false); !errors.Is(err, ErrNotInTree) {
			t.Errorf("%s: エラー = %v, want ErrNotInTree", tt.name, err)
		}
	}

	isDir, kind, err := Classify(p)
	if err != nil || isDir || kind != mdfile.KindNone {
		t.Errorf("Classify = (%v, %q, %v), want (false, \"\", nil)", isDir, kind, err)
	}
}
