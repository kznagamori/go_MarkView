// Mermaid の図の影の描き方の判定に対するテスト（UT-816 のケース 27〜31。BUG-230。4.314.0）。
package main

import "testing"

// TestCheckMermaidLook_ShadowForm は、既定の表示の影の描き方の判定を検証する。
//
// **ぼかしの無い影が <filter> のままでも、Chromium では見た目も速さも変わらない**——WebKitGTK の拡大画面のドラッグだけが
// 遅くなる（NFR-012）。描画スモークが見られるのは、この描き方だけである。
func TestCheckMermaidLook_ShadowForm(t *testing.T) {
	runLook(t, []lookCase{
		{
			name: "27 透けていない図形の、ぼかしの無い影が 1 つでも <filter> のままなら落ちる",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[2].FlatFilters = 1
				return b
			},
			want: []string{"classDiagram: ぼかしの無い影が <filter> のまま 1 個ある"},
		},
		{
			name: "28 写しが影になっていなければ落ちる（色・大きさ・押せるか・id）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0].BadCopies = []string{"rect: 塗りと線の色が違う"}
				return b
			},
			want: []string{"flowchart TD: 影の写しが正しくない: [rect: 塗りと線の色が違う]"},
		},
		{
			name: "29 透けた図形の影が写しなら落ちる（濃さが変わる）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].SeeThroughCopies = 1
				return b
			},
			want: []string{"graph LR: 透けた図形の影 1 個が写しになっている"},
		},
		{
			name: "30 写しの影が 1 つも無ければ落ちる（何も見ずに通らない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				for i := range b {
					b[i].Copies = 0
				}
				return b
			},
			want: []string{"図形の写しで描いた影が 1 つも無い"},
		},
		{
			name: "30 透けた図形の影が 1 つも無ければ落ちる（同上）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[5].SeeThrough = 0
				return b
			},
			want: []string{"透けた図形に付いた影が 1 つも無い"},
		},
		{
			name: "31 影がずれていなければ落ちる（図形の真後ろに隠れて見えない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[0].Drops = []string{"0 0 0"}
				return b
			},
			want: []string{"flowchart TD: 影のずれとぼかしが 0 0 0"},
		},
	}, lookOK, defaultLook)
}

// TestCheckMermaidLook_ShadowFormGitHubView は、GitHub view の影の描き方の判定を検証する。影にぼかしがあるので、写しでは
// 同じ見た目にならない（MD-080）。
func TestCheckMermaidLook_ShadowFormGitHubView(t *testing.T) {
	runLook(t, []lookCase{
		{
			name: "29 ぼかしのある影が 1 つでも写しなら落ちる",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[2].Copies = 1
				return b
			},
			want: []string{"classDiagram: 影 1 個が写しになっている"},
		},
		{
			name: "30 透けた図形の影が 1 つも無ければ落ちる（何も見ずに通らない）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[3].SeeThrough = 0
				return b
			},
			want: []string{"透けた図形に付いた影が 1 つも無い"},
		},
		{
			name: "31 影のぼかしが無くなっていれば落ちる（既定の表示の影が漏れた）",
			mutate: func(b []diagramBlock) []diagramBlock {
				b[2].Drops = []string{"4 4 0"}
				return b
			},
			want: []string{"classDiagram: 影のずれとぼかしが 4 4 0"},
		},
	}, githubLookOK, githubLook)
}
