package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// 検査のページのファイルが、サーバーに届いたかの切り分け（BR-054, UT-819 のケース 20〜27。BUG-080）。
//
// **ページのファイルを 1 つ読めなかっただけで、描画の検査は別の形で落ちる。** components.css が読めないと、Mermaid の
// ツールチップの位置を決める規則が当たらず、「画面の枠が 6 px はみ出している」（BUG-057）と出た。原因は資産ではなく、
// Windows が一時ポートを割り当てられず、ブラウザがサーバーにつながらなかったことだった。
//
// **やり直すのは、ブラウザが読めなかったファイルが、サーバーに届いていない（または送り切れていない）ときだけ**とする。
// サーバーが 404 を返したもの・最後まで送ったものは、資産かページの問題なのでやり直さない——やり直すと、足りない資産や
// 壊れた資産を、通るまで回して隠す。

// passAttempts は 1 部を試す回数の上限（1 回目を含む）。
const passAttempts = 3

// delivery は 1 つのファイルの応答の結果。**届いただけで、まだ送り終えていないものは zero value**。
type delivery struct {
	status int
	err    error // 応答を書いている途中の失敗（相手が切ったなど）
}

// deliveryLog はサーバーに届いた要求の控え。**鍵は要求に書かれたままのパス**（エスケープした形。ページが知らせる URL と
// 同じ形で比べる）。
type deliveryLog struct {
	mu     sync.Mutex
	byPath map[string]delivery
}

// arrived は要求が届いたことを控える。**送り終えるのを待たずに控える**——ブラウザは、サーバーが処理を終えるより先に
// 失敗を知らせてくることがある。
func (l *deliveryLog) arrived(path string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.byPath == nil {
		l.byPath = map[string]delivery{}
	}
	if _, ok := l.byPath[path]; !ok {
		l.byPath[path] = delivery{}
	}
}

// finished は応答の結果を控える。**1 度でも送り切っていれば、後の失敗で上書きしない。**
func (l *deliveryLog) finished(path string, status int, err error) {
	l.arrived(path)

	l.mu.Lock()
	defer l.mu.Unlock()

	if old := l.byPath[path]; old.status != 0 && old.err == nil {
		return
	}
	l.byPath[path] = delivery{status: status, err: err}
}

func (l *deliveryLog) snapshot() map[string]delivery {
	l.mu.Lock()
	defer l.mu.Unlock()

	out := make(map[string]delivery, len(l.byPath))
	for path, d := range l.byPath {
		out[path] = d
	}

	return out
}

// undelivered は、ページが読めなかったファイル（lost）のうち、**サーバーに届いていないものと、送っている途中で切れた
// ものだけ**を、挙がった順に 1 つずつ返す。
func undelivered(lost []string, served map[string]delivery) []string {
	var out []string

	for _, path := range lost {
		d, ok := served[path]
		if (!ok || d.err != nil) && !slices.Contains(out, path) {
			out = append(out, path)
		}
	}

	return out
}

// passResult は 1 部を 1 回試した結果。lost が空でなければ、検査の結果は使わない。
type passResult struct {
	failures int
	lost     []string
	err      error
}

// retryPass は 1 部を試し、失敗の件数を返す。**ファイルがサーバーに届かなかったときだけやり直す**（passAttempts 回まで）。
//
// やり直したことは必ず出す。黙ってやり直すと、届かないことが増えても誰も気づかない。
func retryPass(once func() passResult) (int, error) {
	for attempt := 1; ; attempt++ {
		got := once()
		if got.err != nil {
			return 0, got.err
		}
		if len(got.lost) == 0 {
			return got.failures, nil
		}

		names := strings.Join(got.lost, "、")
		if attempt == passAttempts {
			fmt.Printf("FAILED\n  - 検査のページのファイルが、%d 回ともサーバーに届かなかった: %s\n", passAttempts, names)
			fmt.Println("    （資産の問題ではなく、ブラウザがこのパソコンの中のサーバーにつながらない。一時ポートの不足などを疑う。BUG-080）")

			return 1, nil
		}

		fmt.Printf("retry   : ファイルがサーバーに届かなかった: %s\n", names)
		fmt.Printf("          資産の問題ではないので、この部をやり直す（%d / %d 回目。BUG-080）\n\n", attempt+1, passAttempts)
	}
}

// recorder は応答の状態と、書いている途中の失敗を控える ResponseWriter。
type recorder struct {
	http.ResponseWriter
	status int
	err    error
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(data []byte) (int, error) {
	n, err := r.ResponseWriter.Write(data)
	if err != nil {
		r.err = err
	}

	return n, err //nolint:wrapcheck // 呼び出し側（net/http）へそのまま返す
}
