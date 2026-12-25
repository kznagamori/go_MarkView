# WaveDrom 図

このファイルは **WaveDrom 図の表示と、描けないときの表示**（G23。E2E-431, E2E-433）の検証用です（E2E-012）。
節の番号は手動テストの手順が参照します。**節を並べ替えないでください。**

- **描けない原文（6〜9 節）を含みます。** `showcase.md`（BR-053）と分けているのは、あちらが GitHub と並べて目視比較する文書（MD-002）であり、失敗例を混ぜると比較する側が読みにくくなるためです
- **1 節と 4 節の波形を長くしないでください**（`wave` は 10 文字まで）。初期サイズのウィンドウで縮小されると、1 節では原寸表示のボタンが付き（E2E-433）、4 節では形ごとの幅の違いを見比べられなくなります（E2E-431）
- GitHub は WaveDrom を図にしません。どの節もコードブロックのまま出ます

> [!IMPORTANT]
> **6 節の原文は、実行されるとウィンドウ全体の色を反転させます。** このファイルを開いて色が反転したら、原文が JavaScript として実行されています（MD-089, NFR-030）。**その場で不具合として記録し、ほかの確認を続けないでください**（E2E-431）。

## 1. 波形（`signal`）

入れ子のグループ（`Master` / `ctrl` / `Slave`）と、文字の入ったデータのマスと、矢印と矢印の上の文字と、図の上と下の見出しを持つ波形です（FR-150, MD-088）。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  ['Master',
    { name: 'addr', wave: 'x3.x.4.5.x', data: ['A1', 'A2', 'A3'] },
    ['ctrl',
      { name: 'write', wave: '01.0......', node: '.a........' },
      { name: 'read', wave: '0....1..0.', node: '.....c....' }
    ]
  ],
  ['Slave',
    { name: 'ack', wave: '0..10..10.', node: '...b...d..' }
  ]
],
  edge: ['a~>b accept', 'c~>d done'],
  head: { text: 'Read and write' },
  foot: { text: 'Figure 1' }
}
```

## 2. ビットの配置（`reg`）

32 ビットの命令の形です。ビットの番号と、欄の名前と、欄の下の説明が出ます。

```wavedrom
{ reg: [
  { bits: 7, name: 'opcode', attr: 'OP-IMM' },
  { bits: 5, name: 'rd', attr: 'dest' },
  { bits: 3, name: 'func3', attr: 'ADDI', type: 4 },
  { bits: 5, name: 'rs1', attr: 'src' },
  { bits: 12, name: 'imm[11:0]', attr: 'immediate', type: 3 }
], config: { hspace: 640 } }
```

## 3. 論理回路（`assign`）

排他的論理和を、AND と OR と NOT で組んだ回路です。

```wavedrom
{ assign: [
  ['out',
    ['|',
      ['&', ['~', 'a'], 'b'],
      ['&', ['~', 'b'], 'a']
    ]
  ]
] }
```

## 4. 形の違い（`config.skin`）

**6 つとも同じ波形です。** 違うのは形の指定だけです（MD-088）。データのマスには、`wave` に書いた数字と同じ文字を入れています。

`default`: 標準の形です。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  { name: 'data1', wave: '3..4..5..x', data: ['3', '4', '5'] },
  { name: 'data2', wave: '6..7..8..x', data: ['6', '7', '8'] },
  { name: 'data3', wave: '9..2..x...', data: ['9', '2'] }
], config: { skin: 'default' } }
```

`narrow`: 波形の幅が `default` より狭くなります。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  { name: 'data1', wave: '3..4..5..x', data: ['3', '4', '5'] },
  { name: 'data2', wave: '6..7..8..x', data: ['6', '7', '8'] },
  { name: 'data3', wave: '9..2..x...', data: ['9', '2'] }
], config: { skin: 'narrow' } }
```

`narrower`: `narrow` より狭くなります。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  { name: 'data1', wave: '3..4..5..x', data: ['3', '4', '5'] },
  { name: 'data2', wave: '6..7..8..x', data: ['6', '7', '8'] },
  { name: 'data3', wave: '9..2..x...', data: ['9', '2'] }
], config: { skin: 'narrower' } }
```

