package mdfile

import (
	"io/fs"
	"testing"
	"time"
)

// modeInfo は Mode() だけを決めた fs.FileInfo である（UT-105 のケース 15・16）。
//
// **実ファイルを作らずに値で見る。** ModeIrregular のファイル（OneDrive のクラウドのファイルなど）は、
// CI の Linux でも Windows でも作れない。NotFile が見るのは Mode() だけである（IMP-105）。
type modeInfo fs.FileMode

func (m modeInfo) Name() string       { return "x.md" }
func (m modeInfo) Size() int64        { return 0 }
func (m modeInfo) Mode() fs.FileMode  { return fs.FileMode(m) }
func (m modeInfo) ModTime() time.Time { return time.Time{} }
func (m modeInfo) IsDir() bool        { return fs.FileMode(m).IsDir() }
func (m modeInfo) Sys() any           { return nil }

// TestNotFile はファイルとして扱えるかの判定を検証する
// （UT-105 のケース 15・16。根拠: FR-010, FR-031, FR-090, AR-041 / IMP-105, IMP-102, IMP-107, IMP-161,
// IMP-171, IMP-135。BUG-034）。
//
// **ケース 16 の ModeIrregular が要である。** Mode().IsRegular() で判定すると ModeIrregular を
// ファイルとして扱わず、OneDrive のクラウドのファイルを、開けるのに書き換えられず（IMP-107）、
// 埋め込み画像としては 404 になる（IMP-161）。**ケース 15 だけなら「IsRegular でなければ拒む」実装も
// 通る。** ファイルとして扱わないものを先に置く（UT-013）。
func TestNotFile(t *testing.T) {
	tests := []struct {
		name string
		mode fs.FileMode
		want bool
	}{
		// ケース 15: ファイルとして扱わない（読み込み・書き込み・配信・エディタに渡す文書の検査が拒み、
		// ツリーの判定が種類なしとする）。
		{"15 ディレクトリ", fs.ModeDir | 0o755, true},
		{"15 名前付きパイプ", fs.ModeNamedPipe | 0o644, true},
		{"15 デバイス", fs.ModeDevice | 0o644, true},
		{"15 キャラクタデバイス", fs.ModeDevice | fs.ModeCharDevice | 0o644, true},
		{"15 ソケット", fs.ModeSocket | 0o644, true},

		// ケース 16: ファイルとして扱う（BUG-034。4.105.0）。
		{"16 通常のファイル", 0o644, false},
		{"16 ModeIrregular（OneDrive のクラウドのファイル）", fs.ModeIrregular, false},
		{"16 ModeIrregular に権限 0o444", fs.ModeIrregular | 0o444, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NotFile(modeInfo(tt.mode)); got != tt.want {
				t.Errorf("NotFile(Mode() = %v) = %v, want %v", tt.mode, got, tt.want)
			}
		})
	}
}
