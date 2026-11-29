# BUG-041: 生 HTML の `align` 属性（`<p align="center">` など）が効かない

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-041** |
| 報告日 | 2026-11-30 |
| 対象 | `v1.0.0` 〜 `v1.2.0-rc.2`（`0587baa`）。**v1.0.0 から**（サニタイズの許可は P2 の `cbeb4fa` から `align` を `th` / `td` にしか許していない） |
| 検出 | **[BUG-033](2026-11-30-bug-033-raw-html-img-relative.md) の再現の画面で気づいた**（2026-11-29。`v1.2.0-rc.2` の配布物。W1）。`<p align="center">` の中の画像が、本文の左に出ていた。仕様書の横断レビュー（仕様 4.105.0。利用者の指示）の中で起票した |
| 環境 | **OS に依存しない**（属性を落とすのは Go 側のサニタイズ）。画面で見たのは W1 の開発機で rc.2 の配布物。L1 は確かめていない |
| 関連要求 | MD-072, MD-002, MD-024, NFR-030, IMP-111, IMP-116, UT-209, E2E-236 |
| 分類 | **仕様の不足**（MD-072 は生 HTML の `align` を決めておらず、IMP-116 は表の桁揃え（MD-024）のためだけに `th` / `td` の `align` を許していた） |
| 状態 | **未**（rc.3 で直す。利用者の判断。仕様 4.105.0 で MD-072 / IMP-116 に直し方を書いた。修正後の振る舞いは v1.2.0 の rc.3 の手動テスト E2E-236 の確認内容 14 と、単体テスト UT-209 で見る） |

---

## 1. 症状

文書の生 HTML に書いた `align` 属性が効かない。**README のロゴやバッジを中央に置く書き方**（`<p align="center">` の中に `<img>` を並べる）が、すべて本文の左に寄る。GitHub は寄せる（利用者の判断の前提。本報告では GitHub の描画やサニタイズを取得して確かめていない）。

| 書き方 | 書き手が意図すること | いま（v1.0.0〜rc.2） |
| --- | --- | --- |
| `<p align="center">…</p>` / `<div align="center">…</div>` | 中身を中央に寄せる | 左に寄る（`align` が落ちる） |
| `<h1 align="center">…</h1>` | 見出しを中央に寄せる | 左に寄る |
| `<img align="right">` | 画像を右に寄せ、文を回り込ませる | 寄らない |
| `<table align="center">` | 表を中央に置く | 左に置かれる |

- `v1.2.0-rc.2` の配布物（W1）で、`<p align="center"><img src="./img/sample.png" alt="…"></p>` を開いたとき、壊れた画像の枠（BUG-033 で画像が読めなかったため）が本文の左に出た（2026-11-29）。枠（`span.img-broken`）は `display: inline-block` であり、`p` の `align="center"` が残っていれば中央に寄るはずである。
- GFM の表の桁揃え（`| :---: |`。MD-024）は効く。goldmark が `th` / `td` の `align` で出力し、それだけは許しているためである。

---

## 2. 原因

```go
// internal/renderer/sanitize.go の Policy（v1.2.0-rc.2。115 行付近）
// 表の桁揃え（MD-024）。style 属性を許可せずに済ませるため、goldmark には
// align 属性で出力させている（IMP-111）。
p.AllowAttrs("align").Matching(regexp.MustCompile(`^(?:left|center|right)$`)).
    OnElements("th", "td")
```

**`align` を許すのは `th` / `td` だけで、ほかの要素の `align` はサニタイズで黙って落ちる**（bluemonday は許可していない属性を取り除く。MD-072 の「除去した要素・属性は黙って取り除き、エラーとしない」）。v1.0.0 のタグの `sanitize.go` も同じである。

`align` を出力に残せば、WebView は HTML の表示の規則（presentational hints）で寄せる——`p` / `div` / `h1`〜`h6` は文字の寄せ、`img` の `left` / `right` は回り込み、`table` の `center` は左右の余白を自動にする。

---

## 3. 原因の分類 — 仕様か、実装か

**仕様の不足である。**

- MD-072 は、許可する要素と除去する対象（`style`・イベントハンドラ属性・危険なスキーム）を決めていたが、**生 HTML の `align` をどう扱うかを決めていなかった。**
- IMP-116 は `align` を「表の桁揃えのため `th` / `td` の `align`（`left` / `center` / `right`）を許可する」と、GFM の出力のためだけに書いていた。生 HTML の `align` は考えていなかった。
- 実装は IMP-116 のとおりである。

---

## 4. なぜ見つからなかったのか

