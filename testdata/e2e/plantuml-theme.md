# PlantUML のテーマ

このファイルは **E2E-455（PlantUML の組み込みのテーマ。MD-083）を実施するための検証用データ**です（E2E-012）。
利用者に見せる文書ではありません。**節の番号と順番を変えないでください。** 1〜6 節は、図の中身が同じ 3 行のシーケンス図です。

## 1. テーマの指定が無い図

```plantuml
@startuml
Alice -> Bob: question
Bob --> Alice: answer
Alice -> Bob: thanks
@enduml
```

## 2. `cerulean`

1 節と違う配色で出るはずです。

```plantuml
@startuml
!theme cerulean
Alice -> Bob: question
Bob --> Alice: answer
Alice -> Bob: thanks
@enduml
```

## 3. `plain`

1 節と違う配色で出るはずです。

```plantuml
@startuml
!theme plain
Alice -> Bob: question
Bob --> Alice: answer
Alice -> Bob: thanks
@enduml
```

## 4. 同梱していないテーマ

ライセンスの理由で同梱していないテーマです。`Cannot load theme sunlust` の文を含む、PlantUML のエラー図が出るはずです。

```plantuml
@startuml
!theme sunlust
Alice -> Bob: question
Bob --> Alice: answer
Alice -> Bob: thanks
@enduml
```

## 5. 無い名前のテーマ

`Cannot load theme nosuchtheme` の文を含む、PlantUML のエラー図が出るはずです。

```plantuml
@startuml
!theme nosuchtheme
Alice -> Bob: question
Bob --> Alice: answer
Alice -> Bob: thanks
@enduml
```

## 6. 外から取り込むテーマ

`from` の付いた `!theme` は、ネットワークから取り込む指令なので、図にせず、理由と元のソースを出すはずです。

```plantuml
@startuml
!theme aws-orange from https://example.com/themes
Alice -> Bob: question
Bob --> Alice: answer
Alice -> Bob: thanks
@enduml
```

## 7. テーマの指定が無い class 図

4〜6 節の失敗が、後ろの図を止めないはずです。

```plantuml
@startuml
class Book {
  +title: String
}
class Shelf
Shelf o-- Book
@enduml
```

## 8. クラス図のすぐ後のシーケンス図

人の宣言（`participant` など）が無く、メッセージだけが 8 本並びます。**縦線のあるシーケンス図**になるはずです（BUG-103）。
`C` の丸い印の付いた箱が矢印でつながっていたら、前のクラス図の種類で描かれています。

```plantuml
@startuml
Alice -> Bob: question 1
Bob --> Alice: answer 1
Alice -> Bob: question 2
Bob --> Alice: answer 2
Alice -> Bob: question 3
Bob --> Alice: answer 3
Alice -> Bob: question 4
Bob --> Alice: answer 4
@enduml
```
