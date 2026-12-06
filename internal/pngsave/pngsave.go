// Package pngsave は図の PNG 保存（FR-123）の判断を担う（IMP-185, IMP-186）。
//
// 画面が作った PNG の確かめ（Check）と、保存の名前（ValidKind / DefaultName / EnsureExt）と、
// 書き込み方の判断（Plan）を置く。**判断を desktop に置かず、ここに置く**——desktop のテストは Wails を
// 引き込み、単体テストの対象にならない（IMP-012, UT-002）。書き込みそのものは internal/document の
// Replace / Create（IMP-107）が行い、保存ダイアログと base64 の復号は desktop/png.go（IMP-197）が行う。
//
// 標準ライブラリだけを使う。
package pngsave

import "errors"

// MaxSide は一辺の上限（px）。WebView が作れる画像の一辺
// （実現性検討の試作で、W1 も WebKitGTK も 65,535 × 100 を作れた。IMP-185）。
const MaxSide = 65535

// MaxPixels は面積の上限（画素）。メモリの目標（NFR-020）に収まる大きさとする（FR-123）。
// 値は目安。実装の初めに W1 と実機の Linux で測って決め、この定数を置き換える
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
	// ErrTooLarge は一辺か面積が上限を超えることを表す（IMP-185。png-too-large。IMP-315）。
	ErrTooLarge = errors.New("image too large")
)

// Check は data が PNG であり、上限を超えないことを確かめ、幅と高さを返す（IMP-185）。
//
// 確かめる順: (1) 先頭 8 バイトが PNG の署名、(2) IHDR を読み形式が png であること、(3) 幅と高さが
// MaxSide 以下、(4) 幅 × 高さが MaxPixels 以下。(1)(2) の失敗は ErrInvalid、(3)(4) は ErrTooLarge。
// **画素は復号しない**（大きな画像で Go 側のメモリを使わない。NFR-020）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-821 が赤）。
func Check(data []byte) (width, height int, err error) {
	return 0, 0, nil
}
