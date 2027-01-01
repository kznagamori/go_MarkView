//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

// makeDirLink は dir の下に、同じ dir の下の l.target を指すシンボリックリンクを作る（相対パスで指す）。
func makeDirLink(dir string, l dirLink) error {
	return os.Symlink(l.target, filepath.Join(dir, l.name))
}
