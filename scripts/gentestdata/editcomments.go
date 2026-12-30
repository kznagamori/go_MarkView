package main

// editcomments.go — generated/edit/ に置く、コメントの検証用の文書と、その期待値（G26。E2E-461〜E2E-467。
// FR-160〜FR-162, MD-093。E2E-012。4.172.0）。
//
//   - comments.md: コメントを付ける文書。コメントは 1 つも書いていない（E2E-462, E2E-464, E2E-467）
//   - comments-end.md: 受け取ったコメントを読む文書（E2E-461, E2E-463）。本文は comments.md と同じで、末尾に 10 個
//   - comments-moved.md: ほかのエディタで直した後の文書（E2E-465）
//   - comments-mid.md: 途中にコメントのある文書（E2E-463, E2E-466）
//   - comments-unclosed.md・comments-readonly.md・comments-invalid.md: コメントを書けない文書（E2E-466, E2E-467）
//   - bytes/comments-crlf.md: BOM と CRLF（E2E-464）
//
// **行番号は、どれも人が数えたリテラルである。** 本文の行を足したり減らしたりしたら、後ろの番号をすべて数え直す。
// expected/ の 5 つも**人が書いたリテラル**であり、書き換えの実装（internal/document）を呼んで作らない。

import "strings"

// commentsBody は comments.md。**行番号は右の桁のとおり**（後ろの commentsEndList が指す行）。
//
//	1〜4 Front Matter / 12 確認する文字 / 14・16・18 くり返し作業 / 20・21 2 行の段落 / 23 300 字の段落 /
//	25 2 節 / 32 3 節の見出し / 36〜39 表の本体 / 41 4 節の見出し / 43 囲い / 44〜48 line a〜e / 49 囲い / 50 空行 /
//	51 5 節の見出し / 52 空行 / 53 囲い / 54 図の中身の 1 行目 / 68 6 節 / 72 折りたたみの中の文字 / 76 7 節 / 80 8 節
//
// **4 節の終わりから 5 節の図までに、ほかのものを置かない**（E2E-465 の確認内容 2。行番号が 4 つ小さい図のコメントが、
// 空行（50 行目）を指し、その前の line e の高さに出る）。
const commentsBody = `---
title: Comment sample
owner: team
---

# コメントの検証用の文書

このファイルは scripts/gentestdata が生成したものです（G26。E2E-461〜E2E-467）。節の番号と順番を変えないでください。

## 1. 段落

この段落には、確認する文字が一度だけ出ます。

朝のくり返し作業です。

昼のくり返し作業です。

夜のくり返し作業です。

この段落は、ソースで二行に分けて書いています。一行が六十字より長くなるようにしてあり、ウィンドウの幅によらず画面でも二行以上になるはずです。
ここからがソースの二行目です。一行目と同じ段落の続きなので、画面では、前の行の終わりの後ろに空白を一つ挟んで続けて出るはずです。

` + commentsLongParagraph + `

## 2. リスト

- リストの一つ目です
- リストの二つ目です
  - 入れ子の項目です
- リストの三つ目です

## 3. 表

| Name | Qty |
| --- | --- |
| plum | 5 |
| pear | 3 |
| apple | 8 |
| fig | 2 |

## 4. コードブロック

` + "```text" + `
line a
line b
line c
line d
line e
` + "```" + `

## 5. 図と数式と画像

` + "```mermaid" + `
flowchart LR
  A[start] --> B[finish]
` + "```" + `

$$
a^2 + b^2 = c^2
$$

![badge](../../docs/img/badge.png)

---

この段落の上に、水平線があります。

## 6. 折りたたみ

<details><summary>押すと開きます</summary>

この段落には、折りたたみの中の文字があります。

</details>

## 7. 生 HTML

<p align="center">中央に寄せた文字</p>

## 8. スクロールのための本文

`

// commentsMD は comments.md。**ファイルは改行 1 つで終わる。**
func commentsMD() string {
	return commentsBody + filler("comments", commentsFiller) + "この段落が、本文の最後の段落です。\n"
}

