# BUG-100: 生 HTML の画像の `50%`・`200px` の幅と、`<picture>` の出し分けが効かない

| 項目 | 内容 |
| --- | --- |
| 不具合番号 | **BUG-100** |
| 報告日 | 2026-12-20 |
| 対象 | **`v1.0.0` から**（全配布物に入っている） |
| 検出 | 仕様の横断レビュー（4.171.0）で、仕様とコードを読み合わせて見つけた。MD-003 の「違っていてよいもの」の表に無いことに気づき、GitHub の実物を公開ファイルで確かめた |
| 環境 | W1 / L1 の両方。既定の表示と `GitHub view` の両方 |
| 関連要求 | FR-022, MD-002, MD-071, MD-072, IMP-116, IMP-118, IMP-226, IMP-228, IMP-243, DSP-124 |
| 分類 | **仕様の不足。** MD-072 は `picture` と `source` を許す要素に挙げていたが、`source` の属性を 1 つも書いておらず、`img` の幅は「数字だけ」としていた |
| 状態 | **直した**（2026-12-20。`v1.2.0-rc.7` の実装。仕様 4.171.0〜4.175.0）。変換の側は `internal/renderer`、画面の側は `frontend/js/` の `picturetheme.js`・`imageframe.js`（新）ほか。描画スモーク（UT-811 のケース 15〜20）と、器に包む前の同じ画像と比べる DOM 検査（392 通り。W1 / L1）が緑。**rc.7 の手動テストで見る** |

---

## 1. 症状

README によくある次の書き方が効かない。

| 書き方 | GitHub | MarkView |
| --- | --- | --- |
| `<img src="a.png" width="50%">` | 幅が、包んでいる要素の半分になる | **指定が落ち、原寸で出る**（`width="3%"` の小さな絵が大きく出る） |
| `<img src="a.png" width="200px">` | 幅 200px | **指定が落ち、原寸で出る** |
| `<img src="a.png" width="200">` | 幅 200px | 同じ |
| `<picture><source media="(prefers-color-scheme: dark)" srcset="d.png"><img src="l.png"></picture>` | テーマに合わせて選ぶ | **いつも `l.png`**（`source` の属性が落ち、要素ごと消える） |

---

## 2. GitHub の振る舞いの確かめ（BR-055）

**公開ファイル**の、GitHub のファイルの表示（`application/vnd.github.html`）で確かめた（2026-12-20）。

| 確かめたこと | 公開ファイル |
| --- | --- |
| `<img width="3%">`・`width="70%"` を通す | `open-mmlab/mmdetection`・`haotian-liu/LLaVA` の README |
| `<img width=50%/>` と書いた値（`50%/`）もそのまま通す | `haotian-liu/LLaVA` |
| `<img width="200px">`・`width="500px"` を通す | `rpush/rpush`・`vue-macros/vue-macros`・`aholachek/react-flip-toolkit` |
| `<source>` の `media`・`srcset` を通す | `vercel/next.js`（`packages/next`）・`astral-sh/uv`・`DarthSim/overmind` |
| `<source>` の `type` を通す | `remotion-dev/remotion`・`nexu-io/openmotion`・`scalarhq/videotranscode.space` |
| **`<img>` の `srcset` は落とす** | `kudobuilder/kudo`・`TuringSoftware/CrystalFetch`・`divriots/jampack` |

明暗の `picture` は、GitHub の部品（`themed-picture`）で包まれており、OS ではなく GitHub のテーマに合わせて選ばれる。`<source>` の `sizes` は、例が見つからず**未確認**（通さない）。

---

## 3. 修正方法

| 場所 | 変更 |
| --- | --- |
| `internal/renderer`（`sanitize.go`・`sanitizepatterns.go`・`imageurl.go`） | `img` の `width` / `height` に、小数と `px`・`%` を許す。`source` に `media`・`type`・`srcset` を許し、`srcset` の候補を `img` の `src` と同じ規則で書き換える。配信できない拡張子の候補は落とす |
| `frontend/js/picturetheme.js`（新） | `media` の中の明暗の条件を、アプリのテーマに読み替える。どの画像を選ぶかは WebView に任せる |
| `frontend/js/media.js`・`decorate.js` | 画像を包むときと、壊れた画像に置き換えるときは、`picture` の要素ごと扱う（`img` だけを包むと `picture` が働かなくなる）。`%` の幅は器へ写す |
| `frontend/js/expand.js` | 拡大画面へも `picture` の要素ごと移す（`img` だけを移すと、選ばれた画像ではなくなる） |
| `frontend/js/mediasize.js` | 本来の大きさを、選ばれた画像（`currentSrc` と、`2x` の形の添え書き）で測る |
| `frontend/css/markdown.css`・`components.css` | `%` の幅の器（`.is-percent`）と、拡大画面の中の `picture` |
| FR-022・MD-071・MD-072・IMP-116・IMP-118・IMP-200・IMP-220・IMP-226・IMP-228・IMP-243・IMP-253・DSP-021・DSP-124 | 上を書いた（4.171.0） |

**`prefers-color-scheme` を WebView に任せない。** OS の設定に従うため、アプリの Light / Dark と食い違う（DSP-011）。

---

## 4. 影響範囲

生 HTML の画像だけ。画像の記法（`![](…)`）と図は変わらない。新しく通す値は形を縛っており、位置を動かしたり重ねたりする指定ではない（NFR-030）。リモートの画像は、`<img>` と同じく文書を表示したときだけ読む（NFR-032）。

---

## 5. 確かめ方

1. 単体テスト（UT-209・UT-210 に足す。**UT-209 のケース 54 は「`width="50%"` は落ちる」としているので改める**）: 通す値と落とす値、`srcset` の書き換えと落とす候補
2. DOM 検査（W1 と L1）: 明暗を切り替えると画像が替わること、`%` の幅の画像が**器を外した同じ `img`** と同じ位置と大きさになること（段落・左右寄せ・表のセル・リスト。BUG-096 の確かめ方と同じ）、壊れた画像（片方の画像だけが無いときに、テーマを切り替えると読めるほうが出ること）と、原寸表示と、拡大画面（選ばれた画像のままであること）
3. `testdata/showcase.md` に見本を足し、push した後に `scripts/ghcompare` で比べる（BR-055）
4. `v1.2.0-rc.7` の手動テスト（画像のケース）

---

## 6. なぜ見つからなかったのか

`scripts/ghcompare` の見本に、`%` や `px` の幅と `picture` が無かった。4.160.0 の見直し（[BUG-085](2026-12-19-bug-085-raw-html-attributes.md)）では、`img` の `align` と `hspace` を見たが、`width` は「数字だけ通す」の行があったため、済んでいるものとみなした。単体テストは、落ちることのほうを正しい動きとして確かめていた。

---

## 7. 調査の記録

| 日付 | 内容 |
| --- | --- |
| 2026-12-20 | 仕様の横断レビューで見つけ、公開ファイルで GitHub の振る舞いを確かめた。`px` も落ちることは、このとき分かった。利用者の判断で、幅の指定と `picture` の両方を通し、rc.7 で直すことにした |
