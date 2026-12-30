package renderer

import (
	"slices"
	"strings"
	"testing"
)

// TestRender_MathInAlert は、Alert の種別の行の後ろが $$…$$ だけのとき、段落の全体が $$…$$ のものと同じに描くことを検証する
// （UT-205 ケース 105〜108。根拠: MD-060, MD-003, MD-040 / IMP-112, IMP-113, IMP-146。4.260.0。BUG-188）。
//
// 「公開」と書いたものは、公開ファイルで見た形である。ほかは、GitHub での出し方を確かめていない。
func TestRender_MathInAlert(t *testing.T) {
	const (
		own  = "default" // 既定の表示でだけ、独立した行に描く
		both = "block"   // GitHub も独立した行に描く
	)
	block := []drawnBlock{{tex: "x"}}
	cell := func(s string) string { return "<table>\n<tr>\n<td>\n\n" + s + "\n\n</td>\n</tr>\n</table>" }
	tests := []struct {
		name   string
		in     string
		blocks []drawnBlock // div.math-block
		maths  []drawnMath  // span.math-inline
	}{
		// ケース 105: 段落の全体が 1 組の $$…$$（両方の表示で独立した行）
		{"105 次の行（公開）", "> [!NOTE]\n> $$x$$", block, nil},
		{"105 次の行。内側に空白（公開）", "> [!NOTE]\n> $$ x $$", block, nil},
		{"105 $$ だけの行で囲む（公開）", "> [!NOTE]\n> $$\n> x\n> $$", block, nil},
		{"105 <br> の後ろ（公開）", "> [!NOTE]<br>$$x$$", block, nil},
		{"105 <br> の後ろ。内側に空白", "> [!NOTE]<br>$$ x $$", block, nil},
		{"105 <br> の後ろ。3 行", "> [!NOTE]<br>$$\n> x\n> $$", block, nil},
		{"105 <br> と空白の後ろ", "> [!NOTE]<br> $$x$$", block, nil},
		{"105 <br> の次の行", "> [!NOTE]<br>\n> $$x$$", block, nil},
		{"105 \\ の次の行", "> [!NOTE]\\\n> $$x$$", block, nil},
		{"105 注釈の次の行", "> [!NOTE]<!-- c -->\n> $$x$$", block, nil},
		{"105 後ろに段落が続く", "> [!NOTE]\n> $$x$$\n>\n> 文", block, nil},
		{"105 GitHub が渡す TeX の違い", "> [!NOTE]\n> $$\\{x\\}$$", []drawnBlock{{tex: `\{x\}`, other: "{x}"}}, nil},

		// ケース 106: $$ で始まり $$ で終わる段落と、文字の無いタグだけの段落（両方の表示で独立した行）
		{"106 並べたもの", "> [!NOTE]\n> $$x$$\n> $$y$$", nil, []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"106 <br> の後ろに並べたもの", "> [!NOTE]<br>$$x$$<br>$$y$$", nil, []drawnMath{{"x", both, ""}, {"y", both, ""}}},
		{"106 後ろの <br>", "> [!NOTE]\n> $$x$$\n> <br>", nil, []drawnMath{{"x", both, ""}}},
		{"106 前の <br>", "> [!NOTE]\n> <br>\n> $$x$$", nil, []drawnMath{{"x", both, ""}}},

		// ケース 107: 変えないもの
		{"107 前の行に文（公開）", "> [!NOTE]\n> 文\n> $$x$$", nil, []drawnMath{{"x", own, ""}}},
		{"107 前の行に文と \\（公開）", "> [!NOTE]\n> 文\\\n> $$x$$", nil, []drawnMath{{"x", own, ""}}},
		{"107 前の行に文。3 行（公開）", "> [!NOTE]\n> 文\n> $$\n> x\n> $$", nil, []drawnMath{{"x", own, "$$ x $$"}}},
		{"107 <br> の後ろに文（公開）", "> [!NOTE]<br>文<br>$$x$$", nil, []drawnMath{{"x", "", ""}}},
		{"107 文の途中（公開）", "> [!NOTE]\n> Here is $$x$$.", nil, []drawnMath{{"x", "", ""}}},
		{"107 <br> の後ろの、文の途中（公開）", "> [!NOTE]<br>Here is $$x$$.", nil, []drawnMath{{"x", "", ""}}},
		{"107 次の行に文", "> [!NOTE]\n> $$x$$\n> 文", nil, []drawnMath{{"x", own, ""}}},
		{"107 後ろに句読点", "> [!NOTE]\n> $$x$$.", nil, []drawnMath{{"x", "", ""}}},
		{"107 中に code", "> [!NOTE]\n> $$<code>x</code>$$", nil, nil},
		{"107 種別ではない引用（公開）", "> $$x$$", block, nil},
		{"107 知らない種別", "> [!NOTES]\n> $$x$$", nil, []drawnMath{{"x", own, ""}}},
		{"107 Alert にならない場所", "<details>\n\n> [!NOTE]\n> $$x$$\n\n</details>", nil, []drawnMath{{"x", own, ""}}},

		// ケース 108: 表のセルの中の Alert（GitHub は独立した行に描かない。4.220.0 の決まり）
		{"108 次の行（公開）", cell("> [!NOTE]\n> $$x$$"), []drawnBlock{{tex: "x", display: own}}, nil},
		{"108 <br> の後ろ（公開）", cell("> [!NOTE]<br>$$x$$"), []drawnBlock{{tex: "x", display: own}}, nil},
		{"108 3 行（公開）", cell("> [!NOTE]\n> $$\n> x\n> $$"), []drawnBlock{{tex: "x", display: own, github: "$$ x $$"}}, nil},
		{"108 並べたもの", cell("> [!NOTE]\n> $$x$$\n> $$y$$"), nil, []drawnMath{{"x", own, ""}, {"y", own, ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if out, got := drawnBlocks(t, tt.in); !slices.Equal(got, tt.blocks) {
				t.Errorf("ブロックの数式 = %+v\nwant          %+v\n出力: %s", got, tt.blocks, out)
			}
			if out, got := drawnMaths(t, tt.in); !slices.Equal(got, tt.maths) {
				t.Errorf("インラインの数式 = %+v\nwant            %+v\n出力: %s", got, tt.maths, out)
			}
		})
	}
}

// TestRender_MathInAlertLine は、Alert の始まりの数式の行番号が、種別の行と重ならないことを検証する（UT-205 ケース 109。
// 根拠: FR-028 / IMP-129。4.260.0。BUG-188）。
func TestRender_MathInAlertLine(t *testing.T) {
	for in, want := range map[string]string{
		"> [!NOTE]\n> $$x$$":         `<div class="math-block" data-line="` + mathKey + `:2">x</div>`,
		"> [!NOTE]<br>$$x$$":         `<div class="math-block">x</div>`, // 種別の行に、もう番号がある
		"> [!NOTE]<br>$$\n> x\n> $$": `<div class="math-block" data-line="` + mathKey + `:2">x</div>`,
		"> [!NOTE]<br>\n> $$x$$":     `<div class="math-block" data-line="` + mathKey + `:2">x</div>`,
		"> [!NOTE]<br>文\n>\n> $$x$$": `<div class="math-block" data-line="` + mathKey + `:3">x</div>`,
	} {
		out, _ := drawnBlocks(t, in)
		if !strings.Contains(out, want) {
			t.Errorf("%q の出力に %q が無い\n出力: %s", in, want, out)
		}
		if n := strings.Count(out, mathKey+`:1"`); n != 1 {
			t.Errorf("%q の 1 行目の目印が %d 個, want 1\n出力: %s", in, n, out)
		}
	}
}
