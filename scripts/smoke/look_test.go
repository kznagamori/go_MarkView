// Mermaid の図の見た目（ノードと影の色）の判定に対するテスト（UT-816。BUG-021・BUG-047。4.168.0 で Mermaid 13 に
// 合わせて書き直した）。
//
// **期待値は人が書いたリテラルにする**（UT-031）。色は defaultLook / githubLook の中身を使わずに書く——書き換えた
// ときに、このテストも一緒に通ってしまわないようにする。
package main

import (
	"strings"
	"testing"
)

// 2 つの表示の色（Light）。前が既定の表示（Mermaid 13 の default）、後ろが GitHub view（12 の neo に寄せたもの）。
const (
	defaultNode  = "rgb(240, 241, 254) rgb(106, 111, 220)"
	defaultShade = "rgba(0, 0, 0, 0.06)"
	githubNode   = "rgb(236, 236, 255) rgb(147, 112, 219)"
	githubShade  = "rgb(185, 185, 185)"
)

// lookBlock は描けた Mermaid のブロック 1 件ぶんを作る。node はノードの地と枠の色、shade は影の色（無ければ空）。
func lookBlock(head, shade string, nodes ...string) diagramBlock {
	b := diagramBlock{Head: head, SVG: 1, Width: 400, Height: 300, Nodes: nodes}
	if shade != "" {
		b.Shadows, b.Filtered = []string{shade}, 4
	}
	switch shade {
	case defaultShade:
		b.Copies, b.Drops = 4, []string{"4 4 0"} // ぼかしの無い影は、図形の写しで描く（UT-816 のケース 27・31。4.314.0）
	case githubShade:
		b.Drops = []string{"1 2 2"}
	}

	return b
}

// actors は、シーケンス図の登場人物の箱の数と、そのうち影の付いた数を足す（4.187.0。BUG-117）。
func actors(b diagramBlock, shadowed int) diagramBlock {
	b.Actors, b.ActorShadows = 4, shadowed

	return b
}

// linkedTo は、URL を付けたノードを 1 つと、書き手が文字の色を決めた正しいノードを 1 つ足す（4.187.0・4.190.0。BUG-117）。
func linkedTo(b diagramBlock, node linkedNode) diagramBlock {
	b.Linked = []linkedNode{node}
	b.Tinted = []linkedNode{{Shadow: node.Shadow, Color: "rgb(185, 28, 28)", Underline: node.Underline}}
	b.SeeThrough = 1 // 同じ図に、透けた図形がある（UT-816 のケース 29・30。4.314.0）

	return b
}

// URL を付けたノードの、2 つの表示での見え方。
var (
	defaultLinked = linkedNode{Shadow: true, Color: "rgb(31, 34, 64)"}
	githubLinked  = linkedNode{Color: "rgb(9, 105, 218)", Underline: true}
	defaultTinted = linkedNode{Shadow: true, Color: "rgb(185, 28, 28)"}
	githubTinted  = linkedNode{Color: "rgb(185, 28, 28)", Underline: true}
)

// edged は、線のラベルの箱の枠の色を足す。
func edged(b diagramBlock, strokes ...string) diagramBlock {
	b.EdgeBoxes = strokes

	return b
}

// lookOK は既定の表示で描けたときの結果を作る（13.0.0 の実測）。ノードの色を見るのはフローチャートだけ。
func lookOK() []diagramBlock {
	return []diagramBlock{
		edged(lookBlock("flowchart TD", defaultShade, defaultNode), "rgb(31, 34, 64)"),
		actors(lookBlock("sequenceDiagram", defaultShade), 4),
		lookBlock("classDiagram", defaultShade),
		lookBlock("gantt", ""),
		lookBlock("pie title Sources", ""),
		linkedTo(lookBlock("graph LR", defaultShade, defaultNode), defaultLinked),
	}
}

// githubLookOK は GitHub view で描けたときの結果を作る。**影の付く図と付かない図が混ざる。**
func githubLookOK() []diagramBlock {
	return []diagramBlock{
		edged(lookBlock("flowchart TD", githubShade, githubNode), "none"),
		actors(lookBlock("sequenceDiagram", ""), 0),
		lookBlock("classDiagram", githubShade),
		linkedTo(lookBlock("graph LR", githubShade, githubNode), githubLinked),
	}
}

