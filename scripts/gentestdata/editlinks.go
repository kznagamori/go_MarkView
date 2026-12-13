package main

// editlinks.go — generated/edit/ に置く、フォルダごと消す文書と、フォルダを指すリンク（E2E-012 の表。BUG-067。
// E2E-221, E2E-324, E2E-424）。
//
//   - gone/doc.md: フォルダごと消してから、ファイルを開くダイアログを出す（E2E-324 の手順 3・4。4.133.0）
//   - linkdir → history/: リンクのフォルダで起動して、ファイルを開くダイアログを出す（E2E-221 の手順 5。4.133.0）
//   - worklink → work/: リンクのフォルダの文書で、図の保存ダイアログを出す（E2E-424 の手順 8。4.134.0）
//
// **リンクは W1 ではジャンクション、L1 ではシンボリックリンクにする**（makeDirLink。editlinks_windows.go /
// editlinks_other.go）。どちらも管理者の権限なしに作れる。
//
// **消すときに、リンクの先をたどらない**（E2E-012）。たどると history/ と work/ の中の文書まで消える。

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// goneMD は gone/doc.md（E2E-324）。見出し 1 つと段落 1 つ。
const goneMD = `# Gone

この文書は、表示したままフォルダごと消すためのものです（E2E-324）。
`

// dirLink は generated/edit/ に置く、フォルダを指すリンク。どちらも generated/edit/ の直下の名前。
type dirLink struct{ name, target string }

// dirLinks は generated/edit/ のリンクの一覧。**指す先のフォルダを作り終えてから作る。**
var dirLinks = []dirLink{
	{"linkdir", "history"},
	{"worklink", "work"},
}

// makeDirLinks は dir（generated/edit/）にリンクを作る。
func makeDirLinks(dir string) error {
	for _, l := range dirLinks {
		if err := makeDirLink(dir, l); err != nil {
			return fmt.Errorf("フォルダを指すリンクを作れない (%s): %w", l.name, err)
		}

		fmt.Printf("%-28s %8s  %s\n", l.name, "-", "-> "+l.target)
	}

	return nil
}

// removeLinks は root 以下のリンク（シンボリックリンクとジャンクション）を、**リンクだけ**消す。root が
// 無ければ何もしない。
//
// removeAll が中身を消す前に呼ぶ。**リンクをフォルダとしてたどらない**——filepath.WalkDir はシンボリックリンク
// にも、Go がディレクトリとして扱わないジャンクション（fs.ModeIrregular）にも降りない。os.Remove はリンク
// そのものを消し、指す先には触れない。
func removeLinks(root string) error {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}

		if !isLink(d) {
			return nil
		}

		return os.Remove(path)
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("リンクを消せない (%s): %w", root, err)
	}

	return nil
}

// isLink はリンク（シンボリックリンクか、Windows のジャンクション）かを返す。
func isLink(d fs.DirEntry) bool {
	return !d.IsDir() && d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0
}
