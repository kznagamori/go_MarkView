package main

// editgithub.go — generated/edit/github-view.md（E2E-012 の表。FR-072。G24 の E2E-441 / E2E-442。4.133.0）。
//
// `GitHub view` を入れる・切るで変わるもの（文字色・並べ替え・図・Front Matter）と、変わらないもの（編集モード・
// 原寸表示・折りたたみ）を 1 つの文書で見る。**節の番号は手動テストの手順が参照する。並べ替えない。**

// githubViewMD は github-view.md を返す。LF。
//
//   - 1 行目から YAML の Front Matter（2 キー）
//   - 1 節の段落は、`飾りの無い文字`・赤の span・<del> を、この順に 1 つずつ含む（E2E-442 の手順 5 が選ぶ）
//   - 2 節の表の Qty は上から 5 / 3 / 8 / 2。**昇順とも降順とも違う並びにする**——初めから降順だと、
//     `GitHub view` の間に並べ替えが解けたかを見分けられない（E2E-442 の確認内容 1・2・37。4.134.0）
//   - 4 節の図は本文の幅（`GitHub view` の 1012 px も）を超える幅にする（原寸表示のボタンが出る）
//   - **puml-word と wave-word は、5 節と 6 節の図の中の 1 か所だけに書く。説明の文には書かない**（E2E-442 の
//     手順 2 が検索の件数を見る。4.134.0）。E2E-442 の手順 4 は puml-word を puml-changed に書き換える
//   - 6 節の原文は 3 行以上（E2E-441 の手順 13 が行ごとの番号を見る）
//   - 8 節の画像は testdata/e2e/docs/img/sample.png（1600 x 300）
func githubViewMD() string {
	return backtickFence(`---
title: GitHub view
tags: [github, view]
---

# GitHub view の検証用の文書

## 1. 文字色と取り消し線

この段落は、飾りの無い文字と、<span style="color: #d1242f">赤い文字</span>と、<del>消した文字</del>を含みます。

## 2. 表

| Name | Qty |
| --- | --- |
| apple | 5 |
| banana | 3 |
| cherry | 8 |
| date | 2 |

## 3. タスク

- [ ] 1 つ目のタスク
- [ ] 2 つ目のタスク

## 4. 横に広い Mermaid の図

本来の幅が本文の幅を超えるため、縮小表示になります。

~~~mermaid
flowchart LR
  A[ファイルを開く] --> B[文字コードを確かめる] --> C[Markdown を変換する] --> D[図を描く]
  D --> E[本文を表示する] --> F[行番号を置く] --> G[見出しを並べる] --> H[ツリーを読む]
~~~

## 5. PlantUML の図

シーケンス図です。

~~~plantuml
@startuml
participant Reader
participant MarkView
Reader -> MarkView : puml-word
MarkView --> Reader : shown
@enduml
~~~

## 6. WaveDrom の波形

2 つの信号を持つ波形です。

~~~wavedrom
{ signal: [
  { name: 'clk', wave: 'p.....' },
  { name: 'wave-word', wave: '0.1.0.' }
] }
~~~

## 7. コードブロック

~~~go
func main() {
	fmt.Println("hello")
}
~~~

## 8. 画像

![横長のサンプル画像](../../docs/img/sample.png)

## 9. 折りたたみ

<details><summary>折りたたみの見出し</summary>

折りたたみの中の段落です。

</details>

## 10. スクロールのための本文

`) + filler("github-view", 40)
}
