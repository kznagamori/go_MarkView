# BUG-091: `GitHub view` の Mermaid の図が、GitHub の図のページと 3 つの点で違う（ラベルのタグ・シーケンス図の行の間隔・枠の高さ）

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-091** |
| 報告日 | 2026-12-19 |
| 対象 | **`v1.2.0-rc.6` の実装**（`GitHub view` は rc.6 で足した。まだ配っていない） |
| 検出 | `v1.2.0-rc.6` を打つ前に、MD-003 の 2 つ目の表の「Mermaid のラベルに書いた HTML の扱い」と「Mermaid のシーケンス図の行の間隔」を、`GitHub view` で GitHub と同じに出せるか調べていて見つけた（利用者の指示）。枠の高さは、その途中で GitHub の図のページのコードを読んで見つけた |
| 環境 | W1 / L1 の両方。`GitHub view` だけ |
| 関連要求 | MD-002, MD-003, MD-080, MD-081, FR-072, IMP-231, DSP-024, DSP-270, NFR-030, BR-043, BR-054, BR-055 |
| 分類 | **見立ての誤り ＋ 拾い漏らし。** ラベルの違いの原因を `securityLevel` と見ていた（違いではなかった）。行の間隔は原因を確かめずに受け入れていた（4.147.0）。枠の最小の高さは拾い漏らしていた |
| 状態 | **済**（`v1.2.0-rc.6` に入れた。仕様 4.160.0。修正は `068247e`（検査は `a609df9`）。W1 と L1（仮想の画面）で確かめた。**rc.7 の手動テストは残っている**） |

> [!NOTE]
> **仕様 4.168.0（2026-12-20。`v1.2.0-rc.7`）で、同梱の Mermaid を 13 に替えた。** ラベルのタグの絞り込みと枠の最小の高さは残した（絞るのは、13 がラベルを差し込んだ後）。**行の間隔は、13 では GitHub と同じにできない**（13 は 53px、GitHub は 44px。MD-003 の 2 つ目の表）。文字を測る SVG の書体の規則と、太さの設定は外した。

---

## 1. GitHub の図のページ

GitHub は Mermaid の図を、別のページ（iframe）で描いている。2026-12-19 に、公開している `testdata/showcase.md` のページの iframe に DevTools でつなぎ、設定と描き方を読んだ。同梱の Mermaid は **12.3.0**（MarkView は 12.4.1）。

```js
mermaid.initialize({ startOnLoad: false, securityLevel: "antiscript",
  flowchart: { diagramPadding: 48 }, gantt: { useWidth: 1200 }, pie: { useWidth: 1200 },
  sequence: { diagramMarginY: 40 }, theme: dark ? "dark" : "default" });
```

設定は、`securityLevel` を除いて MarkView の `GitHub view`（DSP-024）と同じである。違いは次の 3 つ。

---

## 2. ラベルに書いた HTML のタグ

### 2.1 症状

```mermaid
flowchart LR
  A["<u>下線</u> <sub>下付き</sub> <code>code</code> <del>取り消し</del>"] --> B
```

GitHub は、`u`・`sub`・`code`・`del` の**タグを落とし、文字だけを出す。** MarkView の `GitHub view` は、下線・下付き・等幅・取り消し線を付けて出す。`<img>` は GitHub では消え、MarkView では出る。

### 2.2 原因

- **`securityLevel` の違い（MarkView は `strict`、GitHub は `antiscript`）は、原因ではない。** 同梱の Mermaid 12.4.1 で `securityLevel` を見ている所をすべて読んだ。`antiscript` が出てくるのは、ラベルを無害化する 1 か所だけで、そこでは `strict` と同じ扱いである。ほかは `loose` か `sandbox` かだけを見ている。HTML のラベルを書いた図を `strict` と `antiscript` で描くと、出力の SVG は 1 文字も違わなかった。
- **GitHub は、描いた SVG を、もう一度 DOMPurify と自前の許可リスト（`ALLOWED_TAGS`）で通している。** 許可リストにある HTML の要素は `a`・`b`・`blockquote`・`br`・`dd`・`div`・`dl`・`dt`・`em`・`foreignObject`・`h1`〜`h6`・`hr`・`i`・`li`・`ul`・`ol`・`p`・`pre`・`span`・`strike`・`strong`・`table`・`tbody`・`td`・`tfoot`・`th`・`thead`・`tr` で、**ほか（`u`・`s`・`del`・`sub`・`sup`・`code`・`kbd`・`mark`・`small`・`img` など）は落ちる**（DOMPurify は落とした要素の中の文字を残す）。SVG の要素は、Mermaid が使うものが並んでいる。

---

## 3. シーケンス図の行の間隔

### 3.1 症状

公開している `testdata/showcase.md` のシーケンス図の、メッセージの間隔が、GitHub は 44px、MarkView の `GitHub view` は 58px（L1 は 54px）。図が縦に長くなる。

### 3.2 原因（4.147.0 では「理由は確かめていない」としていた）

1. メッセージの間隔は、Mermaid が測った文字の高さ `h` で決まる（`2h + 10`。GitHub の 12.3.0 と同梱の 12.4.1 で同じコード）。
2. Mermaid は、**`body` の直下に一時の SVG を足して文字の高さを測る。** メッセージの書体は指定されていないので、**`body` の書体を引き継ぐ。** 比べのために `sans-serif` でも測り、高さと幅の両方が大きければそちらを使う。
3. GitHub の図のページの `body` は `Helvetica, arial, freesans, clean, sans-serif`（12px）。`h` = 17、間隔は 44px。
4. MarkView の `body` は本文の書体。日本語の幅が `sans-serif` より狭く測れるので `sans-serif` の値（24）が選ばれ、間隔は 58px。
5. **測った値は、文字・大きさ・太さ・書体の指定を鍵に控えられる。ページの書体は鍵に入らない。** 4.147.0 で「描く間だけ `body` の書体を替えても 58px のまま」だったのは、既定の表示で描いたときの値が控えから使われたためである。