type lookCase struct {
	name   string
	mutate func([]diagramBlock) []diagramBlock
	want   []string // 失敗メッセージに含まれるべき断片。空なら合格を期待
}

func runLook(t *testing.T, tests []lookCase, ok func() []diagramBlock, want mermaidLook) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks := ok()
			if tt.mutate != nil {
				blocks = tt.mutate(blocks)
			}

			got := checkMermaidLook(blocks, want)
			expectExactly(t, got, tt.want)

			if len(tt.want) == 0 && len(got) != 0 {
				t.Fatalf("合格を期待したが失敗した:\n%s", strings.Join(got, "\n"))
			}
		})
	}
}

// TestCheckMermaidLook は既定の表示の見た目の判定を検証する（UT-816 のケース 1〜9・19〜21・24〜26）。
func TestCheckMermaidLook(t *testing.T) {
	runLook(t, []lookCase{
		{name: "1 ノードと影の色がどれも既定のテーマのものなら合格する"},
		{
			name:   "2 影もノードの色も持たない図が混ざっても合格する（過検出の検査）",
			mutate: func(b []diagramBlock) []diagramBlock { return append(b, lookBlock("journey", "")) },
		},
		{
			name: "3 classic の色で影が無ければ落ちる（テーマの指定が 4.167.0 までのもの）",
			mutate: func([]diagramBlock) []diagramBlock {
				return []diagramBlock{
					edged(lookBlock("flowchart TD", "", githubNode), "rgb(51, 51, 51)"),
					actors(lookBlock("sequenceDiagram", ""), 0),
					linkedTo(lookBlock("graph LR", ""), linkedNode{Color: "rgb(51, 51, 51)"}),
				}
			},
			want: []string{
				"flowchart TD: ノードの色が rgb(236, 236, 255) rgb(147, 112, 219)", "影（filter）の付いた要素が 1 つも無い",
				"sequenceDiagram: 登場人物の箱 4 個のうち 0 個にしか影がない", "graph LR: URL を付けたノードの影の有無が false",
			},
		},
		{
			name: "4 1 つの図のノードに、ほかの色が混ざれば落ちる",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0] = edged(lookBlock("flowchart TD", defaultShade, defaultNode, githubNode), "rgb(31, 34, 64)")
				return b
			},
			want: []string{"flowchart TD: ノードの色が rgb(236, 236, 255) rgb(147, 112, 219)"},
		},
		{
			name: "5 影の色が GitHub view のものなら落ちる（設定が漏れた）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[2] = lookBlock("classDiagram", githubShade)
				return b
			},
			want: []string{"classDiagram: 影の色が rgb(185, 185, 185)", "classDiagram: 影のずれとぼかしが 1 2 2"},
		},
		{
			name: "6 影がどの図にも無ければ落ちる（Mermaid の既定のテーマが変わった。BUG-021 と同じ形）",
			mutate: func(b []diagramBlock) []diagramBlock {
				for i := range b {
					b[i].Shadows, b[i].Filtered, b[i].ActorShadows = nil, 0, 0
				}
				b[5].Linked[0].Shadow = false
				return b
			},
			want: []string{
				"影（filter）の付いた要素が 1 つも無い", "sequenceDiagram: 登場人物の箱 4 個のうち 0 個にしか影がない",
				"graph LR: URL を付けたノードの影の有無が false",
			},
		},
		{
			name: "7 色を読めたノードが 1 つも無ければ落ちる（何も見ずに通らない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				for i := range b {
					b[i].Nodes = nil
				}
				return b
			},
			want: []string{"ノードの色を読めた Mermaid の図が 1 つも無い"},
		},
		{
			name: "8 描けていないブロックは数えない（checkMermaid が落とす。同じ原因を 2 度数えない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				return append(b,
					diagramBlock{Head: "flowchart LR", SVG: 0, Nodes: []string{githubNode}, Shadows: []string{githubShade}, Filtered: 3},
					diagramBlock{Head: "flowchart RL", SVG: 1, Error: "Parse error", Nodes: []string{githubNode}},
				)
			},
		},
		{
			name: "9 図が 1 つも描けていなければ、6・7 の理由では落とさない（checkMermaid が落とす）",
			mutate: func([]diagramBlock) []diagramBlock {
				return []diagramBlock{{Head: "flowchart TD", SVG: 0}}
			},
		},
		{
			name: "19 線のラベルの箱の枠が外れていれば落ちる（GitHub view の処理が漏れた）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0] = edged(b[0], "none")
				return b
			},
			want: []string{"flowchart TD: 線のラベルの箱の枠が none"},
		},
		{
			name: "20 影が drop-shadow() のまま 1 つでも残れば落ちる（L1 でだけ影が消える。BUG-118）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[2].Leftovers = 1
				return b
			},
			want: []string{"classDiagram: 影が drop-shadow() のまま 1 個残っている"},
		},
		{
			name: "21 影の <filter> が同じ図に無ければ落ちる（ほかの図のものを指している）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0].Shadows, b[0].Lost = []string{defaultShade}, []string{`url("#m9-shadow-0")`}
				return b
			},
			want: []string{`flowchart TD: 影の <filter> が同じ図の中に見つからない: [url("#m9-shadow-0")]`},
		},
		{
			name: "24 登場人物の箱の影が 1 つでも消えていれば落ちる（GitHub view の処理が漏れた）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[1].ActorShadows = 3
				return b
			},
			want: []string{"sequenceDiagram: 登場人物の箱 4 個のうち 3 個にしか影がない"},
		},
		{
			name: "24 URL を付けたノードの影が無ければ落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].Linked[0].Shadow = false
				return b
			},
			want: []string{"graph LR: URL を付けたノードの影の有無が false"},
		},
		{
			name: "24 URL を付けたノードの文字がリンクの色なら落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].Linked[0].Color = "rgb(9, 105, 218)"
				return b
			},
			want: []string{"graph LR: URL を付けたノードの文字が rgb(9, 105, 218)・下線 false"},
		},
		{
			name: "24 URL を付けたノードの文字に下線があれば落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].Linked[0].Underline = true
				return b
			},
			want: []string{"graph LR: URL を付けたノードの文字が rgb(31, 34, 64)・下線 true"},
		},
		{
			name: "25 URL を付けたノードが 1 つも無ければ落ちる（何も見ずに通らない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].Linked = nil
				return b
			},
			want: []string{"登場人物の箱が 4 個・URL を付けたノードが 0 個"},
		},
		{
			name: "26 書き手が色を決めたノードの文字に下線があれば落ちる（GitHub view の処理が漏れた）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].Tinted[0].Underline = true
				return b
			},
			want: []string{"graph LR: 書き手が色を決めたノードの文字が rgb(185, 28, 28)・下線 true"},
		},
		{
			name: "26 書き手が色を決めたノードが 1 つも無ければ落ちる（何も見ずに通らない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].Tinted = nil
				return b
			},
			want: []string{"書き手が文字の色を決めた、URL を付けたノードが 1 つも無い"},
		},
	}, lookOK, defaultLook)
}