// commentsFiller は 8 節の段落の数（3 画面分）。
const commentsFiller = 20

// commentsLongParagraph は 300 字の段落。**同じ文を繰り返さない**——繰り返すと、選んだ文字を見分けるための前後が付く。
const commentsLongParagraph = `この段落は三百字ちょうどの長さにしてあります。二百字を超える文字を選んでも、控えるのは先頭の二百字までであることを見るためのものです。` +
	`長い段落を選ぶには、段落の頭でマウスのボタンを押し、そのまま終わりまで動かしてから離します。途中で止めずに、ゆっくり動かしてください。` +
	`選び終えたら、近くに出るボタンを押して、短い文を付けます。付けた後の吹き出しには、控えた文字の頭だけが出ます。` +
	`後ろの省いた分は、点が三つ並んだ記号に変わります。本文そのものは一文字も変わりません。` +
	`点の並びが出ていれば、控えた文字が二百字で切られたことが分かります。ここから先は、長さを合わせるための文です。` +
	`この段落は、ここまでです。`

// commentsEndList は comments-end.md の末尾の 10 個（E2E-012 の (a)〜(j)）。行番号は commentsBody の行。
//
// (a) の文の「最初のコメント」と、(j) の控えた文字「Comment sample」は、本文に書かない（E2E-461 の手順 7・11）。
const commentsEndList = `<!-- L12 "確認する文字": 最初のコメント -->
<!-- L14 "朝のくり返し作業です。…": 朝のコメント 1 -->
<!-- L14 "朝のくり返し作業です。…": 朝のコメント 2 -->
<!-- L41 "無くなった文字": 元の文字が見つからないコメント -->
<!-- L72 "折りたたみの中の文字": 折りたたみのコメント -->
<!-- L38 "apple 8…": 表の行のコメント -->
<!-- L46 "line c…": コードの行のコメント -->
<!-- L54: 1 行目
<b>2 行目</b> https://example.com/comment -->
<!-- L9999: 行番号だけのコメント -->
<!-- L2 "Comment sample": Front Matter のコメント -->
`

func commentsEndMD() string { return commentsMD() + "\n" + commentsEndList }

// commentsMovedMD は comments-moved.md。1 節の見出しの直後に段落を 2 つ（4 行）足し、コメントの並びの後ろに章を足す。
// **コメントの行番号は直さない**（E2E-465）。
func commentsMovedMD() string {
	const heading = "## 1. 段落\n\n"
	moved := strings.Replace(commentsMD(), heading, heading+"ほかのエディタで足した、一つ目の段落です。\n\nほかのエディタで足した、二つ目の段落です。\n\n", 1)
	return moved + "\n" + commentsEndList + "\n## 9. 書き足した章\n\nコメントの並びの後ろに書き足した段落です。\n"
}

// commentsExpected は、comments.md に E2E-464 の手順 1〜4 をした後に、末尾に足されるもの（空行 1 つと、付けた順の
// 4 つ。4 つ目に付けた diagram は手順 4 で消す）。
const commentsExpected = `
<!-- L12 [yellow] "確認する文字": plain -->
<!-- L16 [yellow] "昼の[くり返し]作業": repeated 2 -->
<!-- L37 [yellow] "pear 3…": row -->
<!-- L18 [yellow] "夜のくり返し作業です。…": a --&gt; b
"quoted" [x] -->
`

// commentsCRLF は bytes/comments-crlf.md（BOM と CRLF。末尾に改行が無い）。
const commentsCRLF = `# T

crlf paragraph

日本語の行です（BOM と改行コードの確認用）。

` + "```text\none\ntwo\n```" + `

after code
`

// commentsCRLFExpected は、bytes/comments-crlf.md に E2E-464 の手順 6〜8 をした後の内容（改行は CRLF に変える）。
// **c1 の行番号は、コードブロックに 1 行足したので 12 から 13 になる。**
const commentsCRLFExpected = `# T

crlf paragraph

日本語の行です（BOM と改行コードの確認用）。

` + "```text\none\nadded\ntwo\n```" + `

after code

<!-- L13 [yellow] "after": c1 -->
<!-- L3 [yellow] "crlf paragraph…": c2 -->
`

