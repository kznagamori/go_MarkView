// Package pngsave は図の PNG 保存（FR-123）の判断を担う（IMP-185, IMP-186）。
//
// 画面が作った PNG の確かめ（Check）と、保存の名前（ValidKind / DefaultName / EnsureExt）と、
// 書き込み方の判断（Plan）を置く。**判断を desktop に置かず、ここに置く**——desktop のテストは Wails を
// 引き込み、単体テストの対象にならない（IMP-012, UT-002）。書き込みそのものは internal/document の
// Replace / Create（IMP-107）が行い、保存ダイアログと base64 の復号は desktop/png.go（IMP-197）が行う。
//
// 標準ライブラリだけを使う。
package pngsave

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/png" // DecodeConfig に PNG を読ませる（IMP-185）
)

// MaxSide は一辺の上限（px）。WebView が作れる画像の一辺
// （実現性検討の試作で、W1 も WebKitGTK も 65,535 × 100 を作れた。IMP-185）。
const MaxSide = 65535

// MaxPixels は面積の上限（画素）。メモリの目標（NFR-020）に収まる大きさとする（FR-123）。
// 値は目安。実装の初めに W1 と CI のランナー（Linux）で測って決め、この定数を置き換える
// （そのときは FR-123 の目安・手動テストの確認内容・UT-821 のケース 6・7・9 も同じ変更で直す。IMP-185）。
const MaxPixels int64 = 1 << 26 // 67,108,864 画素（画素だけで約 256 MB）

// MaxPNGBytes は受け取る PNG の大きさの上限（バイト）。無圧縮の RGBA（1 画素 4 バイト）に、
// 圧縮の区切りとチャンクの分の余裕（1/64）と、行ごとのフィルタの 1 バイト（最大 MaxSide 行）と 1 MiB を
// 足したもの（IMP-185）。
const MaxPNGBytes = MaxPixels*4 + MaxPixels*4/64 + MaxSide + 1<<20 // 273,743,871 バイト（約 261 MB）

// MaxBase64Len は MaxPNGBytes を base64 にした長さ。desktop は復号の前に data の長さをこれと比べる（IMP-197）。
const MaxBase64Len = (MaxPNGBytes + 2) / 3 * 4 // 364,991,828 バイト（約 348 MB）

var (
	// ErrInvalid は PNG でないこと（署名が違う・IHDR を読めない）を表す（IMP-185。png-invalid。IMP-315）。
	ErrInvalid = errors.New("not a valid PNG")
	// ErrTooLarge は一辺か面積が上限を超えることを表す（IMP-185。ErrInvalid と同じ png-invalid。IMP-315）。
	ErrTooLarge = errors.New("image too large")
)

// Check は data が PNG であり、上限を超えないことを確かめ、幅と高さを返す（IMP-185）。
//
// 確かめる順: (1) 先頭 8 バイトが PNG の署名、(2) IHDR を読み形式が png であること、(3) 幅と高さが
// MaxSide 以下、(4) 幅 × 高さが MaxPixels 以下。(1)(2) の失敗は ErrInvalid、(3)(4) は ErrTooLarge。
// **画素は復号しない**（大きな画像で Go 側のメモリを使わない。NFR-020）。
//
// 上限の値の正はこの定数である。フロントエンドも同じ上限で倍率を淡色にする（IMP-254）が、
// **境界で受け取った値を信じず、ここでもう一度確かめる**（IMP-300）。
func Check(data []byte) (width, height int, err error) {
	// (1) 署名。DecodeConfig は登録した形式を署名で選ぶため、ここで png 以外を先に落とす。
	if !bytes.HasPrefix(data, pngSignature) {
		return 0, 0, ErrInvalid
	}

	// (2) IHDR を読む。**image.Decode を使わない**——画素まで復号し、上限ちょうどの画像で
	// 約 256 MB を Go 側で使う（UT-821 ケース 8）。DecodeConfig は IHDR とその CRC だけを読む。
	// 幅か高さが 0 の IHDR は image/png がここで誤りにする（ケース 10）。
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if format != "png" {
		return 0, 0, ErrInvalid
	}

	// (3) 一辺と (4) 面積。**どちらも比べる**——一辺だけでは、どちらの辺も上限の内で面積が
	// 超える画像（65,535 × 1,025）を通す（ケース 6）。上限ちょうどは受け付ける（ケース 7）。
	w, h := cfg.Width, cfg.Height
	if w > MaxSide || h > MaxSide {
		return 0, 0, fmt.Errorf("%w: %d x %d", ErrTooLarge, w, h)
	}
	if int64(w)*int64(h) > MaxPixels {
		return 0, 0, fmt.Errorf("%w: %d x %d", ErrTooLarge, w, h)
	}
	return w, h, nil
}

// pngSignature は PNG の先頭 8 バイト（IMP-185）。
var pngSignature = []byte("\x89PNG\r\n\x1a\n")
