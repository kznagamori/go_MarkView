# MarkView E2E 検証用データ

このディレクトリは **E2E テスト（40 章・41 章）で使う入力一式**です（E2E-012）。
自動テストと手動テストで同じものを使い、用途ごとに別のデータを用意しません。

`MarkView testdata/e2e` で起動すると、ディレクトリ指定の規則（FR-013）によって
このファイルが自動で開きます（E2E-214）。

## 置いてあるもの

| 場所 | 用途 |
| --- | --- |
| `README.md` | このファイル。起動時に自動表示される（FR-013） |
| `docs/design.md` | 相対リンクの遷移先（E2E-261）。アンカー付きリンクの対象（E2E-263） |
| `docs/img/sample.png` | ローカル画像（1600 x 300）。本文幅を超えるため縮小され、原寸表示と拡大画面のボタンが付く（E2E-236, E2E-351）。画像ファイルとしても開く（E2E-264, E2E-393） |
| `docs/img/badge.png` | 80 x 20 の小さな画像。縮小されないため、ボタンが付かない（E2E-351） |
| `docs/img/medium.png` | 900 x 200 の画像。初期サイズのウィンドウでは収まり、狭めると縮小される（E2E-351） |
| `docs/img/wide.svg` | 1600 x 300 の SVG の画像。PNG と同じに縮小され、ボタンが付く（E2E-351, BUG-070） |
| `diagrams/multi.puml` | 図が 5 つの PlantUML ファイル（E2E-391） |
| `diagrams/no-diagram.puml` | `@start…` の行が無い PlantUML ファイル。`No diagrams found.` とソースが出る（E2E-391） |
| `diagrams/no-end.plantuml` | `@end…` の行が無い図（E2E-391） |
| `diagrams/part.iuml` | 取り込み用の断片。**開けるファイルではない**——ツリーに出ず、リンクでは既定のアプリケーションで開く（FR-025, E2E-264） |
| `diagrams/flow.mmd` | 先頭に空行のある Front Matter と、`click` を定義したノードの Mermaid ファイル（E2E-392） |
| `diagrams/two.mmd` | 図が 2 つ書かれた Mermaid ファイル。構文エラーの表示になる（E2E-392） |
| `diagrams/blank.mermaid` | 中身が空白だけの Mermaid ファイル。`No diagrams found.` だけが出る（E2E-392） |
| `diagrams/bus.wavedrom` | 先頭に空行のある、波形の WaveDrom ファイル（E2E-432） |
| `diagrams/blank.wavedrom` | 中身が空白だけの WaveDrom ファイル。`No diagrams found.` だけが出る（E2E-432） |
| `images/alpha.png` | 右半分が透明な 240 x 120 の画像。画像ファイルとして開くと市松模様が見える（E2E-393） |
| `images/space name.png` | `alpha.png` の写し。**名前に空白を含む**。生 HTML の画像とリンクで使う（E2E-236, E2E-264。BUG-087） |
| `images/nosize.svg` | `width` / `height` を持たない SVG。本文の幅いっぱいに出る（E2E-236, E2E-393） |
| `images/broken.png` | 拡張子は `.png` だが画像でないファイル。壊れた画像の表示になる（E2E-393） |
| `outside/external.md` | ツリールート外への遷移先（FR-052, E2E-265） |
| `broken/invalid-utf8.md` | 不正な UTF-8 を含む（FR-021, E2E-323） |
| `plantuml-limits.md` | PlantUML の描けないものと、対照の描ける図 3 つ（E2E-240） |
| `plantuml-theme.md` | PlantUML の組み込みのテーマ（`!theme`）と、読めないテーマ（E2E-455） |
| `diagram-style.md` | 図の見た目の設定（G25。E2E-451〜E2E-454）。入れ物のある図（BUG-127, BUG-131）も入れてある |
| `mermaid.md` | Mermaid 図と、`click` を定義したノード、題と長いラベルのある図、キー表記（`<kbd>`）のあるラベル（E2E-234） |
| `wavedrom.md` | WaveDrom 図と、描けない原文（G23。E2E-431, E2E-433） |
| `media.md` | 図と画像の原寸表示と拡大画面（G15。E2E-351〜E2E-354） |
| `tables.md` | 表の並べ替え（G16。E2E-361, E2E-362） |
| `contextmenu.md` | 右クリックメニューとリンク先のコピー（G17。E2E-371, E2E-372） |
| `id-collision.md` | 文書の id と画面の id の衝突（E2E-327） |
| `markers.md` | 生 HTML で偽装した図とコードブロックの目印（E2E-328） |
| `lines.md` | 行番号（G21。E2E-411, E2E-412） |
| `frontmatter/` | Front Matter の表と原文、別名を使った YAML、画像のある TOML、読めないときと区切りの規則、`---` で始まるが Front Matter ではない文書（G21。E2E-413, E2E-414） |
| `png.md` | 図の PNG 保存（G22。E2E-421〜E2E-425）。**ケースは `go run ./scripts/gentestdata -edit` が `generated/edit/work/` へ写したものを開く** |
| `node_modules/` `vendor/` `.hidden/` | **ツリーに出てはいけない**ディレクトリ（FR-031, E2E-241） |
| `notes.txt` | 開けないファイル。**ツリーに出てはいけない**（FR-031）。リンクでは既定のアプリケーションで開く（E2E-264） |
| `generated/` | 巨大ファイルなど。`go run ./scripts/gentestdata` で作る。ファイルツリーの並べ替えの `generated/sort/` と 5,000 件の `generated/many/` も作る（E2E-249）。**編集モードと、ファイルを書き換える手順と、図の PNG 保存と、`GitHub view` の間の操作と、コメントの検証用の `generated/edit/`** は `-edit` で作り直す（G18・G20・G22〜G24・G26 ほか。E2E-206）。横にはみ出す表（E2E-254, E2E-357, E2E-358）と、図の後ろの見出しへ移る文書（BUG-124）も、この中に作る。400 個のコメントの `generated/comments-400.md`（E2E-468）と、3,000 行の表の `generated/large-table.md`（E2E-358）も作る。コミットしない |

