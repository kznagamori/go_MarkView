package filetree

import (
	"io/fs"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// entryTimes は dir の中の項目 e の作成日時と更新日時を Unix ミリ秒で返す（IMP-136。4.116.0）。
//
// statx の 1 回で更新日時と作成日時の両方を得る（AT_SYMLINK_NOFOLLOW を付けないので、シンボリックリンクは
// リンク先の日時）。**e.Info() を呼ばない**（lstat が 1 回増える）。fi は使わない（os.Stat は作成日時を返さない）。
//
// 返った Mask に STATX_BTIME が無ければ作成日時は 0（カーネル 4.11 より前・作成日時を持たないファイル
// システム）。**syscall.Stat_t の Ctim を作成日時に使わない**——「状態の変更日時」であり、権限を変えただけで
// 新しくなる。
func entryTimes(dir string, e fs.DirEntry, _ fs.FileInfo) (created, modified int64, err error) {
	var stx unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, filepath.Join(dir, e.Name()), 0, unix.STATX_BTIME|unix.STATX_MTIME, &stx); err != nil {
		return 0, 0, err
	}
	if stx.Mask&unix.STATX_MTIME != 0 {
		modified = statxMillis(stx.Mtime)
	}
	if stx.Mask&unix.STATX_BTIME != 0 {
		created = statxMillis(stx.Btime)
	}
	return created, modified, nil
}

// statxMillis は statx の時刻を Unix ミリ秒にする。
func statxMillis(ts unix.StatxTimestamp) int64 {
	return ts.Sec*1000 + int64(ts.Nsec)/1e6
}
