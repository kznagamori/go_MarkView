// jscheck は、frontend/js/ のソースを文字として読み、次の 3 つを検査する（BR-052）。
//
//		go run ./scripts/jscheck
//
//	  - **使われていない UI 文言**: strings.js の S の項目のうち、どこからも参照されて
//	    いないものが無いこと（IMP-290）。文言だけを用意して使う処理を書き忘れる形を
//	    機械で見つける（docs/bugs/2026-12-13-bug-044-open-anyway-rendering-label.md）。
//	  - **Tab キーの判定の場所**: event.key を "Tab" と比べている所が util.js の isTabKey の
//	    1 か所だけであること（IMP-244, NFR-061）。WebKitGTK は Shift+Tab の key を
//	    "Unidentified" で届けるため、key だけの判定は Linux で働かない
//	    （docs/bugs/2026-12-13-bug-052-shift-tab-key-webkitgtk.md）。
//	  - **CSS の変数を書く所**: style.setProperty に `--` で始まる名前を渡している所の一覧が、
//	    cssvars.go の一覧と一致すること（NFR-012, IMP-246）。本文の祖先に書いた変数は、書くたびに
//	    本文の全体を計算し直させる
//	    （docs/bugs/2026-12-26-bug-121-first-resize-style-recalc.md）。
//
// 違反があれば一覧を出し、終了コード 1 で終わる。CI が毎回実行する。
//
// **どの検査も「違反が無い」と言い続けることで壊れる**（UT-002 の NOTE）。strings.js や
// util.js の書き方が変わって何も拾えなくなったときは、違反が 0 件でも失敗にする
// （errNoStrings / errNoTabKey / errNoTabCode。CSS の変数は、一覧の行が残ることで分かる）。
// 判定そのものには単体テストがある（UT-830）。
//
// Node.js も JavaScript の構文解析器も使わない（BR-001）。字句に分けるだけで足りる
// （lexer.go）。
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// defaultDir は既定の探索先。リポジトリのルートから実行する前提とする。
const defaultDir = "frontend/js"

// file は検査に渡すソース 1 つ。name は frontend/js/ からの相対パス（`/` 区切り）。
type file struct {
	name string
	src  string
}

// finding は違反 1 件。
type finding struct {
	file string
	line int
	text string // 使われていない文言の名前、または Tab と比べている行・CSS の変数を書いている行
}

func main() {
	if err := run(defaultDir, cssVars); err != nil {
		fmt.Fprintln(os.Stderr, "jscheck:", err)
		os.Exit(1)
	}
}

// run は 3 つの検査を**どれも**行い、まとめて報告する。1 つで止めると、直してから
// ほかの違反に気づくことになる。vars は、CSS の変数を書いてよい所の一覧。
func run(dir string, vars []cssVar) error {
	files, err := readFiles(dir)
	if err != nil {
		return err
	}
	fmt.Printf("%s の .js: %d 件\n", dir, len(files))

	unused, unusedErr := unusedStrings(files)
	tabs, tabErr := tabKeyUses(files)
	extra, missing, varErr := cssVarWrites(files, vars)

	var b strings.Builder
	if len(unused) > 0 {
		fmt.Fprintf(&b, "どこからも使われていない UI 文言が %d 件ある。使う処理の書き忘れでなければ消すこと（BR-052, IMP-290）\n", len(unused))
		for _, f := range unused {
			fmt.Fprintf(&b, "  %s/%s:%d: S.%s\n", dir, f.file, f.line, f.text)
		}
	}
	if unusedErr != nil {
		fmt.Fprintf(&b, "UI 文言を検査できない: %v\n", unusedErr)
	}
	if len(tabs) > 0 {
		fmt.Fprintf(&b, "\"Tab\" との比較が util.js の isTabKey の外に %d 件ある。isTabKey(event) を使うこと（BR-052, IMP-244）\n", len(tabs))
		for _, f := range tabs {
			fmt.Fprintf(&b, "  %s/%s:%d: %s\n", dir, f.file, f.line, f.text)
		}
	}
	if tabErr != nil {
		fmt.Fprintf(&b, "Tab の判定を検査できない: %v\n", tabErr)
	}
	if len(extra) > 0 {
		fmt.Fprintf(&b, "CSS の変数を書く所が %d か所増えている。書く相手が使う要素に限られているか、inherits: false の変数かを確かめ、理由と一緒に scripts/jscheck/cssvars.go の一覧へ足すこと（BR-052, IMP-246）\n", len(extra))
		for _, f := range extra {
			fmt.Fprintf(&b, "  %s/%s:%d: %s\n", dir, f.file, f.line, f.text)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(&b, "scripts/jscheck/cssvars.go の一覧に、書いている所の無い行が %d 件ある。消すこと（BR-052）\n", len(missing))
		for _, v := range missing {
			fmt.Fprintf(&b, "  %s: %s\n", v.file, v.name)
		}
	}
	if varErr != nil {
		fmt.Fprintf(&b, "CSS の変数を書く所を検査できない: %v\n", varErr)
	}

	if b.Len() > 0 {
		return errors.New(strings.TrimRight(b.String(), "\n"))
	}
	fmt.Println("使われていない UI 文言なし。Tab の判定は isTabKey だけ。CSS の変数を書く所は一覧のとおり。OK")
	return nil
}

// readFiles は dir の下の .js をすべて読む。同梱資産（frontend/vendor/）は含まない。
func readFiles(dir string) ([]file, error) {
	var files []file
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".js") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		files = append(files, file{name: filepath.ToSlash(rel), src: string(data)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// findFile は名前の一致するファイルを返す。無ければ nil。
func findFile(files []file, name string) *file {
	for i := range files {
		if files[i].name == name {
			return &files[i]
		}
	}
	return nil
}