`narrowerer`: `narrower` より狭くなります。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  { name: 'data1', wave: '3..4..5..x', data: ['3', '4', '5'] },
  { name: 'data2', wave: '6..7..8..x', data: ['6', '7', '8'] },
  { name: 'data3', wave: '9..2..x...', data: ['9', '2'] }
], config: { skin: 'narrowerer' } }
```

`lowkey`: データのマスが灰色になります。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  { name: 'data1', wave: '3..4..5..x', data: ['3', '4', '5'] },
  { name: 'data2', wave: '6..7..8..x', data: ['6', '7', '8'] },
  { name: 'data3', wave: '9..2..x...', data: ['9', '2'] }
], config: { skin: 'lowkey' } }
```

`dark`: 形の指定とみなさず、**明暗はアプリのテーマに従います**。Light のテーマでは `default` と同じ明るい配色で出ます。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.........' },
  { name: 'data1', wave: '3..4..5..x', data: ['3', '4', '5'] },
  { name: 'data2', wave: '6..7..8..x', data: ['6', '7', '8'] },
  { name: 'data3', wave: '9..2..x...', data: ['9', '2'] }
], config: { skin: 'dark' } }
```

## 5. 長い日本語の信号名

信号名の左端が切れずに読めるはずです（MD-088）。

```wavedrom
{ signal: [
  { name: '書き込み許可の信号', wave: '01..0.' },
  { name: 'データバス（下位 8 ビット）', wave: 'x3.4.x', data: ['先頭', '末尾'] },
  { name: '割り込み要求の受け付け完了', wave: '0..10.' }
] }
```

## 6. 式で書いた原文

**図になりません。** 原文は JSON5 として読み、式は実行しないためです（MD-089）。理由と元のソースが出て、**ウィンドウの色は変わらない**のが正しい表示です。

```wavedrom
{ signal: (document.body.style.filter = 'invert(1)', [{ name: 'a', wave: '01' }]) }
```

## 7. JSON5 として読めない原文

閉じの角括弧を忘れています。図にならず、読めなかった行と桁の入った理由と、元のソースが出ます。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p...' },
  { name: 'req', wave: '01.0' }
}
```

## 8. 図でない原文

JSON5 としては読めますが、`signal` も `reg` も `assign` もありません。

```wavedrom
{ a: 1 }
```

## 9. 大きすぎる原文

短い原文ですが、描くと画面が固まります。**描く前に大きさを見積もって止め、理由と元のソースをすぐに出す**のが正しい表示です（MD-088, NFR-012）。

```wavedrom
{ signal: [{ name: 'a', wave: 'p', period: 1000000 }] }
```

## 10. `wavejson` のブロック

`wavejson` は WaveDrom の別名として扱いません（MD-088）。**普通のコードブロックのまま出て、理由の行も出ません。**

```wavejson
{ signal: [
  { name: 'clk', wave: 'p...' },
  { name: 'req', wave: '01.0' }
] }
```

## 11. 本文の幅を超える波形

本来の幅が本文の幅を超えるため、縮小表示になり、右上に原寸表示のボタンが出ます（FR-120, E2E-433）。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p.......................................' },
  { name: 'data', wave: 'x3...4...5...6...7...8...9...3...4...5.x', data: ['D0', 'D1', 'D2', 'D3', 'D4', 'D5', 'D6', 'D7', 'D8', 'D9'] },
  { name: 'valid', wave: '01....................................0.' }
] }
```

## 12. 小さな波形

6〜9 節の失敗が、後ろの図の描画を止めないことを見るために置いています（FR-150）。

```wavedrom
{ signal: [
  { name: 'clk', wave: 'p...' },
  { name: 'ok', wave: '0.1.' }
] }
```

## 13. 曲線の矢印

終わりの矢じりが、どれも線の先に付き、線の向きに沿います（MD-088, NFR-061。BUG-130）。`down` は下向き、`both` は両端に矢じりのある上向き、`plain` は比べるための書き方です。

```wavedrom
{ signal: [
  { name: 'upper', wave: '01......', node: '.a......' },
  { name: 'middle', wave: '0...1...', node: '....b...' },
  { name: 'lower', wave: '0.....1.', node: '......c.' }
],
  edge: ['a-~>b down', 'c<-~>b both', 'a~>c plain']
}
```

## 14. スクロールのための本文

開いた直後からホイールで末尾まで下げ続けても、本文が止まらないことを見るための段落です（E2E-431 の手順 1）。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

この段落は、本文をスクロールできる長さにするために置いています。

ここが文書の末尾です。
