package document

import (
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// UT-128: コメントの取り除き方。根拠: FR-161, FR-162, MD-093 / IMP-139（4.172.0）。
//
// 途中のコメントは、前後のブロックを区切る役目も持っている。ただ取り除くと、前後の段落が 1 つにつながり、2 つの
// リストが 1 つになる。決めた例（書かれる文字そのもの）と、組み合わせ（見え方が変わらないこと）の 2 つで見る。

// removedComment は、取り除く 1 行のコメント。
const removedComment = "<!-- L1: c -->"

// TestRemoveComments_Examples は、取り除いた後に書かれる文字を検証する（UT-128 のケース 1〜11）。
func TestRemoveComments_Examples(t *testing.T) {
	r := renderer.New()
	const c = removedComment

	tests := []struct{ name, doc, want string }{
		{"1: 末尾の 1 つ", "p\n\n" + c + "\n", "p\n"},
		{"2: 末尾の 2 つ（後ろの空行は残す）", "p\n\n" + c + "\n" + c + "\n\n\n", "p\n\n\n"},
		{"3: 前も次もリスト", "- a\n\n" + c + "\n- b\n", "- a\n\n<!-- -->\n- b\n"},
		{"4: 次の行が空白で始まる（前がリスト）", "- a\n\n" + c + "\n\n  b\n", "- a\n\n<!-- -->\n\n  b\n"},
		{"4: 次の行が空白で始まる（字下げのコード）", "p\n\n" + c + "\n\n    code\n", "p\n\n<!-- -->\n\n    code\n"},
		{"5: 続けて並んだもの", "- a\n\n" + c + "\n" + c + "\n\n" + c + "\n- b\n", "- a\n\n<!-- -->\n- b\n"},
		{"6: 前後がどちらも空行", "p1\n\n" + c + "\n\np2\n", "p1\n\np2\n"},
		{"7: どちらも空行でない", "p1\n" + c + "\np2\n", "p1\n\np2\n"},
		{"8: 前だけ空行", "p1\n\n" + c + "\np2\n", "p1\n\np2\n"},
		{"8: 後だけ空行", "p1\n" + c + "\n\np2\n", "p1\n\np2\n"},
		{"9: 前がリストでない", "p\n\n" + c + "\n- b\n", "p\n\n- b\n"},
		{"10: 隣がほかの注釈", "p\n\n<!-- TODO -->\n" + c + "\nq\n", "p\n\n<!-- TODO -->\nq\n"},
	}
	for _, tt := range tests {
		for _, v := range []struct{ name, doc, want string }{
			{"LF", tt.doc, tt.want},
			{"BOM と CRLF", bom + crlf(tt.doc), bom + crlf(tt.want)}, // ケース 11
		} {
			t.Run(tt.name+"/"+v.name, func(t *testing.T) {
				n := strings.Count(v.doc, c)
				ch, deleted, err := PlanDeleteAllComments(r, []byte(v.doc))
				if err != nil || deleted != n {
					t.Fatalf("PlanDeleteAllComments: n = %d, err = %v, want %d, nil", deleted, err, n)
				}
				if got := string(spliceAll(t, []byte(v.doc), ch)); got != v.want {
					t.Errorf("すべて消した結果 = %q, want %q", got, v.want)
				}
				if n != 1 {
					return
				}
				// 1 つだけのものは、「消す」でも同じになる（同じ関数を使う。IMP-139）
				one, err := PlanDeleteComment(r, []byte(v.doc), 0)
				if err != nil {
					t.Fatalf("PlanDeleteComment がエラーを返した: %v", err)
				}
				if got := string(spliceAll(t, []byte(v.doc), one)); got != v.want {
					t.Errorf("消した結果 = %q, want %q", got, v.want)
				}
			})
		}
	}
}

// neighbor は組み合わせの片側のブロック。
type neighbor struct {
	name string
	src  string // 最後の改行まで（無しは空）
	list bool   // 前: リストか / 後: 最初の行がリストの記号で始まるか
}

// removeBefore は前のブロック（27 通り）。
var removeBefore = []neighbor{
	{name: "無し"},
	{name: "段落", src: "before\n"},
	{name: "詰まったリスト", src: "- a\n- b\n", list: true},
	{name: "広いリスト", src: "- a\n\n- b\n", list: true},
	{name: "番号のリスト", src: "1. a\n2. b\n", list: true},
	{name: "タスク", src: "- [ ] a\n- [x] b\n", list: true},
	{name: "入れ子のリスト", src: "- a\n  - b\n", list: true},
	{name: "中にフェンスのあるリスト", src: "- a\n\n  ```\n  x\n  ```\n", list: true},
	{name: "引用", src: "> a\n"},
	{name: "Alert", src: "> [!NOTE]\n> a\n"},
	{name: "表", src: "| a | b |\n| - | - |\n| 1 | 2 |\n"},
	{name: "```go", src: "```go\na\n```\n"},
	{name: "```mermaid", src: "```mermaid\ngraph TD\n```\n"},
	{name: "字下げのコード", src: "q\n\n    code\n"},
	{name: "## の見出し", src: "## h\n"},
	{name: "Setext 見出し", src: "h\n===\n"},
	{name: "水平線", src: "***\n"},
	{name: "<div> 1 行", src: "<div>a</div>\n"},
	{name: "閉じていない <div> と段落", src: "<div>\n\nin\n"},
	{name: "<details>", src: "<details>\n<summary>s</summary>\n\nin\n\n</details>\n"},
	{name: "脚注の参照と定義", src: "a[^1]\n\n[^1]: note\n"},
	{name: "リンク参照と定義", src: "[a]\n\n[a]: https://example.com\n"},
	{name: "ブロックの数式", src: "$$\nx\n$$\n"},
	{name: "<!-- TODO -->", src: "q\n\n<!-- TODO -->\n"},
	{name: "行末が空白 2 つの段落", src: "before  \n"},
	{name: "URL だけの段落", src: "https://example.com/a\n"},
	{name: "<pre>", src: "<pre>\na\n</pre>\n"},
}

// removeAfter は後のブロック（26 通り）。
var removeAfter = []neighbor{
	{name: "無し"},
	{name: "段落", src: "after\n"},
	{name: "- のリスト", src: "- c\n- d\n", list: true},
	{name: "* のリスト", src: "* c\n* d\n", list: true},
	{name: "3. のリスト", src: "3. c\n4. d\n", list: true},
	{name: "1. のリスト", src: "1. c\n2. d\n", list: true},
	{name: "タスク", src: "- [ ] c\n", list: true},
	{name: "引用", src: "> c\n"},
	{name: "Alert", src: "> [!TIP]\n> c\n"},
	{name: "表", src: "| c | d |\n| - | - |\n| 3 | 4 |\n"},
	{name: "```go", src: "```go\nc\n```\n"},
	{name: "字下げのコード", src: "    code2\n"},
	{name: "空白 2 つで始まる段落", src: "  after\n"},
	{name: "空白 3 つで始まるリスト", src: "   - c\n   - d\n"},
	{name: "## の見出し", src: "## h2\n"},
	{name: "水平線", src: "***\n"},
	{name: "=== だけの行", src: "===\n"},
	{name: "<div>", src: "<div>c</div>\n"},
	{name: "</div>", src: "</div>\n"},
	{name: "脚注の定義", src: "[^2]: note2\n"},
	{name: "リンク参照の定義", src: "[c]: https://example.com/c\n"},
	{name: "\"title\" だけの行", src: "\"title\"\n"},
	{name: "ブロックの数式", src: "$$\ny\n$$\n"},
	{name: "<!-- TODO2 -->", src: "<!-- TODO2 -->\n\nr\n"},
	{name: "<b> で始まる段落", src: "<b>c</b> after\n"},
	{name: "空白 4 つで始まるフェンス", src: "    ```\n    c\n    ```\n"},
}

// TestRemoveComments_Combinations は、前後のブロックのどの組み合わせでも、途中のコメントを取り除いて見え方が
// 変わらないことを検証する（UT-128 のケース 12〜16）。
//
// **この組み合わせを、決めた例だけに減らさない**（31 章の IMPORTANT）。仕様を書くときの試作では、空行で詰めるだけの
// 実装は 156 通りで見え方が変わり、そのうち 16 通りはブロックの並びの比較では見つからなかった。HTML を比べるのは
// このテストだけである。goldmark の規則を試しているのではない（UT-034）——比べているのは、MarkView が決めた
// 取り除き方の前と後である。
func TestRemoveComments_Combinations(t *testing.T) {
	r := renderer.New()
	if len(removeBefore) != 27 || len(removeAfter) != 26 {
		t.Fatalf("前提: 一覧の数 = %d × %d, want 27 × 26", len(removeBefore), len(removeAfter))
	}

	checked, failed := 0, 0
	for _, b := range removeBefore {
		for _, a := range removeAfter {
			for _, gap := range []struct{ name, before, after string }{
				{"空行なし", "", ""}, {"前に空行", "\n", ""}, {"後に空行", "", "\n"}, {"前後に空行", "\n", "\n"},
			} {
				doc := b.src + gap.before + removedComment + "\n" + gap.after + a.src
				if got := readComments(t, r, doc); len(got) != 1 {
					continue // 一番外側の単独のブロックにならない組み合わせは飛ばす（ケース 12）
				}
				checked++
				if failed >= 10 {
					continue // 落ちたときに、同じ原因の失敗で出力を埋めない
				}
				name := b.name + " / " + gap.name + " / " + a.name
				ch, err := PlanDeleteComment(r, []byte(doc), 0)
				if err != nil { // ケース 14
					failed++
					t.Errorf("%s: PlanDeleteComment のエラー = %v, want nil", name, err)
					continue
				}
				after := string(spliceAll(t, []byte(doc), ch))
				// ケース 13: 見え方が変わらない（鍵を渡さないので、行番号の目印は出ない）
				was, now := bodyHTML(t, r, []byte(doc), renderer.Options{}), bodyHTML(t, r, []byte(after), renderer.Options{})
				if was != now {
					failed++
					t.Errorf("%s: 見え方が変わった\n前: %s\n後: %s\n取り除いた後のソース: %q", name, was, now, after)
				}
				if got := readComments(t, r, after); len(got) != 0 {
					failed++
					t.Errorf("%s: コメントが残った: %+v", name, got)
				}
				// ケース 16: <!-- --> が残ってよい組み合わせ
				if strings.Contains(after, "<!-- -->") {
					indented := strings.HasPrefix(a.src, " ") || strings.HasPrefix(a.src, "\t")
					if b.src == "" || !indented && !(b.list && a.list) {
						failed++
						t.Errorf("%s: <!-- --> が残った: %q", name, after)
					}
				}
			}
		}
	}

	// ケース 15: 飛ばしすぎて、何も見ないまま通らない
	if checked < 2000 {
		t.Errorf("確かめた組み合わせ = %d 通り, want 2,000 通り以上", checked)
	}
	t.Logf("確かめた組み合わせ: %d 通り", checked)
}