// TestCheckMermaidLook_GitHubView は GitHub view の見た目の判定を検証する（UT-816 のケース 10〜14・18・20・22・23・25・26。FR-072,
// DSP-024）。**2 つの表示を別々に見る**——片方だけなら、片方の設定がもう片方に漏れる実装が通る。
func TestCheckMermaidLook_GitHubView(t *testing.T) {
	runLook(t, []lookCase{
		{name: "10・18 ノードと影の色がどれも GitHub に合わせたもので、線のラベルの箱に枠が無ければ合格する"},
		{
			name: "11 既定の表示のままなら落ちる（設定を切り替えても見た目が変わっていない。BUG-047）",
			mutate: func([]diagramBlock) []diagramBlock {
				b := lookOK()
				return []diagramBlock{b[0], actors(lookBlock("sequenceDiagram", ""), 0), linkedTo(lookBlock("graph RL", ""), githubLinked)}
			},
			want: []string{
				"flowchart TD: ノードの色が rgb(240, 241, 254) rgb(106, 111, 220)",
				"flowchart TD: 影の色が rgba(0, 0, 0, 0.06)",
				"flowchart TD: 線のラベルの箱の枠が rgb(31, 34, 64)",
				"flowchart TD: 影 4 個が写しになっている", "flowchart TD: 影のずれとぼかしが 4 4 0",
			},
		},
		{
			name: "12 影がどの図にも無ければ落ちる（影の設定が効いていない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				for i := range b {
					b[i].Shadows, b[i].Filtered = nil, 0
				}
				return b
			},
			want: []string{"影（filter）の付いた要素が 1 つも無い"},
		},
		{
			name: "22 登場人物の箱に 1 つでも影があれば落ちる（BUG-117）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[1].ActorShadows = 1
				return b
			},
			want: []string{"sequenceDiagram: 登場人物の箱 4 個のうち 1 個に影がある"},
		},
		{
			name: "23 URL を付けたノードに影があれば落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[3].Linked[0].Shadow = true
				return b
			},
			want: []string{"graph LR: URL を付けたノードの影の有無が true"},
		},
		{
			name: "23 URL を付けたノードの文字が、ほかのノードと同じ色なら落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[3].Linked[0].Color = "rgb(51, 51, 51)"
				return b
			},
			want: []string{"graph LR: URL を付けたノードの文字が rgb(51, 51, 51)・下線 true"},
		},
		{
			name: "23 URL を付けたノードの文字に下線が無ければ落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[3].Linked[0].Underline = false
				return b
			},
			want: []string{"graph LR: URL を付けたノードの文字が rgb(9, 105, 218)・下線 false"},
		},
		{
			name: "26 書き手が色を決めたノードの文字が、リンクの色なら落ちる（濃い地の上の白い文字が読めなくなる）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[3].Tinted[0].Color = "rgb(9, 105, 218)"
				return b
			},
			want: []string{"graph LR: 書き手が色を決めたノードの文字が rgb(9, 105, 218)・下線 true"},
		},
		{
			name: "26 書き手が色を決めたノードの文字に、下線が無ければ落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[3].Tinted[0].Underline = false
				return b
			},
			want: []string{"graph LR: 書き手が色を決めたノードの文字が rgb(185, 28, 28)・下線 false"},
		},
		{
			name: "20 影が drop-shadow() のまま残れば落ちる（既定の表示と同じ）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0].Leftovers = 4
				return b
			},
			want: []string{"flowchart TD: 影が drop-shadow() のまま 4 個残っている"},
		},
		{
			name: "25 登場人物の箱が 1 つも無ければ落ちる（何も見ずに通らない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[1].Actors = 0
				return b
			},
			want: []string{"登場人物の箱が 0 個・URL を付けたノードが 1 個"},
		},
		{
			name: "13 1 つの図に 2 つの表示の色が混ざれば落ちる",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0] = edged(lookBlock("flowchart TD", githubShade, githubNode, defaultNode), "none")
				return b
			},
			want: []string{"flowchart TD: ノードの色が rgb(240, 241, 254) rgb(106, 111, 220)"},
		},
		{
			name: "13 色を読めたノードが無ければ落ちる",
			mutate: func(b []diagramBlock) []diagramBlock {
				for i := range b {
					b[i].Nodes = nil
				}
				return b
			},
			want: []string{"ノードの色を読めた Mermaid の図が 1 つも無い"},
		},
		{
			name: "14 影もノードの色も持たない図が混ざっても合格する（過検出の検査）",
			mutate: func(b []diagramBlock) []diagramBlock {
				return append(b, lookBlock("gantt", ""), lookBlock("pie title Sources", ""))
			},
		},
		{
			name: "18 線のラベルの箱に枠が 1 つでもあれば落ちる（外す処理が働いていない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0] = edged(b[0], "none", "rgb(51, 51, 51)")
				return b
			},
			want: []string{"flowchart TD: 線のラベルの箱の枠が rgb(51, 51, 51)"},
		},
		{
			name: "18 線のラベルの箱が 1 つも無ければ落ちる（何も見ていない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0] = edged(b[0])
				return b
			},
			want: []string{"線のラベルの箱が 1 つも無い"},
		},
		{
			name: "図が 1 つも描けていなければ落とさない（checkMermaid が落とす。ケース 9 と同じ）",
			mutate: func([]diagramBlock) []diagramBlock {
				return []diagramBlock{{Head: "flowchart TD", SVG: 0}}
			},
		},
	}, githubLookOK, githubLook)
}
