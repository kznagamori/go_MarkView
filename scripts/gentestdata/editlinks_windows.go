package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// makeDirLink は dir の下に、同じ dir の下の l.target を指すジャンクションを作る。
//
// **シンボリックリンクにしない**——Windows では、作るのに管理者の権限か開発者モードが要る。ジャンクションは
// どちらも要らない。標準ライブラリに作る関数が無いため、cmd の組み込みの mklink を使う。指す先は絶対パスで
// 書かれる（相対パスを渡しても mklink が絶対パスにする）。
func makeDirLink(dir string, l dirLink) error {
	link, err := filepath.Abs(filepath.Join(dir, l.name))
	if err != nil {
		return err
	}

	target, err := filepath.Abs(filepath.Join(dir, l.target))
	if err != nil {
		return err
	}

	// 引用符を自分で付ける（Go の既定の組み立ては、空白の無いパスに引用符を付けず、& などが cmd に解かれる）。
	cmd := exec.Command("cmd")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: fmt.Sprintf(`cmd /c mklink /J "%s" "%s"`, link, target)}

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("mklink: %w: %s", err, strings.TrimSpace(string(out)))
	}

	return nil
}
