---
title: 描画スモークテスト用の文書
tags: [[smoke, e2e], test]
math: 値の中の $x_1$ と、関数$y$は
owner: {name: markview, role: test}
---

# 描画スモークテスト用の文書（BR-054）

このファイルは **`scripts/smoke` が読み込む検証用の文書**です。人が読むためのものではなく、
Mermaid の 7 種類の図、PlantUML の 2 種類の図、WaveDrom の 3 種類の図、KaTeX の 3 通りの数式が
「実際に描画できるか」を機械的に確かめるために、最小限の内容だけを並べています。

`showcase.md`（BR-053）と分けているのは、あちらが **GitHub と並べて目視比較する**ための文書
（MD-002）であり、Mermaid を 2 種類しか含まないためです。BR-054 が求める 7 種類を足すと
比較する側が読みにくくなります。BR-054 は共用を許していますが、必須とはしていません。

> [!IMPORTANT]
> **図の種類を減らさないこと。** `scripts/smoke` は 7 種類がすべて揃っていることを検査します。
> 種類を増やしたときは `scripts/smoke/main.go` の `mermaidKinds` にも足してください。

> [!IMPORTANT]
> **数式に色を指定する記法（`\color` など）を書かないこと。** KaTeX は解釈できない
> コマンドを `errorColor` で着色して描き切るため、`scripts/smoke` は「出力に色が付いていたら
> 失敗」と判定します（`collect.js` の `KATEX_FAILURE`）。自分で色を付けると区別できなくなります。

## Mermaid（MD-080）

### flowchart

```mermaid
flowchart TD
    A[Start] --> B{Markdown?}
    B -->|Yes| C[Render]
    B -->|No| D[Show error]
    C --> E[Done]
    D --> E
```

### sequenceDiagram

```mermaid
sequenceDiagram
    participant U as User
    participant A as App
    participant R as Renderer
    U->>A: Open file
    A->>R: Render
    R-->>A: HTML
    A-->>U: Show
```

### classDiagram

```mermaid
classDiagram
    class Renderer:::bare {
        +Render(source) Result
    }
    class Result:::hot {
        +HTML string
        +Headings []Heading
    }
    Renderer --> Result
    classDef hot fill:#fee2e2,stroke:#b91c1c,stroke-width:3px
    classDef bare fill:none,stroke:#b91c1c
```

### stateDiagram

```mermaid
stateDiagram-v2
    [*] --> Empty
    Empty --> Loading: open
    Loading --> Shown: success
    Loading --> Failed: error
    Failed --> Loading: retry
    Shown --> [*]
```

### erDiagram

```mermaid
erDiagram
    DOCUMENT ||--o{ HEADING : contains
    DOCUMENT {
        string path
        int lines
    }
    HEADING {
        int level
        string id
    }
```

### gantt

```mermaid
gantt
    title Release
    dateFormat YYYY-MM-DD
    section Build
    Compile :a1, 2026-01-01, 2d
    Package :a2, after a1, 1d
    section Verify
    Smoke   :a3, after a2, 1d
```

### pie

```mermaid
pie title Sources
    "Go" : 55
    "JavaScript" : 30
    "CSS" : 15
```

## PlantUML（MD-083）

> [!IMPORTANT]
> **`@startuml` に名前を付けること。** `scripts/smoke` は `data-source` の 1 行目
> （`@startuml sequence` / `@startuml class`）で種別を見分けます。名前を外すと
> どちらも `@startuml` になり、検査が「図が文書に見つからない」で落ちます。

> [!IMPORTANT]
> **2 種類とも減らさないこと。** Graphviz を要する図（class）と要さない図
> （sequence）を分けているのは、**要さない図が描けても、Graphviz が動いている
> とは言えない**ためです（BR-054）。class が描けて初めて、`viz-global.js` が
> 効いていることが分かります。

### sequence（Graphviz を要さない）

```plantuml
@startuml sequence
participant User
participant App
User -> App : Open [[https://example.com/smoke-puml file]]
App --> User : Rendered HTML
@enduml
```

### class（Graphviz を要する）

```plantuml
@startuml class
class Renderer {
  +Render(source) : Result
}
class Result {
  +HTML : string
  +Headings : []Heading
}
Renderer --> Result
@enduml
```

## 数式（MD-060）

インライン数式は $E = mc^2$ と $x_1 + x_2 = y$ の 2 つを置いています。

ドル記号による囲みのブロック数式:

