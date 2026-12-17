package main

// 検査のページのファイルがサーバーに届かなかったときの切り分けに対するテスト（UT-819 のケース 20〜27。BUG-080）。
//
// **パソコンの側の事情でブラウザがサーバーにつながらないと、資産は正しいのに描画の検査が落ちる。** そのときだけ
// やり直す。**やり直しの条件が広いと、本当に足りない資産や壊れた資産を、通るまで回して隠す**——ケース 21・22・26 が要
// である。

import (
	"errors"
	"slices"
	"testing"
)

// TestUndelivered は、読めなかったファイルのうち、サーバーに届いていないものだけを返すことを検証する
// （UT-819 のケース 20〜24。根拠: BR-054）。
func TestUndelivered(t *testing.T) {
	const css, js = "/css/components.css", "/js/lazy.js"

	tests := []struct {
		name   string
		lost   []string
		served map[string]delivery
		want   []string
	}{
		{"20 サーバーに届いていない", []string{css}, map[string]delivery{js: {status: 200}}, []string{css}},
		{"21 サーバーが 404 を返した（ファイルが無い）", []string{css}, map[string]delivery{css: {status: 404}}, nil},
		{"22 サーバーは最後まで送った（ブラウザが中身を拒んだ）", []string{js}, map[string]delivery{js: {status: 200}}, nil},
		{"22 届いたが、まだ送り終えていない", []string{js}, map[string]delivery{js: {}}, nil},
		{"23 送っている途中で切れた", []string{js}, map[string]delivery{js: {status: 200, err: errors.New("connection reset")}}, []string{js}},
		{"24 読めなかったものが無い", nil, map[string]delivery{js: {status: 200, err: errors.New("aborted")}}, nil},
		{"24 同じファイルが 2 度挙がる", []string{css, js, css}, map[string]delivery{}, []string{css, js}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := undelivered(tt.lost, tt.served); !slices.Equal(got, tt.want) {
				t.Errorf("undelivered() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestDeliveryLog は、届いた要求の控え方を検証する（UT-819 のケース 25）。**1 度でも送り切っていれば、届いたものとして
// 扱う**——ブラウザは途中でやめた要求を出し直すことがある。
func TestDeliveryLog(t *testing.T) {
	boom := errors.New("connection reset")

	var l deliveryLog
	l.arrived("/a")
	l.finished("/b", 200, nil)
	l.finished("/b", 200, boom)
	l.finished("/c", 200, boom)
	l.finished("/c", 200, nil)
	l.finished("/d", 200, boom)
	l.arrived("/d")

	got := l.snapshot()
	for path, want := range map[string]delivery{"/a": {}, "/b": {status: 200}, "/c": {status: 200}, "/d": {status: 200, err: boom}} {
		if d, ok := got[path]; !ok || d != want {
			t.Errorf("%s = %+v（あるか %v）, want %+v", path, d, ok, want)
		}
	}
}

// TestRetryPass は、届かなかったときだけやり直すことを検証する（UT-819 のケース 26・27。根拠: BR-054）。
func TestRetryPass(t *testing.T) {
	css := []string{"/css/components.css"}
	fatal := errors.New("ブラウザを起動できない")

	tests := []struct {
		name      string
		rounds    []passResult
		wantCount int
		wantCalls int
		wantErr   error
	}{
		{"26 検査が落ちても、届いていればやり直さない", []passResult{{failures: 3}, {failures: 0}}, 3, 1, nil},
		{"26 通ればそこで終わる", []passResult{{failures: 0}, {failures: 5}}, 0, 1, nil},
		{"26 1 回目だけ届かない。2 回目の結果を使う", []passResult{{lost: css}, {failures: 0}}, 0, 2, nil},
		{"26 1 回目だけ届かない。2 回目の失敗は隠さない", []passResult{{lost: css}, {failures: 2}}, 2, 2, nil},
		{"27 3 回とも届かなければ、失敗は 1 件", []passResult{{lost: css}, {lost: css}, {lost: css}, {failures: 0}}, 1, 3, nil},
		{"27 ほかのエラーはそのまま返す", []passResult{{err: fatal}, {failures: 0}}, 0, 1, fatal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			count, err := retryPass(func() passResult {
				calls++
				return tt.rounds[calls-1]
			})
			if count != tt.wantCount || calls != tt.wantCalls || !errors.Is(err, tt.wantErr) {
				t.Errorf("失敗 %d 件・%d 回・%v, want %d 件・%d 回・%v", count, calls, err, tt.wantCount, tt.wantCalls, tt.wantErr)
			}
		})
	}
}
