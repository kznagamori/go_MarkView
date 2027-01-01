package session

import "os"

// DialogDir は、OS のファイルのダイアログに初めのディレクトリとして渡す値を返す（FR-010, FR-123。IMP-198。
// 4.130.0。BUG-067）。ディレクトリが無ければ空文字を返し、初めの場所を OS の既定に任せる。
// ディレクトリがあれば、末尾に区切り文字を付けて返す。
//
// **Wails v2.15.0 は、渡したディレクトリが無いと、ダイアログを出さずにエラーを返す。** その確かめは os.Lstat で
// 行うため、ディレクトリを指すリンクとジャンクションも「ディレクトリでない」とする。末尾に区切り文字を付けると、
// os.Lstat もリンクの先を見る。リンクは実体のパスへ置き換えない（利用者が見ている場所のまま出す）。
//
// **残っている親のディレクトリへはさかのぼらない**（利用者の判断。IMP-198）。
func DialogDir(dir string) string {
	if dir == "" {
		return ""
	}
	// os.Stat はリンクの先を見る（宛先の無いリンクは失敗する）。
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return ""
	}

	// 既に付いていれば（ドライブの根 C:\ や / など）重ねない。
	if os.IsPathSeparator(dir[len(dir)-1]) {
		return dir
	}
	return dir + string(os.PathSeparator)
}