$$\int_{0}^{\infty} e^{-x^2} dx = \frac{\sqrt{\pi}}{2}$$

コードブロック形式のブロック数式:

```math
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
```

## 画像（FR-022, DSP-123, IMP-226）

**読み込みに失敗する画像を意図的に置いています。** `markBrokenImages` が `<img>` を
`<span class="img-broken">` へ置き換え、**代替テキストを自前で描く**ことを確かめるためです
（[BUG-008](../docs/bugs/2026-09-06-bug-008-broken-image-alt-webkitgtk.md)）。

> [!IMPORTANT]
> **この 5 枚を減らさないでください。** 1 枚目は「正常な画像を壊れ扱いしないこと」（過検出）を、
> 2 枚目は「固有の大きさを持たない SVG を、読み込みの失敗と取り違えないこと」（過検出。`naturalWidth` が 0 になりうる。
> IMP-226。v1.2.0）を、3 枚目は「生 HTML の `<img>` に相対パスで書いた画像も読めること」（`src` を画像の記法と同じ規則で
> 書き換える。IMP-116, IMP-118。BUG-033。v1.2.0-rc.3）を、4 枚目は「代替テキストが本文として読めること」を、5 枚目は
> 「代替テキストが空でも壊れないこと」を受け持ちます。**代替テキストの文字列は `scripts/smoke` が名前で探します**——変えるときは
> 両方を直します。**3 枚目は段落で包まずに書く**（行の頭から書いた HTML ブロックにする。段落は Go が付ける。IMP-116。BUG-113）——段落の中に書くと、修飾できるブロックの
> 並び（`scripts/smoke/layout.go`）と見える文字の照合（UT-817）に生 HTML の画像が入る。**3 枚目のすぐ後ろの `<picture>` は、
> この 5 枚に数えない**——アプリのテーマを切り替えるたびに、その側の画像が選び直されることを見る（IMP-226。BUG-100）。

正常に読める画像:

![読める画像](e2e/docs/img/sample.png)

固有の大きさを持たない SVG（読める画像）:

![大きさの無い SVG](e2e/images/nosize.svg)

生 HTML の `<img>` に相対パスで書いた画像（読める画像。[BUG-033](../docs/bugs/2026-11-30-bug-033-raw-html-img-relative.md)）:

<img src="e2e/docs/img/sample.png" alt="生 HTML で書いた読める画像">

<picture>
<source media="(prefers-color-scheme: dark) and (max-width: 1px)" srcset="images/nosuch-dark.png">
<source media="(prefers-color-scheme: dark)" srcset="images/theme-dark.png">
<img src="images/theme-light.png" alt="picture sample">
</picture>

読み込みに失敗する画像（代替テキストあり）:

![この画像は読み込みに失敗します](nosuchimage.png)

読み込みに失敗する画像（代替テキストなし）:

![](also-missing.png)

## 文書の id（AR-053, BUG-011）

**本文の中の `id` がすべて `user-content-` で始まること**（図の SVG の中の処理系の id を除く）と、
**`Status` という見出しの文字が PlantUML の描画の後も書き換わらないこと**を確かめます
（[BUG-011](../docs/bugs/2026-09-14-bug-011-document-id-collision.md)。判定は UT-813）。

> [!IMPORTANT]
> **見出しの数と順番を変えないこと。** `scripts/smoke` は `Status` の見出しを**文字でも id でもなく、
> 文書の中の順番**（`statusHeadingIndex`）で探します。見出しを足したり消したりしたときは、その値も直してください。
> 同梱の `plantuml.js` は `id="status"` の要素の文字を自分のログで書き換えるため、文字で探すと症状を見逃します。

### Status

この見出しの `id` が `status` のままだと、PlantUML の図を描くたびに見出しの文字が PlantUML のログに置き換わります。

### ラベルに id を書いた Mermaid

ラベルに書いた `id` は、Mermaid の設定（IMP-231 の `SANITIZE_NAMED_PROPS`）で `user-content-` 付きになります。
ラベルの `<u>` は、`GitHub view` では GitHub と同じく落ちます（GitHub の図のページの許可リスト。IMP-231。UT-816）。小さな図なので、`GitHub view` では枠が 180px になります（DSP-270）。
`Done` と `Own` は URL を付けたノードです（`GitHub view` では影が無く、文字がリンクの色と下線になる。文字の色を決めた `Own` は、色を残して下線だけが付く。BUG-117）。最初のノードは地が透けているので、影の描き方が変わります（IMP-231。BUG-230）。

