package main

// edit.go — `-edit`: generated/edit/ の中身を作り直す（E2E-012。G18・G20・G22・G26 と、G23・G24 の一部と、ファイルを
// 書き換える手順やダイアログの初めの場所を見る手順を持つケース。E2E-206）。
//
// **ディレクトリそのものは消さず、中身だけを作り直す。** MarkView が generated/edit/ の中の文書を
// 表示したまま -edit を実行する手順がある（E2E-381 の手順 10、E2E-386 の手順 6）。ディレクトリごと
// 消すと、Windows では監視のハンドルが残って消せないか作り直せず、Linux では監視が切れる。
//
// **消す前に、ファイルの属性とディレクトリの権限を戻す。** readonly.md・comments-readonly.md と png/readonly.png は読み取り
// 専用で作り、E2E-386 の手順 9 は locked/ の書き込みの権限を落とす。戻さないと 2 回目の -edit が消せない。
//
// **サブディレクトリ（work/・history/・bytes/・locked/・png/・gone/）も、-edit のたびに消して作り直す**（clearDir。
// E2E-012。png/ は 4.119.0、gone/ は 4.133.0）。図の PNG 保存のケースが work/ と png/ に保存した PNG と、残った
// 一時ファイルも消える。**フォルダを指すリンク（linkdir・worklink）は、リンクだけを消して作り直す**——指す先
// （history/・work/）の中身をたどって消さない（editlinks.go。4.133.0・4.134.0）。
//
// **generated/edit/ に README.md を置かない。** E2E-381・E2E-214・E2E-341・E2E-345 は、このディレクトリを引数に
// 起動したときに操作案内が出ることを使う（FR-013）。E2E-224 は、ドロップしても表示が変わらないことを使う（FR-011）。

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// editFile は generated/edit/ の 1 つのファイル。path は generated/edit/ からの相対パス（/ 区切り）。
type editFile struct {
	path     string
	content  string
	readOnly bool        // 作った後に読み取り専用にする（Windows は属性、Linux は 0444）
	perm     fs.FileMode // 0 でなければ、作った後にこの権限にする（umask に左右されない）
}

