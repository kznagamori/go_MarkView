# BUG-092: `GitHub view` で、別名のある YAML と TOML の Front Matter を表にする（GitHub はエラーと原文・本文の文字で出す）

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-092** |
| 報告日 | 2026-12-19 |
| 対象 | **`v1.2.0-rc.6` の実装**（`GitHub view` は rc.6 で足した。まだ配っていない） |
| 検出 | `v1.2.0-rc.6` を打つ前に、MD-003 の 2 つ目の表の「Front Matter の表にするもの・値の書き方」を、`GitHub view` で GitHub と同じに出せるか調べていて見つけた（利用者の指示） |
| 環境 | W1 / L1 の両方。`GitHub view` だけ（既定の表示は今のまま） |
| 関連要求 | MD-002, MD-003, MD-073, FR-029, FR-072, UI-057, IMP-125, IMP-268, IMP-269, DSP-024, AR-031, BR-055 |
| 分類 | **受け入れた違いの見直し。** 4.114.0・4.130.0 で、既定の表示の Front Matter の表の決まりとして「合わせない」と決め（[BUG-055](2026-12-13-bug-055-front-matter-alias-github.md)）、`GitHub view`（4.131.0）でもそのまま残していた |
| 状態 | **済**（`v1.2.0-rc.6` に入れた。仕様 4.160.0（表を組めない別名と、`GitHub view` を切るときのフォーカスは 4.161.0）。修正は `1ff7b72`・`068247e`。W1 と L1（仮想の画面）で確かめた。**rc.6 の手動テストは残っている**） |

---

## 1. 症状

公開している検証用データ（`testdata/e2e/frontmatter/alias.md`・`toml.md`）の GitHub のページで確かめた（2026-12-19）。

| Front Matter | GitHub | MarkView の `GitHub view`（今） |
| --- | --- | --- |
| 別名（`&`・`*`）のある YAML | 赤い枠のエラー `Error in user YAML: Alias parsing is not enabled.` と、**区切りの `---` を含めた原文を、YAML の色付きのコードブロック**（コピーボタン付き）で出す | 別名を解いて表にする |
| TOML（`+++`） | 表にせず、**区切りの `+++` を含めて、本文の Markdown として**出す（ふつうは 1 つの段落になり、改行は空白に見える） | 表にする |

`GitHub view` は「GitHub に上げたときと同じ見た目」を見せる表示であり（FR-072）、表に見えると、GitHub でも表になると読み手が取り違える。

時差の無い日時と、16 進などの数の書き方も GitHub と違うが、**合わせない**（利用者の判断。MD-003 の受け入れる違いに残す）。

---

## 2. 原因

Front Matter の表と原文は Go が組み立て（IMP-125）、画面は設定で見せ方を選ぶだけである（FR-029, IMP-268）。`GitHub view` は表を見せる（DSP-024）が、別名と TOML を GitHub と同じに出す形を Go が出していない。

---

## 3. 修正方法（案）

変換の結果は 1 つのままにし、`GitHub view` の間だけ見せ方を替える（Front Matter の切り替えと同じ形。IMP-268）。

| 場所 | 変更 |
| --- | --- |
| `internal/renderer`（Front Matter の器。IMP-125） | 別名のある YAML には、GitHub と同じエラーの文と、区切りを含めた原文の YAML の色付きのコードブロックを、器の中に用意する。TOML には、区切りを含めた原文を本文の Markdown として変換したもの（サニタイズを通す）を、器の中に用意する。どちらも `GitHub view` の間だけ見せる。**器の鍵（IMP-120）の照合は今どおり** |
| `frontend/js/githubview.js`・`frontmatter` の切り替え・`github.css` | `GitHub view` の間は、別名と TOML のものだけ、表の代わりに上を見せる。エラーの枠の見た目は GitHub の実物で測る |
| MD-003・MD-073・IMP-125・IMP-268・DSP-024 | 上を書く。MD-003 の 2 つ目の表の行を「時差の無い日時と一部の数の書き方」に絞る |
| `docs/markdown.md` | `GitHub view` の Front Matter の書き方 |

**TOML から変換した Markdown の見出し（`#` で始まる行）は、アウトラインに入れない**かどうかは、直すときに決める（`GitHub view` の切り替えで文書を読み直さない決まり。IMP-269）。

---

## 4. 影響範囲

- `GitHub view` の間の、別名のある YAML と TOML の Front Matter の見た目。検索の対象（Front Matter は検索に当たる）。
- 既定の表示・Front Matter の設定（非表示・表・原文）・ほかの Front Matter は変わらない。

---

## 5. 確かめ方

1. 単体テスト（renderer。Front Matter の器）: 別名と TOML のときだけ、`GitHub view` 用のものが器に入ること。原文の中の HTML がサニタイズされること
2. DOM 検査: `GitHub view` の入・切、Front Matter の設定の切り替え、検索
3. `scripts/ghcompare` を、`testdata/e2e/frontmatter/alias.md`・`toml.md` の GitHub のページに対して動かす（`-url` と `-doc`）
4. `v1.2.0-rc.6` の手動テスト E2E-413・E2E-441 に確認内容を足す

---

## 6. なぜ見つからなかったのか

| 層 | 見つからなかった理由 |
| --- | --- |
| 仕様 | 既定の表示で受け入れた違いを、`GitHub view` を足したとき（4.131.0）に見直さなかった |

---

## 7. 調査の記録

| 日付 | 内容 |
| --- | --- |
| 2026-12-12 | 手動テスト（E2E-413）で、GitHub が別名のある Front Matter をエラーと原文で出すことを見た（BUG-055） |
| 2026-12-19 | 公開している `alias.md` と `toml.md` の GitHub のページで、エラーの要素・原文のコードブロック・TOML の段落の HTML を確かめた |
| 2026-12-19 | 利用者の判断で、BUG-092 として起票した。別名と TOML だけを `GitHub view` で GitHub と同じにし、日時と数は合わせない |
| 2026-12-19 | 直した（利用者の指示）。仕様 4.160.0 を先に書き、単体テストを先に書いて赤を見てから直した。`frontmattergh.go`（別名の有無と、TOML の本文を描く goldmark）・`frontmatter.go`・`renderer.go`・`frontmatter.js`・`copy.js`・`strings.js`（`fmGitHubAlias`）・`search.js`・`github.css`・`components.css`・`tokens.css`。UT-227 のケース 12〜16 |
| 2026-12-19 | 直した差分の独立したレビューで 2 つ見つかり、利用者の判断で直した（仕様 4.161.0）。**(1)** 別名を何重にも広げて表を組めない YAML（上限で読めない）には `data-alias` が付かず、`GitHub view` で MarkView の文言になった。表を組めるかに関わらず付け、画面は `data-error` があっても GitHub の文言を出す（UT-227 のケース 17）。**(2)** Front Matter を「原文」にして、`GitHub view` で別名の原文のコピーボタンにフォーカスがあるまま切ると、ボタンを CSS が隠してフォーカスが `body` へ落ちた。切る前に本文ペインへ移す（`githubview.js`）。どちらも W1 と L1 の DOM 検査で、直す前に起き、直した後に起きないことを確かめた |
