package document

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/kznagamori/go_MarkView/internal/mdfile"
)

// Replace は path の実体を data で置き換える（IMP-107, FR-143）。
// 返しうるエラー: ErrNotFound / ErrPermission / 書き込み時のエラー
//
// 処理の順序を IMP-107 の表に固定する。**どこで失敗しても、元のファイルは変わらず、
// 一時ファイルは残らない。**
//
//  1. filepath.EvalSymlinks で実体のパスを得る。以降はすべて実体に対して行う
//  2. os.Stat で権限ビットを控える
//  3. **書き込み用に開けるかを確かめ、すぐ閉じる**（切り詰めない）
//  4. 実体と同じディレクトリに `.<名前>.markview-*.tmp` を作る
//  5. 一時ファイルへ書き、Sync して閉じる
//  6. Windows 以外では、一時ファイルの権限ビットを 2 で控えた値にする
//  7. 一時ファイルを実体へリネームする
func Replace(path string, data []byte) error {
	// 1. 実体を得る。**リンクそのものを置き換えない**——実体へリネームするため、
	// シンボリックリンクは残る（FR-143, UT-112 ケース 7）。宛先の無いリンクは
	// ここで失敗し、宛先にファイルを作らない（ケース 10）。
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return replaceError(path, err, ErrNotFound)
	}

	// 2. 権限ビットを控える。ディレクトリ・名前付きパイプ・デバイス・ソケットには書き込まない。
	// **Mode().IsRegular() では判定しない**——Windows の再解析ポイント（OneDrive のクラウドのファイル
	// など。ModeIrregular）は、開けて編集モードも始められるのに書き込めなくなる（BUG-034）。
	// 判定は読み込み（IMP-102）と同じ 1 つの関数（IMP-105）。
	info, err := os.Stat(real)
	if err != nil {
		return replaceError(real, err, ErrNotFound)
	}
	if mdfile.NotFile(info) {
		return fmt.Errorf("%s: %w", real, ErrNotFound)
	}
	perm := info.Mode().Perm()

	// 3. **省かない。** ディレクトリに書き込めればリネームは成功するため、読み取り専用の
	// ファイルを置き換えてしまう（FR-143 の「元のファイルが書き込み可能でなければ置き換えない」。
	// UT-112 ケース 1）。Windows でも、読み取り専用属性とアクセス制御の両方をこの 1 回で確かめる。
	f, err := os.OpenFile(real, os.O_WRONLY, 0)
	if err != nil {
		return replaceError(real, err, ErrPermission)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("%s: %w", real, err)
	}

	// 4. **一時ファイルは実体と同じディレクトリに置く。** 別のボリュームへのリネームは
	// 置き換えにならない。`%TEMP%` に置かない（NFR-033 の例外の範囲。FR-143）。
	// **名前を `.` で始める**——ファイルツリーは `.` で始まる名前を出さない（FR-031）。
	tmp, err := os.CreateTemp(filepath.Dir(real), "."+filepath.Base(real)+".markview-*.tmp")
	if err != nil {
		// ディレクトリに書けない（UT-112 ケース 3）。
		return replaceError(real, err, ErrPermission)
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpName)
		}
	}()

	// 5. 書き、Sync して閉じる。
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("%s: cannot write: %w", real, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("%s: cannot sync: %w", real, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("%s: cannot close: %w", real, err)
	}

	// 6. CreateTemp は 0600 で作る。元の権限ビットを保つ（UT-112 ケース 8）。
	// Windows の権限ビットは読み取り専用属性だけを表し、ここでは意味を持たない。
	if runtime.GOOS != "windows" {
		if err := os.Chmod(tmpName, perm); err != nil {
			return fmt.Errorf("%s: cannot set permissions: %w", real, err)
		}
	}

	// 7. 置き換える。
	if err := os.Rename(tmpName, real); err != nil {
		return replaceError(real, err, nil)
	}
	committed = true
	return nil
}