// commentsMid は comments-mid.md。**各コメントの行番号は、実際の行とわざと 1 ずつずらす**（まとめ直しで直ることを見る。
// E2E-466）。m2 の次の行から、空行を挟まずにリストが続く（取り除くと 2 つのリストが 1 つになる形。MD-093）。
const commentsMid = `# T

first paragraph

<!-- L4 "first paragraph…": m1 -->

second paragraph

- a
- b

<!-- L11 "b…": m2 -->
- c
- d

<!-- TODO: do not touch -->

third paragraph

<!-- L19 "third paragraph": m3 line 1
line 2 -->

## Next

last paragraph

<!-- L8 "second paragraph…": e1 -->
<!-- L26 "last paragraph…": e2 -->
`

// commentsMidMoved は、comments-mid.md に Move all to end をした後の内容。並びは書かれていた順で、行番号はいまの行。
// 色の無いものには、動かさないもの（e1・e2）も含めて `[yellow]` が付く（FR-162。4.317.0）。
// **2 つのリストの間には <!-- --> が 1 行残る**（MD-093 の取り除き方の 2）。
const commentsMidMoved = `# T

first paragraph

second paragraph

- a
- b

<!-- -->
- c
- d

<!-- TODO: do not touch -->

third paragraph

## Next

last paragraph

<!-- L3 [yellow] "first paragraph…": m1 -->
<!-- L8 [yellow] "b…": m2 -->
<!-- L16 [yellow] "third paragraph": m3 line 1
line 2 -->
<!-- L5 [yellow] "second paragraph…": e1 -->
<!-- L20 [yellow] "last paragraph…": e2 -->
`

// commentsMidNone は、comments-mid.md に Delete all をした後の内容。
const commentsMidNone = `# T

first paragraph

second paragraph

- a
- b

<!-- -->
- c
- d

<!-- TODO: do not touch -->

third paragraph

## Next

last paragraph
`

// commentsUnclosed は comments-unclosed.md。**閉じの囲いの無いコードブロックで終わる**ので、末尾にコメントを足せない
// （E2E-466 の手順 8、E2E-467 の手順 3）。1 つ目の段落には●を出さない。
const commentsUnclosed = `first paragraph

second paragraph

<!-- L3 "second paragraph…": in the middle -->

third paragraph

` + "```text" + `
not closed
`

// commentsReadonly は comments-readonly.md（読み取り専用。E2E-461 の手順 16、E2E-467 の手順 2）。
const commentsReadonly = `first paragraph

second paragraph

<!-- L3 "second paragraph…": read only -->
`

// commentsInvalid は comments-invalid.md（E2E-467 の手順 1）。不正なバイト列を含むため、コメントを読めるが書けない（FR-161）。
const commentsInvalid = "Broken bytes: \xff\xfe here.\n\nreadable paragraph\n\n<!-- L3 \"readable paragraph…\": still readable -->\n"

// commentFiles はコメントの検証用の文書（E2E-012 の表の順）。
func commentFiles() []editFile {
	return []editFile{
		{path: "comments.md", content: commentsMD()},
		{path: "comments-end.md", content: commentsEndMD()},
		{path: "comments-moved.md", content: commentsMovedMD()},
		{path: "comments-mid.md", content: commentsMid},
		{path: "comments-unclosed.md", content: commentsUnclosed},
		{path: "comments-readonly.md", content: commentsReadonly, readOnly: true},
		{path: "comments-invalid.md", content: commentsInvalid},
		{path: "bytes/comments-crlf.md", content: withNewlines(commentsCRLF, "\r\n", true, false)},

		{path: "expected/comments.md", content: commentsMD() + commentsExpected},
		{path: "expected/comments-crlf.md", content: withNewlines(commentsCRLFExpected, "\r\n", true, true)},
		{path: "expected/comments-mid-moved.md", content: commentsMidMoved},
		{path: "expected/comments-mid-none.md", content: commentsMidNone},
		{path: "expected/comments-mid-original.md", content: commentsMid},
	}
}
