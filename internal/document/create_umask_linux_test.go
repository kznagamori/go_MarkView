package document

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestCreate_Umask は、一時ファイルを 0666 で作り umask を引いた権限を残すことを検証する
// （UT-122 のケース 9。根拠: FR-123 / IMP-107。4.118.0。実現性検討の試作の発見 13）。Linux でだけ走る。
//
// **ケース 9 が要である。** os.CreateTemp で一時ファイルを作ると 0600 のまま名前が変わり、保存した PNG を同じ PC の
// ほかの利用者やプログラムが読めない。umask を 022 にしたケースだけでは「0644 に Chmod する」実装も通るため、
// 077 のケースと対で書く。
//
// **umask はプロセス全体の値である。** t.Parallel を付けず、t.Cleanup で元へ戻す（UT-017。途中で t.Fatal しても
// 戻る）。実装が syscall.Umask を呼ばない理由と同じ（IMP-107）。
func TestCreate_Umask(t *testing.T) {
	tests := []struct {
		name  string
		umask int
		want  os.FileMode
	}{
		{"umask 022", 0o022, 0o644},
		{"umask 077", 0o077, 0o600},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := syscall.Umask(tt.umask)
			t.Cleanup(func() { syscall.Umask(old) })

			p := filepath.Join(t.TempDir(), "a.png")
			if err := Create(p, []byte("x")); err != nil {
				t.Fatalf("Create がエラーを返した: %v", err)
			}
			fi, err := os.Stat(p)
			if err != nil {
				t.Fatalf("ファイルができていない: %v", err)
			}
			if got := fi.Mode().Perm(); got != tt.want {
				t.Errorf("権限ビット = %o, want %o", got, tt.want)
			}
		})
	}
}
