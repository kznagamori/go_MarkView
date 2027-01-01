package opener

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// newwindow.go は、いま動いている MarkView をもう 1 つ起動する（IMP-174。FR-054, NFR-035 の 5 つ目。4.186.0）。

// NewWindow は、もう 1 つ起動する MarkView に渡すもの。**ほかの引数を足す項目を作らない**（NFR-035）。
type NewWindow struct {
	Path     string // 開くファイルの絶対パス。呼び出し側が確かめたもの
	TreeRoot string // ツリールートの絶対パス。空なら渡さない
	Anchor   string // 見出し（# を除く）。空なら渡さない
	Cascade  int    // 中央からずらす段数（UI-011）。0 なら渡さない
}

// OpenNewWindow は、いま動いている MarkView の実行ファイルを、もう 1 つ起動する。終わりは待たない。
//
// **起動するものは os.Executable() の値に限る。** 引数・設定・環境変数から実行ファイルを受け取らない（NFR-035）。
// シンボリックリンクは解決しない（起動したときの名前のまま起動する）。
//
// **エディタとして MarkView を起動しない検査（ErrSelf。IMP-171）は、ここには掛けない。** エディタの起動と 1 つの関数に
// まとめない——まとめると、エディタの経路の守りを外す引数ができる。
//
//   - Path が絶対パスでない・os.Stat で確かめられないときは ErrNotFound（確かめてから起動するまでの間に消えることがある）
//   - 値は `=` でつないだ 1 つの引数にする（空白や `-` で始まる見出しも、オプションと取り違えられない）
func OpenNewWindow(w NewWindow) error {
	if !filepath.IsAbs(w.Path) {
		return fmt.Errorf("%s: %w", w.Path, ErrNotFound)
	}
	if _, err := os.Stat(w.Path); err != nil {
		return fmt.Errorf("%s: %w", w.Path, ErrNotFound)
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot find the MarkView executable: %w", err)
	}

	var args []string
	if w.TreeRoot != "" {
		args = append(args, "--tree-root="+w.TreeRoot)
	}
	if w.Anchor != "" {
		args = append(args, "--anchor="+w.Anchor)
	}
	if w.Cascade != 0 {
		args = append(args, "--cascade="+strconv.Itoa(w.Cascade))
	}
	if err := runCommand(exe, append(args, w.Path)...); err != nil {
		return fmt.Errorf("cannot open a new window: %w", err)
	}
	return nil
}
