# BUG-207: `GitHub view` で、読めない Front Matter のエラーの見た目が GitHub と違う

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-207** |
| 報告日 | 2026-12-30 |
| 対象 | **`v1.2.0-rc.7` まで**（`GitHub view` は `v1.2.0-rc.6` から）。`GitHub view` だけ |
| 検出 | [BUG-199](2026-12-30-bug-199-front-matter-error-blank-lines.md) を直したときに、公開ページと見比べて気づいた |
| 環境 | Windows（W1）と Linux（L1）の両方 |
| 関連要求 | MD-003, MD-073, UI-057, IMP-125, IMP-268, DSP-024 |
| 分類 | **仕様の不足。** YAML として読めないものを `GitHub view` でどう出すかを決めておらず、既定の表示と同じ出し方のままだった |
| 状態 | **直した**（2026-12-30。`v1.2.0-rc.8` の実装。仕様 4.282.0） |

---

## 1. 症状

````markdown
---
title: TechLab: Zero to Hero
level: 300
---
````

値の中に `: ` があるので、YAML としては読めない。GitHub も MarkView もエラーと原文を出すが、見た目が違う。

| | GitHub | 直す前の `GitHub view` |
| --- | --- | --- |
| エラー | 赤い枠の箱。`Error in user YAML: (<unknown>): mapping values are not allowed in this context at line 1 column 15` の形 | 警告の色の 1 行。`Cannot read the front matter as YAML.` の形 |
| 原文 | コピーのボタンがある | ボタンが無い |

別名と `\'` のエラーは、`GitHub view` で GitHub と同じ見た目にしてある（[BUG-092](2026-12-19-bug-092-github-view-front-matter.md)・[BUG-187](2026-12-29-bug-187-yaml-quote-escape.md)）。読めない YAML だけが違っていた。

手元の公開ファイルのうち `---` で始まる 2,308 個では、15 個がこの形だった。

---

## 2. 原因

MarkView は、読めなかった行だけを画面へ渡し、何が悪かったのかを渡していなかった。画面の側にも、読めない YAML を GitHub の見た目にする分けが無かった。

---

## 3. 直し方

- **変換**（`internal/renderer/frontmatterproblem.go`）: YAML の読み手の誤りの文から、原因の語（`mapping values are not allowed in this context` など）を取り出し、Front Matter の器に `data-problem` として付ける。MarkView の読み手は GitHub の読み手（libyaml）を移したものなので、原因の語は同じになる
- **画面**: `data-problem` のある器を、別名のエラーと同じに扱う。文は `Error in user YAML: ` と原因の語
- **位置は出さない**（利用者の判断）。MarkView の読み手は桁を返さず、行も GitHub と違うことがある（公開ファイル 15 個のうち、12 個は同じ、3 個は 1 行違うか、行が分からなかった）。この違いは MD-003 の 2 つ目の表と利用者向け文書に書いた
- **錨の無い別名**（`a: *who`）は、別名のエラーにする。GitHub は別名そのものを断るため。**見込みで、公開ファイルに例は無い**
- **MarkView の上限**（入れ子 32 段・セル 10,000）で読めないものは、GitHub のエラーではないので、今までどおり MarkView の理由の文を出す

既定の表示は変えていない。

---

## 4. 検証

- **公開ファイル**: 15 個で、GitHub の描画にある原因の語（4 種類）と、MarkView が付けた語がすべて一致した。残る 2,293 個には付かない
- **libyaml との突き合わせ**: 誤りを 1 つだけ入れた YAML 4 万件で、違ったのは 1,273 件。950 件は錨の無い別名と `\'` で、どちらも別に扱う。残る 323 件（0.8 %）は、後ろの行にも引っかかる所がある形などで、GitHub と違う語になりうる
- **公開ページとの見比べ**（`scripts/ghcompare`）: 1 個のページで、エラーの行に残った違いは位置だけになった。道具には、GitHub の文から位置を除くと MarkView の文と同じになるものだけを受け入れる条件を足した。原因の語が違えば、今までどおり「確かめるもの」に出る
- **画面**: 赤い枠・原文・コピーのボタンの体裁と大きさが、別名のエラーと同じになることを、両方のテーマで見た（W1 と L1）。`GitHub view` を切ると、設定どおりの出し方に戻る

---

## 5. テストと利用者への影響

- 単体テストは UT-227 のケース 40〜43、UT-209 のケース 156・157、UT-831 のケース 8。手動テストは E2E-413 の手順 14 と確認内容 26 で、`testdata/e2e/frontmatter/broken-yaml.md` を見る
- 行の見当を知りたいときは、`GitHub view` を切って Front Matter を表にすると、`Cannot read the front matter as YAML (near line 4).` の形で出る（読み手が行を返さなければ、括弧は無い）

---

## 6. 残ること

- `tags: [a, k:, b]` のように、角括弧の中に `k:,` と書いた YAML は、libyaml では読めず、MarkView は表にする。公開ファイルに例は見ていない。GitHub では確かめていない
- `broken-yaml.md` の原因の語（`did not find expected ',' or ']'`）は libyaml で確かめた。GitHub の実物では、公開した後に見比べる