`testdata/showcase.md`（BR-053）は**複製しません**。記法の網羅はあちらが担い、
ここは「ファイルとディレクトリの関係」を確かめるためのものです。

## 生成が要るもの

12 MB / 60 MB のファイル（E2E-322）と、極端に深い入れ子・巨大な表（E2E-323）、
描き終えるまで時間のかかる PlantUML（E2E-271）、約 1 MB の文書（E2E-381）、節の長い文書（E2E-253）、
大きな画像と画素の多い画像（`large-12mb.png` / `large-60mb.png` / `huge-pixels.png`。E2E-395）、
ファイルツリーの並べ替えの `sort/` と `many/`（作成日時と更新日時を決めて作る。E2E-249）、
3,000 行の表（`large-table.md`。E2E-358）は、リポジトリに含めません。検証の直前に作ります。

```bash
go run ./scripts/gentestdata          # testdata/e2e/generated/ に作る
go run ./scripts/gentestdata -edit    # generated/edit/ の中身だけを作り直す（G18・G20・G22・G26 の各ケースと、これを前提条件に書いたケースの前）
go run ./scripts/gentestdata -clean   # 消す
```

## ファイルツリーの確認

ツリーのルートをこのディレクトリにすると、**既定のフィルター（Markdown と図を表示し、画像を隠す。FR-037）では**
以下のようになるはずです（E2E-241）。

