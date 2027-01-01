package pngsave

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"testing"
)

// pngSig は PNG の署名（8 バイト）。
var pngSig = []byte("\x89PNG\r\n\x1a\n")

// chunk は PNG のチャンク（長さ・種類・中身・CRC）を組み立てる。crcDelta を 0 以外にすると CRC を違える。
func chunk(typ string, data []byte, crcDelta uint32) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint32(len(data)))
	b.WriteString(typ)
	b.Write(data)
	crc := crc32.NewIEEE()
	crc.Write([]byte(typ))
	crc.Write(data)
	_ = binary.Write(&b, binary.BigEndian, crc.Sum32()+crcDelta)
	return b.Bytes()
}

// ihdr は IHDR の中身（13 バイト）を返す。ビット深度 8・色の種類 6（RGBA）・圧縮 0・フィルタ 0・インタレースなし。
func ihdr(w, h uint32) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, w)
	_ = binary.Write(&b, binary.BigEndian, h)
	b.Write([]byte{8, 6, 0, 0, 0})
	return b.Bytes()
}

// pngHead は署名と、CRC の正しい IHDR だけの PNG を返す（画素のデータを持たない）。
// Check は IHDR だけを読むため、大きな幅と高さでも小さなバイト列で足りる（IMP-185）。
func pngHead(w, h uint32) []byte {
	return append(append([]byte{}, pngSig...), chunk("IHDR", ihdr(w, h), 0)...)
}

// TestCheck_Rejects は、PNG でないもの・上限を超えるものを拒むことを検証する
// （UT-821 のケース 1〜6・10。根拠: FR-123, UI-058, NFR-020, NFR-030 / IMP-185）。
//
// **拒むケースを先に書く**（UT-013）。上限はリテラルで書く（MaxSide = 65,535、MaxPixels = 67,108,864。UT-031）。
// **MaxPixels を測って変えたら、ケース 6・7・9 の値も同じ変更で直す**（NFR-071。IMP-185）。
func TestCheck_Rejects(t *testing.T) {
	badSig := append([]byte{}, pngSig...)
	badSig[7] ^= 0xff

	tests := []struct {
		name string
		data []byte
		want error
	}{
		// ケース 1・2・3: 署名
		{"1 空のバイト列", []byte{}, ErrInvalid},
		{"1 署名の 7 バイトだけ", pngSig[:7], ErrInvalid},
		{"2 署名の最後の 1 バイトが違う", append(badSig, chunk("IHDR", ihdr(1, 1), 0)...), ErrInvalid},
		{"3 JPEG", []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00"), ErrInvalid},
		// ケース 4: IHDR が無い / CRC が違う（IHDR の前に補助チャンクを置いた入力は使わない——image/png は読み飛ばす）
		{"4 署名の直後に IDAT", append(append([]byte{}, pngSig...), chunk("IDAT", []byte{0x78, 0x9c, 0x03, 0x00}, 0)...), ErrInvalid},
		{"4 IHDR の CRC が違う", append(append([]byte{}, pngSig...), chunk("IHDR", ihdr(1, 1), 1)...), ErrInvalid},
		// ケース 5: 一辺の上限（65,535）
		{"5 65,536 × 1", pngHead(65536, 1), ErrTooLarge},
		{"5 1 × 65,536", pngHead(1, 65536), ErrTooLarge},
		// ケース 6: 面積の上限（67,108,864）。2 つ目はどちらの辺も上限の内で、面積だけが超える
		{"6 8,192 × 8,193（67,117,056 画素）", pngHead(8192, 8193), ErrTooLarge},
		{"6 65,535 × 1,025（67,173,375 画素）", pngHead(65535, 1025), ErrTooLarge},
		// ケース 10: 幅か高さが 0（image/png が IHDR を読む段階で誤りにする。ErrTooLarge ではない。4.120.0）
		{"10 0 × 1", pngHead(0, 1), ErrInvalid},
		{"10 1 × 0", pngHead(1, 0), ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h, err := Check(tt.data)
			if !errors.Is(err, tt.want) {
				t.Errorf("Check = (%d, %d, %v), want %v", w, h, err, tt.want)
			}
		})
	}
}

// TestCheck_Accepts は、上限の内の PNG の幅と高さを返すことを検証する（UT-821 のケース 7・8）。
//
// **ケース 7 は面積の上限ちょうどを受け付ける**（ケース 6 と対で、面積の上限の両側）。**ケース 8 を欠くと、
// image.Decode で画素まで復号する実装が通る**——上限ちょうどの画像で、画素だけで約 256 MB を Go 側で使う（NFR-020）。
func TestCheck_Accepts(t *testing.T) {
	// ケース 8: IHDR の後ろに、復号できない画素のデータ（中身の乱れた IDAT）を続ける
	broken := append(pngHead(8192, 8192), chunk("IDAT", []byte("this is not zlib data at all"), 0)...)
	broken = append(broken, chunk("IEND", nil, 0)...)

	tests := []struct {
		name         string
		data         []byte
		wantW, wantH int
	}{
		{"7 8,192 × 8,192（67,108,864 画素。ちょうど上限）", pngHead(8192, 8192), 8192, 8192},
		{"7 65,535 × 1,024（67,107,840 画素）", pngHead(65535, 1024), 65535, 1024},
		{"7 1 × 1", pngHead(1, 1), 1, 1},
		{"8 画素を復号しない", broken, 8192, 8192},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h, err := Check(tt.data)
			if err != nil || w != tt.wantW || h != tt.wantH {
				t.Errorf("Check = (%d, %d, %v), want (%d, %d, nil)", w, h, err, tt.wantW, tt.wantH)
			}
		})
	}
}

// TestLimits は、受け取る PNG と base64 の長さの上限の値を検証する（UT-821 のケース 9。IMP-185, IMP-197）。
//
// desktop は復号の前に base64 の長さを MaxBase64Len と比べる（復号に使うメモリを縛る。NFR-020）。
// 値はリテラルで書く（UT-031）。
func TestLimits(t *testing.T) {
	if MaxSide != 65535 {
		t.Errorf("MaxSide = %d, want 65535", MaxSide)
	}
	if MaxPixels != 67108864 {
		t.Errorf("MaxPixels = %d, want 67108864", MaxPixels)
	}
	if MaxPNGBytes != 273743871 {
		t.Errorf("MaxPNGBytes = %d, want 273743871", MaxPNGBytes)
	}
	if MaxBase64Len != 364991828 {
		t.Errorf("MaxBase64Len = %d, want 364991828", MaxBase64Len)
	}
}
