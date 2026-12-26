package desktop

import (
	"context"
	"math"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/kznagamori/go_MarkView/internal/session"
)

// cascadeStep は、ずらす 1 段の大きさ（論理ピクセル。UI-011）。
const cascadeStep = 32

// cascadeWindow は、中央に置いたウィンドウを、起動の引数（--cascade）の段数だけ右下へずらす（UI-011, FR-054, IMP-193。
// 4.186.0）。runtime.WindowCenter の直後に呼ぶ。**段数が 0（ふつうの起動）なら何もしない。**
//
// 余白の求め方: Wails v2.15.0 の Windows の実装は、**読む位置は画面の座標、書く位置は作業領域の左上からの座標**である。
// 作業領域を得る API は無いが、(0, 0) へ置いてから読むと作業領域の左上が分かり、中央に置いたときの位置との差が、左と上の
// 余白になる。どれも物理ピクセルなので、1 段の大きさにも画面の拡大率を掛ける。
//
// はみ出すかは session.CascadeStep が決める（IMP-012）。0 が返ったら中央へ戻す。**使った段数を控え、このウィンドウから
// 開くものは、その次の段から始める**（takeCascade）。
//
// 位置の API が落ちても起動は続ける（FR-111）。
func (a *App) cascadeWindow(ctx context.Context) {
	defer recoverQuiet()

	a.mu.Lock()
	steps := a.cascade
	a.mu.Unlock()

	if steps == 0 {
		return
	}

	centerX, centerY := runtime.WindowGetPosition(ctx)
	runtime.WindowSetPosition(ctx, 0, 0)
	left, top := runtime.WindowGetPosition(ctx)
	marginX, marginY := centerX-left, centerY-top

	step := int(math.Round(cascadeStep * screenScale(ctx)))
	used := session.CascadeStep(steps, step, marginX, marginY)
	runtime.WindowSetPosition(ctx, marginX+used*step, marginY+used*step)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.cascade, a.nextCascade = used, used
}

// screenScale は、ウィンドウを置いた画面の拡大率（物理ピクセル ÷ 論理ピクセル）を返す。求められなければ 1（IMP-193）。
//
// 画面の選び方は fitWindowToScreen と同じ（プライマリ、無ければ現在の画面。一覧と一緒にエラーが返っても使う）。
func screenScale(ctx context.Context) float64 {
	screens, _ := runtime.ScreenGetAll(ctx)
	s, ok := baseScreen(screens)
	if !ok || s.Size.Width <= 0 || s.PhysicalSize.Width <= 0 {
		return 1
	}
	return float64(s.PhysicalSize.Width) / float64(s.Size.Width)
}
