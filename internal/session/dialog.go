package session

// DialogDir は、OS のファイルのダイアログに初めのディレクトリとして渡す値を返す（FR-010, FR-123。IMP-198。
// 4.130.0。BUG-067）。ディレクトリが無ければ空文字を返し、初めの場所を OS の既定に任せる。
// ディレクトリがあれば、末尾に区切り文字を付けて返す。
//
// TODO(v1.2.0): 未実装（テストの先行実装で置いたスタブ）。
func DialogDir(dir string) string {
	return ""
}
