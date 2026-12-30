package renderer

import (
	"bytes"
	"strconv"
	"unicode/utf8"

	yaml "go.yaml.in/yaml/v3"
)

// このファイルは、GitHub の YAML の読み手だけが断る書き方——二重引用符の中の `\'`——を見つける（IMP-125, MD-073。4.259.0。BUG-187）。
//
// go.yaml.in/yaml/v3 は `\'` を `'` と読むので、表は組める。GitHub は読めないとして、エラーと原文を出す。既定の表示は今までどおり
// 表にし（中身が読めるほうが役に立つ。利用者の判断）、`GitHub view` の間だけ GitHub と同じに見せる（別名と同じ形。frontmattergh.go）。

// yamlQuoteEscape は、`\'` を含む初めの二重引用符の値かキーの位置を「行:桁」で返す（無ければ空文字）。
//
// **位置は、GitHub がエラーに書くもの**（`… while parsing a quoted scalar at line 7 column 32`）と同じにする: 開きの引用符の位置で、行は
// 区切りの間の 1 起点（開きの区切りの行を数えない）、桁は 1 起点の文字数。行の数え方は yaml.v3 のまま（U+0085 などでも改める。
// GitHub の読み手も同じもとの作りなので、LF の行に直さない）。
//
// 木を書かれた順にたどり、カーソルを前へだけ動かす（値の数に比例する）。別名の先はたどらない（別名のノードに中身は無い）。
func yamlQuoteEscape(body []byte, root *yaml.Node) string {
	if root == nil || !bytes.Contains(body, []byte(`\'`)) {
		return ""
	}
	c := yamlCursor{src: body, line: 1, column: 1}
	stack := []*yaml.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for i := len(n.Content) - 1; i >= 0; i-- {
			stack = append(stack, n.Content[i])
		}
		if n.Kind != yaml.ScalarNode || n.Style&yaml.DoubleQuotedStyle == 0 {
			continue
		}
		c.moveTo(n.Line, n.Column)
		c.skipProperties()
		line, column := c.line, c.column
		if c.hasQuoteEscape() {
			return strconv.Itoa(line) + ":" + strconv.Itoa(column)
		}
	}
	return ""
}

// yamlCursor は、YAML の中身を yaml.v3 と同じ行と桁（1 起点。桁は文字数）で進むカーソルである。
type yamlCursor struct {
	src          []byte
	pos          int
	line, column int
}

func (c *yamlCursor) done() bool { return c.pos >= len(c.src) }

// next は 1 文字進む。
func (c *yamlCursor) next() {
	r, size := utf8.DecodeRune(c.src[c.pos:])
	c.pos += size
	switch r {
	case '\n', '\u0085', '\u2028', '\u2029':
		c.line++
		c.column = 1
	default:
		c.column++
	}
}

func (c *yamlCursor) moveTo(line, column int) {
	for !c.done() && (c.line < line || c.line == line && c.column < column) {
		c.next()
	}
}

// skipProperties は、値の前の錨（`&name`）と型（`!!str`）と、その後ろの空白・改行・注釈を飛ばし、開きの引用符まで進む——ノードの
// 位置は錨や型の頭なので、GitHub の書く位置とは違う。
func (c *yamlCursor) skipProperties() {
	for !c.done() && c.src[c.pos] != '"' {
		switch c.src[c.pos] {
		case '&', '!':
			c.skipUntil(" \t\n")
		case '#':
			c.skipUntil("\n")
		default:
			c.next()
		}
	}
}

func (c *yamlCursor) skipUntil(stop string) {
	for !c.done() && bytes.IndexByte([]byte(stop), c.src[c.pos]) < 0 {
		c.next()
	}
}

// hasQuoteEscape は、開きの引用符から閉じの引用符まで進み、その間に `\'` があるかを返す（見つけたらそこで止まる）。
func (c *yamlCursor) hasQuoteEscape() bool {
	if c.done() {
		return false
	}
	for c.next(); !c.done() && c.src[c.pos] != '"'; c.next() {
		if c.src[c.pos] != '\\' {
			continue
		}
		c.next()
		if c.done() || c.src[c.pos] == '\'' {
			return !c.done()
		}
	}
	return false
}