- ディレクトリが**先**、ファイルが**後**に並ぶ。ファイルは種類で分けずに名前の順に並ぶ
- `node_modules` `vendor` `.hidden` は**出ない**
- `diagrams` は**出る**。その下に図のファイルが 8 つ並ぶ（`part.iuml` は開けるファイルではないため**出ない**）
- `notes.txt` も**出ない**（開けるファイルではないため）
- 画像は**出ない**。画像だけのディレクトリ（`docs/img` と `images`）は**ディレクトリごと出ない**。
  フィルターで画像を入れると現れる（E2E-248）
- `generated` は**出る**。除外の対象ではなく、中身に Markdown があるからである。
  ここから `large-12mb.md` を選んで E2E-322 を実施できる

`.git` も同じ規則で除外されます。名前が `.` で始まるディレクトリはすべて対象です。

## 見出しの入れ子

アウトライン（FR-040）とスクロール連動（FR-042）を確かめるため、
ここから下は見出しを深くしていきます。

### レベル 3 の見出し

本文です。アウトラインの階層表示を確認してください。

#### レベル 4 の見出し

本文です。

##### レベル 5 の見出し

本文です。

###### レベル 6 の見出し

本文です。ここまでで 6 段になります。

<a id="e2e-id-mark"></a>ここは生 HTML の `<a id>` で付けた目印です（E2E-264。BUG-086）。

<a name="e2e-name-mark"></a>ここは生 HTML の `<a name>` で付けた目印です（E2E-264。BUG-086）。

## 日本語の見出しへのリンク

見出しアンカーは GitHub 互換の規則で作ります（MD-021）。
日本語の見出しでも機能することを確かめてください（E2E-263）。