// Create は path に新しいファイルを data で作る。path に既に何かあれば作らない（IMP-107, FR-123。4.116.0）。
// 返しうるエラー: ErrExists / ErrNotFound（ディレクトリが無い）/ ErrPermission / 書き込み時のエラー
//
// 図の PNG 保存（FR-123）が、置き先に何も無いときに使う（何かあれば Replace。どちらを選ぶかは
// pngsave.Plan。IMP-186, IMP-197）。**既にあるファイルの上書きを Create で行わない。**
//
// 処理の順序を IMP-107 の表に固定する。どこで失敗しても一時ファイルを残さない。
//
//  1. os.Lstat で何も無いことを確かめる（リンクも「ある」とする）
//  2. 置き先と同じディレクトリに `.<名前>.markview-<乱数>.tmp` を O_EXCL と 0666 で作る
//  3. 一時ファイルへ書き、Sync して閉じる
//  4. os.Lstat でもう一度、何も無いことを確かめる
//  5. 一時ファイルを path へリネームする
func Create(path string, data []byte) error {
	// 1. 何も無いことを確かめる。**Lstat で見る**——宛先の無いシンボリックリンクも「ある」とし、
	// リンクの宛先にファイルを作らない（UT-122 ケース 3）。「存在しない」以外の理由で失敗したら
	// （上位のディレクトリを辿れないなど）、ErrExists にせず Replace と同じ規則で分ける（ケース 10。4.120.0）。
	if err := createAbsent(path); err != nil {
		return err
	}

	// 2. 一時ファイルを作る。**os.CreateTemp を使わない**——0600 で作るため、名前を変えても
	// -rw------- のまま残り、同じ PC のほかの利用者やプログラムが保存した PNG を読めない（FR-123）。
	// 0666 で作れば umask を引いた権限（普通に作ったファイルと同じ）になる。**syscall.Umask を呼ばない**
	// （プロセス全体の値を一瞬書き換え、他のゴルーチンが作るファイルの権限を変える）。Chmod もしない。
	// 名前を `.` で始め（ツリーに出ない。FR-031）、置き先と同じディレクトリに置く（リネームが置き換えになる）。
	dir := filepath.Dir(path)
	tmp, err := createTempFile(dir, "."+filepath.Base(path)+".markview-")
	if err != nil {
		// ディレクトリが無い（ケース 4）は ErrNotFound、書けない（ケース 5）は ErrPermission。
		return replaceError(path, err, ErrPermission)
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpName)
		}
	}()

	// 3. 書き、Sync して閉じる。
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("%s: cannot write: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("%s: cannot sync: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("%s: cannot close: %w", path, err)
	}

	// 4. 書いている間に同じ名前ができていないかを、置く直前にもう一度確かめる。
	// 4 と 5 の間の競合は受け入れる（利用者自身のディスク上の同時の操作。IMP-107）。
	if err := createAbsent(path); err != nil {
		return err
	}

	// 5. 置く。
	if err := os.Rename(tmpName, path); err != nil {
		return replaceError(path, err, nil)
	}
	committed = true
	return nil
}

// createAbsent は path に何も無ければ nil を返す（Create の手順 1 と 4。IMP-107）。
// 何かあれば ErrExists、「存在しない」以外の理由で確かめられなければ Replace と同じ規則で分ける。
func createAbsent(path string) error {
	_, err := os.Lstat(path)
	switch {
	case err == nil:
		return fmt.Errorf("%s: %w", path, ErrExists)
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return replaceError(path, err, ErrPermission)
	}
}

// createTempFile は dir に prefix + 乱数 + ".tmp" の名前で新しいファイルを 0666 で作る（IMP-107）。
// O_EXCL で作り、乱数の名前が既にあれば作り直す。
func createTempFile(dir, prefix string) (*os.File, error) {
	for try := 0; ; try++ {
		name := filepath.Join(dir, prefix+strconv.FormatUint(rand.Uint64(), 36)+".tmp")
		f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o666)
		if errors.Is(err, fs.ErrExist) && try < 100 {
			continue
		}
		return f, err
	}
}

// replaceError は Replace の途中のエラーを番兵エラーへ写す（IMP-021, IMP-107）。
//
// 存在しないものは ErrNotFound、権限の無いものは ErrPermission とする。どちらにも
// 当たらない場合は、その段階の既定（fallback）で包む。fallback が nil ならそのまま包む。
func replaceError(path string, err error, fallback error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%s: %w", path, ErrNotFound)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%s: %w", path, ErrPermission)
	case fallback != nil:
		return fmt.Errorf("%s: %w: %v", path, fallback, err)
	default:
		return fmt.Errorf("%s: %w", path, err)
	}
}
