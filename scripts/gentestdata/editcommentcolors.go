package main

// editcommentcolors.go — generated/edit/ に置く、コメントの色と完了・図のコードに付くコメントの検証用の文書と、
// その期待値（G26。E2E-469〜E2E-472。FR-160, FR-163, FR-164, FR-124, MD-093。E2E-012。4.187.0。灰と `[yellow]` は 4.317.0）。
//
//   - comments-color.md: 5 色と完了の印のあるコメント 17 個（E2E-469〜E2E-471）
//   - comments-code.md: 図のコードの行に付いたコメント（E2E-472）
//
// **行番号は、どちらも人が数えたリテラルである。** 本文の行を足したり減らしたりしたら、後ろの番号をすべて数え直す。
// expected/ の 3 つも**人が書いたリテラル**であり、書き換えの実装（internal/document）を呼んで作らない。

// commentsColorBody は comments-color.md の本文。**行番号は右の桁のとおり**（後ろの一覧が指す行）。
//
//	5 1 節の見出し / 7 赤 / 9 黄 / 11 青 / 13 緑 / 15 灰 / 17 片付いた / 19 三つまとめた / 21 二つとも / 23 重なり / 25 まだ何も /
//	27 2 節 / 29・31 元の文字が無いもの / 33 3 節 / 35〜73 スクロールのための 20 段落 / 75 4 節 / 77 折りたたみ /
//	79 折りたたみの中 / 83 最後の段落
const commentsColorBody = `# 色と完了の検証用の文書

このファイルは scripts/gentestdata が生成したものです（G26。E2E-469〜E2E-471）。行と節の順番を変えないでください。

## 1. 色

赤の段落です。

黄の段落です。

青の段落です。

緑の段落です。

灰の段落です。

片付いた段落です。

三つまとめた段落です。

二つとも終わった段落です。

重なりの段落です。前半の文字と後半の文字が並んでいます。

まだ何も付いていない段落です。

## 2. 元の文字が見つからないもの

未完了のコメントだけが残った段落です。

終わったコメントだけが残った段落です。

## 3. スクロールのための本文

`

// commentsColorFiller は 3 節の段落の数。**1 段落が 2 行**（段落と空行）なので、4 節の見出しは 75 行目になる。
const commentsColorFiller = 20

const commentsColorTail = `## 4. 折りたたみ

<details><summary>押すと開きます</summary>

折りたたみの中の段落です。

</details>

ここが末尾の段落です。
`

// commentsColorList は comments-color.md の末尾の 17 個（E2E-012）。
//
// 未完了は 12 個（赤 3・黄 2・青 3・緑 3・灰 1）、完了は 5 個（L17・L19 の赤・L21 の黄と灰・L31 の青）。**L21 の `[done]` と、
// L83 の印の無いものは、`v1.2.0-rc.8` までの形**——どちらも黄で、E2E-470 の間は触らないので、`[yellow]` は書き足されない。
const commentsColorList = `<!-- L7 [red] "赤の段落": red one -->
<!-- L9 [yellow] "黄の段落": yellow one -->
<!-- L11 [blue] "青の段落": blue one -->
<!-- L13 [green] "緑の段落": green one -->
<!-- L15 [gray] "灰の段落": gray one -->
<!-- L17 [red, done] "片付いた段落": done one -->
<!-- L19 [green] "三つまとめた段落です。…": three green -->
<!-- L19 [red, done] "三つまとめた段落です。…": three red done -->
<!-- L19 [blue] "三つまとめた段落です。…": three blue -->
<!-- L21 [done] "二つとも終わった段落です。…": both 1 -->
<!-- L21 [gray, done] "二つとも終わった段落です。…": both 2 -->
<!-- L23 [green] "前半の文字と後半の文字": overlap green -->
<!-- L23 [red] "後半の文字が並んで": overlap red -->
<!-- L29 [red] "無くなった文字": lost open -->
<!-- L31 [blue, done] "無くなった印": lost done -->
<!-- L79 [blue] "折りたたみの中の段落": folded -->
<!-- L83 "ここが末尾の段落です。…": last one -->
`

func commentsColorText() string {
	return commentsColorBody + filler("comment colors", commentsColorFiller) + commentsColorTail
}

func commentsColorMD() string { return commentsColorText() + "\n" + commentsColorList }

// commentsColorExpected は、E2E-470 の手順 1〜6 をした後の一覧。
//
//	L7 を完了に（灰になる。FR-163）／L9 を青に／L17 の完了を外す（赤のまま）／L11 を緑に／L13 の文を直す（色は残る）／
//	L25 に緑、L5 に黄を付ける
const commentsColorExpected = `<!-- L7 [gray, done] "赤の段落": red one -->
<!-- L9 [blue] "黄の段落": yellow one -->
<!-- L11 [green] "青の段落": blue one -->
<!-- L13 [green] "緑の段落": green two -->
<!-- L15 [gray] "灰の段落": gray one -->
<!-- L17 [red] "片付いた段落": done one -->
<!-- L19 [green] "三つまとめた段落です。…": three green -->
<!-- L19 [red, done] "三つまとめた段落です。…": three red done -->
<!-- L19 [blue] "三つまとめた段落です。…": three blue -->
<!-- L21 [done] "二つとも終わった段落です。…": both 1 -->
<!-- L21 [gray, done] "二つとも終わった段落です。…": both 2 -->
<!-- L23 [green] "前半の文字と後半の文字": overlap green -->
<!-- L23 [red] "後半の文字が並んで": overlap red -->
<!-- L29 [red] "無くなった文字": lost open -->
<!-- L31 [blue, done] "無くなった印": lost done -->
<!-- L79 [blue] "折りたたみの中の段落": folded -->
<!-- L83 "ここが末尾の段落です。…": last one -->
<!-- L25 [green] "まだ何も付いていない": new green -->
<!-- L5 [yellow] "1. 色…": new plain -->
`

