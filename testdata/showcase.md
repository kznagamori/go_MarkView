---
title: MarkView Showcase
description: 対応するすべての Markdown 記法を網羅した検証用ファイル
link: https://example.com/front-matter
formula: 値の中の式 $E = mc^2$ と $\sum_i x_i$
"キーの中の式 $k$": 文字のままの$100$
nested: { outer: { inner: 入れ子の表の中の表 } }
---

# MarkView Showcase

このファイルは **MarkView が対応するすべての Markdown 記法**を 1 枚に集めたものです（BR-053）。
用途は 2 つあります。

1. `renderer` のゴールデンテスト（UT-214）で、意図しない描画変化を機械的に検出する。
2. GitHub 上の表示と MarkView の表示を目視で並べて比較する（MD-002）。

そのため **GitHub でもそのまま読める内容**にしてあります。

---

## 見出し（MD-020）

### レベル 3

#### レベル 4

##### レベル 5

###### レベル 6

Setext 形式の見出し
===================

Setext 形式のレベル 2
---------------------

## アンカー（MD-021）

見出しのアンカーは GitHub 互換の規則で作ります。

## アンカー（MD-021）

同じ見出しが 2 回現れた場合、2 つ目には連番が付きます。

### What's New?

### 1. はじめに

### foo_bar-baz

### İçindekiler

### 第1章　全角空白

### Ⅰ 概要・〇・Ⓐ・全角＿下線・①

### ⚠️ 注意

### हिन्दी と ภาษาไทยที่นี่

### ![見本](images/sample.png) 画像の隣

### :rocket: 絵文字の名前

### 数式 $O(\log N)$ の中身

### 文字で出す <title> の名前

記号や結合文字の残し方も GitHub と同じです。次のリンクは、上の見出しと、脚注の節の見出しへ移ります。