### 3.3 試作（W1。2026-12-19）

| | 間隔 |
| --- | --- |
| GitHub | 44・44・44 |
| 既定の表示 | 58・58・58 |
| `GitHub view` の間だけ、`body` の直下の SVG に GitHub の図のページの書体を当てる（CSS） | 58・58・58（控えが使われる） |
| 上に加え、`GitHub view` の間だけ `sequence.messageFontWeight` を `"normal"` にする（控えの鍵が分かれる。描く文字の太さは `400` と同じ） | **44・44・44** |
| 既定の表示へ戻す → もう一度 `GitHub view` | 58 → 44 |

本文の書体は替えないので、画面はちらつかない（4.147.0 で採らなかった方法の問題が起きない）。

---

## 4. 図の枠の高さ

GitHub の図のページは、枠（iframe）の高さを**図の高さと 180px の大きいほう**にする。小さな図では、図の下に余白が出る。図は左右の中央に置く。MarkView の `GitHub view` は図の高さのままである。

---

## 5. 修正方法（案）

| 場所 | 変更 |
| --- | --- |
| `frontend/js/lazy.js` | `GitHub view` の間は、描いた SVG を GitHub と同じ許可リストで通し、リストに無い要素は中の文字を残して外す（2 章。要素を減らすだけ）。`GITHUB_DIAGRAM` に `sequence.messageFontWeight: "normal"` を足す（3 章） |
| `frontend/css/github.css` | `GitHub view` の間は、`body` の直下の SVG（Mermaid が測るために足すもの）に GitHub の図のページの書体と大きさを当てる（3 章）。図の枠の最小の高さを 180px にする（4 章） |
| `scripts/smoke`（UT-816 など） | `GitHub view` のシーケンス図の間隔が、GitHub の書体で測った高さから求めた値になること。ラベルの許可リストに無いタグが外れること。**Mermaid の内部（測る SVG を `body` の直下に足すこと・控えの鍵）に頼るので、資産の自動更新（BR-043）で崩れたら描画スモークで分かるようにする** |
| MD-003・MD-080・MD-081・IMP-231・DSP-024 | 上を書く。MD-003 の 2 つ目の表の 2 行を外す。**MD-081 の「GitHub は `antiscript`、MarkView は `strict` のまま」を「同梱の Mermaid では 2 つは同じ動き」と書き直す**（`strict` は変えない） |
| `scripts/ghcompare`（`classify.go`。UT-831） | 受け入れていた違い（シーケンス図の行の間隔）を外す |

BUG-082 の測定の守り（`freshmeasure.js`）と、描いた後の確かめ（`verifyLayout`）は、ラベルの要素を外した後の図でも働くことを確かめる（GitHub も描いた後に外すので、外した後に枠が変わらないのは同じ）。

---

## 6. 影響範囲

- `GitHub view` の間の Mermaid の図（本文の図・Mermaid のファイル・PNG 保存の描き直し）。
- 既定の表示の図は変わらない。

---

## 7. 確かめ方

1. 描画スモーク（github 部と scale 部。UT-816・UT-833・UT-834）
2. DOM 検査（W1 / L1）: 行の間隔、ラベルのタグ、小さな図の枠、`GitHub view` の行き来、テーマの切り替え、PNG 保存
3. `scripts/ghcompare`（Light・Dark）
4. `v1.2.0-rc.7` の手動テスト E2E-234・E2E-441 に確認内容を足す

---

## 8. なぜ見つからなかったのか

| 層 | 見つからなかった理由 |
| --- | --- |
| 仕様 | 設定の違い（`securityLevel`）を見て、それが原因と決めていた。描いた後の処理と枠の高さは読んでいなかった |
| 4.147.0 の確かめ | 測った値の控えに気づかず、書体を替える方法が効かないと結論した |
| `scripts/ghcompare` | 図の中身は比べない（4.147.0） |

---

## 9. 調査の記録

| 日付 | 内容 |
| --- | --- |
| 2026-12-19 | GitHub の図のページの iframe で、設定・同梱の Mermaid の版・描いた後の DOMPurify の許可リスト・枠の高さの求め方を読んだ。同梱の Mermaid の `securityLevel` を見ている所をすべて読み、`strict` と `antiscript` で出力が同じことを確かめた |
| 2026-12-19 | Mermaid が文字の高さを測るたびの値を横取りして、MarkView と GitHub の図のページで比べ、行の間隔の原因を突き止めた。試作で GitHub と同じ 44px になった |
| 2026-12-19 | 利用者の判断で、BUG-091 として起票し、rc.6 で直すことにした |
| 2026-12-19 | 直した（利用者の指示）。仕様 4.160.0 を先に書き、単体テストを先に書いて赤を見てから直した。`lazy.js`（`GITHUB_DIAGRAM` の 3 つの太さ・`githubLabels`）・`github.css`（測る一時の SVG の書体・図の器の最小の高さ）・描画スモークの github 部（UT-816 のケース 15〜19）。**シーケンス図の注記と参加者の太さも鍵を分けた**（メッセージだけでは、注記のある図が表示を切り替える順で 596 / 582px と変わった） |
