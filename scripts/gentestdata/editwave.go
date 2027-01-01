package main

// editwave.go — generated/edit/ に置く、WaveDrom の書き換えの文書と、その期待値（E2E-012 の表。FR-145, FR-150,
// FR-151。G23 の E2E-432 / E2E-433。4.133.0）。
//
// **expected/ は人が書いたリテラルである**（editdata.go の冒頭と同じ。document.PlanCode を呼んで作らない）。
//
// WaveDrom の原文は ' で文字列を囲むため、editcode.go の tick（' をバッククォートに置き換える）は使えない。
// **囲いを ~~~ で書き、backtickFence でバッククォート 3 つに置き換える。** これらの文書では、囲いのほかに ~~~ を書かない。

import "strings"

// backtickFence は ~~~ をバッククォート 3 つに置き換える。
func backtickFence(s string) string {
	return strings.ReplaceAll(s, "~~~", "```")
}

// waveMD は wave.md（E2E-433 の手順 5〜7）。LF。
//
// 見出しの付いた節を上から: 1 波形（信号 clk と req）、2 引用の中の波形（信号 ack）、3 リストの項目の中の波形
// （信号 gnt）、4 段落。**書き換える信号の名前は、それぞれの図の中の 1 か所だけにする**（手順 5・6 が
// 「req を request に」の形で指す）。4 節の段落は、手順 7 で本文をクリックする所にもなる。
var waveMD = backtickFence(`# WaveDrom の書き換え

## 1. 波形

~~~wavedrom
{ signal: [
  { name: 'clk', wave: 'p.....' },
  { name: 'req', wave: '0.1.0.' }
] }
~~~

## 2. 引用の中の波形

> ~~~wavedrom
> { signal: [
>   { name: 'ack', wave: '0..10.' }
> ] }
> ~~~

## 3. リストの項目の中の波形

- リストの項目
  ~~~wavedrom
  { signal: [
    { name: 'gnt', wave: '0...1.' }
  ] }
  ~~~

## 4. 段落

日本語の段落です。図を書き換えても、この段落は変わりません。
`)

// waveExpected は wave.md に E2E-433 の手順 5〜7 をした後の内容。
//
//   - 1 節: req を request に（手順 5）。手順 7 の `{ signal: [` だけにする書き込みは Ctrl+Z で取り消すので残らない
//   - 2 節: ack を acknowledge に（手順 6）。**引用の前置き（> ）は残る**（IMP-122 の 4）
//   - 3 節: gnt を grant に（手順 6）。**リストの字下げ（半角空白 2 つ）は残る**
//
// 変わるのは 3 行だけである（E2E-433 の確認内容 14）。
var waveExpected = backtickFence(`# WaveDrom の書き換え

## 1. 波形

~~~wavedrom
{ signal: [
  { name: 'clk', wave: 'p.....' },
  { name: 'request', wave: '0.1.0.' }
] }
~~~

## 2. 引用の中の波形

> ~~~wavedrom
> { signal: [
>   { name: 'acknowledge', wave: '0..10.' }
> ] }
> ~~~

## 3. リストの項目の中の波形

- リストの項目
  ~~~wavedrom
  { signal: [
    { name: 'grant', wave: '0...1.' }
  ] }
  ~~~

## 4. 段落

日本語の段落です。図を書き換えても、この段落は変わりません。
`)

// busWaveDrom は bus.wavedrom（E2E-432 の手順 5、E2E-433 の手順 9・10）。LF で書き、withNewlines で **CRLF** に
// して置く。
//
// **先頭に空行を 1 つ置き**、波形を 3 行で書く（MD-091 の 2。編集欄には空行を含むファイル全体が入る）。
// **clk の文字はこの 1 か所だけにする**——E2E-432 の手順 5 がテキストエディタで clk を clock に変える。
// E2E-433 の手順 9 は信号の名前の data（name: 'data' の所）を payload に変える。
const busWaveDrom = `
{ signal: [ { name: 'clk', wave: 'p.....' },
  { name: 'data', wave: 'x3.4.x', data: ['addr', 'body'] }
] }
`

// busWaveDromExpected は bus.wavedrom に E2E-433 の手順 9 をした後の内容（同じく CRLF にして置く）。
//
// 名前の data だけが payload になる（マスの文字を書く data: は変わらない）。続けて中身をすべて消す書き込みは、
// 図が無くなるため拒まれる（IMP-122。E2E-433 の確認内容 16）。
const busWaveDromExpected = `
{ signal: [ { name: 'clk', wave: 'p.....' },
  { name: 'payload', wave: 'x3.4.x', data: ['addr', 'body'] }
] }
`