- [İ](#i̇çindekiler)・[全角空白](#第1章全角空白)・[ローマ数字](#ⅰ-概要〇ⓐ全角＿下線)・[注意の記号](#%EF%B8%8F-注意)
- [ヒンディー語とタイ語](#हिन्दी-と-ภาษาไทยที่นี่)・[画像の隣](#-画像の隣)・[絵文字の名前](#rocket-絵文字の名前)
- [数式](#数式-olog-n-の中身)・[文字で出すタグ](#文字で出す-title-の名前)・[脚注の参照](#参照のある見出し3)

生 HTML で書いた見出しも、同じ規則でアンカーを持ちます。連番は、`#` の見出しと合わせて上から数えます。

<h4 align="center">寄せた見出し</h4>

#### 寄せた見出し

<h5 id="own-anchor">
  字下げと <code>id</code> のある見出し
</h5>

- [1 つ目](#寄せた見出し)・[2 つ目](#寄せた見出し-1)・[書き手の id](#own-anchor)・[字下げの分のハイフン](#--字下げと-id-のある見出し)

## リスト（MD-022）

- 順序なしリスト
- 2 つ目の項目
  - 入れ子の項目
    - さらに入れ子
- 3 つ目の項目

1. 順序付きリスト
2. 2 つ目
   1. 入れ子の順序付き
   2. その 2
3. 3 つ目

- [x] 完了したタスク
- [ ] 未完了のタスク
- [ ] チェックボックスは読み取り専用

項目の間を空行で分けたタスクリストです。行頭の黒丸や番号は出ません。

- [ ] 空行で分けたタスク

- [x] 空行で分けた完了したタスク

1. [ ] 番号付きの、空行で分けたタスク

2. [ ] 番号付きの 2 つ目のタスク

段落で区切った後に `3.` から書いた番号付きリストは、3 から番号を振られます。

3. 3 から始まる番号付きリスト
4. その次の項目

用語
: 定義リストは CommonMark の範囲外のため、対応しません。

## 引用（MD-023）

> 引用です。
>
> 段落を分けた引用。

> 引用の中の入れ子
>
> > さらに内側の引用

> 引用の中のリスト
>
> - 項目 1
> - 項目 2

## 表（MD-024）

| 左寄せ | 中央寄せ | 右寄せ | 既定 |
| :--- | :---: | ---: | --- |
| a | b | c | d |
| `code` | **強調** | [リンク](https://example.com) | 100 |
| セル内の \| | ~~打消し~~ | *斜体* | — |

見出しの列が区切りの行より少ないと、表にならず、書いた文字のまま出ます。

| 見出しが 1 つだけ |
| --- | --- |
| 値の 1 つ目 | 値の 2 つ目 |

表のすぐ次の行に番号の項目を書くと、空行が無くても、表はそこで終わります。

| 名前 | 値 |
| --- | --- |
| 表の最後の行 | 1 |
2. 表の外の 2 番

リストの項目のすぐ次の行に、空行も字下げも無しで表を書くと、表にならず、書いた文字のまま出ます。引用も同じです。

- 項目の文字
| 項目のすぐ次の見出し | 値 |
| --- | --- |
| 項目の値 | 1 |

> | 引用の中の見出し | 値 |
| --- | --- |
| 引用の値 | 1 |

引用や項目の中の表のすぐ次の行で `>` や字下げが足りないと、表はそこで終わり、その行は外の段落になります。

> | 引用の中の表 | 値 |
> | --- | --- |
> | 引用の最後の行 | 1 |
| 引用の外の行 | 2 |

見出しの行だけの表がある項目の後ろに別の項目を続けると、リスト全体の行間が空きます。

- 表の前の項目
- | 見出しだけの表 | 値 |
  | --- | --- |
- 表の後ろの項目

## 水平線・段落・改行（MD-025）

段落は空行で区切ります。

行末に空白を 2 つ置くと  
その位置で改行します。

バックスラッシュでも\
改行できます。

**太字の中に **もう 1 つ** 太字を書く**と、全体で 1 つの太字になります。

***

___

## 折りたたみ（MD-026）

<details>
<summary>クリックで開く</summary>

折りたたみの中にも Markdown を書けます。

- 項目 1
- 項目 2

</details>

<details open>
<summary>はじめから開いている折りたたみ</summary>

`open` を書いた折りたたみは、開いた状態で出ます。三角を押すと閉じます。

</details>

<details>
<summary><h2>見出しを題にした折りたたみ</h2></summary>

題に書いた見出しは、三角の横に並び、下線が付きません。

</details>

- <details><summary>リストの項目に書いた折りたたみ</summary>

  黒丸・三角・題が、重ならずに並びます。

  </details>

1. <details><summary>番号の項目に書いた折りたたみ</summary>

   番号・三角・題が、重ならずに並びます。

   </details>

## コードブロック（MD-030, MD-031, MD-032）

```go
package main

import "fmt"

func main() {
	fmt.Println("hello")
}
```

```python
def greet(name: str) -> None:
    print(f"hello, {name}")
```

```diff
@@ -1,2 +1,2 @@
- 削除された行
+ 追加された行
  変わらない行
```

Markdown のコードブロックです。見出しの行は太字の青になります。水平線の行を太字にするのは GitHub だけです。

```markdown
# 見出し 1

## 見出し 2

本文と **太字** です。

***
---
___
```

```
言語指定のないコードブロック
ハイライトは適用されません
```

```nosuchlanguage
未知の言語もエラーにせず、ハイライトなしで表示します
```

    インデント形式のコードブロック
    4 スペースで始めます

~~~
チルダ 3 つのフェンスも使えます
~~~

インラインコードは `fmt.Println("x")` のように書きます（MD-033）。
バッククォートを含む場合は `` ` `` のように囲みを増やします。

引用の中のコードブロックです。文字の色は、引用の外のコードブロックと同じです。

> 引用の文字は薄い色です。
>
> ```
> 引用の中のコードブロック
> 言語は指定していません
> ```

リストの項目がコードブロックから始まるときも、黒丸と番号が出ます。高さは、コードの 1 行目と同じです。

- ```sh
  echo 1
  ```
- 1. ```
     入れ子の項目
     ```
- <pre>HTML で書いたコード</pre>

中身が空のコードブロックも、コピーボタンの収まる高さになります。

```
```

```sh
```

## GitHub Alerts（MD-040）

> [!NOTE]
> 補足情報です。

> [!TIP]
> 知っていると役立つ情報です。

> [!IMPORTANT]
> 見落とすと困る情報です。

> [!WARNING]
> 注意が必要な情報です。

> [!CAUTION]
> 危険を伴う情報です。

> [!SOMETHING]
> 種別として認識できない場合は、通常の引用として描画します。

リストの項目や引用の中に書いた Alert は、GitHub と同じく通常の引用として描画します（入れ子にできません）。

- > [!NOTE]
  > リストの項目の中の引用です。

> > [!WARNING]
> > 引用の中の引用です。

種別の行の終わりに `\`（強制改行）・`<br>`・注釈を書いても、種別と同じ行に `<br>` を挟んで本文を書いても、Alert です。

> [!NOTE]\
> 種別の行の終わりに `\` を書いた Alert です。

> [!TIP]<br>
> 種別の行の終わりに `<br>` を書いた Alert です。

> [!IMPORTANT]<br>種別と同じ行に本文を書いた Alert です。

> [!WARNING]<!-- 注釈 -->
> 種別の行の終わりに注釈を書いた Alert です。

> \[!CAUTION]
> 開きの角括弧の前に `\` を書いた Alert です。

> [!NOTE\]
> 閉じの角括弧の前に `\` を書いた Alert です。

> &#91;!TIP]
> 開きの角括弧を文字参照で書いた Alert です。

種別の後ろに文字や空白が残るものは、通常の引用です。

> [!NOTE] 種別と同じ行に、そのまま文字を書いた引用です。

> [!NOTE] <br>
> 空白の後ろに `<br>` を書いた引用です。

> [!NOTE]<!-- 注釈 -->注釈の後ろに文字を書いた引用です。

HTML の要素の中に、空行をはさんで書いたものは、すぐ外の要素で決まります。`details` と `div` の中では、通常の引用です。

<details open>
<summary>折りたたみ</summary>

> [!NOTE]
> 折りたたみの中に書いた引用です。

</details>

<div align="center">

> [!TIP]
> `div` の中に書いた引用です。

</div>

表のセルと `dd` の中では、Alert です。

<table>
<tr>
<td>

> [!IMPORTANT]
> 表のセルの中に書いた Alert です。

</td>
</tr>
</table>

<dl>
<dt>用語</dt>
<dd>

> [!WARNING]
> `dd` の中に書いた Alert です。

</dd>
</dl>

- リストの項目の中の、表のセルに書いたもの:

  <table>
  <tr>
  <td>

  > [!CAUTION]
  > リストの項目の中の、表のセルに書いた引用です。

  </td>
  </tr>
  </table>

本文の無いものは、通常の引用です。何も書いていないものと、注釈だけのものです。

> [!NOTE]

> [!TIP]
> <!-- 本文は、まだ書いていません -->

次の行に、`<br>` だけを書いたものです。

> [!IMPORTANT]
> <br>

## 脚注（MD-050）

脚注への参照です[^1]。もう 1 つ[^note]。

### 参照のある見出し[^slug]

[^1]: 1 つ目の脚注。
[^note]: 名前付きの脚注。**強調**も使えます。
[^slug]: 見出しから参照した脚注。番号は、見出しのアンカーにも入ります（MD-021）。

## 絵文字（MD-051）

ショートコードは :sparkles: :rocket: :warning: のように書きます。
絵文字そのもの 🎉 も表示できます。

GitHub が少し大きく出すもの: :warning: ⚠️ ✈️ ▶️ 🅰️ Ⓜ️。まわりの文字と同じ大きさのもの: ⚠ ❤️。つないだ絵文字 🧑‍✈️ は、中の飛行機だけが大きくなります。

太字の中の **注意 ⚠️ です** と、斜体の中の *注意 ⚠️ です*。

| 印 | 意味 |
| --- | --- |
| ⚠️ | 注意 |
| ▶️ | 次へ |

文字のすぐ後ろに書いたショートコードは、文字のままです。1 つの続いた文字の中では、最初の 1 つがすべてを決めます。

- 完了:tada: と（:tada:）
- :tada: 完了:tada: と（:tada:）
- **重要**:warning: と、下線をエスケープした :white\_check\_mark:

文字で出すタグ（MD-072）も、続いた文字のうちです。タグのすぐ後ろのものは、文字のままです。

- 題は <title>:tada:</title> です
- 題は <title> :tada:</title> です

HTML の中に書いたショートコードも絵文字になります。決まりは同じです。コードの中のものは、文字のままです。

<table>
  <tr><td>:rocket: と :warning:</td><td>（:rocket:）</td><td>:sparkles:<b>と:rocket:</b></td><td><code>:rocket:</code></td></tr>
</table>

HTML のコードの中で空行をはさんでも、文字のまま出ます。

<div><pre><code>:rocket: a

b :rocket: :sparkles:</code></pre></div>

<h4>:memo: HTML の見出し</h4>

## 数式（MD-060）

インライン数式は $E = mc^2$ のように書きます。
下付き文字を含む $x_1 + x_2 = y$ も、強調として解釈されません。

通貨表記の $100 と $200 は数式になりません。

変数の名前の $HOME/bin:$PATH と $_GET,$_POST、金額の範囲の $5-$10 も、書いたとおりの文字で出ます。
数式の直後に英数字が続く $k$NN も文字のまま出ます（GitHub と同じです）。
価格の $5 の後ろに書いた $x^2 + 1$ は、数式になります。HTML のタグで書いたコードの <code>$a_1$</code> と、離して書いた <code>$</code> と <code>$</code> は、文字のまま出ます。

タグをはさんだドル記号どうしも、数式になりません。<tt>$NAME</tt> と <tt>${NAME}</tt>、<b>$</b> 3 から <b>$</b> 5 まで。

日本語の直後の数式$f(x)$や、*斜体の中の $a$* は、既定の表示では数式になり、`GitHub view` では GitHub と同じ文字のまま出ます。
下付きの波かっこが続く $\text{S}_{F}$ と $\Sigma_{F}$ も同じです（GitHub は `_` を斜体の記号として読み、記号も消えます）。HTML のタグで書いた <b>太字の $b_1$</b> と <em>斜体の $c_1$</em> と <a href="https://example.com/">リンクの $d_1$</a> の中も同じです。

バッククォートで囲んだ $`x_1 + x_2`$ も数式です。日本語の間の値$`a`$も、すぐ後ろに英字が続く $`i`$th も、どちらの表示でも数式になります。文字参照の `&lt;` で書いた $a_1 &lt; a_2$ も、どちらの表示でも `<` の式になります。

書いた `\` を GitHub が落とす数式もあります。集合 $\{x_1, x_2\}$ と、幅を空けた $a\,b$ は、既定の表示では書いたとおりに出て、`GitHub view` では GitHub と同じく波かっこと幅が消えます。
バッククォートで囲んだ $`\{x_1, x_2\}`$ は、どちらの表示でも書いたとおりに出ます。行の終わりの `\\` は、GitHub でも改行になります。

$$
\begin{aligned}
S &= \{a, b\} \\
T &= \{c\,d\}
\end{aligned}
$$

ブロック数式:

$$\int_{0}^{\infty} e^{-x^2} dx = \frac{\sqrt{\pi}}{2}$$

コードブロック形式のブロック数式:

```math
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
```

段落の途中の、自分の行だけに書いたブロック数式は、既定の表示では独立した行に描きます（GitHub と `GitHub view` では、文の中に出ます）:
$$a^2 + b^2 = c^2$$
続きの文です。記号だけの行で囲んだものも同じです（GitHub では、書いたとおりの文字で出ます）:
$$
\frac{1}{1 + x}
$$
ここまでが 1 つの段落です。

文の途中に書いた $$e^{i\pi} + 1 = 0$$ は、どちらの表示でも文の中に出ます。行をまたいで書いた $x_1 +
x_2$ も数式です。

$$x + y = 5$$
$$x - y = 1$$

数式のほかに、文字の無いタグや強制改行があっても同じです（GitHub と `GitHub view` では、`<br>` は消えます）:

$$
f = \frac{1}{2}
$$
<br>

$$g_1 = 1$$  
$$g_2 = 2$$

閉じの記号と同じ行に、文字の無いタグや注釈だけを続けても同じです:

$$
h = \frac{1}{2}
$$ <br>

$$k_1 = 1$$ <!-- 式の後ろの注釈 -->

$$k_2 = 2$$<br>
同じ段落に文があると、GitHub と `GitHub view` では文の中に出ます。

- リストの中のブロック数式
  $$n! + 1$$

リストの項目や折りたたみの中で、段落の全体に書いたブロック数式も、既定の表示では独立した行に描きます（GitHub と `GitHub view` では文の中に、記号だけの行で囲んだものは文字のまま出ます）:

1. 項目の中の段落です。

   $$\{a\} = \frac{1}{2}$$

   $$
   b = \frac{1}{2}
   $$

<details open>
<summary>折りたたみの中のブロック数式</summary>

$$c = \frac{1}{2}$$

$$d_1 = 1$$
$$d_2 = 2$$

</details>

<ul><li><p>$$e = \frac{1}{2}$$</p></li></ul>

リストの項目が式から始まるときも、項目の印（黒丸と番号）は式の左に出ます:

- $$m_1 = \frac{1}{2}$$
- - $$m_2 = 2$$

` ```math ` で書いた式から始まる項目も同じです（同じリストに `$` の数式があると、GitHub はコードのまま出すので、リストを分けています）:

- ```math
  m_3 = 3
  ```

Alert の種別の次に、式だけを書いたものも、どちらの表示でも独立した行に描きます:

> [!NOTE]
> $$h_1 = \frac{1}{2}$$

> [!TIP]<br>$$h_2 = 2$$

> [!IMPORTANT]
> 前に文があると、GitHub と `GitHub view` では文の中に出ます。
> $$h_3 = 3$$

HTML の中に書いた数式も描きます。表のセルでは文の中に、段落の全体に書いた `$$` は独立した行に出ます。

<table>
  <tr><th>名前</th><th>式</th></tr>
  <tr><td>質量とエネルギー</td><td>$E = mc^2$</td></tr>
  <tr><td>大小（文字参照と <code>\,</code>）</td><td>$x_1 \, \lt \, \{x_2\} &lt; x_3$</td></tr>
  <tr><td>空き（<code>\,</code> <code>\:</code> <code>\;</code>）</td><td>$x_1 \, + \: x_2 \; + \, x_3 \: = \; x_4$</td></tr>
  <tr><td>総和</td><td>$$\sum_{i=1}^{n} i$$</td></tr>
</table>

<p align="center">
  $a^2 + b^2 = c^2$
</p>

<p>$$\int_{0}^{1} x \, dx = \frac{1}{2}$$</p>

<div>段落でも表でもない所に書いた $y_1 + y_2$ は、GitHub では文字のまま出ます。</div>

<p>段落の中でも、<b>太字の要素の $z_1 + z_2$</b> は同じです。どちらも、既定の表示では数式になります。</p>

HTML のコードの中で空行をはさんでも、`$` は文字のまま出ます。

<div><pre><code>$a_1$

$b_1$ と $$c_1$$</code></pre></div>

## リンク（MD-070）

- インラインリンク: [GitHub](https://github.com)
- タイトル付き: [GitHub](https://github.com "GitHub のトップページ")
- 参照リンク: [参照形式][ref]
- 自動リンク: https://example.com
- 山括弧の自動リンク: <https://example.com>
- メールアドレス: <someone@example.com>
- 相対リンク: [同じディレクトリの文書](./other.md)
- アンカーリンク: [foo_bar-baz の節へ](#foo_bar-baz)
- 生 HTML の目印へのリンク: [id で付けた目印へ](#showcase-id) / [name で付けた目印へ](#showcase-name)
- 生 HTML のタグの直後の `www.`: <b>www.example.com</b>・<del>www.example.com</del>・<span style="color: #d1242f">www.example.com</span>（GitHub でも、どれもリンクになります）
- 裸の URL: サイト：https://example.com/a と サイト：www.example.com/b と 連絡先：someone@example.com と "https://example.com/c" と http://localhost:8080/d
- 後ろに日本語が続く裸の URL（GitHub は空白まで 1 つのリンクにします。`GitHub view` も同じです）: （https://example.com/a） と https://example.com/bを見る と https://example.com/wiki/日本語 と https://日本語.example/c
- リンクではない角括弧の中の URL: [https://example.com/a] と [www.example.com/b）を見る]
- リンクにならないもの: ahttps://example.com/a と 日本語www.example.com と https://example.a_b と someone@example.1
- 空白を含むパスへの生 HTML のリンク: <a href="other doc.md">空白を含むパス</a>

[ref]: https://example.com "参照リンクの定義"

<p id="showcase-id">生 HTML の <code>id</code> を付けた段落です。</p>

<a name="showcase-name"></a>生 HTML の <code>name</code> を付けた目印の後ろの文です。

行き先の無い <code>a</code>: <a name="showcase-name-text">文字を囲んだ目印</a>（本文と同じ色で、下線だけが付きます）と、<a title="行き先なし">title だけの a</a>（文字だけになります）。

行き先が空のリンク: [空の行き先]() と <a href="">生 HTML の空の行き先</a>（リンクの色で出て、押しても何も起きません）。先頭へのリンク: [先頭へ](#) と <a href="#">生 HTML の先頭へ</a>。

行き先の、最初の `/` より前に `:` があるリンク（GitHub は文字だけで出します。`GitHub view` も同じです。既定の表示ではリンクです）: [図 1](#fig:one "題") と [別の文書の式](other.md#eq:one) と <a href="#fig:one">生 HTML のリンク</a> と <a id="ref:one" href="#fig:one">id のあるもの</a>。`/` が先にあるものはリンクのままです: [別の文書の節](./other.md#sec:one)。図 1 は<span id="fig:one">ここ</span>です。

<div>生 HTML の中の裸の URL: （https://example.com/a） と https://example.com/bを見る と サイト：www.example.com/c と someone@example.com（メールは文字のまま）</div>

## 画像（MD-071）

ローカル画像（1x1 の透明 PNG のため、ほぼ見えません）:

![ローカル画像](images/sample.png)

リモート画像（存在しない URL のため、代替テキストが表示されます）:

![リモート画像の代替テキスト](https://example.com/nosuch.png)

画像をリンクで囲んだもの:

[![リンクされた画像](images/sample.png)](https://example.com)

## 生 HTML（MD-072）

キーボード操作は <kbd>Ctrl</kbd> + <kbd>C</kbd> のように書きます。

化学式 H<sub>2</sub>O、指数 x<sup>2</sup>、<mark>ハイライト</mark>、<ins>挿入</ins>、<abbr title="HyperText Markup Language">HTML</abbr>。

取り消し線は <strike>strike</strike>・<s>s</s>・<del>del</del> のタグでも書けます。

文字色は <span style="color: #d1242f">赤</span>・<span style="color: #bc4c00">橙</span>・<span style="color: #9a6700">黄</span>・<span style="color: #1a7f37">緑</span>・<span style="color: #0969da">青</span>・<span style="color: #8250df">紫</span>・<span style="color: #59636e">灰</span> の 7 色です（GitHub は `style` を落とすため、色が付きません）。

<table>
<thead><tr><th>生 HTML の表</th><th>2 列目</th></tr></thead>
<tbody><tr><td>a</td><td>b</td></tr></tbody>
</table>

セルを結合した表です（`colspan` と `rowspan`）。

<table>
<thead>
<tr><th rowspan="2">品名</th><th colspan="2">数量</th></tr>
<tr><th>1 月</th><th>2 月</th></tr>
</thead>
<tbody>
<tr><td rowspan="2">りんご</td><td>10</td><td>20</td></tr>
<tr><td colspan="2">2 列を結合したセル</td></tr>
</tbody>
</table>

列の幅（`width`）と、文字の上下の位置（`valign`）と、大文字で書いた寄せ（`align="CENTER"`）を指定した表です。

<table>
<thead>
<tr><th width="160">幅を指定した列</th><th>上</th><th>下</th><th>横の位置</th></tr>
</thead>
<tbody>
<tr><td>1 行目<br>2 行目<br>3 行目</td><td valign="top">top</td><td valign="bottom">bottom</td><td>上の行の長い文字です。下の行の短い文字の寄せが分かります</td></tr>
<tr><td>a</td><td>b</td><td>c</td><td align="CENTER">中央</td></tr>
<tr><td>a</td><td>b</td><td>c</td><td>下の行の長い文字です。上の行の短い文字の寄せが分かります</td></tr>
</tbody>
</table>

列の幅を、小数の割合（`14.28%`）と `px`（`300px`）で指定した表です。1 列目は表の幅の 7 分の 1、2 列目は 300px の幅になります。

<table>
<tr><td width="14.28%">14.28%</td><td width="300px">300px</td><td>残りの幅</td></tr>
</table>

セルの中に、空行をはさんで書いた表です。1 行目と 2 行目は、同じ高さになります。見出しとコードブロックの下だけ、少し空きます。

<table>
<tr><td>

空行をはさんで書いた段落

</td></tr>
<tr><td>普通に書いた段落</td></tr>
<tr><td>

- 空行をはさんで書いたリスト

</td></tr>
<tr><td>

#### 空行をはさんで書いた見出し

</td></tr>
<tr><td>

```go
x := 1
```

</td></tr>
</table>

項目の間に、空行をはさんで書いたリストです。下の詰めて書いたリストと、項目の間隔が同じになります。

<ul>

<li>空行をはさんで書いた項目 1</li>

<li>空行をはさんで書いた項目 2</li>

<li>空行をはさんで書いた項目 3</li>

</ul>

<ul>
<li>詰めて書いた項目 1</li>
<li>詰めて書いた項目 2</li>
<li>詰めて書いた項目 3</li>
</ul>

生 HTML の `<pre>` のうち、すぐ中が `<code>` のものには、`GitHub view` でコピーボタンが付きます。中が文字だけのものには付きません。引用・Alert・セルの最後に置いたとき、下に余白が残るのも `<code>` の入ったものだけです。

<pre><code>code の入った pre</code></pre>

<pre>文字だけの pre</pre>

> [!NOTE]
> Alert の最後に、code の入った pre を置いた見本です。
>
> <pre><code>code の入った pre</code></pre>

> [!NOTE]
> Alert の最後に、文字だけの pre を置いた見本です。
>
> <pre>文字だけの pre</pre>

> 引用の最後に、code の入った pre を置いた見本です。
>
> <pre><code>code の入った pre</code></pre>

> 引用の最後に、文字だけの pre を置いた見本です。
>
> <pre>文字だけの pre</pre>

<table>
<tr><td><p>セルの最後</p><pre><code>code の入った pre</code></pre></td></tr>
<tr><td><p>セルの最後</p><pre>文字だけの pre</pre></td></tr>
</table>

<img src="images/sample.png" align="RIGHT" width="64"> 画像を右に寄せた見本です。画像は右の端に出て、この段落の文字は画像の左側に回り込みます。回り込んでいることが分かるように、画像の高さよりも長い文章にしてあります。広い画面でも 3 行以上になる長さです。画像の下まで文章が続くと、そこから先の行は、また本文の幅いっぱいに並びます。属性の値は大文字で書いてありますが、小文字で書いたときと同じように扱われます。GitHub でも、同じ位置に画像が出て、同じように文字が回り込みます。

<img src="images/sample.png" align="left" width="2000" height="40"> 本文の幅より広い画像を、左に寄せた見本です。画像は本文の幅いっぱいに出て、左右の端が本文の端にそろいます。この段落の文字は、画像の下から始まります。

上付きと下付きの文字を含む行の上下の間隔は、同じ段落のほかの行と変わりません。この段落は、広い画面でも 3 行以上になる長さにしてあります。水の分子は H<sub>2</sub>O、面積の単位は m<sup>2</sup>、二酸化炭素は CO<sub>2</sub>、注の番号は<sup>1</sup> のように書きます。これらの文字のある行だけが上下に広がって見えないことを、前の行と後ろの行の間隔と見比べて確かめてください。文字の大きさと位置は周りの文字と違っても、行の高さは、この段落の最初の行から最後の行まで、どの行でも同じです。

<pre>
生 HTML の pre で書いたコード
    字下げも改行もそのまま出ます
</pre>

<dl>
<dt>用語</dt>
<dd>用語の説明です。生 HTML の dl と dt と dd で書きます。</dd>
<dt>もう 1 つの用語</dt>
<dd>もう 1 つの説明です。</dd>
</dl>

プログラムの出力は <samp>Build succeeded.</samp> のように書きます。

GitHub が体裁を付けない要素です: <u>下線</u>、<small>小さい文字</small>、<cite>引用元の題名</cite>、<time>2026-12-13</time>。

<figure>
図の代わりの文字です。
<figcaption>図の説明（figcaption）です。</figcaption>
</figure>

文の中に書いた HTML の <title> 要素と <style> 要素は、GitHub と同じく、タグごと文字として出ます。

文の中に書いた宣言の <!DOCTYPE> は、文字として出ます。空白が続くものは出ないので、このかぎ括弧の中は空です「<!DOCTYPE html>」。

<script>alert('このタグは文字として出ます')</script>

<ol type="a">
<li>アルファベットで振る番号</li>
<li>2 つ目の項目</li>
</ol>

<table>
<caption>表の題（GitHub はタグを落とし、文字を表の前に出します）</caption>
<tr><td nowrap>折り返さない セル の 文字</td><td>右</td></tr>
</table>

<hr width="50%">

<p dir="rtl">右から左に並ぶ段落</p>

段落と表のほかの要素に `align` を書いた見本です。`<strong>` で囲んだ段落と、`middle` と書いた段落と、文字だけの `<pre>` は中央に、リストは右に寄ります。`<code>` の入った `<pre>` は左のままです。

<strong align="center">

strong で囲んだ段落

</strong>

<p align="middle">middle と書いた段落</p>

<ul align="right"><li>右に寄せたリスト</li></ul>

<pre align="center">文字だけの pre</pre>

<pre align="center"><code>code の入った pre</code></pre>

<p><img src="images/sample.png" width="32" align="middle"> 文字の中央に置いた画像</p>

<p>文字と <img src="images/sample.png" width="16" height="16" align="middle"> 小さな画像（middle）</p>

<p>文字と <img src="images/sample.png" width="16" height="16" align="absmiddle"> 小さな画像（absmiddle）</p>

<p>文字と <img src="images/sample.png" width="16" height="16" align="texttop"> 小さな画像（texttop）</p>

大きさを `%` と `px` で書いた画像です。1 つ目は本文の幅の半分、2 つ目は 200px の幅の帯になります。3 つ目は、後ろに余分な `;` を付けて `100px;` と書いたもので、100px の幅になります。

<img src="images/sample.png" width="50%" height="24">

<img src="images/sample.png" width="200px" height="24">

<img src="images/sample.png" width="100px;" height="24px;">

`<img>` の代わりに `<image>` と書いた画像です。`<img>` と同じく、120px の幅の帯になります。

<image src="images/sample.png" width="120" height="24">

画像だけを書いた行は、1 枚ずつ段落になります。すぐ次の行に文字を書いたもの、`<center>` で囲んだもの、コメントのすぐ次の行に書いたものです。

<img src="images/sample.png" width="48" height="24">
画像のすぐ次の行の文字

<center>
<img src="images/sample.png" width="48" height="24">
</center>

<!-- 画像のすぐ前のコメント -->
<img src="images/sample.png" width="48" height="24">

明るい画面と暗い画面で、違う画像を出します。明るい画面では `LIGHT`、暗い画面では `DARK` と書いた画像です。

<picture>
<source media="(prefers-color-scheme: dark)" srcset="images/theme-dark.png">
<img src="images/theme-light.png" width="120">
</picture>

コメントの前の段落

<!-- L912 [yellow] "コメントの前の段落": 途中に書いた注釈です。画面には出ません -->

コメントの後の段落

- 前のリスト
- 前のリストの 2 つ目

<!-- -->

- 後のリスト
- 後のリストの 2 つ目

<pre lang="go">fmt.Println("生 HTML の pre lang")</pre>

<div class="attacker-defined" style="color: red" onclick="alert(1)">
許可されていないクラス・style 属性・イベントハンドラは除去されます。
</div>

`<pre>` を閉じ忘れても、表のセルの終わりで閉じたことになります。次のセルの中は、絵文字と数式です。

<table>
  <tr><td><pre>閉じ忘れ :rocket: $a_1$</td><td>:sparkles: と $a_2$</td></tr>
</table>

リストや引用のすぐ次の行に、タグだけを書いたものです。リストや引用はそこで終わり、次の空行までが生 HTML として外に出ます。最後の 1 つは字下げがあるので、項目の中のままです。

- 外に画像が出る項目
<img src="images/sample.png" width="48" height="24">

> 外に文字が出る引用
<br>
引用の外の **太字にならない文字**

- 中に画像が出る項目
  <img src="images/sample.png" width="48" height="24">

表のすぐ次の行に、タグだけを書いたものです。表はそこで終わり、次の空行までは、記号が文字のまま出ます。

| 表の見出し | 値 |
| --- | --- |
| 表の中の行 | 1 |
<br>
表の外の **太字にならない文字**

段落の外に `</style>` だけを書いたものです。ノートブックから書き出した文書の、表の前によくある形です。段落にはならず、次の空行までは、記号が文字のまま出ます。

</style>
閉じタグの次の **太字にならない文字**

名前のすぐ後ろを `/>` で終えた `<style/>` だけの行です。閉じのタグが無くても、次の空行までで終わります。

<style/>
空行の前の **太字にならない文字**

空行の後ろの **太字になる文字**

閉じのタグを `/>` で終えた `</br/>` だけの行です。タグではないので、文字のまま出て、次の行の `**` も効きます。

</br/>
タグではない行の次の **太字になる文字**

`<section>` は、GitHub と同じくタグを残します。次の節は、`align` の指定で中の段落が中央に寄り、[節へのリンク](#sample-section)から移れます（MD-072）。

<section id="sample-section" align="center">

節の中の段落

</section>

`<kbd>` の文字は、どこに書いても同じ大きさと太さです（MD-072）。ふつうの <kbd>F1</kbd>、**太字の中の <kbd>F2</kbd>**、*斜体の中の <kbd>F3</kbd>*、下付きの中の <sub><kbd>F4</kbd></sub>。

<h3>見出しの中の <kbd>F5</kbd></h3>

`<tt>` の文字は、`<code>` と同じ見た目で出します（MD-072）。<tt>tt</tt> と <code>code</code>、**太字の中の <tt>tt</tt>**、改行しない <tt>つなが<br>って出る</tt>。中の URL はリンクに、数式は数式になります（<tt>https://example.com/tt</tt> と <tt>$x$</tt>）。絵文字の名前は、<tt>:tada: ⚠️</tt> のように文字のままです。<samp>:tada:</samp> では絵文字になります。

<h4>見出しの中の <tt>tt</tt> と <code>code</code></h4>

<pre><tt>pre の中の tt
2 行目</tt></pre>

<details open>

題（`<summary>`）を書いていない折りたたみです。GitHub と同じく、`Details` という題が付きます（MD-026）。

</details>

書き手が、MarkView の脚注と同じ `class` を書いたものです。脚注の体裁（小さい灰色の文字と、番号の括弧）にはならず、普通のリストと上付きの文字で出ます。

<ol class="footnotes">
  <li>普通の大きさの項目</li>
</ol>

<p>括弧の付かない参照 <sup><a href="#mermaidmd-080" class="footnote-ref">1</a></sup></p>

`<code>` の中に書いた `<br>` では、<code>つなが<br>って出る</code> のように、改行しません（GitHub と同じです）。次の枠の中も 2 行で、間に空行は入りません。

<pre><code>1 行目<br>
2 行目</code></pre>

## Mermaid（MD-080）

```mermaid
flowchart TD
    A["開く"] --> B{"Markdown か"}
    B -->|Yes| C["変換して表示"]
    B -->|No| D["既定のアプリへ委譲"]
```

```mermaid
flowchart LR
    A["<u>下線</u> <code>code</code> <b>太字</b>"] --> B
```

```mermaid
sequenceDiagram
    利用者->>MarkView: ファイルを開く
    MarkView->>renderer: 変換を依頼
    renderer-->>MarkView: HTML
    MarkView-->>利用者: 表示
```

## PlantUML（MD-083）

```plantuml
@startuml
participant 利用者
participant MarkView
participant renderer
利用者 -> MarkView : ファイルを開く
MarkView -> renderer : 変換を依頼
renderer --> MarkView : HTML
MarkView --> 利用者 : 表示
@enduml
```

```plantuml
@startuml
class Renderer {
  +Render(source, baseDir) : Result
}
class Result {
  +HTML : string
  +Headings : []Heading
  +NeedsPlantUML : bool
}
Renderer --> Result
@enduml
```

## WaveDrom（MD-088）

波形・ビットの配置・論理回路の 3 つの図です。GitHub は WaveDrom に対応しておらず、コードのまま表示します。

```wavedrom
{ signal: [
  { name: "clk", wave: "p....." },
  { name: "data", wave: "x345x.", data: ["D0", "D1", "D2"] },
  { name: "valid", wave: "01..0." }
] }
```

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

<!-- L1065 [yellow] "ビットの配置": 文書の末尾に書いた注釈です。選んだ文字に付けた形です -->
<!-- L1063 [gray, done] "WaveDrom（MD-088）…": 行の全体に付けた形です -->