// editFiles は generated/edit/（dir）に置くファイルの一覧を返す（E2E-012 の表の順）。
func editFiles(dir string) ([]editFile, error) {
	files := []editFile{
		{path: "tasks-lf.md", content: tasksLF()},
		{path: "table.md", content: tableMD()},
		{path: "invalid-utf8.md", content: invalidUTF8MD},
		{path: "readonly.md", content: readonlyMD, readOnly: true},
		{path: "conflict.md", content: conflictMD},
		{path: "undo.md", content: undoMD},
		{path: "carry.md", content: carryMD()},
		{path: "locked/locked.md", content: lockedMD},

		// E2E-385: BOM と CRLF・末尾に改行なし / LF / CR だけ・Front Matter / CRLF の表
		// **4 つとも日本語の行を持つ**（japaneseNote。E2E-237 の確認内容 1）
		{path: "bytes/tasks-crlf-bom.md", content: withNewlines(tasksBytes+japaneseNote, "\r\n", true, false)},
		{path: "bytes/tasks-lf.md", content: withNewlines(tasksBytes+japaneseNote, "\n", false, true)},
		{path: "bytes/tasks-cr.md", content: withNewlines(frontMatter+tasksBytes+japaneseNote, "\r", false, true)},
		{path: "bytes/table-crlf.md", content: withNewlines(tableGFM+japaneseNote, "\r\n", false, true)},

		// G20: コードブロックと図の書き換え（editcode.go）と、選んだ文字の修飾（editformat.go）
		{path: "code.md", content: codeMD()},
		{path: "bytes/code-crlf.md", content: withNewlines(codeCRLFSource, "\r\n", true, false)},
		{path: "diagram.puml", content: diagramPUML},
		{path: "flow.mmd", content: flowMMD},
		{path: "format-strike.md", content: formatStrikeMD},
		{path: "format-color.md", content: formatColorMD},
		{path: "format-visible.md", content: formatVisibleMD},

		// E2E-383 / E2E-384: 脚注の中のタスクと表（BUG-027。editbugs.go）
		{path: "footnote-task.md", content: footnoteTaskMD},
		{path: "footnote-table.md", content: footnoteTableMD},

		// G23: WaveDrom の書き換え（E2E-432, E2E-433。bus.wavedrom は CRLF。editwave.go。4.133.0）
		{path: "wave.md", content: waveMD},
		{path: "bus.wavedrom", content: withNewlines(busWaveDrom, "\r\n", false, true)},

		// G24: `GitHub view` の間の操作（E2E-441, E2E-442。editgithub.go。4.133.0）
		{path: "github-view.md", content: githubViewMD()},

		// E2E-324: フォルダごと消す文書（BUG-067。editlinks.go。4.133.0）
		{path: "gone/doc.md", content: goneMD},
	}

	// E2E-262: 見出しの無い 1 行の文書を 4 つ（BUG-023。editbugs.go）
	files = append(files, historyFiles()...)

	// G26: コメント（E2E-461〜E2E-467。editcomments.go。4.172.0）
	files = append(files, commentFiles()...)

	// G26: コメントの色と完了・図のコードのコメント（E2E-469〜E2E-472。editcommentcolors.go。4.187.0）
	files = append(files, commentColorFiles()...)

	// E2E-254 / E2E-357 / E2E-358: 画面に収まらない表と Front Matter（edittables.go。4.187.0）
	files = append(files, tableFiles()...)

	// E2E-226 / E2E-262 / E2E-264: 図の多い文書と、そこへのリンク（BUG-124。editjump.go。4.187.0）
	files = append(files, jumpFiles()...)

	// E2E-236 / E2E-394: 画像の差し替え（BUG-026）と、E2E-352 / E2E-354 / E2E-362 / G22: コミットされたファイルの
	// 写し（editwork.go）
	swap, err := swapFiles()
	if err != nil {
		return nil, err
	}

	// G22: 図の PNG 保存の上限（E2E-423）と保存先（E2E-424）（editpng.go。4.119.0）
	pngs, err := pngFiles()
	if err != nil {
		return nil, err
	}

	work, err := workFiles()
	if err != nil {
		return nil, err
	}

	// E2E-264: 絶対パスで書いたリンク（BUG-074。editabslink.go。4.141.0）
	absLinks, err := absLinkMD(dir)
	if err != nil {
		return nil, err
	}

	files = append(files, editFile{path: "abslink.md", content: absLinks})
	files = append(files, swap...)
	files = append(files, editFile{path: "png-large.md", content: pngLargeMD()})
	files = append(files, pngs...)
	files = append(files, work...)

	files = append(files,
		// E2E-385 の手順 1〜3 をした後の内容と、E2E-387 の元の内容（人が書いたリテラル）
		editFile{path: "expected/tasks-crlf-bom.md", content: withNewlines(tasksBytesExpected+japaneseNote, "\r\n", true, false)},
		editFile{path: "expected/tasks-lf.md", content: withNewlines(tasksBytesExpected+japaneseNote, "\n", false, true)},
		editFile{path: "expected/tasks-cr.md", content: withNewlines(frontMatter+tasksBytesExpected+japaneseNote, "\r", false, true)},
		editFile{path: "expected/table-crlf.md", content: withNewlines(tableCRLFExpected+japaneseNote, "\r\n", false, true)},
		editFile{path: "expected/undo-original.md", content: undoMD},

		// E2E-402 の手順 1〜6・8〜11 をした後の内容（人が書いたリテラル。editcode.go）
		editFile{path: "expected/code-crlf.md", content: withNewlines(codeCRLFExpected, "\r\n", true, false)},
		editFile{path: "expected/diagram.puml", content: diagramPUMLExpected},
		editFile{path: "expected/flow.mmd", content: flowMMDExpected},

		// E2E-404 の手順 3〜14 と E2E-405 の手順 1〜7 をした後の内容（人が書いたリテラル。editformat.go）
		editFile{path: "expected/format-strike.md", content: formatStrikeExpected},
		editFile{path: "expected/format-color.md", content: formatColorExpected},

		// E2E-383 の手順 9・10 と E2E-384 の手順 20 をした後の内容（人が書いたリテラル。editbugs.go）
		editFile{path: "expected/footnote-task.md", content: footnoteTaskExpected},
		editFile{path: "expected/footnote-table.md", content: footnoteTableExpected},

		// E2E-433 の手順 5〜7 と手順 9 をした後の内容（人が書いたリテラル。editwave.go。4.133.0）
		editFile{path: "expected/wave.md", content: waveExpected},
		editFile{path: "expected/bus.wavedrom", content: withNewlines(busWaveDromExpected, "\r\n", false, true)},
	)

	// 権限ビットとシンボリックリンクは Linux で作ったときだけ置く（E2E-385 の手順 6〜8）。
	if runtime.GOOS == "linux" {
		files = append(files,
			editFile{path: "bytes/perm.md", content: permMD, perm: 0o640},
			editFile{path: "bytes/real/linked.md", content: linkedMD},
		)
	}

	return files, nil
}

