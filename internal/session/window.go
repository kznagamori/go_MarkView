package session

// ウィンドウの最小の大きさ（UI-011）。**config.MinWindowW / MinWindowH（IMP-153）と同じ値を、ここにも
// 持つ**——session は config に依存できない（internal/ 同士の依存は 2 系統に限る。IMP-012）。
// 値を変えるときは両方を見る（IMP-193）。
const (
	minWindowW = 640
	minWindowH = 480
)

// FitWindow は、ウィンドウの幅と高さを、それぞれ画面の 90 % 以下に縮めて返す（UI-011, IMP-193。
// BUG-035。4.105.0）。90 % は切り捨てで求める。縮めた結果が最小（640 × 480。UI-011）を下回るなら
// 最小とする。広げはしない。画面の幅か高さが 0 以下なら、受け取った大きさをそのまま返す。
//
// **0 の画面は「大きさが取れなかった」とみなす。** Wails は情報を得られなかったモニタを 0 の
// Screen{} で返す。0 の画面に合わせると、最小まで縮めてしまう（BUG-035 の 5.2）。
//
// 画面の大きさを得て結果を当てるのは desktop/lifecycle.go の onStartup である（IMP-012）。
func FitWindow(w, h, screenW, screenH int) (int, int) {
	if screenW <= 0 || screenH <= 0 {
		return w, h
	}

	return fitSide(w, screenW, minWindowW), fitSide(h, screenH, minWindowH)
}

// fitSide は 1 辺を、画面の 90 %（切り捨て）と最小の大きい方まで縮める。それより小さければそのまま
// 返す——最小を下回る画面でも、受け取った大きさより広げない。
func fitSide(size, screen, minimum int) int {
	limit := max(screen*9/10, minimum)
	if size > limit {
		return limit
	}

	return size
}
