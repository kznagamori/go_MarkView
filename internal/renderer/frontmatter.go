package renderer

import "bytes"

// 本ファイルは Front Matter（MD-073）の区間を決める前処理を持つ（IMP-111, IMP-121, IMP-125。4.116.0。BUG-042）。

// Front Matter の区切り（MD-073, IMP-125）。
const (
	yamlFence = "---"
	tomlFence = "+++"
)

// frontMatter は前処理（preprocess）が見つけた Front Matter（MD-073, IMP-125）。
type frontMatter struct {
	Format string // "yaml" | "toml"
	Text   []byte // 開きの区切りの行から閉じの区切りの行まで（区切りの行を含む。閉じの行の後ろの改行は含めない）。原文に出す
	Body   []byte // 区切りの間（開きの行の次の行の頭から、閉じの行の頭まで）。表を作るために解釈する。2 行目から始まる
}

// preprocess は Front Matter を本文から取り除き、goldmark に渡す本文と、本文の位置を元のソースの位置へ
// 戻すために足す量（shift）と、見つけた Front Matter（無ければ nil）を返す（IMP-111, IMP-121, IMP-125）。
//
// **前処理とずれの量はこの 1 つの関数が返す。** Render・Locate・Visible の 3 か所が同じ関数を使い、
// 区間を 1 か所で求める（器・書き換えの位置・行の目印・見える文字が同じ区間を使う。IMP-121, IMP-123, IMP-129）。
//
// **YAML（`---`）も TOML（`+++`）も、文字列として取り除き、goldmark に渡さない**（4.116.0。BUG-042）。
// goldmark-meta は使わない——`-` だけでできた行をすべて区切りとみなし、YAML を読めないと行を本文に
// 残した。区切りの規則は isFence。**閉じの区切りが無ければ Front Matter とせず、本文として描く**
// （MD-073。1 行目の水平線や書きかけの文書を消さない。GitHub とも同じ）。そのときのずれは 0。
// v1.2.0-rc.4 までの「先頭に空行を足して goldmark-meta に読ませない」処理は要らない。
//
// Front Matter の行は、YAML や TOML として読めなくても本文に出さない（MD-073）。読めるかは器を作るとき
// （renderFrontMatter）に決める。
func preprocess(source []byte) (body []byte, shift int, fm *frontMatter) {
	for _, f := range [...]struct{ fence, format string }{{yamlFence, "yaml"}, {tomlFence, "toml"}} {
		if fm, rest, ok := cutFrontMatter(source, f.fence, f.format); ok {
			// rest は source の末尾の部分スライスである。
			return rest, len(source) - len(rest), fm
		}
	}
	return source, 0, nil
}

// cutFrontMatter は、1 行目が fence の区切りで、その後に同じ区切りの閉じがあれば、Front Matter と、
// 閉じの行の後ろの本文を返す。どちらかが無ければ ok は偽。
func cutFrontMatter(source []byte, fence, format string) (fm *frontMatter, rest []byte, ok bool) {
	first, _, hasNewline := bytes.Cut(source, []byte("\n"))
	if !hasNewline || !isFence(first, fence) {
		return nil, nil, false
	}

	// 閉じは、開きの行の後で最初の、同じ区切りだけの行（MD-073）。
	bodyStart := len(first) + 1
	for offset := bodyStart; offset < len(source); {
		line, next := source[offset:], len(source)
		if end := bytes.IndexByte(source[offset:], '\n'); end >= 0 {
			line, next = source[offset:offset+end], offset+end+1
		}
		if isFence(line, fence) {
			return &frontMatter{
				Format: format,
				Text:   source[:offset+len(line)],
				Body:   source[bodyStart:offset],
			}, source[next:], true
		}
		offset = next
	}
	return nil, nil, false
}

// isFence は line が区切り fence だけの行かを返す（MD-073, IMP-125）。
//
// **区切りの後ろの空白とタブは許す**（開きも閉じも同じ規則。BUG-042 の (d)。Claude の案）。
// **行頭の空白・区切りの文字の数の違い（`----` / `++++`）・`...` は区切りとしない**（BUG-042 の (b)(c)）。
// YAML と TOML の見分けを 1 つの判定にし、片方だけの誤りを起こさない（UT-211 のケース 15）。
func isFence(line []byte, fence string) bool {
	return string(bytes.TrimRight(line, " \t")) == fence
}
