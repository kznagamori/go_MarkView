package renderer

// このファイルは、見出しの行だけの表（本文の行が無い表）の後ろに、次の項目か別のブロックがあるリストを、cmark-gfm と同じく広いリスト
// （項目の文字を p で包む）にする（MD-022, MD-024, IMP-111。4.289.0。BUG-214）。
//
// cmark-gfm は、区切りの行を読み終えた所で「最後の行が空行だった」という印を表に付ける。本文の行が続けば印は外れるが、続かなければ
// 残り、表の後ろに空行があるものとしてリストの広さを決める。goldmark は実際に空行があるかだけを見る。

import (
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Close は、見出しの行だけの表で広くなるリストを広いリストにしてから、標準の Close（段落の包みを外すかを決める）を呼ぶ。
// 中のブロックは先に閉じているので、表になる段落は、ここではもう表になっている。
func (p tableListParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	if list, ok := node.(*ast.List); ok && list.IsTight && loosenedByTable(list) {
		list.IsTight = false
	}
	p.BlockParser.Close(node, reader, pc)
}

// loosenedByTable は、list の項目の中に、見出しの行だけの表で終わり、後ろに次の項目か別のブロックがあるものがあるか。
func loosenedByTable(list *ast.List) bool {
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		for block := item.FirstChild(); block != nil; block = block.NextSibling() {
			if (item.NextSibling() != nil || block.NextSibling() != nil) && endsWithBareTable(block) {
				return true
			}
		}
	}
	return false
}

// endsWithBareTable は、block が見出しの行だけの表か、それで終わるリストか。cmark-gfm と同じく、中へたどるのはリストと項目だけで、
// 引用の中は見ない。
func endsWithBareTable(block ast.Node) bool {
	for block != nil && (block.Kind() == ast.KindList || block.Kind() == ast.KindListItem) {
		block = block.LastChild()
	}
	return block != nil && block.Kind() == extast.KindTable && block.ChildCount() == 1
}
