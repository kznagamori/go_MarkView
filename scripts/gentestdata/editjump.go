package main

// editjump.go — generated/edit/ に置く、図の多い文書と、そこへのリンクを持つ文書（E2E-226, E2E-262, E2E-264。
// BUG-124。FR-014, FR-050, FR-051。E2E-012。4.187.0）。
//
//   - jump.md: 目標の見出しより上に、描くと原文と高さが大きく変わる図と数式がある
//   - jump-from.md: jump.md とその見出しへのリンク
//
// **図の高さは、原文の高さと大きく違うものにする。** 図を描き終えるまでの間に位置を決めたままにすると、見出しが
// 数百 px ずれる（BUG-124。直す前のずれを測った文書は testdata/showcase.md の写しだった）。

import (
	"fmt"
	"strings"
)

// jumpTallFlow は、縦に n 個のノードが並ぶ Mermaid の図。原文は 1 行ごとに 1 ノードで、図のほうがずっと高い。
func jumpTallFlow(n int) string {
	var b strings.Builder
	b.WriteString("```mermaid\nflowchart TD\n")
	for i := 1; i < n; i++ {
		fmt.Fprintf(&b, "  S%d[step %d] --> S%d[step %d]\n", i, i, i+1, i+1)
	}
	b.WriteString("```\n")

	return b.String()
}

// jumpShortFlow は、横に 2 つのノードが並ぶ Mermaid の図。注釈の行が多く、原文のほうがずっと高い。
func jumpShortFlow(comments int) string {
	var b strings.Builder
	b.WriteString("```mermaid\nflowchart LR\n")
	for i := 1; i <= comments; i++ {
		fmt.Fprintf(&b, "  %%%% comment line %d\n", i)
	}
	b.WriteString("  A[left] --> B[right]\n```\n")

	return b.String()
}

func jumpMD() string {
	return `# 図の多い文書

このファイルは scripts/gentestdata が生成したものです（E2E-226, E2E-262, E2E-264。BUG-124）。節の番号と順番を変えないでください。

[このファイルの目標の見出しへ](#4-目標の見出し)

## 1. 縦に長い図

` + jumpTallFlow(14) + `
## 2. 原文のほうが長い図

` + jumpShortFlow(40) + `
## 3. PlantUML の図と数式

` + "```plantuml\n@startuml\nAlice -> Bob: one\nBob -> Carol: two\nCarol --> Alice: three\n@enduml\n```" + `

$$
\int_0^1 x^2 \, dx = \frac{1}{3}
$$

` + jumpTallFlow(8) + `
## 4. 目標の見出し

この見出しが、本文ペインの上端に来ます。

` + filler("jump", 14) + `## 5. 末尾の節

ここが文書の末尾です。
`
}

const jumpFromMD = `# 図の多い文書へのリンク

このファイルは scripts/gentestdata が生成したものです（E2E-262, E2E-264。BUG-124）。

- [図の多い文書の、目標の見出しへ](./jump.md#4-目標の見出し)
- [図の多い文書へ](./jump.md)
`

// jumpFiles は図の多い文書と、そこへのリンク（E2E-012 の表の順）。
func jumpFiles() []editFile {
	return []editFile{
		{path: "jump.md", content: jumpMD()},
		{path: "jump-from.md", content: jumpFromMD},
	}
}
