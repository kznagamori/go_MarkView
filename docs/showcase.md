---
title: 記法の見本
description: docs/markdown.md に対応する実物の見本。この Front Matter は本文に出ません
---

# 記法の見本

[対応する Markdown 記法](./markdown.md) が「どう扱うか」を説明するのに対して、
この文書は「**こう書くと、こう出る**」を実物で並べたものです。

**MarkView でこのファイルを開いて確かめてください。** GitHub と同じ見た目かどうかは、
**`GitHub view`**（ツールバーの本のボタンか `Ctrl+Shift+G`。[使い方](./usage.md#github-と同じ見た目で見る)）を入れて、
GitHub 上の表示と見比べてください。違って見える箇所があれば、それは MarkView の不具合です。
**ただし、次のものは `GitHub view` でも GitHub と違います**（ほかは [GitHub の表示との違い](./markdown.md#github-の表示との違い)）。

- **[PlantUML 図](#plantuml-図) と [WaveDrom 図](#wavedrom-図)**: GitHub は描画せず、コードブロックのまま表示します。
  MarkView は図にします（`GitHub view` の間は、GitHub と同じくコードのまま出します）。
- **[生 HTML](#生-html) の文字色**: GitHub は `style` で付けた文字色を取り除きます。MarkView は色を付けます
  （`GitHub view` の間は付けません）。
- 表の見出しの並べ替えのボタンと、図と画像の右上の原寸表示・拡大画面のボタンと、コメントペインの●は
  MarkView の機能であり、GitHub の表示とは違います（[使い方](./usage.md#図と画像を大きく見る)）。

`GitHub view` を切った既定の表示は、GitHub の見た目をもとに、見づらい所だけを変えています
（行の高さ・日本語の書体・Mermaid の図の見た目など。[既定の表示が GitHub と違う点](./markdown.md#既定の表示が-github-と違う点)）。

> [!NOTE]
> この文書の 1 行目には Front Matter があります。MarkView では、既定では**本文に出ません**
> （[Front Matter](#front-matter)）。GitHub では表として表示されます（`GitHub view` の間は、MarkView も表で出します）。

- [見出しとアンカー](#見出しとアンカー)
- [リストとタスクリスト](#リストとタスクリスト)
- [表](#表)
- [段落・改行・水平線](#段落改行水平線)
- [引用と折りたたみ](#引用と折りたたみ)
- [コードブロック](#コードブロック)
- [GitHub Alerts](#github-alerts)
- [脚注と絵文字](#脚注と絵文字)
- [数式](#数式)
- [Mermaid 図](#mermaid-図)
- [PlantUML 図](#plantuml-図)
- [WaveDrom 図](#wavedrom-図)
- [リンクと画像](#リンクと画像)
- [生 HTML](#生-html)
- [コメント](#コメント)
- [Front Matter](#front-matter)
- [段落中の改行](#段落中の改行)

## 見出しとアンカー

こう書くと

```markdown
### レベル 3 の見出し
#### レベル 4 の見出し
##### レベル 5 の見出し
###### レベル 6 の見出し
```

こう出ます。**`#` と `##` の下端には境界線が入ります**（このページの `##` を見てください）。

### レベル 3 の見出し

#### レベル 4 の見出し

##### レベル 5 の見出し

###### レベル 6 の見出し

### アンカーは自動で付きます

こう書くと

```markdown
- [「表」の節へ](#表)
- [「Mermaid 図」の節へ](#mermaid-図)
- [「生 HTML」の節へ](#生-html)
```

こう出ます。**押すとその位置までスクロールします。**

- [「表」の節へ](#表)
- [「Mermaid 図」の節へ](#mermaid-図)
- [「生 HTML」の節へ](#生-html)

日本語の見出しはそのままアンカーになり、英字は小文字になり、半角空白がハイフンになります。
HTML の `id` は GitHub と同じく `user-content-` で始まりますが、リンクは上のように `#表` と書けば動きます。

→ [対応する Markdown 記法](./markdown.md#見出しとアンカー)

## リストとタスクリスト

こう書くと

```markdown
- 順序なしリスト
  - 入れ子
    - さらに入れ子
- 2 つ目の項目

1. 順序付きリスト
2. 2 つ目
   1. 入れ子の順序付き

- [x] 済んだこと
- [ ] これからやること
```

こう出ます

- 順序なしリスト
  - 入れ子
    - さらに入れ子
- 2 つ目の項目

1. 順序付きリスト
2. 2 つ目
   1. 入れ子の順序付き

- [x] 済んだこと
- [ ] これからやること

チェックボックスは、**編集モードでない間は**押しても状態が変わりません。
編集モードで押すと、このファイルが書き換わります（[使い方](./usage.md#チェックボックスを切り替える)）。

→ [対応する Markdown 記法](./markdown.md#リストとタスクリスト)

## 表

こう書くと

```markdown
| 左寄せ | 中央 | 右寄せ |
| :--- | :---: | ---: |
| Windows | WebView2 | 標準搭載 |
| Ubuntu | WebKitGTK 4.1 | 要インストール |
```

こう出ます

| 左寄せ | 中央 | 右寄せ |
| :--- | :---: | ---: |
| Windows | WebView2 | 標準搭載 |
| Ubuntu | WebKitGTK 4.1 | 要インストール |

幅が本文を超える表は、**表の内部で横スクロール**します。ページ全体は横に伸びません。

| # | 項目 A | 項目 B | 項目 C | 項目 D | 項目 E | 項目 F | 項目 G | 項目 H | 項目 I | 項目 J |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 値 1-A | 値 1-B | 値 1-C | 値 1-D | 値 1-E | 値 1-F | 値 1-G | 値 1-H | 値 1-I | 値 1-J |
| 2 | 値 2-A | 値 2-B | 値 2-C | 値 2-D | 値 2-E | 値 2-F | 値 2-G | 値 2-H | 値 2-I | 値 2-J |

→ [対応する Markdown 記法](./markdown.md#表)

## 段落・改行・水平線

こう書くと

```markdown
`---` `***` `___` のいずれも水平線になります。

---
```

こう出ます

---

→ [対応する Markdown 記法](./markdown.md#段落改行水平線)

## 引用と折りたたみ

こう書くと

```markdown
> 引用です。
> 複数行にわたって書けます。
>
> > 入れ子の引用。
```

こう出ます

> 引用です。
> 複数行にわたって書けます。
>
> > 入れ子の引用。

折りたたみはこう書くと

```markdown
<details>
<summary>詳細を見る</summary>

折りたたまれている中身。**Markdown も書けます。**

</details>
```

こう出ます。**三角を押すと開きます。**

<details>
<summary>詳細を見る</summary>

折りたたまれている中身。**Markdown も書けます。**

</details>

→ [対応する Markdown 記法](./markdown.md#引用と折りたたみ)

## コードブロック

こう書くと

````markdown
```go
// 見出しアンカーは GitHub 互換のスラッグを自前で作る。
func slug(text string) string {
	return strings.ToLower(strings.ReplaceAll(text, " ", "-"))
}
```
````

こう出ます。**右上にコピーボタンがあります**（半透明で常に置かれています）。

```go
// 見出しアンカーは GitHub 互換のスラッグを自前で作る。
func slug(text string) string {
	return strings.ToLower(strings.ReplaceAll(text, " ", "-"))
}
```

言語を変えると配色も変わります。

```python
def slug(text: str) -> str:
    return text.lower().replace(" ", "-")
```

```json
{
  "theme": "dark",
  "zoom": 110,
  "outlineVisible": true
}
```

```diff
-wails build -platform linux/amd64 -o MarkView
+wails build -platform linux/amd64 -tags webkit2_41 -o MarkView
```

言語指定がないとハイライトしません。**自動判定はしません。**

```
言語を指定していないコードブロック。
等幅フォントで、そのまま表示されます。
```

長い行は折り返さず、**ブロックの中で横スクロール**します。

```sh
wails build -platform linux/amd64 -tags webkit2_41 -ldflags "-s -w -X github.com/kznagamori/go_MarkView/internal/buildinfo.Version=v1.0.0" -o MarkView
```

インラインコードは `` `code` `` と書くと `code` になります。

→ [対応する Markdown 記法](./markdown.md#コードブロック)

## GitHub Alerts

こう書くと

```markdown
> [!NOTE]
> 補足です。

> [!WARNING]
> 元に戻せない操作です。
```

こう出ます

> [!NOTE]
> 補足です。読み飛ばしても困りません。

> [!TIP]
> 知っていると楽になることです。

> [!IMPORTANT]
> 見落とすと困ることです。

> [!WARNING]
> 元に戻せない操作です。

> [!CAUTION]
> 危険が伴います。

種別として認識できないものは、**通常の引用**になります。

> [!SOMETHING]
> これは Alerts ではなく、ただの引用として表示されます。

**Alerts になるのは、文書の一番外側の引用だけです。** リストの項目や引用の中に書くと、
GitHub と同じく通常の引用になり、`[!NOTE]` の文字が残ります。こう書くと

```markdown
- > [!NOTE]
  > リストの項目の中の引用です。

> > [!WARNING]
> > 引用の中の引用です。
```

こう出ます

- > [!NOTE]
  > リストの項目の中の引用です。

> > [!WARNING]
> > 引用の中の引用です。

→ [対応する Markdown 記法](./markdown.md#github-alerts)

## 脚注と絵文字

こう書くと

```markdown
本文に脚注を付けます[^1]。名前を付けることもできます[^note]。

[^1]: 1 つ目の脚注。
[^note]: 2 つ目の脚注。表示は `[2]` になります。
```

こう出ます。**脚注の一覧はこの文書の末尾にあります。**

本文に脚注を付けます[^1]。名前を付けることもできます[^note]。

絵文字はこう書くと

```markdown
:sparkles: :rocket: :warning: :nosuchemoji:
```

こう出ます。**知らないショートコードはそのまま文字として残ります。**

:sparkles: :rocket: :warning: :nosuchemoji:

→ [対応する Markdown 記法](./markdown.md#脚注と絵文字)

## 数式

こう書くと

```markdown
インライン数式は $E = mc^2$ と $x_1 + x_2 = y$ のように書きます。日本語の間では、値$`a`$のように囲むと、GitHub でも数式になります。

$$\int_{0}^{\infty} e^{-x^2} dx = \frac{\sqrt{\pi}}{2}$$
```

こう出ます

インライン数式は $E = mc^2$ と $x_1 + x_2 = y$ のように書きます。日本語の間では、値$`a`$のように囲むと、GitHub でも数式になります。

$$\int_{0}^{\infty} e^{-x^2} dx = \frac{\sqrt{\pi}}{2}$$

コードブロック形式でも書けます。

````markdown
```math
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
```
````

```math
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
```

**通貨表記は数式になりません。** 次の行の `$100` と `$200` はそのまま出ます。

商品 A は $100 で、商品 B は $200 です。

下付き文字を含む $x_1 + x_2 = y$ も、`_` が強調として解釈されることはありません。

→ [対応する Markdown 記法](./markdown.md#数式)

## Mermaid 図

こう書くと

````markdown
```mermaid
flowchart TD
    A[開始] --> B{Markdown?}
    B -->|はい| C[描画]
    B -->|いいえ| D[エラー表示]
    C --> E[完了]
    D --> E
```
````

こう出ます

```mermaid
flowchart TD
    A[開始] --> B{Markdown?}
    B -->|はい| C[描画]
    B -->|いいえ| D[エラー表示]
    C --> E[完了]
    D --> E
```

同梱している Mermaid が対応する図種別はすべて使えます。

```mermaid
sequenceDiagram
    participant U as 利用者
    participant A as MarkView
    participant R as Renderer
    U->>A: ファイルを開く
    A->>R: 変換を依頼
    R-->>A: HTML
    A-->>U: 表示
```

```mermaid
pie title 構成比
    "Go" : 55
    "JavaScript" : 30
    "CSS" : 15
```

**図はテーマに追従します。** `Ctrl+Shift+T` で切り替えて確かめてください。
ツールバーの図の見た目のボタンで、白黒（`Mono`）や色を選ぶこともできます（[使い方](./usage.md#図の見た目を選ぶ)）。
コピーボタンを押すと、描画された図ではなく**元の Mermaid ソース**がコピーされます。

→ [対応する Markdown 記法](./markdown.md#mermaid-図)

## PlantUML 図

> [!IMPORTANT]
> **この節だけは GitHub と見え方が違います。** GitHub は PlantUML を描画せず、
> コードブロックのまま表示します。**MarkView で図が出て、GitHub で出ないのは正常です。**

こう書くと

````markdown
```plantuml
@startuml
participant 利用者
participant MarkView
利用者 -> MarkView : ファイルを開く
MarkView --> 利用者 : 表示
@enduml
```
````

こう出ます

```plantuml
@startuml
participant 利用者
participant MarkView
利用者 -> MarkView : ファイルを開く
MarkView --> 利用者 : 表示
@enduml
```

クラス図も描けます。こちらは内部で Graphviz を使うため、1 枚あたり少し時間がかかります。

```plantuml
@startuml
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

**構文に誤りがあると、PlantUML が描いたエラー図がそのまま出ます。**

```plantuml
@startuml
Alice -> : 宛先がない
@enduml
```

**`!theme` に名前だけを書くと、PlantUML に組み込まれたテーマで描きます。**

```plantuml
@startuml
!theme cerulean
利用者 -> MarkView : ファイルを開く
MarkView --> 利用者 : 表示
@enduml
```

**取り込み指令（`!include` 系）は使えません。** 図にはならず、理由と元のソースが出ます。
外部への接続は行いません。

```plantuml
@startuml
!include shared/common.puml
Alice -> Bob : hi
@enduml
```

**図はテーマに追従します。** `Ctrl+Shift+T` で切り替えて確かめてください。
コピーボタンを押すと、描画された図ではなく**元の PlantUML ソース**がコピーされます。

→ [対応する Markdown 記法](./markdown.md#plantuml-図)

## WaveDrom 図

> [!IMPORTANT]
> **この節も GitHub と見え方が違います。** GitHub は WaveDrom を描画せず、
> コードブロックのまま表示します。**MarkView で図が出て、GitHub で出ないのは正常です。**

信号の波形を、JSON に似た書き方（WaveJSON）で書きます。こう書くと

````markdown
```wavedrom
{ signal: [
  { name: "clk",   wave: "p......" },
  { name: "data",  wave: "x.345x.", data: ["D0", "D1", "D2"] },
  { name: "valid", wave: "0.1..0." }
] }
```
````

こう出ます

```wavedrom
{ signal: [
  { name: "clk",   wave: "p......" },
  { name: "data",  wave: "x.345x.", data: ["D0", "D1", "D2"] },
  { name: "valid", wave: "0.1..0." }
] }
```

ビットの配置（`reg`）と論理回路（`assign`）も描けます。

```wavedrom
{ reg: [
  { bits: 7, name: "opcode" },
  { bits: 5, name: "rd" },
  { bits: 4, name: "func" }
] }
```

```wavedrom
{ assign: [
  ["out", ["|", ["&", "a", "b"], "c"]]
] }
```

**式や関数で書いた原文は描けません。** 原文をプログラムとして実行しないためです。図にはならず、理由と元のソースが出ます。

```wavedrom
{ signal: [ { name: "clk", wave: "p" + "....." } ] }
```

**図はテーマに追従します。** `Ctrl+Shift+T` で切り替えて確かめてください。
コピーボタンを押すと、描画された図ではなく**元の WaveJSON**がコピーされます。

→ [対応する Markdown 記法](./markdown.md#wavedrom-図)

## リンクと画像

こう書くと

```markdown
- [同じフォルダの文書へ](./usage.md)（同じウィンドウで開く）
- [外部サイトへ](https://commonmark.org/)（既定のブラウザで開く）
- [画像を開く](./img/sample.png)（同じウィンドウで、画像のファイルとして開く）
- <https://github.com/kznagamori/go_MarkView>（自動リンク）
```

こう出ます。**リンクには常に下線が引かれます。**

- [同じフォルダの文書へ](./usage.md)（同じウィンドウで開く）
- [外部サイトへ](https://commonmark.org/)（既定のブラウザで開く）
- [画像を開く](./img/sample.png)（同じウィンドウで、画像のファイルとして開く）
- <https://github.com/kznagamori/go_MarkView>（自動リンク）

画像へのリンクは、MarkView では画像のファイルとして開きます（`Alt+←` で戻れます）。GitHub では画像のページが開きます。

画像はこう書くと

```markdown
![横長のサンプル画像](./img/sample.png)
```

こう出ます。**本文幅を超える画像は縦横比を保って縮小されます**（原寸は 800 × 160）。

![横長のサンプル画像](./img/sample.png)

存在しない画像は、代替テキストとプレースホルダになります。
**これ以降の描画は止まりません。**

![ここには何もありません](./img/nosuchimage.png)

→ [対応する Markdown 記法](./markdown.md#リンクと画像)

## 生 HTML

許可された要素はそのまま使えます。こう書くと

```markdown
<kbd>Ctrl</kbd> + <kbd>F</kbd> で検索します。

H<sub>2</sub>O と E = mc<sup>2</sup>、<mark>強調</mark>、<abbr title="GitHub Flavored Markdown">GFM</abbr>。
```

こう出ます

<kbd>Ctrl</kbd> + <kbd>F</kbd> で検索します。

H<sub>2</sub>O と E = mc<sup>2</sup>、<mark>強調</mark>、<abbr title="GitHub Flavored Markdown">GFM</abbr>。

取り消し線はタグでも書けます。こう書くと

```markdown
<del>del</del>・<s>s</s>・<strike>strike</strike> のタグで取り消し線になります。
```

こう出ます。**編集モードで付ける取り消し線は `<del>` です。**

<del>del</del>・<s>s</s>・<strike>strike</strike> のタグで取り消し線になります。

表は、セルの結合（`colspan` / `rowspan`）・寄せ（`align` / `valign`）・幅（`width`）を、GitHub と同じ範囲で書けます。こう書くと

```markdown
<table>
<tr><th rowspan="2">品名</th><th colspan="2">数量</th></tr>
<tr><th>1 月</th><th>2 月</th></tr>
<tr><td>りんご</td><td align="right">10</td><td align="right">20</td></tr>
<tr><td>みかん</td><td colspan="2" align="center">集計中</td></tr>
</table>
```

こう出ます

<table>
<tr><th rowspan="2">品名</th><th colspan="2">数量</th></tr>
<tr><th>1 月</th><th>2 月</th></tr>
<tr><td>りんご</td><td align="right">10</td><td align="right">20</td></tr>
<tr><td>みかん</td><td colspan="2" align="center">集計中</td></tr>
</table>

画像の大きさは、`width` / `height` に数か `px`・`%` で書けます。こう書くと

```markdown
<img src="./img/sample.png" alt="本文の幅の半分の画像" width="50%">
```

こう出ます。`%` は、画像を置いた所の幅に対する割合です。

<img src="./img/sample.png" alt="本文の幅の半分の画像" width="50%">

`<picture>` を使うと、Light と Dark で違う画像を出せます。こう書くと

```markdown
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./img/theme-dark.png">
  <img src="./img/theme-light.png" alt="テーマの名前を書いた画像">
</picture>
```

こう出ます。**`Ctrl+Shift+T` でテーマを切り替えると、`LIGHT` の画像と `DARK` の画像が入れ替わります。**

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./img/theme-dark.png">
  <img src="./img/theme-light.png" alt="テーマの名前を書いた画像">
</picture>

文字色は、`span` の `color` に決まった 7 色の値を書いたものだけが付きます。こう書くと

```markdown
<span style="color: #d1242f">赤</span>・<span style="color: #bc4c00">橙</span>・<span style="color: #9a6700">黄</span>・<span style="color: #1a7f37">緑</span>・<span style="color: #0969da">青</span>・<span style="color: #8250df">紫</span>・<span style="color: #59636e">灰</span>
```

こう出ます。**Dark テーマでは Dark 向けの色で描きます。GitHub では色が付かず、文字だけが残ります**
（GitHub は `style` を取り除くため）。

<span style="color: #d1242f">赤</span>・<span style="color: #bc4c00">橙</span>・<span style="color: #9a6700">黄</span>・<span style="color: #1a7f37">緑</span>・<span style="color: #0969da">青</span>・<span style="color: #8250df">紫</span>・<span style="color: #59636e">灰</span>

危険な要素と属性は**黙って取り除きます**。次の 2 行のソースには `<script>` と
`onclick` 属性が書かれていますが、**どちらも働きません**（エラーにもなりません）。`<script>` は、GitHub と同じく、
タグごと文字として出ます。

<script>console.log("これは実行されません");</script>

<span onclick="alert(1)">この文字は残りますが、クリックしても何も起きません。</span>

`lang` を付けた `<pre>` は、その言語のコードブロックと同じに出ます。

<pre lang="go">fmt.Println("pre lang の見本")</pre>

生 HTML の目印へ移れます: [この下の目印へ](#showcase-mark)

<a id="showcase-mark"></a>ここが `<a id>` で付けた目印です。

→ [対応する Markdown 記法](./markdown.md#生-html)

## コメント

HTML のコメントは、本文に出ません。**決まった形のものは、MarkView ではコメントとして読めます。** この文書のファイルの末尾には、こう書いてあります

```markdown
<!-- L720 [yellow] "この段落の「[印を付けた文字]」に": これがコメントの文です。 -->
```

`Ctrl+Shift+K` かツールバーのコメントのボタン（吹き出し）を押すと、本文の右端に黄色い●が出ます。●を押すと、コメントの文が読めます。

この段落の「印を付けた文字」に、コメントが付いています。

**GitHub では何も出ません。** ただし、ファイルの原文を見れば誰でも読めます。

→ [対応する Markdown 記法](./markdown.md#コメント)

## Front Matter

こう書くと

```markdown
---
title: 記法の見本
description: docs/markdown.md に対応する実物の見本
---

# 記法の見本
```

**既定では、本文には何も出ません。** この文書の 1 行目がまさにそれです。
ツールバーの Front Matter のボタン（`Ctrl+Shift+F`）を押すと、表 → 原文 の順に見せ方が変わります。
`GitHub view` の間は、GitHub と同じく表で出ます。
`title` があってもウィンドウタイトルには使わず、タイトルは常にファイル名（`showcase.md`）です。

→ [対応する Markdown 記法](./markdown.md#front-matter)

## 段落中の改行

こう書くと

```markdown
この行のあとに単純な改行を入れています。
次の行は続けて表示されます。

この行の末尾には半角スペースを 2 個置いています。  
ここで改行されます。

バックスラッシュでも改行できます。\
ここでも改行されます。
```

こう出ます

この行のあとに単純な改行を入れています。
次の行は続けて表示されます。

この行の末尾には半角スペースを 2 個置いています。  
ここで改行されます。

バックスラッシュでも改行できます。\
ここでも改行されます。

→ [対応する Markdown 記法](./markdown.md#文字コードと改行)

---

## この文書に無いもの

次の 2 つは、正常なファイルの中では見せられません。

| 事項 | 確かめ方 |
| --- | --- |
| 不正な UTF-8 の置換 | `testdata/e2e/broken/invalid-utf8.md` を開くと、`�` に置き換わり、ステータスに警告が出ます |
| 大きなファイルの確認画面 | `go run ./scripts/gentestdata` で作られる `testdata/e2e/generated/large-12mb.md` を開きます |

---

- 記法の規則は [対応する Markdown 記法](./markdown.md) を参照してください。
- 操作方法は [使い方](./usage.md) を参照してください。

[^1]: 1 つ目の脚注です。本文の `[1]` から飛んできて、`↩` で戻れます。
[^note]: 2 つ目の脚注です。ソースでは `[^note]` と名前を付けていますが、**表示は出現順の `[2]`** になります。

<!-- L720 [yellow] "この段落の「[印を付けた文字]」に": これがコメントの文です。 -->
