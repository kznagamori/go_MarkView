# BUG-099: `GitHub view` の TOML の Front Matter で、裸の URL のリンクの範囲が GitHub と違う

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-099** |
| 報告日 | 2026-12-20 |
| 対象 | **`v1.2.0-rc.6` だけ**（[BUG-093](2026-12-19-bug-093-bare-url-autolink.md) の直し。仕様 4.163.0）。配布物には入っていない |
| 検出 | 仕様の横断レビュー（4.171.0）で、仕様とコードを読み合わせて見つけた |
| 環境 | どの環境でも同じ。`GitHub view` だけ |
| 関連要求 | FR-072, MD-070, MD-073, IMP-125, IMP-138 |
| 分類 | **仕様の不足。** 裸の URL の範囲を表示ごとに分けたとき、`GitHub view` でしか見せない TOML の本文の扱いを決めていなかった |
| 状態 | **直した**（2026-12-20。`v1.2.0-rc.7` の実装。仕様 4.171.0〜4.174.0）。`internal/renderer` の `barelink*.go` と `frontmattergh.go`。`https://` だけでなく、`www.`・角括弧の中・生 HTML の中の URL もそろえた（UT-227 のケース 18・21 が、直す前に赤・直した後に緑）。**rc.7 の手動テストで見る** |

---

## 1. 症状

`GitHub view` では、TOML の Front Matter を本文の文字として見せる（GitHub と同じ。MD-073）。その中の URL の後ろに空白なしで日本語が続くと、リンクの終わりが GitHub と違う。

```
+++
# 注 https://example.com/aを見る
+++
```

| | リンクになる範囲 |
| --- | --- |
| GitHub の決まり（MD-070。本文の文字で確かめたもの） | `https://example.com/aを見る` |
| MarkView の `GitHub view`（本文の中） | 同じ |
| MarkView の `GitHub view`（**TOML の中**） | `https://example.com/a` まで |

---

## 2. 原因

本文では、GitHub のほうが広い範囲を鍵付きの `span` で囲み、`GitHub view` の間だけ範囲を広げる（IMP-138, IMP-269）。TOML の本文は鍵を渡さずに描く（目印を付けないため。IMP-125）ので、`span` が付かず、既定の表示の範囲のままになる。

---

## 3. 修正方法

TOML の本文は `GitHub view` でしか見せないので、切り替える必要が無い。**はじめから GitHub の範囲で 1 つのリンクにする**（`internal/renderer` の `frontmattergh.go` と `barelink*.go`）。IMP-125・IMP-138・FR-072・MD-073 に書いた（4.171.0）。

---

## 4. 影響範囲

TOML の Front Matter に裸の URL があり、その直後に ASCII でない文字が続く文書の、`GitHub view` だけ。既定の表示は変わらない。

---

## 5. 確かめ方

1. 単体テスト（UT-227 に足す）: 上の文書の `front-matter-body` の `a` が、GitHub の範囲を 1 つで囲むこと
2. `testdata/showcase.md` では見られない（Front Matter は文書の先頭に 1 つだけで、いまは YAML）。**GitHub の側は、公開ファイルで TOML の例を探して確かめる**（BR-055。見つからなければ「未確認」と MD-003 に書く）→ **2026-12-20 に探したが、日本語などが空白なしで続く URL を持つ TOML の例は見つからなかった。** GitHub は TOML を本文の Markdown として描く（[BUG-092](2026-12-19-bug-092-github-view-front-matter.md)）ので、本文の文字で確かめた決まり（MD-070）を当てている。MD-003 の 2 つの表は「違っていてよいもの」の表なので、MD-073 に未確認と書いた

---

## 6. 調査の記録

| 日付 | 内容 |
| --- | --- |
| 2026-12-20 | 仕様の横断レビューで見つけ、本物の変換処理で再現した。利用者の判断で起票し、rc.7 で直すことにした |