// generateEdit は dir（generated/edit/）の中身を消して作り直す。
func generateEdit(dir string) error {
	// **消す前に、作るものをすべてそろえる**（写しの元が読めないときに、中身を消したまま止まらない）。
	files, err := editFiles(dir)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("生成先を作れない: %w", err)
	}

	if err := clearDir(dir); err != nil {
		return err
	}

	fmt.Printf("%-28s %8s  %s\n", "ファイル", "バイト", "")

	for _, file := range files {
		path := filepath.Join(dir, filepath.FromSlash(file.path))
		if err := writeEditFile(path, file); err != nil {
			return err
		}

		note := ""
		if file.readOnly {
			note = "読み取り専用"
		}
		if file.perm != 0 {
			note = fmt.Sprintf("権限 %#o", file.perm)
		}
		fmt.Printf("%-28s %8d  %s\n", file.path, len(file.content), note)
	}

	if runtime.GOOS == "linux" {
		links := []struct{ path, target string }{
			{"bytes/link.md", "real/linked.md"}, // E2E-385 の手順 6〜8
			{"png/link.png", "real/target.png"}, // E2E-424 の手順 6（4.119.0）
		}

		for _, l := range links {
			link := filepath.Join(dir, filepath.FromSlash(l.path))
			if err := os.Symlink(l.target, link); err != nil {
				return fmt.Errorf("シンボリックリンクを作れない (%s): %w", link, err)
			}
			fmt.Printf("%-28s %8s  %s\n", l.path, "-", "-> "+l.target)
		}
	}

	// フォルダを指すリンク（E2E-221, E2E-424。W1 はジャンクション。editlinks.go）。**指す先を作り終えてから作る。**
	if err := makeDirLinks(dir); err != nil {
		return err
	}

	fmt.Printf("\n生成先: %s\n", dir)

	return nil
}

// writeEditFile は 1 つのファイルを書き、権限を整える。
func writeEditFile(path string, file editFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("ディレクトリを作れない (%s): %w", filepath.Dir(path), err)
	}

	if err := os.WriteFile(path, []byte(file.content), 0o644); err != nil {
		return fmt.Errorf("作成できない (%s): %w", path, err)
	}

	switch {
	case file.readOnly:
		// Windows では書き込みのビットを落とすと読み取り専用の属性が付く（os.Chmod）。
		if err := os.Chmod(path, 0o444); err != nil {
			return fmt.Errorf("読み取り専用にできない (%s): %w", path, err)
		}
	case file.perm != 0:
		if err := os.Chmod(path, file.perm); err != nil {
			return fmt.Errorf("権限を変えられない (%s): %w", path, err)
		}
	}

	return nil
}

// clearDir は dir の中身を消す。dir そのものは残す。
func clearDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("生成先を読めない: %w", err)
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if err := removeAll(path); err != nil {
			return err
		}
	}

	return nil
}

// removeAll は、読み取り専用のファイルと書き込めなくしたディレクトリを戻してから path を消す。
//
// **中のリンクを、ほかのものより先に、リンクだけ消す**（removeLinks）。フォルダを指すリンク（linkdir・worklink）を
// 残したまま消し始めると、リンクの先の中身まで消しかねない（E2E-012）。
func removeAll(path string) error {
	// 権限を戻すのが先——書き込めなくしたディレクトリ（locked/）の中は、戻すまで消せない。makeWritable はリンクを
	// たどらず、リンクそのものの属性も変えない。
	if err := makeWritable(path); err != nil {
		return err
	}

	if err := removeLinks(path); err != nil {
		return err
	}

	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("削除できない (%s): %w", path, err)
	}

	return nil
}

// makeWritable は root 以下のディレクトリを 0755、ファイルを 0644 に戻す。root が無ければ何もしない。
//
// **ディレクトリは中を読む前に戻す**（WalkDir は中を読む前にディレクトリそのものを渡す）。読めなく
// なっていても戻してから降りられる。**リンク（シンボリックリンクとジャンクション）はたどらない**——リンク先の
// 実体は、同じ木の中にあれば、そちらを通るときに戻す。
func makeWritable(root string) error {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}

		switch {
		case isLink(d):
			return nil
		case d.IsDir():
			return os.Chmod(path, 0o755)
		default:
			return os.Chmod(path, 0o644)
		}
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("権限を戻せない (%s): %w", root, err)
	}

	return nil
}
