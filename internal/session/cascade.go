package session

import (
	"errors"
	"strconv"
)

// cascade.go は、新しいウィンドウ（FR-054）を中央から何段ずらすかの計算を持つ（UI-011, IMP-193。4.186.0）。

// MaxCascade は --cascade で受け付ける段数の上限（FR-012）。
const MaxCascade = 20

// ParseCascade は --cascade の値を 0〜MaxCascade に丸める（FR-012）。数として読めなければ 0。
//
// **int に収まらない数は「読めない」ではなく「範囲の外」とする**（端の値にする。strconv.Atoi は、ErrRange のとき
// 端の値を一緒に返す）。
func ParseCascade(value string) int {
	n, err := strconv.Atoi(value)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0
	}
	return min(max(n, 0), MaxCascade)
}

// CascadeStep は、steps 段ずらしてもウィンドウが作業領域に収まるなら steps を、はみ出すなら 0 を返す（UI-011）。
// step は 1 段の大きさ、marginX / marginY は中央に置いたときの作業領域の左上からの余白（単位はどれも同じ）。
//
// 中央に置いたときは、右と下にも同じだけの余白がある。ずらす量がそれを超えると、はみ出す。
func CascadeStep(steps, step, marginX, marginY int) int {
	if shift := steps * step; shift > marginX || shift > marginY {
		return 0
	}
	return steps
}
