//go:build !windows

package desktop

import "context"

// cascadeWindow は何もしない（UI-011, IMP-193。4.186.0）。Linux では、ウィンドウの並べ方を OS に任せる（利用者の判断。
// Wayland では、アプリケーションが自分の位置を決められない）。
func (a *App) cascadeWindow(context.Context) {}
