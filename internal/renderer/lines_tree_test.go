package renderer

import (
	"io"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// linkRangeSpan は GitHub view の広い範囲の囲み（data-link-github。IMP-120）。
var linkRangeSpan = regexp.MustCompile(`(?s)<span data-link-github="[^"]*">(.*?)</span>`)

// stripMarkers は出力 HTML から、目印の属性（data-ref / data-link / data-line / data-locked / data-math-github / data-tex-github / data-display /
// data-no-link-github）と、
// span.line-mark・div.front-matter の要素（中身ごと）を取り除いた HTML を返す（UT-230 のケース 19）。
//
// **取り除くのは要素と属性だけとし、取り除いた要素の後ろの空白と改行の違いは比べない**（4.120.0）——
// 文字の先頭の空白は、どちらの側でも落とす（4.160.0。それまでは取り除いた要素の直後だけ）。**空白と改行だけの文字は、どちらの側でも落とす**
// （P40 の T40-8。サニタイズで中身ごと消える生 HTML（`<script>…</script>`）の前に目印を置くと、その後ろに
// 残る改行が目印の直後の文字になり、鍵ありの側でだけ削られて、鍵なしの側と食い違った。比べ方を両方の側で
// 同じにした。期待（目印を付けても構文木の形が変わらない）は変えていない）。
func stripMarkers(t *testing.T, s string) string {
	t.Helper()

	// GitHub view の広い範囲の span（IMP-138。4.163.0）は、鍵のあるときだけ付く。囲みだけを外し、中は残す。GitHub が独立した行に描くか
	// （data-display。IMP-146）も、鍵のあるときだけ決める（4.220.0）
	s = linkRangeSpan.ReplaceAllString(s, "$1")

	drop := map[string]bool{"data-ref": true, "data-link": true, "data-line": true, "data-locked": true, attrDataMathGitHub: true, attrDataTeXGitHub: true, attrDataDisplay: true, attrDataNoLinkGitHub: true}
	z := html.NewTokenizer(strings.NewReader(s))
	var (
		b       strings.Builder
		skip    int // 取り除く要素の中にいる深さ（0 なら外）
		skipTag string
	)
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if err := z.Err(); err != io.EOF {
				t.Fatalf("出力 HTML を読めない: %v", err)
			}
			return b.String()
		}
		tok := z.Token()

		if skip > 0 {
			switch {
			case tt == html.StartTagToken && tok.Data == skipTag:
				skip++
			case tt == html.EndTagToken && tok.Data == skipTag:
				skip--
			}
			continue
		}

		if tt == html.StartTagToken || tt == html.SelfClosingTagToken {
			var cls string
			for _, a := range tok.Attr {
				if a.Key == "class" {
					cls = a.Val
				}
			}
			if (tok.Data == "span" && cls == "line-mark") || (tok.Data == "div" && hasWord(cls, "front-matter")) {
				if tt == html.StartTagToken {
					skip, skipTag = 1, tok.Data
				}
				continue
			}
			attrs := tok.Attr[:0]
			for _, a := range tok.Attr {
				if !drop[a.Key] {
					attrs = append(attrs, a)
				}
			}
			tok.Attr = attrs
		}

		if tt == html.TextToken && strings.TrimSpace(tok.Data) == "" {
			continue // 空白と改行だけの文字は、どちらの側でも比べない
		}

		out := tok.String()
		if tt == html.TextToken {
			// 文字は実体参照を解いた値で比べる（どちらも同じ書き方で戻す）。**先頭の空白と改行は、どちらの側でも落とす**
			// （4.160.0。tagfilter で `<script>` が文字として残るようになり、生 HTML のブロックの前の目印の後ろでだけ
			// 先頭の改行が削られて、行の位置が食い違った。BUG-084。期待は変えていない）。**末尾の改行も同じ**（4.181.0。
			// 段落に入らない裸の文字の後ろに目印が入ると、続く改行が目印の前と後ろに分かれる。BUG-113 の見本）。
			out = strings.TrimRight(strings.TrimLeft(html.EscapeString(tok.Data), " \t\n"), "\n")
		}
		b.WriteString(out)
	}
}

// hasWord は空白区切りの class に語 w があるかを返す。
func hasWord(class, w string) bool {
	for _, c := range strings.Fields(class) {
		if c == w {
			return true
		}
	}
	return false
}

// testLinesKeepTree は testdata/showcase.md を鍵ありと鍵なしで変換し、両方から目印と器を取り除くと
// 同じ HTML になることを検証する（UT-230 のケース 19。根拠: FR-028 / IMP-129, IMP-111。4.118.0。Claude の案）。
//
// **目印を付けても構文木の形が変わらない**（Alerts・タスクリスト・脚注を含む）。実現性検討の試作では、
// 目印のノードを差し込むと Alert 5 つがすべて普通の引用になり、脚注の一覧で goldmark が落ちた。
// 比べる相手は鍵なしの変換である（行の目印だけを外す手段は無い）。
func testLinesKeepTree(t *testing.T) {
	source := readShowcase(t)

	keyed, err := New().Render(source, Options{BaseDir: goldenBaseDir, RefKey: testRefKey})
	if err != nil {
		t.Fatalf("Render（鍵あり）がエラーを返した: %v", err)
	}
	plain, err := New().Render(source, Options{BaseDir: goldenBaseDir})
	if err != nil {
		t.Fatalf("Render（鍵なし）がエラーを返した: %v", err)
	}

	// showcase.md の Alert になる引用の数（入れ子の例は普通の引用になる）。人が書いたリテラル（UT-031）。
	// 4.303.0 で、リストの項目の中の表のセルの 1 つが Alert になり、20 から増えた（BUG-224）。
	if n := len(withClass(byTag(scanElements(t, keyed.HTML), "div"), "markdown-alert")); n != 21 {
		t.Errorf("鍵ありの出力の div.markdown-alert が %d 個, want 21", n)
	}

	got, want := stripMarkers(t, keyed.HTML), stripMarkers(t, plain.HTML)
	if got != want {
		t.Errorf("目印と器を除いた HTML が鍵なしと違う（目印を付けると構文木の形が変わった）\n%s",
			firstDiff([]byte(want), []byte(got)))
	}
}