| 層 | 見つからなかった理由 |
| --- | --- |
| 単体テスト | UT-209 と `sanitize_test.go` が `align` を見るのは、GFM の表の桁揃え（`align="left"` / `align="right"` が残る）だけだった |
| ゴールデンテスト・描画スモーク | `testdata/showcase.md` と `testdata/smoke.md` に、生 HTML の `align` が無い |
| 手動テスト | 検証用データ（`testdata/e2e/`）・`docs/showcase.md`・ルートの `README.md` に、生 HTML の `align` が無い（コミット済みの Markdown の入力を `git grep 'align="'` で探しても出ない） |
| 仕様のレビュー | 生 HTML の属性の許可を、GitHub の README で多い書き方と突き合わせていなかった |

**[BUG-033](2026-11-30-bug-033-raw-html-img-relative.md) と同じく、生 HTML で書く README の典型（画像を `<img>` で書き、`<p align="center">` で中央に置く）を、どの層も見ていなかった。**

---

## 5. 修正

### 5.1 利用者の判断（2026-11-30）

| 問い | 答え |
| --- | --- |
| どうするか | **BUG-041 として起票し、rc.3 で直す** |
| 直し方 | **値を `left` / `center` / `right` に限って、`p`・`div`・`h1`〜`h6`・`img`・`table` にも `align` を許す**（下記） |

### 5.2 直し方（仕様 4.105.0。コードは rc.3 の実装で直す）

| 場所 | 変更 |
| --- | --- |
| `internal/renderer/sanitize.go` の `Policy`（IMP-116） | `align` を、値を `left` / `center` / `right`（いまと同じ正規表現）に限ったまま、`th` / `td` に加えて `p` / `div` / `h1`〜`h6` / `img` / `table` に許可する。それ以外の値と要素の `align` は、いまどおり落とす |
| 仕様 | MD-072（許す要素と値）、IMP-116 |
| 単体テスト | UT-209 にケースを足す（許した要素の 3 つの値が残る・ほかの値（`justify` など）と、ほかの要素（`span` など）の `align` は落ちる） |
| 手動テスト | E2E-236 の確認内容 14 で、`testdata/e2e/README.md` の `<p align="center">` の中の画像が中央に寄ることを見る |

- **`style` を許すのとは違い、値を 3 つに絞るため、画面の乗っ取りには使えない。** 配置・大きさ・重なりを指定できず、チェックボックスや表のセルの上に重ねてクリックを横取りすることはできない（MD-072 が `style` を色に限る理由と同じ。NFR-030）。

### 5.3 実装で気をつけること（確かめていない）

- **`<img align="right">` は、画像を包む器の中で回り込むだけになりうる。** 読み込めた画像は、フロントエンドが `span.media-image`（`inline-block`）> `span.media-frame`（`block`）> `img` に包む（IMP-228。原寸表示と拡大画面のボタンのため）。`align` が当たるのは中の `img` であり、回り込み（`float`）は器の中に閉じる。器は元の位置に残るため、画像が本文の右へ寄らず、文も回り込まない可能性がある。直すなら、器に寄せを写すなどが要る（決めていない）。
- `table align="center"` は、表の左右の余白を自動にする規則で寄る。`markdown.css` の表は `display: block; width: max-content` で、余白は上下（`margin-top` / `margin-bottom`）だけを指定しているため、左右の自動の余白は打ち消されないと読める。
- 固有の大きさを持たない画像（`is-fluid`。BUG-029）は本文の幅いっぱいに描くため、寄せても見た目は変わらない。

### 5.4 確かめ方

- rc.3 の手動テストの E2E-236 の確認内容 14（W1 / L1）。`testdata/e2e/README.md` の画像の節の `<p align="center">` の中の画像（`testdata/e2e/docs/img/badge.png`）が、本文の中央に寄る。
- 単体テストの UT-209。
- 実装の後に、1 章の表の 4 つの書き方を並べた文書で、それぞれ寄ることを確かめる（`<img align="right">` は 5.3 のとおり確かめる）。

---

## 6. 調査の記録

| 日付 | 内容 |
| --- | --- |
| 2026-11-29 | BUG-033 の再現（`v1.2.0-rc.2` の配布物。W1）で、`<p align="center">` の中の壊れた画像の枠が本文の左に出ていることに気づいた。`sanitize.go` が `align` を `th` / `td` にしか許していないことを確かめた |
| 2026-11-30 | 利用者の判断で BUG-041 として起票し、値を 3 つに限って `p`・`div`・`h1`〜`h6`・`img`・`table` に許すことにした（rc.3 で直す）。`git log -S` で、`th` / `td` だけの許可が P2（`cbeb4fa`）からであること、コミット済みの Markdown の入力に生 HTML の `align` が無いことを確かめた |