// commentsColorOpenOnly は、その後に Delete all done をした後の一覧（完了の 5 つ——L7・L19 の赤・L21 の 2 つ・L31——が
// 消える）。
const commentsColorOpenOnly = `<!-- L9 [blue] "黄の段落": yellow one -->
<!-- L11 [green] "青の段落": blue one -->
<!-- L13 [green] "緑の段落": green two -->
<!-- L15 [gray] "灰の段落": gray one -->
<!-- L17 [red] "片付いた段落": done one -->
<!-- L19 [green] "三つまとめた段落です。…": three green -->
<!-- L19 [blue] "三つまとめた段落です。…": three blue -->
<!-- L23 [green] "前半の文字と後半の文字": overlap green -->
<!-- L23 [red] "後半の文字が並んで": overlap red -->
<!-- L29 [red] "無くなった文字": lost open -->
<!-- L79 [blue] "折りたたみの中の段落": folded -->
<!-- L83 "ここが末尾の段落です。…": last one -->
<!-- L25 [green] "まだ何も付いていない": new green -->
<!-- L5 [yellow] "1. 色…": new plain -->
`

// commentsCodeText は comments-code.md の本文。**行番号は右の桁のとおり。**
//
//	8〜11 Mermaid の中身 / 17〜20 PlantUML の中身 / 26〜29 WaveDrom の中身 / 35・36 描けない Mermaid の中身 /
//	42・43 ふつうのコードブロック / 46 6 節
const commentsCodeText = `# 図のコードに付くコメントの検証用の文書

このファイルは scripts/gentestdata が生成したものです（G26。E2E-472）。行と節の順番を変えないでください。

## 1. Mermaid

` + "```mermaid" + `
flowchart LR
  A[start] --> B[check the stock]
  B --> C[order]
  C --> D[finish]
` + "```" + `

## 2. PlantUML

` + "```plantuml" + `
@startuml
Alice -> Bob: hello
Bob --> Alice: good bye
@enduml
` + "```" + `

## 3. WaveDrom

` + "```wavedrom" + `
{ signal: [
  { name: "clk", wave: "p..." },
  { name: "req", wave: "01.0" }
] }
` + "```" + `

## 4. 描けない図

` + "```mermaid" + `
flowchart LR
  not a diagram [[[
` + "```" + `

## 5. ふつうのコードブロック

` + "```text" + `
plain line 1
plain line 2
` + "```" + `

## 6. スクロールのための本文

`

func commentsCodeBody() string { return commentsCodeText + filler("comments on code", 12) }

// commentsCodeList は comments-code.md の末尾の 6 つ。
const commentsCodeList = `<!-- L9 [red] "check the stock": which warehouse? -->
<!-- L10 [gray, done] "B --&gt; C\[order\]…": label fixed -->
<!-- L18 [blue] "hello": is this message needed? -->
<!-- L28 "req": active high? -->
<!-- L36 [green] "not a diagram": rewrite this one -->
<!-- L43 "plain line 2…": plain code -->
`

func commentsCodeMD() string { return commentsCodeBody() + commentsCodeList }

// commentsCodeExpected は、E2E-472 の手順 6〜8 で足されるもの。
//
//	2 節の図の表示のまま、図の高さの列を押して付けたもの（コードの中身の最初の空でない行と、その頭の文字）／
//	1 節のコードの表示で、文字を選んで付けたもの／3 節のコードの表示で、行の高さの列を押して付けたもの（頭の 24 字）
const commentsCodeExpected = `<!-- L17 [yellow] "@startuml…": whole diagram -->
<!-- L11 [yellow] "finish": in the code -->
<!-- L27 [yellow] "{ name: \"clk\", wave: \"p.…": code row -->
`

// commentColorFiles は色と完了・図のコードのコメントの検証用の文書（E2E-012 の表の順）。
func commentColorFiles() []editFile {
	return []editFile{
		{path: "comments-color.md", content: commentsColorMD()},
		{path: "comments-code.md", content: commentsCodeMD()},

		{path: "expected/comments-color.md", content: commentsColorText() + "\n" + commentsColorExpected},
		{path: "expected/comments-color-open.md", content: commentsColorText() + "\n" + commentsColorOpenOnly},
		{path: "expected/comments-code.md", content: commentsCodeMD() + commentsCodeExpected},
	}
}
