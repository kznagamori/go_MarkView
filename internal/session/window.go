package session

// FitWindow は、ウィンドウの幅と高さを、それぞれ画面の 90 % 以下に縮めて返す（UI-011, IMP-193。
// BUG-035。4.105.0）。90 % は切り捨てで求める。縮めた結果が最小（640 × 480。UI-011）を下回るなら
// 最小とする。広げはしない。画面の幅か高さが 0 以下なら、受け取った大きさをそのまま返す。
//
// 画面の大きさを得て結果を当てるのは desktop/lifecycle.go の onStartup である（IMP-012）。
//
// TODO(v1.2.0): 未実装（rc.3 のテストの先行実装で置いたスタブ）。
func FitWindow(w, h, screenW, screenH int) (int, int) {
	return 0, 0
}
