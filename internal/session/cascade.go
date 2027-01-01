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

// CascadeShift は、steps 段目のウィンドウを、中央から右下へずらす量を返す（UI-011。4.196.0）。step は 1 段の大きさ、
// marginX / marginY は中央に置いたときの作業領域の左上からの余白（単位はどれも同じ）。
//
// **縦と横を別々に数え、はみ出す向きだけ 1 段目に戻る。** 片方がはみ出したら中央へ戻すと、続けて開いた 3 つ目から後が、
// すべて元のウィンドウに重なる（フル HD・表示スケール 100 % では縦に 2 段、125 % では縦に 1 段も入らない）。
func CascadeShift(steps, step, marginX, marginY int) (x, y int) {
	return shiftAlong(steps, step, marginX), shiftAlong(steps, step, marginY)
}

// shiftAlong は 1 つの向きにずらす量を返す。1 段も入らなければ 0。
//
// 中央に置いたときは、右と下にも同じだけの余白がある。ずらす量がそれを超えると、はみ出す。
func shiftAlong(steps, step, margin int) int {
	if steps <= 0 || step <= 0 || margin < step {
		return 0
	}
	return ((steps-1)%(margin/step) + 1) * step
}
