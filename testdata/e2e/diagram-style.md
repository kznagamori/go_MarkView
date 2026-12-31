# 図の見た目の設定

このファイルは **E2E-451〜E2E-454（図の見た目の設定。FR-073）を実施するための検証用データ**です（E2E-012）。
利用者に見せる文書ではありません。**節の番号と順番を変えないでください。** 手順と確認内容が節の番号で指します。

`testdata/showcase.md` と分けているのは、あちらが GitHub と見比べる文書であり、設定を変える手順を混ぜないためです。

## 1. Mermaid の flowchart

サブグラフと、文字の付いた線があります。横に長く、本文の幅を超えるので、原寸表示のボタンが出ます。

```mermaid
flowchart LR
  subgraph intake [Intake]
    A[Receive the request from the customer] -->|check the form| B{Is it complete?}
  end
  subgraph work [Work]
    C[Ask the customer for the missing pages] -->|send a reply| D[Review the answer together]
  end
  subgraph close [Close]
    E[Write the report for the archive] -->|file it| F[(Archive of closed requests)]
  end
  B -->|no, pages are missing| C
  B -->|yes, go on| E
  D -->|the answer is enough| E
```

## 2. Mermaid の sequenceDiagram

人型（`actor`）と `Note` と `loop` があります。

```mermaid
sequenceDiagram
  actor U as User
  participant A as App
  participant S as Store
  U->>A: Open the file
  Note over A,S: The store keeps a copy
  loop Every change
    A->>S: Save the change
    S-->>A: Done
  end
  A-->>U: Show the result
```

## 3. Mermaid の classDiagram

```mermaid
classDiagram
  class Shape {
    +String name
    +area() float
  }
  class Circle {
    +float radius
  }
  class Square {
    +float side
  }
  Shape <|-- Circle
  Shape <|-- Square
  Shape "1" --> "many" Point : uses
```

## 4. Mermaid の円グラフ

題と凡例があり、4 つの項目があります。

```mermaid
pie title Time spent
  "Read" : 40
  "Write" : 30
  "Review" : 20
  "Rest" : 10
```

## 5. 原文でテーマを指定した Mermaid

先頭の `config:` に `theme: forest` を書いています。**設定で何を選んでも、緑の配色のまま**のはずです。

```mermaid
---
config:
  theme: forest
---
flowchart LR
  A[forest in the source] -->|keeps its color| B[still green]
```

## 6. 原文で 1 つの箱だけに色を付けた Mermaid

`classDef` で、2 つ目の箱だけを黄色にしています。**設定で色を選んでも、この箱だけは黄色のまま**のはずです。

```mermaid
flowchart LR
  A[follows the setting] --> B[always yellow]
  B --> C[follows the setting]
  classDef note fill:#ffe066,stroke:#b8860b,color:#222222
  class B note
```

## 7. PlantUML のシーケンス図

`actor`・`database`・`alt`・`note` があります。

```plantuml
@startuml
actor User
participant App
database Store
User -> App: open
alt file exists
  App -> Store: read
  Store --> App: text
else file is missing
  App --> User: message
end
note right of App: keeps one copy
App --> User: show
@enduml
```

## 8. PlantUML の class 図

パッケージと、文字の付いた矢印があります。

```plantuml
@startuml
package shapes {
  class Shape {
    +name: String
    +area(): float
  }
  class Circle {
    +radius: float
  }
}
package canvas {
  class Canvas {
    +draw()
  }
}
Shape <|-- Circle
Canvas --> Shape : draws
@enduml
```

## 9. 原文で背景色を書いた PlantUML

`skinparam` で背景を薄い水色にしています。**設定で何を選んでも、背景は薄い水色のまま**のはずです。

```plantuml
@startuml
skinparam backgroundColor #E0F7FA
Alice -> Bob: hello
Bob --> Alice: hi
@enduml
```

## 10. `@startuml` を省いた PlantUML

```plantuml
Alice -> Bob: hello
Bob --> Alice: hi
```

## 11. 3 行目に誤りのある PlantUML

エラー図が出ます。**どの見た目を選んでも、エラー図に出る行番号は `3`** のはずです。

```plantuml
@startuml
Alice -> Bob: hello
this line is not plantuml
Bob --> Alice: hi
@enduml
```

## 12. `@startsalt` のモック

