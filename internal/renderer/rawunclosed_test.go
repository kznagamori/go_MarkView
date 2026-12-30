package renderer

import (
	"strings"
	"testing"
	"time"
)

// 本ファイルは、文の途中に書いた、閉じの無い注釈などの始まり（`a <!-- b`）を検証する（4.263.0。BUG-191）。
//
// goldmark は、始まりのたびに段落の終わりまで閉じを探す。閉じが無ければ何も読めないので、始まりを含む行が並ぶと、時間が行の数の
// 2 乗に伸びていた（2 万行で約 12 秒）。

// TestRender_UnclosedRawHTMLLong は、閉じの無い始まりを含む行が並んでも、時間が行の数の 2 乗に伸びないことを検証する
// （UT-209 のケース 131。根拠: NFR-011 / IMP-111。BUG-191）。
func TestRender_UnclosedRawHTMLLong(t *testing.T) {
	n := longCount(20_000)
	for _, tt := range []struct {
		name, unit, text string
	}{
		{"注釈", "a <!-- b\n", "&lt;!-- b"},
		{"処理命令", "a <? b\n", "&lt;? b"},
		{"CDATA", "a <![CDATA[ b\n", "&lt;![CDATA[ b"},
		{"宣言", "a <!D b\n", "&lt;!D b"},
		{"4 つを 1 行に", "a <!-- b <? c <![CDATA[ d <!D e\n", "&lt;!-- b &lt;? c &lt;![CDATA[ d &lt;!D e"},
		{"数式の後ろ", "$$a$$ <!-- b\n", "&lt;!-- b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			out := render(t, strings.Repeat(tt.unit, n))
			if d := time.Since(start); d > longLimit(5*time.Second) {
				t.Errorf("%v かかった", d)
			}
			if got := strings.Count(out, tt.text); got != n {
				t.Errorf("%q が %d 個, want %d", tt.text, got, n)
			}
		})
	}
}

// TestRender_UnclosedRawHTML は、閉じの無い始まりが文字で出て、その後ろの、閉じのあるものは今までどおり読むことを検証する
// （UT-209 のケース 132・133。根拠: MD-072 / IMP-111。BUG-191）。
//
// **131 と両方向である。** 131 だけなら、閉じの無い始まりが 1 つあれば文書の残りをすべて文字にする実装が通る。
func TestRender_UnclosedRawHTML(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string
	}{
		// ケース 132: 閉じのあるものは読む
		{"次の段落", "a <!-- b\nc <!-- d\n\ne <!-- f --> g", []string{"<p>a &lt;!-- b\nc &lt;!-- d</p>", "<p>e  g</p>"}},
		{"表の次のセル", "| a <!-- b | c <!-- d --> e |\n| --- | --- |", []string{">a &lt;!-- b</th>", ">c  e</th>"}},
		{"注釈の後ろの処理命令", "a <!-- b\nc <? d ?> e", []string{"<p>a &lt;!-- b\nc  e</p>"}},
		{"処理命令の後ろの注釈", "a <? b\nc <!-- d --> e", []string{"<p>a &lt;? b\nc  e</p>"}},
		{"CDATA の後ろの注釈", "a <![CDATA[ b\nc <!-- d --> e", []string{"<p>a &lt;![CDATA[ b\nc  e</p>"}},
		{"注釈の後ろのタグ", "a <!-- b\nc <b>d</b> e", []string{"<p>a &lt;!-- b\nc <b>d</b> e</p>"}},
		{"後ろの行で閉じる", "a <!-- b\nc <!-- d --> e", []string{"<p>a  e</p>"}},
		{"始まりではない <!-", "a <!-b\nc <!-- d --> e", []string{"<p>a &lt;!-b\nc  e</p>"}},
		{"始まりではない <![", "a <![b\nc <![CDATA[d]]> e", []string{"<p>a &lt;![b\nc  e</p>"}},
		{"始まりではない <!b", "a <!b\nc <!D d> e", []string{"<p>a &lt;!b\nc  e</p>"}},
		{"空の注釈の後ろ", "a <!--> b <!---> c <!-- d", []string{"<p>a  b  c &lt;!-- d</p>"}},

		// ケース 133: 数式の後ろを先に読んでも、手前の、閉じのあるものは読む
		{"同じ行の手前の注釈", "$$x$$ <!-- a --> <!-- b", []string{"</span>  &lt;!-- b</p>"}},
		{"同じ行の手前の注釈。後ろの行にも", "$$x$$ <!-- a --> <!-- b\n文 <!-- c", []string{"</span>  &lt;!-- b\n文 &lt;!-- c</p>"}},
		{"行をまたぐ手前の注釈", "$$x$$ <!-- a\n--> <!-- b", []string{"</span>  &lt;!-- b</p>"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := render(t, tt.in+"\n")
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("出力に %q が無い\n出力: %s", want, out)
				}
			}
		})
	}
}
