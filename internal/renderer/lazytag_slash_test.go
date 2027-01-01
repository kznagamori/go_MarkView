package renderer

import (
	"strings"
	"testing"
)

// TestRender_RawSlashTagLine は、名前のすぐ後ろを `/>` で終えた `<pre/>`・`<script/>`・`<style/>`・`<textarea/>` だけの行が、閉じのタグまで
// ではなく、次の空行までを生 HTML として出すことを検証する（UT-209 のケース 150〜153。根拠: MD-072 / IMP-111。BUG-204）。
//
// **ケース 150・151 と、152・153 は対で書く**——前だけなら「この形なら、段落の途中でも、後ろに文字があっても始める」実装や、「名前の後ろに
// 空白のある形も空行で終える」実装が通る。GitHub のファイルの表示で確かめた形は、名前の後ろに「公開」と書いた。ほかは、cmark-gfm を
// 手元で動かした結果と同じ形。
func TestRender_RawSlashTagLine(t *testing.T) {
	const b = "<p><strong>b</strong></p>\n"
	for _, tt := range []struct{ name, in, want string }{
		// ケース 150: 次の空行まで。空行の後ろは Markdown
		{"150 <pre/>（公開）", "<pre/>\n**a**\n\n**b**\n", "<pre/>\n**a**\n" + b},
		{"150 見出しが後ろにある <pre/>（公開）", "a\n\n <pre/>\n---\n\n## b\n", "<p>a</p>\n <pre/>\n---\n<h2 id=\"user-content-b\">b</h2>\n"},
		{"150 空行の前に閉じのタグがある（公開）", "<pre/>\n**a**\n</pre>\n\n**b**\n", "<pre/>\n**a**\n</pre>\n" + b},
		{"150 閉じのタグでは終わらない", "<pre/>\n</pre>\n**a**\n\n**b**\n", "<pre/>\n</pre>\n**a**\n" + b},
		{"150 <style/>", "<style/>\n**a**\n\n**b**\n", "&lt;style/&gt;\n**a**\n" + b},
		{"150 <script/>", "<script/>\n**a**\n\n**b**\n", "&lt;script/&gt;\n**a**\n" + b},
		{"150 <textarea/>", "<textarea/>\n**a**\n\n**b**\n", "&lt;textarea/&gt;\n**a**\n" + b},
		{"150 大文字・3 つの字下げ・行の終わりの空白", "   <STYLE/>  \n**a**\n\n**b**\n", "   &lt;STYLE/&gt;  \n**a**\n" + b},
		{"150 見出しのすぐ次（公開）", "# a\n<pre/>\n- a\n\n**b**\n", "<h1 id=\"user-content-a\">a</h1>\n<pre/>\n- a\n" + b},

		// ケース 151: 入れ物の中と、入れ物・表のすぐ次（ケース 118・134・139 と同じ所で切る）
		{"151 引用の中", "> <pre/>\n> **a**\n>\n> **b**\n", "<blockquote>\n<pre/>\n**a**\n" + b + "</blockquote>\n"},
		{"151 項目の中", "- <style/>\n  **a**\n\n  **b**\n", "<ul>\n<li>\n&lt;style/&gt;\n**a**\n" + b + "</li>\n</ul>\n"},
		{"151 引用のすぐ次", "> a\n<style/>\n\n**b**\n", "<blockquote>\n<p>a</p>\n</blockquote>\n&lt;style/&gt;\n" + b},
		{"151 項目のすぐ次（公開）", "1. a\n<pre/>\n**a**\n</pre>\n\n**b**\n", "<ol>\n<li>a</li>\n</ol>\n<pre/>\n**a**\n</pre>\n" + b},
		{"151 表のすぐ次", "| a | b |\n| --- | --- |\n<style/>\n\n**b**\n", wantHeadOnly + "&lt;style/&gt;\n" + b},

		// ケース 152: 段落の途中と、タグだけでない行は、段落の文字
		{"152 後ろに文字（公開）", "<pre/>a</pre>\n**b**\n", "<p><pre/>a</pre>\n<strong>b</strong></p>\n"},
		{"152 段落のすぐ次（公開）", "a\n<pre/>\n**b**\n", "<p>a\n<pre/>\n<strong>b</strong></p>\n"},
		{"152 項目の中の段落のすぐ次（公開）", "1. a\n   <pre/>\n   **b**\n", "<ol>\n<li>a\n<pre/>\n<strong>b</strong></li>\n</ol>\n"},
		{"152 項目のすぐ次で、後ろに文字（公開）", "1. a\n<pre/> **b** </pre>\n", "<ol>\n<li>a\n<pre/> <strong>b</strong> </pre></li>\n</ol>\n"},
		{"152 2 つのタグ", "<style/><style/>\n**b**\n", "<p>&lt;style/&gt;&lt;style/&gt;\n<strong>b</strong></p>\n"},
		{"152 <script/> の後ろに文字", "<script/> **b**\n", "<p>&lt;script/&gt; <strong>b</strong></p>\n"},

		// ケース 153: 名前の後ろが空白か > の形は、今までどおり、閉じのタグまで（空行では終わらない）
		{"153 <style />", "<style />\n\n**a**\n</style>\n**b**\n", "&lt;style /&gt;\n\n**a**\n&lt;/style&gt;\n" + b},
		{"153 <script src=\"x\"/>", "<script src=\"x\"/>\n\n**a**\n", "&lt;script src=&#34;x&#34;/&gt;\n\n**a**\n"},
		{"153 <pre>", "<pre>\n\n**a**\n</pre>\n**b**\n", "<pre>\n\n**a**\n</pre>\n" + b},
		{"153 段落のすぐ次の <style>", "a\n<style>\n\n**a**\n</style>\n**b**\n", "<p>a</p>\n&lt;style&gt;\n\n**a**\n&lt;/style&gt;\n" + b},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestLocate_RawSlashTagLine は、`<pre/>` の行から次の空行までのタスクは数えず、空行の後ろのタスクを、描画も書き換えの位置も数えることを
// 検証する（UT-218 のケース 25。根拠: FR-141 / IMP-120, IMP-121。BUG-204）。
func TestLocate_RawSlashTagLine(t *testing.T) {
	src := "<pre/>\n- [ ] a\n\n- [ ] b\n"
	locs := locate(t, src)
	if len(locs.Tasks) != 1 {
		t.Fatalf("Tasks が %d 個, want 1: %+v", len(locs.Tasks), locs.Tasks)
	}
	if got := src[locs.Tasks[0].Start-3:]; !strings.HasPrefix(got, "- [ ] b") {
		t.Errorf("Tasks[0] が指すのは %q の中, want 項目 b", got)
	}
	res, _ := renderWithKey(t, src, testRefKey)
	if n := strings.Count(res.HTML, ":task:"); n != 1 {
		t.Errorf("タスクの目印が %d 個, want 1\n出力: %s", n, res.HTML)
	}
}
