//go:build !windows

package main

import "time"

// waitWindowShown は、Windows 以外では窓を見ない（E2E-104 の実行方法。4.113.0）。
//
// Linux の CI は xvfb-run の下で起動し、stopWrapped を通るためここへは来ない。DISPLAY のある開発機では、
// 窓を見ずにそのまま終了要求（SIGTERM）を出す。Linux の終了要求はシグナルであり、Go の既定の動作で
// プロセスが終わるため、Windows のように窓の準備（window_windows.go）を待つ理由が無い。
func waitWindowShown(int, time.Time, time.Time, <-chan error) windowShown {
	return windowShown{}
}
