//go:build !windows

package session

// actualSpelling は path をそのまま返す。Linux は大文字と小文字を区別するため、開けたパスの綴りは実物と同じである
// （IMP-025）。
func actualSpelling(path string) string {
	return path
}
