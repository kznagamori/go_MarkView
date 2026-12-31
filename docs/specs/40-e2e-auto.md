# 40. E2E テスト仕様: 方針と自動テスト

> 索引: [README](README.md) | E2E テスト: **40** / [41](41-e2e-manual.md)

本文書は、MarkView の E2E テスト（`E2E-nnn`）の方針と、**CI で自動実行するテスト**を定める。人が操作して確認する手動テストは [41. 手動テスト](41-e2e-manual.md) にある。

> [!NOTE]
> 本文書の節は「方針 → 環境 → 禁止事項 → ケース → 対応表」という順に並べており、ID の番号順とは一致しない。**要求と E2E テストの対応表（E2E-030 系）は 40.5 節**にあり、自動テストのケース（E2E-1xx、40.4 節）より後に置いている。対応表は本文書と 41 章の**両方のケースから作る**ため、ケースを定義したあとに置くのが読む順序として自然だからである。

## 40.1 位置づけ

### E2E-001: 目的 **MUST**

E2E テストの目的は、**利用者が実際に受け取る配布物が、想定した環境で想定どおりに動くことを確かめること**である。

単体テスト（[30](30-test-policy.md) / [31](31-test-cases.md)）が「部品が正しいか」を見るのに対し、E2E テストは「組み上がったものが動くか」を見る。両者は代替関係にない。

| 観点 | 単体テスト | E2E テスト |
| --- | --- | --- |
| 対象 | `internal/` のパッケージと、`scripts/` の合否の判定（UT-002） | ビルドされた実行ファイル |
| 実行 | `go test` | 配布物の起動、および人の操作 |
| 検出できるもの | ロジックの誤り | 組み合わせの誤り、環境依存、配布物の欠落 |
| 検出できないもの | 結合・配置・環境の問題 | 内部の境界値の誤り |

### E2E-002: 自動と手動の分担 **MUST**

| 区分 | 対象 | 実行 | 文書 |
| --- | --- | --- | --- |
| **自動テスト** | 配布物の構成、起動と終了、CLI の出力、依存ライブラリ、描画スモーク | リリース CI（BR-050）のビルド後 | 本文書 40.4 節 |
| **手動テスト** | UI の操作を伴うすべての振る舞い | プレリリースの成果物に対して人が実施（E2E-205） | [41 章](41-e2e-manual.md) |

いずれも**ビルドされた成果物を必要とする**ため、PR 単位の検証（BR-052）では実行しない。例外は描画スモークテスト（E2E-109）で、これは描画に関わるパスを変更する push / PR でも実行する（BR-052）。配布物ではなく `frontend/` をそのまま配って描かせるため、ビルドを必要としない。

分担の基準は「**CI で安定して繰り返せるか**」である。

- 自動テストは、**WebView の UI を操作しない**範囲に限る。ウィンドウ内の要素をクリックする、描画完了を待つ、といった操作は環境によって成否が変わり、失敗しても「また揺れたのだろう」と無視されるようになる（UT-037 と同じ理由）。
- 起動そのもの（プロセスが立ち上がり、異常終了しないこと）は自動テストの対象とする。これは配布物の検証として価値が高く、判定も明確である。
- UI の操作は手動テストに委ねる。回数は減るが、判断の伴う確認は人のほうが確実である。

> [!NOTE]
> `IMP-042` は「WebView を起動する自動テストを行わない」と定め、**例外として E2E-104 / E2E-105 の起動確認（起動して終了させるまで。ウィンドウ内を操作しない）を挙げている**（4.104.0 で書き足した。それまでは起動確認そのものと文面が食い違っていた）。`UT-038` は単体テストの決まりであり、ここでは根拠にしない。線を越える変更を行う場合は、両方の文書を同時に改訂する。

## 40.2 検証環境（E2E-010 系）

### E2E-010: 対象環境 **MUST**

| コード | 環境 | 自動 | 手動 |
| --- | --- | --- | --- |
| **W1** | Windows 11 / amd64 | ○ | **環境欄に W1 を含むケース**（主環境。141 件中 138 件（4.318.0。それまでは 140 件中 137 件）。W1 を含まないのは L1 だけの E2E-326 / E2E-333 と、WA / LA だけの E2E-334） |
| **L1** | Ubuntu 24.04 / amd64 | ○ | OS 差の出る項目 |
| **WA** | Windows 11 / arm64 | ○（ビルドと配布アーカイブの検査のみ） | 起動確認（入手できた場合） |
| **LA** | Ubuntu 24.04 / arm64 | ○ | 起動確認（入手できた場合） |

- 主環境を W1 とするのは、開発ホストが Windows 11 であり（01 章 1.6）、最も頻繁に動かされる環境だからである。
- **「自動」の列の W1 は、リリース CI の Windows のランナー（`windows-latest`。中身は Windows Server の amd64）である**——W1 と同じ amd64 の Windows だが、手動テストの W1（Windows 11）とは別の機械である。**WA の自動は、配布アーカイブの検査（E2E-101・E2E-107・E2E-108）までで、起動はしない**（4.120.0 で実物に合わせて書いた）。
- L1 で確認する「OS 差の出る項目」は、41 章の各ケースに環境コードで示す。
- arm64（WA / LA）は実機の入手性に依存するため、**入手できた場合に起動確認を行い、それ以外は任意**とする（入手できなければ E2E-334 は「対象外」。E2E-201）。CI ではビルドと自動テストが通ることをもって最低限の担保とする。

### E2E-011: 検証に用いる配布物 **MUST**

E2E テストは、**開発ビルドではなくリリースと同じ手順で作られた成果物**に対して行う（BR-010, BR-020）。

- 自動テストは、リリース CI がビルドした成果物（zip / tar.gz）を展開して実行する。
- 手動テストは、**プレリリースタグから CI が作った成果物**を用いる。手順は E2E-205 に定める。
- `wails dev` で起動したものや、手元でビルドしたものを検証の対象にしない。開発ビルドは開発者ツールが有効（BR-012）であり、またローカルビルドには埋め込み資産の自動更新（BR-043）が反映されないため、配布物と内容が食い違いうる。

### E2E-012: 検証用データ **MUST**

E2E テストで用いる Markdown 一式を `testdata/e2e/` に用意する。

```
testdata/
├── showcase.md              全対応記法（BR-053 が定める。UT-214 と E2E で共用）
├── showcase.golden.html     ゴールデン（UT-214）
├── smoke.md                 描画スモークテスト（BR-054）
├── images/sample.png        showcase.md が参照する画像（1 x 1）
├── images/theme-light.png   明暗で出し分ける画像の明るい側（<picture>。showcase.md・smoke.md・e2e/README.md）
├── images/theme-dark.png    同じ画像の暗い側
└── e2e/                     E2E の検証用データ
    ├── README.md
    ├── notes.txt
    ├── docs/design.md
    ├── docs/img/sample.png
    ├── docs/img/badge.png
    ├── docs/img/medium.png
    ├── docs/img/wide.svg
    ├── diagrams/multi.puml        図が 5 つの PlantUML ファイル（E2E-391）
    ├── diagrams/no-diagram.puml   図の無い PlantUML ファイル
    ├── diagrams/no-end.plantuml   @end… の無い図
    ├── diagrams/part.iuml         取り込み用の断片（開けないファイル）
    ├── diagrams/flow.mmd          Mermaid ファイル（E2E-392）
    ├── diagrams/two.mmd           図が 2 つ書かれた Mermaid ファイル
    ├── diagrams/blank.mermaid     中身が空白だけの Mermaid ファイル
    ├── diagrams/bus.wavedrom      WaveDrom ファイル（E2E-432）
    ├── diagrams/blank.wavedrom    中身が空白だけの WaveDrom ファイル
    ├── images/alpha.png           透過した部分のある画像（E2E-393）
    ├── images/nosize.svg          固有の大きさを持たない SVG
    ├── images/broken.png          画像として読めないファイル
    ├── outside/external.md
    ├── broken/invalid-utf8.md
    ├── plantuml-limits.md
    ├── plantuml-theme.md         PlantUML の !theme（E2E-455）
    ├── diagram-style.md          図の見た目の設定（G25。E2E-451〜E2E-454）
    ├── media.md
    ├── alert-box.md             中の HTML の開きと閉じがそろわない Alert（E2E-233）
    ├── long-line.md             長い行のあるコードブロック（E2E-232, E2E-291）
    ├── endless-highlight.md     色付けの終わらないコードブロック（E2E-232）
    ├── tables.md
    ├── contextmenu.md
    ├── id-collision.md
    ├── mermaid.md
    ├── wavedrom.md               WaveDrom 図（G23。E2E-431, E2E-433）
    ├── markers.md
    ├── lines.md                  行番号（G21。E2E-411, E2E-412）
    ├── png.md                    図の PNG 保存（G22。-edit が generated/edit/work/ へ写す）
    ├── frontmatter/yaml.md       Front Matter（G21。E2E-413）
    ├── frontmatter/alias.md      別名を使った YAML（GitHub は表にしない。E2E-413）
    ├── frontmatter/escape.md     二重引用符の中に \' のある YAML（GitHub は表にしない。E2E-413）
    ├── frontmatter/toml.md
    ├── frontmatter/toml-image.md 画像のある、生 HTML の無い TOML の文書（E2E-413）
    ├── frontmatter/broken-yaml.md  読めない Front Matter と区切りの規則（E2E-414）
    ├── frontmatter/broken-toml.md
    ├── frontmatter/deep.md
    ├── frontmatter/inner-dash.md
    ├── frontmatter/dash4.md
    ├── frontmatter/empty.md
    ├── frontmatter/rule.md       水平線で始まる文書（Front Matter ではない。E2E-414）
    ├── frontmatter/dots.md       途中に YAML の終わりの印（...）がある Front Matter（E2E-414）
    ├── node_modules/ignored.md
    ├── vendor/ignored.md
    ├── .hidden/ignored.md
    └── generated/           生成する。コミットしない
        ├── README.md        生成物である旨の注意書き
        ├── large-12mb.md
        ├── large-60mb.md
        ├── large-1mb.md     編集モードを始めたときの描き直しの時間（E2E-381）
        ├── long-sections.md 節の長い文書（アウトラインの強調。E2E-253）
        ├── large-12mb.png   10 MiB 超 50 MiB 以下の画像（E2E-395）
        ├── large-60mb.png   50 MiB 超の画像（E2E-395）
        ├── huge-pixels.png  30000 x 30000 px の画像（E2E-395）
        ├── deep-nest.md
        ├── huge-table.md
        ├── large-table.md   12 列 x 3,000 行の表（表の拡大画面の待ち時間。E2E-358）
        ├── slow-plantuml.md  描き終えるまで十数秒かかる PlantUML（E2E-271）
        ├── comments-400.md  約 1 MiB で、コメントが 400 個ある文書（E2E-468）
        ├── sort/            並べ替え（E2E-249。名前・作成日時・更新日時の順がどれも違う）
        ├── many/            5,000 件のディレクトリ（E2E-249）
        └── edit/            編集モードと、ファイルを書き換える手順の検証用（-edit で中身を作り直す）
```

| ファイル | 用途 |
| --- | --- |
| `testdata/images/sample.png` | **1 x 1** の画像。`testdata/showcase.md` が相対パスで参照する（UT-214 のゴールデンと E2E-231） |
| `testdata/images/theme-light.png` / `testdata/images/theme-dark.png` | **明暗で出し分ける画像**（生 HTML の `<picture>`。FR-022, MD-072。4.172.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。どちらも **240 x 80** の PNG。明るい側は白い地に青で `LIGHT`、暗い側は黒い地に黄で `DARK` と書く（**どちらが選ばれたかを、文字で見分ける**）。`testdata/showcase.md`・`testdata/smoke.md`・`testdata/e2e/README.md` が参照する |
| `testdata/images/low.png` | **広くて低い画像**（**2000 × 20**。左から右へ色が変わる）。本文の幅に縮めると高さが 10 px ほどになり、原寸表示と拡大画面のボタンが画像に収まらない。`testdata/e2e/README.md` の「低い画像とボタン」に埋め込む（E2E-236。4.175.0。[BUG-105](../bugs/2026-12-20-bug-105-image-buttons-horizontal-scroll-webkitgtk.md)） |
| `testdata/e2e/README.md` | 起動時に自動表示される文書（FR-013）。他の文書へのリンクを含む。**「リンク」の節に、`図を MarkView で開く`（`./docs/img/sample.png`）・`notes.txt を既定のアプリケーションで開く`（`./notes.txt`）・`PlantUML ファイルを開く`（`./diagrams/multi.puml`）・`取り込み用の断片を開く`（`./diagrams/part.iuml`）・`存在しない画像を開く`（`./docs/img/nosuch.png`。ファイルは置かない）・`docs フォルダを開く`（`./docs/`。ディレクトリへのリンク。4.133.0）・`WaveDrom ファイルを開く`（`./diagrams/bus.wavedrom`。4.133.0）のリンクを置く**（E2E-264, E2E-394, E2E-432。4.79.0 で、画像へのリンクの文言を「既定のビューアで開く」から改め、`testdata/e2e/notes.txt` から `testdata/e2e/diagrams/part.iuml` までの 3 つを足した。`存在しない画像を開く` は 4.80.0）。段落 2 の「フロントエンドで実行するのは Mermaid・KaTeX・PlantUML だけ」には WaveDrom を足す（4.134.0）。「ファイルツリーの確認」の節は、既定のフィルター（FR-037）で並ぶものに合わせる（`testdata/e2e/diagrams` の下は 8 つになる。4.133.0）。**最後の `段落 6` の節に、強調される見出しの名前を書かない**——現在位置は「上から 15 % の線より上にある最後の見出し」で決まり（FR-042）、末尾までスクロールしても `段落 6` とは限らない（`v1.2.0-rc.5` までのデータは `段落 6` と書いていた。4.133.0）。**「画像」の節に「大きさを持たない SVG」の小節を置き、`./images/nosize.svg` を埋め込む**（E2E-236 の確認内容 13。[BUG-029](../bugs/2026-11-09-bug-029-svg-no-size-collapsed.md)。4.91.0）。**「画像」の節の末尾に「生 HTML の画像」の小節を置き、生 HTML の `<img>` で、相対パスの `docs/img/sample.png`・`./` 付きの `./docs/img/medium.png`・`<p align="center">` の中の `./docs/img/badge.png` の 3 つを埋め込む**（E2E-236 の確認内容 14。3 つ目は中央に寄ることも見る。[BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md)・[BUG-041](../bugs/2026-11-30-bug-041-raw-html-align.md)。4.105.0。それまでの検証用データには生 HTML の画像が無く、相対パスが壊れた画像になることも、`align` が落ちることもどのケースも見ていなかった）。**「リモート画像」の小節に、取得できるリモート画像（GitHub のアイコン）と、必ず取得に失敗するリモート画像（`https://example.invalid/missing.png`。`.invalid` は名前が解決されない）を置く**（E2E-236 の確認内容 7・8。4.104.0。それまではネットワークを切断して `F5` で失敗を見ていたが、WebView が読んだ画像を使い回し、失敗の表示にならなかった）。**4.172.0 で、「画像」の節の末尾に 2 つの小節を足す**（E2E-236 の手順 13〜16。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）: 「大きさを書いた生 HTML の画像」——`<img src="docs/img/medium.png" width="50%">`・`<img src="docs/img/medium.png" width="200px">`・`<p align="center">` の中の `<img src="docs/img/medium.png" width="30%">`。「明暗で出し分ける画像」——`<picture>` を 3 つ: (1) 暗いとき `../images/theme-dark.png`、ほかは `../images/theme-light.png`。(2) 暗いとき `docs/img/wide.svg`、ほかは `docs/img/sample.png`（どちらも本文の幅を超えるので、原寸表示と拡大画面のボタンが付く）。(3) 暗いとき `../images/nosuch-dark.png`（ファイルは置かない）、ほかは `../images/theme-light.png`（**片方だけが読めない形**）。**4.175.0 で、「画像」の節の末尾に「低い画像とボタン」の小節を足す**（E2E-236 の手順 17・18。[BUG-105](../bugs/2026-12-20-bug-105-image-buttons-horizontal-scroll-webkitgtk.md)・[BUG-110](../bugs/2026-12-20-bug-110-image-buttons-table-scrollbar.md)）: `testdata/images/low.png` と、最後の行に `<img src="docs/img/medium.png" width="40">` を置いた 2 列の生 HTML の表。**「リンク」の節に「行き先が空のリンクと、文書の先頭へのリンク」の小節を足す**（E2E-264 の手順 11・12。[BUG-106](../bugs/2026-12-20-bug-106-empty-link-destination.md)）: `[行き先が空のリンク]()`・`[文書の先頭へ](#)`・`[#top のリンク](#top)` |
| `testdata/e2e/notes.txt` | **開けないファイル**（[1.7](01-overview.md)）。**ツリーに出ない**（FR-031。中の説明の「Markdown ファイルとディレクトリだけ」は、図と画像も出せるようになった今の規則に直す。4.134.0）。ダイアログ・ドロップ・起動引数では `Not a supported file:` になり（E2E-221, E2E-225, E2E-321）、リンクでは OS の既定のアプリケーションで開く（E2E-264） |
| `testdata/e2e/docs/design.md` | 相対リンクの遷移先。ツリールートを `testdata/e2e/docs` にする起点でもある |
| `testdata/e2e/docs/img/sample.png` | ローカル画像。**1600 x 300** で本文幅を超えるため縮小される（E2E-236）。**v1.1.0 からは原寸表示と拡大画面のボタンが付く**（E2E-351）。**v1.2.0 からは画像ファイルとしても開く**（E2E-264, E2E-393） |
| `testdata/e2e/docs/img/badge.png` | **80 x 20** の小さな画像。縮小されないため、**ボタンが付かない**ことを確かめる（FR-120, E2E-351） |
| `testdata/e2e/docs/img/medium.png` | **900 x 200** の画像。初期サイズのウィンドウでは本文幅に収まり、狭めると縮小される。**「縮小表示中」の判定のやり直し**を確かめる（FR-120, E2E-351） |
| `testdata/e2e/docs/img/wide.svg` | **1600 x 300 の SVG** の画像（`width` / `height` / `viewBox` を持つ。左端に `left end`、右端に `right end` の文字）。PNG と同じに縮小され、ボタンが付く（FR-120, E2E-351。**L1 の WebKitGTK は、縮めた SVG の `naturalWidth` に表示中の幅を返す**。4.138.0。BUG-070） |
| `testdata/e2e/docs/img/` | 画像だけのディレクトリ。**フィルターで画像を隠している間（既定）は、ディレクトリごとツリーに出ない**（FR-031, FR-037。E2E-241, E2E-248） |
| `testdata/e2e/diagrams/multi.puml` | **図が 5 つの PlantUML ファイル**（E2E-391, E2E-394, E2E-247）。上から: 図の外の `'` のコメント、`@startuml login-flow`（sequence 図。`Alice -> Bob : login` など）、図の外の文 `図の外の文。表示しない`、`title Class model` を持つ class 図（Graphviz を要する）、名前も `title` も無い `@startmindmap`、`@startuml(id=with-include)`（中身は `!include https://example.com/x.puml` と `A -> B` の 2 行だけ）、名前も `title` も無い構文エラーの図（`this line is not plantuml` の行を持つ）。見出しは `login-flow` / `Class model` / `Diagram 3` / `with-include` / `Diagram 5` になる（MD-086）。**描かない図（`with-include`）と構文エラーの図の原文には `login` を書かず、`example.com` は `with-include` の `!include` の行の 1 か所だけにする**（描かない図の原文は本文に出たまま残り、構文エラーの図の原文もエラー図を描き終えるまでは本文に出ていて（DSP-272）、どちらも検索の対象になる。E2E-391 の確認内容 7 の件数。4.80.0。4.105.0 で、構文エラーの図を「描かない図」に数えていたのを改めた——構文エラーの図は PlantUML のエラー図として描かれる。FR-024, E2E-391 の確認内容 2） |
| `testdata/e2e/diagrams/no-diagram.puml` | `@start…` の行が無い PlantUML ファイル（`'` のコメントと `skinparam` と `Alice -> Bob`）。`No diagrams found.` とソースが出る（E2E-391） |
| `testdata/e2e/diagrams/no-end.plantuml` | `@startuml no-end` と `Alice -> Bob : hello` だけで、`@enduml` の無いファイル（拡張子 `.plantuml` を兼ねる。MD-083, MD-086 の 4。E2E-391） |
| `testdata/e2e/diagrams/part.iuml` | 取り込み用の断片。**開けるファイルではない**——ツリーに出ず、ダイアログの `Diagrams` に出ず、リンクでは OS の既定のアプリケーションで開く（FR-025。E2E-221, E2E-241, E2E-264） |
| `testdata/e2e/diagrams/flow.mmd` | **先頭に空行を 1 つ置き**、Front Matter（`title: Flow file`）と flowchart（`Start` → `Open URL` → `End`。`Open URL` のノードに `click` で `https://example.com/mmd-click`）を書いた Mermaid ファイル（MD-087 の 2。E2E-392, E2E-394） |
| `testdata/e2e/diagrams/two.mmd` | flowchart を 2 つ書いた Mermaid ファイル。構文エラーの表示になる（MD-087 の 1。E2E-392） |
| `testdata/e2e/diagrams/blank.mermaid` | 中身が空白と改行だけの Mermaid ファイル（拡張子 `.mermaid` を兼ねる。MD-087 の 3。E2E-392） |
| `testdata/e2e/diagrams/bus.wavedrom` | **先頭に空行を 1 つ置いた**、波形（`signal`）の WaveDrom ファイル（信号 `clk` / `data` / `データの有効`、`head` に `Bus timing`。MD-091 の 2。E2E-432。4.133.0） |
| `testdata/e2e/diagrams/blank.wavedrom` | 中身が空白と改行だけの WaveDrom ファイル（MD-091 の 3。E2E-432。4.133.0） |
| `testdata/e2e/diagrams/` | 図のファイルだけのディレクトリ（PlantUML・Mermaid・WaveDrom。最後は 4.133.0）。**フィルターで図を外すと、ディレクトリごとツリーから消える**（E2E-248） |
| `testdata/e2e/images/alpha.png` | **240 x 120** の PNG。**左半分は不透明な青、右半分は完全に透明**（市松模様が見える。FR-027。E2E-393, E2E-394, E2E-247, E2E-248） |
| `testdata/e2e/images/nosize.svg` | **`width` / `height` を持たず `viewBox` だけを持つ** SVG（緑の長方形と `no size` の文字）。寸法が出ない・拡大画面・`F5` の確認に使う（UI-060, IMP-226, IMP-228。E2E-393）。**本文の幅いっぱいに出ることも見る**——画像ファイルとして開いたとき（E2E-393）と、`testdata/e2e/README.md` に埋め込んだとき（E2E-236）。[BUG-029](../bugs/2026-11-09-bug-029-svg-no-size-collapsed.md)。4.91.0 |
| `testdata/e2e/images/broken.png` | 拡張子は `.png` だが、中身は画像でない短い文字列。壊れた画像の表示になる（FR-027。E2E-393） |
| `testdata/e2e/outside/external.md` | ツリールート外への遷移先（FR-052） |
| `testdata/e2e/broken/invalid-utf8.md` | 不正な UTF-8 を含む（FR-021） |
| `testdata/e2e/plantuml-limits.md` | **PlantUML の描けないもの**を集めた文書（E2E-240）。構文エラー・`!include`・標準ライブラリ・上限（100,000 px）超え・`ditaa` と、対照として描ける図 3 つ（1 節の小さな図、**7 節の `@startsalt` の簡単なモック**（4.132.0 までは描けないものに数えていた。節の説明の「対応していない図種別です」と、冒頭の「描ける図は対照として 2 つだけ」と、末尾の「確認の観点」も直す。4.133.0）、**9 節の上限のすぐ下の図**。4.96.0。BUG-030）。**`testdata/showcase.md` と分ける**のは、あちらが GitHub と並べて目視比較する文書（MD-002）であり、失敗例を混ぜると比較する側が読みにくくなるため。**上限超えのブロック（6 節）と上限のすぐ下のブロック（9 節）は、縦に長いシーケンス図を処理系の `!while` と `!procedure` で作る**（取り込み指令ではないため拒まれない。MD-084）。実測は 6 節が上限を外して 420 × 137,640 px（区間あたり 130 回）、9 節が `413x90120`（PlantUML 1.2026.9。Windows の Chromium。6 節の値も同じ版の Windows の実測）。**同梱の 1.2026.10（v1.2.0-rc.2 の資産の更新）では、Linux の CI の描画スモークで 9 節が `343x79212` だった**（4.104.0 で書き足した。Windows の Chromium でも 1.2026.10 で測り直し、`413x90120` のまま変わっていなかった。4.135.0）。**図の高さはフォントで変わり、Linux の CI の Chrome では 1 割ほど低い**（9 節が `343x79212`）。6 節は 4.96.0 では 110 回（Windows 116,520 px・Linux 約 102,500 px）で、Linux では上限との差が 2.5% ほどしかなかったため 4.99.0 で 130 回にした。描画スモークが 9 節に見る高さの下限は 60,000 px（4.96.0 では 80,000 px で、Linux の CI で落ちた）。v1.2.0-rc.1 までの 6 節は、4096 px を超える class 図（クラス 40 個・関係を 1 行 1 本。実測 `72x4276`）だった。**連鎖（`A --> B --> C`）は class 図の文法違反であり、制限に達する前に解析が止まる。****`skinparam dpi` はこの移植版では大きさに影響しない**（[BUG-010](../bugs/2026-09-06-bug-010-plantuml-4096-testdata.md)）。**9 節の図は、`1x` でも一辺が 65,535 px を超えるため、E2E-423 の確認内容 5（どの倍率でも PNG に保存できない図）にも使う**——9 節を縮めると成り立たなくなる（4.120.0）|
| `testdata/e2e/plantuml-theme.md` | **PlantUML の `!theme`**（E2E-455。4.172.0）。見出しは節の番号で始める。1〜6 節の中身は同じ 3 行のシーケンス図とし、1 節 `!theme` 無し、2 節 `!theme cerulean`、3 節 `!theme plain`、4 節 `!theme sunlust`（**ライセンスの理由で同梱しないテーマ**。BR-042）、5 節 `!theme nosuchtheme`（無い名前）、6 節 `!theme aws-orange from https://example.com/themes`（取り込み指令として拒む。MD-084）、7 節 `!theme` の無い class 図（4〜6 節の失敗が後ろの図を止めないことを見る）、**8 節 `participant` などの宣言が無く、メッセージだけが 8 本のシーケンス図**（4.173.0。**7 節の class 図のすぐ後に置く**——処理系が前の図の種類を先に試すと、クラス図になる。[BUG-103](../bugs/2026-12-20-bug-103-plantuml-previous-kind.md)） |
| `testdata/e2e/diagram-style.md` | **図の見た目の設定**（G25。E2E-451〜E2E-454。4.172.0）。見出しは節の番号で始める: 1 Mermaid の flowchart（サブグラフと、文字の付いた線を持つ。**本来の幅が本文の幅を超え、原寸表示のボタンが出る**）、2 sequenceDiagram（`actor` を 1 人と、`Note` と、`loop` を持つ）、3 classDiagram、4 pie（4 項目。題と凡例あり）、5 **先頭の `config:` で `theme: forest` を書いた** flowchart、6 `classDef` で 1 つの箱だけを黄色にした flowchart、7 PlantUML のシーケンス図（`actor`・`database`・`alt`・`note` を持つ）、8 PlantUML の class 図（パッケージと、文字の付いた矢印を持つ）、9 **`skinparam` で背景色を自分で書いた** PlantUML、10 **`@startuml` を省いた** PlantUML（参加者の宣言の無い 2 行のシーケンス図。8 節の class 図より後に置く。4.173.0）、11 **3 行目に誤りのある** PlantUML、12 `@startsalt` のモック、13 WaveDrom の `signal`（データのマス `3` `4` `5` を持つ）、14 `config.skin` が `narrow` の `signal`（13 節と同じ波形）、15 `type` で色を付けた欄のある `reg`、16 段落（`見比べの文字` を含む）と GFM の表、**17 入れ子の囲みのある Mermaid**（状態遷移図の、状態 `Busy` の中の状態 `Writing` が中に状態を持つものと、名前空間 `Shapes` で囲んだクラス図。囲みの地が、内側も外側も、選んだ見た目と色のとおりになることを見る。4.187.0。[BUG-127](../bugs/2026-12-26-bug-127-mono-subgraph-tint.md)・[BUG-131](../bugs/2026-12-26-bug-131-nested-state-tint.md)）、**18 リンクのある図**（箱の中・`note`・矢印・黄色く塗った箱の中にリンクのある PlantUML の class 図と、URL を付けた項目と付けない項目を種類ごとに並べたガント。4.331.0。`click` で URL か説明を付けた部品のフローチャートは 4.332.0。[BUG-241](../bugs/2027-01-01-bug-241-diagram-link-color-dark.md)）、19 スクロールのための本文。**`showcase.md` と分ける**のは、あちらが GitHub と見比べる文書（MD-002）であり、設定を変える手順を混ぜないため |
| `testdata/e2e/media.md` | **図と画像の拡大表示**（G15）。1 節 横に広い Mermaid の flowchart（ノードを横に 20 個並べ、本来の幅が本文の最大幅（1076 論理ピクセル。4.150.0 までは 980）を超える）、2 節 描画に失敗する Mermaid、3 節 PlantUML の構文エラー（**原文は `testdata/e2e/png.md` の 3 節と同じにする**——`v1.2.0-rc.5` までは同じ `Alice ->` で、エラー図にならず、「エラー図にも拡大画面のボタンが出る」（E2E-351）を確かめていなかった。[BUG-056](../bugs/2026-12-13-bug-056-png-error-diagram-testdata.md) と同じ形。4.133.0）、4 節 `testdata/e2e/docs/img/sample.png`、5 節 `testdata/e2e/docs/img/badge.png`、6 節 存在しない画像、7 節 リンクで囲んだ `testdata/e2e/docs/img/sample.png`、8 節 `testdata/e2e/docs/img/medium.png`、9 節 描画に成功する PlantUML の図、10 節 `!include` を含み描画しない PlantUML、**11 節 透過した部分のある `./images/alpha.png`**（埋め込み画像には市松模様を敷かないことを見る。E2E-393。4.79.0。`testdata/e2e/docs/img/sample.png` は透過していないため見分けられない）、**12 節 `testdata/e2e/docs/img/wide.svg`（本文の幅より大きい SVG の画像。E2E-351。4.138.0。[BUG-070](../bugs/2026-12-14-bug-070-svg-image-natural-size-webkitgtk.md)）**、13 節 スクロールのための本文（4.78.0 までの 11 節、4.137.0 までの 12 節。E2E-353 の手順 16 が 9 節の図をスクロールするために使う。4.80.0 で番号を書いた——4.79.0 の定義は、コミット済みの 11 節を差し替えるとも読めた）。**Mermaid のブロックは 1・2 節の 2 つだけにする**——E2E-354 の確認内容 3 は、1 節を消した後に残る Mermaid が描画に失敗する 2 節だけであることを前提にしている（描画に成功する Mermaid が後ろにあると、拡大画面がそちらへ差し替わる。FR-120 の「同じ対象」） |
| `testdata/e2e/alert-box.md` | **中の HTML の開きと閉じがそろわない Alert**（4.261.0。MD-040。[BUG-189](../bugs/2026-12-29-bug-189-alert-box-end.md)）。`<div>` の閉じ忘れ 2 つ、余分な `</div>`、3 つの引用に分けて書いた 1 つの表、種別の後ろに空白をはさんで `<div>` を書いた Alert 3 つ（4.308.0。[BUG-227](../bugs/2026-12-30-bug-227-alert-space-before-block-tag.md)）と、後ろの画像・タスク・表・コード。**`showcase.md` に入れない**——1 か所でもあると文書の全体を作り直すので、ふつうの経路のゴールデン（UT-214）が失われる |
| `testdata/e2e/long-line.md` | 長い行のあるコードブロック 4 つと、コピーボタンの重なりを見るコード（4.316.0。[BUG-232](../bugs/2026-12-31-bug-232-copy-button-over-code.md)。E2E-291 の手順 4〜9）——**1 行目が本文の幅より長い 1 行のコードと、表の 2 つのセルの中の、1 行目がいちばん長いコード（左は `<pre lang>`、右は囲みのコード）。どれも行の終わりは `end`**。いちばん下に、1 行だけの長い Mermaid の図（行の終わりは `finish`。コードの表示で見る）。上の 4 つ: 1 つ目は YAML で、2 行目が 1 万字の数の並び（色を付けない）。2 つ目は YAML で、2 行目が 2,256 字の 1 つの文字列（色を付ける。中身は見本）。3 つ目は Java、4 つ目は Markdown の中の YAML で、どちらも 1 万字の数の並び（色を付けない。4.257.0）（4.256.0。[BUG-184](../bugs/2026-12-29-bug-184-long-yaml-line-highlight.md)・[BUG-185](../bugs/2026-12-29-bug-185-long-line-highlight-other-languages.md)） |
| `testdata/e2e/endless-highlight.md` | 色付けの部品が終わらないか失敗する書き方のコードブロック 5 つ。`jungle`・`squid`（色を付けない）・注釈の中に `/*` のある `yang`（色を付けない）・ふつうの `yang`（付ける）・名前の続かない `exception` のある `sml`（付ける）と、最後の段落（4.258.0。[BUG-186](../bugs/2026-12-29-bug-186-endless-highlight.md)） |
| `testdata/e2e/tables.md` | **表の並べ替え**（G16）。1 節 `Name` と `Amount`（`1,234` / `10%` / `-1.5` / `2500` を含む。**`2500` は `,` を無視しない誤りを並びに出すための値**——4.103.0 までの `250` では、`1,234` を文字列として扱っても昇順・降順とも正しい並びと同じになった。4.104.0）、2 節 `item2` / `item10` / 大文字小文字 / 数値と文字列が混ざる列、3 節 空のセルを含む列と同じ値の行、4 節 本体が 1 行の表、5 節 生 HTML の表、6 節 見出しの文字が長い表 |
| `testdata/e2e/contextmenu.md` | **右クリックメニュー**（G17）。1 節 リンクと「期待」の列を並べた表（`./docs/design.md#api`、`./設計.md`、参照リンク、`<https://example.com/p>`、`www.example.com/p`、`<foo@bar.com>`）、2 節 生 HTML の `<a href="https://example.com/raw">`、3 節 見えている文字とリンク先が違うリンク、4 節 生 HTML で `data-link` を偽装した `<a href="https://example.com/real" data-link="0123456789abcdef:https://example.com/fake">`、太字とリンクを含む段落、スクロールできる長さの本文 |
| `testdata/e2e/id-collision.md` | **文書の id と画面の id の衝突**（E2E-327, BUG-011）。**上から次の順に置く。** 見出し `App` / `Tooltip` / `State screen` / `Status message` / `Status path` / `Status meta` / `Overlay` / `Dropzone` / `Editor open` / `Contextmenu` / `Expand view` / `Editmode badge` / `Viewer frame` / `Treefilter` / `Contextsubmenu` / `Tree root name` / `Treesort` / `Pngpanel`（`Treefilter` から 3 つは 4.79.0、後ろの 2 つは 4.119.0。**続けて `Commentpane` / `Commentbubble` / `Commentbtn` / `Diagramstyle` の 4 つを足す**（4.172.0。コメントペイン・吹き出し・`Comment` のボタン・図の見た目の枚の id）。本文より後ろに置く v1.2.0 の要素の id と、右クリックメニューの出し分け（IMP-249）に使う id。E2E-327 の IMPORTANT）、見出し `Status`（直後に PlantUML の sequence 図）、見出し `cy`（直後に Mermaid の mindmap）、ラベルに `<span id='tooltip'>tooltip label</span>` を書いた Mermaid の flowchart、**その後に**生 HTML の `<div id="status">raw html status</div>`、脚注、`[→ Tooltip](#tooltip)` / `[→ Overlay](#user-content-overlay)` / `[→ 脚注](#user-content-fn:1)` / `[→ 画面の id](#statusbar)` のリンク、スクロールできる長さの本文。**アプリと同梱資産の id と同じ名前を、意図して置く。** **`Status` の見出しを `<div id="status">` より前に置く**——逆にすると、修正の前でも PlantUML のログが div の方へ書かれ、症状が出ない |
| `testdata/e2e/mermaid.md` | **Mermaid 図**（E2E-234）。1 節 `click` とラベルのリンクを定義した flowchart（`click` の URL へのリンク、`click` のコールバック、ラベルに書いた HTML のリンクの 3 種）、2 節 sequenceDiagram、3 節 classDiagram、4 節 構文エラーの Mermaid、5 節 4 節の後に置いた正常な flowchart（構文エラーが後ろの図の描画を妨げないことを見る）、6 節 題（`title:`）と長いラベルのある flowchart（4.158.0。E2E-234 の手順 12）、7 節 `<kbd>` を書いたラベル（4.281.0。手順 16）、8 節 折り返せない長い語と `<code>` を書いたラベル（4.293.0。手順 17）、9 節 `click` で URL を付けた、四角以外の形のノードと、枠の色を書いた図（4.322.0。手順 6）。**`testdata/showcase.md` と分ける**のは、あちらが GitHub と並べて目視比較する文書（MD-002）であり、描画に失敗する図を混ぜないため |
| `testdata/e2e/wavedrom.md` | **WaveDrom 図**（G23。E2E-431, E2E-433。4.133.0）。見出しは節の番号で始める。1 節 `signal`（入れ子のグループ・データのマス `3` `4` `5`（**どのマスにも `data` で文字を入れる**）・`edge` の矢印と矢印の上の文字・`head` / `foot`。**`wave` は 10 文字までとし、初期サイズのウィンドウ（1280 × 860）でも縮小されない幅にする**——縮小されると原寸表示のボタンが付き、E2E-433 の確認内容 2 と合わない。4.134.0）、2 節 `reg`、3 節 `assign`、4 節 形の違い（**6 つとも同じ波形**にし、`3`〜`9` のデータのマスに文字を入れる。**`wave` は 10 文字までとし、`default` の形でも縮小されない幅にする**——縮小されると、形ごとの幅の違いを見比べられない。4.134.0。`config.skin` が `default` / `narrow` / `narrower` / `narrowerer` / `lowkey` の 5 つと、`dark`——`dark` は形の指定とみなさず、テーマに従う。MD-088。**データの信号は 3 本に分け、1 マスを 3 区間にする**——1 本に `3`〜`9` を並べると、`narrowerer` で中の文字が重なって読めない。4.135.0）、5 節 長い日本語の信号名（`書き込み許可の信号` など。左端が切れないことを見る）、6 節 **式で書いた原文**（`{ signal: (document.body.style.filter = 'invert(1)', [{ name: 'a', wave: '01' }]) }`——**実行されると、ウィンドウ全体の色が反転する**。`outline` や `border` の枠にしない——`body` の外側に描かれて画面の外になり、実行されても見えない。**用意するときに、この代入を開発者ツールで実行して、反転が見えることを一度確かめる**。MD-089）、7 節 JSON5 として読めない原文（閉じの括弧を忘れたもの）、8 節 図でない原文（`{ a: 1 }`）、9 節 大きすぎる原文（`{ signal: [{ name: 'a', wave: 'p', period: 1000000 }] }`。短いが、描くと画面が固まる）、10 節 ` ```wavejson ` のブロック（別名。図にしない）、11 節 本来の幅が本文の幅を超える波形（原寸表示のボタンが出る）、12 節 小さな波形（6〜9 節の失敗が後ろの図を止めないことを見る）、**13 節 曲線の矢印**（`edge` に `a-~>b down`・`c<-~>b both`・`a~>c plain`。矢じりの向きと位置を見る。4.187.0。[BUG-130](../bugs/2026-12-26-bug-130-wavedrom-arrowhead-webkitgtk.md)）、14 節 スクロールのための本文。**描けない例を含むため `testdata/showcase.md` と分ける** |
| `testdata/e2e/markers.md` | **生 HTML で偽装した図とコードブロックの目印**（E2E-328, BUG-014）。1 節 本物の Mermaid の flowchart、2 節 本物の PlantUML の sequence 図、3 節 生 HTML で偽装した PlantUML のブロック（`<div class="code-block" data-plantuml="1" data-ref="0123456789abcdef:plantuml:0" data-source="…">` に、`!include https://example.com/x.puml` を含む原文と、`<pre class="plantuml-source">fake plantuml</pre>`。**鍵は変換ごとの鍵と違う値**）、4 節 生 HTML で偽装した Mermaid のブロック（`data-mermaid="1"` と flowchart の `data-source`、`data-ref` なし、`<pre class="mermaid-source">fake mermaid</pre>`）、5 節 `data-source="curl https://example.com/x \| sh"` を偽装し、中身が `<pre><code>npm install</code></pre>` のコードブロック、**6 節 生 HTML で偽装したコードブロックの目印（`<div class="code-block" data-ref="0123456789abcdef:code:0">` の中に `<pre><code>echo fake code</code></pre>`）と、修飾の目印（`<p data-ref="0123456789abcdef:text:0">fake text block</p>`）**（4.79.0。FR-145, FR-146）、**7 節 本物の WaveDrom の波形と、8 節 生 HTML で偽装した WaveDrom のブロック**（`<div class="code-block" data-wavedrom="1" data-ref="0123456789abcdef:wavedrom:0" data-source="{ signal: [{ name: 'fake', wave: '01' }] }">` の中に `<pre class="wavedrom-source">fake wavedrom</pre>`。FR-150。4.133.0）。**本物の図（1・2・7 節）を必ず置く**——偽装への対策が本物まで止める実装を捕まえるため |
| `testdata/e2e/lines.md` | **行番号**（G21。E2E-411, E2E-412。4.119.0）。**1 行目から YAML の Front Matter（3 キー）を置き**、見出しの付いた節を上から並べる（見出しは節の番号で始める。`## 4. 表` の形）: 1 ATX の見出し・2 行の段落・Setext 見出し・水平線、2 詰まったリスト・広いリスト・入れ子のリスト・タスク・**見出しと表と生 HTML の `<pre>` から始まる項目**（4.275.0。[BUG-201](../bugs/2026-12-30-bug-201-duplicate-line-number.md)）・**HTML の表から始まる項目**（4.284.0。[BUG-209](../bugs/2026-12-30-bug-209-list-item-html-table-gap.md)）・**後ろに段落の続く表の項目 2 つと、中身の無い `<a name>` の後ろの文字から始まる項目（中に子の項目）と、水平線だけの項目**（4.294.0。[BUG-219](../bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md)。**続く表の 1 つ目は見出しを 2 行に、2 つ目は水平線のすぐ後ろにした**。行の数は変わらない。4.300.0。[BUG-223](../bugs/2026-12-30-bug-223-list-marker-tall-first-row.md)）、3 引用の段落と Alert（`> [!NOTE]` と中の段落 2 つ。**Alert の最後の行は `> <link>`**）、4 GFM の表（見出し `Name` / `Qty`、本体 3 行。**`Name` は上から `cherry` / `apple` / `banana`、`Qty` は `10` / `3` / `7`**——どちらの列で、昇順でも降順でも並べ替えると元の順と変わり、番号が行と一緒に動くかと、並べ替えが保たれたかを見分けられる。`Name` は 4.120.0）、5 ` ```go `（中に空行を含む 5 行）・言語指定の無いフェンス・字下げ形式のコードブロック・**コードブロックから始まる項目と、`<a name>` だけの行・空行の後のコードブロック**（2 行ずつ。4.315.0。[BUG-231](../bugs/2026-12-31-bug-231-line-number-before-code.md)）、6 Mermaid の flowchart・**構文エラーの Mermaid**・PlantUML の sequence 図・数式のブロック・**WaveDrom の波形（2 行以上の原文。原文に 2 桁以上の数を書かない。4.133.0）**・**数式から始まる項目と Mermaid の図から始まる項目**（4.286.0。[BUG-211](../bugs/2026-12-30-bug-211-list-item-math-diagram-line-number.md)）、7 生 HTML の `<div>`・**`<pre lang>` と、`<div>` で包んだ `<pre lang>`・`<pre>`**（4.285.0。[BUG-210](../bugs/2026-12-30-bug-210-pre-lang-line-number.md)）・**`<div>` で包んだ HTML の表と、`<div align="center">` の後に空行を置いた Markdown の表と、`<a name>` だけの行の次の行の HTML の表**（4.295.0。[BUG-220](../bugs/2026-12-30-bug-220-wrapped-table-line-number.md)）・**`<div>` で包んだ `<h1>` と、`<a name>` だけの行・空行の後の見出しと Alert**（4.296.0。[BUG-221](../bugs/2026-12-30-bug-221-heading-line-number-after-anchor.md)）・**生 HTML の `<div>` で包んだ見出しとコードブロック**（`<div align="center">`・空行・`### …`・空行・`</div>` と、`<div>`・空行・` ```text `（2 行）・空行・`</div>`。README によくある形。E2E-412 の確認内容 2。4.125.0。**番号は、見出しでは `<div>` の行、コードではコードの各行**。4.315.0）・**空行で分かれた生 HTML の表**（`<table>` と 1 つ目の `<tr>…</tr>`、空行、2 つ目の `<tr>…</tr>` と `</table>`）・`<script>…</script>` とその直後の段落、8 閉じた折りたたみ（`<details>`。**`<details><summary>…</summary>` を 1 行に書く**——生 HTML のブロックの番号は `<details>` の行で、`<summary>` の高さに出る。E2E-412 の確認内容 4。4.120.0。中に段落 2 つ）、9 脚注の参照を持つ段落、10 スクロールのための長い本文（3 画面分）、**11 HTML コメントのすぐ後ろのブロック**（4.172.0。[BUG-098](../bugs/2026-12-20-bug-098-comment-line-number.md)）——`<!-- note a -->`・空行・表（本体 2 行）、`<!-- note b -->`・空行・詰まったリスト、`<!-- note c -->`・空行・引用、`<!-- note d -->`・空行・段落。末尾に脚注の定義（脚注の一覧は文書の末尾に描かれるため、本文の末尾の選択子は `testdata/e2e/frontmatter/toml.md` で見る。E2E-412 の確認内容 7）。**本文に 2 桁以上の数を書かない（表の `10` と、10 節・11 節の見出しの番号を除く）**——E2E-411 の手順 5 が、番号として出ている数を検索する。**行番号は仕様に書き写さない**（E2E-412 はエディタの行番号と見比べる） |
| `testdata/e2e/frontmatter/` | **Front Matter**（G21。E2E-413, E2E-414。4.119.0）。中身は下の表 |
| `testdata/e2e/png.md` | **図の PNG 保存**（G22。4.119.0）。見出しの付いた節: 1 日本語のラベルの Mermaid の flowchart（HTML のラベル。**ノードを横に並べ、本来の幅が本文の幅を超える**——原寸表示のボタンも出る。FR-120）、2 PlantUML の sequence 図（日本語のメッセージ）、3 PlantUML の構文エラー（エラー図。**原文は `this line is not plantuml` の行を持つもの**——`v1.2.0-rc.5` までの `Alice ->` は、PlantUML 1.2026.10 が図として描き、エラー図にならなかった。[BUG-056](../bugs/2026-12-13-bug-056-png-error-diagram-testdata.md)。**エラー図のままであることは描画スモークが見る**。UT-827。4.133.0）、4 構文エラーの Mermaid、5 `!include` を含む PlantUML（描かない）、6 Mermaid の sequenceDiagram（文書の中の 3 つ目の Mermaid。4 節の構文エラーの図も数える。FR-120）、7 縮小表示される画像（`./docs/img/sample.png`）、8 数式のブロック、9 スクロールのための長い本文、**10 WaveDrom の波形（日本語の信号名を持つ。4.133.0）**。**10 節の後ろに、E2E-425 の手順 8 と 11 が書き足す最後の段落を置く**（`v1.2.0-rc.5` では 9 節の末尾にある「この段落が最後の段落です。」の段落を移す。4.134.0）。**`-edit` が `testdata/e2e/generated/edit/work/png.md` へ写し、ケースはその写しを開く**——保存ダイアログの初めのディレクトリは表示中の文書のディレクトリであり、コミットされたディレクトリへ保存しないため（E2E-206） |
| `testdata/e2e/node_modules/` `testdata/e2e/vendor/` `testdata/e2e/.hidden/` | 除外されるディレクトリ。**ツリーに出ないこと**（FR-031, E2E-241） |
| `testdata/e2e/generated/` | `testdata/e2e/generated/large-12mb.md`（12 MiB。確認画面。見出しは `## 第 <n> 節`）・`testdata/e2e/generated/large-60mb.md`（60 MiB。上限超過）・**`testdata/e2e/generated/large-1mb.md`**（約 1 MiB。段落・リスト・タスク・表を繰り返した文書。編集モードを始めたときの描き直しの時間を見る。E2E-381。**行番号を出したままの表示の時間も見る**。E2E-412。見出しが約 1,000 個あるので、アウトラインの速さと見出しの行の高さも見る。E2E-253）・**`testdata/e2e/generated/long-sections.md`**（**節の長い文書**。見出し `## 節 1`〜`## 節 10` の 10 節で、1 節に `節 <n> の段落 <m>` で始まる段落を 60 個置き、どの節も 3 画面より長くする。見出しの無い所から別の見出しの無い所へ一気に動かしたときの、アウトラインの強調を見る。E2E-253, [BUG-061](../bugs/2026-12-13-bug-061-outline-highlight-stuck.md)。4.133.0）・**`testdata/e2e/generated/large-12mb.png`**（10 MiB 超 50 MiB 以下の、画像として読める PNG。**圧縮の効かない乱数の画素で、WebView が確実に解ける画素数にする**（例: 2048 x 1600 の RGBA。単色で画素数を増やして大きくすると、`testdata/e2e/generated/huge-pixels.png` と同じく解けないことがある。4.80.0）。E2E-395）・**`testdata/e2e/generated/large-60mb.png`**（50 MiB 超。中身は画像でなくてよい。E2E-395）・**`testdata/e2e/generated/huge-pixels.png`**（**30000 x 30000 px** の 1 色の PNG。ファイルは小さい。E2E-395）・`testdata/e2e/generated/deep-nest.md`（1000 段の入れ子）・`testdata/e2e/generated/huge-table.md`（巨大な表）・**`testdata/e2e/generated/slow-plantuml.md`**（**描き終えるまで十数秒かかる PlantUML**。重い図を 60 枚並べ、最後に上限（100,000 px）を超える図を置く（4.96.0。PlantUML 1.2026.9 で 1 枚の時間が縮み、16 枚では検索を打つ前に描き終えうるため増やした。BUG-030）。**探す語 `zzqpending` は冒頭の段落と最後の図の最初のメッセージの行にだけある**。図が出るまでの間に検索できることがこのデータの目的である。E2E-271, [BUG-017](../bugs/2026-09-18-bug-017-search-hits-before-rendering.md)）と、生成物である旨の `testdata/e2e/generated/README.md`（FR-016, FR-111, FR-080。**`large-12mb.md の第 500 節を開く`（`./large-12mb.md#第-500-節`）のリンクを置く**——確認画面を挟んでも、リンクの見出しへ移ることを見る。E2E-322。4.133.0）。**`testdata/e2e/generated/comments-400.md`**（約 1 MiB。`testdata/e2e/generated/large-1mb.md` と同じ組み立ての本文に、**決まった形のコメントを 400 個**付けたもの——350 個は末尾に、50 個は文書の途中に散らす（**そのうち 3 個は、文書の中ほどの段落 `続けて消す段落` のすぐ後ろに並べ、この段落の行全体に付ける**。文は `k1`・`k2`・`k3`。E2E-468 の手順 6）。文字を選んだ形・行全体の形・行番号だけの形を混ぜ、20 個は元の文字が見つからないものにする。E2E-468。4.172.0。**4.187.0 で、決まった間隔で色と完了の印を付けた**——未完了 361（黄 310・赤 51）・完了 39（どれも黄。`v1.2.0-rc.8` までの形で書く）。`k1`〜`k3` には付けない）・**`testdata/e2e/generated/large-table.md`**（**12 列 × 3,000 行の GFM の表 1 つ**。表の拡大画面を開くときと閉じるときの待ち時間を見る。FR-126。E2E-358。4.187.0）・**`testdata/e2e/generated/sort/`**（並べ替え。E2E-249。下の表）と **`testdata/e2e/generated/many/`**（`f0001.md`〜`f5000.md` の 5,000 件。更新日時を名前の順に 1 秒ずつ新しくする。E2E-249 の手順 12。4.119.0） |
| `testdata/e2e/generated/edit/` | **編集モードと、ファイルを書き換える手順と、図の PNG 保存の検証用**（G18, G20, G22 ほか。E2E-206）。**書き換えられるため、ケースの前に `-edit` で作り直す。** 中身は下の表 |
| `testdata/showcase.md` | 全対応記法。**BR-053 が定める `testdata/showcase.md` をそのまま使う**。**v1.2.0 で、取り消し線のタグ（`<strike>`・`<s>`。4.78.0。`<del>` は 4.79.0——FR-146 が書くタグであり、GitHub と見比べる）と 7 色の文字色の `span`（4.78.0）と、リストの項目の中の `> [!NOTE]` と引用の中の `> > [!WARNING]`（入れ子の Alert。4.79.0。BUG-025）を足す**（BR-053。実装の段階。E2E-231, E2E-233, E2E-281）。**次の rc の実装で、体裁の拾い漏らしの見本（項目の間を空行で分けたタスクリスト・生 HTML の `<pre>` / `<dl>` / `<samp>`・行の中の `<sup>` と `<sub>`・引用の中のコードブロック）、生 HTML の表の属性の見本（`colspan` / `rowspan` / `valign` / `width`、大文字の `align="CENTER"`）、大文字の `<img align="RIGHT">`、WaveDrom のブロック 3 つ（`signal` / `reg` / `assign`）、GitHub が体裁を付けない要素の見本（`<u>` `<small>` `<cite>` `<time>` `<figure>` `<figcaption>`。`<abbr>` は既にある）を足す**（4.133.0。`<img>` は 4.134.0。UT-214。E2E-231, E2E-281, E2E-292）。**4.155.0 で、本文より広い画像を左に寄せた見本（`<img src="images/sample.png" align="left" width="2000" height="40">`）を、その `<img>` の段落の次に足した**（E2E-231 の確認内容 39 と BR-055 の道具が見る。BUG-078）。**4.157.0 で、「折りたたみ」の節に `<details open>` の見本を足した**（E2E-231 の確認内容 40。BUG-081。**中の文に、E2E-271 の手順 7 で探す語を入れない**）。**4.172.0 で、生 HTML の画像の大きさ（`%`・`px`）・`<picture>`・決まった形のコメント（途中と末尾）・中身の無い `<!-- -->` の見本を足す**（中身は UT-214。E2E-231 の手順 7 と、BR-055 の道具が見る。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)・MD-093）。**見本の形**（直っていなければ目で分かる形にする。4.134.0）: 空行で分けたタスクは、`- [ ]` と `1. [ ]` の 2 つのリスト。`<sup>` と `<sub>` は、`GitHub view` の幅（1012 px）でも 3 行以上になる段落の、途中の行に置く（前後の行と間隔を比べる。いまの 1 行の段落では比べられない）。引用の中のコードブロックは、言語を指定しない（色が付くと、引用の文字の薄い色と見分けられない）。`valign` は、隣のセルを `<br>` で 3 行にした行に、`top` と `bottom` を 1 つずつ。`align="CENTER"` は、上下の行の文字が長い列の、短い文字のセル。`<img src="images/sample.png" align="RIGHT" width="64">` は、後ろに 3 行以上の文字を続ける。WaveDrom は文書の最後（PlantUML の節の後）に置き（UT-214）、1 つ目の `signal` は原文を `{ signal:` で始めて（E2E-292）、データのマス `3` `4` `5` に `data` で文字を入れる（E2E-281 の確認内容 7）。**4.187.0 で足したもの**: 絵文字の大きさの見本（GitHub が大きく出すもの `:warning:`・`⚠️`・`✈️`・`▶️`・`🅰️`・`Ⓜ️` と、まわりの文字と同じ大きさの `⚠`・`❤️`、つないだ絵文字 `🧑‍✈️`、太字・斜体の中と、表のセルの中。MD-051。[BUG-115](../bugs/2026-12-26-bug-115-text-emoji-size.md)）。**4.199.0 で、見出しのアンカーの見本と、それらへのリンクを足した**（中身は UT-214。E2E-263 の手順 6 と、BR-055 の道具が見る。[BUG-138](../bugs/2026-12-27-bug-138-heading-anchor-rules.md)）。**4.200.0 で、生 HTML の見出しの見本を足した**（同じ節。E2E-251 と E2E-263 の手順 7。[BUG-139](../bugs/2026-12-27-bug-139-raw-html-heading-anchor.md)） |
| `testdata/smoke.md` | 描画スモークテスト（BR-054）の検証用文書。**Mermaid 7 種・数式・PlantUML 2 種に加え、画像を 5 枚持つ**（読める 3 枚 + 失敗する 2 枚。IMP-226 の検査に要る。**読める 2 枚目は、固有の大きさを持たない `testdata/e2e/images/nosize.svg`**——読み込みの失敗と取り違えないことを見る。4.80.0。利用者の判断。**読める 3 枚目は、生 HTML の `<img>` に相対パスで書いた `testdata/e2e/docs/img/sample.png`**——`src` を画像の記法と同じ規則で書き換えることを見る（[BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md)。4.106.0。利用者の判断）。**3 枚目は段落で包まない HTML ブロックとして書く**（段落は Go が付ける。4.181.0）——段落の中に書くと、修飾できるブロックの並び（UT-815）と見える文字の照合（UT-817）に生 HTML の画像が入る）。**代替テキストの文字列は `scripts/smoke` が名前で探す**——変えるときは両方を直す。**v1.1.0 で `Status` の見出し、ラベルに `id` を書いた Mermaid の図、GFM の表（本体 2 行以上と 1 行）とタスクとリンク、生 HTML で書いた偽の目印（`data-ref` と `data-link` の、別の鍵・鍵なし・形の崩れたもの）、生 HTML で偽装した Mermaid / PlantUML のブロック（別の鍵の `data-ref`・鍵なし・形の崩れた `data-ref`。UT-815 のケース 9 は図のブロックにも 4 種類の由来を求める）と、`data-source` を偽装したコードブロックを足す**（BR-054, UT-813, UT-815, BUG-014）。偽の目印の出現順は `scripts/smoke` が持つ一覧と揃える。**v1.2.0 で、フェンス付きのコードブロック、生 HTML で偽装したコードブロックと修飾の目印（`code` / `text`）、見える文字の数え方（IMP-123 の表）の各行を含む段落を足す**（BR-054, UT-815, UT-817）。**4.118.0 で、先頭に YAML の Front Matter を置き、生 HTML で書いた偽の Front Matter の器（別の鍵・鍵なし・形の崩れた `data-ref`）と、別の鍵の `data-line` を書いた段落を足す**（BR-054, UT-815 のケース 26〜32。利用者の判断。**Front Matter は 1 行目に置く**——Go が器を出すのは 1 行目から始まる Front Matter だけである。MD-073）。**Front Matter の中身は 3 キー**（`title`（文字）・`tags: [smoke, e2e]`（見出しの無い 1 行の表になる）・`owner: {name: markview, role: test}`（横の表になる）。4.121.0。テストの先行実装で決めた。利用者の判断）——`scripts/smoke` の一覧（表とセルの数。UT-815 のケース 9）はこの形で数えている。**キーを足す・消すときは一覧も直す**。**4.133.0 で、WaveDrom のブロック（`signal` を 2 つ（標準の形と、`config.skin` が `narrow` のもの。どちらも `3`〜`9` のデータのマスと、`edge` の線を、**先のあるもの（`a~>b`）と先の無いもの（`c~d`）の両方**持つ——WaveDrom は、先の無い線だけを別の青で描く。UT-825。4.134.0）/ `reg` / `assign`・代入の式で書いた原文・上限を超える原文）と、生 HTML で偽装した WaveDrom のブロック（別の鍵・鍵なし・形の崩れた `data-ref`）を足す**（BR-054, UT-815, UT-825, UT-826）。**取り込み指令で拒む PlantUML のブロックも 1 つ足す**（`@startuml rejected`。描けないブロックの理由の行を `GitHub view` の間は出さないことを見る。UT-826 のケース 11・13。4.135.0。テストの先行実装で決めた）。**4.172.0 で、`<picture>`（明るい側が `images/theme-light.png`、暗い側が `images/theme-dark.png`。代替テキストは `picture sample`。**1 つ目の `<source>` に、暗いときの条件と満たせない幅の条件を組み合わせた、ファイルの無い `images/nosuch-dark.png` を置く**——明暗の条件だけを読み替え、ほかの条件を残すことを見る。UT-811 のケース 20。4.173.0 で書き足した）を 1 つ、段落で包まない HTML ブロックとして足す**（UT-811 のケース 15〜19。**読める画像 3 枚と失敗する画像 2 枚の数には入れない**）。**図は、原文の書き出しと中の語（`skin: "narrow"`・`smokeWaveProbe`・`period: 1000000`）で見分ける**（`scripts/smoke/wave.go`）——変えるときは両方を直す。**4.187.0 で足したもの**: 1 つ目の flowchart に `click` で URL を付けたノード（影と文字の色。[BUG-117](../bugs/2026-12-26-bug-117-github-view-actor-shadow.md)）、大きく出す絵文字を含む段落（見える文字の数え方が変わらないこと。MD-051）、2 つの波形の `edge` に曲線の矢印（`a-~>d`・`b<-~>d`・`b~->c`。BUG-130） **4.250.0 で、GitHub が文字だけで出すリンクの段落を末尾に足した**（[BUG-178](../bugs/2026-12-29-bug-178-colon-in-link-target.md)。Markdown の 3 つ・生 HTML・別の鍵で装ったもの） **4.251.0 で、脚注の参照の段落に、書き手が脚注と同じ `class` を書いた参照を足した**（[BUG-179](../bugs/2026-12-29-bug-179-author-footnote-class.md)。見える文字の数え方がそろうこと） **4.274.0 で、題の無い折りたたみをセルに書いた表を末尾に足した**（[BUG-200](../bugs/2026-12-30-bug-200-details-without-summary.md)。足した題を見える文字に数えないこと） **4.284.0 で、HTML の表から始まる項目のリストを末尾に足した**（[BUG-209](../bugs/2026-12-30-bug-209-list-item-html-table-gap.md)。表・入れ子で包んだ表・表の無い `div`・題のある表の 4 つ） **4.294.0 で、中身の無い `<a name>` の後ろの文字から始まる項目と、水平線だけの項目を末尾に足した**（[BUG-219](../bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md)。印を置く行の印が付くこと） |

- **`testdata/showcase.md` を E2E 用に複製しない。** BR-053・UT-214・E2E で同じ 1 つのファイルを使う。複製すると、記法を追加したときに片方だけが更新される。

**`testdata/e2e/frontmatter/` の中身**（コミットする。E2E-413, E2E-414。4.119.0）

| ファイル | 内容 |
| --- | --- |
| `testdata/e2e/frontmatter/yaml.md` | YAML の Front Matter（`title: Front matter sample` / `draft: yes` / `published: 2021-06-03 00:00:00 +09:00` / `updated: 2021-06-03` / `count: 1_000` / `created: 2018-11-11 00:00:00`（時差の無い日時）/ `empty: ~` / `quoted: "yes"` / `formula: 式 $E = mc^2$ と、文字のままの$100$`（4.219.0） / `tags: [markdown, viewer]` / `author:`（`name: Alice` と `mail: alice@example.com`）/ `nested: { outer: { inner: 入れ子の表の中の表 } }`（4.252.0。BUG-180）/ `note: \|`（2 行））。**別名（`&` / `*`）を書かない**——GitHub は別名のある Front Matter を表にせず、エラーと原文を出すため、見比べられなくなる（`v1.2.0-rc.5` まではここにあった。[BUG-055](../bugs/2026-12-13-bug-055-front-matter-alias-github.md)。別名は `testdata/e2e/frontmatter/alias.md` に分ける。4.133.0）。本文は見出し（`# Front Matter の確かめ`。**`Front matter sample` を見出しに書かない**——E2E-413 が件数を数える）・`Front matter sample` を 1 回だけ含む段落（1 節）・GFM の表（2 節。編集モードでセルを開く）・スクロールのための本文・**最後の節に生 HTML で装った器**（`<div class="front-matter"><div class="front-matter-table">偽の表</div><div class="front-matter-source">偽の原文</div></div>`。鍵の合わない器は切り替えない。NFR-030） |
| `testdata/e2e/frontmatter/alias.md` | 別名を使った YAML の Front Matter（`title: Alias sample` / `base: &base {x: 1, y: 2}` / `merged:`（`<<: *base` と `y: 3`））と見出し・段落 1 つ（E2E-413。**MarkView は表にし、GitHub は表にしない**——受け入れた違い。MD-003, MD-073。4.133.0）。**閉じの `---` の後ろに空行を 3 行置く**（4.273.0。[BUG-199](../bugs/2026-12-30-bug-199-front-matter-error-blank-lines.md)） |
| `testdata/e2e/frontmatter/escape.md` | 二重引用符の中に `\'` のある YAML の Front Matter（`title: Escape sample` / `tags: ["Math", "Smale\'s Problems", "数式 $x$"]`）と見出し・段落 2 つ（E2E-413。**既定の表示は表にし、GitHub は表にしない**。MD-003, MD-073。4.259.0。[BUG-187](../bugs/2026-12-29-bug-187-yaml-quote-escape.md)） |
| `testdata/e2e/frontmatter/toml.md` | TOML の Front Matter（`title = "TOML sample"` / `formula = "式 $E = mc^2$ と、文字のままの$100$"`（4.219.0） / `count = 0x1F` / `date = 1979-05-27 07:32:00` / `tags = ["a", "b"]` / `author.name = "Bob"` / `[server]` の `port = 8080` / `[[items]]` を 2 つ（`name = "one"` と `name = "two"`））と、見出しと段落 1 つ。**最後の段落の後ろに `<link>` だけの行**（脚注の無い文書の末尾の選択子。DSP-121。E2E-412 の確認内容 7。**4.171.0 までは HTML コメント `<!-- end -->` だった**——注釈だけのブロックには行番号の目印を付けなくなる（[BUG-098](../bugs/2026-12-20-bug-098-comment-line-number.md)）ので、目印が最後に残る形を確かめられなくなる。`<link>` はサニタイズで消え、目印だけが残る。4.172.0） |
| `testdata/e2e/frontmatter/toml-image.md` | TOML の Front Matter（`title = "TOML with image"` と、注釈の行 `# 注 https://example.com/toml-noteを見る`）と、見出し・`![badge](../docs/img/badge.png)` の段落。**生 HTML と HTML コメントを 1 つも書かない**——書くと [BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md) の形にならない（E2E-413。[BUG-099](../bugs/2026-12-20-bug-099-toml-body-url-range.md)。4.172.0） |
| `testdata/e2e/frontmatter/broken-yaml.md` | 3 行目が閉じていないフロー形式のリスト（`tags: [a, b`）の YAML と見出し（E2E-414。**`GitHub view` での見え方は E2E-413**。4.282.0） |
| `testdata/e2e/frontmatter/broken-toml.md` | 3 行目が値の無い式（`count =`）の TOML と見出し（`Cannot read the front matter as TOML (line 3).`） |
| `testdata/e2e/frontmatter/deep.md` | 一番外の `a` の値に、フロー形式のリストを 32 重に入れた YAML（深さ 33。MD-073 の上限を超える）と見出し |
| `testdata/e2e/frontmatter/inner-dash.md` | 開きの区切りが `---` の後ろに空白 1 つ、中に `-` だけの行と `title: inner dash`、閉じの区切りが `---` の後ろに空白 2 つ（[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md) の (c)・(d)。読めない YAML）と見出し |
| `testdata/e2e/frontmatter/dash4.md` | 1 行目が `----`（`-` 4 つ）、`title: not front matter`、`---`、見出し（Front Matter ではない。BUG-042 の (b)） |
| `testdata/e2e/frontmatter/empty.md` | `---` と `---` と見出し（Front Matter ではなく、2 本の水平線。4.242.0） |
| `testdata/e2e/frontmatter/rule.md` | `---` の間に見出しと段落、後ろに見出しと段落（Front Matter ではなく、水平線と本文。4.242.0。[BUG-171](../bugs/2026-12-29-bug-171-leading-rule-not-front-matter.md)） |
| `testdata/e2e/frontmatter/dots.md` | `title` と `tags` の後ろに `...` だけの行、その後ろに YAML として読めない文章、`---`、見出しと段落（表になるのは `...` の手前まで。4.255.0。[BUG-183](../bugs/2026-12-29-bug-183-yaml-end-marker.md)） |

**`testdata/e2e/generated/sort/` の中身**（`go run ./scripts/gentestdata` が作る。E2E-249。4.119.0）。**名前の順・作成日時の順・更新日時の順が、逆順も含めてどれも違うように作る**——基準を変えても並びが変わらなければ、その基準が効いていない（4.120.0 で作る順を改めた。4.119.0 の順は名前のちょうど逆で、作成日時の降順が名前の昇順と同じ並びだった）。

| 項目 | 作る順（作成日時） | 更新日時（`os.Chtimes`。UTC の正午） |
| --- | --- | --- |
| `testdata/e2e/generated/sort/dir1/`（中に `testdata/e2e/generated/sort/x.md`） | 1 | 2022-06-01 |
| `testdata/e2e/generated/sort/dir10/`（中に `testdata/e2e/generated/sort/x.md`） | 2 | 2023-06-01 |
| `testdata/e2e/generated/sort/dir2/`（中に `testdata/e2e/generated/sort/x.md`） | 3 | 2021-06-01 |
| `testdata/e2e/generated/sort/b.md` | 4 | 2023-01-01 |
| `testdata/e2e/generated/sort/a2.md` | 5 | 2020-01-01 |
| `testdata/e2e/generated/sort/C.md` | 6 | 2021-01-01 |
| `testdata/e2e/generated/sort/a10.md` | 7 | 2022-01-01 |

- **1 つ作るごとに 1 秒以上空ける**（作成日時を同じにしない。同じだと名前の昇順で並び、作成日時の並びを見分けられない）。**更新日時は、7 つすべて（ディレクトリの中の `x.md` を含む）を作り終えてから、名前の昇順（`dir1` → `dir2` → `dir10` → `a2.md` → `a10.md` → `b.md` → `C.md`）で設定する**——中にファイルを作るとディレクトリの更新日時が変わるため。また L1 では `os.Chtimes` が状態の変更日時（ctime）を今の時刻にするので、**作る順と違う順で設定すると、ctime を作成日時と取り違える実装**（IMP-136 の「`Ctim` を作成日時に使わない」に反するもの）**で作成日時の並びが名前の順になり、見分けられる**（4.120.0）。ディレクトリに `x.md` を置くのは、表示する種類を含まないディレクトリがツリーに出ないため（FR-031）。**時刻を UTC の正午にする**のは、ツールチップ（ローカルの時刻）の日付が時差で変わらないようにするためである。
- 作り直すと作成日時は作り直した時刻になるが、順は同じである。

**`testdata/e2e/generated/edit/` の中身**（`go run ./scripts/gentestdata -edit` が作る。G18（E2E-381〜E2E-388）と G20（E2E-401〜E2E-405）と G22（E2E-421〜E2E-425）と **G26（E2E-461〜E2E-467。4.172.0）**と、G23〜G25 の一部と、ファイルを書き換える手順を持つケースと、ダイアログの初めの場所を見るケース（E2E-221, E2E-324, E2E-424）が使う。どのケースが何を使うかは、各ケースの前提条件に書く（E2E-206）。E2E-237 は `testdata/e2e/generated/edit/bytes/` を読むだけに使う）

| ファイル | 内容 |
| --- | --- |
| `testdata/e2e/generated/edit/tasks-lf.md` | 見出し `Tasks`、タスク `one` / `two` / `three`（ソースは `[X]`）/ 入れ子の内側の `nested` / 引用の中の `quoted` / `last`、コードブロックの中の `- [ ] in code`、生 HTML のチェックボックス（`raw html`）、`[先頭へ](#tasks)`、**その後にスクロールできる長さの段落**。LF |
| `testdata/e2e/generated/edit/table.md` | GFM の表（見出し `Name` / `Qty` / `Note`。本体は `apple`（`3`、`**fresh**`）/ `banana`（`10`、`tasks-lf.md` へのリンク）/ `cherry`（`7`。`Note` が補われる）/ `date`（`1`、`Note` の列にエスケープした縦棒 `x \| y`）/ `elder`（`4`）/ `Name` が空の行（`5`））と生 HTML の表。その後にスクロールできる長さの段落。LF |
| `testdata/e2e/generated/edit/invalid-utf8.md` | 不正なバイト列とタスク（編集モードを始められない。FR-140） |
| `testdata/e2e/generated/edit/readonly.md` | タスク**と GFM の表とフェンス付きのコードブロック**。**読み取り専用**（Windows は属性、Linux は `0444`）。表とコードブロックは 4.79.0 で足した（E2E-386 の確認内容 1。セルとコードブロックの編集欄が入力ごと開き直されること） |
| `testdata/e2e/generated/edit/conflict.md` | タスク `A` / `B` / `C`（E2E-386） |
| `testdata/e2e/generated/edit/undo.md` | タスク 4 つと、GFM の表 1 つ（見出し `Name` / `Qty`、本体 3 行）（E2E-387） |
| `testdata/e2e/generated/edit/carry.md` | **はじめから開いている折りたたみ（`<details open>`。見出しは `Unfolded note`。E2E-388 の手順 1。4.157.0）**・折りたたみ（中に段落とタスク。段落は `Click this paragraph` で始める（E2E-388 の手順 2）。**段落をタスクより前に置き、折りたたみを表と図より前に置く**——E2E-388 の手順 2 はその段落をクリックしてから `Tab` でチェックボックスへ移る。`<summary>`・並べ替えのボタン・図のボタンもフォーカスを受ける）・並べ替えできる表（`Qty` の列、本体 4 行。`Qty` は上から `5` / `3` / `8` / `2`）・横に広い Mermaid 図・スクロールできる長さの本文（E2E-388） |
| `testdata/e2e/generated/edit/locked/locked.md` | E2E-386 の手順 9（L1 でディレクトリの権限を落とす） |
| `testdata/e2e/generated/edit/bytes/tasks-crlf-bom.md` / `testdata/e2e/generated/edit/bytes/tasks-lf.md` / `testdata/e2e/generated/edit/bytes/tasks-cr.md` | `testdata/e2e/generated/edit/tasks-lf.md` と同じ項目を、それぞれ **BOM と CRLF・末尾に改行なし** / **LF** / **CR だけ・YAML の Front Matter 付き** で書いたもの（E2E-385） |
| `testdata/e2e/generated/edit/bytes/table-crlf.md` | `testdata/e2e/generated/edit/table.md` と同じ表を CRLF で書いたもの（E2E-385） |
| `testdata/e2e/generated/edit/bytes/` の 4 つ（タスクと表）の末尾 | **日本語の行を 1 つ持つ**（4.70.0。E2E-237 の確認内容 1）。**BOM・CRLF・CR と多バイト文字の組み合わせ**を実機で見るため。**行を足すだけにする**——チェックボックスや表のセルを増やすと E2E-384 / E2E-385 の手順が指す番号が変わる。`testdata/e2e/generated/edit/expected/` にも同じ行を付ける |
| `testdata/e2e/generated/edit/bytes/perm.md` / `testdata/e2e/generated/edit/bytes/link.md` → `testdata/e2e/generated/edit/bytes/real/linked.md` | **Linux で作ったときだけ作る。** 権限 `0640` のファイルと、シンボリックリンク（E2E-385 の手順 6〜8） |
| `testdata/e2e/generated/edit/code.md` | **コードブロックと図の書き換え**（E2E-251, E2E-382, E2E-401, E2E-403, E2E-359）。見出しの付いた節を上から並べる。**見出しは節の番号で始める**（`## 1. …`。ケースは「12 節のリンク」のように番号で指す。4.80.0）: 1 `` ```go ``（`func main() {` / タブで字下げした `fmt.Println("hello")` / `}`。**見出しにインラインコードを含む**）、2 `~~~text`（`# not a heading` / `alpha` / `beta`。**見出しに太字を含む**）、3 Mermaid の flowchart（`Open URL` のノードに `click` で `https://example.com/code-click`）、4 PlantUML の sequence 図、5 字下げ形式のコードブロック、6 `` ```math ``、7 生 HTML の `<pre>`、8 引用の中の `` ```sh ``、9 リストの項目の中の `` ``` ``、10 前置きが行ごとに違うブロック（引用の中のブロックで、`> a` の行と `>b` の行を持つ）、11 `` ```text ``（`plain`）、12 リンク（`table.md へ`・`https://example.com/code-link`・同じ文書の 1 節の見出しへの `1 節へ`）、13 タスク、14 GFM の表（本体 2 行以上）。その後にスクロールできる長さの段落。LF |
| `testdata/e2e/generated/edit/bytes/code-crlf.md` | **BOM と CRLF**（E2E-402）。見出しの付いた節を上から: `Quote`（引用の中の `` ```sh `` / `echo quoted`）、`List`（リストの項目の中の `` ``` `` / `in list`）、`Fence`（`` ```text `` / `plain`）、`Locked`（引用の中のブロックで、`> a` の行と `>b` の行を持つ）、日本語の行を持つ段落、`Last`（閉じの囲いの無い `` ``` `` / `last`。**文書の末尾に改行が無い**） |
| `testdata/e2e/generated/edit/diagram.puml` | 図が 2 つの PlantUML ファイル（`@startuml first` / `Alice -> Bob : one` / `@enduml`、空行、`@startuml second` / `Bob -> Carol : two` / `@enduml`）。LF（E2E-391, E2E-402） |
| `testdata/e2e/generated/edit/flow.mmd` | 先頭に空行を 1 つ置き、Front Matter（`---` / `title: Flow` / `---`）と `flowchart LR` / `A --> B` を書いた Mermaid ファイル。LF（E2E-402。図の PNG 保存の初めの名前と保存先は E2E-423・E2E-424） |
| `testdata/e2e/generated/edit/format-strike.md` | **取り消し線**（E2E-404）。見出し `## 1`〜`## 12` の下に 1 つずつ: 1 `今日は会議です`、2 `<del>あいう</del>`、3 `**重要**な点`、4 `日本語**重要**です`、5 `~~あいう~~`、6 `<del>あ**いう**え</del>`、7 `` `code` と文字 ``、8 `脚注つきの文[^1]` と定義 `[^1]: 脚注の本文`、9 1 列の GFM の表（見出し `列`、本体 `セルの文字`）、10 `[リンクの文字](https://example.com/format)`、11 `### 見出しの文字`、12 Alert（`> [!NOTE]` / `> アラートの本文`）。LF |
| `testdata/e2e/generated/edit/format-color.md` | **文字色**（E2E-405）。見出し `## 1`〜`## 8` の下に 1 つずつ: 1 `赤くする文字`、2・3・7 `<span style="color: #d1242f">赤い文字</span>`、4 `<span style="color:#D1242F">手書きの赤</span>`、5 `<span style="color: #d1242f">あ**いうえ**お</span>`（入れ子で替える例。UT-120 のケース 15 と同じ形。`あ**いう**え` の `う` は、入れ子にすると太字が効かなくなるため拒まれる。UT-121 のケース 13）、6 `色の無い文字`、8 `- リストの項目`（E2E-405 の手順 7 の後は `- リストの<span style="color: #8250df"><del>項目</del></span>`。色の `span` を `<del>` の外側に差し込む。IMP-124 の 4。4.80.0。利用者の判断）。LF |
| `testdata/e2e/generated/edit/format-visible.md` | **見える文字の数え方**（E2E-404 の手順 16〜19）。数式（`$x^2$`）・画像（`![i](../../../images/sample.png)`）・脚注の参照（`[^1]`）・絵文字（`:sparkles:`）・インラインコードを含む段落 1 つと、その脚注の定義（IMP-123 の表の行）。**バイト単位では比べない**（`testdata/e2e/generated/edit/expected/` に置かない） |
| `testdata/e2e/generated/edit/footnote-task.md` | **脚注の中のタスク**（E2E-383。[BUG-027](../bugs/2026-11-08-bug-027-footnote-edit-ref-order.md) の 1.1 の 3 つの形を 1 つにまとめたもの）。上から: 本文 `本文[^1]と[^a]と[^b]`、定義 `[^1]`（中に `- [ ] 脚注 1 のタスク`）、**参照されていない**定義 `[^z]`（中に `- [ ] 見えないタスク`）、本文のタスク `本文のタスク A` / `本文のタスク B`、定義 `[^b]`（`脚注 b のタスク`）、定義 `[^a]`（`脚注 a のタスク`）。**参照は a → b、定義は b → a の順にする**（形 3。定義と参照の順が違う）。定義の中のタスクは半角空白 4 つで字下げする |
| `testdata/e2e/generated/edit/footnote-table.md` | **脚注の中の表**（E2E-384）。本文 `本文[^1]`、定義 `[^1]`（中に 1 列の GFM の表。見出し `脚注の見出し`、本体 `脚注のセル`）、その後に本文の 1 列の表（見出し `本文の見出し`、本体 `本文のセル`）。**定義を本文の表より前に置く** |
| `testdata/e2e/generated/edit/history/a.md` 〜 `testdata/e2e/generated/edit/history/d.md` | 見出しの無い 1 行の文書を 4 つ（E2E-262 の手順 4〜8。[BUG-023](../bugs/2026-11-08-bug-023-history-step-on-open-failure.md) の 7.1 と同じ形。E2E-251 の見出しの無い文書） |
| `testdata/e2e/generated/edit/swap.md` / `testdata/e2e/generated/edit/swap.png` / `testdata/e2e/generated/edit/swap-blue.png` | 赤い **400 x 100** の PNG（`testdata/e2e/generated/edit/swap.png`）を埋め込んだ文書と、上書きに使う青い **500 x 100** の PNG（E2E-236, E2E-394。[BUG-026](../bugs/2026-11-08-bug-026-stale-embedded-image.md)）。**大きさを変えておく**——画像ファイルとして表示しているとき、ステータス領域の寸法が変わることで描き直しを見分ける（E2E-394） |
| `testdata/e2e/generated/edit/wave.md` | **WaveDrom の書き換え**（E2E-433。4.133.0）。見出しの付いた節を上から: 1 ` ```wavedrom ` の波形（信号 `clk` と `req` の 2 行）、2 引用の中の ` ```wavedrom ` の波形（信号 `ack`）、3 リストの項目の中の ` ```wavedrom ` の波形（信号 `gnt`）、4 段落。LF |
| `testdata/e2e/generated/edit/bus.wavedrom` | 先頭に空行を 1 つ置き、波形（信号は `{ name: 'clk', … }` と `{ name: 'data', … }` の形で書き、**`clk` の文字はこの 1 か所だけにする**——E2E-432 と E2E-433 が書き換える。4.134.0）を 3 行で書いた WaveDrom ファイル。**CRLF**（E2E-433。4.133.0） |
| `testdata/e2e/generated/edit/github-view.md` | **`GitHub view` の間の操作**（G24。E2E-441, E2E-442。4.133.0）。1 行目から YAML の Front Matter（2 キー）を置き、見出しの付いた節を上から: 1 段落（`飾りの無い文字`・7 色のうち赤の `<span style="color: #d1242f">赤い文字</span>`・`<del>消した文字</del>` を、この順に 1 つずつ含む）、2 並べ替えできる GFM の表（`Name` / `Qty`、本体 4 行。**`Qty` は上から `5` / `3` / `8` / `2`**——昇順とも降順とも違う並びにする。初めから降順だと、並べ替えを解いたかを見分けられない。4.134.0）、3 タスク 2 つ、4 横に広い Mermaid の flowchart（原寸表示のボタンが出る）、5 PlantUML の sequence 図（メッセージに `puml-word`）、6 WaveDrom の波形（信号名に `wave-word`。原文は 3 行以上。E2E-441 が行ごとの番号を見る）（**`puml-word` と `wave-word` は、この図の中の 1 か所だけに書き、説明の文には書かない**——E2E-442 が検索の件数を見る。4.134.0）、7 ` ```go ` のコードブロック、8 画像（`../../docs/img/sample.png`。`testdata/e2e/docs/img/sample.png`）、9 閉じた折りたたみ、10 スクロールのための長い本文（3 画面分）。LF |
| `testdata/e2e/generated/edit/gone/doc.md` | 見出し 1 つと段落 1 つの文書（**フォルダごと消す**。E2E-324。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)。4.133.0） |
| `testdata/e2e/generated/edit/linkdir` | **`testdata/e2e/generated/edit/history/` を指すリンク**（W1 はジャンクション、L1 はシンボリックリンク。どちらも管理者の権限なしに作れる）。リンクのフォルダで起動しても、ファイルを開くダイアログが出ることを見る（E2E-221。BUG-067。4.133.0） |
| `testdata/e2e/generated/edit/worklink` | **`testdata/e2e/generated/edit/work/` を指すリンク**（`testdata/e2e/generated/edit/linkdir` と同じ作り方）。リンクのフォルダの文書で、図の保存ダイアログが出ることを見る（E2E-424。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)。`testdata/e2e/generated/edit/history/` には図が無い。4.134.0） |
| `testdata/e2e/generated/edit/abslink.md` | **絶対パスで書いたリンクと、綴りの違うリンク**（E2E-264。[BUG-074](../bugs/2026-12-14-bug-074-drive-letter-link.md)。4.141.0）。`絶対パスで開く`（`testdata/e2e/generated/edit/table.md` の絶対パス）と `無い絶対パスを開く`（`testdata/e2e/generated/edit/nosuch.md` の絶対パス）と、**`綴りの違うパスで開く`（相対パスの `../EDIT/Table.md`。W1 では `testdata/e2e/generated/edit/table.md` が開き、L1 では見つからない。4.144.0。[BUG-075](../bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md)）** の 3 つ。**実行した環境の絶対パスを書く**ため、コミットできるデータにはできない。区切りは `/` とし、空白などは百分率エンコードする |
| `testdata/e2e/generated/edit/comments.md` | **コメントを付ける文書**（G26。E2E-462〜E2E-464, E2E-467。4.172.0）。**コメントは 1 つも書いていない。** 1 行目から YAML の Front Matter（`title: Comment sample` / `owner: team`）を置き、見出しは節の番号で始める: 1 段落（`確認する文字` を **1 度だけ**含む段落、`朝のくり返し作業です。`・`昼のくり返し作業です。`・`夜のくり返し作業です。` の 3 つの段落、ソースで 2 行の段落（**1 行が 60 字以上**。画面でも 2 行以上になる長さにする）、300 字の段落）、2 詰まったリスト（3 項目。1 つは入れ子）、3 GFM の表（`Name` / `Qty`、本体 4 行。`Qty` は上から `5` / `3` / `8` / `2`）、4 ` ```text ` のコードブロック（`line a`〜`line e` の 5 行）、5 **見出しのすぐ後（空行 1 つを挟む）に** Mermaid の flowchart、続けて数式のブロック・画像（`../../docs/img/badge.png`）・水平線（**4 節の終わりから 5 節の図までに、ほかのものを置かない**。E2E-465 の確認内容 2）、6 閉じた折りたたみ（中に `折りたたみの中の文字` を含む段落）、7 生 HTML の `<p align="center">中央に寄せた文字</p>`、8 スクロールのための長い本文（3 画面分）。**ファイルは改行 1 つで終わる。** LF |
| `testdata/e2e/generated/edit/comments-end.md` | **受け取ったコメントを読む文書**（E2E-461, E2E-463。4.172.0）。本文は `testdata/e2e/generated/edit/comments.md` と同じで、末尾に空行を挟んで 10 個: (a) 1 節の `確認する文字` に付けたもの（**文は `最初のコメント`。この語は本文に書かない**。E2E-461 の手順 11）、(b) `朝のくり返し作業です。` の段落の行全体に付けたもの（文は `朝のコメント 1`）、(c) (b) と同じ行の 2 つ目（文は `朝のコメント 2`）、(d) 本文に無い `無くなった文字` に付けたもの（行番号は 4 節の見出しの行）、(e) 6 節の `折りたたみの中の文字`、(f) 3 節の表の `Qty` が `8` の行、(g) 4 節の `line c` の行、(h) 5 節の Mermaid の図の、中身の 1 行目（囲いの次の行。行番号だけ。文は `1 行目`・改行・`<b>2 行目</b> https://example.com/comment`）、(i) 行番号が `L9999` で、控えた文字の無いもの、(j) Front Matter の `Comment sample` に付けたもの（`L2`。この文字は本文に書かない。E2E-461 の手順 7）。LF |
| `testdata/e2e/generated/edit/comments-moved.md` | **ほかのエディタで直した後の文書**（E2E-465。4.172.0）。`testdata/e2e/generated/edit/comments-end.md` の 1 節の見出しの直後に段落を 2 つ（4 行）足し、**コメントの並びの後ろに `## 9. 書き足した章` と段落を足したもの**。コメントの行番号は直していない（(i) の `L9999` と、Front Matter を指す (j) を除いて、どれも 4 行ずれている）。LF |
| `testdata/e2e/generated/edit/comments-mid.md` | **途中にコメントのある文書**（E2E-463, E2E-466。4.172.0）。上から、見出し `# T`・段落 `first paragraph`・コメント `m1`（`first paragraph` の行全体）・段落 `second paragraph`・リスト（`- a` / `- b`）・コメント `m2`（`b` の項目）・**空行を挟まずに**リスト（`- c` / `- d`）・`<!-- TODO: do not touch -->`・段落 `third paragraph`・コメント `m3`（`third paragraph` の文字。文は 2 行）・見出し `## Next`・段落 `last paragraph`、末尾に空行を挟んでコメント `e1`（`second paragraph`）と `e2`（`last paragraph`）。**各コメントの行番号は、書いてある行とわざと 1 ずつずらす**（まとめ直しで直ることを見る）。LF |
| `testdata/e2e/generated/edit/comments-unclosed.md` | 段落・段落・コメント 1 つ（途中。**2 つ目の段落の行全体に付けたもの**。1 つ目の段落には●を出さない）・段落と、**閉じの囲いの無い ` ```text ` のブロック**で終わる文書（E2E-466, E2E-467。4.172.0）。LF |
| `testdata/e2e/generated/edit/comments-readonly.md` | 段落 2 つとコメント 1 つ（**2 つ目の段落の行全体に付けたもの**。1 つ目の段落には●を出さない——E2E-467 の手順 2 が、その高さの列を押す）。**読み取り専用**（Windows は属性、Linux は `0444`。E2E-467。4.172.0） |
| `testdata/e2e/generated/edit/comments-invalid.md` | 段落（不正なバイト列を 1 つ含む）とコメント 1 つ（E2E-467。4.172.0） |
| `testdata/e2e/generated/edit/bytes/comments-crlf.md` | **BOM と CRLF**（E2E-464。4.172.0）。見出し `# T`・段落 `crlf paragraph`・日本語の段落・` ```text ` のブロック（`one` / `two`）・段落 `after code`。**コメントは無く、ファイルの末尾に改行が無い** |
| `testdata/e2e/generated/edit/comments-color.md` | **コメントの色と完了**（E2E-469〜E2E-471, E2E-274。4.187.0。灰は 4.317.0。MD-093）。節: 1 色（1 行ずつの段落 9 つ。赤・黄・青・緑・灰・完了 1 つ・3 つまとめたもの・2 つとも完了・重なり）と、コメントの無い段落 1 つ、2 元の文字が見つからないもの（未完了と完了が 1 つずつ）、3 スクロールのための段落 20 個、4 折りたたみ（中の段落に 1 つ）と末尾の段落。コメントは 17 個——未完了 12（赤 3・黄 2・青 3・緑 3・灰 1）・完了 5（赤 2・黄 1・青 1・灰 1）。**黄のうち、2 つとも完了の段落の 1 つ（`[done]`）と末尾の段落のもの（印が無い）は、`v1.2.0-rc.8` までの形**。**重なりの段落は、緑の範囲と赤の範囲が一部だけ重なる**。LF |
| `testdata/e2e/generated/edit/comments-code.md` | **図のコードに付いたコメント**（E2E-472。4.187.0。FR-124, FR-160）。節: 1 Mermaid の flowchart（コメント 2 つ。1 つは完了）、2 PlantUML、3 WaveDrom、4 描けない Mermaid、5 ふつうのコードブロック（コメントは 1 つずつ）、6 スクロールのための本文。LF |
| `testdata/e2e/generated/edit/wide-tables.md` | **ペインの下端に重ねる横スクロールバーと、表の拡大画面**（E2E-254, E2E-357, E2E-358, E2E-359。4.187.0。FR-125, FR-126, FR-127）。節: 1 収まる表、2 横にも縦にもはみ出す 12 列 × 40 行の表（`ID` は `R-0001` から。**セルは切れ目の無い 1 語**——折り返せると、拡大画面では横にはみ出さない。4.195.0。`R-0005` の `Column 3` だけは数式。4.196.0）、3 縦だけにはみ出す表、4 `rowspan` / `colspan` のある生 HTML の表（12 列の `nowrap`）、5 表の中の表、6 左の列が切れ目の無い長い語で広い表、7 横にも縦にも長いコードブロック、8 スクロールのための本文。LF |
| `testdata/e2e/generated/edit/wide-frontmatter.md` | **横にも縦にもはみ出す Front Matter**（E2E-254, E2E-357。4.187.0）。切れ目の無い長い値 1 つと、`key01` から続く短い値、本文の見出しと段落。LF |
| `testdata/e2e/generated/edit/jump.md` | **見出しより上に図の多い文書**（E2E-226, E2E-264。4.187.0。[BUG-124](../bugs/2026-12-26-bug-124-scroll-position-diagrams.md)）。節: 1 縦に長い図、2 原文のほうが長い図、3 PlantUML の図と数式、**4 `目標の見出し`**、5 末尾の節。**描く前と描いた後で高さが増える図と減る図の両方を、4 節より上に置く**——片方だけでは、位置がずれる向きの一方を見落とす。LF |
| `testdata/e2e/generated/edit/jump-from.md` | `testdata/e2e/generated/edit/jump.md` へのリンクを 2 つ持つ文書——`図の多い文書の、目標の見出しへ`（`./jump.md#4-目標の見出し`）と `図の多い文書へ`（`./jump.md`）（E2E-264。4.187.0）。LF |
| `testdata/e2e/generated/edit/png-large.md` | **図の PNG 保存の上限**（E2E-423。4.119.0）。1 節に PlantUML の sequence 図、2 節に小さな Mermaid の flowchart（保存の途中にほかの図のボタンも淡色になることを見る。E2E-423）。1 節の図は、**`1x` の画素数が上限（2^26 = 67,108,864）の 1/4 を超え上限以下になる大きさ**（`2x` では上限を超える）。**W1 と L1 のフォントの違い（1 割）でも外れないよう、`1x` で 3,000 万画素前後を狙う**。**`1x` の幅と高さは、どちらも一辺の上限 65,535 px より十分小さくする**——超えると `1x` も選べず、E2E-423 の確認内容 1 が成り立たない（参加者を増やして幅を取り、縦に長くしすぎない。高さが 100,000 px を超えると描画そのものが拒まれる。MD-083。4.120.0）。上限の値を測って変えたら作り直す（IMP-185） |
| `testdata/e2e/generated/edit/png/` | **PNG の保存先**（E2E-424。4.119.0）。`testdata/e2e/generated/edit/png/exists.png`（読める PNG）、`testdata/e2e/generated/edit/png/readonly.png`（読める PNG。読み取り専用。Windows は属性、Linux は `0444`）、**Linux でだけ** `testdata/e2e/generated/edit/png/link.png` → `testdata/e2e/generated/edit/png/real/target.png`（シンボリックリンク。`testdata/e2e/generated/edit/png/real/target.png` の権限は `0640`） |
| `testdata/e2e/generated/edit/work/` | **コミットされたファイルの写し**（E2E-206）。`testdata/e2e/generated/edit/work/media.md` と `testdata/e2e/generated/edit/work/docs/img/` と `testdata/e2e/generated/edit/work/images/alpha.png`（`testdata/e2e/media.md` と、それが埋め込む画像。E2E-352, E2E-354）、`testdata/e2e/generated/edit/work/tables.md`（`testdata/e2e/tables.md`。E2E-362）、**`testdata/e2e/generated/edit/work/png.md`（`testdata/e2e/png.md`。G22。4.119.0）**。**`-edit` のたびに、コミットされたファイルから写し直す**——写しの中身をリテラルで持たない（元を直したときに食い違うため） |
| `testdata/e2e/generated/edit/expected/` | `testdata/e2e/generated/edit/bytes/` の 4 つに E2E-385 の手順 1〜3 の操作をした後の内容と、`testdata/e2e/generated/edit/expected/undo-original.md`（`testdata/e2e/generated/edit/undo.md` を作り直した直後と同じ内容）。**4.79.0 で足したもの**: `testdata/e2e/generated/edit/expected/code-crlf.md`（E2E-402 の手順 1〜6）、`testdata/e2e/generated/edit/expected/diagram.puml` と `testdata/e2e/generated/edit/expected/flow.mmd`（E2E-402 の手順 8〜11）、`testdata/e2e/generated/edit/expected/format-strike.md`（E2E-404 の手順 3〜14）、`testdata/e2e/generated/edit/expected/format-color.md`（E2E-405 の手順 1〜7）、`testdata/e2e/generated/edit/expected/footnote-task.md`（E2E-383 の手順 9・10）、`testdata/e2e/generated/edit/expected/footnote-table.md`（E2E-384 の手順 20）。**4.172.0 で足したもの**: `testdata/e2e/generated/edit/expected/comments.md`（E2E-464 の手順 1〜4）、`testdata/e2e/generated/edit/expected/comments-crlf.md`（E2E-464 の手順 6〜8）、`testdata/e2e/generated/edit/expected/comments-mid-moved.md` と `testdata/e2e/generated/edit/expected/comments-mid-none.md`（E2E-466 のまとめ直しとすべて削除）、`testdata/e2e/generated/edit/expected/comments-mid-original.md`（作り直した直後の `testdata/e2e/generated/edit/comments-mid.md` と同じ内容）。**4.133.0 で足したもの**: `testdata/e2e/generated/edit/expected/wave.md`（E2E-433 の手順 5〜7）と `testdata/e2e/generated/edit/expected/bus.wavedrom`（同じ手順 9）。**4.187.0 で足したもの**: `testdata/e2e/generated/edit/expected/comments-color.md`（E2E-470 の手順 1〜7）、`testdata/e2e/generated/edit/expected/comments-color-open.md`（E2E-470 の `Delete all done`）、`testdata/e2e/generated/edit/expected/comments-code.md`（E2E-472） |

- **`testdata/e2e/generated/edit/expected/` の中身は、人が書いた期待値として `scripts/gentestdata` にリテラルで持つ**（UT-031 と同じ考え方）。**書き換えの実装（`document.PlanTask`・`PlanCode`・`PlanFormat` など）を呼んで作らない**——実装が間違っていれば期待値も同じだけ間違い、E2E-385 / E2E-402 / E2E-404 / E2E-405 が意味を失う。修飾の期待値は IMP-124 の例の表の形に従う。
- `-edit` は `testdata/e2e/generated/edit/` の**中身だけ**を作り直し、**ディレクトリそのものは消さない**（10 MiB 超などの大きなファイルも作り直さない）。**MarkView が `testdata/e2e/generated/edit/` の中の文書を表示したまま `-edit` を実行する手順がある**（E2E-381 の手順 10、E2E-386 の手順 6）——ディレクトリごと消すと、Windows では監視のハンドルが残って消せないか作り直せず、Linux では監視が切れて、以降の自動の読み直しを確かめられなくなる。**読み取り専用のファイルと、書き込めなくしたディレクトリ（E2E-386 の `testdata/e2e/generated/edit/locked/`）も消せるよう、先にファイルの属性とディレクトリの権限を戻してから消す。** `-clean` は `testdata/e2e/generated/edit/` を含めて消す。
- **`testdata/e2e/generated/edit/` の中のサブディレクトリ（`testdata/e2e/generated/edit/work/`・`testdata/e2e/generated/edit/history/`・`testdata/e2e/generated/edit/bytes/`・`testdata/e2e/generated/edit/locked/`・`testdata/e2e/generated/edit/png/` と、4.133.0 の `testdata/e2e/generated/edit/gone/`・`testdata/e2e/generated/edit/linkdir` と、4.134.0 の `testdata/e2e/generated/edit/worklink`）も、`-edit` のたびに消して作り直す。その中の文書を表示したまま `-edit` を実行しない**——Windows では監視のハンドルが残って消せず、Linux では監視が切れる。`testdata/e2e/generated/edit/` の直下の文書へ表示を移すか、MarkView を終了してから行う（E2E-352 / E2E-354 の `testdata/e2e/generated/edit/work/media.md`、E2E-262 の `testdata/e2e/generated/edit/history/`、E2E-385 / E2E-386 の `testdata/e2e/generated/edit/bytes/`、E2E-386 の `testdata/e2e/generated/edit/locked/`。4.80.0。`testdata/e2e/generated/edit/bytes/` は 4.105.0 で書き足した）。
- **`testdata/e2e/generated/edit/linkdir` と `testdata/e2e/generated/edit/worklink` は、リンクだけを消して作り直す。指す先（`testdata/e2e/generated/edit/history/`・`testdata/e2e/generated/edit/work/`）の中身をたどって消さない**（ディレクトリを消す処理がリンクの先へ入ると、中の文書まで消える。4.133.0）。
- **`testdata/e2e/generated/edit/` に `testdata/e2e/generated/edit/README.md` を置かない。** E2E-381・E2E-214・E2E-341・E2E-345 は、このディレクトリを引数にして起動したときに操作案内が出ることを使う（FR-013）。**E2E-224 は、このディレクトリをドロップしたときに表示が変わらないことを使う**（FR-011。4.105.0 で書き足した）。
- 巨大ファイルはリポジトリに含めない。検証のたびに生成する。生成は `scripts/gentestdata` が行う。

  ```bash
  go run ./scripts/gentestdata          # testdata/e2e/generated/ に作る
  go run ./scripts/gentestdata -edit    # generated/edit/ の中身だけを作り直す（G18・G20・G22・G26 の各ケースと、これを前提条件に書いたケースの前）
  go run ./scripts/gentestdata -clean   # 消す
  ```

- **`.git` はリポジトリに入れられない。** Git がその名前を予約しているため、検証用データとして置けない。除外の規則は「名前が `.` で始まる」であり `.git` に固有ではないので、`.hidden/` を代わりに置いて同じ規則を確かめる。
- 除外されるディレクトリは `node_modules` / `vendor` / `.git` / `target` / `dist` / `build` である（IMP-132）。このうち **2 つを実際に置く**。一覧の全部を並べても、確かめているのは同じ 1 つの規則である。
- `testdata/e2e/generated/` は**除外の対象ではない**。ツリーに現れ、そこから大きなファイルを選んで E2E-322 を実施できる。
- この一式は自動テストと手動テストの両方で使う。用途ごとに別のデータを用意しない。
- **検証用データは、ウイルス対策ソフトの誤検出で消されることがある**（UT-020。4.311.0）。攻撃の手口を扱う文書や、その丸写しを `testdata/` に足さない。前提条件に書いたファイルが無ければ、ケースを始める前に戻す——コミットされたものは Git から、`testdata/e2e/generated/` のものは `go run ./scripts/gentestdata` で作り直す。

## 40.3 自動テストで行わないこと（E2E-020 系）

### E2E-020: 禁止事項 **MUST**

| 禁止 | 理由 |
| --- | --- |
| ウィンドウ内の要素をクリック・入力する | 描画完了の判定が環境依存であり、flaky になる（E2E-002） |
| スクリーンショットを撮って画像比較する | フォント・DPI・OS のテーマで差が出て、意味のない失敗が続く |
| 固定時間の `sleep` で描画完了を待つ | 環境で揺れる（UT-037 と同じ） |
| 合否をネットワークに依存させる | リモート画像の確認は手動で行う（IMP-042）。**起動確認（E2E-104 / E2E-105）が開く `testdata/e2e/README.md` にはリモート画像があり、WebView が取りに行くことはあるが、取れても取れなくても合否は変わらない**（4.104.0 で「ネットワークにアクセスする」から改めた——文書を開けば WebView が画像を取りに行き、禁止の文面と実態が食い違っていた） |
| 実際のリリースを作成して確認する | 検証のために公開してはならない |

> [!IMPORTANT]
> **この禁止は「自動テストで見つからない不具合の範囲」をそのまま定めている。**
>
> ウィンドウ内を操作しない以上、**ドロップ・検索・ペインの開閉・ウィンドウのリサイズ・ダイアログの表示は、自動テストでは一度も動かない。** これらの要求は 40.5 の対応表で手動ケース（E2E-2xx〜E2E-4xx）だけを持ち、**単体テストの側でも `— (GUI)` になっている**（[31 章 31.10](31-test-cases.md)）。
>
> **BUG-011 は手動テストでも出ておらず、仕様のレビューでコードを読んで見つかった**（検証用の文書に、画面の id と同じ名前の見出しが無かった）。**BUG-012〜BUG-014 も、仕様 4.43.0 の横断レビューでコードを読んで見つけた**（手動テストの手順に、状態画面の間のステータス領域と前の文書の更新・リンク先を開けない環境・生 HTML で偽装した図のブロックが無かった）。
>
> **`v1.0.0-rc.2` の手動テストで出た 5 件の不具合は、すべてこの範囲にあった**（`docs/bugs/2026-09-04-bug-001`〜`005`）。**その修正中にさらに 2 件（BUG-006 / BUG-007）が同じ範囲で見つかり、`v1.0.0-rc.3` の手動テストでさらに 3 件（BUG-008 / BUG-009 / BUG-010）が出た。** **10 件のうち 9 件がこの範囲にある**（BUG-010 だけは検証用データの誤りであり、描画スモークを広げれば捕まえられる）。**11 件目の BUG-011 もこの範囲にある**（画面の要素が乗っ取られる症状は、ウィンドウを操作しなければ見えない）。**BUG-012 / BUG-013 も同じである**（状態画面の周辺の表示と、リンクを押したときの表示）。**BUG-014 は、目印の照合を描画スモークへ広げて原因の一部を捕まえる**が、コピーの操作は手動でしか見えない。自動テストが緑であることは、**この範囲について何も述べていない。** 手動テスト（41 章）を省けない理由がここにある（BR-080, E2E-205）。
>
> 描画スモークテスト（E2E-109）も同じである。**Wails のランタイムを読み込まず、`frontend/js/` の配線（`main.js` からの呼び出しと画面の操作）も通らない。** 見ているのは、同梱資産（Mermaid / KaTeX / PlantUML / WaveDrom）が描けるかと、本番のモジュールの関数が返す値と描いた結果（E2E-109 の 4・8〜12・14〜25。画像の置き換え・id・並べ替えの比較・目印の照合・Mermaid の図の見た目・見える文字と、4.133.0 で書き足した `GitHub view` の切り替え・処理系の動き・枠のはみ出し・速さ）だけである（4.105.0 で書き直した。それまでは「同梱資産が描けるかだけ」と書いており、E2E-109 の表と下の表と食い違っていた）。

**見つかっている 228 件を層ごとに当てはめると次になる。** 修正を入れる前に、**どの層が受け持つのかを先に決めておく**ための表である（BUG-015〜BUG-027 は 4.79.0 で、v1.2.0 の実装中に見つけて直した BUG-028 は 4.90.0 で、BUG-029 は 4.91.0 で、BUG-030〜BUG-032 は 4.104.0 で、全仕様書の横断レビューでコードを読んで見つけた BUG-033〜BUG-041 は 4.105.0 で足した。v1.2.0 で直した BUG-023〜BUG-027 は、この表で受け持つ層を決めてから直した。BUG-032〜BUG-041 も、この表で受け持つ層を決めてから rc.3 で直した。4.111.0。**`v1.2.0-rc.5` の手動テスト・利用者の利用・実現性検討で見つかった BUG-043〜BUG-069 は 4.133.0 で足した**。検証用データの誤りだった BUG-055・BUG-056 は 4.135.0 で直した。rc.6 の実装の途中で見つけた BUG-070〜BUG-075 は 4.138.0〜4.144.0 で、BUG-076 は 4.153.0 で足した（4.149.0 で 90.6.5 にだけ足し、この表に足し漏れていた）。**BUG-043〜BUG-076 は、この表で受け持つ層を決めてから rc.6 の実装で直した**（4.153.0）。`v1.2.0-rc.6` を打つ前の CI で見つけた BUG-077 は 4.154.0 で足し、単体テストを先に書いてから直した。同じく打つ前の BR-055 の道具で見つけた BUG-078 は 4.155.0 で、開発用の道具の不具合の BUG-079・BUG-080 は 4.156.0 で、BUG-081 は 4.157.0 で、壊れる PC で利用者が見つけた BUG-082 は 4.158.0 で、その調査で見つけた BUG-083 は 4.159.0 で足した。）**仕様の横断レビューで見つけた BUG-097〜BUG-102 は 4.171.0 で足した**（まだ直していない。`v1.2.0-rc.7` で直す）。**自動テストを先に書いているときに見つけた BUG-103 は 4.173.0 で足した**（同じ）。**記録だけしていたものを直すと決めた BUG-105〜BUG-109 と、rc.7 の実装とそのレビューで見つけた BUG-110・BUG-111 は 4.175.0 で足した。** **実現性検討で見つけ、番号だけを空けてあった BUG-104 は 4.176.0 で足した**（受け持つ層は 4.172.0 で決めてあった）。**コメントの画面のレビューで見つけた BUG-112 は 4.180.0 で足した。** **push した後の `scripts/ghcompare` で見つけた BUG-113 は 4.181.0 で足した。** 道具の BUG-114 は 4.182.0 で足した。**`v1.2.0-rc.7` の手動テストとその前後で見つけた BUG-115〜BUG-130 と、テストを先に書いているときに見つけた BUG-131 は 4.187.0 で足した**（受け持つ層を決めてから、`v1.2.0-rc.8` の実装で直す）。**rc.8 の Go の側の実装の確かめで見つけた BUG-132・BUG-133 は 4.189.0 で足し**、単体テストを先に書いてから直した。**rc.8 の速さと位置の直し（P75）の終わりの単体テストで見つけた BUG-134 は 4.193.0 で足し**、同じく単体テストを先に書いてから直した。**その直しの途中で見つけた BUG-135 は 4.194.0 で足した**（同じ進め方）。**画面の側の後半（P75b）の独立したレビューで見つけた BUG-136 は 4.197.0 で足し**、描画スモークの検査を先に書いてから直した。**そのレビューの指摘を直す途中で見つけた BUG-137 は 4.198.0 で足した**（同じ進め方）。**その直しの途中で見つけた BUG-138 は 4.199.0 で足し**、単体テストを先に書いてから直した。**その調べで見つけた BUG-139 は 4.200.0 で、BUG-140 は 4.201.0 で足した**（同じ進め方）。**GitHub の公開ページと比べていて見つけた BUG-141 は 4.202.0 で足した。** **BUG-140 の調べで見つけた BUG-142 は 4.203.0 で足し**、単体テストを先に書いてから直した。

| 不具合 | 壊れている場所 | 単体テスト | 自動 E2E | 描画スモーク | 受け持つ層 |
| --- | --- | --- | --- | --- | --- |
| [BUG-001](../bugs/2026-09-04-bug-001-file-drop-windows.md) ドロップ | `frontend/js/dnd.js`（JS 側の登録漏れ） | 対象外（UT-002） | ウィンドウを操作しない | ランタイムを読まない | **E2E-223〜225（手動）** |
| [BUG-002](../bugs/2026-09-04-bug-002-filetree-reload-on-show.md) ツリー更新 | `panes.js` / `main.js`（呼ぶ契機） | 土台は **UT-306**。契機は対象外 | 同上 | 同上 | **E2E-244（手動）** |
| [BUG-003](../bugs/2026-09-04-bug-003-outline-auto-hide.md) アウトライン | `panes.js`（判定は純粋な算術） | JS のテスト基盤を持たない（AR-050, BR-001） | 同上 | 同上 | **E2E-246（手動）** |
| [BUG-004](../bugs/2026-09-04-bug-004-search-collapsed-details.md) 検索と折りたたみ | `search.js` ほか（DOM とレイアウトが要る） | 対象外 | 同上 | `search.js` を読まない | **E2E-271（手動）** |
| [BUG-005](../bugs/2026-09-04-bug-005-about-webview-version.md) WebView の版 | `bind.go`（**呼び出し側**） | 呼ばれる側（`buildinfo.Environment`）は UT-801 で緑。**呼び出し側は対象外** | `--version` に `Environment` は出ない | 関係しない | **E2E-301（手動）** |
| [BUG-006](../bugs/2026-09-05-bug-006-status-id-collision.md) ステータス領域 | `index.html` の id が**同梱資産の決め打ちと衝突** | 対象外 | 同上 | **id の衝突は判定しない**（4.135.0 から本番の `index.html` を枠に使う。それまでは配らず、衝突が起こり得なかった） | **E2E-239 / E2E-240（手動）。再発防止は `scripts/domids` が自動化した**（CI で毎回。BR-052。判定は UT-810） |
| [BUG-007](../bugs/2026-09-05-bug-007-viewer-focus-on-open.md) キーボードスクロール | `viewer.js`（フォーカスを移していない） | 対象外 | **キー入力を送る経路が無い** | 関係しない | **E2E-253（手動）** |
| [BUG-008](../bugs/2026-09-06-bug-008-broken-image-alt-webkitgtk.md) 画像の代替テキスト | `viewer.js` / `markdown.css`（**描画をエンジン既定に委ねた**） | 判定に **UT-811** | ウィンドウを操作しない。**リモート画像は手動と定めてある**（IMP-042） | **症状は見えない**（Chromium 系しか起動しない）。**ただし「自前で描いているか」は見る**——修正が消えたら落ちる（BR-054） | **E2E-236（手動。W1 / L1 の両方）** |
| [BUG-009](../bugs/2026-09-06-bug-009-task-checkbox-size-webkitgtk.md) チェックボックスの寸法 | `markdown.css`（**寸法をエンジン既定に委ねた**） | 対象外 | 同上 | 同上。**寸法も測らない** | **E2E-231（手動）。許容差として決着した**（NFR-061） |
| [BUG-010](../bugs/2026-09-06-bug-010-plantuml-4096-testdata.md) 上限超えの検証用データ | `testdata/e2e/plantuml-limits.md`（**データの文法違反**） | 判定に **UT-812** | 同上 | **捕まえる。** `plantuml-limits.md` を描き、6 節が理由表示になることを見る（BR-054） | **E2E-240（手動）。再発防止は描画スモークが自動化した** |
| [BUG-011](../bugs/2026-09-14-bug-011-document-id-collision.md) 文書の id | `renderer`（id に接頭辞が無い）と `util.js`（画面の要素をそのつど id で引く）。**仕様の不足** | 接頭辞の規則は **UT-219**。**フロントの引き方は対象外** | 同上 | **一部を捕まえる。** 本文の id がすべて接頭辞付きで、`Status` の見出しが PlantUML の描画の後も書き換わらないことを見る（BR-054, UT-813）。**`index.html` を読まないため、画面の要素が乗っ取られる症状は見えない** | **E2E-327（手動）。名前空間の分離は `scripts/domids`（UT-810）と描画スモークが自動で守る** |
| [BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md) 状態画面と前の文書 | `status.js`（状態画面でパスを差し替えない）と Go 側（v1.0.0 の `package main`。4.60.0 から `desktop`）の監視（状態画面へ移っても外さない）。**仕様の不足**（`ErrorDTO` に表示用のパスが無かった） | 表示用のパスの算出は **UT-805**。**呼び出し側と監視の扱いは対象外**（UT-002） | ウィンドウを操作しない | 関係しない | **E2E-322（手動）** |
| [BUG-013](../bugs/2026-09-14-bug-013-link-open-failure-state-screen.md) リンク先を開けない | `errors.go`（委譲の失敗を `render-error` に写す）と `main.js`（それを状態画面にする）。**仕様の不足**（IMP-315 に種別が無かった） | `opener` の検査は **UT-701 / UT-702**。**写し方は対象外**（v1.0.0 の `package main`。4.60.0 から `desktop`） | 同上。**リンクを押す経路が無い** | 関係しない | **E2E-264（手動。L1）** |
| [BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md) 図の目印の偽装 | `sanitize.go`（図の目印を形だけで通す）と `lazy.js` / `copy.js`（属性の有無で判断する）。**仕様の不足** | 図のブロックの鍵は **UT-217**、サニタイズは **UT-209** | 同上 | **一部を捕まえる。** 本番の `refs.js` の `isOwnRef` / `ownSource` が、偽装した図のブロックと `data-source` を偽装したコードブロックを対象にしないことを見る（BR-054, UT-815）。**コピーボタンの操作は見えない** | **E2E-328（手動）** |
| [BUG-015](../bugs/2026-09-17-bug-015-mermaid-click-link-navigation.md) Mermaid の `click` のリンク | `util.js` の `linkHref` ほか（SVG の `xlink:href` を捕まえていない）。**仕様の不足**（`strict` で止まると見ていた） | 対象外（フロントエンド） | ウィンドウを操作しない | **リンクを押さない**（描くだけ） | **E2E-234（手動）** |
| [BUG-016](../bugs/2026-09-17-bug-016-link-middle-click.md) リンクの中ボタン | `viewer.js`（`auxclick` を受けていない） | 対象外 | 同上 | 関係しない | **E2E-264（手動。W1 / L1）** |
| [BUG-017](../bugs/2026-09-18-bug-017-search-hits-before-rendering.md) 描く前の検索 | `search.js`（描画が原文を置き換える順序を考えていない） | 対象外 | 同上 | `search.js` を読まない | **E2E-271（手動）** |
| [BUG-018](../bugs/2026-09-21-bug-018-task-checkbox-accent-color.md) チェックボックスの色 | `markdown.css`（`accent-color` を指定していない。**描画エンジンの既定に委ねた**） | 対象外 | 同上 | **見えない**（Chromium 系しか起動しない） | **E2E-231（手動。L1）** |
| [BUG-019](../bugs/2026-09-21-bug-019-context-menu-copy-webkitgtk.md) `Copy` で選択が消える | `contextmenu.js`（フォーカスの移動で選択を解除する WebKit の振る舞い） | 対象外 | 同上 | 見えない（同上） | **E2E-371（手動。L1）**。v1.2.0 の修飾は E2E-404 / E2E-405 |
| [BUG-020](../bugs/2026-09-21-bug-020-file-drop-webview-navigation.md) ドロップで WebView が遷移 | `dnd.js`（`dataTransfer.types` の違いで `preventDefault` に届かない） | 対象外 | **ドロップを送る経路が無い** | 関係しない | **E2E-223 / E2E-381（手動。L1）** |
| [BUG-021](../bugs/2026-09-28-bug-021-mermaid-neo-look.md) Mermaid の `neo` | `lazy.js`（`look` を省き、同梱資産の既定に委ねた） | 対象外 | ウィンドウを操作しない | **捕まえる。** 描けた図のノードと影の色を見る（BR-054。判定は UT-816。4.167.0 までは `data-look`）。**GitHub と同じかは見えない**（それは BUG-047 の行） | **E2E-234 の確認内容 8（手動。既定の表示が、決めた既定の見た目であること。4.168.0 で、影の無いことから改めた）。再発防止は描画スモークが自動化した** |
| [BUG-022](../bugs/2026-10-04-bug-022-github-hr-thickness.md) GitHub の水平線 | **GitHub の側の変更**（`markdown.css` が古い値のまま） | 対象外 | 同上 | **見えない**（GitHub と見比べない） | **E2E-231（手動。GitHub と見比べる）** |
| [BUG-023](../bugs/2026-11-08-bug-023-history-step-on-open-failure.md) 履歴の移動で開けない | `desktop/bind.go`（`historyStep`）と `internal/session`。**仕様の不足** | 取り除いて位置を戻す判断は **UT-804**（`Peek` / `Step` / `Drop`）。**開けなかったときに `Drop` を呼ぶのは `desktop` であり対象外** | 同上 | 関係しない | **E2E-262（手動）** |
| [BUG-024](../bugs/2026-11-08-bug-024-state-screen-not-in-history.md) 状態画面を履歴に積まない | `desktop/open.go` の `commitPending`。**仕様の不足** | 対象外（`desktop`） | 同上 | 関係しない | **E2E-322（手動）**。状態画面から戻る手順は E2E-345 の手順 6・E2E-381 の手順 9・E2E-395 の手順 3 にもある |
| [BUG-025](../bugs/2026-11-08-bug-025-nested-alerts.md) 入れ子の引用の Alert | `internal/renderer/alerts.go`（すべての引用を見る）。**仕様の不足** | **捕まえる。** UT-204（`alerts_test.go` の期待値が GitHub と違っていた）と、`showcase.md` の入れ子の例のゴールデン（UT-214。4.79.0） | 関係しない | 関係しない | **UT-204 / UT-214 と E2E-233（GitHub と見比べる）** |
| [BUG-026](../bugs/2026-11-08-bug-026-stale-embedded-image.md) 書き換えた画像が古いまま | `internal/renderer`（URL がパスだけで決まる）。**仕様の誤り**（`no-store` で足りると見ていた） | 版の規則は **UT-808 / UT-210 / UT-117**。**WebView が使い回すことは見えない** | ウィンドウを操作しない | **見えない**（画像を書き換えない） | **E2E-236（手動。W1 / L1）** |
| [BUG-027](../bugs/2026-11-08-bug-027-footnote-edit-ref-order.md) 脚注の中のタスクと表 | `internal/renderer/editref.go`（目印を付ける時点の木）。**仕様の不足** | **捕まえる。** 目印と書き換える位置を同じ入力で突き合わせる（UT-217 / UT-218）。書き換える行は UT-109 のケース 13 と UT-110 のケース 23 | 同上 | 関係しない | **UT-217 / UT-218 と E2E-383 / E2E-384（手動）** |
| [BUG-028](../bugs/2026-11-09-bug-028-pane-title-empty.md) ペインの見出しが空 | `frontend/js/panes.js`（見出しの文字をどこからも入れていない）。**仕様の不備**（埋めるモジュールを割り当てていなかった） | 対象外（UT-002） | ウィンドウを操作しない | **`index.html` を読まない** | **E2E-241 の確認内容 7・9（手動）** |
| [BUG-029](../bugs/2026-11-09-bug-029-svg-no-size-collapsed.md) 大きさを持たない SVG が 0 × 0 | `frontend/js/media.js` と `markdown.css`（画像を包む `inline-block` の器の中で幅 0 に縮む）。**仕様の不備**（DSP-124 の「包む前と大きさが変わらない」が大きさを持たない画像で成り立たない）と、v1.2.0 の仕様の前提の誤り（Chromium は `naturalWidth` を 300 と返す） | 対象外（UT-002） | ウィンドウの中を見ない | **画像を包まない**（`markBrokenImages` だけを呼ぶ） | **E2E-236 の確認内容 13・E2E-393 の確認内容 8（手動）** |
| [BUG-030](../bugs/2026-11-11-bug-030-plantuml-size-limit.md) PlantUML の上限が小さすぎた | `frontend/js/puml.js`（`maxSvgSize` の値）。**仕様の不足**（上限を実用の図の大きさで決めていなかった） | 判定に **UT-812** | ウィンドウを操作しない | **捕まえる。** `plantuml-limits.md` の 9 節（上限のすぐ下の図）が描けることを見る（上限が戻れば描けない） | **描画スモークと E2E-239（手動。W1 / L1）/ E2E-240 / E2E-271（手動。W1）** |
| [BUG-031](../bugs/2026-11-12-bug-031-theme-reset.md) テーマが OS へ戻る | `desktop/bind.go`（空文字を写す）と `desktop/lifecycle.go`（構造体まるごと保存）。**仕様の不足** | 判断の部品は **UT-507 / UT-508**（`Merge` / `SaveChanges` / `ThemeFromPatch`）。**呼び出し側は対象外**（UT-002） | 設定ファイルを見ない | 関係しない | **UT-507 / UT-508 と E2E-282 / E2E-311 / E2E-315（手動）** |
| [BUG-032](../bugs/2026-11-29-bug-032-window-size-maximized.md) 最大化の前の大きさが保存されない | `desktop/lifecycle.go`（大きさを閉じるときと保存の予約でしか読まない）。**仕様の不足**（IMP-194 が読む契機を「保存の直前」に限っていた） | 対象外（`desktop`。UT-002） | ウィンドウを操作しない | 関係しない | **E2E-312 の確認内容 5（手動）** |
| [BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md) 生 HTML の画像の相対パス | `internal/renderer`（画像の URL の書き換え（IMP-118）を画像記法にだけ当て、生 HTML の `img` の `src` を書き換えていない）。**仕様の不足** | **捕まえる。** 生 HTML の画像のケース（相対・`./` 付き・`<p>` の中・`http(s)`・`data:`・`/__local/` で始まるもの）を UT-210 に足す | ウィンドウの中を見ない | **捕まえる**（4.106.0。利用者の判断。`smoke.md` に生 HTML の `<img>` に相対パスで書いた読める画像を置いた。`src` を書き換えなければページの URL として解かれて読めず、`.img-broken` に置き換わって画像の検査が落ちる。判定は UT-811 のケース 12・13。4.105.0 までは置いていなかった） | **UT-210、描画スモーク（E2E-109 の 4。Chromium 系だけ）と E2E-236 の手順 11・確認内容 14（手動。W1 / L1）** |
| [BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md) OneDrive のクラウドのファイル | `internal/document`（書き込み。IMP-107）と `internal/assetsrv`（画像の配信。IMP-161）が `IsRegular` で判定する。**あわせて、エディタに渡す文書の検査（`internal/opener`。IMP-171）とツリーの判定（`internal/filetree`。IMP-135）も同じ判定にそろえる**。**仕様の不備（直し漏れ。IMP-107 / IMP-161 自身が「通常のファイル」と書いていた。4.87.0 / 4.88.0 は IMP-102 と IMP-135 だけを直した）** | **判定（`mdfile`）だけを UT-105 が見る。** 呼び出し側（`document`・`assetsrv`・`opener`・`filetree` がその判定を使うこと）は見ない。クラウドのファイルそのものはテストで作れない | 関係しない | 関係しない | **UT-105 と実機での確認**（手動テストのケースを持たない。90.6.5 の「実機で確かめるもの」） |
| [BUG-035](../bugs/2026-11-30-bug-035-window-fit-screen.md) 小さな画面でウィンドウを縮めない | `desktop`（起動の手順で画面の大きさを見ていない。UI-011 の 90 % が v1.0.0 から実装されていない） | **縮める計算（`session.FitWindow`）だけを UT-820 が見る。** 画面の大きさを得て当てる呼び出し側は対象外（`desktop`。UT-002） | ウィンドウの大きさを測らない | 関係しない | **UT-820 と E2E-312 の手順 7・8 と確認内容 6・7（手動。W1）、手順 9 と確認内容 8（手動。L1。4.108.0）** |
| [BUG-036](../bugs/2026-11-30-bug-036-format-group-focus.md) 修飾の群を隠すとフォーカスが落ちる | `frontend/js/editmode.js`（隠す前にフォーカスを移していない）。**仕様は既にあり、実装の欠落** | 対象外（UT-002） | **キー入力を送る経路が無い** | 関係しない | **E2E-404 の手順 18・確認内容 18（手動）** |
| [BUG-037](../bugs/2026-11-30-bug-037-plantuml-drawing-look.md) 描いている間の PlantUML の原文の見た目 | `frontend/css/components.css`（隠した図の器にも図の地と角丸の規則が当たる）。**仕様の不足**（DSP-272 がいつ見た目を変えるかを定めていなかった） | 対象外（UT-002） | ウィンドウの中を見ない | **見えない**（描き終えた結果だけを見て、見た目を測らない） | **E2E-271 の手順 14・確認内容 19（手動）**。描き終えるまで数秒かかる `slow-plantuml.md` で見る（シーケンス図はメインスレッドを止め、途中が画面に出ないことがある。BUG-030） |
| [BUG-038](../bugs/2026-11-30-bug-038-expand-nosize-svg.md) 大きさを持たない SVG の拡大画面の `1:1` | `frontend/js/`（拡大画面の本来の大きさ（IMP-253）を、大きさを持たない画像かどうかを `naturalWidth` が 0 かだけで見分けて決めている。Chromium は 300 を返す）。**仕様の不備（4.91.0 の直しが `naturalSize` に届いていなかった）** | 対象外（UT-002） | ウィンドウを操作しない | **拡大画面を開かない** | **E2E-393 の確認内容 8（手動。W1）** |
| [BUG-039](../bugs/2026-11-30-bug-039-filter-panel-focus.md) フィルターの枚からフォーカスを奪う | `frontend/js/viewer.js`（IMP-220 の手順 11 が、開いているツリーのフィルターの枚を、フォーカスを奪わない画面に数えていない）。**仕様の不足** | 対象外（UT-002） | ウィンドウを操作しない | 関係しない | **E2E-248 の手順 15・16・確認内容 15・16（手動。16 はツリーの右クリックメニューの `Open`。4.110.0）** |
| [BUG-040](../bugs/2026-11-30-bug-040-readdir-not-in-tree.md) 展開の途中でツリールートが変わる | `desktop/tree.go`（`ReadDir` が `ErrNotInTree` を通知しないという決まりに反して、内部の文言を返す）。**仕様の食い違い（IMP-196 と IMP-308 が `ReadDir` の失敗を出すとしていた）＋ 前提の誤り** | 対象外（`desktop`。UT-002） | ウィンドウを操作しない | 関係しない | **コードを読んで確かめる**（競合であり、手動テストでは再現しにくい。手動テストのケースを持たない。90.6.5） |
| [BUG-041](../bugs/2026-11-30-bug-041-raw-html-align.md) 生 HTML の `align` が落ちる | `internal/renderer`（サニタイズが `align` を表のセル（`th` / `td`）にしか許さず、`p`・`div`・`h1`〜`h6`・`img`・`table` の `align` を落とす。GitHub は中央寄せなどに使う）。**仕様の不足**（MD-072 が生 HTML の `align` を決めておらず、IMP-116 は表の桁揃えのためだけに許していた） | **捕まえる。** 生 HTML の `align`（`left` / `center` / `right` を通し、ほかの値は落とす）のケースを UT-209 に足す | ウィンドウの中を見ない | **見ない**（`smoke.md` に生 HTML の `align` を置いていない） | **UT-209 と E2E-236 の確認内容 14（手動。W1 / L1）** |
| [BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md) Front Matter の区切りの見分け方 | `internal/renderer`（前処理と goldmark-meta。区切りの規則が MD-073 と違い、読めない YAML の行を本文に残す）。**仕様の不足**（IMP-111 が goldmark-meta の規則を確かめていなかった）。**v1.2.0 の追加要望の実装（P40）で直した**（4.129.0 で状態を改めた。それまでは「未修正（v1.2.0 の次の rc の実装で直す）」） | **捕まえる。** UT-211（区間。BUG-042 の (a)〜(d) と行頭の空白の (b'')）と UT-227（器） | ウィンドウの中を見ない | 関係しない（区切りの崩れた形を `smoke.md` に置いていない） | **UT-211 と E2E-414（手動。W1）**（4.120.0 で行を足した） |
| [BUG-043](../bugs/2026-12-13-bug-043-large-document-heading-lookup.md) 大きな文書が数秒止まる | `frontend/js/util.js` と `outline.js`（見出しを 1 つ引くたびに本文全体を走査する） | 対象外（UT-002）。判定に **UT-829** | ウィンドウを操作しない | **捕まえる。** 見出し 1,000 個の文書で、アウトラインの組み立てと末尾での判定の時間を見る（BR-054） | **描画スモークと、E2E-381 / E2E-412（手動。秒数）、E2E-253 の確認内容 8（手動。末尾での追従）** |
| [BUG-044](../bugs/2026-12-13-bug-044-open-anyway-rendering-label.md) `Rendering...` に変わらない | `frontend/js/overlay.js`（文言だけがあり、使う処理が無い） | 判定に **UT-830** | 同上 | 関係しない | **`scripts/jscheck`（使われていない文言。CI が毎回）と E2E-322（手動）** |
| [BUG-045](../bugs/2026-12-13-bug-045-copy-button-tooltip.md) コピーボタンのツールチップ | `frontend/js/copy.js`（`title` を付けている） | 対象外 | 同上 | `title` を見ない | **E2E-351（手動）** |
| [BUG-046](../bugs/2026-12-13-bug-046-task-checkbox-disabled-color.md) 読み取り専用のチェックボックスの色 | `frontend/css/markdown.css`（押せない部品への `accent-color` の効き方が WebKitGTK と Chromium で違う） | 対象外 | 同上 | **見えない**（Chromium だけ） | **E2E-231（手動。W1 / L1）** |
| [BUG-047](../bugs/2026-12-13-bug-047-github-mermaid-neo-look.md) GitHub の Mermaid が `neo` になった | **GitHub の側の変更** | 対象外 | 同上 | 決めたとおりに描いているかだけを見る（UT-816。**GitHub と同じかは見えない**） | **E2E-234（手動。`GitHub view` で見比べる）と、BR-055 の道具** |
| [BUG-048](../bugs/2026-12-13-bug-048-status-path-bidi.md) ステータス領域のパスの先頭が末尾に回る | `frontend/css/components.css` と `status.js`（右から左に描く行に、印を付けずにパスを入れる） | 対象外 | 同上 | `status.js` を読まない | **E2E-238 / E2E-247（手動。L1 は `/` で始まる絶対パス、W1 は数字で始まる名前）** |
| [BUG-049](../bugs/2026-12-13-bug-049-window-size-mutter-auto-maximize.md) GNOME が最大化し、保存値が大きいまま残る | `desktop/lifecycle.go`（縮めた大きさを控えない） | 縮める計算は **UT-820**。控えるのは `desktop` であり対象外 | ウィンドウの大きさを測らない | 関係しない | **E2E-312（手動。L1）** |
| [BUG-050](../bugs/2026-12-13-bug-050-input-undo-webkitgtk.md) L1 の入力欄の `Ctrl+Z` | `frontend/js/shortcuts.js`（WebView の既定に任せた） | 対象外 | **キー入力を送る経路が無い** | 見えない（Chromium だけ） | **E2E-274 / E2E-387（手動。L1）** |
| [BUG-051](../bugs/2026-12-13-bug-051-plantuml-missing-end-rendered.md) `@enduml` の無い図が描かれる | **仕様の前提の誤り**（処理系の版で変わる動きを仕様に書いていた） | 切り出しは **UT-223 / UT-224**。判定に **UT-827** | 同上 | **捕まえる。** 決めた例が期待どおりの図・エラー図・理由になることを見る（BR-054） | **描画スモークと E2E-391（手動）** |
| [BUG-052](../bugs/2026-12-13-bug-052-shift-tab-key-webkitgtk.md) L1 の `Shift+Tab` | `frontend/js/codeedit.js` ほか（`event.key` だけで判定する。WebKitGTK は `Unidentified` を届ける） | 判定に **UT-830** | 同上 | 見えない（Chromium だけ） | **E2E-401 ほか（手動。L1 で押す）。判定の場所が散らないことは `scripts/jscheck`（CI が毎回）** |
| [BUG-053](../bugs/2026-12-13-bug-053-format-selection-lost-on-tab-webkitgtk.md) L1 のキーボードでの修飾 | `frontend/js/format.js`（ほかのボタンを経由すると選択の控えを捨てる） | 対象外 | 同上 | 見えない | **E2E-404 / E2E-405（手動。L1）** |
| [BUG-054](../bugs/2026-12-13-bug-054-menu-keyboard-highlight-webkitgtk.md) メニューの選んでいる項目が見えない | `frontend/css/components.css`（`:focus-visible` に頼る。WebKitGTK はスクリプトによるフォーカスの移動で立てない） | 対象外 | 同上 | 見えない | **E2E-242 / E2E-371 / E2E-405（手動。L1）** |
| [BUG-055](../bugs/2026-12-13-bug-055-front-matter-alias-github.md) 別名のある Front Matter | **検証用データ**（GitHub が表にしないものを、見比べの文書に入れていた） | 表の組み立ては UT-228 | 関係しない | 関係しない | **E2E-413（手動。GitHub と見比べる）** |
| [BUG-056](../bugs/2026-12-13-bug-056-png-error-diagram-testdata.md) エラーにならない構文エラー | **検証用データ**（`testdata/e2e/png.md` の 3 節） | 判定に **UT-827** | 関係しない | **捕まえる**（BR-054） | **描画スモークと E2E-422（手動）** |
| [BUG-057](../bugs/2026-12-13-bug-057-page-shift-mermaid-tooltip.md) 画面全体が 6px ずれる | `frontend/css/components.css`（Mermaid が `body` に足す要素の位置を決めていない） | 判定に **UT-828** | ウィンドウを操作しない | **原因を捕まえる。** 描き終えた後のページの大きさが画面を超えないことを見る（BR-054） | **描画スモークと E2E-252（手動）** |
| [BUG-058](../bugs/2026-12-13-bug-058-status-message-transparent-dark.md) Dark の知らせの重なり | `frontend/css/components.css`（半透明の色を、そのまま背景にした） | 対象外 | ウィンドウの中を見ない | 関係しない | **E2E-225（手動。Dark）** |
| [BUG-059](../bugs/2026-12-13-bug-059-mermaid-tooltip-remains.md) Mermaid のツールチップが残る | `frontend/js/lazy.js` ほか（図を取り除く前に消していない） | 対象外 | ウィンドウを操作しない | ノードに乗せない | **E2E-234（手動）** |
| [BUG-060](../bugs/2026-12-13-bug-060-outline-title-shrinks.md) アウトラインの見出しの行が縮む | `frontend/css/components.css`（縮まない指定が無い） | 対象外 | ウィンドウの中を見ない | 関係しない | **E2E-253（手動）** |
| [BUG-061](../bugs/2026-12-13-bug-061-outline-highlight-stuck.md) 一気のスクロールで強調が止まる | `frontend/js/outline.js`（見張る範囲が帯だけ） | 対象外 | ウィンドウを操作しない | **スクロールしない**（末尾での判定を直接呼ぶだけ） | **E2E-253（手動）** |
| [BUG-062](../bugs/2026-12-13-bug-062-editor-radio-accent-color.md) ラジオボタンの色 | `frontend/css/components.css`（`accent-color` を指定していない） | 対象外 | ウィンドウの中を見ない | 見えない | **E2E-341（手動。L1）** |
| [BUG-063](../bugs/2026-12-13-bug-063-tree-root-name-empty.md) 根のツリールートの名前が空 | `frontend/js/filetree.js`（パスの最後の要素だけを出す） | 対象外 | 同上 | 関係しない | **E2E-247 / E2E-250（手動。L1）** |
| [BUG-064](../bugs/2026-12-13-bug-064-side-button-closes-menu-webkitgtk.md) L1 のサイドボタン | `frontend/js/`（サイドボタンを、外のクリックとして扱う） | 対象外 | **ボタンを送る経路が無い** | 関係しない | **E2E-266（手動。L1）** |
| [BUG-065](../bugs/2026-12-13-bug-065-select-all-key-whole-page.md) `Ctrl+A` の範囲 | `frontend/js/shortcuts.js`（標準の「すべて選択」に任せた） | 対象外 | **キー入力を送る経路が無い** | 関係しない | **E2E-371 / E2E-274 / E2E-373 / E2E-341 / E2E-353（手動）** |
| [BUG-066](../bugs/2026-12-13-bug-066-outline-on-state-screen.md) 状態画面のアウトライン | `frontend/js/overlay.js` ほか（アウトラインを空にしていない） | 対象外 | ウィンドウの中を見ない | 関係しない | **E2E-322 / E2E-214（手動）** |
| [BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md) ダイアログが出ない | `desktop/bind.go`（無いディレクトリを渡すと、Wails がダイアログを出さない） | **渡す値は UT-824。** 呼び出し側は対象外（`desktop`） | ダイアログを開かない | 関係しない | **UT-824 と、E2E-221 / E2E-324 / E2E-424（手動。E2E-424 は図の保存ダイアログ。4.134.0）** |
| [BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md) ツリールートを変えた後の強調とパス | `frontend/js/main.js`（ツリーを読み直してからパスを差し替える）と `desktop`（ドロップのイベントに表示用パスが無い） | 算出は UT-805 で緑。**順序と受け渡しは対象外** | ウィンドウを操作しない | 関係しない | **E2E-224 / E2E-247 / E2E-250（手動）。** rc.5 では、1 つの確認内容に 2 つのことが書いてあり、片方だけを見て OK と記録した（E2E-206 の決まりを 4.133.0 で足した） |
| [BUG-069](../bugs/2026-12-13-bug-069-github-style-omissions.md) 体裁の拾い漏らし | `frontend/css/markdown.css`（手本から移していない規則が 9 つ） | 対象外。`showcase.md` に見本を足す（UT-214） | ウィンドウの中を見ない | 見た目を測らない | **E2E-231 の確認内容 20〜25・35（`GitHub view`）と 36（既定の表示）（手動）と、BR-055 の道具**（目での見比べは、v1.0.0 から 9 つとも通り抜けていた。**チェックボックスの位置と表の数字の幅は目では気づけず、道具だけが挙げる**。4.134.0） |
| [BUG-070](../bugs/2026-12-14-bug-070-svg-image-natural-size-webkitgtk.md) L1 の縮めた SVG の画像にボタンが出ない | `frontend/js/media.js`（本来の大きさを、縮めて出している画像の `naturalWidth` から取る）。**仕様の誤り**（IMP-228 の前提が WebKitGTK の SVG で成り立たない） | 対象外 | ウィンドウの中を見ない | Chromium しか起動しない | **E2E-351 の確認内容 9・10（手動。L1）**（4.138.0。この表の行は 4.140.0 で足した） |
| [BUG-071](../bugs/2026-12-14-bug-071-render-error-detail.md) 描画できなかった理由が画面に出ない | `desktop/errors.go`（`render-error` の `Message` に、1 行目と同じ定型文を入れる） | 対象外（`desktop`）。`document.Load` は理由の入ったエラーを返しており緑 | ウィンドウの中を見ない | Go の境界を通らない | **E2E-322 の確認内容 21（手動。W1）**（4.141.0）。それまでは、この画面を出す手順がどのケースにも無かった——変換に失敗する文書は作れないが、W1 でファイルを排他で開いておけば同じ画面になる |
| [BUG-072](../bugs/2026-12-14-bug-072-startup-unusable-path.md) OS が受け付けない名前で起動 | `desktop/bind.go`（起動時のパスの確かめの失敗を、文書を開く経路の分類に通す） | 対象外（`desktop`）。パスの解決（UT-803）は正しくエラーを返しており緑 | **生きていることだけを見る**（E2E-105）ので緑 | 関係しない | **E2E-321 の確認内容 5・6（手動）**（4.141.0） |
| [BUG-073](../bugs/2026-12-14-bug-073-held-update-tree-root.md) 編集欄を閉じた後に古いパスへ戻る | `frontend/js/main.js`（控えた再描画が、届いた時点のツリールートからの表示用パスを持つ）。**仕様の不足** | 対象外 | ウィンドウを操作しない | 関係しない | **E2E-247 の確認内容 28・29（手動）**（4.141.0） |
| [BUG-074](../bugs/2026-12-14-bug-074-drive-letter-link.md) ドライブ文字で始まるリンク | `internal/renderer`（サニタイズが `C:` をスキームと読んで `href` を落とす）。**仕様の食い違い** | **捕まえる。** `href` の形は UT-209 のケース 57・58、戻すのは UT-210 のケース 20 | リンクを押さない | リンクを押さない | **E2E-264 の確認内容 9〜11（手動。W1）**（4.141.0） |
| [BUG-075](../bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md) 綴りの違うパスで開いた文書の強調 | `internal/session` と `desktop`（受け取った綴りのまま持つ）。**仕様の不足** | **綴りを直す関数と、起動時の解決を捕まえる**（UT-832、UT-803 のケース 14〜17）。ダイアログ・ドロップ・リンクで当てるのは対象外（`desktop`） | ツリーの中を見ない | Go の境界を通らない | **E2E-213 の確認内容 4〜6 と、E2E-264 の確認内容 12（手動。W1）**（4.144.0） |
| [BUG-076](../bugs/2026-12-16-bug-076-default-view-style-omissions.md) 既定の表示の体裁の拾い漏らし | `frontend/css/markdown.css`・`components.css`（手本（GitHub）の規則を移していなかった 6 つ）。**実装の欠落と仕様の誤り 3 つ** | 対象外（CSS の値） | ウィンドウの中を見ない | 見た目を測らない | **BR-055 の道具と DOM 検査**（目では気づけない値。手動テストのケースを持たない。4.149.0。4.153.0 で行を足した） |
| [BUG-077](../bugs/2026-12-17-bug-077-watcher-switch-deadlock.md) 監視の切り替えで止まる | `internal/watcher`（`Watch` / `Unwatch` が、監視のゴルーチンの取る錠を持ったまま fsnotify の返事を待つ。Windows だけ）。**仕様の不足 ＋ 実装の誤り** | **捕まえる。** UT-405 のケース 5（4.154.0）。ケース 4 も遅いランナーでだけ捕まえており、ゆれと見誤っていた | 監視を切り替えない | 関係しない | **UT-405 のケース 5**（競合であり、手で起こす手順が無い。手動テストのケースを持たない。4.154.0） |
| [BUG-078](../bugs/2026-12-17-bug-078-aligned-image-gap.md) 寄せた画像と文字の間 | `frontend/css/markdown.css`（回り込む器に、手本の `img[align]` の余白を移していなかった。器が行の高さを取る。余白だけを足すと、本文より広い画像が余白の分だけ縮む）。**仕様の不足** | 対象外（CSS の値） | ウィンドウの中を見ない | 見た目を測らない | **BR-055 の道具と、E2E-231 の確認内容 38・39（手動。W1 / L1）**（4.155.0。広い画像の見本も足した。寄せた画像の見本は 4.134.0 で足したが、確認内容 37 は寄せと回り込みだけを見ていた） |
| [BUG-079](../bugs/2026-12-18-bug-079-ghcompare-bare-text.md) 比べる道具が `figure` の中の文字を挙げる | `scripts/ghcompare/collect.js`（要素に包まれていない文字を、本文の直下でしか集めない）。**道具の誤り**（配布物には関わらない） | 振り分けは UT-831 が見る。**集め方はページの中で動くため対象外** | 関係しない | 関係しない | **道具の出力そのもの**（「確かめるもの」から消え、文字を変えた文書では違いとして出る。4.156.0） |
| [BUG-080](../bugs/2026-12-18-bug-080-smoke-page-load-failure.md) 描画スモークがファイルを読めずに落ちる | `scripts/smoke`（ファイルを読めなかったことと、資産の問題を見分けない）。**道具の不備**（配布物には関わらない） | **捕まえる。** UT-819 のケース 20〜27（4.156.0） | 関係しない | **ここで落ちる**（届かなかったときだけやり直す。BR-054） | **UT-819 のケース 20〜27**（4.156.0） |
| [BUG-081](../bugs/2026-12-18-bug-081-details-open.md) `<details open>` が閉じて出る | `internal/renderer/sanitize.go`（`open` を許していない）と `frontend/js/viewer.js`（開いたものだけを引き継ぐ）。**仕様の不足** | **`open` が残ることを捕まえる**（UT-209 のケース 59・60。4.157.0）。再描画の引き継ぎは対象外 | ウィンドウの中を見ない | 文書に `open` の折りたたみが無い | **E2E-231 の確認内容 40（手動。W1 / L1）と、E2E-388 の確認内容 7・8（手動。W1）、BR-055 の道具**（4.157.0） |
| [BUG-082](../bugs/2026-12-18-bug-082-mermaid-stale-layout-measurement.md) 一部の PC で Mermaid の図が崩れる | 描画エンジン（WebView2）。描く途中の測定が、変える前の形を返す。`frontend/js/lazy.js` はその測定に頼っていた。**環境 ＋ 仕様の不足** | 判定は UT-833 | ウィンドウの中を見ない | **原因の作りに戻ったら捕まえる**（assets 部。描く間に `getBBox` が呼ばれないこと。4.168.0。4.158.0〜4.167.0 は、壊れたエンジンの模擬で対策が効くことを見ていた） | **描画スモーク**。症状は壊れる PC でしか起きず、手で起こす手順が無い。**4.168.0 で、SVG を測らない Mermaid 13 に替えて、対策を外した** |
| [BUG-083](../bugs/2026-12-18-bug-083-mermaid-label-clipped-display-scale.md) 表示スケール 175 % で Mermaid のラベルが切れる | 同梱の Mermaid（測った幅と折り返しの幅を `===` で比べる）と Chromium の幅の誤差。`frontend/js/lazy.js` は手当てをしていなかった。**仕様の不足**（4.168.0 で、幅を等しいかどうかで比べない Mermaid 13 に替えて、手当てを外した） | 判定は UT-834 | ウィンドウの中を見ない | **捕まえる**（scale 部。175 % で描く。4.159.0） | **描画スモーク**と、E2E-234 の確認内容 15（手動。W1）（4.159.0） |
| [BUG-084](../bugs/2026-12-19-bug-084-raw-html-disallowed-tags.md) `<title>`・`<script>` などの中身が消え、閉じが無いと後ろが消える | `internal/renderer`（tagfilter が無い。bluemonday が中身ごと飛ばす）。**仕様の不足** | **捕まえる**（UT-209 の 61〜64。4.160.0） | 対象外（変換だけで決まる） | 対象外 | **単体テスト**と、E2E-231 の確認内容 |
| [BUG-085](../bugs/2026-12-19-bug-085-raw-html-attributes.md) 見た目の変わる属性と `ol` の `start` を落とす | `internal/renderer/sanitize.go`。**仕様の不足 ＋ 前提の誤り** | **捕まえる**（UT-209 の 65〜69） | 対象外 | 対象外 | **単体テスト**と、E2E-231 の確認内容 |
| [BUG-086](../bugs/2026-12-19-bug-086-raw-html-id-anchor.md) 生 HTML の `id` と `<a name>` へ移れない | `sanitize.go` と `frontend/js/util.js`（`findInDocument`）。**仕様の不足** | 属性は **UT-209 の 72・73・UT-219 の 14・15**。移るのは対象外 | 対象外 | 対象外 | E2E-264 の確認内容 |
| [BUG-087](../bugs/2026-12-19-bug-087-raw-html-url-space.md) 空白を含むパスの画像が出ず、リンクにならない | `internal/renderer`（サニタイズの前）。**受け入れた制限の見直し** | **捕まえる**（UT-209 の 70・71・UT-210 の 17・21） | 対象外 | 対象外 | **単体テスト**と、E2E-236・E2E-264 の確認内容 |
| [BUG-088](../bugs/2026-12-19-bug-088-raw-html-pre-lang.md) `<pre lang>` をコードブロックとして扱わない | `internal/renderer`（`prelang.go`）と `refs.js`。**仕様の不足** | **捕まえる**（UT-209 の 76〜79・UT-108 の 15） | 対象外 | 目印の照合（UT-815） | **単体テスト**と、E2E-231 の確認内容 |
| [BUG-089](../bugs/2026-12-19-bug-089-github-view-www-autolink.md) `GitHub view` でタグの直後の `www.` がリンクになる（**4.162.0 で取り下げた**。GitHub のファイルの表示もリンクにする） | **誤った前提**（壊れていなかった）。4.160.0 の直しを取り除いた | リンクのままで印を付けないことは **UT-217 の 34**。前提の誤りに気づくための道具は **UT-831 の `report` と `probe`** | 対象外 | 対象外 | E2E-231 の確認内容 45 |
| [BUG-090](../bugs/2026-12-19-bug-090-github-view-copy-button.md) `GitHub view` のコピーボタンの置き方と見た目 | `github.css`。**受け入れた違いの見直し** | 対象外 | 対象外 | 対象外 | `scripts/ghcompare`（コードブロックの大きさ）と E2E-231 の確認内容 |
| [BUG-091](../bugs/2026-12-19-bug-091-github-view-mermaid-page.md) `GitHub view` の Mermaid（ラベル・行の間隔・枠） | `lazy.js`・`github.css`。**見立ての誤り ＋ 拾い漏らし** | 判定は UT-816 の 15〜19 | 対象外 | **捕まえる**（github 部。4.160.0） | **描画スモーク**と、E2E-231 の確認内容 |
| [BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md) `GitHub view` の Front Matter（別名と TOML） | `internal/renderer`（器）と `frontmatter.js`・`github.css`。**受け入れた違いの見直し** | 器は **UT-227 の 12〜16**。見せ方は対象外 | 対象外 | 対象外 | E2E-413 の確認内容 |
| [BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md) 裸の URL がリンクにならない所がある | `internal/renderer`（goldmark の `Linkify` に任せていた。始まりの条件と、生 HTML・Front Matter の中）。**前提の誤り ＋ 仕様の不足** | **捕まえる**（UT-235。4.163.0） | 対象外（変換だけで決まる） | `GitHub view` の範囲の切り替えを捕まえる（github 部） | **単体テスト**と、E2E-231 の確認内容 48〜50 |
| [BUG-094](../bugs/2026-12-19-bug-094-anchor-without-href-color.md) 行き先の無い `a` がリンクの色で出る | `frontend/css/markdown.css`（手本の `a:not([href])` の規則を移していなかった）。**仕様の不足** | 対象外（CSS の値） | 対象外 | 見た目を測らない | **BR-055 の道具**（見本は `testdata/showcase.md`。4.164.0）と、E2E-231 の確認内容 51 |
| [BUG-095](../bugs/2026-12-19-bug-095-ghcompare-table-caption.md) 比べる道具が表の題の文字を挙げる | `scripts/ghcompare/collect.js`（GitHub の表の包みを、出さない包みに数えていない）。**道具の誤り**（配布物には関わらない） | 振り分けは UT-831 が見る。**集め方はページの中で動くため対象外** | 関係しない | 関係しない | **道具の出力そのもの**（「確かめるもの」から消え、題の文字を変えた文書では違いとして出る。4.165.0） |
| [BUG-096](../bugs/2026-12-19-bug-096-inline-image-vertical-position.md) `align="middle"` などの小さな画像が下にずれる | `frontend/js/media.js`・`frontend/css/markdown.css`（画像の器が 1 行分の高さを持つ）。**仕様の不足** | 対象外（画面の配置） | 対象外 | 見た目を測らない | **BR-055 の道具**（見本は `testdata/showcase.md`。4.166.0）と、E2E-231 の確認内容 52 |
| [BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md) TOML の Front Matter がある文書で、画像が壊れる | `internal/renderer`（画像の URL に印を付ける条件と、走査する条件の食い違い）。**仕様の不足** | **捕まえる**（UT-210 のケース 22〜24・UT-227 のケース 20。4.172.0） | 対象外 | 対象外 | **単体テスト**と、E2E-413 の確認内容 15・17（手動） |
| [BUG-098](../bugs/2026-12-20-bug-098-comment-line-number.md) 注釈の後ろの表・リストの先頭の行番号 | `internal/renderer/lines.go`（画面に出ない注釈にも行の目印を付けていた）。**仕様の不足** | **捕まえる**（UT-230 のケース 23〜28。4.172.0） | 対象外 | 対象外 | **単体テスト**と、E2E-412 の確認内容 15・16（手動。4.172.0） |
| [BUG-099](../bugs/2026-12-20-bug-099-toml-body-url-range.md) `GitHub view` の TOML の中の裸の URL の範囲 | `internal/renderer`（鍵の無い描画で、範囲の印が付かない）。**仕様の不足** | **捕まえる**（UT-227 のケース 18・19。4.172.0） | 対象外 | 対象外 | **単体テスト**と、E2E-413 の確認内容 16（手動） |
| [BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md) 生 HTML の画像の `%`・`px` の幅と `<picture>` | `internal/renderer`（サニタイズ）と `media.js`（`img` だけを包む）。**仕様の不足** | 通す値と `srcset` の書き換えは捕まえる（UT-209 のケース 83〜88・UT-210 のケース 25〜31。4.172.0）。選び直しと置き方は対象外 | 対象外 | **選び直すことを捕まえる**（UT-811 のケース 15〜20。4.172.0）。`%` の幅の置き方は測らない | **BR-055 の道具**（見本は `testdata/showcase.md`）と、E2E-236 の確認内容 16〜25（手動。W1 / L1。4.172.0） |
| [BUG-101](../bugs/2026-12-20-bug-101-tree-reopens-on-update.md) 更新のたびにツリーが開き直す | `frontend/js/navigate.js`（どの描画でも経路を開く）。**実装が仕様と違う** | 対象外 | 対象外 | 通らない | **E2E-243 の手順 5〜8・確認内容 3〜9（手動。更新では開き直さないことと、`F5`・出し直し・別の文書では開くことの両方向）**（4.172.0） |
| [BUG-102](../bugs/2026-12-20-bug-102-state-screen-zoom.md) 状態画面に表示倍率が効かない | `zoom.js`・`components.css`。**実装と表示仕様が要求と違う** | 対象外 | 対象外 | 通らない | **E2E-273 の手順 11〜13・確認内容 14〜19（手動）**（4.172.0） |
| [BUG-103](../bugs/2026-12-20-bug-103-plantuml-previous-kind.md) 前に描いた図の種類で描かれる PlantUML | `puml.js`（処理系が前の図の種類を覚えている）。**前提の誤り ＋ 仕様の不足** | 判定に **UT-827**・**UT-835** | 図を見ない | **捕まえる。** クラス図のすぐ後のシーケンス図で、参加者の名前が 2 回以上出ることを見る（`engine` 部と、色を当てた `style` 部） | **描画スモークと、E2E-455 の確認内容 9・E2E-453 の確認内容 4（手動）**（4.173.0） |
| [BUG-104](../bugs/2026-12-20-bug-104-plantuml-theme-ignored.md) PlantUML の組み込みのテーマ（`!theme`）が黙って無視される | `frontend/vendor/plantuml/`（テーマの定義の `themes.js` を同梱していない）。**前提の誤り** | 判定に **UT-827**・**UT-818** | 図を見ない | **捕まえる。** `!theme` を書いた図と書かない図の色が違うこと、同梱しないテーマがエラー図になることを見る（`engine` 部） | **描画スモークと、E2E-455 の確認内容 1〜3（手動。W1 / L1）**（4.176.0） |
| [BUG-105](../bugs/2026-12-20-bug-105-image-buttons-horizontal-scroll-webkitgtk.md) L1 で、広くて低い画像があると本文が横に動く | `mediabuttons.js`（いちど外側に置いて測っていた。WebKitGTK は、戻しても幅が残る）。**描画エンジンの差** | 対象外（画面） | 対象外 | Chromium しか起動しないので、**捕まえられない** | **E2E-236 の確認内容 26（手動。L1）**（4.175.0） |
| [BUG-106](../bugs/2026-12-20-bug-106-empty-link-destination.md) 行き先が空か `#` だけのリンクが文字になる | `internal/renderer`（bluemonday が、組み立て直して空になる `href` を落とす）と `viewer.js`。**仕様の不足** | **UT-209 のケース 89〜92 が捕まえる** | 対象外 | リンクを押さない | **UT-209 と、E2E-264 の確認内容 15〜17（手動）**（4.175.0） |
| [BUG-107](../bugs/2026-12-20-bug-107-unfinished-html-at-end.md) 書きかけの HTML で終わる文書で、脚注の一覧が消える | `internal/renderer/lines.go`（生 HTML のブロックの終わりの改行）。**仕様の不足** | **UT-209 のケース 93〜96 が捕まえる** | 対象外 | 見ない | **UT-209**（4.175.0） |
| [BUG-108](../bugs/2026-12-20-bug-108-last-table-margin.md) 文書の最後の表の下の余白が 16px 少ない | `markdown.css`（末尾の規則が表にも当たる）。**拾い漏らし** | 対象外（画面） | 対象外 | 余白を見ない | **`scripts/ghcompare`（BR-055）**。rc を打つ前に人が動かす（4.175.0） |
| [BUG-109](../bugs/2026-12-20-bug-109-ghcompare-div-text.md) （開発用の道具）`ghcompare` が `<div>` に直に書いた文字を比べない | `scripts/ghcompare/collect.js`。**道具の取りこぼし** | 判定だけを見る（UT-831） | 対象外 | 対象外 | 文字を変えた見本で、違いとして出ることを見る（4.175.0） |
| [BUG-110](../bugs/2026-12-20-bug-110-image-buttons-table-scrollbar.md) 表の最後の行の低い画像で、表に縦のスクロールバーが出る | `mediabuttons.js`（ボタンが表の下へはみ出す）。**仕様の不足** | 対象外（画面） | 対象外 | 表の中の画像を見ない | **E2E-236 の確認内容 27（手動）**（4.175.0） |
| [BUG-111](../bugs/2026-12-20-bug-111-toml-body-unclosed-html.md) TOML の Front Matter の閉じていない HTML で、本文が消える | `internal/renderer/frontmattergh.go`（描いた部分を、開きと閉じのそろわないまま本文の前に置く）。**仕様の不足** | **UT-227 のケース 22・23 が捕まえる** | 対象外 | TOML の文書を見ない | **UT-227**（4.175.0） |
| [BUG-112](../bugs/2026-12-20-bug-112-link-state-screen-edit-box.md) リンクの応答を待つ間に編集欄を開くと、入力が消え、その後の操作が断られる | `frontend/js/navigate.js`（状態画面になる失敗だけを、編集欄のために控えていない）。**実装の漏れ** | 対象外（画面） | 対象外 | 画面の操作を通らない | **受け持つ層が無い**（応答の遅いリンク先と、その間の操作が要る。実装のときの DOM 検査と、本物の実行ファイルで確かめた。同じ処理を 2 か所に書かないことで防ぐ。4.180.0） |
| [BUG-113](../bugs/2026-12-20-bug-113-image-only-line.md) 画像だけの行が横に並び、次の段落との間の余白も無い | `internal/renderer`（GitHub が一番外側の画像を段落で包むことを知らなかった）。**仕様の不足** | **UT-209 のケース 97〜102 が捕まえる** | 対象外 | 段落の数だけを見る（UT-815 の一覧に、包んだ段落が 1 つある） | **UT-209** と、E2E-231 の確認内容 58（手動）、`scripts/ghcompare`（BR-055）（4.181.0） |
| [BUG-114](../bugs/2026-12-20-bug-114-ghcompare-remade-article.md) （開発用の道具）`ghcompare` がまれに止まり、受け入れた違いの 1 つが毎回出る | `scripts/ghcompare`（`collect.js` が、GitHub が作り直す前の本文の要素を持ったまま集める。受け入れる判定が、画像だけを見て段落を見ない）。**道具の不備**（配布物には関わらない） | 振り分けは **UT-831 の `classify` のケース 10・11 が捕まえる**。**待ち方はページの中で動くため対象外** | 対象外 | 対象外 | **UT-831** と、**道具の出力そのもの**（止まらず、「確かめるもの」が 0 件になる。4.182.0） |
| [BUG-115](../bugs/2026-12-26-bug-115-text-emoji-size.md) GitHub が大きく出す絵文字が、まわりの文字と同じ大きさ | `internal/renderer`（絵文字の包みが無い）。**仕様の不足** | **UT-236 が包む範囲を捕まえる**（大きさは CSS なので見ない） | 対象外 | 包みがあっても、見える文字の数え方が変わらないことだけを見る（UT-817 のケース 9） | **UT-236** と、E2E-231 の確認内容 59〜61・63（手動。GitHub と見比べる）、`scripts/ghcompare`（BR-055）（4.187.0） |
| [BUG-116](../bugs/2026-12-26-bug-116-footnote-rule-margin.md) 脚注の区切り線の上下の間隔が GitHub と違う | `markdown.css`（本文の水平線の余白がそのまま当たる）。**仕様の不足（拾い漏らし）** | 対象外（CSS）。道具の振り分けは UT-831 のケース 12 | 対象外 | 見えない（GitHub と見比べない） | **`scripts/ghcompare`**（BR-055。脚注の線の間隔を比べるようにした）と、E2E-231 の確認内容 62・63（手動）（4.187.0） |
| [BUG-117](../bugs/2026-12-26-bug-117-github-view-actor-shadow.md) `GitHub view` のシーケンス図の登場人物とリンク付きのノードに、GitHub に無い影が付く | `lazy.js`（影の値が、図のすべての箱に効く）。**仕様の不足** | 対象外（フロントエンド） | 対象外 | **捕まえる。** 登場人物の箱の影の数と、リンク付きのノードの影と文字の色を見る（UT-816） | **描画スモーク**と、E2E-234 の確認内容 16〜18（手動。GitHub と見比べる）（4.187.0） |
| [BUG-118](../bugs/2026-12-26-bug-118-mermaid-shadow-webkitgtk.md) L1 で Mermaid の図の影が出ない | `lazy.js`（WebKitGTK が描かない `drop-shadow()` のまま出す）。**描画エンジンの差 ＋ 仕様の不足** | 対象外 | 対象外 | **症状は見えない**（Chromium は描く）。**影の書き方が `drop-shadow()` のまま残っていないことを見る**（UT-816 のケース 20） | **E2E-234 の確認内容 19・E2E-422 の 9・E2E-441 の 37・E2E-452 の 21（手動。L1）。** 原因は描画スモークが自動で見る（4.187.0） |
| [BUG-119](../bugs/2026-12-26-bug-119-min-window-width-gtk.md) L1 で、最小の幅が 640 より狭くなり、ツールバーの `?` が欠ける。縮めて閉じた大きさが、次の起動で捨てられる | `desktop`（GTK は影とタイトルバーを最小の大きさに数える）と `internal/config`（最小より小さい値を壊れた値として扱う）。**前提の誤り** | **大きさの丸めは UT-504 のケース 5・28 が捕まえる。** ツールバーの詰め方は対象外（CSS） | 対象外 | 関係しない | **UT-504** と、E2E-266 の確認内容 15・16、E2E-312 の確認内容 11（手動。L1）（4.187.0） |
| [BUG-120](../bugs/2026-12-26-bug-120-checkbox-hover-webkitgtk.md) L1 で、編集モードのチェックボックスにマウスを乗せても帯が出ない | `markdown.css`（WebKitGTK は、OS の部品の `box-shadow` を捨てる）。**描画エンジンの差 ＋ 仕様の不足** | 対象外 | 対象外 | 見えない（Chromium だけで動く） | **E2E-382 の確認内容 9・10（手動。L1）**（4.187.0） |
| [BUG-121](../bugs/2026-12-26-bug-121-first-resize-style-recalc.md) L1 の大きな文書で、最初にウィンドウの大きさを変えたときに数秒止まる | `editmode.js` ほか（本文の祖先に CSS の変数を書く）。**実装の見落とし** | **変数を書く所が決めた所だけかを、`scripts/jscheck` が CI で毎回見る**（UT-830。書く相手の要素までは見ない） | 対象外 | 見出しの多い文書の速さ（UT-829）は、大きさの変化を見ない | **E2E-412 の確認内容 17（手動。L1）。** 同じ形の再発は `jscheck` が防ぐ（4.187.0） |
| [BUG-122](../bugs/2026-12-26-bug-122-keyboard-context-menu-target-webkitgtk.md) L1 で、キーから開いた右クリックメニューが、別の項目のものになる・開かない | `contextmenu.js`（届いた相手で項目を決める）。**前提の誤り** | 対象外 | キー入力を送る経路が無い | 画面の操作を通らない | **E2E-247 の確認内容 31〜33・E2E-463 の確認内容 7（手動。L1）**（4.187.0） |
| [BUG-123](../bugs/2026-12-26-bug-123-zoom-slow-webkitgtk.md) L1 で、表示倍率を変えるたびに 1〜数秒止まる | `zoom.js`・`base.css`・`markdown.css`（新しい文字の大きさのたびに書体を探し直し、1 目盛りごとに計算し直す）。**仕様の不足** | 対象外 | 対象外 | 見えない（Chromium では遅くない） | **E2E-468 の確認内容 13・14（手動。L1）**と、E2E-273 の確認内容 21・22（手動。押した回数を落とさないこと。W1）（4.187.0） |
| [BUG-124](../bugs/2026-12-26-bug-124-scroll-position-diagrams.md) 図のある文書で、リンク・戻る・`F5` の後に、見ていた所がずれる | `viewer.js`（描く前の本文で位置を決め、描いた後に合わせ直さない）。**仕様の不足**（W1 で合っていたのは、Chromium の働き） | 対象外 | 対象外 | 画面の位置を見ない | **E2E-226 の確認内容 6・7、E2E-264 の確認内容 18〜20（手動。W1 / L1）**（4.187.0） |
| [BUG-125](../bugs/2026-12-26-bug-125-format-triple-click.md) 3 回クリックで選んだ段落に、取り消し線と文字色を付けられない | `format.js`（選択の終わりが次のブロックの先頭にあるのを、2 つのブロックにまたがる選択とみなす）。**仕様の不足** | 対象外 | 対象外 | 選択を作らない | **E2E-404 の確認内容 22〜25・E2E-405 の確認内容 14（手動）**（4.187.0） |
| [BUG-126](../bugs/2026-12-26-bug-126-diagram-error-behind-buttons.md) 描けなかった図の理由の文が、右上のボタンの下に隠れる | `components.css`（理由の行がボタンの幅を考えていない）。**仕様の不足** | 対象外（CSS） | 対象外 | 理由の行が出たことだけを見る | **E2E-234 の確認内容 21・22、E2E-240 の 11、E2E-392 の 7、E2E-431 の 25（手動）**（4.187.0） |
| [BUG-127](../bugs/2026-12-26-bug-127-mono-subgraph-tint.md) `Mono` のサブグラフと状態の囲みの地が、紫がかって見える | `mermaidstyle.js`（囲みの色を渡さず、テーマの色が残る）。**仕様の不足** | 対象外 | 対象外 | **捕まえる。** `Mono` の入れ物の地と枠を見る（UT-835 のケース 29） | **描画スモーク**と、E2E-452 の確認内容 17（手動）（4.187.0） |
| [BUG-128](../bugs/2026-12-26-bug-128-unchecked-control-fill-webkitgtk.md) L1 の Dark で、チェックの無いチェックボックスとラジオボタンの中が白い | `markdown.css`・`components.css`（中の塗りを描画エンジンの既定に委ねた）。**描画エンジンの差 ＋ 仕様の不足** | 対象外 | 対象外 | 見えない（Chromium だけで動く） | **E2E-231 の確認内容 64・E2E-249 の 15・16・E2E-383 の 14〜16（手動。L1）**（4.187.0） |
| [BUG-129](../bugs/2026-12-26-bug-129-expand-diagram-link-color.md) 拡大画面の Mermaid の図のリンクの文字が、本文と違う青になる | `components.css`（本文のリンクの色の決まりが、拡大画面に届かない）。**仕様の不足** | 対象外（CSS） | 対象外 | 拡大画面を開かない | **E2E-234 の確認内容 20（手動）**（4.187.0） |
| [BUG-130](../bugs/2026-12-26-bug-130-wavedrom-arrowhead-webkitgtk.md) L1 で、WaveDrom の曲線の矢印の先が、線と違う向きになる | `waverender.js`（WaveDrom の線の終わりの長さが 0 で、WebKitGTK が向きを決められない）。**描画エンジンの差 ＋ 仕様の不足** | 対象外 | 対象外 | **症状は見えない**（Chromium は正しく描く）。**長さ 0 の終わりが残っていないことを見る**（UT-825 の `checkWaveCurves`） | **E2E-431 の確認内容 24（手動。L1）。** 原因は描画スモークが自動で見る（4.187.0） |
| [BUG-131](../bugs/2026-12-26-bug-131-nested-state-tint.md) 状態の囲みの中の囲みの地に、選んだ見た目と色が当たらない | `mermaidstyle.js`（入れ子の囲みの地の変数だけを渡していない）。**仕様の不足** | 対象外 | 対象外 | **捕まえる。** 入れ子を持つ状態の地を見る（UT-835 のケース 29） | **描画スモーク**と、E2E-452 の確認内容 18〜20（手動）（4.187.0） |
| [BUG-132](../bugs/2026-12-26-bug-132-comment-refused-list-code.md) 書けるはずのコメントが断られる。閉じていない注釈のある文書で、脚注の一覧が消える | `internal/document`（末尾に足すときの空行が、リストの中のコードに入る）と `internal/renderer`（脚注の一覧の前で注釈を閉じるのが、文書の最後の生 HTML だけ）。**仕様の不足** | **UT-126 のケース 23〜26・UT-129 のケース 24・25・UT-209 のケース 103〜105 が捕まえる** | 対象外 | 見ない | **単体テスト**（4.189.0） |
| [BUG-133](../bugs/2026-12-26-bug-133-line-mark-lost-after-comment.md) 閉じていない注釈のある文書で、コメントを消すと、後ろの行番号が 1 つ消える | `internal/document`（書く前の確かめが、行番号の目印を比べていない）。**仕様の不足** | **UT-128 のケース 22 が捕まえる** | 対象外 | 見ない | **単体テスト**（4.189.0） |
| [BUG-134](../bugs/2026-12-27-bug-134-watcher-double-close.md) 書き込みの続くフォルダから移ると、ごくまれに突然終わる | `internal/watcher`（使っている `fsnotify` の `Remove` が、Windows で同じハンドルを 2 回閉じる）。**部品の不具合 ＋ 仕様の不足** | **UT-405 のケース 6 が捕まえる**（落ちる手前のエラーを数える） | 文書を開かない | 見ない | **単体テスト**（4.193.0） |
| [BUG-135](../bugs/2026-12-27-bug-135-watch-lost-on-recreated-dir.md) 文書のフォルダが消えて作り直されると、`F5` を押しても自動更新が戻らない | `internal/watcher`（フォルダの名前が同じなら付け直さない）と `desktop`。**仕様の不足** | **UT-405 のケース 9〜11 が捕まえる**（`desktop` の側は見ない） | 文書を開かない | 見ない | **単体テストと E2E-226 の手順 6〜8**（4.194.0） |
| [BUG-136](../bugs/2026-12-27-bug-136-open-blocked-display-scale.md) 表示スケールが 125 % などのとき、見出しへ移った後に、文書を開く操作が効かない | `frontend/js/readpos.js`（端数の位置を渡す）と `navigate.js`（記録の失敗で止まる）。**仕様の不足** | 判定は UT-834 | ウィンドウの中を見ない | **捕まえる**（scale 部。本番の `recordScroll` を呼び、Go へ渡る値を見る。4.197.0） | **描画スモーク**と、E2E-234 の手順 13・確認内容 23（手動。W1）（4.197.0） |
| [BUG-137](../bugs/2026-12-27-bug-137-search-case-folding.md) `İ` や `Σ` を含む本文で、検索のハイライトがずれるか、検索が止まる | `frontend/js/searchmark.js`（小文字にすると文字の数か形が変わる文字を考えていない）。**前提の誤り** | 判定は UT-840 | ウィンドウの中を見ない | **捕まえる**（assets 部。本番の `highlight` を決めた 12 の検索で呼ぶ。4.198.0） | **描画スモーク**。検索バーから大文字小文字を区別しないことは、E2E-271 の手順 17（手動。W1）（4.198.0） |
| [BUG-138](../bugs/2026-12-27-bug-138-heading-anchor-rules.md) 見出しのアンカーが GitHub と違い、GitHub 用のリンクで移れないことがある | `internal/renderer/anchor.go`（実物と見比べずに書いた決まり）。**仕様の誤り** | **UT-202 のケース 12・18〜27 が捕まえる** | 文書を開かない | 見ない | **単体テスト**と、GitHub の実物との突き合わせ（`scripts/ghcompare`。BR-055）。リンクで移ることは、E2E-263 の手順 6（手動。W1）（4.199.0） |
| [BUG-139](../bugs/2026-12-27-bug-139-raw-html-heading-anchor.md) 生 HTML で書いた見出しに、アンカーが付かず、アウトラインにも出ない | `internal/renderer`（見出しを構文木からだけ集めていた）。**仕様の不足** | **UT-203 のケース 11〜23 が捕まえる** | 文書を開かない | 見ない | **単体テスト**と、GitHub の実物との突き合わせ（`scripts/ghcompare`。BR-055）。リンクで移ることは E2E-263 の手順 7、アウトラインに出ることは E2E-251 の手順 5（手動。W1）（4.200.0） |
| [BUG-140](../bugs/2026-12-27-bug-140-outline-emoji-math.md) 見出しに書いた絵文字と数式が、アウトラインに出ない | `internal/renderer`（見出しの文字に、絵文字と数式と行のつなぎ目を入れていなかった）。**仕様の不足** | **UT-203 のケース 10・24〜26 が捕まえる**（それまでは、絵文字の抜けた文字を期待値にしていた） | 文書を開かない | 見ない | **単体テスト**。アウトラインに出ることは E2E-251 の手順 5・確認内容 7（手動。W1）（4.201.0） |
| [BUG-141](../bugs/2026-12-27-bug-141-summary-heading.md) 折りたたみの題に書いた見出しが、三角の下の行に落ちる | `frontend/css/markdown.css`（GitHub の規則を移していなかった）。**仕様の不足** | 見ない（変換の結果は正しい） | ウィンドウの中を見ない | 見ない | **`scripts/ghcompare`**（`testdata/showcase.md` に見本を足した。rc を打つ前に人が動かす。BR-055）と **E2E-231 の手順 3・確認内容 65〜67**（手動。W1 / L1）（4.202.0） |
| [BUG-142](../bugs/2026-12-27-bug-142-dollar-not-math.md) 変数の名前や金額の `$` が、数式として描かれる | `internal/renderer/math.go`（閉じの `$` の直後を見ていなかった）。**仕様の誤り** | **見る**（UT-205 のケース 11〜19） | ウィンドウの中を見ない | 見本の数式の数だけを見る（UT-819） | **`scripts/ghcompare`**（`testdata/showcase.md` に見本を足した。rc を打つ前に人が動かす。BR-055）と **E2E-235 の手順 2・確認内容 2・7**（手動。W1 / L1）（4.203.0） |
| [BUG-143](../bugs/2026-12-27-bug-143-github-view-math-text.md) `GitHub view` で、GitHub が文字のまま出す数式を数式で描く | `internal/renderer/mathgithub.go`（新）と `githubmath.js`（新）。**仕様の不足** | **見る**（UT-205 のケース 20〜29） | ウィンドウの中を見ない | **見る**（`GitHub view` の部。UT-826 のケース 23〜26） | **`scripts/ghcompare`**（見本と、BR-055 の公開ファイル。rc を打つ前に人が動かす）と **E2E-235 の手順 2・4 と確認内容 8**（手動。W1 / L1）（4.204.0） |
| [BUG-144](../bugs/2026-12-27-bug-144-math-in-backticks.md) `` $`…`$ `` と書いた数式に、バッククォートが記号として付く。英数字が続くと数式にならない | `internal/renderer/math.go`。**仕様の不足** | **見る**（UT-205 のケース 30〜37、UT-220 のケース 31） | ウィンドウの中を見ない | 見ない | **`scripts/ghcompare`**（見本。rc を打つ前に人が動かす。BR-055）と **E2E-235 の手順 2・4 と確認内容 9**（手動。W1 / L1）（4.205.0） |
| [BUG-145](../bugs/2026-12-27-bug-145-math-in-paragraph.md) 段落の途中の `$$…$$` と、行をまたぐ `$…$` が、数式にならない | `internal/renderer/mathdouble.go`（新）と `lazy.js`・`githubmath.js`。**仕様の不足** | **見る**（UT-205 のケース 38〜49、UT-220 のケース 32） | ウィンドウの中を見ない | **見る**（`GitHub view` の部。UT-826 のケース 27〜30） | **`scripts/ghcompare`**（見本。rc を打つ前に人が動かす。BR-055）と **E2E-235 の手順 2・4 と確認内容 10**（手動。W1 / L1）（4.206.0） |
| [BUG-146](../bugs/2026-12-27-bug-146-html-emoji-shortcode.md) HTML の中に書いた絵文字のショートコードが、`:rocket:` のまま出る | `internal/renderer`（HTML のブロックの文字を見ていなかった）。**仕様の不足** | **見る**（UT-237） | ウィンドウの中を見ない | 見ない | **`scripts/ghcompare`**（見本。rc を打つ前に人が動かす。BR-055）と **E2E-231 の手順 3 と確認内容 68**（手動。W1 / L1）（4.207.0） |
| [BUG-147](../bugs/2026-12-27-bug-147-markdown-shortcode-rule.md) Markdown に書いた絵文字のショートコードが、文字のすぐ後ろでも絵文字になり、`:partly\_sunny:` のようにエスケープした名前は文字のまま出る（GitHub は逆） | `internal/renderer`（前の文字を見ない構文解析器を使っていた）。**仕様の不足** | **見る**（UT-238） | ウィンドウの中を見ない | 見える文字の照合（UT-817）だけ | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 3 と確認内容 69**（手動。W1 / L1）（4.208.0） |
| [BUG-148](../bugs/2026-12-27-bug-148-image-size-trailing-text.md) `<img width="100px;">` のように、大きさの後ろに余分な文字が付いた画像が、元の大きさで出る（GitHub は 100px） | `internal/renderer/sanitizepatterns.go`（値の形を縛りすぎていた）と `frontend/js/imageframe.js`。**仕様の不足** | **見る**（UT-209 のケース 84・106） | ウィンドウの中を見ない | **見ない**（読めたかだけを見る） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の確認内容 53・E2E-236 の確認内容 28**（手動。W1 / L1）（4.209.0） |
| [BUG-149](../bugs/2026-12-27-bug-149-table-cell-size.md) 生 HTML の表のセルの `width="14.28%"` や `"300px"` が効かず、列の幅が GitHub と違う | `internal/renderer/sanitizepatterns.go`（整数と `%` だけを通していた）。**仕様の不足** | **見る**（UT-209 のケース 54・107） | ウィンドウの中を見ない | **見ない** | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 4 と確認内容 70**（手動。W1 / L1）（4.210.0） |
| [BUG-150](../bugs/2026-12-27-bug-150-image-alias.md) 生 HTML の `<image src="…">`（`<img>` の別名）の画像が出ず、空の段落になる | `internal/renderer/colorstyle.go`（知らないタグとして落としていた）。**仕様の不足** | **見る**（UT-209 のケース 108・109、UT-210 のケース 32、UT-220 のケース 33） | ウィンドウの中を見ない | **見ない** | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 7 と確認内容 71**（手動。W1 / L1）（4.211.0） |
| [BUG-151](../bugs/2026-12-27-bug-151-align-elements.md) 段落と表のほかの要素（`strong`・リスト・`pre`・`summary` など）に書いた `align` と、値の `middle` が効かず、寄らない | `internal/renderer/` の `sanitize.go`・`sanitizepatterns.go`・`colorstyle.go`（要素と値を絞りすぎていた）。**仕様の不足** | **見る**（UT-209 のケース 38・39・110〜113） | ウィンドウの中を見ない | **見ない** | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 4 と確認内容 72**（手動。W1 / L1）（4.212.0） |
| [BUG-152](../bugs/2026-12-27-bug-152-github-view-math-backslash.md) `GitHub view` で、GitHub が `\` を落とす数式（`$\{x\}$` など）を、書いたとおりに描く | `internal/renderer/mathtex.go`（新）と `mathgithub.go`・`githubmath.js`・`refs.js`。**仕様の不足** | **見る**（UT-205 のケース 50〜57） | ウィンドウの中を見ない | **見る**（`GitHub view` の部。UT-826 のケース 31〜34） | BR-055 の公開ファイル（`scripts/ghcompare` は、数式の中を比べない）と **E2E-235 の手順 2・4 と確認内容 11**（手動。W1 / L1）（4.213.0） |
| [BUG-153](../bugs/2026-12-27-bug-153-html-math.md) HTML の中に書いた数式（`<td>$x$</td>`・`<p align="center">` の中）が、文字のまま出る | `internal/renderer/mathhtml.go`（新）と `rawheading.go`・`renderer.go`、`github.css`（L1 で、寄せた所の式がばらける）。**仕様の不足** | **見る**（UT-205 のケース 58〜66） | ウィンドウの中を見ない | 見ない（数式を描く所と `GitHub view` の切り替えは、前からの要素と同じ） | **`scripts/ghcompare`**（見本と、BR-055 の公開ファイル。rc を打つ前に人が動かす）と **E2E-235 の手順 5 と確認内容 12・13**（手動。W1 / L1）（4.214.0） |
| [BUG-154](../bugs/2026-12-27-bug-154-outline-image-alt.md) HTML の画像だけを書いた `#` の見出しが、アウトラインで空の行になる | `internal/renderer`（`headingText` が HTML のタグの代替テキストを拾っていなかった。文字と並ぶ画像の扱いも、書き方で違った）。**仕様の不足** | **見る**（UT-203 のケース 10・16・25・27〜30） | ウィンドウの中を見ない | 見ない | **単体テスト**。文字と並ぶ画像の名前が出ないことは E2E-251 の手順 5・確認内容 8（手動。W1）（4.215.0） |
| [BUG-155](../bugs/2026-12-27-bug-155-image-mark-in-attribute.md) 引用符を閉じ忘れたタグが画像を飲み込むと、内部の印（乱数）が属性の値に残り、描くたびに変わる | `internal/renderer`（印を、画像の `src` と文字の中からだけ取り除いていた）。**実装の漏れ** | **UT-210 のケース 33・34 が捕まえる** | 対象外 | 見ない | **単体テスト**（4.216.0） |
| [BUG-156](../bugs/2026-12-27-bug-156-list-details-triangle-webkitgtk.md) L1 で、リストの項目の頭に書いた折りたたみの三角に、黒丸や番号が重なる（読めず、三角を押しても開かない） | `frontend/css/markdown.css`・`frontend/js/decorate.js`（三角と記号の並びを、エンジンの既定に委ねていた。NFR-061） | 見ない | ウィンドウの中を見ない | 見ない（Chromium では起きない） | **E2E-231 の手順 3・確認内容 73**（**L1 で必ず見る**。4.217.0） |
| [BUG-157](../bugs/2026-12-27-bug-157-doctype-text.md) 文の途中に `<!DOCTYPE>` と書くと、その文字だけが消える（見出しのアンカーも GitHub と違う） | `internal/renderer`（goldmark の宣言の読み方が、GitHub よりゆるい）。**仕様の不足** | **UT-209 のケース 114〜116・UT-203 の 31・UT-205 の 67・UT-220 の 34・UT-227 の 24 が捕まえる** | 対象外 | 見ない | **E2E-231 の手順 4・確認内容 74**（4.218.0） |
| [BUG-158](../bugs/2026-12-27-bug-158-front-matter-math.md) `GitHub view` で、Front Matter の値の中の数式が文字のまま出る | `internal/renderer/frontmattermath.go`（新）と `frontend/js/` の `githubmath.js`・`viewer.js`・`commentindex.js`・`commentpos.js`。**仕様の不足** | **UT-227 のケース 25〜30 が、どこを数式にするかを捕まえる** | 対象外 | **UT-826 のケース 35〜38 と、UT-836 の v・ケース 13・14** | **E2E-413 の手順 3・11・確認内容 19〜21**（4.219.0） |
| [BUG-159](../bugs/2026-12-27-bug-159-github-view-nested-display-math.md) `GitHub view` で、リストや折りたたみの中のブロック数式が、GitHub と違って独立した行に大きく出る | `internal/renderer/mathplace.go`（新）・`mathgithub.go`・`mathhtml.go`・`math.go`・`sanitize.go` と、`frontend/` の `lazy.js`・`githubmath.js`・`linerows.js`・`github.css`。**仕様の不足** | **UT-205 のケース 68〜74 が、どれに印を付けるかを捕まえる** | 対象外 | **UT-826 のケース 39〜42** | **E2E-235 の手順 2・4・確認内容 14**（4.220.0） |
| [BUG-160](../bugs/2026-12-28-bug-160-alert-marker-line-end.md) `> [!NOTE]\` や `> [!NOTE]<br>` のように、種別の行の終わりに強制改行・`<br>`・注釈を付けた Alert が、普通の引用で出る | `internal/renderer/alertmarker.go`（新）・`alerts.go`・`lines.go`。**仕様の不足** | **UT-204 のケース 12〜30 が、どれを Alert にするかを捕まえる** | 対象外 | 見ない | **E2E-233 の手順 6・確認内容 10・11**（4.221.0） |
| [BUG-161](../bugs/2026-12-28-bug-161-table-cell-tail-margin.md) 表のセルの中に空行をはさんで書いた段落やリストの下に、16px の余分な余白が出る | `frontend/js/decorate.js` の `markTails` と `frontend/css/markdown.css`（行番号の目印がセルの最後の子になり、余白を消す規則が目印に当たっていた）。**仕様の不足** | 見えない（画面の側で決まる） | ウィンドウの中を見ない | **見ない** | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 4・6 と確認内容 75**（手動。W1 / L1）（4.226.0） |
| [BUG-162](../bugs/2026-12-28-bug-162-list-item-gap.md) 空行をはさんで書いた `<li>` の間の 4px の余白が無くなる | `frontend/css/markdown.css`（行番号の目印が項目の間に入り、`li + li` の規則が外れていた）。**仕様の不足** | 見えない（画面の側で決まる） | ウィンドウの中を見ない | **見ない** | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 4・6 と確認内容 76**（手動。W1 / L1）（4.229.0） |
| [BUG-163](../bugs/2026-12-28-bug-163-math-character-reference.md) 数式の中の文字参照（`$a &lt; b$`）を文字に戻さず、数式にならない | `internal/renderer` の `math.go`・`decode.go`。**仕様の不足** | **UT-205 のケース 75〜78 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い。KaTeX へ渡す中身は、単体テストで決まる） | **E2E-235 の手順 2・4・確認内容 15**（4.233.0） |
| [BUG-164](../bugs/2026-12-28-bug-164-github-view-math-in-raw-tags.md) `GitHub view` で、文の中に HTML のタグで書いた `<b>`・`<em>`・`<a>` の中の数式を、GitHub と違って数式で描く | `internal/renderer` の `mathgithub.go`・`mathplace.go`。**仕様の不足** | **UT-205 のケース 79〜83 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い。目印を文字で出すことは UT-826 が見ている） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-235 の手順 2・4・確認内容 16**（4.234.0） |
| [BUG-165](../bugs/2026-12-28-bug-165-math-in-raw-code.md) 文の中に HTML のタグで書いた `<code>` の中の `$a$` を、数式にする | `internal/renderer` の `mathrawcode.go`・`math.go`・`mathdouble.go`・`linkend.go`・`barelinkhtml.go`。**仕様の不足** | **UT-205 のケース 84〜88 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-235 の手順 2・4・確認内容 17**（4.235.0） |
| [BUG-166](../bugs/2026-12-29-bug-166-math-in-code-across-blank-line.md) HTML のブロックで開いた `<pre><code>` の中の、空行の後ろの `$a$` を、数式にする | `internal/renderer` の `mathopencode.go`・`math.go`・`renderer.go`。**仕様の不足** | **UT-205 のケース 89〜92 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-235 の手順 5・確認内容 18**（4.236.0） |
| [BUG-167](../bugs/2026-12-29-bug-167-code-inside-pre.md) `<pre><code>` の中の空行の後ろのコードだけに、灰色の地が付き、文字が小さくなる | `frontend/css/markdown.css`（地と余白を外す規則が `pre` のすぐ中の `code` にだけ当たっていた）。**仕様の不足** | 見えない（画面の側） | ウィンドウの中を見ない | 見ない（体裁を見る部が無い） | **`scripts/ghcompare`**（4.237.0 から単語の大きさも比べる。BR-055）と **E2E-235 の手順 5・確認内容 19**（4.237.0） |
| [BUG-168](../bugs/2026-12-29-bug-168-shortcode-in-code-across-blank-line.md) HTML のブロックで開いた `<pre><code>` の中の、空行の後ろの `:tada:` を、絵文字にする | `internal/renderer` の `shortcode.go`（前のブロックで開いたタグを数えていなかった）。**仕様の不足** | **UT-238 のケース 12・13 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 3・確認内容 78**（4.238.0） |
| [BUG-169](../bugs/2026-12-29-bug-169-unclosed-code.md) `<code>` か `<pre>` を閉じ忘れた文書で、後ろの `$…$` と `:tada:` を、数式と絵文字にする | `internal/renderer` の `mathopencode.go`（閉じのタグがあるものだけを範囲にしていた）。**前提の誤り** | **UT-205 のケース 90・93・94 と、UT-238 のケース 6・13 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い） | **対象外**（見本を置くと、文書の終わりまで文字になる。公開ファイルの描画と、画面の検査で確かめた）（4.239.0） |
| [BUG-170](../bugs/2026-12-29-bug-170-html-text-after-unclosed-pre.md) 表のセルの中などで `<pre>` を閉じ忘れると、後ろの HTML の中の `:memo:` と `$…$` が、文字のまま残る | `internal/renderer` の `emojihtml.go`・`mathhtml.go`（タグの数だけで決めていた）。**仕様の不足** | **UT-237 のケース 11〜13 が捕まえる** | ウィンドウの中を見ない | 見ない（`smoke.md` に見本が無い） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 4・確認内容 79**（4.240.0） |
| [BUG-171](../bugs/2026-12-29-bug-171-leading-rule-not-front-matter.md) `---` で始まる文書の題や段落が、Front Matter とみなされて消える | `internal/renderer` の `frontmatter.go`（区切りだけで決めていた）。**前提の誤り** | **UT-211 のケース 14・16〜19 が捕まえる** | ウィンドウの中を見ない | 見ない（文書の頭でだけ起きるので、`smoke.md` に見本を置けない） | **E2E-414 の手順 6・7 と確認内容 6・7**（4.242.0。`testdata/showcase.md` には見本を置けない） |
| [BUG-172](../bugs/2026-12-29-bug-172-github-view-math-with-tags.md) `GitHub view` で、`<br>` などと一緒に書いたブロック数式が、文字のまま出るか、文の中に小さく出る | `internal/renderer` の `mathdouble.go`・`mathgithub.go`（タグが 1 つでもあれば、独立した行にしなかった）。**仕様の不足** | **UT-205 のケース 40・95・98・99 が捕まえる** | ウィンドウの中を見ない | 見ない（数式の印の決まりは単体テストで、描き方は UT-826 のケース 27〜30 で見る） | **E2E-235 の手順 2・4 と確認内容 20**（4.243.0）。`scripts/ghcompare` の見本でも見る |
| [BUG-173](../bugs/2026-12-29-bug-173-math-followed-by-tag-on-same-line.md) 閉じの `$$` と同じ行に、注釈か `<br>` などのタグがあるブロック数式が、文字のまま出るか、文の中に小さく出る | `internal/renderer` の `mathdouble.go`（後ろに空白のほかのものがあれば、自分の行だけとしなかった）。**仕様の不足** | **UT-205 のケース 97・100・102〜104 が捕まえる** | ウィンドウの中を見ない | 見ない（数式の印の決まりは単体テストで、描き方は UT-826 のケース 27〜30 で見る） | **E2E-235 の手順 2・4 と確認内容 21**（4.244.0）。`scripts/ghcompare` の見本でも見る |
| [BUG-174](../bugs/2026-12-29-bug-174-list-marker-before-display-math.md) Linux で、式から始まるリストの項目の印（黒丸と番号）が出ず、式が 1 行分下がることがある | `frontend/css/` の `components.css`・`github.css` と、`frontend/js/` の `hscroll.js`・`githubmath.js`・`githubview.js`。**仕様の不足**（エンジンごとの、印の置き方の違いを考えていなかった） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 43・44**（原因の CSS の値だけを見る。印が見えるかは、WebKitGTK でしか分からない） | **E2E-235 の手順 2・4 と確認内容 22**（4.245.0。L1 で見る） |
| [BUG-175](../bugs/2026-12-29-bug-175-alert-inside-html-element.md) `<details>` や `<div>` の中の `> [!NOTE]` が、GitHub と違って Alert になる | `internal/renderer` の `alerts.go`・`alertplace.go`・`mathplace.go`。**仕様の不足**（HTML の要素の中を、一番外側と区別していなかった） | **UT-204 のケース 31〜41** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-233 の手順 7 と確認内容 12〜14**（4.247.0） |
| [BUG-176](../bugs/2026-12-29-bug-176-alert-without-body.md) 本文の無い `> [!NOTE]` が、GitHub と違って、見出しだけの Alert になる | `internal/renderer` の `alerts.go`・`alertbody.go`・`alertmarker.go`。**前提の誤り**（単体テストで決めた描き方を、GitHub で確かめていなかった） | **UT-204 のケース 5・42〜45** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-233 の手順 8 と確認内容 15・16**（4.248.0） |
| [BUG-177](../bugs/2026-12-29-bug-177-tag-line-after-list-or-quote.md) リストの項目か引用のすぐ次の行にタグだけを書いた行が、GitHub と違って、項目や引用の続きになる | `internal/renderer` の `lazytag.go`・`linkend.go`。**前提の誤り**（合わせるには行の読み方そのものを変えることになると見て、受け入れる違いにしていた） | **UT-209 のケース 118〜122、UT-218 のケース 20** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 8 と確認内容 80〜82**（4.249.0） |
| [BUG-178](../bugs/2026-12-29-bug-178-colon-in-link-target.md) `GitHub view` で、GitHub が文字だけで出すリンク（`[図](#fig:one)` など）が、リンクのまま出る | `internal/renderer` の `nolink.go`（新）・`editref.go`・`colorstyle.go` と、`frontend/js/` の `githublinks.js`・`refs.js`。**仕様の不足**（行き先の `:` を GitHub がスキームの区切りと読むことを、考えていなかった） | 印は **UT-217 のケース 35〜39・UT-209 のケース 123・UT-227 のケース 31** | ウィンドウの中を見ない | **UT-826 のケース 45〜48**（切り替え） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 12 と確認内容 83〜85**（4.250.0） |
| [BUG-179](../bugs/2026-12-29-bug-179-author-footnote-class.md) 書き手が HTML に `class="footnotes"` と書いた一覧が、MarkView の脚注の体裁（小さい灰色の文字）で出る | `internal/renderer` の `footnoteclass.go`（新）・`renderer.go`・`sanitize.go`。**仕様の不足**（自分のクラスの名前を書き手も書けることを、害が無いとだけ見て、見た目が GitHub と違うことを考えていなかった） | **UT-209 のケース 124〜128** | ウィンドウの中を見ない | **UT-817**（書き手の参照のある段落の文字の数え方） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の確認内容 86**（4.251.0） |
| [BUG-180](../bugs/2026-12-29-bug-180-front-matter-nested-table-margin.md) Front Matter の表で、入れ子の表の中の表の下に、GitHub にある 16px の余白が無い | `frontend/css/components.css`。**仕様の不足**（セルの中の最後の要素の余白を 0 にする決まりが、入れ子の深さによらず当たると見ていた） | 対象外（CSS だけで決まる） | ウィンドウの中を見ない | 対象外（余白の値は見ない） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-413 の手順 3・11 と確認内容 22**（4.252.0） |
| [BUG-181](../bugs/2026-12-29-bug-181-br-inside-code.md) `<code>` の中に書いた `<br>` で、GitHub に無い改行や空行が出る | `frontend/css/markdown.css`。**手本の規則の拾い漏らし** | 対象外（CSS だけで決まる） | ウィンドウの中を見ない | 対象外（余白と高さの値は見ない） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 8 と確認内容 87**（4.253.0） |
| [BUG-182](../bugs/2026-12-29-bug-182-ghcompare-gradient-ground.md) （開発用の道具）`ghcompare` が、グラデーションで塗った地を透明と読む | `scripts/ghcompare`（`collect.js` が `background-color` しか集めない）。**道具の取りこぼし** | **UT-831**（`diff` のケース 10） | 対象外 | 対象外（配布物に関わらない） | 色を変えた画面では、違いとして出ることを見た |
| [BUG-183](../bugs/2026-12-29-bug-183-yaml-end-marker.md) YAML の終わりの印（`...`）の後ろに文章があると、Front Matter を読めないとする | `internal/renderer` の `frontmatteryaml.go`（YAML の部品が、印の先の誤りを返す）。**前提の誤り** | **UT-228**（ケース 19） | ウィンドウの中を見ない | 対象外（検証用データに無い） | **E2E-414** の手順 8 と確認内容 8 |
| [BUG-184](../bugs/2026-12-29-bug-184-long-yaml-line-highlight.md) YAML の 1 行が長いと、色付けに長さの 2 乗の時間がかかり、文書が開かない | `internal/renderer` の `highlight.go`・`highlightcost.go`・`frontmatter.go`。**仕様の不足** | **UT-208**（ケース 5〜9）、UT-227（ケース 32） | ウィンドウの中を見ない | 対象外（検証用データに無い） | **E2E-232** の手順 6 と確認内容 8・9 |
| [BUG-185](../bugs/2026-12-29-bug-185-long-line-highlight-other-languages.md) Makefile・Java・TypeScript・PowerShell と、Markdown の中の YAML でも、1 行が長いと色付けに長さの 2 乗の時間がかかる | `internal/renderer` の `highlightcost.go`。**仕様の不足** | **UT-208**（ケース 10〜12） | ウィンドウの中を見ない | 対象外（検証用データに無い） | **E2E-232** の手順 6 と確認内容 8 |
| [BUG-186](../bugs/2026-12-29-bug-186-endless-highlight.md) コードブロックの言語が `jungle`・`squid`・`sml` だと、中身によって色付けが終わらず、文書が開かない。`yang` は、注釈の中に `/*` があると文書の全体が「描画できなかった」画面になる | `internal/renderer` の `highlightlexers.go`・`highlight.go`。**仕様の不足**（chroma の規則の誤り） | **UT-208**（ケース 13〜16） | ウィンドウの中を見ない | 対象外（検証用データに無い） | **E2E-232** の手順 7 と確認内容 10・11 |
| [BUG-187](../bugs/2026-12-29-bug-187-yaml-quote-escape.md) `GitHub view` で、二重引用符の中に `\'` のある YAML の Front Matter を表にする（GitHub はエラーと原文） | `internal/renderer` の `frontmatterescape.go`（新）・`frontmatter.go`・`sanitize.go` と、`frontmatter.js`・`refs.js`・`copy.js`・`github.css`。**仕様の不足**（YAML の読み手の違い） | 位置は **UT-227**（ケース 33〜36）、属性は UT-209 のケース 129・130。見せ方は対象外 | ウィンドウの中を見ない | 対象外（検証用データに無い） | **E2E-413** の手順 13 と確認内容 23・24 |
| [BUG-188](../bugs/2026-12-29-bug-188-display-math-in-alert.md) Alert の種別の行の後ろにブロック数式だけを書くと、独立した行に描かれない（`GitHub view` で文の中か文字。`<br>` の後ろに書いたものは両方の表示で文の中） | `internal/renderer` の `alerts.go`（数式の変換より後に、種別の行を外していた）・`mathdouble.go`・`lines.go`。**仕様の不足** | **UT-205 のケース 105〜109 が捕まえる** | ウィンドウの中を見ない | 見ない（数式の印の決まりは単体テストで、描き方は UT-826 のケース 27〜30 で見る） | **E2E-235 の手順 2・4 と確認内容 23**（4.260.0）。`scripts/ghcompare` の見本でも見る |
| [BUG-189](../bugs/2026-12-29-bug-189-alert-box-end.md) Alert の中で `<div>` を閉じ忘れると、後ろの本文がすべて Alert の箱の中に入る。余分な `</div>` があると、箱がそこで終わる | `internal/renderer` の `alerts.go`（箱を初めから `<div>` で書いていた）。直しは `alertbox.go`・`alertplace.go`・`mathplace.go`・`renderer.go`。**仕様の不足** | **UT-204 のケース 46〜53 が捕まえる** | ウィンドウの中を見ない | 見ない（箱の終わりは、Go の側だけで決まる） | **E2E-233 の手順 9 と確認内容 17・18**（4.261.0）。`scripts/ghcompare -url` でも見る |
| [BUG-190](../bugs/2026-12-29-bug-190-github-view-math-with-image.md) `GitHub view` で、自分の行の `$$…$$` と Markdown の画像だけの段落の式が、文の中に小さく出るか、文字のまま出る | `internal/renderer` の `mathdouble.go`（BUG-172 の直しで、`<img>` だけを文字の無いものに数えた）。**仕様の不足** | **UT-205 のケース 110・111 が捕まえる** | ウィンドウの中を見ない | 見ない（数式の印の決まりは単体テストで、描き方は UT-826 のケース 27〜30 で見る） | 対象外（印は単体テストで決まり、描き方は E2E-235 の確認内容 20 と同じ。見本に画像を足すと、GitHub が画像を消す違いが毎回出る。4.262.0） |
| [BUG-191](../bugs/2026-12-29-bug-191-unclosed-comment-slow.md) 閉じていない `<!--` などを含む行が何千行も続くと、変換が行の数の 2 乗で遅くなる。`<!-` のような文字の次の行で、注釈の付いた `$$…$$` が文の中に出る | `internal/renderer`（goldmark が、始まりのたびに段落の終わりまで閉じを探す。2 つ目は BUG-173 の直しの `mathdouble.go`）。**仕様の不足 ＋ 実装の誤り** | **UT-209 のケース 131〜133・UT-205 のケース 112 が捕まえる** | ウィンドウの中を見ない | 見ない（速さと印は単体テストで見る） | 対象外（実物の文書では起きていない。4.263.0） |
| [BUG-192](../bugs/2026-12-29-bug-192-list-marker-before-code-block.md) Linux で、コードブロックから始まるリストの項目の印（黒丸と番号）が出ず、コードが 6px 高くなる | `frontend/css/` の `components.css`・`github.css` と、`frontend/js/` の `decorate.js`・`viewer.js`・`linerows.js`。**仕様の不足**（BUG-174 と同じ。エンジンごとの、印の置き方の違いを考えていなかった） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 49〜53**（原因の CSS の値だけを見る。印が見えるかは、WebKitGTK でしか分からない） | **E2E-232 の手順 8 と確認内容 12・13**（4.264.0。L1 で見る） |
| [BUG-193](../bugs/2026-12-29-bug-193-empty-code-block-height.md) 中身が空のコードブロックが低く、コピーボタンが 4px はみ出す（`GitHub view` では逆に 8px 高い） | `frontend/css/` の `components.css` と `github.css`。**仕様の不足**（空のときの高さを決めていなかった） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 54〜58** | 描画スモーク。見た目は **E2E-232 の手順 9 と確認内容 14**（4.265.0） |
| [BUG-194](../bugs/2026-12-29-bug-194-github-view-heading-math-height.md) `GitHub view` で、数式のある見出しが GitHub より 1〜3px 高い | `frontend/css/github.css`（数式の包みの行の高さ）。**仕様の不足**（字の大きい見出しで確かめていなかった） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 59〜62** | 描画スモーク。GitHub との突き合わせは `scripts/ghcompare`（BR-055）。手動では見ない（1〜3px の違いは目では分からない。4.266.0） |
| [BUG-195](../bugs/2026-12-29-bug-195-tag-line-after-table.md) 表のすぐ次の行にタグだけを書くと、GitHub と違って、表の行が 1 つ増える | `internal/renderer` の `lazytag.go`。**仕様の不足**（リストと引用だけに決めていた） | **UT-209 のケース 134〜137、UT-218 のケース 21** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 8 と確認内容 88**（4.268.0） |
| [BUG-196](../bugs/2026-12-29-bug-196-raw-close-tag-line.md) 段落の外の `</style>` だけの行が、GitHub と違って段落になる | `internal/renderer` の `lazytag.go`。**仕様の不足**（ブロックの始まりを goldmark に委ねていた） | **UT-209 のケース 138〜140、UT-218 のケース 22** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 8 と確認内容 89**（4.269.0） |
| [BUG-197](../bugs/2026-12-30-bug-197-section-tag.md) `<section>` のタグを落とすので、節へのリンクが移れず、文書の終わりの余白が GitHub と違う | `internal/renderer` の `sanitize.go` と `frontend/js/visible.js`。**仕様の不足**（許可リストを GitHub の実物と 1 つずつ比べていなかった） | **UT-209 のケース 141〜143、UT-817（検証用文書）** | ウィンドウの中を見ない | **描画スモークの「見える文字の照合」が、リストの項目の中の数え方を見る** | **E2E-231 の手順 9 と確認内容 90・91**（4.270.0） |
| [BUG-198](../bugs/2026-12-30-bug-198-kbd-size.md) 見出しや太字の中の `<kbd>` が、GitHub より大きく太い | `frontend/css/markdown.css`。**仕様の不備**（「11px 相当」とだけ書き、何を基準にするかと太さを決めていなかった） | **できない**（CSS を見ない。UT-002） | ウィンドウの中を見ない | 見ない（見た目の値は `scripts/ghcompare` が push の後に見る。BR-055） | **E2E-231 の手順 10 と確認内容 92**（4.271.0） |
| [BUG-199](../bugs/2026-12-30-bug-199-front-matter-error-blank-lines.md) `GitHub view` で、Front Matter のエラーと一緒に出す原文に、閉じの `---` の後ろの空行が入らない（箱が 1〜2 行低い） | `internal/renderer` の `frontmattergh.go`・`frontmatter.go`・`sanitize.go` と、`frontend/js/frontmatter.js`。**仕様の不足**（GitHub が空行を含めることに気づいていなかった） | **一部を見る**（UT-227 のケース 37〜39、UT-209 のケース 144・145。空行の数まで。見せ方は見ない） | ウィンドウの中を見ない | 見ない | **E2E-413 の手順 11 と確認内容 25**（4.273.0） |
| [BUG-200](../bugs/2026-12-30-bug-200-details-without-summary.md) 題の無い折りたたみの見出しが、W1 では「詳細」、L1 では `Details` になり、検索でも見つからない | `internal/renderer` の `detailstitle.go`・`rootimage.go` と、`frontend/js/visible.js`。**前提の誤り**（WebView の既定の題に委ねていた。NFR-061） | **できる**（UT-209 のケース 146〜149） | ウィンドウの中を見ない | **一部を見る**（足した題を見える文字に数えないこと。UT-817） | **E2E-231 の手順 11 と確認内容 93・94**（4.274.0） |
| [BUG-201](../bugs/2026-12-30-bug-201-duplicate-line-number.md) 見出しや表から始まるリストの項目で、同じ行番号が 2 つ重なって読めない | `frontend/js/linerows.js`。**仕様の不足**（同じ行のブロックが違う高さに来る形を考えていなかった） | 対象外（UT-002） | ウィンドウの中を見ない | 行番号を出さない | **E2E-412 の手順 1・13 と確認内容 18・19、E2E-232 の確認内容 13**（4.275.0） |
| [BUG-202](../bugs/2026-12-30-bug-202-table-column-count.md) 見出しの列が区切りの行より少ない表を、GitHub と違って表として出す | `internal/renderer` の `tablecolumns.go`・`lazytag.go`・`frontmattergh.go`・`mathgithub.go`。**前提の誤り**（goldmark の列の数の比べ方を確かめていなかった） | **UT-201 のケース 7〜12、UT-218 のケース 23** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 2 と確認内容 95**（4.276.0） |
| [BUG-203](../bugs/2026-12-30-bug-203-block-after-table.md) 表のすぐ次の行の、番号の項目と字下げの行を、GitHub と違って表の行にする | `internal/renderer` の `tableend.go`・`linkend.go`。**仕様の不足**（タグだけの行にだけ決めていた） | **UT-201 のケース 13〜19、UT-218 のケース 24** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 2 と確認内容 96**（4.277.0） |
| [BUG-204](../bugs/2026-12-30-bug-204-self-closed-raw-tag.md) `<pre/>` だけの行から後ろが、GitHub と違って、閉じのタグまで文字のまま出る | `internal/renderer` の `lazytag.go`。**仕様の不足**（ブロックの始まりと終わりを goldmark に委ねていた） | **UT-209 のケース 150〜153、UT-218 のケース 25** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 8 と確認内容 97**（4.278.0） |
| [BUG-205](../bugs/2026-12-30-bug-205-tt-tag.md) `<tt>` の文字が、GitHub と違って、普通の文字で出る | `internal/renderer`（`sanitize.go`・`shortcode.go` ほか）と `frontend/css/markdown.css`。**仕様の不足**（許す要素の一覧に無かった） | **UT-209 のケース 154・155、UT-237 のケース 15・16、UT-238 のケース 14** ほか | ウィンドウの中を見ない | 見えない（CSS） | **E2E-231 の手順 10 と確認内容 98**（4.279.0） |
| [BUG-206](../bugs/2026-12-30-bug-206-mermaid-label-kbd.md) Mermaid の図のラベルに書いた `<kbd>` で、ラベルの文字が切れる | `frontend/css/markdown.css`。**仕様の不備**（図のラベルの中でも、余白のある枠を付けると決めていた） | 判定は UT-834 のケース 30〜32 | ウィンドウの中を見ない | **捕まえる**（scale 部。4.281.0 で `<kbd>` の図と、倍率 200 % の測り直しを足した。直す前に赤になることを見た） | **E2E-234 の手順 16 と確認内容 24・25**（4.281.0） |
| [BUG-207](../bugs/2026-12-30-bug-207-front-matter-yaml-error-look.md) `GitHub view` で、YAML として読めない Front Matter のエラーと原文の見た目が GitHub と違う | `internal/renderer`（原因の語を渡していなかった）と `frontend/js/frontmatter.js`・`refs.js`・`github.css`。**仕様の不足**（読めない YAML を `GitHub view` でどう出すかを決めていなかった） | UT-227 のケース 40〜43、UT-209 のケース 156・157 | ウィンドウの中を見ない | 見ない（資産に関わらない） | **E2E-413 の手順 14 と確認内容 26**（4.282.0） |
| [BUG-208](../bugs/2026-12-30-bug-208-nested-strong.md) 太字のすぐ内側の太字を、GitHub と違って入れ子のまま出す（見た目は同じ） | `internal/renderer`（goldmark の既定のまま出していた）。**仕様の不足** | UT-201 のケース 20〜22、UT-214 | 対象外（見た目が変わらない） | 太さを見ない | 見ない。**`scripts/ghcompare`（BR-055）**が `testdata/showcase.md` の見本で見る（4.283.0） |
| [BUG-209](../bugs/2026-12-30-bug-209-list-item-html-table-gap.md) Linux で、HTML の表から始まるリストの項目の、表の上に 1 行分の空きができる | `frontend/js/` の `decorate.js`・`viewer.js` と `frontend/css/markdown.css`。**仕様の不足**（空の目印にも項目の印の行ができることを考えていなかった） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 63〜66**（目印が場所を取るかだけを見る。空きは、WebKitGTK でしか分からない） | **E2E-412 の手順 1 と確認内容 18・20**（4.284.0。L1 で見る） |
| [BUG-210](../bugs/2026-12-30-bug-210-pre-lang-line-number.md) 生 HTML の `<pre lang>` と、包みの中の `<pre>` の行番号とコメントの●が、コードの 1 行目より上に出る | `frontend/js/linerows.js`。**仕様の不足**（行の目印を持たないコードの器を考えていなかった） | 対象外（UT-002） | ウィンドウの中を見ない | 行番号を出さない | **E2E-412 の手順 2・13 と確認内容 21・22**（4.285.0） |
| [BUG-211](../bugs/2026-12-30-bug-211-list-item-math-diagram-line-number.md) 数式や図から始まるリストの項目で、違う行の番号が 2 つ重なって読めない | `frontend/js/linerows.js`。**仕様の不足**（項目の行と中身の 1 行目が、ほぼ同じ高さに来る形を考えていなかった） | 対象外（UT-002） | ウィンドウの中を見ない | 行番号を出さない | **E2E-412 の手順 2 と確認内容 23**（4.286.0） |
| [BUG-212](../bugs/2026-12-30-bug-212-lazy-table-delimiter.md) リストの項目のすぐ次の行に、空行も字下げも無しで書いた表を、GitHub と違って項目の中の表にする（引用も同じ） | `internal/renderer` の `lazytable.go`。**前提の誤り**（goldmark が、続きの行の区切りを表に数えることを確かめていなかった） | **UT-201 のケース 23〜26、UT-218 のケース 26** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 2 と確認内容 99**（4.287.0） |
| [BUG-213](../bugs/2026-12-30-bug-213-row-outside-container.md) 引用や項目の中の表のすぐ次の、`>` や字下げの足りない行を、GitHub と違って中の表の行にする | `internal/renderer` の `tableend.go`・`linkend.go`。**仕様の不足**（表のすぐ次の行の決まりが、入れ物に届いていない普通の行を定めていなかった） | **UT-201 のケース 27〜30、UT-218 のケース 27** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 2 と確認内容 100**（4.288.0） |
| [BUG-214](../bugs/2026-12-30-bug-214-list-spacing-bare-table.md) 見出しの行だけの表のある項目の後ろに項目を続けたリストの行間が、cmark-gfm と違って詰まる | `internal/renderer` の `tableloose.go`。**仕様の不足**（行間を「GitHub に準拠する」とだけ書き、この形を定めていなかった） | **UT-201 のケース 31〜34、UT-218 のケース 28** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 2 と確認内容 101**（4.289.0） |
| [BUG-215](../bugs/2026-12-30-bug-215-not-a-close-tag-line.md) `</br/>` や `</ br>` だけの行を生 HTML として扱い、次の行の Markdown が効かない | `internal/renderer` の `lazytag.go`。**仕様の不足**（ブロックの始まりを goldmark に委ねていた） | **UT-209 のケース 158〜160、UT-218 のケース 29** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-231 の手順 8 と確認内容 102**（4.290.0） |
| [BUG-216](../bugs/2026-12-30-bug-216-math-across-tags.md) タグの切れ目をはさむ `$…$` が、既定の表示でタグの文字ごと数式になる | `internal/renderer` の `mathtagcut.go`・`math.go`・`mathdouble.go`。**仕様の不足**（MD-060 が、間にタグのあるものを定めていなかった） | **UT-205 のケース 113〜117** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-235 の手順 2 と確認内容 24**（4.291.0） |
| [BUG-217](../bugs/2026-12-30-bug-217-shortcode-in-escaped-tag.md) 文字で出すタグ（`<title>` など 9 種）のすぐ後ろのショートコードが、GitHub と違って絵文字になる | `internal/renderer` の `shortcode.go`。**仕様の不足**（MD-051 が、文字で出すタグの前後を定めていなかった） | **UT-238 のケース 15〜18** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **`scripts/ghcompare`**（見本。BR-055）と **E2E-231 の手順 3 と確認内容 103**（4.292.0） |
| [BUG-218](../bugs/2026-12-30-bug-218-mermaid-label-shifted.md) Mermaid の図の箱で、折り返せない長い語と `<code>` の文字が右へずれて切れる | `frontend/css/components.css`・`markdown.css`。**仕様の不足**（IMP-231 が、図を中央に置く指定と `code` の体裁を挙げていなかった） | 判定は UT-834 のケース 33〜36 | ウィンドウの中を見ない | **捕まえる**（scale 部。4.293.0 で `<code>` の図と、文字の位置の検査を足した。直す前に赤になることを見た。**それまでは大きさだけを比べ、見逃していた**） | **E2E-234 の手順 17 と確認内容 26・27**（4.293.0） |
| [BUG-219](../bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md) Linux で、表・水平線・中身の無い要素から始まるリストの項目の黒丸が、続きの行に付くか、出ない | `frontend/js/` の `decorate.js`・`viewer.js` と `frontend/css/` の `markdown.css`・`github.css`。**仕様の不足**（項目の印をどの行に置くかが、エンジンで違うことを考えていなかった） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 67〜72**（行を足す所と、Chromium で足さないことだけを見る。印の位置は、WebKitGTK でしか分からない） | **E2E-412 の手順 1 と確認内容 24**（4.294.0。L1 で見る） |
| [BUG-220](../bugs/2026-12-30-bug-220-wrapped-table-line-number.md) 包んだ表と、中身の無い `<a>` などの後ろの表の行番号とコメントの●が、表の 1 行目より上に出て、2 つの番号が重なることがある | `frontend/js/` の `linehead.js`（`linerows.js` から分けた）。**仕様の不足**（HTML の表が行の目印を持たないことと、中身の無い要素が前にある形を考えていなかった） | 対象外（UT-002） | ウィンドウの中を見ない | 行番号を出さない | **E2E-412 の手順 2・13 と確認内容 25・26**（4.295.0） |
| [BUG-221](../bugs/2026-12-30-bug-221-heading-line-number-after-anchor.md) 中身の無い `<a>` だけの行の後ろの見出しなどで 2 つの行番号が重なり、包んだ見出しでは番号が文字とずれる | `frontend/js/linehead.js`。**仕様の不足**（HTML で書いた見出しが行の目印を持たないことと、中身の無い要素が前にある形を考えていなかった） | 対象外（UT-002） | ウィンドウの中を見ない | 行番号を出さない | **E2E-412 の手順 2・13 と確認内容 27・28**（4.296.0） |
| [BUG-222](../bugs/2026-12-30-bug-222-heading-filtered-tag-text.md) 見出しに書いた `<title>` などのタグの文字が、アンカーとアウトラインに入らない | `internal/renderer` の `anchor.go`・`rawfilter.go`。**仕様の不足**（MD-021 が、文字で出すタグの数え方を定めていなかった） | **UT-202 のケース 28、UT-203 のケース 32・33** | 文書を開かない | 見ない | **単体テスト**と `scripts/ghcompare`（見本。BR-055）、**E2E-251 の確認内容 9・E2E-263 の手順 6**（4.299.0） |
| [BUG-223](../bugs/2026-12-30-bug-223-list-marker-tall-first-row.md) Linux で、1 行目の高い表と、水平線のすぐ後ろの表から始まるリストの項目の黒丸が、Windows と違う高さに出る | `frontend/js/decorate.js` と `frontend/css/markdown.css`。**仕様の不足**（BUG-219 の直しで、文字 1 行の表の高さだけを決めていた） | 対象外 | ウィンドウの中を見ない | **UT-826 のケース 73〜75**（下げる長さだけを見る。印の位置は、WebKitGTK でしか分からない） | **E2E-412 の手順 1 と確認内容 24**（4.300.0。L1 で見る） |
| [BUG-224](../bugs/2026-12-30-bug-224-alert-in-list-item-table-cell.md) リストの項目の中の HTML の表のセルに書いた `> [!NOTE]` が、GitHub と違って Alert にならない | `internal/renderer` の `alerts.go`・`alertplace.go`・`alertbox.go`。**仕様の不足**（GitHub の描き方を確かめられず、引用のままにしていた） | **UT-204 のケース 54〜57** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-233 の手順 7 と確認内容 14**（4.303.0） |
| [BUG-225](../bugs/2026-12-30-bug-225-math-space-lost.md) `GitHub view` で、数式の中の空き（`\,`・`\:`・`\;`）が消える | `frontend/js/githubmath.js` の `spaceMathML` と `lazy.js`。**前提の誤り**（KaTeX の MathML は、空きを WebView の無視する形で置く） | 対象外（フロント側） | ウィンドウの中を見ない | **`GitHub view` の検査**（UT-826 のケース 76〜80） | **E2E-235 の手順 5 と確認内容 25**（4.305.0） |
| [BUG-226](../bugs/2026-12-30-bug-226-alert-empty-paragraph.md) `> [!NOTE]<div>` の Alert で、題と本文の間に空の段落ができる | `internal/renderer` の `alerts.go`・`alertbody.go`。**仕様の不足** | **UT-204 のケース 58〜61** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | 対象外（8px の違いは、目では気づきにくい。`scripts/ghcompare` で `testdata/e2e/alert-box.md` を見る） |
| [BUG-227](../bugs/2026-12-30-bug-227-alert-space-before-block-tag.md) 種別の後ろに空白をはさんで `<div>` などを書いた `> [!TIP] <div>` が、GitHub と違って Alert にならない | `internal/renderer` の `alertmarker.go`。**仕様の不足** | **UT-204 のケース 62〜64** | ウィンドウの中を見ない | 対象外（Go の側だけで決まる） | **E2E-233 の確認内容 19** |
| [BUG-228](../bugs/2026-12-30-bug-228-github-view-math-item-height.md) `GitHub view` で、` ```math ` から始まるリストの項目が、GitHub より 0.5〜2px 低い | `frontend/css/github.css`。**BUG-174 の直しの副作用**（Linux のために置いた行の中の箱が、`GitHub view` の高さを変えることに気づいていなかった。配布物には入っていない） | 対象外（フロント側） | ウィンドウの中を見ない | **`GitHub view` の検査**（UT-826 のケース 81〜84） | 対象外（2px までの違いは、目では気づきにくい。`scripts/ghcompare` で `testdata/showcase.md` を見る。Linux で項目の印が出ることは、E2E-235 の確認内容 22） |
| [BUG-229](../bugs/2026-12-31-bug-229-exe-version-property.md) `MarkView.exe` のプロパティの版が、どのリリースでも `1.0.0` のままになる | `wails.json`・`build/windows/info.json`・`.github/workflows/release.yml`。**仕様の不足**（BR-030 が、プロパティの版を定めていなかった） | 対象外（組み立ての設定） | **E2E-102 のケース 5・6** | 対象外（アプリの中に出ない） | 対象外（配布物の情報だけで決まる。自動 E2E が見る） |
| [BUG-230](../bugs/2026-12-31-bug-230-diagram-drag-slow-webkitgtk.md) L1 で、影の付いた Mermaid の図を拡大画面でドラッグすると遅い | `frontend/js/diagramfix.js`。**BUG-118 の直しの副作用 ＋ 描画エンジンの差**（`<filter>` の影を、WebKitGTK は動かすたびに描き直す） | 対象外（フロント側） | ウィンドウの中を見ない | **症状は見えない**（Chromium では遅くならない）。**ぼかしの無い影が `<filter>` で描かれていないことを見る**（UT-816 のケース 27〜31） | **E2E-353 の確認内容 19（手動。L1）** |
| [BUG-231](../bugs/2026-12-31-bug-231-line-number-before-code.md) コードブロックから始まるリストの項目と、中身の無い `<a>` だけの行の後ろのコードブロックで、2 つの行番号が 12〜13px の間隔で詰まって出る。`<div>` などで包んだコードブロックで、1 行目に `<div>` の行の番号が出る | `frontend/js/` の `linehead.js`・`linerows.js`。**仕様どおりの見た目を改めた**（UI-056 が、両方の番号を出すことと、包みの行の番号を出すことを決めていた） | 対象外（UT-002） | ウィンドウの中を見ない | 行番号を出さない | **E2E-412 の手順 2 と確認内容 2・29**（4.315.0） |
| [BUG-232](../bugs/2026-12-31-bug-232-copy-button-over-code.md) コピーボタンが、コードの 1 行目の終わりの文字に重なり、動かしても読めない（表のセルの中のコードと、1 行目の長いコードブロック。`GitHub view` では、編集モードの鉛筆と、Mermaid の図のコードの表示） | `components.css`（コードの右の余白が、ボタンの分を考えていない）。**FR-060 を満たしていなかった** | 対象外（CSS） | 対象外 | 見ない | **E2E-291 の手順 4〜9 と確認内容 6〜11**（4.316.0。確認内容 1 は前からあったが、見る文書に、ボタンまで届くコードが無かった） |
| [BUG-233](../bugs/2026-12-31-bug-233-scroll-position-images.md) 画像のある文書で、戻った位置と、見出しで開いた位置がずれる | `frontend/js/viewer.js`（画像の読み込みを待たずに位置を決めていた。**仕様がそう決めていた**）と `media.js`・`imageframe.js`（画像を器に入れて測る間に、本文が一瞬縮む） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-842。エンジンの位置を直す働きを止めて、両方の環境のずれ方を見る。4.325.0） | **E2E-262 の確認内容 2・E2E-266 の確認内容 4**（**W1**）**と、E2E-216 の確認内容 11**（**L1**）（どれも前からあった。`v1.2.0-rc.9` で見つけた） |
| [BUG-234](../bugs/2026-12-31-bug-234-expanded-table-math.md) 表の拡大画面を開いたまま文書が更新されると、表の中の数式が原文の文字に戻る | `frontend/js/lazy.js`（KaTeX を待った後に、描く相手を本文の中だけから選び直す）。**IMP-232 が、選び直すことを決めていた** | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-819 のケース 30〜33。待つ間に器の外へ移した数式を描くか。4.320.0） | **E2E-358 の確認内容 12**（前からあった。`v1.2.0-rc.9` で見つけた） |
| [BUG-235](../bugs/2026-12-31-bug-235-comment-menu-next-previous.md) コメントの `…` のメニューの `Next` / `Previous open comment` が、開いていた吹き出しから進まない | `frontend/js/comments.js`・`commentmenu.js`・`commentnav.js`（メニューを開くと吹き出しが閉じ、数え始めが見えている範囲の端になる） | 対象外（フロント側） | ウィンドウの中を見ない | 見ない（移る順の決め方だけを見る。UT-839。**どこから数えるかを渡す側は見えない**） | **E2E-471 の確認内容 11**（前からあった。`v1.2.0-rc.9` で見つけた）**と 19**（4.321.0） |
| [BUG-236](../bugs/2026-12-31-bug-236-github-view-link-node-gradient.md) `GitHub view` の Dark で、URL を付けたノードの枠に、GitHub には無い濃淡が付く | `frontend/js/mermaidstyle.js`・`diagramfix.js`・`lazy.js`（`useGradient` がすべてのノードに効く）。**BUG-117 の直しの漏れ**（影だけを外した） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-835 のケース 30〜33。4.322.0。UT-816 は Light だけを見ていた） | **E2E-234 の確認内容 7**（前からあった。`v1.2.0-rc.9` で見つけた）**と 28**（4.322.0） |
| [BUG-237](../bugs/2026-12-31-bug-237-diagram-link-focus-ring-webkitgtk.md) L1 で、図の中のリンクに、フォーカスの枠が出ない | `frontend/css/base.css`（枠を `outline` だけで描いていた）。**描画エンジンの差**（WebKitGTK は、SVG の中の要素の `outline` を描かない）。Mermaid と PlantUML の両方 | 対象外（フロント側） | ウィンドウの中を見ない | **症状は見えない**（Chromium では出る）。**枠を自前で描いているかを見る**（UT-843。4.326.0） | **E2E-359 の確認内容 7**（**L1**。前からあった。`v1.2.0-rc.9` で見つけた）**と、E2E-239 の確認内容 11〜13・E2E-234 の確認内容 29**（4.326.0） |
| [BUG-238](../bugs/2026-12-31-bug-238-comment-highlight-remains-webkitgtk.md) L1 で、完了・削除したコメントの色が、本文に残って見える | `frontend/js/commentmark.js`。**描画エンジンの差**（`CSS.highlights` から外すだけでは、WebKitGTK は前に塗っていた所を描き直さない） | 対象外（フロント側） | ウィンドウの中を見ない | **症状は見えない**（Chromium では残らない）。**前の範囲を空にしていることを見る**（UT-836 のケース 15〜17。4.323.0） | **E2E-470 の確認内容 30**（4.323.0。**L1**） |
| [BUG-239](../bugs/2026-12-31-bug-239-zoom-1mb-webkitgtk.md) L1 で、約 1 MB の文書の倍率を変えると、3 秒を超えて止まる | 描画エンジンの計算（体裁と配置）。**目安の誤り**（BUG-123 の直しの後の 2.6 秒は、一度使った倍率で測った値だった） | 対象外 | 対象外 | 見えない（Chromium では遅くない） | **E2E-468 の確認内容 7**（**L1**。`v1.2.0-rc.9` で見つけた。**コードは変えず、目安を 5 秒に改めた**。4.327.0） |
| [BUG-240](../bugs/2027-01-01-bug-240-comment-pane-slow-after-svg-webkitgtk.md) L1 で、文字の入った SVG の画像を一度でも表示すると、大きな文書でコメントペインの出し入れが約 2 倍遅くなる | `frontend/css/components.css`・`frontend/js/linenumbers.js`（出し入れで変わる余白を、書体を決めている `#markdown` に付けていた）。**描画エンジンの差** | 対象外（フロント側） | ウィンドウの中を見ない | **症状は見えない**（Chromium では遅くない）。**`#markdown` の余白が変わらないことと、本文の位置を見る**（UT-844。4.329.0） | **E2E-468 の確認内容 2・7**（**L1**。`v1.2.0-rc.9` で見つけた。前提条件の README に、文字の入った SVG がある） |
| [BUG-241](../bugs/2027-01-01-bug-241-diagram-link-color-dark.md) Dark で、PlantUML のリンクの文字と、ガントの URL を付けた項目の名前が読めない | `frontend/js/`（処理系が、明暗にも設定にも従わない決まった色で書く。`v1.0.0` から）。**検査の漏れ**（描画スモークの図に、リンクのある PlantUML とガントが 1 つも無かった） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-835 のケース 34〜40。4.331.0 で、リンクのある図 3 つを足した） | **E2E-452 の手順 9 と確認内容 22〜24**（`v1.2.0-rc.9` の手動テストの後に、リンクを探して見つけた） |
| [BUG-242](../bugs/2027-01-01-bug-242-midnight-link-node-label.md) Light の `Midnight` で、`click` を付けたフローチャートの箱の文字が見えず、説明も付けると図が描けない | `frontend/js/lazy.js`（`click` で図の部品の作りが変わることを考えていない。`v1.2.0-rc.7` から）。**検査の漏れ**（描画スモークの `click` のある図は「書いた人が色を付けた図」で、文字が読めるかを見ていなかった） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-835 のケース 41〜44。4.332.0） | **E2E-452 の手順 9 と確認内容 25**（BUG-241 の調査で見つけた） |
| [BUG-243](../bugs/2027-01-01-bug-243-outline-click-focus.md) アウトラインの項目を押した後、`PageDown` で本文が動かない | `frontend/js/outline.js`（押すとフォーカスが `body` へ落ちるのを、戻していなかった。`v1.0.0` から）。仕様にも決まりが無かった | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-829 のケース 8。4.334.0） | **E2E-252 の手順 4 と確認内容 5**（手動テストの途中で気づいた） |
| [BUG-244](../bugs/2027-01-01-bug-244-front-matter-yaml-colors.md) Front Matter の原文の YAML の色が、本文の YAML のコードや GitHub と違う | `scripts/genchroma/github.go`（言語ごとの色が `.code-block` にしか効かず、原文に届かない。`v1.2.0-rc.6` から） | 対象外（生成した CSS） | ウィンドウの中を見ない | **見る**（UT-845。4.335.0） | **E2E-413 の確認内容 4**（色の名前が書いてなく、見分けられなかった） |
| [BUG-245](../bugs/2027-01-01-bug-245-container-shadow-inside.md) 図の色を選ぶと、Mermaid の囲みの内側に影の線が透け、状態遷移図の下の角で枠が二重に見える | `frontend/js/mermaidstyle.js`（囲みの地を透明にしていた。`v1.2.0-rc.7` から） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-835 のケース 45〜47。4.336.0） | **E2E-452 の確認内容 26**（手動テストの途中で、画像を拡大して気づいた） |
| [BUG-246](../bugs/2027-01-01-bug-246-nested-front-matter-line-number.md) Front Matter の表で、値が入れ子の表の行だけ、行番号が文字より約 7px 上に出る | `frontend/js/linehead.js`（キーのセルの上端で測っていた。`v1.2.0-rc.5` から） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-845 のケース 7〜10。4.337.0） | **E2E-412 の確認内容 30**（番号の値だけを見ていて、高さを見る文が無かった） |
| [BUG-247](../bugs/2027-01-01-bug-247-png-preparing-late.md) L1 で、大きな図を続けて PNG に保存すると、2 回目から `Preparing the PNG...` が 1.5〜2 秒遅れて出る | `frontend/js/pngpanel.js`（知らせが画面に出る前に、画像を作り始めていた。`v1.2.0-rc.5` から） | 対象外（フロント側） | ウィンドウの中を見ない | 見ない（Chromium では起きない） | **E2E-423 の手順 6 と確認内容 6**（1 回しか保存していなかった） |
| [BUG-248](../bugs/2027-01-01-bug-248-drag-inside-window-error.md) L1 で、WaveDrom の図をマウスでなぞると、`Not a supported file:` が出る | `desktop/drop.go`（Wails が渡す空のパスを、開けないファイルとして扱っていた。`v1.0.0` から。WaveDrom の図では `v1.2.0-rc.6` から） | **UT-846**（4.339.0） | ウィンドウの中を見ない | 見ない（Chromium しか動かない。WebKitGTK と GTK の経路だけで起きる） | **E2E-431 の確認内容 26**（なぞったときの知らせを見る文が無かった） |
| [BUG-249](../bugs/2027-01-01-bug-249-list-marker-below-diagram.md) 図から始まるリストの項目で、黒丸と番号が図の下端に出る（GitHub は上端） | `frontend/css/components.css`（描いた図では、印を置く行を外していた。行の無い `v1.0.0` から同じ見え方） | 対象外（フロント側） | ウィンドウの中を見ない | **見る**（UT-826 のケース 85〜88。4.340.0。画面ではなく、原因の CSS を見る） | **E2E-412 の確認内容 31**（番号の値と位置だけを見ていて、黒丸を見る文が無かった） |

> [!IMPORTANT]
> **BUG-010 と BUG-030（描画スモークの limits 部）と、BUG-011 / BUG-014 / BUG-021 の一部と、Go 側の変換だけで症状が決まる BUG-025 / BUG-027 / BUG-033 / BUG-041 / BUG-042 と、描画スモークの速さ・処理系の動きの検査（BUG-043 / BUG-051 / BUG-056。4.133.0。**BUG-103 / BUG-104** も。4.176.0）と、監視の錠の持ち方と外し方（BUG-077 の UT-405 のケース 5。4.154.0。BUG-134 の同じケース 6。4.193.0）と、描画スモークの模擬（BUG-082。4.158.0）と 175 % で描く検査（BUG-083。4.159.0。BUG-136 も。4.197.0）と検索のハイライトの検査（BUG-137。4.198.0）と、**rc.7 で見つけたもののうち、変換の結果で決まる BUG-115（UT-236）・図の色と影で決まる BUG-117 / BUG-127 / BUG-131（描画スモーク）・線の間隔を比べる BUG-116（`scripts/ghcompare`。**折りたたみの題の見出しの BUG-141** も。4.202.0）**（4.187.0）と、**書き換えと変換の結果で決まる BUG-132 / BUG-133（単体テスト）**（4.189.0。**BUG-138 / BUG-139 / BUG-140 / BUG-146 / BUG-147 / BUG-148 / BUG-149 / BUG-150 / BUG-151** も。4.199.0〜4.201.0・4.207.0〜4.212.0）を除き、症状そのものを自動テストで捕まえる手立ては現時点では無い。** 判断の部品に単体テストがあっても（BUG-023 の UT-804、BUG-026 の UT-808、BUG-031 の UT-507 / UT-508、BUG-034 の UT-105、BUG-035 の UT-820。後の 2 つは 4.105.0）、**症状は呼び出し側と WebView で起き、手動テストでしか見えない**（4.79.0）。 「テストを書き忘れた」のではなく、**UT-002（`internal/` のみ）・本要求（ウィンドウを操作しない）・AR-050 / BR-001（Node.js を入れない）の 3 つが重なった結果、この範囲に自動検証の手段が存在しない**という状態である。
>
> **ただし BUG-006 だけは、原因を自動で捕まえられる。** 「同梱資産が決め打ちする id と `index.html` の id が交差しないこと」は**ファイルを読むだけで確かめられ、ウィンドウを一度も開かない。** 本要求にも E2E-002 にも抵触しないため、`scripts/domids` として実装し、**CI が毎回実行する**（[BR-052](06-build-release.md)）。判定そのものには単体テストがある（[UT-810](31-test-cases.md)）。**症状（ステータス領域が壊れる）は手動でしか見えないが、原因（id の衝突）は機械で防げる。** この 2 つを混同しない。
>
> **4.130.0 で、原因を機械で捕まえる検査を 3 つ足した**（BR-052, BR-054）。使われていない UI 文言（BUG-044。[BUG-028](../bugs/2026-11-09-bug-028-pane-title-empty.md) と同じ形）と `Tab` の判定の場所（BUG-052）を `scripts/jscheck` が、画面の枠からのはみ出し（BUG-057）を描画スモークが見る。**どれも症状ではなく原因を見る**——緑であっても、ボタンの文言が変わること・L1 で `Shift+Tab` が効くこと・画面がずれないことは、手動テストで見る（4.133.0）。**4.187.0 で、同じ考え方の検査を 3 つ足した**——影の書き方（BUG-118）と矢印の線の終わり（BUG-130）を描画スモークが、CSS の変数を書く所（BUG-121）を `scripts/jscheck` が見る。どれも L1 でだけ出る症状の原因を、Chromium とファイルの読み取りで見張るものであり、**L1 の手動テストの代わりにはならない。**
>
> **したがって、この範囲の修正は「手動テストが唯一の検証」になる。** 修正時は 41 章の該当ケースを必ず実施する（E2E-201, E2E-205）。**自動テストが緑であることを根拠にしてはならない。**
>
> **BUG-008 / BUG-009 は、広げても捕まらない。** 描画スモークテストは **Chromium 系ブラウザしか起動しない**（BR-054, E2E-109）。**Linux で実行しても WebKitGTK は一度も使われず、エンジン差は原理的に見えない。**
> **エンジン差の検証手段は手動テストしかない**（NFR-061）。
>
> **BUG-010 は広げて捕まえることにした**（4.36.0）。`plantuml-limits.md` を描かせて「6 節が `.plantuml-error` になること」を見るだけであり、**ウィンドウを一度も操作しない**。**実際に検証用データを BUG-010 の状態へ戻すと落ちることを確かめている**（UT-033）。
>
> **BUG-008 についても「修正が入っているか」だけは広げて見ることにした**（4.36.0）。**症状（エンジン差）はいまも見えない**が、**「代替テキストを自前で描く」処理が消えたら落ちる。****この 2 つを混同しない**——前者は手動テストだけが検証手段である（E2E-236）。
>
> **範囲を広げる場合は、本要求（E2E-020）と E2E-002 / IMP-042 / BR-054 を同じ変更で改訂する。** 4.21.0 で使い捨てのハーネス（`element.click()` と `document.elementFromPoint`）を書いて不具合を再現させた実績があり、**技術的に不可能なのではなく、常設していないだけ**である。**常設するなら、それは仕様の判断として明示的に行う。**

### E2E-021: 失敗したときの扱い **MUST**

- 自動テストが失敗した場合、**リリースを中止する**（E2E-100 の表に従う）。失敗を承知でリリースしない。
- **配布物・検証用データ・道具の実行ファイルが途中で無くなったときは、ウイルス対策ソフトの検出の記録を見る**（UT-020。4.311.0）。検出されていれば MarkView の動きの失敗とは分けて記録し、元から作り直してやり直す。**配布物そのものが検出されたときは、消えた理由を確かめるまでリリースしない**（受け取った人の PC でも消えうる）。
- 失敗が環境の一時的な問題と判断される場合も、原因を特定してから再実行する。理由を確かめずに再実行を繰り返さない。繰り返しで通ったテストは、次に本物の不具合が出たときにも同じ扱いをされる。

## 40.4 自動テストのケース（E2E-1xx）

### E2E-100: 実行の位置づけ **MUST**

自動テストは、プレリリースタグと本タグのどちらでも同じ内容を実行する。プレリリースで通ったものが本リリースでも通ることを確かめる意味を持つ。

| ケース | 実行タイミング | 失敗時 |
| --- | --- | --- |
| E2E-101〜E2E-103 | リリース CI（BR-050）のビルド後 | リリースを中止 |
| E2E-104〜E2E-106 | 同上 | リリースを中止 |
| E2E-107 | 同上 | 記録のみ（BR-060） |
| E2E-108 | 同上 | リリースを中止 |
| E2E-109 | リリース CI および描画に関わるパスを変更する push / PR（契機のパスは BR-052、内容は BR-054。4.105.0 で push を書き足した——E2E-002 と BR-052 は push / PR としていた） | リリースを中止（push / PR では CI を失敗にする） |

実装は `scripts/e2e` とする。**要求する環境が違うため 2 つに分ける。**

```bash
go run ./scripts/e2e archives -dir dist -version v1.0.0-rc.1
go run ./scripts/e2e binary   -archive dist/MarkView-v1.0.0-rc.1-linux-amd64.tar.gz -version v1.0.0-rc.1
```

| サブコマンド | 担当するケース | 実行できる場所 |
| --- | --- | --- |
| `archives` | E2E-101 / E2E-107 / E2E-108 | どの OS でも。アーカイブを読むだけで実行しない |
| `binary` | E2E-102 / E2E-103 / E2E-104 / E2E-105 / E2E-106 | **対象 OS の上だけ** |

- `binary` は `-archive` を渡すと自分で展開してから実行する（E2E-011）。展開の経路まで含めて確かめる。
- **対象 OS が食い違ったら中断する。** 実行ファイルの先頭 4 バイトで ELF / PE を見分け、走っている OS と合わなければエラーで止める。そのまま走らせると実行を伴う確認がすべて失敗し、「配布物が壊れている」のか「ジョブの割り当てを誤っている」のか読み取れなくなる。`-allow-foreign` を付けた場合だけ、実行を伴う確認を SKIP として飛ばし、E2E-106 の ELF 検査だけを行う。
- 判定は合否（`NG`）・警告（`WARN`。E2E-107 のみ）・実施不可（`SKIP`）・記録（`--`）に分ける。**飛ばした行も表から消さない。** 消すと「確かめたつもり」が生まれる。
- E2E-109（描画スモークテスト）は `scripts/smoke` が担当する（BR-054）。配布物ではなく `frontend/` を直接描かせるため、ここには含めない。

### E2E-101: 配布アーカイブの構成
根拠: BR-020, BR-021

| # | 確認 | 期待 |
| --- | --- | --- |
| 1 | zip / tar.gz を展開する | 成功する |
| 2 | 展開後のファイル一覧 | `MarkView`（または `MarkView.exe`）、`LICENSE`、`README.md` の 3 点のみ |
| 3 | ディレクトリ階層 | 作られない（BR-021） |
| 4 | 実行ファイルの権限（Linux） | 実行可能ビットが立っている |
| 5 | 設定ファイル・ランタイムの同梱 | **含まれない**（BR-021） |

### E2E-102: `--version` の出力
根拠: FR-012, BR-030, BR-080

| # | 実行 | 期待 |
| --- | --- | --- |
| 1 | `MarkView --version` | 終了コード 0。**ウィンドウを開かない** |
| 2 | 出力内容 | バージョン（タグ名）、コミットハッシュ、ビルド日時を含む |
| 3 | バージョン文字列 | CI を起動したタグ名（プレリリースの `-rc.<n>` を含む）と一致する |
| 4 | `MarkView -v` | `--version` と同じ出力 |
| 5 | 実行ファイルのプロパティの版（Windows だけ。4.312.0） | 製品バージョンと、文字のファイル バージョンが、タグから `v` を除いたものと一致する。数字のファイル バージョンが `<タグの数字の部分>.0` である |
| 6 | 実行ファイルのプロパティのほかの項目（Windows だけ。4.312.0） | 会社名が `kznagamori`、製品名が `MarkView`、著作権が `Copyright (c) 2026 kznagamori` |

ケース 3 は、`ldflags` の埋め込み漏れ（BR-030）を検出する。この確認がないと、`dev` のまま配布される事故が起きうる。

ケース 5・6 は、実行ファイルに入った情報を Windows の関数で読む（起動はしない）。版を渡す仕組みが `--version` とは別なので、ケース 3 では見えない（BR-030。[BUG-229](../bugs/2026-12-31-bug-229-exe-version-property.md)）。**見るのは windows/amd64 だけ**で、arm64 は同じ設定で続けて組み立てることに頼る。

### E2E-103: `--help` の出力
根拠: FR-012, UI-024, FR-054

| # | 実行 | 期待 |
| --- | --- | --- |
| 1 | `MarkView --help` | 終了コード 0。ウィンドウを開かない |
| 2 | 出力内容 | 使用方法と、`--version` / `--help` の説明を含む |
| 3 | 出力の言語 | 英語（UI-024） |
| 4 | `MarkView -h` | 同じ出力 |
| 5 | 新しいウィンドウのオプション | `--tree-root=`・`--anchor=`・`--cascade=` の 3 つの説明を含む（FR-012, FR-054。4.187.0） |

### E2E-104: 起動と終了
根拠: FR-012, FR-013, FR-025, FR-027, AR-004, NFR-033, NFR-041, NFR-050, FR-151, FR-054

**ウィンドウ内の操作は行わない。** 起動して一定時間後に終了させ（Windows は窓が見えてから。4.113.0）、異常終了していないことを確認する。

| # | 実行 | 期待 |
| --- | --- | --- |
| 1 | 検証用データのディレクトリで引数なし起動 | プロセスが起動し、5 秒後も生存している |
| 2 | 上記を終了させる（Windows は窓が見えてから。下の実行方法） | 異常終了しない。終了コードが 0、または OS のシグナルによる正常な終了。終了要求から 10 秒待っても終わらなければ NG。**Windows は、起動から 30 秒以内に窓が見えなければ NG**（4.113.0） |
| 3 | `MarkView README.md` | プロセスが起動し、5 秒後も生存している（**終了の確かめはケース 2 が 1 回目の起動で代表する**。4.120.0 で「同上」から書き分けた——道具はケース 3・4・7・8・9・10 で生存だけを見る） |
| 4 | `MarkView docs/` | ケース 3 と同じ |
| 5 | 起動時の標準エラー出力 | MarkView 自身のログ出力がない（NFR-041。`MARKVIEW_DEBUG` は未設定）。GTK・WebKitGTK など OS 側のライブラリが出す警告は対象外とする。**GLib の既定のログの形（`(<プログラム名>:<pid>): <ドメイン>-<LEVEL> **: …`。例 `(MarkView:12345): Gtk-WARNING **: …`）の行は、プログラム名としてアプリ名を含んでも対象外とする**——アプリ名を含むかどうかだけで判定すると、GTK が 1 行警告しただけでリリースが止まる |
| 6 | 起動の前後の `%APPDATA%\<実行ファイル名>\EBWebView`（Windows のみ） | **起動で作られも更新もされず、`%TEMP%\MarkView\webview2` がある**——WebView2 のユーザデータ領域が `%TEMP%` 配下へ寄っている（AR-004, NFR-033）。**存在の有無ではなく起動の前後の変化を見る**（開発機には修正前の残骸があることがある。前からあって触られていなければ合格。4.104.0 で実装の判定に合わせた） |
| 7 | `MarkView diagrams/multi.puml` | プロセスが起動し、5 秒後も生存している（図のファイルを読み込む経路。FR-025。4.80.0。利用者の判断） |
| 8 | `MarkView images/alpha.png` | 同上（画像ファイルを読み込む経路。FR-027。4.80.0） |
| 9 | `MarkView diagrams/bus.wavedrom` | 同上（WaveDrom ファイルを読み込む経路。FR-151。4.133.0） |
| 10 | `MarkView --tree-root=docs --anchor=設計の方針 --cascade=1 docs/design.md` | 同上（新しいウィンドウで開くときに、MarkView 自身が付ける 3 つのオプション。FR-012, FR-054。4.187.0） |

> [!IMPORTANT]
> ケース 7・8・9 は、**図と画像のファイルを読み込む経路を、手動テストが走らないことのある LA（arm64。実機を入手できたときだけ E2E-334 を行う。E2E-010）も含めて配布物で通す**（E2E-334 は `testdata/showcase.md` しか開かない）。見るのは起動して落ちないことだけで、描けたかどうかは手動テスト（G19 と、WaveDrom は G23）が見る。**道具は、渡すファイルが検証用データにあることを先に確かめ、無ければ NG とする**（無いパスを渡しても MarkView は起動して生存する。E2E-105 のケース 1。4.134.0）。**開けないファイルとして扱う実装でも、この 3 つは通る**——種類の判定は UT-105 が見る。
>
> ケース 10 は、**新しいウィンドウの側が起動して落ちないこと**だけを見る（4.187.0）。元のウィンドウから起動すること・ツリールートと見出しと位置が引き継がれることは、手動テスト（E2E-216・E2E-267・E2E-268）だけが見る。
>
> ケース 6 は、**`WebviewUserDataPath` の指定漏れ（IMP-193）を機械的に検出する唯一の手段**である。指定を落としても画面上は何も壊れず、`%APPDATA%` に数十 MB が書かれるだけなので、人が見て気づくことはまずない。
>
> 見るのは**実行ファイル名と同じ名前のディレクトリ**である。go-webview2 の既定値が `%APPDATA%\<実行ファイル名>` であり、配布物の名前は `MarkView.exe` だが、検証時のファイル名から組み立てて判定する。Linux は指定手段が無いため（AR-004）、このケースを実行しない。

実行方法:

| OS | 方法 |
| --- | --- |
| Linux | `xvfb-run` で仮想ディスプレイ上に起動し、**MarkView のプロセスへ** `SIGTERM` を送って終了させる。**`xvfb-run` のシェルへ送らない**——シェルだけが終わると、MarkView が残ったまま「正常に終了した」と判定しうる |
| Windows | ランナーのデスクトップセッションで起動し、5 秒後の生存を確かめた後、**MarkView の窓が見えてから**（起動から最大 30 秒）`taskkill /PID`（`/F` なし。窓へ `WM_CLOSE` が届き、閉じるボタンと同じ経路で終わる）で終了させる。**30 秒以内に窓が見えなければ、終了要求を出したうえでケース 2 を NG にする**（4.113.0） |

> [!IMPORTANT]
> **Windows では、窓が見える前に出した終了要求は失われる**（4.113.0）。Wails v2.15.0 は、WebView2 の準備を待つ自前のメッセージループ（go-webview2 v1.0.22 の `Chromium.Embed`）を抜けてから閉じる要求の受け口（`OnClose`）を登録し、それより前に届いた `WM_CLOSE` を捨てる。窓を見せるのは最初のページの読み込みを終えたとき（受け口を登録した後）であるため、**窓が見えていれば終了要求は届く。**
>
> `v1.2.0-rc.3` のリリース CI では、ランナー（windows-2025-vs2026 20261123.321.1、WebView2 157.0.4341.60）で**最初の起動だけ WebView2 の準備が 5 秒を超え**、5 秒後の終了要求が失われて**ケース 2 が再実行を含めて 2 回続けて NG** になった。MarkView はその後ふつうに文書を表示して動き続けた。**rc.2 のコードでも同じく落ち、rc.3 の退行ではない**（2026-12-03 に一時的な workflow で確かめた。2 回目以降の起動と、設定も WebView2 のデータも無い新しい `TEMP` での起動は 0.1 秒で終わり、最初の起動でも終了要求を 20 秒後に出すと 0.14 秒で終わった）。**利用者への影響はほぼ無い**——準備の間は窓が見えず、利用者は閉じる操作をできない。
>
> **終了要求までの時間を延ばして避けない**（ランナーがさらに遅くなれば、また落ちる）。待つのは「描画の完了」ではなく「窓が見えたか」という一点であり、E2E-020 の固定時間の sleep には当たらない。窓が出ることを確かめる分、検査は強くなる。**Linux は窓を見ない**——終了要求はシグナルであり、Go の既定の動作でプロセスが終わる。

> [!IMPORTANT]
> このケースが**リリース前に唯一「実行ファイルが動く」ことを機械的に確かめる手段**である。WebView2 / WebKitGTK の初期化に失敗すればここで落ちる。手動テストの前段として、壊れた成果物を早期に弾く役割を持つ。

### E2E-105: 不正な引数での起動
根拠: FR-012, FR-111

| # | 実行 | 期待 |
| --- | --- | --- |
| 1 | 存在しないパスを引数に指定 | **異常終了しない**。起動して生存する |
| 2 | ディレクトリでもファイルでもないもの（デバイスファイル等） | 異常終了しない |
| 3 | 読み取り権限のないファイル（Linux） | 異常終了しない |
| 4 | 引数を 2 つ以上指定 | 異常終了しない（2 つ目以降は無視） |
| 5 | 未知のオプション（`--nosuch`） | 使用方法を標準エラーへ出力し、終了コード 2 で終了する。ウィンドウを開かない（FR-012） |
| 6 | 使えない値のオプション（`--tree-root=nosuchdir --anchor=nosuch --cascade=many README.md`） | 異常終了しない（値が使えなくても、起動は止めない。FR-012。4.187.0） |
| 7 | `=` の無い `--tree-root docs` | ケース 5 と同じ（値は `=` でつないだ形だけを受け付ける。FR-012, IMP-193。4.187.0） |

「異常終了しない」の判定は、起動から 5 秒後にプロセスが生存しているか、または終了コードが 0 であることとする。

### E2E-106: Linux の依存ライブラリ
根拠: AR-003, BR-010

| # | 確認 | 期待 |
| --- | --- | --- |
| 1 | 実行ファイルの ELF の直接の依存（`DT_NEEDED`） | `libwebkit2gtk-4.1` に依存している（4.0 ではない。4.104.0 で実装の判定に合わせた——`ldd` を使うのはケース 2 だけ） |
| 2 | `ldd MarkView` の出力 | `not found` が 1 件もない（実行環境に依存が揃っている） |
| 3 | 依存の一覧（ケース 1 と同じ `DT_NEEDED`） | 想定外のライブラリ（開発用パッケージ、テスト用ライブラリ）を含まない |
| 4 | glibc の要求バージョン | Ubuntu 24.04 で満たせる範囲である |

ケース 1 は、`-tags webkit2_41` の指定漏れ（BR-010）を検出する。指定を忘れると 4.0 系にリンクされ、Ubuntu 24.04 で起動できない配布物ができる。

**根拠は 4.105.0 で `BR-051` から `BR-010` に改めた。** BR-051（リリースノート）が求める依存パッケージの案内は、このケースでは見ていない（案内どおりに入れて起動できることは E2E-333 が見る）。ケース 1 が検出するのは BR-010 の指定漏れであり、40.5 の BR-010 の行が `— (BUILD)` のままだった。

### E2E-107: バイナリサイズ
根拠: NFR-021, BR-060

| # | 確認 | 期待 |
| --- | --- | --- |
| 1 | 実行ファイルのサイズを計測 | 記録する。**36 MB** 超なら警告（**失敗させない**。4.172.0 で 32 MB から。4.125.0 で 30 MB から。NFR-021） |
| 2 | アーカイブのサイズを計測 | 記録する。**15 MB** 超なら警告（4.172.0 で 12 MB から） |

### E2E-108: チェックサム
根拠: BR-020, NFR-052

| # | 確認 | 期待 |
| --- | --- | --- |
| 1 | `checksums.txt` の存在 | 全成果物の SHA-256 が記載されている |
| 2 | 記載値と実ファイル | 一致する |
| 3 | 成果物の数 | 4 種（Windows amd64/arm64、Linux amd64/arm64）すべてが揃っている |

### E2E-109: 描画スモークテスト
根拠: BR-054

BR-054 で定めた検証を E2E の一部として位置づける。内容は BR-054 に従い、本文書では重複して定義しない。

| # | 対象 | 期待 |
| --- | --- | --- |
| 1 | Mermaid の 7 種の図 | SVG が生成される |
| 2 | 数式（インライン・ブロック） | 数式要素が生成される |
| 3 | PlantUML（Graphviz を要する図と要さない図） | どちらも SVG が生成される |
| 4 | **読み込みに失敗した画像** | **`<span class="img-broken">` へ置き換わり、代替テキストが本文として読める。正常な画像は置き換えない。固有の大きさを持たない SVG（`testdata/e2e/images/nosize.svg`）も、読み込みに成功した画像として置き換えない。生 HTML の `<img>` に相対パスで書いた画像（`testdata/e2e/docs/img/sample.png`）も読める画像として残る**（FR-022, FR-027, MD-072, IMP-226, IMP-116, IMP-118。SVG は 4.80.0。生 HTML の画像は 4.106.0。どちらも利用者の判断。[BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md)。判定は UT-811）。**`<picture>` は、アプリのテーマを切り替えるたびに、その側の画像が選び直される**（4.172.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)。判定は UT-811 のケース 15〜19） |
| 5 | **`plantuml-limits.md` の上限（100,000 px）超えのブロック（6 節）** | **図にならず、理由が出る**（MD-083, DSP-272）。**上限のすぐ下のブロック（9 節）は図になる**（4.96.0。BUG-030） |
| 6 | **`plantuml-limits.md` の取り込み指令のブロック** | 描画対象から外れ、理由が出る（MD-084, IMP-119）|
| 7 | 実行中のコンソール | JavaScript のエラーが発生しない |
| 8 | **本文の id**（`smoke.md`） | **本文（`#markdown`）の中の `id` が AR-053 の表のとおりである。** 図の SVG の外では `user-content-` で始まるか、図の器の `plantuml-svg-N` である。**図の SVG の中では、XHTML 名前空間の要素（Mermaid のラベルに書いた HTML）の `id` が `user-content-` で始まる**（SVG 名前空間の要素の `id` は処理系が作るもの——`mermaid-svg-N`、シーケンス図の `actor0` など——として判定しない）。**`Status` の見出しの文字が PlantUML の描画の後も変わらない**（AR-053, BUG-011。判定は UT-813）|
| 9 | **表の並べ替えの比較** | 本番の `tablesort.js` の `parseNumber` / `compareCells` が、UT-814 の表どおりの値を返す（FR-130）。**ファイルツリーの名前の例（UT-302 の表）も、Go と同じ順に比べる**（FR-038, BR-054。4.118.0。判定は UT-814 のケース 19・20）|
| 10 | **目印の照合**（`smoke.md`） | 本番の `refs.js` の `isOwnRef` が鍵の合う GFM の要素と図のブロックでだけ真になり、並べ替えのボタンが 2 行以上ある GFM の表にだけ付き、`ownLinkTarget` が GFM のリンクにだけ文字列を返し、`ownSource` が鍵の合う図のブロックにだけ原文を返す。**生 HTML の偽の目印（偽装した図のブロックと、`data-source` を偽装したコードブロックを含む）は対象にならない**。**v1.2.0 のフェンス付きのコードブロック（`code`）と修飾できるブロック（`text`）も含める**。**行番号の目印は鍵の合うものだけが `lineOf` で行を返し、Front Matter の器は鍵の合うものだけを `ownFrontMatter` が返す**（4.118.0。利用者の判断。FR-028, FR-029, FR-060, FR-063, FR-130, FR-141, FR-142, FR-145, FR-146, MD-084, NFR-030, BUG-014。判定は UT-815）|
| 11 | **Mermaid の図の見た目**（`smoke.md`。**既定の表示と `GitHub view` の両方**。4.131.0。4.168.0 で書き直した） | フローチャートのノードの地と枠の色・影の色が、**既定の表示では Mermaid 13 の既定のテーマのもの、`GitHub view` では GitHub に合わせたもの**である（IMP-231, DSP-024, MD-080, DSP-270, [BUG-021](../bugs/2026-09-28-bug-021-mermaid-neo-look.md)・[BUG-047](../bugs/2026-12-13-bug-047-github-mermaid-neo-look.md)。判定は UT-816）。**色を読めたノードや影が 1 つも無ければ失敗**。**見ているのは決めた見た目で描いているかであり、GitHub と同じかではない**（それは E2E-234 の `GitHub view` での見比べ） **影が、WebKitGTK の描かない書き方（`drop-shadow()`）のまま残っていない。`GitHub view` で、シーケンス図の登場人物の箱と、`click` で URL を付けたノードに影が無く、そのノードの文字がリンクの色で下線がある**（4.187.0。BUG-117・BUG-118）。書き手が文字の色を決めたノードは、その色のままである（4.190.0）。**ぼかしの無い影が、WebKitGTK で遅い `<filter>` で描かれていない**（4.314.0。BUG-230） |
| 12 | **見える文字の照合**（`smoke.md`） | 修飾できるブロックのすべてについて、本番の `visible.js` が数える見えている文字と、Go 側が構文木から組み立てる見えている文字が 1 文字も違わない。**照合したブロックが `text` と `cell` の種類ごとに 0 件なら失敗**（FR-146, FR-147, BR-054。判定は UT-817）。**WebKitGTK との差は見えない**（E2E-404 の手順 16 が L1 で見る。NFR-061） **大きく出す絵文字を含むブロックでも一致する**（4.187.0。MD-051, IMP-145。BUG-115） |
| 13 | **実行時間** | **部（assets / limits / engine / github / headings / scale / style / comments の 8 部。BR-054。後の 2 つは 4.172.0）のそれぞれ**が 60 秒以内に終わる（無限ループ・ハングの検出。BR-054。4.104.0 で BR-054 の表から書き写した） |
| 14 | **WaveDrom**（`smoke.md`。Light と Dark。4.131.0） | `signal` / `reg` / `assign` の 3 種類が、大きさを持つ `<img>`（`data:` URL）として出る。**式で書いた原文が実行されず、理由の表示になる**（MD-089）。上限を超える原文が理由の表示になり、大きさの見積もりが決めた入力で正しく答える。Dark の `signal` で、決めた色が使われ、標準の明るいマスの色と矢印のもとの色が残らない。SVG が本文に直に入らない（判定は UT-825） **曲線の矢印の線の終わりに、長さ 0 の区間が残っていない**（WebKitGTK が矢じりの向きを決められるように。4.187.0。BUG-130） |
| 15 | **`GitHub view`**（`smoke.md`。4.131.0） | PlantUML と WaveDrom のブロックが原文のままで、資産を読み込まない。数式は MathML の側が見える。**切って戻すと図が見える**（FR-072, IMP-269。判定は UT-826）。裸の URL の範囲が、入れている間だけ GitHub と同じになる（4.163.0）。GitHub が数式にしない `$…$` が、入れている間だけ文字になる（4.204.0）。数式の中の空きが、GitHub と同じ幅で出る（4.305.0） |
| 16 | **PlantUML の処理系の動き**（4.130.0） | 決めた例（構文エラー 2 つ・`@enduml` の無いシーケンス図・`@startsalt` のモック・`ditaa`・アイコンの書き方（`<&key>`）を使った図・絵文字の書き方（`<:smile:>`）を使った図）が、仕様と文書が当てにしているとおりになる（`salt` は図になる。4.133.0。アイコンと絵文字は図にならない。4.134.0）。**`!theme` を書いた図が、書かない図と違う色になり、除いたテーマの名前はエラー図になる**（MD-083。4.172.0。`!theme` の無い `smoke.md` では `themes.js` を読まないことも、assets 部で見る）。**クラス図のすぐ後に描いた、参加者の宣言の無いシーケンス図が、シーケンス図になる**（4.173.0。[BUG-103](../bugs/2026-12-20-bug-103-plantuml-previous-kind.md)）。**違っていたら、期待と一緒に仕様・文書・検証用データを直す**（BR-054。[BUG-051](../bugs/2026-12-13-bug-051-plantuml-missing-end-rendered.md)・[BUG-056](../bugs/2026-12-13-bug-056-png-error-diagram-testdata.md)。判定は UT-827） |
| 17 | **画面の枠からのはみ出し**（4.130.0） | 図と数式を描き終えた後、ページの高さと幅が画面を超えない（[BUG-057](../bugs/2026-12-13-bug-057-page-shift-mermaid-tooltip.md)。判定は UT-828） |
| 18 | **見出しの多い文書の速さ**（4.130.0） | 見出し 1,000 個・要素 5 万個あまりの文書で、アウトラインの組み立て・監視の登録・末尾での現在位置の判定が、合わせて 1 秒以内に終わる（AR-051, [BUG-043](../bugs/2026-12-13-bug-043-large-document-heading-lookup.md)。判定は UT-829）。続けてアウトラインの項目を押すと、フォーカスが本文ペインにある（4.334.0。FR-041, BUG-243） |
| 19 | **Mermaid が描く間の測定**（`smoke.md`。4.158.0） | 文書の図を描く間に、SVG の要素の `getBBox` が 1 度も呼ばれない（数える仕掛けが働いていることも確かめる。4.168.0 で、壊れた描画エンジンの模擬から書き直した。MD-080, IMP-231。[BUG-082](../bugs/2026-12-18-bug-082-mermaid-stale-layout-measurement.md)。判定は UT-833） |
| 20 | **表示スケール 175 % の Mermaid の図**（4.159.0） | 長いラベルのある 5 種類の図で、文字が切れず、折り返されている。切れ目の無い長い語が 1 行のまま箱に収まる（4.168.0）。`<kbd>` のあるラベルも切れず、本文の倍率を 200 % にしても収まったまま（4.281.0。[BUG-206](../bugs/2026-12-30-bug-206-mermaid-label-kbd.md)）。`<code>` のあるラベルも切れず、どのラベルの文字も箱の左右へずれていない（4.293.0。[BUG-218](../bugs/2026-12-30-bug-218-mermaid-label-shifted.md)）。題のある図が、縮めて出す横長のもの（6 つ）も含めて出ている（MD-080, UI-012, IMP-231。[BUG-083](../bugs/2026-12-18-bug-083-mermaid-label-clipped-display-scale.md)。判定は UT-834）。**見出しへ移った後の位置の記録に、整数が渡る**（4.197.0。FR-051, IMP-311。[BUG-136](../bugs/2026-12-27-bug-136-open-blocked-display-scale.md)） |
| 21 | **図の見た目の設定**（4.172.0） | 決めた図を、`Default`（色なしと 5 色）・`Mono`・`Classic`・`GitHub` に替えながら描き直し、選んだ色が箱の地・枠・線・文字に出る。シーケンス図やクラス図も同じ色にそろい、円グラフの項目の色は互いに違う。**図の原文が自分でテーマを書いていれば、その色のまま**。構文エラーの図の行番号が原文のまま。短いシーケンス図に色を当てても、前のクラス図の種類に引きずられない（4.173.0。BUG-103）。**図の中の文字と、その下の地のコントラスト比が 3 以上**。`Mono` の図に色が残らず、塗りだけで形を見せる部品（`fork` の棒など）が地に溶けない（4.177.0）（FR-073, MD-092, DSP-275。判定は UT-835） **`Mono` で、サブグラフ・名前空間・入れ子を持つ状態の囲みの地と枠が、決めた灰色である**（4.187.0。BUG-127・BUG-131） **PlantUML のリンクの文字と、ガントの URL を付けた項目の名前が、地の上で読める**（4.331.0。BUG-241） **色を選んだ図で、囲みに塗りがあり、影が内側に透けない**（4.336.0。BUG-245） **`click` を付けたフローチャートの部品の文字が、付けない部品と同じ色で出る**（4.332.0。BUG-242） |
| 22 | **コメントの位置**（4.172.0） | 決めた文書で、控えた文字からいまの行を求めた結果が期待どおりになる（同じ文字が何度も出るもの・見つからないもの・閉じた折りたたみの中・生 HTML の偽の目印を含む）。**数式と図を描く前と後で変わらない**（FR-160, FR-161, MD-093。判定は UT-836） **図の表示のまま付けるコメントが、図のコードの最初の空でない行の番号と文字を控え、図のコードに付いたコメントが、図の表示では図に、コードの表示ではその行に付く**（4.187.0。FR-124, FR-160, FR-161） |
| 23 | **図とコードの切り替え**（`smoke.md`。4.187.0） | 描き終えた図（Mermaid / PlantUML / WaveDrom）を、本番の `codeview.js` でコードに切り替えると、原文の行がすべて見えて図が見えず、戻すと**同じ図の要素**（描き直していない）が見える。描き直しと `GitHub view` をまたいでも、決めたとおりの側が見える。生 HTML で偽装した図のブロックは切り替わらない（FR-124, FR-072, NFR-030, IMP-257。判定は UT-838） |
| 24 | **コメントの色とまとめ方**（4.187.0） | Go が書いて読み直した一覧で、まとめた●の色（未完了のうちいちばん重い色。すべて完了なら、その中でいちばん重い色。4.317.0）・数、`Done` と `Reopen` の後の色（4.317.0）、完了を隠したときに残るもの、`F8` / `Shift+F8` で移る順が、決めたとおりになる（FR-163, FR-164, IMP-282。判定は UT-839） |
| 25 | **検索のハイライト**（4.198.0） | 決めた 12 の検索で、一致した文字だけがハイライトされ、解くと元の HTML に戻る。`İ` の後ろの語がずれず、`Σ` を含む語がどれも見つかり、大きく出す絵文字をまたぐ語が 1 つのハイライトになる（FR-080, IMP-241。[BUG-137](../bugs/2026-12-27-bug-137-search-case-folding.md)。判定は UT-840） |
| 26 | **本文に重ねるボタンの非表示**（`smoke.md`。4.318.0） | 本番の `overlaybuttons.js` で消すと、コピー・図・画像・表のボタンが見えず、フォーカスも受け取らない。編集のボタンは器の右端に残り、並べ替えのボタンも残る。本文の要素の位置と高さは変わらず、戻すと元どおりになる。既定の表示と `GitHub view` の両方で見る（FR-127, IMP-274, DSP-136。判定は UT-841） |
| 27 | **画像のある文書の位置**（作った文書。4.325.0） | 本番の `renderDocument` で、遅れて届く画像・読めない画像・読み終えた画像のある文書を開くと、見出しは本文ペインの上端に、戻った位置は控えた値になる。画像が届く前にスクロールしたら引き戻さない。3 秒で待つのをやめる（FR-014, FR-051, IMP-220, IMP-228。判定は UT-842） |
| 28 | **図の中のリンクのフォーカスの枠**（`smoke.md`。4.326.0） | 本番の `linkring.js` を動かし、Mermaid と PlantUML の図のリンクへフォーカスを移すと、リンクを囲む青い 2px の四角が 1 つだけ出て、離れると消える。文字だけのリンクにも出る。図の PNG 保存に写らない（DSP-016, NFR-061, IMP-296。判定は UT-843） |
| 29 | **本文の置き場所**（4.329.0） | 本文ペインの幅を 3 とおりに変え、行番号とコメントペインを出す・出さないのどの組でも、本文の左右の端が決めた位置にあり、`#markdown` そのものの余白が 0 のままである（UI-050, UI-056, IMP-202。判定は UT-844） |
| 30 | **Front Matter の見た目**（`smoke.md`。4.335.0） | Front Matter の原文の字句の色と太さが、同じ原文を本文の YAML のコードブロックに入れたものと同じである。Light と Dark、既定の表示と `GitHub view` で見る。**表の行の番号が、値が入れ子の表の行でも、値の 1 行目の文字の高さにある**（4.337.0。BUG-246）（UI-056, UI-057, DSP-013, IMP-267。判定は UT-845） |

> [!IMPORTANT]
> **本テストは Chromium 系ブラウザでしか走らない**（BR-054 が候補をそう定めている。Windows は WebView2 と
> 同じエンジンである Edge を優先する）。**Linux で実行しても WebKitGTK は使われない。**
>
> **したがって、描画エンジン間の差（NFR-061）は本テストでは原理的に検出できない。**
> [BUG-008](../bugs/2026-09-06-bug-008-broken-image-alt-webkitgtk.md) と
> [BUG-009](../bugs/2026-09-06-bug-009-task-checkbox-size-webkitgtk.md) はどちらもこの範囲にあり、
> **本テストが緑であることは Linux の描画について何も述べていない。**
>
> **画像の検査（4）も同じ制約の下にある。** 見ているのは「**代替テキストを自前で描いているか**」であって、「Linux でも同じに見えるか」ではない。**修正が消えたら落ちるが、エンジン差は見えない。**
>
> **部品の寸法（BUG-009）と `index.html` の構造は、いまも対象ではない。**前者は画像比較が要り（40.3 で禁止）、後者は `scripts/domids` が別に受け持つ。
>
> **8〜12 と 14〜25 もクリックやキー入力をしない**（E2E-020）。本番のモジュールの関数を呼び、返った値を Go で判定するだけである。**ボタンを押したときの並べ替えや、編集モードでのクリック・編集欄・修飾の操作、`GitHub view` のボタンとキー（4.133.0）、図の見た目の枚と、コメントを付ける・読む・消す操作（4.172.0）、図とコードを切り替えるボタン・コメントの色と完了の操作・`F8`・表の拡大画面・ペインの下端に重ねるスクロールバー・新しいウィンドウ（4.187.0）は手動テスト（G1, G5, G6, G15, G16, G18, G20, G24〜G26）だけが見る。** **コピーボタンを押したときに何がコピーされるかは E2E-328 だけが見る**（偽装した図が描かれないことは、本番の `lazy.js` で描かせる描画スモークも見る。BR-054, UT-815）。

## 40.5 要求と E2E テストの対応

### E2E-030: 対応表 **MUST**

**すべての要求 ID について**、それを確かめる E2E テストの有無を示す。単体テストの対応表（[31 章 31.10](31-test-cases.md)）と対をなし、**両方を合わせて「要求が検証されているか」を追う。**

- 挙げるのは自動テスト（E2E-1xx）と手動テスト（E2E-2xx〜E2E-4xx）の**両方**である。
- **本表は各ケースの「関連要求」から作れる。** ケース側とここが食い違ったら、ケース側を正とする。**例外は `BR-043` の 1 行だけ**で、ここは実施ケースではなく運用ケース（E2E-205）を指す。
- E2E で確かめない要求には分類記号を付す。記号の意味は E2E-031 で定める。

| 要求 | E2E ケース | 備考 |
| --- | --- | --- |
| FR-010 | E2E-221, E2E-222, E2E-394, E2E-403, E2E-324, E2E-432 | フォルダが無い・リンクのフォルダでもダイアログが出ること（[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)）は E2E-324 の確認内容 5 と E2E-221 の確認内容 8（4.133.0）。**ダイアログを出せなかったときの知らせ（`dialog-failed`）は手で作れず、見ない**（コードを読んで確かめる。4.134.0） |
| FR-011 | E2E-223, E2E-224, E2E-225, E2E-373, E2E-394, E2E-403, E2E-432, E2E-431 |  |
| FR-012 | E2E-102, E2E-103, E2E-104, E2E-105, E2E-213, E2E-214, E2E-321, E2E-394, E2E-322, E2E-326, E2E-216 | 読む権限の無いファイルは E2E-326（4.134.0）、大きなファイルを渡した起動は E2E-322 の手順 14（4.134.0） |
| FR-013 | E2E-104, E2E-211, E2E-212, E2E-214 |  |
| FR-014 | E2E-226, E2E-236, E2E-322, E2E-324, E2E-342, E2E-354, E2E-362, E2E-381, E2E-383, E2E-384, E2E-385, E2E-386, E2E-388, E2E-391, E2E-394, E2E-403, E2E-425, E2E-249, E2E-234, E2E-432, E2E-243, E2E-465, E2E-467, E2E-264, E2E-268, E2E-356, E2E-358 | **更新のたびに、閉じたフォルダを開き直さないこと**は E2E-243 の手順 5〜8（4.172.0。[BUG-101](../bugs/2026-12-20-bug-101-tree-reopens-on-update.md)） 図の多い文書の `F5` の位置は E2E-226 の確認内容 6・7（4.187.0。BUG-124） |
| FR-015 | E2E-226, E2E-236, E2E-244, E2E-274, E2E-322, E2E-345, E2E-362, E2E-393, E2E-403, E2E-467, E2E-356 | 状態画面の間は画面の対象を読み直す（E2E-322。BUG-012） |
| FR-016 | E2E-322, E2E-395, E2E-423, E2E-267 | 状態画面の間のステータス領域のパスと、前の文書の監視（[BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md)）は E2E-322 の確認内容 4・5。確認画面を挟んでも求めた位置へ移ることは E2E-322 の確認内容 14〜17（4.133.0。確認画面で再読み込みしたときの 17 は 4.134.0）。**確認画面の間にほかの操作に失敗したときに位置を保つことは、見ない**（コードを読んで確かめる。4.134.0） |
| FR-020 | E2E-231 |  |
| FR-021 | E2E-237, E2E-323, E2E-385, E2E-402, E2E-403, E2E-467 |  |
| FR-022 | E2E-236, E2E-395, E2E-231, E2E-413 | 書き換えた埋め込み画像が `F5` で新しくなること（[BUG-026](../bugs/2026-11-08-bug-026-stale-embedded-image.md)）は E2E-236 の確認内容 10。WebView が画像を使い回すことは手動でしか見えない。大きさを持たない SVG が本文の幅いっぱいに出ること（[BUG-029](../bugs/2026-11-09-bug-029-svg-no-size-collapsed.md)）は E2E-236 の確認内容 13（描画スモークは画像を包まないため見えない） **生 HTML の画像の `%`・`px` の大きさと `<picture>`**は E2E-236 の手順 13〜16 と E2E-231 の手順 7（4.172.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。**TOML の Front Matter のある文書の画像**は E2E-413 の手順 12（4.172.0。[BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md)） |
| FR-023 | E2E-234, E2E-328, E2E-392 |  |
| FR-024 | E2E-239, E2E-240, E2E-328, E2E-334, E2E-391, E2E-422, E2E-441, E2E-453, E2E-455, E2E-355 |  |
| FR-025 | E2E-104, E2E-241, E2E-264, E2E-391, E2E-402, E2E-412, E2E-454 | 図ごとの切り分けと見出しは E2E-391 の確認内容 1・2（切り分けずに渡すと 2 つ目以降の図が黙って消える） |
| FR-026 | E2E-392, E2E-402, E2E-412, E2E-441, E2E-454, E2E-461 |  |
| FR-027 | E2E-104, E2E-264, E2E-273, E2E-341, E2E-381, E2E-393, E2E-394, E2E-395, E2E-441, E2E-461 | 固有の大きさを持たない SVG は E2E-393 の確認内容 8（W1 / L1）。画素数の多い画像は E2E-395 |
| FR-028 | E2E-274, E2E-311, E2E-314, E2E-315, E2E-411, E2E-412, E2E-266, E2E-313, E2E-273, E2E-441, E2E-461, E2E-413, E2E-356 | 番号とファイルの行の一致は、外部エディタの行番号と見比べる（E2E-412）。**W1 / L1 の両方**（NFR-061）。性能は E2E-412 の確認内容 8（W1。1 MB の文書）・9（L1）。Go の目印は UT-230。空行で分かれた生 HTML の表で番号が 1 つだけ出ることは E2E-412 の確認内容 2（4.119.0） **HTML コメントのすぐ後ろの表・リスト・引用の番号**は E2E-412 の手順 12（4.172.0。[BUG-098](../bugs/2026-12-20-bug-098-comment-line-number.md)）。`GitHub view` の間の Front Matter の番号は E2E-413 の確認内容 18（4.172.0） |
| FR-029 | E2E-274, E2E-311, E2E-314, E2E-413, E2E-414, E2E-231, E2E-266, E2E-313, E2E-412, E2E-441, E2E-442, E2E-254, E2E-357, E2E-471 | 表の形と値は GitHub と見比べる（E2E-413。TOML と別名の合成の差は受け入れた。MD-002）。読めないときと区切りの規則（[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md)）は E2E-414（4.119.0） |
| FR-030 | E2E-213, E2E-221, E2E-224, E2E-242, E2E-247, E2E-394, E2E-250, E2E-432, E2E-216, E2E-267 |  |
| FR-031 | E2E-241, E2E-248, E2E-394, E2E-249, E2E-432, E2E-213, E2E-264 | 大文字と小文字の違うパスで開いたときの強調（BUG-075）は E2E-213（引数）と E2E-264（リンク）。どちらも W1（4.144.0） |
| FR-032 | E2E-243, E2E-249, E2E-250 |  |
| FR-033 | E2E-234, E2E-242, E2E-247, E2E-403 |  |
| FR-034 | E2E-241, E2E-253 |  |
| FR-035 | E2E-244, E2E-247, E2E-248, E2E-249 |  |
| FR-036 | E2E-247, E2E-248, E2E-313, E2E-250, E2E-267 | ツリーで選んだファイルをエディタで開くこと（画面の文書と取り違えない）は E2E-247 の確認内容 4。**フィルターの枚にフォーカスがあるまま右クリックの `Open` で開いたときのフォーカス**は E2E-248 の確認内容 16（4.110.0）。**絶対パスと相対パスのコピー**（相対パスの起点がツリールートであること・OS の区切り文字・末尾に区切り文字を付けないこと・ツリールートの名前の行に相対パスが無いこと）は確認内容 7〜10（4.103.0） |
| FR-037 | E2E-241, E2E-248, E2E-311, E2E-313, E2E-314, E2E-315, E2E-327, E2E-394, E2E-249 | 保存は E2E-311、v1.1.0 までの設定ファイルは E2E-314、多重起動は E2E-315。開く操作に効かないことは E2E-394 |
| FR-038 | E2E-249, E2E-311, E2E-313, E2E-314, E2E-315, E2E-241 | 並びは `scripts/gentestdata` が作る日時で見る（E2E-249。`testdata/e2e/generated/sort/`）。項目のツールチップの 2 行は W1 / L1。設定は E2E-311 / E2E-313 / E2E-314 / E2E-315（4.119.0） |
| FR-039 | E2E-250, E2E-274, E2E-213 | ボタン・`Alt+↑`・開いたままの項目・強調・根・読めない親は E2E-250（W1 / L1）。右クリックの `Set parent as tree root` も同じ処理であり、E2E-247 の手順 17 が見る（4.133.0）。元のツリールートが一覧に出ないときは E2E-250 の確認内容 28・29（4.134.0） |
| FR-040 | E2E-251, E2E-391, E2E-392, E2E-393, E2E-214, E2E-322, E2E-432 |  |
| FR-041 | E2E-252, E2E-327, E2E-391, E2E-226, E2E-254, E2E-251 | 生 HTML で書いた見出しへ移ることは E2E-251 の確認内容 6（4.328.0）。押した後の `PageDown` は E2E-252 の確認内容 5（4.334.0。BUG-243） |
| FR-042 | E2E-253, E2E-251 | 生 HTML で書いた見出しの強調は E2E-251 の確認内容 6（4.328.0）。一気のスクロール（[BUG-061](../bugs/2026-12-13-bug-061-outline-highlight-stuck.md)）は E2E-253 の確認内容 8・11（4.133.0） |
| FR-043 | E2E-251 |  |
| FR-050 | E2E-234, E2E-261, E2E-263, E2E-264, E2E-327, E2E-384, E2E-392, E2E-394, E2E-401, E2E-403, E2E-322, E2E-432, E2E-267, E2E-358, E2E-231 | 図の中のリンクは E2E-234（BUG-015）。中ボタンでは何もしないことは E2E-264 の確認内容 5（BUG-016）。既定のアプリケーションで開けなかったときの表示（[BUG-013](../bugs/2026-09-14-bug-013-link-open-failure-state-screen.md)）は E2E-264 の確認内容 4（L1 だけで作れる。4.79.0 で開けないファイル `notes.txt` へのリンクに改めた） **図の多い文書の見出しへ移った後に、図を描き終えてもずれないこと**は E2E-264 の確認内容 18〜20（4.187.0。BUG-124） **`GitHub view` で文字だけになるリンクを押しても何も起きないこと**は E2E-231 の確認内容 83（4.250.0） |
| FR-051 | E2E-234, E2E-262, E2E-264, E2E-266, E2E-322, E2E-345, E2E-381, E2E-394, E2E-395, E2E-403, E2E-467, E2E-356 | ボタンとサイドボタンは E2E-266。開けなかった項目を取り除くこと（[BUG-023](../bugs/2026-11-08-bug-023-history-step-on-open-failure.md)）は E2E-262、状態画面を積むこと（[BUG-024](../bugs/2026-11-08-bug-024-state-screen-not-in-history.md)）は E2E-322 |
| FR-052 | E2E-247, E2E-248, E2E-265, E2E-394, E2E-224, E2E-250, E2E-267 | ツリールートを変えた後の強調とパス（[BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md)）は E2E-224・E2E-247・E2E-250 で、別々の番号で見る（4.133.0） |
| FR-053 | E2E-264, E2E-394 | 画像へのリンクを MarkView で開くこと（4.73.0。4.72.0 までは既定の画像ビューアだった）は E2E-264 の確認内容 2 |
| FR-054 | E2E-103, E2E-104, E2E-216, E2E-247, E2E-267, E2E-268, E2E-315, E2E-372 | ツリーから開く・引き継ぐもの・出ない所は E2E-267、リンクから開くこと・位置のずらし方・元のウィンドウとの関係は E2E-268、オプションを打った起動は E2E-216（4.187.0）。`--help` と起動して落ちないことは自動（E2E-103・E2E-104） |
| FR-060 | E2E-231, E2E-232, E2E-291, E2E-292, E2E-328, E2E-391, E2E-392, E2E-413, E2E-432, E2E-453, E2E-359 |  |
| FR-061 | E2E-240, E2E-291, E2E-328, E2E-391, E2E-392, E2E-453, E2E-355 | 描けなかった PlantUML のブロックのコピーが元のソースであることは E2E-240 の確認内容 6（4.105.0） |
| FR-062 | E2E-293, E2E-371, E2E-411, E2E-274, E2E-341, E2E-353, E2E-373, E2E-462, E2E-355, E2E-358 | `Ctrl+A` の範囲（[BUG-065](../bugs/2026-12-13-bug-065-select-all-key-whole-page.md)）は、本文が E2E-371、ツリーにフォーカスがあるときが E2E-274、ライセンス欄が E2E-373、何も選ばない所が E2E-341 と E2E-353（4.133.0） |
| FR-063 | E2E-247, E2E-327, E2E-353, E2E-371, E2E-372, E2E-373, E2E-384, E2E-388, E2E-401, E2E-404, E2E-405, E2E-461, E2E-462, E2E-463, E2E-264, E2E-267, E2E-358 | `Copy` が `Ctrl+C` と同じ書式で入ることは E2E-371 を W1 / L1 で見る |
| FR-070 | E2E-281, E2E-311, E2E-315, E2E-391, E2E-392, E2E-405, E2E-412, E2E-425, E2E-431, E2E-441, E2E-452, E2E-356, E2E-469 | 選んだテーマが、テーマ以外の設定の変更（E2E-311）と、テーマに触れていないウィンドウの終了（E2E-315）で消えないこと（BUG-031。4.97.0） |
| FR-071 | E2E-282 |  |
| FR-072 | E2E-231, E2E-232, E2E-233, E2E-234, E2E-235, E2E-266, E2E-274, E2E-283, E2E-311, E2E-313, E2E-314, E2E-315, E2E-432, E2E-441, E2E-442, E2E-413, E2E-451, E2E-461, E2E-467, E2E-454, E2E-254, E2E-356, E2E-357, E2E-472 | 切り替えと変わるものは E2E-441、入れている間の操作と保つものは E2E-442。**GitHub と同じ見た目かは E2E-231〜E2E-235**（W1 / L1）。設定は E2E-311 / E2E-313〜E2E-315。**1 MB の文書での時間は E2E-441 の確認内容 25**（4.133.0） |
| FR-073 | E2E-266, E2E-311, E2E-313, E2E-314, E2E-315, E2E-451, E2E-452, E2E-453, E2E-454, E2E-455, E2E-356 | 枚の操作は E2E-451、見た目と色は E2E-452（**W1 で 5 色 × Light / Dark の 10 通り、L1 で 2 色**。利用者の判断）、図が自分で指定した見た目は E2E-453、ほかの機能との関係は E2E-454、保存は E2E-311・E2E-313〜E2E-315（4.172.0）。**色の値は、描画スモーク（E2E-109 の 21）が毎回見る** |
| FR-080 | E2E-271, E2E-272, E2E-327, E2E-361, E2E-373, E2E-388, E2E-391, E2E-393, E2E-411, E2E-413, E2E-274, E2E-442, E2E-454, E2E-461, E2E-463, E2E-356 | **検索の `Enter` を入力欄と本文ペインに限ること**は E2E-271 の確認内容 20、大文字小文字を区別しないことは確認内容 22（4.198.0。文字ごとの確かめは描画スモーク。E2E-109 の 25）、Front Matter を探すこと・行番号を探さないことは E2E-413 の確認内容 1・2 と E2E-411 の確認内容 5（4.119.0）。 |
| FR-081 | E2E-273, E2E-352, E2E-353, E2E-412, E2E-441, E2E-462, E2E-358, E2E-468 | 読んでいた所が動かないことは E2E-273 の確認内容 10〜13（4.133.0） **状態画面の文字にも倍率が効くこと**は E2E-273 の手順 11〜13（4.172.0。[BUG-102](../bugs/2026-12-20-bug-102-state-screen-zoom.md)） 押した回数を落とさないことは E2E-273 の確認内容 21・22、L1 で止まらないことは E2E-468 の確認内容 13・14（4.187.0。BUG-123）、約 1 MB の文書での秒数は確認内容 7（4.327.0。BUG-239） |
| FR-090 | E2E-327, E2E-341, E2E-342, E2E-345, E2E-391, E2E-393, E2E-395, E2E-432 |  |
| FR-091 | E2E-247, E2E-341, E2E-342, E2E-343 |  |
| FR-100 | E2E-301 |  |
| FR-101 | E2E-302 |  |
| FR-110 | E2E-221, E2E-225, E2E-240, E2E-247, E2E-262, E2E-264, E2E-321, E2E-324, E2E-326, E2E-327, E2E-344, E2E-354, E2E-386, E2E-391, E2E-392, E2E-394, E2E-402, E2E-403, E2E-404, E2E-405, E2E-424, E2E-250, E2E-431, E2E-455, E2E-466, E2E-467, E2E-267, E2E-470, E2E-471 | **コメントを書けない文書の警告と、編集モードでないときの警告の文**は E2E-466・E2E-467（4.172.0） |
| FR-111 | E2E-105, E2E-323, E2E-395 |  |
| FR-120 | E2E-236, E2E-328, E2E-351, E2E-391, E2E-392, E2E-393, E2E-422, E2E-421, E2E-433, E2E-355, E2E-359 | 低い画像のボタンの置き場所は E2E-236 の確認内容 26・27（4.175.0。[BUG-110](../bugs/2026-12-20-bug-110-image-buttons-table-scrollbar.md)） |
| FR-121 | E2E-283, E2E-352, E2E-388, E2E-391, E2E-393, E2E-433, E2E-442, E2E-454, E2E-254, E2E-356 |  |
| FR-122 | E2E-234, E2E-239, E2E-248, E2E-327, E2E-353, E2E-354, E2E-391, E2E-392, E2E-393, E2E-401, E2E-412, E2E-425, E2E-433, E2E-451, E2E-454, E2E-357, E2E-358 | SVG の輪郭がぼやけないことは E2E-353 を W1 / L1 で目で見る（NFR-061）。上限のすぐ下の巨大な PlantUML の図（高さ 8〜9 万 px）を拡大画面で開けることは E2E-239 の確認内容 10（W1 / L1。4.105.0） |
| FR-123 | E2E-311, E2E-313, E2E-314, E2E-351, E2E-421, E2E-422, E2E-423, E2E-424, E2E-425, E2E-328, E2E-353, E2E-433, E2E-442, E2E-454 | 保存した PNG は、MarkView で画像ファイルとして開いて大きさと透明を確かめる（G22）。**上限の値を測って変えたら、E2E-423 の確認内容と `testdata/e2e/generated/edit/png-large.md` を直す**（IMP-185）。同じ文書の再描画で状態画面へ移ったときの取りやめは手で作れず、見ない（E2E-423 の IMPORTANT。4.119.0）。リンクのフォルダの文書で保存ダイアログが出ること（BUG-067）は E2E-424 の確認内容 8（4.134.0） |
| FR-124 | E2E-351, E2E-355, E2E-356, E2E-472 | 切り替えは E2E-355、描き直し・`GitHub view`・検索をまたぐことは E2E-356、ボタンの並びは E2E-351、コメントは E2E-472（4.187.0）。同じ図の要素が戻ることは描画スモーク（E2E-109 の 23）も見る。**切り替えで検索が閉じることは E2E-356 だけが見る** |
| FR-125 | E2E-254, E2E-352 | E2E-254（W1 / L1。4.187.0）。原寸表示の図は E2E-352 の確認内容 2・7。**OS のスクロールバーが消える L1 では、同じ見え方かを必ず見る** |
| FR-126 | E2E-357, E2E-358, E2E-359 | ボタンの出る条件・固定・スクロールバーは E2E-357、開いている間にできること・できないことと 3,000 行の表の待ち時間は E2E-358（4.187.0） |
| FR-127 | E2E-359, E2E-266, E2E-274, E2E-313, E2E-314 | 消えるボタンと残るボタン、設定が残ることは E2E-359（W1 / L1。4.318.0）。キーは E2E-274、ツールバーに収まることは E2E-266、設定ファイルは E2E-313・E2E-314。本文の位置が変わらないことは描画スモーク（E2E-109 の 26）も見る |
| FR-130 | E2E-283, E2E-361, E2E-362, E2E-384, E2E-388, E2E-403, E2E-411, E2E-412, E2E-413, E2E-231, E2E-441, E2E-442, E2E-454, E2E-461, E2E-357, E2E-358 | 降順で空のセルを末尾に置くことは E2E-361 だけが見る（比較の関数は描画スモーク。UT-814） |
| FR-140 | E2E-247, E2E-266, E2E-274, E2E-283, E2E-313, E2E-324, E2E-342, E2E-345, E2E-381, E2E-384, E2E-387, E2E-388, E2E-393, E2E-395, E2E-401, E2E-403, E2E-411, E2E-413, E2E-425, E2E-250, E2E-442, E2E-454, E2E-462, E2E-463, E2E-467, E2E-267, E2E-358, E2E-471 |  |
| FR-141 | E2E-382, E2E-383, E2E-385, E2E-403, E2E-442, E2E-243, E2E-463, E2E-268 | 続けてクリックしても戻されないこと（E2E-383 の確認内容 5）は、書き込みの直後の鍵の引き継ぎ（`desktop`）を見る唯一の手段 |
| FR-142 | E2E-382, E2E-384, E2E-385, E2E-386, E2E-403, E2E-413, E2E-442, E2E-267, E2E-358 | 脚注の中の表（[BUG-027](../bugs/2026-11-08-bug-027-footnote-edit-ref-order.md)）は E2E-384 の確認内容 20。フォーカスが外れても開いたままであること（4.73.0）は E2E-384 の確認内容 4 |
| FR-143 | E2E-383, E2E-385, E2E-386, E2E-402, E2E-404, E2E-405, E2E-433, E2E-463, E2E-464, E2E-465, E2E-466, E2E-467, E2E-268, E2E-470, E2E-472 | **1 バイトも変えないこと**はバイト単位の比較で見る（E2E-385）。**外部で変更された後に書き込まないこと**は E2E-386 |
| FR-144 | E2E-313, E2E-386, E2E-387, E2E-401, E2E-402, E2E-403, E2E-404, E2E-405, E2E-274, E2E-433, E2E-463, E2E-466, E2E-470, E2E-472 | 3 つの入力欄の `Ctrl+Z`（[BUG-050](../bugs/2026-12-13-bug-050-input-undo-webkitgtk.md)）は E2E-387 の確認内容 4・9・10・12 と E2E-274 の確認内容 8・9・16（L1 で必ず見る。4.133.0） **コメントの操作の取り消しと、編集モードを終えたときに残る範囲**は E2E-463（4.172.0） |
| FR-145 | E2E-328, E2E-382, E2E-386, E2E-401, E2E-402, E2E-403, E2E-413, E2E-425, E2E-387, E2E-433, E2E-442, E2E-454, E2E-464, E2E-467, E2E-356 | `Tab` / `Shift+Tab` / `Ctrl+Enter` を WebView が横取りしないことは E2E-401 の確認内容 4・5 を W1 / L1 で見る |
| FR-146 | E2E-328, E2E-403, E2E-404, E2E-405, E2E-442 | 見える文字の数え方が WebKitGTK でも Go 側と一致することは E2E-404 の確認内容 16 だけが見る（描画スモークは Chromium だけ。BR-054） 3 回クリックの選択は E2E-404 の確認内容 22〜25（4.187.0。BUG-125） |
| FR-147 | E2E-231, E2E-281, E2E-327, E2E-328, E2E-405, E2E-425, E2E-441, E2E-442 | Dark で Dark の色に描くことは E2E-405 の確認内容 9 と E2E-281（W1 / L1）。GitHub で色が付かないこと（1.3.3）は E2E-231 の確認内容 17 |
| FR-150 | E2E-281, E2E-292, E2E-325, E2E-328, E2E-412, E2E-431, E2E-433, E2E-441, E2E-355 | 描けること・描けない理由の 3 つ（読めない・種類が分からない・大きすぎる）・**原文が実行されないこと**は E2E-431、原寸表示・拡大画面・PNG 保存・書き換えは E2E-433、コピーは E2E-292（4.133.0）。**4 つ目の理由（描く途中の失敗・資産を読み込めない）は手で作れず、見ない**（4.134.0） |
| FR-151 | E2E-104, E2E-241, E2E-248, E2E-412, E2E-432, E2E-433, E2E-454 | E2E-432。起動して落ちないことは E2E-104 のケース 9、ツリーは E2E-241、書き換えは E2E-433（4.133.0） |
| FR-160 | E2E-266, E2E-274, E2E-311, E2E-313, E2E-314, E2E-315, E2E-461, E2E-462, E2E-463, E2E-465, E2E-467, E2E-468, E2E-254, E2E-469, E2E-471, E2E-472 | 出す・読むは E2E-461、ほかのエディタで直した後の位置は E2E-465、大きな文書は E2E-468、設定の保存は E2E-311・E2E-313〜E2E-315（4.172.0）。位置を求める規則は描画スモーク（E2E-109 の 22）も見る 図のコードに付いたものは E2E-472（4.187.0） |
| FR-161 | E2E-327, E2E-462, E2E-463, E2E-464, E2E-465, E2E-467, E2E-468, E2E-470, E2E-472 | 付けるは E2E-462、直す・消す・戻すは E2E-463、**ファイルに書かれる中身はバイト単位で E2E-464**（W1 だけ。利用者の判断）、書けないときと入力欄が開いている間は E2E-467（4.172.0） |
| FR-162 | E2E-466, E2E-468, E2E-467, E2E-470 | E2E-466（4.172.0。コメントが 400 個ある文書は E2E-468） |
| FR-163 | E2E-461, E2E-462, E2E-463, E2E-464, E2E-466, E2E-467, E2E-468, E2E-469, E2E-470, E2E-471, E2E-472, E2E-313, E2E-314 | 見分けは E2E-469、付ける・替える・片付けると、ファイルに書かれる中身と、`Turn gray when done` は E2E-470（4.187.0。灰と設定は 4.317.0）。まとめ直しで色を書き足すことは E2E-466 の確認内容 5・16。まとめた●の色と数は描画スモーク（E2E-109 の 24）も見る |
| FR-164 | E2E-274, E2E-466, E2E-467, E2E-468, E2E-469, E2E-471, E2E-472 | E2E-471（4.187.0）。数の表示は E2E-469、400 個ある文書での速さは E2E-468 の確認内容 12。移る順は描画スモーク（E2E-109 の 24）も見る |
| UI-010 | E2E-241, E2E-234 |  |
| UI-011 | E2E-312, E2E-216, E2E-268 | 小さな画面に収めることは手順 7〜9、Linux で「元に戻す」と縮めた大きさに戻ることは手順 10（4.134.0。[BUG-049](../bugs/2026-12-13-bug-049-window-size-mutter-auto-maximize.md)） |
| UI-012 | E2E-234 | 表示スケール 175 % で、Mermaid の図の文字が切れないこと（W1。確認内容 15。4.159.0。BUG-083）と、見出しへ移った後に文書を開けること（確認内容 23。4.197.0。BUG-136）。アイコンや境界線がぼやけないことは、そのとき一緒に目視する |
| UI-013 | E2E-211, E2E-213, E2E-214, E2E-264, E2E-393, E2E-394, E2E-432 |  |
| UI-020 | E2E-221, E2E-241, E2E-266, E2E-341, E2E-381, E2E-404, E2E-405, E2E-411, E2E-413, E2E-441, E2E-451, E2E-461, E2E-359 | L1 の最小の幅で `?` が欠けないことは E2E-266 の確認内容 15（4.187.0。BUG-119） |
| UI-021 | E2E-241, E2E-262, E2E-266, E2E-341, E2E-345, E2E-381, E2E-393, E2E-395, E2E-404, E2E-405, E2E-411, E2E-413, E2E-441, E2E-442, E2E-451, E2E-461, E2E-462, E2E-469, E2E-359, E2E-239 | キーボードだけでの修飾は E2E-404 の確認内容 17・20・21 と E2E-405 の確認内容 11。**L1 では、途中でファイルツリー（E2E-404）と見出しのアンカー（E2E-405）を通っても選択が戻ること**を見る（4.134.0。利用者の判断） |
| UI-022 | — (VISUAL) |  |
| UI-023 | — (VISUAL) |  |
| UI-024 | E2E-103, E2E-221, E2E-247, E2E-248, E2E-266, E2E-321, E2E-327, E2E-351, E2E-353, E2E-361, E2E-371, E2E-381, E2E-401, E2E-404, E2E-249, E2E-411, E2E-413, E2E-414, E2E-421, E2E-250, E2E-431, E2E-441, E2E-451, E2E-461, E2E-216, E2E-267, E2E-355, E2E-357, E2E-469, E2E-359 |  |
| UI-025 | E2E-301, E2E-332 |  |
| UI-026 | E2E-246, E2E-411, E2E-250 | 隠れるときのフォーカスは E2E-246 の確認内容 6（4.133.0） |
| UI-027 | E2E-231, E2E-441, E2E-442, E2E-359 | ボタンの出し方・読んでいた所が動かないこと・本文のほかが変わらないことは E2E-441（4.133.0） |
| UI-028 | E2E-327, E2E-451, E2E-454, E2E-461 | 4.172.0 |
| UI-030 | E2E-241, E2E-245, E2E-248, E2E-327, E2E-249, E2E-247, E2E-250, E2E-432 |  |
| UI-031 | E2E-242, E2E-247, E2E-250 |  |
| UI-032 | E2E-247, E2E-248, E2E-425, E2E-249, E2E-250, E2E-267 | 枚にフォーカスがあるまま `Open` で開いたときは本文ペインへ（E2E-248 の確認内容 16。4.110.0） `Shift+F10` で、枠のある項目のメニューが出ることは E2E-247 の確認内容 31〜33（4.187.0。BUG-122） |
| UI-033 | E2E-248, E2E-327, E2E-249, E2E-425, E2E-451 |  |
| UI-034 | E2E-241, E2E-249, E2E-425, E2E-327, E2E-451 | 並べ替えの枚とボタンのツールチップは E2E-249、ツリーの見出しの行は E2E-241、他の枚との関係は E2E-425（4.119.0） |
| UI-035 | E2E-241, E2E-250 | E2E-250。見出しの行の並びは E2E-241（4.133.0） |
| UI-040 | E2E-251, E2E-253 |  |
| UI-041 | E2E-241 |  |
| UI-050 | E2E-231, E2E-273, E2E-352, E2E-252, E2E-461, E2E-236, E2E-254 | 広くて低い画像で本文が横に動かないことは E2E-236 の確認内容 26（4.175.0。[BUG-105](../bugs/2026-12-20-bug-105-image-buttons-horizontal-scroll-webkitgtk.md)） |
| UI-051 | E2E-242, E2E-248, E2E-253, E2E-383, E2E-384, E2E-421, E2E-423, E2E-425, E2E-249, E2E-246, E2E-442, E2E-451, E2E-461, E2E-463, E2E-466, E2E-267, E2E-471, E2E-252, E2E-109 | ペインを隠す前のフォーカスは E2E-253 の確認内容 12 と E2E-246 の確認内容 6（4.133.0） |
| UI-052 | E2E-214, E2E-248, E2E-322, E2E-327, E2E-395, E2E-411, E2E-442, E2E-273, E2E-461 | **状態画面の文字の倍率と、大きくしたときのスクロール**は E2E-273（4.172.0。BUG-102） |
| UI-053 | E2E-351, E2E-382, E2E-393, E2E-401, E2E-421, E2E-433, E2E-441, E2E-254, E2E-355, E2E-357, E2E-359 |  |
| UI-054 | E2E-361 |  |
| UI-055 | E2E-327, E2E-381, E2E-382, E2E-384, E2E-401, E2E-403, E2E-425, E2E-442, E2E-462, E2E-467 |  |
| UI-056 | E2E-411, E2E-412, E2E-232 | 列の位置と本文の両立（最小の幅を含む）は E2E-411、行の高さへのそろい方と置き直しは E2E-412（4.119.0） |
| UI-057 | E2E-413, E2E-414 | 表と原文の見た目は E2E-413、読めないときの理由の文言は E2E-414（4.119.0） |
| UI-058 | E2E-421, E2E-422, E2E-423, E2E-425, E2E-327, E2E-442, E2E-451, E2E-454 | 枚の中身・初めの値・フォーカスは E2E-421、作れない大きさと保存の途中は E2E-423、拡大画面から開いた枚と他の枚との関係は E2E-425（4.119.0） |
| UI-059 | E2E-327, E2E-461, E2E-462, E2E-463, E2E-465, E2E-466, E2E-467, E2E-469, E2E-470, E2E-471, E2E-472 | 4.172.0 |
| UI-060 | E2E-239, E2E-240, E2E-264, E2E-265, E2E-273, E2E-321, E2E-322, E2E-327, E2E-393, E2E-394, E2E-395, E2E-403, E2E-421, E2E-423, E2E-424, E2E-224, E2E-225, E2E-238, E2E-250, E2E-432, E2E-433, E2E-462, E2E-463, E2E-466, E2E-467, E2E-216, E2E-267, E2E-470, E2E-471 |  |
| UI-070 | E2E-223, E2E-225, E2E-327 |  |
| UI-080 | E2E-271, E2E-461 |  |
| UI-085 | E2E-266, E2E-327, E2E-371, E2E-372, E2E-373, E2E-404, E2E-405, E2E-425, E2E-442, E2E-451, E2E-462, E2E-463, E2E-466, E2E-267, E2E-358, E2E-470 |  |
| UI-100 | E2E-301, E2E-327, E2E-373, E2E-425, E2E-274, E2E-442, E2E-451 |  |
| UI-101 | E2E-302, E2E-373 |  |
| UI-102 | E2E-301 |  |
| UI-103 | E2E-247, E2E-327, E2E-341, E2E-342, E2E-343, E2E-425, E2E-274, E2E-451 |  |
| UI-104 | E2E-234, E2E-266, E2E-353, E2E-354, E2E-393, E2E-425, E2E-442, E2E-454, E2E-357, E2E-358 | 拡大画面の中の図のリンクは E2E-234 |
| UI-090 | E2E-215, E2E-222, E2E-242, E2E-248, E2E-266, E2E-274, E2E-353, E2E-354, E2E-373, E2E-381, E2E-384, E2E-387, E2E-401, E2E-403, E2E-404, E2E-249, E2E-271, E2E-411, E2E-413, E2E-423, E2E-425, E2E-250, E2E-341, E2E-441, E2E-442, E2E-451, E2E-461, E2E-462, E2E-463, E2E-466, E2E-467, E2E-355, E2E-358, E2E-470, E2E-471, E2E-359 |  |
| UI-105 | E2E-281, E2E-283, E2E-405, E2E-249, E2E-412, E2E-413, E2E-425, E2E-225, E2E-441, E2E-452, E2E-356, E2E-358, E2E-382, E2E-383, E2E-469 |  |
| UI-110 | E2E-311, E2E-312, E2E-313, E2E-413, E2E-421, E2E-411, E2E-442, E2E-451, E2E-315, E2E-470, E2E-359 |  |
| UI-111 | E2E-273, E2E-312, E2E-313, E2E-315, E2E-381, E2E-421, E2E-267, E2E-356, E2E-358, E2E-470 |  |
| UI-112 | E2E-313, E2E-315 |  |
| UI-113 | E2E-314, E2E-312 | 最小より少し小さい大きさを捨てないことは E2E-312 の確認内容 11（L1。4.187.0。BUG-119） |
| UI-114 | E2E-215, E2E-245, E2E-311, E2E-421 |  |
| UI-115 | E2E-273, E2E-311, E2E-312, E2E-315, E2E-386, E2E-268 | 変えた項目だけを書くことは E2E-315 の確認内容 7（BUG-031。4.97.0） |
| UI-116 | E2E-342, E2E-343, E2E-344 |  |
| MD-001 | E2E-231 |  |
| MD-002 | E2E-231, E2E-233, E2E-234, E2E-236, E2E-413, E2E-232 | E2E-234 は Mermaid の図の見た目だけを GitHub と見比べる（MD-080）。E2E-236 は生 HTML の `<p align="center">` の中の画像が GitHub と同じく中央に寄ることを見る（確認内容 14。[BUG-041](../bugs/2026-11-30-bug-041-raw-html-align.md)。4.105.0） **E2E-413 は Front Matter の表を GitHub と見比べる**（TOML・別名の合成・時差の無い日時の差は受け入れた。4.119.0）。 |
| MD-003 | E2E-231, E2E-232, E2E-233, E2E-234, E2E-235, E2E-413, E2E-441 | 1 つ目の表（既定の表示の決めた違い）は E2E-231 の確認内容 29〜32 と E2E-232〜E2E-234、2 つ目の表（受け入れた違い）は E2E-231 の確認内容 19 と E2E-413 の確認内容 12（4.133.0） |
| MD-010 | E2E-237 |  |
| MD-011 | E2E-231 |  |
| MD-020 | E2E-231 |  |
| MD-021 | E2E-263, E2E-327 | **GitHub と同じアンカーになることは単体テスト（UT-202）と `scripts/ghcompare`（BR-055）が見る。** E2E-263 の手順 6 は、珍しい文字のアンカーへもリンクで移れることを、手順 7 は、生 HTML の見出しへも移れることを見る（4.199.0・4.200.0） |
| MD-022 | E2E-231, E2E-383, E2E-232, E2E-412 | 読み取り専用の塗りが灰色であること（[BUG-046](../bugs/2026-12-13-bug-046-task-checkbox-disabled-color.md)）は E2E-231 の確認内容 18（W1 / L1）（4.133.0）。見出しの行だけの表の後ろの行間は同じケースの確認内容 101（4.289.0。BUG-214）。図から始まる項目の黒丸の高さは E2E-412 の確認内容 31（4.340.0。BUG-249） |
| MD-023 | E2E-231 | 脚注の区切り線の間隔は E2E-231 の確認内容 62（4.187.0。BUG-116） |
| MD-024 | E2E-231, E2E-254, E2E-357 | 列の数が合わない表は E2E-231 の手順 2 と確認内容 95（4.276.0。BUG-202）。表のすぐ次の番号の項目は同じケースの確認内容 96（4.277.0。BUG-203）。項目のすぐ次の表と、引用の中の表は同じケースの確認内容 99（4.287.0。BUG-212）。引用の中の表のすぐ次の、`>` の無い行は同じケースの確認内容 100（4.288.0。BUG-213） |
| MD-025 | E2E-231 |  |
| MD-026 | E2E-231, E2E-271, E2E-388, E2E-412, E2E-461, E2E-469, E2E-471 | 折りたたみの中への検索と移動（E2E-271）。はじめから開いているものの引き継ぎ（E2E-388。4.157.0） |
| MD-030 | E2E-232 |  |
| MD-031 | E2E-232 |  |
| MD-032 | E2E-232 |  |
| MD-033 | E2E-231 |  |
| MD-040 | E2E-233, E2E-412 | Alert の箱の終わり（[BUG-189](../bugs/2026-12-29-bug-189-alert-box-end.md)）は E2E-233 の確認内容 17・18（4.261.0）、入れ子の引用（[BUG-025](../bugs/2026-11-08-bug-025-nested-alerts.md)）は E2E-233 の確認内容 5（GitHub と見比べる）、種別の行の書き方（[BUG-160](../bugs/2026-12-28-bug-160-alert-marker-line-end.md)）は確認内容 10・11、種別の後ろの空白（[BUG-227](../bugs/2026-12-30-bug-227-alert-space-before-block-tag.md)）は確認内容 19、HTML の要素の中の引用（[BUG-175](../bugs/2026-12-29-bug-175-alert-inside-html-element.md)）は確認内容 12・13、リストの項目の中の表のセルのもの（[BUG-224](../bugs/2026-12-30-bug-224-alert-in-list-item-table-cell.md)）は確認内容 14、本文の無いもの（[BUG-176](../bugs/2026-12-29-bug-176-alert-without-body.md)）は確認内容 15・16 |
| MD-050 | E2E-231, E2E-327 | 書き手が同じ `class` を書いたものは E2E-231 の確認内容 86（4.251.0。[BUG-179](../bugs/2026-12-29-bug-179-author-footnote-class.md)） |
| MD-051 | E2E-231 | GitHub が大きく出す絵文字は E2E-231 の確認内容 59〜61（4.187.0。BUG-115） `<tt>` の中の絵文字の名前は確認内容 98（4.279.0。[BUG-205](../bugs/2026-12-30-bug-205-tt-tag.md)）。文字で出すタグの前後のショートコードは確認内容 103（4.292.0。[BUG-217](../bugs/2026-12-30-bug-217-shortcode-in-escaped-tag.md)） |
| MD-060 | E2E-235 | Alert の中の、式だけの段落（[BUG-188](../bugs/2026-12-29-bug-188-display-math-in-alert.md)）は確認内容 23（4.260.0）。間にタグの切れ目がある `$…$` は確認内容 24（4.291.0。BUG-216）。数式の中の空きは確認内容 25（4.305.0。BUG-225） |
| MD-061 | — (INTERNAL) |  |
| MD-070 | E2E-261, E2E-372, E2E-413, E2E-264, E2E-231 | **`GitHub view` の TOML の本文の URL の範囲**は E2E-413 の手順 12（4.172.0。[BUG-099](../bugs/2026-12-20-bug-099-toml-body-url-range.md)） **行き先が空のリンクと、文書の先頭へのリンク**は E2E-264 の手順 11・12（4.175.0。[BUG-106](../bugs/2026-12-20-bug-106-empty-link-destination.md)） **`GitHub view` で文字だけになるリンク**は E2E-231 の手順 12（4.250.0。[BUG-178](../bugs/2026-12-29-bug-178-colon-in-link-target.md)） |
| MD-071 | E2E-236, E2E-351, E2E-231 | 画像だけの行が 1 枚ずつ段落になることは E2E-231 の確認内容 58（4.181.0。[BUG-113](../bugs/2026-12-20-bug-113-image-only-line.md)） |
| MD-072 | E2E-231, E2E-236, E2E-281, E2E-327, E2E-328, E2E-361, E2E-372, E2E-382, E2E-383, E2E-404, E2E-405, E2E-357 | 生 HTML の画像の相対パス（[BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md)）と `align`（[BUG-041](../bugs/2026-11-30-bug-041-raw-html-align.md)）は E2E-236 の確認内容 14（4.105.0）。表の属性と大文字の `align` は E2E-231 の確認内容 26・27・34・37（4.133.0。37 の画像は 4.134.0） **`img` の大きさと `<picture>`**は E2E-231 の手順 7 と E2E-236 の手順 13〜16（4.172.0。BUG-100）。リストや引用のすぐ次の、タグだけの行は E2E-231 の手順 8（4.249.0。[BUG-177](../bugs/2026-12-29-bug-177-tag-line-after-list-or-quote.md)）。表のすぐ次も同じ（4.268.0。[BUG-195](../bugs/2026-12-29-bug-195-tag-line-after-table.md)）。段落の外の `</style>` だけの行も同じ（4.269.0。[BUG-196](../bugs/2026-12-29-bug-196-raw-close-tag-line.md)）。`<style/>` だけの行も同じ（4.278.0。[BUG-204](../bugs/2026-12-30-bug-204-self-closed-raw-tag.md)）。`<section>` も同じ（4.270.0。[BUG-197](../bugs/2026-12-30-bug-197-section-tag.md)） `<tt>` は E2E-231 の手順 10（4.279.0。[BUG-205](../bugs/2026-12-30-bug-205-tt-tag.md)）。`</br/>` だけの行は同じケースの手順 8 と確認内容 102（4.290.0。BUG-215） |
| MD-073 | E2E-231, E2E-385, E2E-412, E2E-413, E2E-414 |  |
| MD-080 | E2E-234, E2E-422, E2E-252, E2E-452 | `GitHub view` の影と枠のグラデーションの有無を GitHub と見比べるのは E2E-234 の確認内容 7（BUG-047）、既定の表示が決めた既定の見た目であることは確認内容 8（BUG-021。4.168.0）。ツールチップは確認内容 9〜11・13（BUG-059）。題のある正常な図を弾かないことは確認内容 14（BUG-082。4.158.0）、表示スケール 175 % で文字が切れないことは確認内容 15（BUG-083。4.159.0） L1 の影は確認内容 19、登場人物とリンク付きのノードの影は 16〜18（4.187.0。BUG-117・BUG-118）。ラベルの `<kbd>` は確認内容 24・25（BUG-206）、長い語と `<code>` は 26・27（4.293.0。BUG-218） |
| MD-081 | E2E-234, E2E-392 | ウィンドウが遷移しないことは目で見る（BUG-015） |
| MD-082 | — (INTERNAL) |  |
| MD-083 | E2E-239, E2E-240, E2E-391, E2E-422, E2E-452, E2E-453, E2E-455 | `salt` が描けることは E2E-240 の確認内容 4・10。**アイコンと絵文字の書き方で図の全体が描けないことは、描画スモーク（UT-827）だけが見る**（4.134.0） **組み込みのテーマ（`!theme`）**は E2E-455（4.172.0） |
| MD-084 | E2E-240, E2E-328, E2E-391, E2E-455 |  |
| MD-085 | E2E-239, E2E-455 |  |
| MD-086 | E2E-391, E2E-402 |  |
| MD-087 | E2E-392, E2E-402, E2E-413 |  |
| MD-088 | E2E-431, E2E-433, E2E-452, E2E-453 | 3 種類の図・形の違い・大きさの上限は E2E-431。WaveDrom の版が変わっても描けることは描画スモーク（UT-825）（4.133.0） |
| MD-089 | E2E-328, E2E-431 | **原文が実行されないこと**は E2E-431 の確認内容 8 と描画スモーク（UT-825 のケース 4）。生 HTML で偽装したブロックは E2E-328（4.133.0） |
| MD-090 | — (INTERNAL) | フラグは UT-212・UT-232、`GitHub view` の間に資産を読まないことは描画スモーク（E2E-109 の 15。UT-826）（4.133.0） |
| MD-091 | E2E-432, E2E-433 | E2E-432 の確認内容 1・3・6〜8、書き換えは E2E-433 の確認内容 15〜17（4.133.0） |
| MD-092 | E2E-452, E2E-453, E2E-454 | E2E-452・E2E-453（4.172.0）。**`Mono` のグラフの灰色と、WaveDrom の `reg` の欄の色は、実装のときに利用者が決めたとおりかを見る**（90.6.5） 入れ物の地は E2E-452 の確認内容 17〜20（4.187.0。BUG-127・BUG-131） 図の中のリンクの文字は E2E-452 の確認内容 22〜24（4.331.0。BUG-241） `click` を付けた部品の文字は同じケースの確認内容 25（4.332.0。BUG-242） 囲みの内側の影は同じケースの確認内容 26（4.336.0。BUG-245） |
| MD-093 | E2E-231, E2E-461, E2E-462, E2E-463, E2E-464, E2E-465, E2E-466, E2E-467, E2E-469, E2E-470, E2E-472 | GitHub が注釈を出さないことは E2E-231 の手順 7、書く形と取り除き方は E2E-464・E2E-466、読む場所は E2E-465（4.172.0） |
| AR-001 | — (DESIGN) |  |
| AR-002 | — (DESIGN) |  |
| AR-003 | E2E-106, E2E-333 |  |
| AR-004 | E2E-104, E2E-313 |  |
| AR-010 | — (INTERNAL) |  |
| AR-011 | — (INTERNAL) |  |
| AR-020 | E2E-325 |  |
| AR-021 | — (INTERNAL) |  |
| AR-030 | — (INTERNAL) |  |
| AR-031 | — (INTERNAL) |  |
| AR-032 | E2E-302 |  |
| AR-033 | — (INTERNAL) |  |
| AR-040 | E2E-236 |  |
| AR-041 | — (INTERNAL) |  |
| AR-042 | E2E-261 |  |
| AR-050 | — (BUILD) | フロントエンドにビルド工程が無いこと自体が検証 |
| AR-051 | — (INTERNAL) |  |
| AR-052 | — (INTERNAL) |  |
| AR-053 | E2E-263, E2E-327 | [BUG-011](../bugs/2026-09-14-bug-011-document-id-collision.md)。**画面に id を足したら、E2E-327 に同じ名前の見出しを足す**（E2E-327 の IMPORTANT。修正の前に NG を確かめる手順は v1.1.0 で済んだ） |
| AR-060 | E2E-234, E2E-264, E2E-266, E2E-371, E2E-392 | 中ボタンでリンクを押したときは E2E-264 の確認内容 5（[BUG-016](../bugs/2026-09-17-bug-016-link-middle-click.md)） |
| AR-061 | — (INTERNAL) |  |
| AR-062 | E2E-247, E2E-291, E2E-371, E2E-373 | ファイルツリーのパスのコピーは E2E-247 の確認内容 7〜10（4.103.0。4.105.0 で「7・8」から FR-036 の行に合わせた） |
| AR-070 | E2E-226, E2E-385 |  |
| AR-080 | — (INTERNAL) |  |
| AR-090 | — (DESIGN) |  |
| BR-001 | — (BUILD) |  |
| BR-002 | — (BUILD) |  |
| BR-010 | E2E-106 | `-tags webkit2_41` の指定漏れを E2E-106 のケース 1 で見る（4.105.0。それまでは `— (BUILD)`） |
| BR-011 | — (BUILD) |  |
| BR-012 | — (BUILD) |  |
| BR-013 | E2E-332 |  |
| BR-030 | E2E-102 |  |
| BR-040 | E2E-302 |  |
| BR-041 | — (BUILD) |  |
| BR-042 | E2E-301, E2E-302, E2E-455 |  |
| BR-043 | E2E-205 | rc と本リリースで同梱資産が一致することを手順 7 で確かめる |
| BR-020 | E2E-101, E2E-108, E2E-331 |  |
| BR-021 | E2E-101, E2E-331 |  |
| BR-050 | — (BUILD) |  |
| BR-051 | E2E-333 | 4.105.0 で E2E-106 を外した（リリースノートを見ていない） |
| BR-052 | — (BUILD) |  |
| BR-053 | — (BUILD) |  |
| BR-054 | E2E-109, E2E-404 |  |
| BR-055 | — (BUILD) | rc を打つ前に人が動かす道具（E2E-205 の手順 1）。違いの振り分けは UT-831（4.133.0） |
| BR-060 | E2E-107 |  |
| BR-070 | — (ABSENCE) |  |
| BR-071 | — (ABSENCE) |  |
| BR-080 | E2E-102 |  |
| NFR-010 | — (PERF) |  |
| NFR-011 | E2E-232, E2E-381, E2E-412, E2E-468 | 目標値は 7.1 の測定条件で計測する（PERF）。**1 MB の文書の時間は、編集モードを始めたときの目印付きの描き直しを E2E-381 の確認内容 16 で、行番号を出したままの表示を E2E-412 の確認内容 8 で見る**（4.79.0。90.6.5。E2E-412 は 4.119.0） |
| NFR-012 | E2E-381, E2E-383, E2E-384, E2E-401, E2E-404, E2E-249, E2E-412, E2E-423, E2E-441, E2E-454, E2E-462, E2E-468, E2E-254, E2E-358 | 約 1 MB の文書でコメントペインを出すときの 2 秒は E2E-468 の確認内容 2（4.329.0。BUG-240）。約 1 MB の文書で編集モードを始めるときの例外は E2E-381 の確認内容 16（4.343.0） |
| NFR-013 | — (PERF) | 遅延ロードの効果は 7.1 の計測で見る。フラグの正しさは UT-212 |
| NFR-020 | E2E-423 | **図の PNG 保存の準備のメモリは、NFR-020 の例外として記録するだけ**（E2E-423 の確認内容 2。WebView が落ちず MarkView が応答し続けることを見る。FR-123。4.119.0）。常時のメモリの目標は計測で見る（PERF） |
| NFR-021 | E2E-107 | 4.172.0 で、目標の 36 MB と 15 MB に合わせた |
| NFR-022 | — (PERF) |  |
| NFR-030 | E2E-231, E2E-328, E2E-372, E2E-413, E2E-431, E2E-461 | 生 HTML で偽装した図とコードブロックの目印（[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）は E2E-328。コピーされる文字列の食い違いは手動でしか見えない **コメントの文を HTML として解釈しないこと**は E2E-461 の確認内容 12（4.172.0） |
| NFR-031 | E2E-313, E2E-385, E2E-402, E2E-424, E2E-433, E2E-464 |  |
| NFR-032 | E2E-240, E2E-325, E2E-328, E2E-391, E2E-431, E2E-455 |  |
| NFR-033 | E2E-104, E2E-313, E2E-385, E2E-424 |  |
| NFR-034 | — (BUILD) |  |
| NFR-035 | E2E-247, E2E-344, E2E-345, E2E-264, E2E-267 |  |
| NFR-040 | — (ABSENCE) |  |
| NFR-041 | E2E-104 |  |
| NFR-042 | E2E-313, E2E-461, E2E-464, E2E-465 | **コメントを開いただけ・位置がずれているだけでは書き換えないこと**は E2E-461 の確認内容 31 と E2E-465 の確認内容 6、**名前と日時を書かないこと**は E2E-464 の確認内容 4（4.172.0） |
| NFR-050 | E2E-104, E2E-321, E2E-423 |  |
| NFR-051 | E2E-302, E2E-455 | **PlantUML のテーマの Apache-2.0 の全文**は E2E-302、**GPL のテーマを同梱しないこと**は E2E-455 の確認内容 2（4.172.0） |
| NFR-052 | E2E-108 |  |
| NFR-060 | E2E-334 |  |
| NFR-061 | E2E-231, E2E-235, E2E-236, E2E-239, E2E-247, E2E-266, E2E-353, E2E-371, E2E-393, E2E-401, E2E-404, E2E-405, E2E-249, E2E-411, E2E-412, E2E-413, E2E-421, E2E-422, E2E-242, E2E-250, E2E-274, E2E-341, E2E-383, E2E-387, E2E-431, E2E-432, E2E-433, E2E-441, E2E-442, E2E-252, E2E-253, E2E-451, E2E-452, E2E-454, E2E-455, E2E-461, E2E-462, E2E-463, E2E-466, E2E-467, E2E-468, E2E-234, E2E-254, E2E-268, E2E-355, E2E-357, E2E-358, E2E-382, E2E-469, E2E-470, E2E-471, E2E-472, E2E-232, E2E-359 | 数式の描画結果は E2E-235（W1 / L1。4.105.0） **v1.2.0 の追加の 4 機能**: 番号の列と位置（E2E-411, E2E-412）、Front Matter の表と原文（E2E-413）、ツリーのツールチップの 2 行（E2E-249）、保存の枚と出来上がりの PNG（E2E-421, E2E-422。Mermaid の HTML のラベルの日本語を含む）を W1 / L1 で見る（4.119.0）。 |
| NFR-062 | E2E-321 |  |
| NFR-070 | — (BUILD) |  |
| NFR-071 | — (DESIGN) |  |
| NFR-072 | E2E-238 |  |
| NFR-073 | — (DESIGN) |  |

### E2E-031: E2E で確かめない要求の扱い **MUST**

上表で `—` となっている要求には、次の分類記号を付している。**E2E の不足ではない。**

| 記号 | 分類 | 検証手段 |
| --- | --- | --- |
| INTERNAL | 内部構造の要求 | **配布物の外から観測できない。** 単体テスト（31 章）とレビューで担保する |
| BUILD | ビルド・CI・リリース運用の要求 | CI の実行そのものが検証となる（BR-052, BR-050） |
| PERF | 性能・資源の目標 | 測定条件（07 章 7.1）に基づく計測。W1 を基準とする |
| VISUAL | 見た目の細部 | **全ケースの実施中に常に目に入る**ため、個別のケースを設けない。期待値は表示仕様書（20〜22）が定める |
| ABSENCE | 「行わないこと」の要求 | 実装の不在で満たされる。テストでの証明は困難であり、レビューで担保する |
| DESIGN | 設計判断・運用の記録 | 検証対象を持たない |
| TBD | **要求を追加したが、まだケースが無い** | 41 章（または 40 章）のケースを書く段階で、ケースの ID か上の記号へ置き換える。**一時的な記号であり、残っている間はその要求の実装に着手せず、rc を打つ前には必ず無くす**（[90.6.5](90-traceability.md), E2E-205） |

> [!NOTE]
> **UT-901 の記号と同じではない。** あちらの `GUI`（画面の振る舞いだから単体テストにしない）は、こちらでは**むしろ E2E の主題**であり存在しない。代わりに `INTERNAL`（外から見えないから E2E にしない）と `VISUAL` がある。**2 つの表は互いを埋め合う関係にある**ため、片方で `—` の要求がもう片方で確かめられていることが多い。

### E2E-032: 対応表の網羅性 **MUST**

- 本表には**要求仕様書に定義されたすべての ID が 1 行ずつ現れる**。範囲表記を用いない（UT-902 と同じ理由）。省略すると、要求が追加されたときに漏れが検出できなくなる。
- 要求を追加・削除した場合、本表を同じ変更で更新する（NFR-071）。
- ケースの「関連要求」を書き換えた場合も本表を更新する。**本表はそこから作れる**ため、機械的に照合できる。
- 網羅性は機械的に検査できる。要求仕様書の見出しから抽出した ID の集合と、本表の第 1 列の集合が一致すること、および第 2 列に現れる `E2E-` の ID が実在することを確認する。

## 40.6 要求一覧

| ID | 概要 | 必須度 |
| --- | --- | --- |
| E2E-001 | 目的 | MUST |
| E2E-002 | 自動と手動の分担 | MUST |
| E2E-010 | 対象環境 | MUST |
| E2E-011 | 検証に用いる配布物 | MUST |
| E2E-012 | 検証用データ | MUST |
| E2E-020 | 自動テストの禁止事項 | MUST |
| E2E-021 | 失敗したときの扱い | MUST |
| E2E-030 | 要求と E2E テストの対応表 | MUST |
| E2E-031 | E2E で確かめない要求の扱い | MUST |
| E2E-032 | 対応表の網羅性 | MUST |
| E2E-100 | 自動テストの実行の位置づけ | MUST |
| E2E-101 | 配布アーカイブの構成 | MUST |
| E2E-102 | `--version` の出力 | MUST |
| E2E-103 | `--help` の出力 | MUST |
| E2E-104 | 起動と終了 | MUST |
| E2E-105 | 不正な引数での起動 | MUST |
| E2E-106 | Linux の依存ライブラリ | MUST |
| E2E-107 | バイナリサイズ | SHOULD |
| E2E-108 | チェックサム | MUST |
| E2E-109 | 描画スモークテスト | MUST |
