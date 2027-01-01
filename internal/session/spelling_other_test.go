//go:build !windows

package session

import (
	"path/filepath"
	"testing"
)

// TestActualPath_Linux は、Linux では渡されたパスをそのまま返すことを検証する
// （UT-832 のケース 14。根拠: FR-012, FR-030, FR-031, FR-050 / IMP-025, IMP-191）。
//
// Linux は大文字と小文字を区別する（IMP-025）。似た綴りの別のファイルへ変えない。
func TestActualPath_Linux(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "A.md"))
	touch(t, filepath.Join(dir, "a.md"))
	touch(t, filepath.Join(dir, "README.md"))

	for _, name := range []string{"A.md", "a.md", "readme.md", "none.md"} {
		in := filepath.Join(dir, name)
		if got := ActualPath(in); got != in {
			t.Errorf("ActualPath(%q) = %q。そのまま返すはず", in, got)
		}
	}
}
