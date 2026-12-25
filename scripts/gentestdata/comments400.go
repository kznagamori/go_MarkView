package main

// comments400.go — generated/comments-400.md（E2E-012。E2E-468。4.172.0）。
//
// **コメントがたくさんある文書で、開く・●を出す・まとめ直すときの待ち時間を見る文書である**（FR-160〜FR-162,
// NFR-011, NFR-012）。本文は large-1mb.md と同じ組み立て（large1mb.go）にし、決まった形のコメント（MD-093）を 400 個
// 付ける——350 個は末尾に並べ、50 個は文書の途中に散らす。**途中の 50 個のうち 3 個は、文書の中ほどの段落
// 「続けて消す段落」のすぐ後ろに並べ、その段落の行全体に付ける**（E2E-468 の手順 6）。

import (
	"bufio"
	"fmt"
	"strings"
)

const (
	commentsTotal  = 400
	commentsMiddle = 50 // 途中に書く数（「続けて消す段落」の 3 個を含む）
	commentsDouble = 3  // 「続けて消す段落」に付ける数
	commentsLost   = 20 // 元の文字が見つからないもの
)

// comments400 は comments-400.md を組み立てる。行番号は、書いた行を数えながら決める。
type comments400 struct {
	b    strings.Builder
	line int      // 次に書く行の番号（1 から）
	tail []string // 末尾に並べるコメント
	mid  int      // 途中に散らした数（「続けて消す段落」の分は数えない）
}

// add は text を書き、その最初の行の番号を返す。
func (c *comments400) add(text string) int {
	at := c.line
	c.b.WriteString(text)
	c.line += strings.Count(text, "\n")

	return at
}

// mark400 は n 番目のコメントの色と完了の印（MD-093）。10 個に 1 つを完了、残りのうち 7 個に 1 つを赤にする
// （4.187.0。未完了 361 個・うち赤 51 個、完了 39 個になる。E2E-468 の手順 7）。
func mark400(n int) string {
	switch {
	case n%10 == 0:
		return " [done]"
	case n%7 == 0:
		return " [red]"
	default:
		return ""
	}
}

// comment400 は n 番目のコメントを作る。形（選んだ文字・行全体・行番号だけ）を順に混ぜる。**行番号だけの形は、読むだけで
// 控えた文字を探さない**ので、数は 8 個に 1 つにする。
func comment400(n, line, section int) string {
	mark := mark400(n)

	switch {
	case n%((commentsTotal-commentsDouble)/commentsLost) == 0:
		return fmt.Sprintf("<!-- L%d%s \"無くなった文字 %d\": コメント %d -->\n", line, mark, n, n)
	case n%8 == 0:
		return fmt.Sprintf("<!-- L%d%s: コメント %d -->\n", line, mark, n)
	case n%2 == 0:
		return fmt.Sprintf("<!-- L%d%s \"第 %d 節の第 1 段落です。marker という…\": コメント %d -->\n", line, mark, section, n)
	default:
		return fmt.Sprintf("<!-- L%d%s \"第 %d 節の第 1 段落\": コメント %d -->\n", line, mark, section, n)
	}
}

// writeComments400 は comments-400.md を書く。
func writeComments400(w *bufio.Writer) error {
	c := &comments400{line: 1}
	c.add(`# コメントが 400 個ある文書（約 1 MiB）

このファイルは ` + "`scripts/gentestdata`" + ` が生成したものです（E2E-012。E2E-468）。
350 個のコメントは末尾に、50 個は文書の途中にあります。

`)

	// 節の数は、本文が large-1mb.md と同じ大きさになる数（1 節の大きさは、番号の桁で少し変わる）
	sections := 0
	for size := int64(0); size < editLargeSize; sections++ {
		size += int64(len(large1MBSection(sections + 1)))
	}

	n := 0
	every := sections / (commentsTotal - commentsDouble) // 何節おきにコメントを付けるか
	for section := 1; section <= sections; section++ {
		// 1 節の段落は、見出しと空行の次の行から始まる
		at := c.add(large1MBSection(section)) + 2

		if section%every == 0 && n < commentsTotal-commentsDouble {
			n++
			text := comment400(n, at, section)
			// 途中には、8 個に 1 つくらいの間隔で散らす
			if n%8 == 1 && c.mid < commentsMiddle-commentsDouble {
				c.mid++
				c.add(text + "\n")
			} else {
				c.tail = append(c.tail, text)
			}
		}

		if section == sections/2 {
			p := c.add("続けて消す段落\n\n")
			for i := 1; i <= commentsDouble; i++ {
				c.add(fmt.Sprintf("<!-- L%d \"続けて消す段落…\": k%d -->\n", p, i))
			}
			c.add("\n")
		}
	}

	if middle := c.mid + commentsDouble; middle != commentsMiddle || middle+len(c.tail) != commentsTotal {
		return fmt.Errorf("コメントが %d 個（途中 %d 個）。%d 個（途中 %d 個）を作るはずだった", middle+len(c.tail), middle, commentsTotal, commentsMiddle)
	}

	// 末尾。節の後ろに空行が 1 つあるので、そのまま並べる
	c.add(strings.Join(c.tail, ""))
	_, err := w.WriteString(c.b.String())

	return err
}