```plantuml
@startsalt
{
  Name | "text     "
  [Cancel] | [  OK  ]
}
@endsalt
```

## 13. WaveDrom の波形

データのマス（`3`・`4`・`5`）があります。

```wavedrom
{ signal: [
  { name: "clk", wave: "p......" },
  { name: "bus", wave: "x3.4.5x", data: ["head", "body", "tail"] },
  { name: "wire", wave: "0.1..0." }
] }
```

## 14. 幅の狭いスキンの波形

13 節と同じ波形に、`config` で `skin: "narrow"` を書いています。**幅は、設定で何を選んでも狭いまま**のはずです。

```wavedrom
{ signal: [
  { name: "clk", wave: "p......" },
  { name: "bus", wave: "x3.4.5x", data: ["head", "body", "tail"] },
  { name: "wire", wave: "0.1..0." }
], config: { skin: "narrow" } }
```

## 15. 欄に色を付けたレジスタの図

`type` で、欄ごとに色を付けています。

```wavedrom
{ reg: [
  { name: "mode", bits: 4, type: 2 },
  { name: "size", bits: 4, type: 3 },
  { name: "flags", bits: 4, type: 4 },
  { name: "spare", bits: 4, type: 5 }
] }
```

## 16. 段落と表

この段落には、見た目を変える前と後で読む所を見比べるための、見比べの文字があります。

| Name | Qty |
| --- | --- |
| cherry | 10 |
| apple | 3 |
| banana | 7 |

## 17. 入れ子の囲みのある Mermaid

状態の中の状態が、さらに中に状態を持つ図と、名前空間で囲んだクラス図です。**囲みの地は、内側も外側も、選んだ見た目と色のとおり**のはずです。

```mermaid
stateDiagram-v2
  [*] --> Idle
  Idle --> Busy : begin
  state Busy {
    Reading --> Writing
    state Writing {
      Draft --> Final
    }
  }
  Busy --> [*] : finish
```

```mermaid
classDiagram
  namespace Shapes {
    class Circle {
      +float radius
    }
    class Square {
      +float side
    }
  }
  Circle --> Canvas : drawn on
```

## 18. リンクのある図

図の中に、URL を付けた文字があります。**リンクの文字は、どの見た目と色でも読める**はずです。黄色く塗った箱（`Painted`）の中のリンクは、Dark でも青のままです。

```plantuml
@startuml
class Box {
  [[https://example.com/style-field field link]]
}
class Painted #ffd000 {
  [[https://example.com/style-painted painted link]]
}
Box --> Painted : [[https://example.com/style-arrow arrow link]]
note right of Box : [[https://example.com/style-note note link]]
@enduml
```

```mermaid
gantt
  dateFormat YYYY-MM-DD
  section One
  Normal link :a1, 2026-01-01, 20d
  Normal plain :a2, 2026-01-01, 20d
  Active link :active, a3, 2026-01-01, 20d
  Active plain :active, a4, 2026-01-01, 20d
  Done link :done, a5, 2026-01-01, 20d
  Done plain :done, a6, 2026-01-01, 20d
  Crit link :crit, a7, 2026-01-01, 20d
  Crit plain :crit, a8, 2026-01-01, 20d
  Outside of the bar link :a9, 2026-01-01, 1d
  Outside of the bar plain :a10, 2026-01-01, 1d
  click a1 href "https://example.com/style-g1"
  click a3 href "https://example.com/style-g3"
  click a5 href "https://example.com/style-g5"
  click a7 href "https://example.com/style-g7"
  click a9 href "https://example.com/style-g9"
```

次の図の部品は、`Plain` のほかはどれも `click` を付けてあります。`Tooltip` の付いた名前は、説明も付けた部品です。

```mermaid
flowchart LR
  A["Box link"] --> B["Box link and Tooltip"]
  B --> C@{ shape: text, label: "Text link" }
  C --> D@{ shape: text, label: "Text Tooltip" }
  D --> E["Plain"]
  click A "https://example.com/style-f1"
  click B "https://example.com/style-f2" "Tooltip of a box"
  click C "https://example.com/style-f3"
  click D callback "Tooltip of a text"
```

## 19. スクロールのための本文

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落は、本文を十分にスクロールできる長さにするために置いています。

この段落が最後の段落です。