- [同じ文書の「置いてあるもの」へ](#置いてあるもの)
- [同じ文書の「ファイルツリーの確認」へ](#ファイルツリーの確認)
- [同じ文書の「レベル 3 の見出し」へ](#レベル-3-の見出し)

## 画像

### 相対パスのローカル画像

`docs/img/` に置いた画像です。**本文幅より広い**ため、縮小されて収まるはずです。

![横長のサンプル画像](./docs/img/sample.png)

### 存在しない画像

次の画像はファイルがありません。alt テキストとプレースホルダになり、
**これ以降の描画が止まらない**ことを確かめてください（E2E-236）。

![ここには何もない](./docs/img/nosuchimage.png)

### リモート画像

ネットワークに接続した状態で表示されます（MD-071）。一度表示した画像は、切断して `F5` を押しても
WebView が使い回すため消えないことがあります（NFR-042）。

![GitHub のアイコン](https://github.githubassets.com/favicons/favicon.png)

次の画像は、名前が解決されないホスト（`.invalid`）を指すため、**いつでも取得に失敗します**。
上の「存在しない画像」と同じプレースホルダになるはずです（E2E-236）。

![取得できないリモート画像](https://example.invalid/missing.png)

### 大きさを持たない SVG

`images/nosize.svg` は `width` / `height` を持たず、`viewBox` だけを持つ SVG です。
**本文の幅いっぱいに、縦横比（2 : 1）を保って**出るはずです（GitHub と同じ。E2E-236。BUG-029）。

![大きさの無い SVG](./images/nosize.svg)

### 生 HTML の画像

README でよく使う、生 HTML の `<img>` で書いた画像です。**相対パスは、画像記法と同じく
この文書のディレクトリから解決され、3 つとも画像として出る**はずです（E2E-236。BUG-033）。
壊れた画像の枠（破線の枠と代替テキスト）になったら不具合です。
3 つ目は `<p align="center">` の中にあり、GitHub と同じく**本文の中央に寄る**はずです（BUG-041）。

<img src="docs/img/sample.png" alt="生 HTML の画像（相対パス）">

<img src="./docs/img/medium.png" alt="生 HTML の画像（./ 付き）">

<p align="center">
  <img src="./docs/img/badge.png" alt="生 HTML の画像（p の中）">
</p>

### 生 HTML の、空白を含むパスの画像

名前に空白を含むファイルを、生 HTML の `<img>` で書いた画像です。GitHub と同じく、**画像として出る**はずです
（E2E-236。BUG-087。v1.2.0-rc.5 までは出なかった）。

<img src="images/space name.png" alt="空白を含むパスの画像">

### 大きさを書いた生 HTML の画像

`width` を書いた画像です。GitHub と同じく、**1 つ目は本文の幅の半分、2 つ目はいつも 200 px、3 つ目は本文の幅の 3 割で中央、
4 つ目はいつも 100 px** に出るはずです（E2E-236。BUG-100・BUG-148。v1.2.0-rc.6 までは割合で書いたものが、rc.7 までは後ろに `;` を付けた
ものが、原寸で出た）。

<img src="docs/img/medium.png" width="50%" alt="幅を 50% と書いた画像">

<img src="docs/img/medium.png" width="200px" alt="幅を 200px と書いた画像">

<p align="center">
  <img src="docs/img/medium.png" width="30%" alt="幅を 30% と書いた、中央の画像">
</p>

<img src="docs/img/medium.png" width="100px;" alt="幅を 100px; と書いた画像">

### 明暗で出し分ける画像

`<picture>` で、明るいときと暗いときの画像を書き分けたものです。**OS ではなく MarkView のテーマに従う**はずです（E2E-236。BUG-100）。

1 つ目は、Light で `LIGHT`、Dark で `DARK` の文字の画像になります。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/theme-dark.png">
  <img src="../images/theme-light.png" alt="明暗で替わる画像">
</picture>

2 つ目は、どちらも本文の幅より大きい画像です。原寸表示と拡大画面でも、いま選ばれている方が出ます。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/wide.svg">
  <img src="docs/img/sample.png" alt="明暗で替わる大きな画像">
</picture>

3 つ目は、暗いときの画像のファイルがありません。Dark では壊れた画像の枠になり、Light に戻すと `LIGHT` の画像に戻ります。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/nosuch-dark.png">
  <img src="../images/theme-light.png" alt="暗いときだけ読めない画像">
</picture>

### 低い画像とボタン

1 つ目は、本文の幅よりずっと広く、縮めると高さが 10 px ほどになる画像です。**本文が横に動かない**はずです
（E2E-236。BUG-105。v1.2.0-rc.6 までは、Linux で右に 32 px 動いた）。

![広くて低い画像](../images/low.png)

2 つ目は、表の最後の行に置いた小さな画像です。**表の右端に縦のスクロールバーが出ない**はずです
（E2E-236。BUG-110。v1.2.0-rc.6 までは、Windows で出た）。

<table>
  <tr><td>名前</td><td>画像</td></tr>
  <tr><td>小さく縮めた画像</td><td><img src="docs/img/medium.png" width="40" alt="小さく縮めた画像"></td></tr>
</table>

## リンク

### 画像へのリンク

画像を**開く**リンクです。クリックすると **MarkView で画像ファイルとして開きます**（FR-053, FR-027, E2E-264）。
2 つ目はファイルがありません。表示はこの文書のままで、ステータス領域に知らせが出ます。

- [図を MarkView で開く](./docs/img/sample.png)
- [存在しない画像を開く](./docs/img/nosuch.png)

### 空白を含むパスへのリンクと、生 HTML の目印へのリンク

1 つ目は、名前に空白を含む画像への生 HTML のリンクです。押すと MarkView で画像ファイルとして開きます（E2E-264。BUG-087）。
2 つ目と 3 つ目は、この文書の上のほうの、生 HTML の `<a id>` と `<a name>` の目印へ移ります（E2E-264。BUG-086）。

- <a href="images/space name.png">空白を含むパスへのリンク</a>
- [id で付けた目印へ](#e2e-id-mark)
- [name で付けた目印へ](#e2e-name-mark)

### 行き先が空のリンクと、文書の先頭へのリンク

どれもリンクの色で出ます。1 つ目は**押しても何も起きません**。2 つ目と 3 つ目は**この文書の先頭へ移ります**
（E2E-264。BUG-106。v1.2.0-rc.6 までは、前の 2 つはただの文字で、3 つ目は「見つからない」と知らせた）。

- [行き先が空のリンク]()
- [文書の先頭へ](#)
- [#top のリンク](#top)

### 図のファイルへのリンク

図のファイルも MarkView で開きます（FR-050, FR-025, FR-151, E2E-394, E2E-432）。

- [PlantUML ファイルを開く](./diagrams/multi.puml)
- [WaveDrom ファイルを開く](./diagrams/bus.wavedrom)

### 開けないファイルへのリンク

MarkView で開けないファイルへのリンクは、OS の既定のアプリケーションに委譲されます（FR-050, E2E-264）。
`part.iuml` は PlantUML の取り込み用の断片で、開けるファイルではありません（FR-025）。

- [notes.txt を既定のアプリケーションで開く](./notes.txt)
- [取り込み用の断片を開く](./diagrams/part.iuml)

### フォルダへのリンク

フォルダを指すリンクは、OS のファイルマネージャで開きます。**MarkView の表示もツリールートも変わりません**（FR-050, E2E-264）。

- [docs フォルダを開く](./docs/)

### 外部リンク

既定のブラウザで開き、**MarkView のウィンドウ内では遷移しません**（AR-060, E2E-264）。

- <https://github.com/kznagamori/go_MarkView>
- [Markdown の仕様（CommonMark）](https://commonmark.org/)

### 壊れたファイルへのリンク

- [不正な UTF-8 を含むファイル](./broken/invalid-utf8.md)

## 途中まで読み進めたところ

ここは文書の中ほどです。**`Alt+←` で戻ったときにこの位置へ復元されるか**を
確かめるための目印です（FR-051, E2E-262）。

次のリンクをクリックしてから戻ってきてください。

- [docs/design.md を開く](./docs/design.md)
- [docs/design.md の「設計の方針」へ直接飛ぶ](./docs/design.md#設計の方針)

## 検索用の繰り返し

検索（FR-080, E2E-271）で複数のヒットを作るため、同じ語を散らしてあります。
`marker` という語がこの節に 5 回出てきます。

1 つ目の marker です。
2 つ目の marker です。
3 つ目の marker です。
4 つ目の marker です。
5 つ目の marker です。

## 長さを稼ぐ本文

スクロール位置の保存（FR-051）と、アウトラインの現在位置追従（FR-042）を
確かめるには、ウィンドウ 1 画面に収まらない長さが要ります。

### 段落 1

MarkView は Markdown の**閲覧に特化した**軽量デスクトップアプリケーションです。
表示中のファイルを書き換えるのは、編集モードでの 4 種類——チェックボックス・表のセル・コードブロックと図・
選んだ文字の取り消し線と文字色——だけです（FR-140）。
それ以外の編集には、既にある道具（外部エディタ）を使います。

### 段落 2

変換とシンタックスハイライトは Go 側で行います（AR-031）。
フロントエンドで実行するのは Mermaid・KaTeX・PlantUML・WaveDrom だけです。

### 段落 3

開いたファイルのパス・ツリールート・表示履歴・検索語は、
**ディスクのどこにも書きません**（NFR-042）。

### 段落 4

設定の保存先はテンポラリのみです。`%APPDATA%` や `~/.config`、
レジストリには書きません（UI-112, NFR-033）。

### 段落 5

ネットワークへは接続しません（AR-020）。リモート画像だけが例外で、
それも WebView が直接取得します。

### 段落 6

ここが文書の末尾です。ここまでスクロールしたときにアウトラインで強調されるのは、
本文ペインの**上から 15 % の線より上にある最後の見出し**です（FR-042）。
どの見出しになるかはウィンドウの高さで変わり、**いちばん下の見出しとは限りません**。
