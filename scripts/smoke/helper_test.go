package main

import (
	"strings"
	"testing"
)

// expectExactly は判定の結果を見る（expectFailures に、件数の確かめを足したもの）。want が空なら合格（0 件）、そうでなければ **want のどの断片もどれかの失敗に
// 含まれ、失敗の件数が want と同じ**であることを確かめる。件数まで見るのは、別の原因で落ちているのに通ることと、
// 同じ原因を 2 度数えることの両方を見つけるためである（4.133.0 の検査のテストが使う）。
func expectExactly(t *testing.T, got, want []string) {
	t.Helper()

	joined := strings.Join(got, "\n")

	if len(want) == 0 {
		if len(got) != 0 {
			t.Fatalf("合格を期待したが失敗した:\n%s", joined)
		}

		return
	}

	if len(got) != len(want) {
		t.Errorf("失敗は %d 件を期待したが %d 件:\n%s", len(want), len(got), joined)
	}

	for _, fragment := range want {
		if !strings.Contains(joined, fragment) {
			t.Errorf("失敗に %q が含まれない:\n%s", fragment, joined)
		}
	}
}