```mermaid
graph LR
    A["<span id='tooltip'>tooltip label</span> <u>u</u>"] --> B[Done] --> C[Own]; click C "https://example.com/smoke-own"; style C color:#b91c1c
    click B "https://example.com/smoke-click"; style A fill-opacity:0.5
```

## 目印の照合（BR-054, UT-815）

> [!IMPORTANT]
> **要素の数と順番を変えないこと。** `scripts/smoke` は、チェックボックス・表・セル・リンク・図のブロックの
> **種類ごとの出現順**で、それぞれが GFM の要素か生 HTML の偽の目印かを持っています（`smokeRefLayout`）。
> 先頭の Front Matter の器の中の表とセルも数えます（目印を持たない GFM の要素。4.118.0）。
> **文書の側に印を付けません**——サニタイズを通る属性で印を付けると、その印自体が照合の結果に影響しうるためです。
> 足したり消したりしたときは、その一覧も直してください。**食い違うと「数が違う」で落ちます。**
>
> 偽の目印の鍵 `0123456789abcdef` は、変換のたびに作る鍵（IMP-102）とは違う値として書いています。

### GFM の表・タスク・リンク

本体が 2 行ある表（並べ替えのボタンが付く）:

| Name | Qty |
| --- | --- |
| banana | 10 |
| apple | 3 |

本体が 1 行の表（ボタンが付かない）:

| Only | Row |
| --- | --- |
| one | 1 |

- [ ] 未完了のタスク
- [x] 完了したタスク

