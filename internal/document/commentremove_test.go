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

// TestRemoveComments_Examples は、取り除いた後に書かれる文字を検証する（UT-128 のケース 1〜11・17〜20）。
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
		{"19: 次の行がほかの注釈", "p\n" + c + "\n<!-- TODO -->\nq\n", "p\n<!-- TODO -->\nq\n"},
		// 前に何も無ければ、つながる相手が無い。文書の頭は、前が空行のものとして扱う
		{"17: 文書の頭（次が空行）", c + "\n\np\n", "p\n"},
		{"17: 文書の頭（次が空行でない）", c + "\np\n", "p\n"},
		{"17: 文書の頭（次が字下げのコード）", c + "\n\n    code\n", "    code\n"},
		{"17: Front Matter の直後（次が字下げのコード）", "---\na: 1\n---\n\n" + c + "\n\n    code\n", "---\na: 1\n---\n\n    code\n"},
		// ただ取り除くと、後ろが Front Matter になって本文から消える。確かめで見つけて、中身の無い注釈に替える
		{"18: 規則の外の形（取り除くと Front Matter になる）", c + "\n---\na: 1\n---\n", "<!-- -->\n---\na: 1\n---\n"},
		{"18: 規則の外の形（取り除くと TOML の Front Matter になる）", c + "\n+++\na = 1\n+++\nfoo\n", "<!-- -->\n+++\na = 1\n+++\nfoo\n"},
		// 前の `<!--` が空行で閉じずに終わっており、取り除くコメントの `-->` が閉じていた。ただ取り除くと、後ろの本文がすべて消える
		{"20: 閉じていない注釈の後ろ", "</div>\n<!-- x\n\ny -->\n\n" + c + "\n\nbody\n", "</div>\n<!-- x\n\ny -->\n\n<!-- -->\n\nbody\n"},
		{"20: リストの中の閉じていない注釈の後ろ", "- a\n\n  <!-- x\ny -->\n\n" + c + "\n\nbody\n", "- a\n\n  <!-- x\ny -->\n\n<!-- -->\n\nbody\n"},
		{"20: 閉じた注釈の後ろ", "</div>\n<!-- x -->\n\n" + c + "\n\nbody\n", "</div>\n<!-- x -->\n\nbody\n"},
		{"19: <!-- --> が要るまとまりと、要らないまとまり", "- a\n\n" + c + "\n- b\n\np1\n\n" + c + "\n\np2\n", "- a\n\n<!-- -->\n- b\n\np1\n\np2\n"},
	}
	for _, tt := range tests {
		for _, v := range []struct{ name, doc, want string }{
			{"LF", tt.doc, tt.want},
			{"BOM と CRLF", bom + crlf(tt.doc), bom + crlf(tt.want)}, // ケース 11
		} {
			t.Run(tt.name+"/"+v.name, func(t *testing.T) {
				n := strings.Count(v.doc, c)
				ch, deleted, err := PlanDeleteAllComments(r, []byte(v.doc), false)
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

// TestRemoveComments_LineMarks は、コメントを取り除いても、後ろの行番号の目印が消えないことを検証する
// （UT-128 のケース 22・23。根拠: FR-028, FR-161, MD-093 / IMP-139。4.189.0。BUG-133）。
//
// 前の閉じていない `<!-- x` を閉じていたのは、取り除くコメントの `-->` である。ただ取り除くと、次の注釈の `-->` が代わりに閉じ、
// その前に書いてある目印だけが消える。**見える文字は変わらない**ので、文字だけを比べる確かめは通ってしまう。
func TestRemoveComments_LineMarks(t *testing.T) {
	r := renderer.New()
	del := func(raw []byte) (Change, error) { return PlanDeleteComment(r, raw, 0) }
	all := func(done bool) func([]byte) (Change, error) {
		return func(raw []byte) (Change, error) {
			ch, _, err := PlanDeleteAllComments(r, raw, done)
			return ch, err
		}
	}
	move := func(raw []byte) (Change, error) {
		ch, _, _, err := PlanMoveComments(r, raw, []int{1})
		return ch, err
	}
	const (
		open   = "- a\n\n  <!-- x\ny -->\n"
		closed = "- a\n\n  <!-- x -->\n"
		tail   = "<!-- n -->z\n"
		c      = "<!-- L1: c -->\n"
		done   = "<!-- L1 [done]: c -->\n"
		moved  = "<!-- L1 [yellow]: c -->\n" // まとめ直すと、色の無い c に黄の印が付く（FR-162。4.317.0）
	)
	for _, tt := range []struct {
		name, doc string
		plan      func([]byte) (Change, error)
		want      string
	}{
		{"22: 消す", open + c + tail, del, open + "<!-- -->\n" + tail},
		{"22: すべて消す", open + c + tail, all(false), open + "<!-- -->\n" + tail},
		{"22: 完了したものだけを消す", open + done + tail, all(true), open + "<!-- -->\n" + tail},
		{"22: まとめ直す", open + c + tail, move, open + "<!-- -->\n" + tail + "\n" + moved},
		{"23: 消す（注釈は閉じている）", closed + c + tail, del, closed + "\n" + tail},
		{"23: まとめ直す（注釈は閉じている）", closed + c + tail, move, closed + "\n" + tail + "\n" + moved},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ch, err := tt.plan([]byte(tt.doc))
			if err != nil {
				t.Fatalf("エラーを返した: %v", err)
			}
			after := spliceAll(t, []byte(tt.doc), ch)
			if string(after) != tt.want {
				t.Errorf("結果 = %q\nwant %q", after, tt.want)
			}
			res, err := r.Render(after, renderer.Options{RefKey: testKey})
			if err != nil {
				t.Fatalf("前提: Render がエラーを返した: %v", err)
			}
			if !strings.Contains(res.HTML, `"></span>z`) { // 目印は、z の行のブロックのすぐ前に書く（IMP-129）
				t.Errorf("最後の行の目印が無い:\n%s", res.HTML)
			}
		})
	}
}

// TestRemoveComments_MixedNewlines は、CR だけの改行と LF が混ざった文書で、取り除いた所の前後が 1 つの CRLF につながらない
// ことを検証する（UT-128 のケース 21。根拠: FR-143, FR-161 / IMP-139。4.178.0）。
//
// つながると、残したはずの空行が無くなり、行番号が 1 つ動いたのに、改行の数は変わらないので描き直さない。リストの項目の中へ
// 表が入る形は、ブロックの並びの比較でも気づけない（入れ子の深さを持たない）。
func TestRemoveComments_MixedNewlines(t *testing.T) {
	r := renderer.New()
	const c = removedComment

	for _, tt := range []struct{ name, doc, want string }{
		{"空行を 1 つ残す形", "# a\r" + c + "\nb\n", "# a\r<!-- -->\nb\n"},
		{"行ごと取り除く形", "# a\r" + c + "\n\nb\n", "# a\r<!-- -->\n\nb\n"},
		{"表がリストに入る形", "1. a\r" + c + "\n| a | b |\n| - | - |\n| 1 | 2 |\n", "1. a\r<!-- -->\n| a | b |\n| - | - |\n| 1 | 2 |\n"},
		// 前後の空行を 1 つ減らす形で、つながるもの。中身の無い注釈に替えたので、ほかのコメントの番号は動かない
		{"空行を減らす形", "a\r\r" + c + "\n\n\nb\n\n<!-- L6: z -->\n", "a\r\r<!-- -->\n\n\nb\n\n<!-- L6: z -->\n"},
		{"つながらない形", "# a\n" + c + "\rb\n", "# a\n\rb\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ch, err := PlanDeleteComment(r, []byte(tt.doc), 0)
			if err != nil {
				t.Fatalf("エラー = %v, want nil", err)
			}
			after := spliceAll(t, []byte(tt.doc), ch)
			if string(after) != tt.want {
				t.Errorf("結果 = %q, want %q", after, tt.want)
			}
			sameBody(t, r, []byte(tt.doc), after, renderer.Options{})
		})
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
