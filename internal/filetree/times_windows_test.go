package filetree

import (
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestReadDir_CreatedWindows は Windows の作成日時を検証する（UT-309 のケース 4。根拠: FR-038, UI-034 / IMP-136。
// 4.118.0）。Windows でだけ走る。
//
// 作成日時は windows.SetFileTime で人が決めた値にし、Unix ミリ秒のリテラルと比べる（UT-031）。ReadDir は列挙の
// 情報（Win32FileAttributeData の CreationTime）から取る（IMP-136）。
func TestReadDir_CreatedWindows(t *testing.T) {
	root := mkTree(t, "a.md")
	p := filepath.Join(root, "a.md")

	name, err := windows.UTF16PtrFromString(p)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.FILE_WRITE_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("ファイルを開けない: %v", err)
	}
	ct := windows.NsecToFiletime(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano())
	err = windows.SetFileTime(h, &ct, nil, nil)
	_ = windows.CloseHandle(h)
	if err != nil {
		t.Fatalf("作成日時を設定できない: %v", err)
	}

	if got := nodeNamed(t, readDir(t, root), "a.md").Created; got != 1577836800000 {
		t.Errorf("Created = %d, want 1577836800000（2020-01-01T00:00:00Z）", got)
	}
}
