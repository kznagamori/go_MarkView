package session

import (
	"path/filepath"
	"strings"
	"syscall"
)

// actualSpelling は、Clean を通した絶対パスの要素を、1 つずつ実物の名前に置き換えて返す（ActualPath の中身）。
//
// filepath.EvalSymlinks も綴りを直すが、リンクまで解いてしまうため使えない。**調べられない要素は書かれたまま残して
// 続ける**——中を一覧できないディレクトリの下のファイルも開けるためである。
//
// 共有の名前（`\\server\share`）は変えない。ドライブ文字だけ大文字にそろえる。
func actualSpelling(path string) string {
	volume := filepath.VolumeName(path)
	rest := path[len(volume):]
	if len(volume) == 2 {
		volume = strings.ToUpper(volume)
	}
	if rest == "" || rest == `\` {
		return volume + rest // ドライブの根か共有の根
	}

	actual := volume + `\`
	for _, name := range strings.Split(strings.TrimPrefix(rest, `\`), `\`) {
		if stored, ok := storedName(filepath.Join(actual, name)); ok {
			name = stored
		}
		actual = filepath.Join(actual, name)
	}
	return actual
}

// storedName は、path の最後の要素の、ファイルシステムに記録されている名前を返す。
//
// FindFirstFile は `*` や `?` を含む名前を、合うものの 1 つ目に読み替える。**そうした名前のファイルは作れない
// ため、ActualPath の sameEntry が必ず落とす**（元のパスを調べられない）。
func storedName(path string) (string, bool) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", false
	}

	var data syscall.Win32finddata
	h, err := syscall.FindFirstFile(p, &data)
	if err != nil {
		return "", false
	}
	_ = syscall.FindClose(h)

	return syscall.UTF16ToString(data.FileName[:]), true
}
