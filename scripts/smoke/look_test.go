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

	return b
}

// edged は、線のラベルの箱の枠の色を足す。
func edged(b diagramBlock, strokes ...string) diagramBlock {
	b.EdgeBoxes = strokes

	return b
}

// lookOK は既定の表示で描けたときの結果を作る（13.0.0 の実測）。ノードの色を見るのはフローチャートだけ。
func lookOK() []diagramBlock {
	return []diagramBlock{
		edged(lookBlock("flowchart TD", defaultShade, defaultNode), "rgb(31, 34, 64)"),
		lookBlock("sequenceDiagram", defaultShade),
		lookBlock("classDiagram", defaultShade),
		lookBlock("gantt", ""),
		lookBlock("pie title Sources", ""),
		lookBlock("graph LR", defaultShade, defaultNode),
	}
}

// githubLookOK は GitHub view で描けたときの結果を作る。**影の付く図と付かない図が混ざる。**
func githubLookOK() []diagramBlock {
	return []diagramBlock{
		edged(lookBlock("flowchart TD", githubShade, githubNode), "none"),
		lookBlock("sequenceDiagram", ""),
		lookBlock("classDiagram", githubShade),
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

// TestCheckMermaidLook は既定の表示の見た目の判定を検証する（UT-816 のケース 1〜9・19）。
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
				return []diagramBlock{edged(lookBlock("flowchart TD", "", githubNode), "rgb(51, 51, 51)"), lookBlock("gantt", "")}
			},
			want: []string{"flowchart TD: ノードの色が rgb(236, 236, 255) rgb(147, 112, 219)", "影（filter）の付いた要素が 1 つも無い"},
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
			want: []string{"classDiagram: 影の色が rgb(185, 185, 185)"},
		},
		{
			name: "6 影がどの図にも無ければ落ちる（Mermaid の既定のテーマが変わった。BUG-021 と同じ形）",
			mutate: func(b []diagramBlock) []diagramBlock {
				for i := range b {
					b[i].Shadows, b[i].Filtered = nil, 0
				}
				return b
			},
			want: []string{"影（filter）の付いた要素が 1 つも無い"},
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
	}, lookOK, defaultLook)
}

// TestCheckMermaidLook_GitHubView は GitHub view の見た目の判定を検証する（UT-816 のケース 10〜14・18。FR-072,
// DSP-024）。**2 つの表示を別々に見る**——片方だけなら、片方の設定がもう片方に漏れる実装が通る。
func TestCheckMermaidLook_GitHubView(t *testing.T) {
	runLook(t, []lookCase{
		{name: "10・18 ノードと影の色がどれも GitHub に合わせたもので、線のラベルの箱に枠が無ければ合格する"},
		{
			name:   "11 既定の表示のままなら落ちる（設定を切り替えても見た目が変わっていない。BUG-047）",
			mutate: func([]diagramBlock) []diagramBlock { return lookOK()[:1] },
			want: []string{
				"flowchart TD: ノードの色が rgb(240, 241, 254) rgb(106, 111, 220)",
				"flowchart TD: 影の色が rgba(0, 0, 0, 0.06)",
				"flowchart TD: 線のラベルの箱の枠が rgb(31, 34, 64)",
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
				b[0].Nodes = nil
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