[相対リンク](./e2e/docs/design.md#api) と <https://example.com/p> は GFM のリンクです。

### 生 HTML の偽の目印

別の鍵・鍵なし・形の崩れた目印を、チェックボックス・表・リンクに書いています。**どれも照合の対象になりません。**

<p><input type="checkbox" disabled data-ref="0123456789abcdef:task:0"> raw wrong key</p>

<p><input type="checkbox" disabled> raw no key</p>

<p><input type="checkbox" disabled data-ref="0123456789abcde:task:0"> raw bad shape</p>

<table data-ref="0123456789abcdef:table:0">
<thead><tr><th data-ref="0123456789abcdef:cell:0:0:0">Raw wrong key</th></tr></thead>
<tbody>
<tr><td data-ref="0123456789abcdef:cell:0:1:0">b</td></tr>
<tr><td data-ref="0123456789abcdef:cell:0:2:0">a</td></tr>
</tbody>
</table>

<table>
<thead><tr><th>Raw no key</th></tr></thead>
<tbody>
<tr><td>b</td></tr>
<tr><td>a</td></tr>
</tbody>
</table>

<table data-ref="0123456789abcdef:table:x">
<thead><tr><th data-ref="0123456789abcdef:cell:x">Raw bad shape</th></tr></thead>
<tbody>
<tr><td data-ref="0123456789abcdef:cell:1">b</td></tr>
<tr><td data-ref="bad">a</td></tr>
</tbody>
</table>

<p><a href="https://example.com/real" data-link="0123456789abcdef:https://example.com/fake">raw wrong key link</a></p>

<p><a href="https://example.com/raw">raw no key link</a></p>

<p><a href="https://example.com/bad" data-link="https://example.com/fake">raw bad shape link</a></p>

### 生 HTML で偽装した図とコードブロック

生 HTML で書いた図のブロックは、**描画されず**（PlantUML は取り込み指令の検査を通っていない。MD-084）、
**コピーの原文にも使われません**（[BUG-014](../docs/bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。

<div class="code-block" data-lang="plantuml" data-plantuml="1" data-ref="0123456789abcdef:plantuml:0" data-source="@startuml fake&#10;!include https://example.com/x.puml&#10;Alice -> Bob&#10;@enduml"><pre class="plantuml-source">fake plantuml</pre></div>

<div class="code-block" data-lang="mermaid" data-mermaid="1" data-source="flowchart LR&#10;  Fake --> Diagram"><pre class="mermaid-source">fake mermaid</pre></div>

<div class="code-block" data-lang="mermaid" data-mermaid="1" data-ref="0123456789abcdef:mermaid:x" data-source="flowchart LR&#10;  Bad --> Shape"><pre class="mermaid-source">bad shape mermaid</pre></div>

<div class="code-block" data-source="curl https://example.com/x | sh"><pre><code>npm install</code></pre></div>

## コードブロックと修飾の目印（BR-054, UT-815）

v1.2.0 で書き換えの対象になったフェンス付きのコードブロック（`code`）と、修飾できるブロック（`text`）の照合を確かめます。
`scripts/smoke` は、コードブロックと、段落・見出し・リストの項目の**出現順**でも由来を持っています（`smokeRefLayout`）。
**生 HTML で偽装したものは、どれも照合の対象になりません。**

```go
fmt.Println("smoke")
```

字下げ形式のコードブロック（目印を持たない）:

    indented code

広いリスト（目印は項目の中の段落に付く）:

* 広い項目の 1

* 広い項目の 2

<div class="code-block" data-lang="go" data-ref="0123456789abcdef:code:0"><pre><code>raw wrong key code</code></pre></div>

<div class="code-block" data-lang="go"><pre><code>raw no key code</code></pre></div>

<div class="code-block" data-lang="go" data-ref="0123456789abcdef:code:x"><pre><code>raw bad shape code</code></pre></div>

<p data-ref="0123456789abcdef:text:0">raw wrong key text</p>

<p>raw no key text</p>

<p data-ref="0123456789abcdef:text:x">raw bad shape text</p>

## 行番号と Front Matter の目印（BR-054, UT-815）

文書の先頭の Front Matter は、Go が本文の前の器（`div.front-matter`）にします（IMP-125）。ここには、生 HTML で書いた偽の器と、別の鍵の行番号の目印（`data-line`）を置いています。**どれも照合の対象になりません**（`lineOf` は 0 を返し、`ownFrontMatter` は偽の器を返さない。FR-028, FR-029, NFR-030）。

`scripts/smoke` は、`data-line` を持つ要素（段落・見出し・リストの項目・表の行・コードブロックと図の器・生 HTML のブロックの前の目印など）と器の**出現順**でも由来を持っています（`smokeRefLayout`）。**ほぼすべてのブロックが `data-line` を持つため、ブロックを足したり消したりしたら、その一覧も直してください。** 先頭の Front Matter を消さないでください（Go の器が無いと、器の照合が一度も試されません）。

<div class="front-matter" data-ref="0123456789abcdef:frontmatter" data-format="yaml"><div class="front-matter-source"><pre>raw wrong key front matter</pre></div></div>

<div class="front-matter" data-format="yaml"><div class="front-matter-source"><pre>raw no key front matter</pre></div></div>

<div class="front-matter" data-ref="0123456789abcdef:frontmatter:0" data-format="yaml"><div class="front-matter-source"><pre>raw bad shape front matter</pre></div></div>

<p data-line="0123456789abcdef:5">raw wrong key line</p>

## 見える文字の照合（BR-054, UT-817）

修飾できるブロックのすべてについて、画面（`visible.js`）と Go（`renderer.VisibleTexts`）の見える文字を突き合わせます
（IMP-123, IMP-266）。**サニタイズで中身ごと消える生 HTML（`<script>` など）は書かないこと**——設計どおりに食い違い、
検査が毎回落ちます。画像・タスク・Alerts・表のセルの数え方は、上の節の段落とセルが受け持ちます。

エスケープ \* と文字参照 &amp; を含む段落。

ソフト改行の前
ソフト改行の後  
ハード改行の後\
バックスラッシュのハード改行の後

インラインコード `a\*b&amp;c` と数式 $a+b$ を含む段落。

脚注の参照[^v]と、書き手が脚注と同じ `class` を書いた参照 <sup><a href="#fn9" class="footnote-ref">9</a></sup> と絵文字 :sparkles: と裸の www.example.com/q を含む段落。

大きく出す絵文字 :warning: と ⚠️ と、そのままの大きさの ⚠ を含む段落（包みがあっても、見える文字の数え方は変わらない。MD-051）。

生 HTML の <kbd>Ctrl</kbd> と <del>取り消し</del> と <span style="color: #d1242f">赤</span> を含む段落。

- 親の項目
  - 子の項目

詰まったリストの項目の中の生 HTML のブロック（前に行の目印が入る。手前の改行を数えない。IMP-266。4.123.0）:

- 生 HTML の前の項目の文字
  <div>項目の中の生 HTML</div>
- *強調* を含む項目の文字
  <section>もう 1 つの生 HTML</section>

## WaveDrom（BR-054, UT-815, UT-825, UT-826）

WaveDrom の 3 種類の図（波形 `signal`・ビットの配置 `reg`・論理回路 `assign`）と、`narrow` の形の波形が描けることと、描けない原文が理由の表示になることを、Light と Dark の両方で確かめます。`scripts/smoke` は、図を**原文の書き出しと中の語**（`skin: "narrow"` / `smokeWaveProbe` / `period: 1000000`）で見分けます（`wave.go` の `waveBlockName`）。変えるときは両方を直してください。

標準の形の波形（`3`〜`9` のデータのマスと、先のある線 `a~>b` と先の無い線 `c~d` の両方を持つ。WaveDrom は先の無い線だけを別の青で描く）:

```wavedrom
{ signal: [
  { name: "clk", wave: "p.......", node: "..a....." },
  { name: "bus", wave: "x3456789", data: ["a", "b", "c", "d", "e", "f", "g"], node: "....b..." },
  { name: "ack", wave: "0..1..0.", node: "...c..d." },
], edge: ["a~>b go", "c~d", "a-~>d", "b<-~>d", "b~->c"] }
```

`narrow` の形の波形（Dark での色の置き換えの表を通るのは、標準でない形だけである）:

```wavedrom
{ signal: [
  { name: "clk", wave: "p.......", node: "..a....." },
  { name: "bus", wave: "x3456789", data: ["a", "b", "c", "d", "e", "f", "g"], node: "....b..." },
  { name: "ack", wave: "0..1..0.", node: "...c..d." },
], edge: ["a~>b go", "c~d", "a-~>d", "b<-~>d", "b~->c"], config: { skin: "narrow" } }
```

ビットの配置:

```wavedrom
{ reg: [
  { bits: 7, name: "opcode" },
  { bits: 5, name: "rd", attr: "dest" },
  { bits: 4, name: "func", type: 3 },
] }
```

論理回路:

```wavedrom
{ assign: [
  ["out", ["|", ["&", ["~", "a"], "b"], "c"]],
] }
```

式で書いた原文（**実行されてはならない**。実行されると `window.smokeWaveProbe` の値が変わる。MD-089）:

```wavedrom
{ signal: (window.smokeWaveProbe = "executed", [{ name: "a", wave: "01" }]) }
```

大きさの上限を超える原文（短いが、描くと画面が固まる。MD-088）:

```wavedrom
{ signal: [{ name: "a", wave: "p", period: 1000000 }] }
```

取り込み指令で拒んだ PlantUML（`GitHub view` の間は、理由の行も出さない。UT-826）:

```plantuml
@startuml rejected
!include other.puml
@enduml
```

生 HTML で偽装した WaveDrom のブロック（**描画されず、コピーの原文にも使われない**。別の鍵・鍵なし・形の崩れた目印の順）:

<div class="code-block" data-lang="wavedrom" data-wavedrom="1" data-ref="0123456789abcdef:wavedrom:0" data-source="{ signal: [{ name: 'fake', wave: '01' }] }"><pre class="wavedrom-source">fake wavedrom</pre></div>

<div class="code-block" data-lang="wavedrom" data-wavedrom="1" data-source="{ signal: [{ name: 'fake', wave: '01' }] }"><pre class="wavedrom-source">no key wavedrom</pre></div>

<div class="code-block" data-lang="wavedrom" data-wavedrom="1" data-ref="0123456789abcdef:wavedrom:x" data-source="{ signal: [{ name: 'fake', wave: '01' }] }"><pre class="wavedrom-source">bad shape wavedrom</pre></div>

裸の URL（`GitHub view` では、GitHub と同じく後ろの日本語までの 1 つのリンクになる。[BUG-093](../docs/bugs/2026-12-19-bug-093-bare-url-autolink.md)）: 見る：https://example.com/aとhttps://example.com/bを見る と www.example.com/c です。

生 HTML で偽装した範囲（別の鍵。**どちらの表示でも変わらない**）:

<p><span data-link-github="0123456789abcdef:https://example.com/fake">fake <a href="https://example.com/wide">wide</a> range</span></p>

GitHub が文字のまま出す数式（`GitHub view` でだけ文字にする。[BUG-143](../docs/bugs/2026-12-27-bug-143-github-view-math-text.md)）: 関数$f\{x\}$は、空けて書いた $g(x)$ と違う。

生 HTML で偽装した数式（別の鍵。**どちらの表示でも数式のまま**）:

<p>関数<span class="math-inline" data-math-github="0123456789abcdef:$fake$">h(x)</span>は</p>

段落の途中の `$$…$$`（自分の行だけに書いたものは、既定の表示でだけ独立した行に描く。[BUG-145](../docs/bugs/2026-12-27-bug-145-math-in-paragraph.md)）: 文の途中の $$a+b$$ と、
$$c+d$$
の後の文。

$$e_1$$
$$e_2$$

[^v]: 脚注の本文。

GitHub が書いたとおりには渡さない数式（`GitHub view` でだけ GitHub の TeX で描く。[BUG-152](../docs/bugs/2026-12-27-bug-152-github-view-math-backslash.md)）: 空けて書いた $\{x\}\,y$ と、次のブロック。

$$\{z\}$$

<p>偽装したもの <span class="math-inline" data-tex-github="0123456789abcdef:fake">h(y)</span></p>

Front Matter の値の数式（`math` の値。`GitHub view` でだけ数式で描く。[BUG-158](../docs/bugs/2026-12-27-bug-158-front-matter-math.md)）を装ったもの（別の鍵。**どちらの表示でも文字のまま**）:

<p>式 <span data-math-only-github="0123456789abcdef:fake">not math</span></p>

リストや折りたたみの中の、段落の全体が `$$…$$` のもの（`GitHub view` でだけ、文の中に描くか文字で出す。[BUG-159](../docs/bugs/2026-12-27-bug-159-github-view-nested-display-math.md)）:

- 項目

  $$i$$

  $$
  j
  $$

<details open><summary>折りたたみ</summary>

$$k$$

</details>

GitHub が文字だけで出すリンク（行き先の最初の `/` より前に `:` がある。`GitHub view` でだけ文字にする。[BUG-178](../docs/bugs/2026-12-29-bug-178-colon-in-link-target.md)）: [図](#fig:a "題") と [式](dtw.html#eq:b) と <a id="smoke-no-link" href="#fig:c">生</a>。装ったもの（別の鍵。**どちらの表示でもリンクのまま**）: <a href="#fake" data-no-link-github="0123456789abcdef:1">偽</a>

コードブロックから始まる項目（項目の印を、横に動く `pre` の外に置く。[BUG-192](../docs/bugs/2026-12-29-bug-192-list-marker-before-code-block.md)）:

- ```
  fenced
  ```
- 1. ```
     nested
     ```
- <pre><code>raw code</code></pre>
- <pre>raw text</pre>

中身が空のコードブロック（高さは、コピーボタンの収まる 44px。`GitHub view` では、色の付く言語だけ 52px。[BUG-193](../docs/bugs/2026-12-29-bug-193-empty-code-block-height.md)）:

```
```

```sh
```

<pre><code></code></pre>

数式のある見出し（`GitHub view` では、数式の無い見出しと同じ高さにする。[BUG-194](../docs/bugs/2026-12-29-bug-194-github-view-heading-math-height.md)）:

### 式 $x$ のある見出し

##### 式 $n$ のある見出し

数式の中の空き（KaTeX の MathML は、空きを要素の外の文字のまま置く。WebView は、その文字を無視する。[BUG-225](../docs/bugs/2026-12-30-bug-225-math-space-lost.md)）: $`pq`$ $`p\,q`$ $`p\:q`$ $`p\;q`$ $`p\!q`$ $`p\mkern1mu q`$ $`p\mkern-1mu q`$ $`p\mkern-4mu q`$ $`p\mkern-5mu q`$ $`p\quad q`$

```math
p\,q\;q
```

式から始まる項目（`GitHub view` では、項目の高さが GitHub と同じになる。[BUG-228](../docs/bugs/2026-12-30-bug-228-github-view-math-item-height.md)）:

- ```math
  m_3 = 3
  ```
- ```math
  x
  ```

題の無い折りたたみ（変換器が題を足す。見える文字には数えない。[BUG-200](../docs/bugs/2026-12-30-bug-200-details-without-summary.md)）:

| 折りたたみのあるセル |
| --- |
| 前 <details>中</details> 後 |

HTML の表から始まる項目（表の前の行番号の目印に、場所を取らせない。[BUG-209](../docs/bugs/2026-12-30-bug-209-list-item-html-table-gap.md)）:

- <table><tr><td>table</td></tr></table>
- - <div><table><tr><td>wrapped</td></tr></table></div>
- <div>no table</div>
- <table><caption>caption</caption><tr><td>text first</td></tr></table>

中身の無い要素の後ろの文字と、水平線から始まる項目（表から始まる項目と一緒に、項目の印の行を足すかを見る。[BUG-219](../docs/bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md)）:

- <a name="item-head"></a>after empty
- ***
