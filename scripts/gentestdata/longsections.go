package main

// longsections.go — generated/long-sections.md（E2E-012。E2E-253 の手順 7。BUG-061。4.133.0）。
//
// **節の長い文書である。** 見出しの無い所から別の見出しの無い所へ一気に動かしたときに、アウトラインの強調が
// 前の節のまま止まらないかを見る（FR-042）。どの節も 3 画面より長くし、スクロールバーのつまみをどこで離しても
// 見出しが画面に無いようにする。**段落を `節 <n> の段落 <m>` で始める**——いま見えている節を本文で見分けるため。

import (
	"bufio"
	"fmt"
)

// 節と段落の数（E2E-012 の定義）。
//
// 段落は初期サイズのウィンドウの本文の幅で 2〜3 行になり、1 節が約 5,600 px になる（Windows の Edge で実測）
// ——高さ 1,440 の画面で最大化しても 3 画面より長い。
const (
	longSections          = 10
	longSectionParagraphs = 60
)

// writeLongSections は long-sections.md を書く。
func writeLongSections(w *bufio.Writer) error {
	_, err := w.WriteString(`# 節の長い文書（アウトラインの強調の確認用）

このファイルは ` + "`scripts/gentestdata`" + ` が生成したものです（E2E-012）。
スクロールバーのつまみを一気に引いて離したときに、アウトラインの強調が、本文に見えている節と同じになるかを見るために使います（E2E-253 の手順 7）。

`)
	if err != nil {
		return err
	}

	for section := 1; section <= longSections; section++ {
		if _, err := fmt.Fprintf(w, "## 節 %d\n\n", section); err != nil {
			return err
		}

		for paragraph := 1; paragraph <= longSectionParagraphs; paragraph++ {
			_, err := fmt.Fprintf(w,
				"節 %d の段落 %d です。どの段落もこのように節の番号で始めてあり、見出しが画面に無い所でも、"+
					"いま見えている節が本文で分かります。アウトラインで強調されている節の番号が、この番号と同じであることを確かめます。"+
					"前の節のまま止まっていたら不具合です。スクロールバーのつまみは、見出しが画面に見えない所で離します。\n\n",
				section, paragraph)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
