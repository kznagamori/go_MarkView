# BUG-044: `Open anyway` を押しても `Rendering...` に変わらず、描き終わるまで押せるように見える

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-044** |
| 報告日 | 2026-12-13 |
| 対象 | **`v1.2.0-rc.1` 〜 `v1.2.0-rc.5`**（`Rendering...` は仕様 4.81.0 で v1.2.0 に足した要求である） |
| 検出 | **`v1.2.0-rc.5` の手動テスト E2E-322 の確認内容 7**（W1） |
| 環境 | W1 で確認。コードは共通なので L1 でも同じ |
| 関連要求 | FR-016, NFR-012, UI-052, IMP-250, IMP-314, DSP-181, DSP-182, E2E-322 |
| 分類 | **実装の欠落。** 仕様は FR-016・UI-052・IMP-250・DSP-181・DSP-182 のすべてに書いてある |
| 状態 | **済**（rc.6 の実装の P52 で直した。`1a56760`（押したら `Rendering...` にして押せなくし、呼び出しの失敗でも元へ戻す）。直し方は仕様の IMP-250 / DSP-181（4.130.0・4.142.0）。**`scripts/jscheck` の使われていない文言の検査（UT-830）が赤から緑になった**（`S.rendering`）。DOM 検査でも確かめた。**修正後の振る舞いは `v1.2.0-rc.6` の手動テスト E2E-322 の確認内容 7 で見る**） |

---

## 1. 症状

10 MB を超える文書（`testdata/e2e/generated/large-12mb.md`）の確認画面で `Open anyway` を押しても、**ボタンは青い `Open anyway` のまま変わらない。** 本文が出るまで、押せたのかどうかが分からない。

作業用のビルドで測ると、押してから本文が出るまでの 25.6 秒間、ボタンの文言も押せる状態も一度も変わらなかった（長いのは [BUG-043](2026-12-13-bug-043-large-document-heading-lookup.md) のためである）。

| | 仕様（UI-052, IMP-250, DSP-182） | 実物 |
| --- | --- | --- |
| 文言 | `Rendering...` | `Open anyway` のまま |
| 押せるか | 押せない | 押せる（二度押しできる） |
| 見た目 | 淡色（背景 `--neutral-muted`・文字 `--fg-subtle`） | 青のまま |

---

## 2. 原因

**文言だけが用意され、使う処理が書かれていない。**

- `frontend/js/strings.js` に `rendering: "Rendering..."` がある（`74fd1d3`。v1.2.0 の P27）。**参照している所が 1 つも無い。**
- `frontend/js/overlay.js` の `confirmButton` は、押されたら `info.onConfirm(info.path)` を呼ぶだけである。
- `frontend/css/components.css` の `.state-button` には `:disabled` の見た目が無い（DSP-182 が求めるもの）。`:hover` も、押せない状態を除いていない。

---

## 3. 原因の分類 — 仕様か、実装か

**実装の欠落である。仕様は明確だった。** IMP-250 は「呼ぶ前に、ボタンを `disabled` にして文言を `S.rendering` に変える」「応答で何も変わらなかったときは元に戻す」とまで書いている。

この要求は、v1.2.0 の仕様を横断レビューした 4.81.0 で後から足したものである。実装の計画では、**文言の追加（P27）だけが作業に割り当てられ、`overlay.js` と CSS の作業が割り当てられなかった**（実装の記録に、確認画面のボタンを変える作業が無い）。

---

## 4. なぜ見つからなかったのか

| 層 | 見つからなかった理由 |
| --- | --- |
| 単体テスト | **対象外**（UT-002。フロントエンド） |
| 自動 E2E | ウィンドウの中を見ない（E2E-002）。確認画面も開かない |
| 描画スモーク | 状態画面を出さない |
| 実装中の使い捨ての DOM 検査・独立したレビュー | 確認画面のボタンを見る項目が無かった。**文言の一覧の検査は「仕様の値と一致するか」を見ており、「使われているか」は見ていない** |
| 利用者向け文書 | `docs/usage.md` は「`Rendering...` になり、押せなくなります」と書いている。**仕様から書き写し、実物で確かめていなかった** |
| 手動テスト | v1.2.0 で手動テストを行ったのは rc.5 が初めてであり、**そこで見つかった**（E2E-322 の確認内容 7 は 4.81.0 で足した） |

---

## 5. 修正方法（案）

| 場所 | 変更 |
| --- | --- |
| `frontend/js/overlay.js` の `confirmButton` | 押したら `disabled` にして文言を `S.rendering` に変え、応答を待つ。何も変わらなければ元に戻す |
| `frontend/js/navigate.js` の `openConfirmed` | 画面を差し替えたか（`document` か `error` があったか）を真偽で返す |
| `frontend/css/components.css` | `.state-button:disabled` を足す（文字 `--fg-subtle`・背景 `--neutral-muted`・`cursor: default`）。`:hover` は `:not(:disabled)` にする |

```js
button.addEventListener("click", async () => {
  if (!info.onConfirm || button.disabled) return;
  button.disabled = true;
  button.textContent = S.rendering;

  const changed = await info.onConfirm(info.path);
  // 本文か別の状態画面が出ていれば、このボタンは画面に無い
  if (changed || !button.isConnected) return;
  button.disabled = false;
  button.textContent = S.openAnyway;
});
```

**気をつけること**

- **呼び出しが失敗した場合（例外）でも元に戻す。** 戻さないと、押せないボタンが残る。
- `disabled` にするとフォーカスがボタンから外れる。何も変わらずに戻したときは、フォーカスもボタンへ戻す。
- 本文の差し替え（`renderDocument`）は画面を止めるが、その前に Go 側の変換（12 MB で数秒）を待つ間があるので、`Rendering...` は画面に出る。

**再発を防ぐ検査**: `strings.js` の項目のうち、ほかのモジュールから参照されていないものを挙げる検査を足すと、「文言はあるのに使われていない」形を機械で見つけられる（BUG-028 の「見出しの文字をどこからも入れていない」も同じ形だった）。

---

## 6. 影響範囲

- 10 MB を超え 50 MB 以下の Markdown と画像の確認画面（FR-016, E2E-395）。
- 二度押しすると `OpenConfirmed` が 2 回呼ばれる。2 回目は確認待ちでないため何も起こらず（IMP-314）、害は無い。

---

## 7. 確かめ方

1. `testdata/e2e/generated/large-12mb.md` を開き、`Open anyway` を押した直後に、淡色の `Rendering...` になって押せないこと（E2E-322 の確認内容 7）
2. 確認画面を出したまま別の経路で確認待ちを解いてから押し、`Open anyway` に戻ること（IMP-314 の例）
3. Dark と Light の両方で、淡色の見た目が DSP-182 のとおりであること

---

## 8. 調査の記録

| 日付 | 内容 |
| --- | --- |
| 2026-12-13 | `grep` で `S.rendering` の参照が 0 件であること、`.state-button:disabled` の規則が無いことを確かめた |
| 2026-12-13 | rc.5 のソースの作業用のビルド（W1。画面に出さないデスクトップ）で、押してから本文が出るまでボタンの文言と状態を 50 ms ごとに見て、一度も変わらないことを確かめた |
