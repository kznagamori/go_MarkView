// ghcompare は、GitHub の実物のページの本文と、MarkView の `GitHub view`（FR-072）の本文を、
// 要素ごとの計算後のスタイルで比べ、違いを一覧に出す開発用の道具である（BR-055, MD-002）。
//
//	go run ./scripts/ghcompare             # 公開しているリポジトリの検証用文書を GitHub とローカルの両方で開いて比べる
//	go run ./scripts/ghcompare -url <URL>  # 比べる GitHub のページを指定する
//
// **rc を打つ前に人が動かす。CI には入れない**（GitHub の側の変化と通信の失敗で落ちるため）。
// 合否も出さない。違いは「確かめるもの」と「受け入れた違い」（MD-003 の 2 つ目の表）に分けて出す。
//
// **いまあるのは判定だけである**: 要素の対応付け（pair.go の pair）と、違いの振り分け（classify.go の
// classify）。単体テストは UT-831。判定が受け取る要素の形は element.go にある。
package main

import (
	"fmt"
	"os"
)

// TODO(v1.2.0): ブラウザの起動と GitHub への通信、違いの列挙、出力を作る（BR-055）。比べる相手の
// `GitHub view` がまだアプリに無いため、判定だけを先に書いた。残りは次のとおり。
//
//  1. 描画スモーク（scripts/smoke/browser.go）と同じく Chromium 系をヘッドレスで起動し、GitHub のページ
//     （ログインしない）と `GitHub view` の本文で同じスクリプトを動かして、要素の一覧（element.go の形の
//     JSON）を受け取る。Light と Dark の両方で行う。
//  2. 受け取った 2 つを pair に渡す。**エラーなら終了コード 1 で終わる**（違い 0 件として終わらない）。
//  3. kind が空でない対応（片方だけ・要素か文字の違い）はそのまま、kind が空の対応はスタイルの値と大きさの
//     違いを 1 つずつ、difference にして classify に渡す。次の 3 つは値が違っても見た目に出ないので、違いに
//     しない: 両側とも幅が 0 の枠の色、箇条書き（li / ul / ol）でない要素の list-style、下線の無い要素の
//     下線の位置と種類。
//     **書体（font-family）は、並びの文字列のままでは比べない**——GitHub の並びの先頭の "Mona Sans VF" は、
//     ページが書体を読み込んでおらず（@font-face が無い。2026-12-13 に公開のページの CSS で確かめた）、入れていない
//     機械では次の書体で描かれる。"Noto Sans Backtick Fix" は逆引用符だけを置き換える書体である。並びからこの 2 つを
//     除いて比べる。**そのときに DSP-024 の並びと実物をもう一度見比べる。**
//  4. classify が空を返したものを「確かめるもの」、行の名前を返したものを「受け入れた違い」として分けて出す。
func main() {
	fmt.Fprintln(os.Stderr, "ghcompare: まだ作っていない。いまあるのは判定（pair / classify。UT-831）だけである（BR-055）")
	os.Exit(1)
}
