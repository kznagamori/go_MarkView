package renderer

// emojisize.go は、GitHub が大きく出す 26 種の絵文字を <span class="emoji-lg"> で包む
// （IMP-145。MD-051, DSP-121。4.186.0。BUG-115）。

// wrapLargeEmoji は、サニタイズとその後の走査がすべて済んだ html の文字の中の、MD-051 の 26 種の字と U+FE0F の組を包む。
// ほかのトークンは元のバイト列のまま返す。U+FE0F が無ければ何もしない（NFR-011）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換え、Render の最後で呼ぶ（UT-236 が赤）。
func wrapLargeEmoji(html string) string {
	return html
}
