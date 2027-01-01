package main

// 描画スモークテストの同梱資産の描画と JavaScript のエラーの判定に対するテスト（UT-819。4.105.0）。
//
// **BR-054 の表の最初の 3 行（Mermaid・KaTeX・PlantUML）と「共通: 描画中に JavaScript のエラーが発生しないこと」の
// 判定**である。BR-043 の自動更新の合否はこの結果で決まるが、4.104.0 までは判定に単体テストが無かった。判定が
// 甘くなっても出力は「合格」のままで、何も起きない（30 章 UT-002 の NOTE）。ページが返す結果を組み立てて、判定
// だけを呼ぶ（UT-038）。**失敗させるケースを先に書く**（UT-013）。
//
// **ケース 3・10・17 が要である。** どれも「何かは出ている」状態であり、要素の有無だけを数える判定では通って
// しまう。**ケース 4・9・13・18 は合格の側である**——失敗のケースだけなら「常に失敗」の実装が通る（UT-033）。
// **この判定もエンジン差を見ていない**（NFR-061）。

import (
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 図の種類の一覧（BR-054 の 7 種類と、ラベルに id を書いた図。PlantUML の 2 種類）。**テストの側でもリテラルで
// 持つ**（UT-819 の注記。UT-031）——scripts/smoke の一覧から 1 つを消した実装で、合格のケース（9・13）が落ちる。
var (
	wantMermaidHeads  = []string{"flowchart", "sequenceDiagram", "classDiagram", "stateDiagram", "erDiagram", "gantt", "pie", "graph LR"}
	wantPlantUMLHeads = []string{"@startuml sequence", "@startuml class"}
)

// drawnBlock は描けた図のブロック（SVG が 1 個で、幅と高さが 0 より大きく、文字があり、理由が無い）を作る。
func drawnBlock(head string) diagramBlock {
	return diagramBlock{Head: head, SVG: 1, Width: 100, Height: 100, Text: 5}
}

// drawnBlocks は heads のすべてが描けた結果を作る。
func drawnBlocks(heads []string) []diagramBlock {
	blocks := make([]diagramBlock, 0, len(heads))
	for _, head := range heads {
		blocks = append(blocks, drawnBlock(head))
	}
	return blocks
}

// withBlock は blocks の head のブロックを change で変えた写しを返す。
func withBlock(t *testing.T, blocks []diagramBlock, head string, change func(*diagramBlock)) []diagramBlock {
	t.Helper()

	out := append([]diagramBlock(nil), blocks...)
	for i := range out {
		if out[i].Head == head {
			change(&out[i])
			return out
		}
	}
	t.Fatalf("%q のブロックが無い（テストの前提が崩れている）", head)
	return nil
}

// wantFailures は failures が want 件で、どれかに fragment を含むことを確かめる（want が負なら件数は 1 件以上）。
func wantFailures(t *testing.T, failures []string, want int, fragment string) {
	t.Helper()

	switch {
	case want < 0 && len(failures) == 0:
		t.Fatal("失敗が 0 件（落とすこと）")
	case want >= 0 && len(failures) != want:
		t.Fatalf("失敗が %d 件, want %d: %q", len(failures), want, failures)
	}
	if fragment == "" {
		return
	}
	for _, f := range failures {
		if strings.Contains(f, fragment) {
			return
		}
	}
	t.Errorf("失敗に %q を含むものが無い: %q", fragment, failures)
}

// TestCheckCommon は、描画中の例外・JavaScript のエラー・console.error の判定を検証する
// （UT-819 のケース 1〜4。根拠: BR-054 / IMP-231, IMP-232, IMP-233）。
func TestCheckCommon(t *testing.T) {
	// ケース 1: 描画が例外で止まった。
	t.Run("1 描画が例外で止まった", func(t *testing.T) {
		wantFailures(t, checkCommon(report{Fatal: "TypeError: x is undefined"}), 1, "TypeError")
	})

	// ケース 2: 未捕捉の例外・Promise の拒否・資産の読み込みの失敗が 2 件。1 件ずつ報告する。
	t.Run("2 エラーが 2 件", func(t *testing.T) {
		got := checkCommon(report{Errors: []string{"unhandledrejection: boom", "failed to load vendor/katex.min.js"}})
		wantFailures(t, got, 2, "boom")
		wantFailures(t, got, 2, "katex")
	})

	// ケース 3: console.error だけでも失敗。**Mermaid は図の解析に失敗しても、例外を投げずに console.error へ
	// 流すことがある**——見逃すと「SVG は出たが中身はエラー表示」を通す。
	t.Run("3 console.error だけ", func(t *testing.T) {
		wantFailures(t, checkCommon(report{Console: []string{"Syntax error in text"}}), 1, "Syntax error in text")
	})

	// ケース 4: どれも空なら合格。
	t.Run("4 どれも空", func(t *testing.T) {
		wantFailures(t, checkCommon(report{}), 0, "")
	})
}

// TestCheckMermaid は、Mermaid の 7 種類とラベルに id を書いた図が描けたかの判定を検証する
// （UT-819 のケース 5〜9。根拠: BR-054, MD-080 / IMP-231）。
func TestCheckMermaid(t *testing.T) {
	all := drawnBlocks(wantMermaidHeads)

	// ケース 5: pie が文書から消えた（7 ブロック）。件数の食い違いと、pie が見つからないこと。
	t.Run("5 pie が無い", func(t *testing.T) {
		var blocks []diagramBlock
		for _, b := range all {
			if b.Head != "pie" {
				blocks = append(blocks, b)
			}
		}
		wantFailures(t, checkMermaid(report{Mermaid: blocks}), 2, "pie")
	})

	// ケース 6: 1 つのブロックに理由（エラー）がある。
	t.Run("6 理由がある", func(t *testing.T) {
		blocks := withBlock(t, all, "gantt", func(b *diagramBlock) { b.Error = "Parse error on line 2" })
		wantFailures(t, checkMermaid(report{Mermaid: blocks}), -1, "gantt")
	})

	// ケース 7: SVG が 0 個 / 2 個。
	for _, tt := range []struct {
		name string
		svg  int
	}{{"7 SVG が 0 個", 0}, {"7 SVG が 2 個", 2}} {
		t.Run(tt.name, func(t *testing.T) {
			blocks := withBlock(t, all, "erDiagram", func(b *diagramBlock) { b.SVG = tt.svg })
			wantFailures(t, checkMermaid(report{Mermaid: blocks}), -1, "erDiagram")
		})
	}

	// ケース 8: 大きさのない SVG を「描けた」とみなさない（描けなくても大きさのない SVG が残ることがある）。
	for _, tt := range []struct {
		name string
		w, h int
	}{{"8 幅が 0", 0, 100}, {"8 高さが 0", 100, 0}} {
		t.Run(tt.name, func(t *testing.T) {
			blocks := withBlock(t, all, "classDiagram", func(b *diagramBlock) { b.Width, b.Height = tt.w, tt.h })
			wantFailures(t, checkMermaid(report{Mermaid: blocks}), -1, "classDiagram")
		})
	}

	// ケース 9: すべて描ける（幅も高さも 1 px のブロックを含む。境界値）なら合格。
	t.Run("9 すべて描ける", func(t *testing.T) {
		blocks := withBlock(t, all, "flowchart", func(b *diagramBlock) { b.Width, b.Height = 1, 1 })
		wantFailures(t, checkMermaid(report{Mermaid: blocks}), 0, "")
	})

	// ケース 28: 図は出ているが、文字が 1 つも無い（ラベルを差し込んでいない。IMP-231。4.168.0）。
	t.Run("28 図に文字が無い", func(t *testing.T) {
		blocks := withBlock(t, all, "flowchart", func(b *diagramBlock) { b.Text = 0 })
		wantFailures(t, checkMermaid(report{Mermaid: blocks}), 1, "文字が 1 つも無い")
	})
}

// TestCheckPlantUML は、Graphviz を要する図と要さない図の両方が描けたかの判定を検証する
// （UT-819 のケース 10〜13。根拠: BR-054, MD-083 / IMP-233）。
func TestCheckPlantUML(t *testing.T) {
	both := drawnBlocks(wantPlantUMLHeads)

	// ケース 10: sequence は描けたが class に理由がある。**Graphviz を要する図だけが描けない形**であり、
	// Graphviz を要さない図が描けても合格にしない。**変えるのは理由だけにする**——SVG の数や寸法も崩すと、
	// 理由を見ない判定がそちらで落ちて見分けられない（UT-033 で確かめた）。
	t.Run("10 class だけ描けない", func(t *testing.T) {
		blocks := withBlock(t, both, "@startuml class", func(b *diagramBlock) { b.Error = "Cannot find Graphviz" })
		wantFailures(t, checkPlantUML(report{PlantUML: blocks}), -1, "@startuml class")
	})

	// ケース 11: class だけがある（1 ブロック）。件数と、sequence が見つからないこと。
	t.Run("11 sequence が無い", func(t *testing.T) {
		wantFailures(t, checkPlantUML(report{PlantUML: []diagramBlock{drawnBlock("@startuml class")}}), 2, "@startuml sequence")
	})

	// ケース 12: 2 つとも SVG が 1 個あるが、class の寸法が 0 × 0。
	t.Run("12 class の寸法が 0", func(t *testing.T) {
		blocks := withBlock(t, both, "@startuml class", func(b *diagramBlock) { b.Width, b.Height = 0, 0 })
		wantFailures(t, checkPlantUML(report{PlantUML: blocks}), -1, "@startuml class")
	})

	// ケース 13: 2 つとも描けるなら合格。
	t.Run("13 2 つとも描ける", func(t *testing.T) {
		wantFailures(t, checkPlantUML(report{PlantUML: both}), 0, "")
	})
}

// mathHTML は、インライン数式 inline 個とブロック数式 block 個を持つ変換結果を作る。
//
// **数式の要素の数はテストの側で決めて書く**（UT-819 の注記。UT-031）。renderer の出力から数えない。
func mathHTML(inline, block int) renderer.Result {
	var b strings.Builder
	for range inline {
		b.WriteString(`<p><span class="math-inline">x</span></p>`)
	}
	for range block {
		b.WriteString(`<div class="math-block">y</div>`)
	}
	return renderer.Result{HTML: b.String()}
}

// TestCheckMath は、Go が出した数式の数と KaTeX が描いた数の突き合わせを検証する
// （UT-819 のケース 14〜18。根拠: BR-054, MD-060 / IMP-232）。
func TestCheckMath(t *testing.T) {
	// ケース 14: 両方が 1 件以上あることを見る。変換が数式を落としたときに、0 件どうしで一致して通らない。
	t.Run("14 ブロック数式が 0", func(t *testing.T) {
		got := checkMath(mathHTML(2, 0), report{Math: mathResult{Total: 2, KaTeX: 2}})
		wantFailures(t, got, -1, "ブロック数式が 0 件")
	})
	t.Run("14 どちらも 0", func(t *testing.T) {
		got := checkMath(mathHTML(0, 0), report{Math: mathResult{Total: 0, KaTeX: 0}})
		wantFailures(t, got, -1, "インライン数式が 0 件")
	})

	// ケース 15: ページの数式の要素の数が、変換結果（インライン 3・ブロック 2）と合わない。
	t.Run("15 要素の数が合わない", func(t *testing.T) {
		wantFailures(t, checkMath(mathHTML(3, 2), report{Math: mathResult{Total: 4, KaTeX: 4}}), -1, "変換結果は 5 個")
	})

	// ケース 16: KaTeX が描いた数が、ページの要素の数と合わない。
	t.Run("16 KaTeX が描いた数が合わない", func(t *testing.T) {
		wantFailures(t, checkMath(mathHTML(3, 2), report{Math: mathResult{Total: 5, KaTeX: 4}}), -1, "4 / 5")
	})

	// ケース 17: **数がそろっていても、着色された数式があれば落ちる。** KaTeX は解釈できないコマンドを
	// errorColor で着色して描き切る（IMP-232）。
	t.Run("17 解釈できない数式", func(t *testing.T) {
		got := checkMath(mathHTML(3, 2), report{Math: mathResult{Total: 5, KaTeX: 5, Failed: []string{`\foo`}}})
		wantFailures(t, got, 1, `\foo`)
	})

	// ケース 18: 数がそろい、解釈できない数式が無ければ合格。
	t.Run("18 そろっている", func(t *testing.T) {
		wantFailures(t, checkMath(mathHTML(3, 2), report{Math: mathResult{Total: 5, KaTeX: 5}}), 0, "")
	})
}

// TestJudge_LoadError は、本番の lazy.js を読めなかったときに、それだけを 1 件で報告することを検証する（UT-819 の
// ケース 19。4.135.0）。**どの部でも同じである**——描く前に止まっており、残りの検査を並べると原因が埋もれる。
func TestJudge_LoadError(t *testing.T) {
	got := report{LoadError: "Unexpected token '}'"}

	for _, p := range smokePasses("smoke.md", "plantuml-limits.md", "png.md") {
		t.Run(p.mode, func(t *testing.T) {
			wantFailures(t, judge(p, renderer.Result{}, goVisible{}, got), 1, "lazy.js を読めない")
		})
	}

	// 読めていれば、部の判定がそのまま動く（常に 0 件を返していない）。
	t.Run("読めているとき", func(t *testing.T) {
		p := pass{check: func(renderer.Result, goVisible, report) []string { return []string{"部の判定"} }}
		wantFailures(t, judge(p, renderer.Result{}, goVisible{}, report{}), 1, "部の判定")
	})
}
