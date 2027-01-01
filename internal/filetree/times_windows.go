package filetree

import (
	"io/fs"
	"syscall"
)

// entryTimes は dir の中の項目 e の作成日時と更新日時を Unix ミリ秒で返す（IMP-136。4.116.0）。
//
// **ファイルごとに os.Stat を呼ばない。** e.Info() はディレクトリの列挙で得た情報であり、問い合わせを
// しない（実現性検討の試作の 5,033 件で、列挙だけと変わらず。ファイルごとの os.Stat は 20〜50 倍遅い）。
// 作成日時は同じ情報の Sys()（*syscall.Win32FileAttributeData）から取る。
//
// fi は、種類を決めるときに os.Stat で得た FileInfo（シンボリックリンクと再解析ポイントだけ。
// classifyEntry）。**あればそれを使い、もう一度 os.Stat を呼ばない**——e.Info() はリンク自身の日時であり、
// ツリーはリンク先の種類で並べ、開くのもリンク先である（FR-038）。
func entryTimes(dir string, e fs.DirEntry, fi fs.FileInfo) (created, modified int64, err error) {
	if fi == nil {
		if fi, err = e.Info(); err != nil {
			return 0, 0, err
		}
	}
	modified = fi.ModTime().UnixMilli()
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		if ft := d.CreationTime; ft.HighDateTime != 0 || ft.LowDateTime != 0 {
			created = ft.Nanoseconds() / 1e6
		}
	}
	return created, modified, nil
}
