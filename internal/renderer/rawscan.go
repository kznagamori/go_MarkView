package renderer

// このファイルは、生 HTML の綴りを golang.org/x/net/html のトークナイザと同じ区切りで読み、noscript のタグの位置を
// 探す（IMP-111。4.161.0。BUG-084 の直しのレビューの指摘 K31）。
//
// noscript の読み替え（rawfilter.go）は、トークナイザがタグとして読む `<noscript` だけに当てる。属性の値や注釈の中の
// `<noscript>` はタグにならないので、読み替えると書かれた文字（ツールチップ・代替テキスト）が変わるだけである。
// **区切りはトークナイザ（Tokenizer.Next・readTag・readTagAttrKey・readTagAttrVal・readMarkupDeclaration・readComment）
// に合わせる**——ずれて本物のタグを見落とすと、その後ろが文字になる（4.160.0 で直した BUG-084 の症状）。
//
// 読むのは渡された綴り（インラインの生 HTML 1 つか、HTML ブロック 1 つ）だけで、前の生 HTML の続きの状態は持たない
// （HTML ブロックが属性の値の途中で終わると、後ろの Go の出力までが値になる。文書がそう書かれたときだけで、tagfilter の
// 当たり方は変わらない）。tagfilter で文字にするタグの `<` は、文字として読む（文字になってからトークナイザに渡る）。

// noscriptTags は b の中で、トークナイザが noscript の開始タグか終了タグとして読む `<` の位置を、前から順に返す。
func noscriptTags(b []byte) []int {
	var at []int
	i := 0
	for i < len(b) {
		if b[i] != '<' || isFilteredTag(b, i) || i+1 >= len(b) {
			i++
			continue
		}
		c := b[i+1]
		switch {
		case isASCIILetter(c):
			if tagNameAt(b, i, "noscript") >= 0 {
				at = append(at, i)
			}
			i = skipTag(b, i+1)
		case c == '/':
			switch {
			case i+2 < len(b) && b[i+2] == '>': // `</>` は何も作らない
				i += 3
			case i+2 < len(b) && isASCIILetter(b[i+2]):
				if tagNameAt(b, i, "noscript") >= 0 {
					at = append(at, i)
				}
				i = skipTag(b, i+2)
			case i+2 < len(b):
				i = skipUntilCloseAngle(b, i+2) // `</` の後ろが文字でなければ、`>` までが注釈
			default:
				i += 2
			}
		case c == '!':
			i = skipMarkupDeclaration(b, i+2)
		case c == '?':
			i = skipUntilCloseAngle(b, i+1) // `<?` は `>` までが注釈
		default:
			i++
		}
	}
	return at
}

// skipTag は、タグの名前の 1 文字目の位置 j から、タグの終わりの `>` の直後の位置を返す（無ければ len(b)）。
// 属性の値の引用符の中の `>` では終わらない。
func skipTag(b []byte, j int) int {
	i := j
	for i < len(b) && !isTokenizerSpace(b[i]) && b[i] != '/' && b[i] != '>' {
		i++
	}
	i = skipTokenizerSpace(b, i)
	for i < len(b) {
		if b[i] == '>' {
			return i + 1
		}
		// 属性の名前（readTagAttrKey）。先頭の `=` は名前の文字として読む
		k := i
		for i < len(b) {
			c := b[i]
			if c == '=' && i == k {
				i++
				continue
			}
			if c == '=' || c == '/' || c == '>' || isTokenizerSpace(c) {
				break
			}
			i++
		}
		// 属性の値（readTagAttrVal）
		i = skipTokenizerSpace(b, i)
		if i >= len(b) {
			return i
		}
		switch b[i] {
		case '/':
			i++
		case '=':
			i = skipTokenizerSpace(b, i+1)
			if i >= len(b) {
				return i
			}
			switch q := b[i]; q {
			case '>':
			case '"', '\'':
				i++
				for i < len(b) && b[i] != q {
					i++
				}
				if i < len(b) {
					i++
				}
			default:
				for i < len(b) && !isTokenizerSpace(b[i]) && b[i] != '>' {
					i++
				}
			}
		}
		i = skipTokenizerSpace(b, i)
	}
	return i
}

// skipMarkupDeclaration は `<!` の直後の位置 i から、注釈（`<!--`…`-->`）か、`>` までの宣言の直後の位置を返す。
func skipMarkupDeclaration(b []byte, i int) int {
	if i+1 < len(b) && b[i] == '-' && b[i+1] == '-' {
		return skipComment(b, i+2)
	}
	return skipUntilCloseAngle(b, i)
}

// skipComment は `<!--` の直後の位置 i から、注釈の終わり（`-->`・`--!>`。`<!-->` と `<!--->` は空の注釈）の直後の
// 位置を返す（無ければ len(b)）。
func skipComment(b []byte, i int) int {
	dashes := 0
	beginning := true
	for i < len(b) {
		c := b[i]
		i++
		switch c {
		case '-':
			dashes++
			continue
		case '>':
			if dashes >= 2 || beginning {
				return i
			}
		case '!':
			if dashes >= 2 && i < len(b) {
				switch b[i] {
				case '>':
					return i + 1
				case '-':
					i++
					dashes = 1
					beginning = false
					continue
				}
			}
		}
		dashes = 0
		beginning = false
	}
	return i
}

// skipUntilCloseAngle は i から次の `>` の直後の位置を返す（無ければ len(b)）。
func skipUntilCloseAngle(b []byte, i int) int {
	for i < len(b) {
		if b[i] == '>' {
			return i + 1
		}
		i++
	}
	return i
}

// skipTokenizerSpace は i から、トークナイザの空白（タブ・改行・改ページ・復帰・空白。垂直タブは含まない）を飛ばす。
func skipTokenizerSpace(b []byte, i int) int {
	for i < len(b) && isTokenizerSpace(b[i]) {
		i++
	}
	return i
}

func isTokenizerSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\f'
}

func isASCIILetter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}
