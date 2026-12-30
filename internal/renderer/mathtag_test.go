package renderer

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestRender_MathWithTags は、$$…$$ の段落に、文字の無いタグが一緒にあるとき、GitHub view でも独立した行に描く印（block）を付けることを
// 検証する（UT-205 ケース 95〜97・110・111。根拠: MD-060, MD-003 / IMP-113, IMP-146。4.243.0・4.244.0・4.262.0。BUG-172・BUG-173・BUG-190）。
//
// 既定の表示は、block と default のどちらも独立した行に描く（変わらない）。「未確認」と書いたほかは、公開ファイルで見た形である。
func TestRender_MathWithTags(t *testing.T) {
	const (
		own  = "default" // 既定の表示でだけ、独立した行に描く
		both = "block"   // GitHub も独立した行に描く
	)
	tests := []struct {
		name string
		in   string
		want []drawnMath
	}{
		// ケース 95: 独立した行
		{"許していない要素", "$$\nx\n$$\n<Eq num=\"1\" id=\"rate\"/>", []drawnMath{{"x", both, ""}}},
		{"開いて閉じる、許していない要素", "$$x$$\n<Eq num=\"1\"></Eq>", []drawnMath{{"x", both, ""}}}, // 未確認
		{"br", "$$\nx\n$$\n<br>", []drawnMath{{"x", both, ""}}},
		{"br 2 つ", "$$x$$\n<br><br>", []drawnMath{{"x", both, ""}}},
		{"大文字と /", "$$x$$\n<BR/>", []drawnMath{{"x", both, ""}}}, // 未確認
		{"空の span", "$$\nx\n$$\n<span id=\"eq\" title=\"t\"></span>", []drawnMath{{"x", both, ""}}},
		{"開いていない span の閉じ", "$$x$$\n</span>", []drawnMath{{"x", both, ""}}},
		{"画像", "$$\nx\n$$\n<img src=\"a.png\" alt=\"b\">", []drawnMath{{"x", both, ""}}},
		{"続く行に注釈もある", "$$x$$\n<br> <!-- c -->", []drawnMath{{"x", both, ""}}},                // 未確認
		{"タグをはさんで 2 つ", "$$x$$\n<br>\n$$y$$", []drawnMath{{"x", both, ""}, {"y", both, ""}}}, // 未確認
		{"引用の中", "> $$x$$\n> <br>", []drawnMath{{"x", both, ""}}},                            // 未確認
		{"後ろに段落が続く", "$$x$$\n<br>\n\n文", []drawnMath{{"x", both, ""}}},

		// ケース 110: Markdown の画像も、<img> と同じ（4.261.0 までは own だった。BUG-190）
		{"Markdown の画像", "$$x$$\n![](a.png)", []drawnMath{{"x", both, ""}}},
		{"Markdown の画像が前。3 行。br もある", "![図](a.png#c)     \n$$\nx\n$$\n<br>", []drawnMath{{"x", both, ""}}},
		{"Markdown の画像と注釈", "$$x$$\n![](a.png) <!-- c -->", []drawnMath{{"x", both, ""}}},
		{"Markdown の画像。3 行", "$$\nx\n$$\n![a *b*](a.png \"t\")", []drawnMath{{"x", both, ""}}},               // 未確認
		{"Markdown の画像の参照の形", "$$x$$\n![a][i]\n\n[i]: a.png", []drawnMath{{"x", both, ""}}},                  // 未確認
		{"Markdown の画像をはさんで 2 つ", "$$x$$\n![](a.png)\n$$y$$", []drawnMath{{"x", both, ""}, {"y", both, ""}}}, // 未確認
		{"引用の中の Markdown の画像", "> $$x$$\n> ![](a.png)", []drawnMath{{"x", both, ""}}},                        // 未確認

		// ケース 96: 今までどおり（GitHub は文の中に描くか、文字のまま出す）
		{"前に a の目印", "<a id=\"eq\"></a>\n$$x$$", []drawnMath{{"x", own, ""}}},
		{"前に a の目印。3 行", "<a id=\"eq\"></a>\n$$\nx\n$$", []drawnMath{{"x", own, "$$ x $$"}}},
		{"後ろに a の目印", "$$x$$\n<a name=\"eq\"></a>", []drawnMath{{"x", own, ""}}},
		{"後ろに a の目印。3 行", "$$\nx\n$$\n<a id=\"eq\"></a>", []drawnMath{{"x", own, "$$ x $$"}}},
		{"b と br", "$$x$$\n<b></b><br>", []drawnMath{{"x", own, ""}}}, // 未確認
		{"code", "$$x$$\n<code></code>", []drawnMath{{"x", own, ""}}}, // 未確認
		{"文字で出す script", "$$x$$\n<br><script></script>", []drawnMath{{"x", own, ""}}},
		{"span に文字", "$$x$$\n<span>文</span>", []drawnMath{{"x", own, ""}}},
		{"許していない要素に文字", "$$x$$\n<Eq>文</Eq>", []drawnMath{{"x", own, ""}}}, // 未確認
		{"後ろに文字", "$$x$$\n<br>\n文", []drawnMath{{"x", own, ""}}},
		{"前に文字", "文\n$$x$$\n<br>", []drawnMath{{"x", own, ""}}},
		{"$…$ もある", "$$x$$\n<br> $y$", []drawnMath{{"x", own, ""}, {"y", "", ""}}},
		// ケース 111: 画像があっても、今までどおり
		{"リンクの中の画像", "$$x$$\n[![](a.png)](b.md)", []drawnMath{{"x", own, ""}}}, // 未確認
		{"画像と文字", "$$x$$\n![](a.png) 文", []drawnMath{{"x", own, ""}}},
		{"画像にならない書き方", "$$x$$\n![[a.png]]", []drawnMath{{"x", own, ""}}},
		{"リストの中の画像", "- $$x$$\n  ![](a.png)", []drawnMath{{"x", own, ""}}},
		{"折りたたみの中の画像", "<details>\n\n$$x$$\n![](a.png)\n\n</details>", []drawnMath{{"x", own, ""}}},
		{"1 行に並べた式と画像", "$$x$$ $$y$$\n![](a.png)", []drawnMath{{"x", "", ""}, {"y", "", ""}}}, // 未確認（既定の表示も変わるので、当てない）
		{"開きの後ろが強制改行と a", "$$x$$  \n<a id=\"eq\"></a>", []drawnMath{{"x", own, ""}}},          // 未確認
		{"リストの中", "- $$x$$\n  <br>", []drawnMath{{"x", own, ""}}},
		{"折りたたみの中", "<details>\n\n$$x$$\n<br>\n\n</details>", []drawnMath{{"x", own, ""}}},

		// ケース 97: 閉じの $$ と同じ行にあっても、同じ（4.243.0 までは、文の中か文字のままだった。BUG-173）
		{"同じ行の br", "$$x$$<br>", []drawnMath{{"x", both, ""}}},
		{"同じ行の br 2 つ。3 行", "$$\nx\n$$ <br><br>", []drawnMath{{"x", both, ""}}},
		{"同じ行の注釈", "$$x$$ <!-- c -->", []drawnMath{{"x", both, ""}}},
		{"同じ行の注釈。内側に空白", "$$ x $$   <!-- .element: class=\"a\" -->", []drawnMath{{"x", both, ""}}},
		{"同じ行の注釈。3 行", "$$\nx\n$$ <!-- c -->", []drawnMath{{"x", both, ""}}},
		{"同じ行の許していない要素", "$$x$$ <Eq/>", []drawnMath{{"x", both, ""}}},                         // 未確認
		{"同じ行の span の閉じ", "$$\nx\n$$</span>", []drawnMath{{"x", both, ""}}},                   // 未確認
		{"行をまたぐ注釈", "$$\nx\n$$ <!-- c\nd -->", []drawnMath{{"x", both, ""}}},                  // 未確認
		{"行をまたぐタグ", "$$\nx\n$$ <Eq\nnum=\"1\"/>", []drawnMath{{"x", both, ""}}},               // 未確認
		{"引用の中の同じ行", "> $$\n> x\n> $$ <br>", []drawnMath{{"x", both, ""}}},                    // 未確認
		{"1 つは同じ行", "$$x$$ <br>\n$$y$$\n<br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}}, // 未確認
		{"どれも同じ行", "$$x$$ <br>\n$$\ny\n$$<br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if out, got := drawnMaths(t, tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %+v\nwant  %+v\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_MathWithTagsTeX は、文字の無いタグと一緒の $$…$$ にも、GitHub の TeX の目印を、独立した行の決まりで付けることを検証する
// （UT-205 ケース 98。根拠: MD-003 / IMP-146。4.243.0。BUG-172）。
func TestRender_MathWithTagsTeX(t *testing.T) {
	for in, want := range map[string]string{
		"$$\\{x\\}$$\n<br>":        `<span class="math-inline" data-display="block" data-tex-github="` + mathKey + `:{x}">\{x\}</span>`,
		"$$\na \\\\\nb\n$$\n<Eq/>": `<span class="math-inline" data-display="block">a \\` + "\nb</span>", // 行の終わりの \\ は元に戻る
	} {
		res, err := New().Render([]byte(in), Options{RefKey: mathKey})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		if !strings.Contains(res.HTML, want) {
			t.Errorf("%q の出力に %q が無い\n出力: %s", in, want, res.HTML)
		}
	}
}

// TestRender_MathWithTagsLong は、タグをはさんで $$…$$ の並んだ長い段落でも、時間が長さの 2 乗に伸びないことを検証する（UT-205
// ケース 99。根拠: IMP-113, IMP-146, NFR-010。4.243.0。BUG-172）。
func TestRender_MathWithTagsLong(t *testing.T) {
	n := longCount(40_000)
	for unit, want := range map[string]int{
		"$$a$$\n<br>\n":             n,
		"$$a$$\n<Eq/>\n":            n,
		"$$a$$\n![](b)\n":           n, // BUG-190
		"$$a$$\n<a id=\"x\"></a>\n": 0,
	} {
		t.Run(fmt.Sprintf("%q", unit), func(t *testing.T) {
			res, err := New().Render([]byte(strings.Repeat(unit, n)), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := strings.Count(res.HTML, `data-display="block"`); got != want {
				t.Errorf("block の数 = %d, want %d", got, want)
			}
		})
	}
}

// TestRender_MathTagOnSameLine は、閉じの $$ と同じ行にタグか注釈だけが続くものを、何も続かないものと同じに読むことを検証する（UT-205
// ケース 100〜102・112。根拠: MD-060, MD-003 / IMP-113, IMP-146。4.244.0・4.263.0。BUG-173・BUG-191）。
//
// 4.243.0 までは、`$$` だけの行で囲んだもの・内側に空白のあるものが、既定の表示でも `$$ x $$ ` という文字のまま出ていた。「未確認」と
// 書いたほかは、GitHub の出し方を公開ファイルで見た形である。
func TestRender_MathTagOnSameLine(t *testing.T) {
	const (
		own  = "default" // 既定の表示でだけ、独立した行に描く
		both = "block"   // GitHub も独立した行に描く
	)
	tests := []struct {
		name string
		in   string
		want []drawnMath // 無ければ、すべて文字のまま
	}{
		// ケース 100: 既定の表示では独立した行、GitHub は文の中か文字
		{"br の後ろの行に文", "$$x$$<br>\n文", []drawnMath{{"x", own, ""}}},
		{"br の後ろの行に文。3 行", "$$\nx\n$$<br>\n文", []drawnMath{{"x", own, "$$ x $$"}}},
		{"前の行に文", "文\n$$x$$ <!-- c -->", []drawnMath{{"x", own, ""}}},
		{"前の行に文。3 行", "文\n$$\nx\n$$ <!-- c -->", []drawnMath{{"x", own, "$$ x $$"}}}, // 未確認
		{"リストの中", "- $$x$$ <br>", []drawnMath{{"x", own, ""}}},
		{"リストの中。3 行", "- $$\n  x\n  $$ <!-- c -->", []drawnMath{{"x", own, "$$ x $$"}}},
		{"HTML の項目の閉じ", "<ul><li>\n\n文\n$$\nx\n$$</li></ul>", []drawnMath{{"x", own, "$$ x $$"}}},
		{"a の目印", "$$x$$ <a id=\"eq\"></a>", []drawnMath{{"x", own, ""}}},                // 未確認
		{"a の目印。3 行", "$$\nx\n$$ <a id=\"eq\"></a>", []drawnMath{{"x", own, "$$ x $$"}}}, // 未確認
		{"b", "$$x$$ <b></b>", []drawnMath{{"x", own, ""}}},                              // 未確認

		// ケース 101: 変わらないもの（自分の行だけではない）
		{"後ろに文字", "$$x$$ <br> 文", []drawnMath{{"x", "", ""}}},
		{"タグの前に文字", "$$x$$ 文 <br>", []drawnMath{{"x", "", ""}}},
		{"タグの前に文字。3 行", "$$\nx\n$$ 文 <br>", nil},
		{"閉じない <? の次の行の注釈", "$$x$$ <?a\n$$y$$ <!-- c -->\n文", []drawnMath{{"x", "", ""}, {"y", own, ""}}},
		{"タグの中に文字", "$$x$$ <span>文</span>", []drawnMath{{"x", "", ""}}},
		{"後ろに文字。3 行", "$$\nx\n$$ <br> 文", nil},
		{"文字で出すタグ", "$$x$$ <script></script>", []drawnMath{{"x", "", ""}}},
		{"文字で出すタグ。3 行", "$$\nx\n$$ <script></script>", nil},
		{"閉じていない注釈。間に空白が無い", "$$x$$<!-- c", []drawnMath{{"x", "", ""}}},
		{"閉じていない注釈の次の段落", "$$x$$ <!-- c\n\n文\n$$y$$ <!-- d\n文 -->", []drawnMath{{"x", "", ""}, {"y", own, ""}}},
		{"閉じていない注釈", "$$x$$ <!-- c", []drawnMath{{"x", "", ""}}},
		{"タグでない <", "$$x$$ < y", []drawnMath{{"x", "", ""}}},
		{"文の途中", "値は $$x$$ <br>", []drawnMath{{"x", "", ""}}},
		{"文の途中。内側に空白", "値は $$ x $$ <br>", nil},
		{"開きの前にタグ", "<span></span>$$x$$ <br>", []drawnMath{{"x", "", ""}}}, // 未確認
		{"見出し", "# $$x$$ <!-- c -->", []drawnMath{{"x", "", ""}}},
		{"表のセル", "| A |\n|---|\n| $$x$$ <br> |", []drawnMath{{"x", "", ""}}},

		// ケース 102: $$ で始まり $$ で終わる段落の途中か終わりに、文字の無いタグがある
		{"途中に br と文", "$$x$$<br>\n文 $$y$$", []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"次の行の br と文", "$$x$$\n<br/>\n文 <br/> $$y$$", []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"終わりの $$ が組にならない", "$$x$$\n$y$$", []drawnMath{{"x", both, ""}, {"y", "", ""}}},        // GitHub で見たのは x だけ
		{"終わりの $$ が組にならない。br", "$$x$$\n$y$$<br>", []drawnMath{{"x", both, ""}, {"y", "", ""}}}, // 未確認
		{"終わりに br", "$$x$$ 文 $$y$$<br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"終わりに br。2 行", "$$x$$ 文\n$$y$$ 文 $$z$$<br>", []drawnMath{{"x", both, ""}, {"y", both, ""}, {"z", both, ""}}},
		{"終わりに br 2 つ", "$$x$$ 文 $$y$$<br> <br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}}, // 未確認
		{"終わりの次の行に br", "$$x$$ 文 $$y$$\n<br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"引用の終わりに br", "> $$x$$ 文 $$y$$<br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"終わりに注釈", "$$x$$ 文 $$y$$ <!-- c -->", []drawnMath{{"x", both, ""}, {"y", both, ""}}},         // 未確認
		{"同じ行に 2 つ。それぞれに br", "$$x$$ <br> $$y$$ <br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}}, // 未確認
		{"同じ行に 2 つ。終わりに br", "$$x$$ $$y$$ <br>", []drawnMath{{"x", both, ""}, {"y", both, ""}}},       // 未確認
		{"終わりに br と文字", "$$x$$ 文 $$y$$<br>。", []drawnMath{{"x", "", ""}, {"y", "", ""}}},
		{"終わりに a の目印", "$$x$$ 文 $$y$$ <a id=\"eq\"></a>", []drawnMath{{"x", "", ""}, {"y", "", ""}}}, // 未確認
		{"始まりが文字", "文 $$x$$ 文 $$y$$<br>", []drawnMath{{"x", "", ""}, {"y", "", ""}}},
		{"途中に a の目印", "$$x$$ <a id=\"eq\"></a>\n文 $$y$$", []drawnMath{{"x", own, ""}, {"y", "", ""}}}, // 未確認

		// ケース 112: 注釈などの始まりに似た文字の、次の行の注釈（4.262.0 までは、y が文の中だった。BUG-191）
		{"<!- の次の行の注釈", "文\n$$x$$ <!-a\n$$y$$ <!-- c -->", []drawnMath{{"x", "", ""}, {"y", own, ""}}},
		{"<!- の次の行の注釈。3 行", "文\n$$x$$ <!-a\n$$\ny\n$$ <!-- c -->", []drawnMath{{"x", "", ""}, {"y", own, "$$ y $$"}}},
		{"<![ の次の行の CDATA", "文\n$$x$$ <![a\n$$y$$ <![CDATA[c]]>", []drawnMath{{"x", "", ""}, {"y", own, ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if out, got := drawnMaths(t, tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("数式 = %+v\nwant  %+v\n出力: %s", got, tt.want, out)
			}
		})
	}
}

// TestRender_MathTagAfterPunctuation は、閉じの $$ の後ろに句読点とタグだけがあるものを、句読点だけのものと同じに読むことを検証する
// （UT-205 ケース 103。根拠: MD-060 / IMP-113。4.244.0。BUG-173。GitHub の出し方は未確認）。
func TestRender_MathTagAfterPunctuation(t *testing.T) {
	for _, in := range []string{"$$x$$.", "$$\nx\n$$,", "文\n$$\nx\n$$。"} {
		_, want := drawnMaths(t, in)
		if len(want) != 1 || want[0].tex != "x" || want[0].display != "" {
			t.Fatalf("%q の数式 = %+v, want 文の中の x が 1 つ", in, want)
		}
		for _, tag := range []string{" <!-- c -->", "<br>", " <a id=\"eq\"></a>"} {
			if out, got := drawnMaths(t, in+tag); !slices.Equal(got, want) {
				t.Errorf("%q の数式 = %+v\nwant  %+v\n出力: %s", in+tag, got, want, out)
			}
		}
	}
}

// TestRender_MathTagOnSameLineLong は、同じ行のタグを読んでも、長い段落で時間が長さの 2 乗に伸びないことを検証する（UT-205 ケース
// 104。根拠: IMP-113, NFR-010。4.244.0。BUG-173）。
func TestRender_MathTagOnSameLineLong(t *testing.T) {
	for _, tt := range []struct {
		name, head, unit string
		n, block         int
	}{
		{"タグの付いた行", "", "$$a$$ <br>\n", longCount(40_000), longCount(40_000)},
		{"1 行にタグが並ぶ", "", "$$a$$ <br> ", longCount(40_000), longCount(40_000)},
		{"数式 1 つとタグの列", "$$a$$ ", "<br> ", longCount(40_000), 1},
		{"行をまたぐ注釈", "", "$$a$$ <!-- c\n-->\n", longCount(20_000), longCount(20_000)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.head+strings.Repeat(tt.unit, tt.n)), Options{RefKey: mathKey})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if got := strings.Count(res.HTML, `data-display="block"`); got != tt.block {
				t.Errorf("block の数 = %d, want %d", got, tt.block)
			}
		})
	}
}
