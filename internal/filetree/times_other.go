//go:build !windows && !linux

package filetree

import (
	"io/fs"
	"os"
	"path/filepath"
)

// entryTimes は dir の中の項目 e の作成日時と更新日時を Unix ミリ秒で返す（IMP-136。4.116.0）。
//
// Windows と Linux 以外では更新日時だけを返し、作成日時は 0（取れない）とする。配布物は Windows と Linux
// だけであり（BR-010）、このファイルは開発の手元で組み立てを通すためにある（IMP-031 の例外）。
func entryTimes(dir string, e fs.DirEntry, _ fs.FileInfo) (created, modified int64, err error) {
	info, err := os.Stat(filepath.Join(dir, e.Name()))
	if err != nil {
		return 0, 0, err
	}
	return 0, info.ModTime().UnixMilli(), nil
}
