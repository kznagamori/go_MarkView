# Mermaid 図

このファイルは **Mermaid 図の描画**（E2E-234）の検証用です（E2E-012）。
節の番号は手動テストの手順が参照します。**ネットワークを切断してから開きます。**

`testdata/showcase.md` と分けているのは、あちらが GitHub と並べて目で比べる文書（MD-002）であり、描画に失敗する図を混ぜないためです。

## 1. `click` とラベルのリンクを定義した flowchart

`Open URL` のノードには `click` で URL へのリンクを、`Run callback` のノードには `click` でコールバックを定義しています。`label link` のノードは、ラベルに HTML のリンクを書いています。

- **`Open URL` と `label link` を押すと、既定のブラウザでリンク先を開きます**（本文のリンクと同じ。FR-050, MD-081）。**MarkView のウィンドウの中では遷移しません**（AR-060）。ネットワークを切断していれば、開けない旨はブラウザの側に出ます
- **`Run callback` を押しても何も起きません**（コールバックは実行しない。`securityLevel: 'strict'`）
- **拡大画面では、どれを押しても何も起きません**（UI-104）

v1.0.0 では、`Open URL` を押すと MarkView のウィンドウの中身がリンク先に置き換わり、戻れなくなりました（BUG-015）。

```mermaid
flowchart LR
  A[Open URL] --> B[Run callback] --> C["<a href='https://example.com/mermaid-label'>label link</a>"]
  click A "https://example.com/mermaid-click" "Opens the URL in the default browser"
  click B callback "Callbacks are not run"
```

## 2. sequenceDiagram

```mermaid
sequenceDiagram
  participant User
  participant MarkView
  participant Go
  User->>MarkView: open mermaid.md
  MarkView->>Go: Render
  Go-->>MarkView: HTML with diagram blocks
  MarkView->>MarkView: mermaid.render
  MarkView-->>User: diagrams
```

## 3. classDiagram

```mermaid
classDiagram
  class Renderer {
    +Render(source) Result
    +Locate(source) Locations
  }
  class Document {
    +Path string
    +HTML string
    +Editable() bool
  }
  Document --> Renderer : uses
```

## 4. 構文エラーの Mermaid

エラーの内容とソースがコードブロックのまま出ます（FR-023）。**後ろの 5 節の図の描画を妨げません。**

```mermaid
sequenceDiagram
  User->>: missing target
  this line is not valid
```

## 5. 4 節の後ろの正常な flowchart

4 節の構文エラーの後ろにあっても、**この図は描画されます**。

```mermaid
flowchart TD
  Start([Start]) --> Check{Valid?}
  Check -- yes --> Draw[Draw the diagram]
  Check -- no --> Error[Show the error and the source]
  Error --> Next[Continue with the next diagram]
  Draw --> Next
```

## 6. 題と長いラベルのある flowchart

図の上に**題**（`Order handling`）が出ます。長いラベルは、箱の中で折り返して**最後まで読めます**。

```mermaid
---
title: Order handling
---
flowchart LR
  A["注文を受け付けて、在庫の台帳と突き合わせてから、倉庫へ出荷を指示する"] -- "在庫が足りないときは、入荷の予定日を調べてから、お客様へ知らせる" --> B["Check the stock of every item and reserve it before the order is accepted"]
  B --> C[("在庫の台帳")]
```

## 7. キー表記のあるラベル

ラベルに書いた `<kbd>` です。**倍率を上げても、文字が切れません**。2 つ目の箱は「…`Enter` を押す」まで、3 つ目の箱は 3 行とも読めます。

```mermaid
flowchart TD
  A["押す <kbd>F5</kbd> キー"] -- "<kbd>Enter</kbd>" --> B["保存は <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>S</kbd> を押してから、しばらく待って <kbd>Enter</kbd> を押す"]
  B --> C["<kbd>Ctrl</kbd><br><kbd>Shift</kbd><br><kbd>S</kbd>"]
```

## 8. 長い語とコードのあるラベル

折り返せない長い語と、ラベルに書いた `<code>` です。**どの箱の文字も最後まで読めます**。1 つ目の箱は `…index.html` まで、2 つ目の箱は `…/desktop` まで、3 つ目の箱は `DELETE` の後ろの `here` まで出ます。

```mermaid
flowchart TB
  A["localhost:8082/desktop/index.html"] --> B["Web Desktop<br/><code>localhost:8082/desktop</code>"]
  A --> C["Use <code>GET</code>, <code>PUT</code>, <code>POST</code>, <code>HEAD</code>, <code>PATCH</code>, or <code>DELETE</code> here"]
```

## 9. URL を付けたノードの枠

四角以外の形のノードと、枠の色を書いた図です。**`GitHub view` の Dark では、URL を付けたノードの枠は 1 色です**（ほかの `Plain` の枠は、左から右へ薄れます）。

```mermaid
flowchart LR
  A((Round)) --> B{Choice} --> C[(Store)] --> D[Plain]
  click A "https://example.com/mermaid-round"
  click B "https://example.com/mermaid-choice"
  click C "https://example.com/mermaid-store"
```

```mermaid
%%{init: {"themeVariables": {"nodeBorder": "#c2410c"}}}%%
flowchart LR
  A[Own border] --> B[Plain]
  click A "https://example.com/mermaid-own"
```
