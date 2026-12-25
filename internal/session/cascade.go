package session

// cascade.go は、新しいウィンドウ（FR-054）を中央から何段ずらすかの計算を持つ（UI-011, IMP-193。4.186.0）。

// MaxCascade は --cascade で受け付ける段数の上限（FR-012）。
const MaxCascade = 20

// ParseCascade は --cascade の値を 0〜MaxCascade に丸める（FR-012）。数として読めなければ 0。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-837 が赤）。
func ParseCascade(value string) int {
	return 0
}

// CascadeStep は、steps 段ずらしてもウィンドウが作業領域に収まるなら steps を、はみ出すなら 0 を返す（UI-011）。
// step は 1 段の大きさ、marginX / marginY は中央に置いたときの作業領域の左上からの余白（単位はどれも同じ）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-837 が赤）。
func CascadeStep(steps, step, marginX, marginY int) int {
	return 0
}
