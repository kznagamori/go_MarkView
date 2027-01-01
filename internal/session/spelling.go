package session

import (
	"os"
	"path/filepath"
)

// ActualPath は、存在するファイルかディレクトリの絶対パスを、ファイルシステムに記録されている綴りにして返す
// （IMP-025, IMP-191。4.144.0。BUG-075）。
//
// Windows は大文字と小文字を区別しないため、`readme.md` と書いても `README.md` が開く。**書かれた綴りのまま
// 持つと、ツリーの行（実物の綴りで並ぶ）と一致せず、表示中の文書が強調されない**（FR-031）。外からパスが入る所
// （引数・カレントディレクトリ・ダイアログ・ドロップ・リンク）で 1 度だけ直し、以後は直した値を持つ。
//
//   - 直すのは、大文字と小文字、8.3 形式の短い名前、ドライブ文字だけである。**シンボリックリンクとジャンクションは
//     解かない**——ツリーに並ぶのはリンクの名前である（IMP-025）
//   - **直したパスが別のファイルを指すなら、直さない。** Windows でも、ディレクトリごとに大文字と小文字を区別できる
//     （WSL が作るものなど）。取り違えると、編集モードで別のファイルを書き換える（FR-143）
//   - 無いファイル・絶対パスでないもの・調べられないものは、渡されたまま返す。失敗を知らせない——直せなくても、
//     ファイルは開ける
//   - Linux では何もしない（大文字と小文字を区別する。IMP-025）
func ActualPath(path string) string {
	if !filepath.IsAbs(path) {
		return path
	}

	actual := actualSpelling(filepath.Clean(path))
	if actual == path || !sameEntry(path, actual) {
		return path
	}
	return actual
}

// sameEntry は、2 つのパスがファイルシステムの同じ項目を指すかを返す。リンクは解かない。
func sameEntry(a, b string) bool {
	ia, err := os.Lstat(a)
	if err != nil {
		return false
	}
	ib, err := os.Lstat(b)
	if err != nil {
		return false
	}
	return os.SameFile(ia, ib)
}
