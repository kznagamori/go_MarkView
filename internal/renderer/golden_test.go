package renderer

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"
)

// update はゴールデンファイルの再生成を指示する（IMP-041）。
//
//	go test ./internal/renderer -update
//
// **再生成したら差分を必ず読む**（UT-039）。中身を確かめない再生成は、
// 誤った出力をそのまま期待値として固定する。
var update = flag.Bool("update", false, "ゴールデンファイルを再生成する")

// testdata はリポジトリ直下に置く（IMP-011, UT-018）。
const (
	showcasePath = "../../testdata/showcase.md"
	goldenPath   = "../../testdata/showcase.golden.html"
)

// goldenBaseDir はゴールデン生成時の基準ディレクトリ（AR-042）。
//
// 実際の testdata の位置を使うと、ローカル画像の URL に実行環境の絶対パスが
// 入り、ゴールデンが機械ごとに変わる。固定値を使って再現可能にする。
// 相対パスの解決そのものは UT-210 が検証している。
const goldenBaseDir = "/showcase"

// goldenRefKey はゴールデン生成時の目印の鍵（IMP-110, IMP-120）。
//
// アプリケーションは変換のたびに乱数の鍵を渡す（IMP-102）が、それではゴールデンが
// 実行ごとに変わる。固定の鍵を渡し、**目印も含めて**出力を固定する（UT-214）。
const goldenRefKey = "0123456789abcdef"

// TestRender_Golden は showcase.md の変換結果を固定する
// （UT-214。根拠: MD-002, BR-053 / IMP-041）。
//
// 個別の記法は他のテストが見ている。ここで守りたいのは、**それらを 1 つの
// 文書に混ぜたときに意図しない描画変化が起きていないこと**である。
//
// **v1.2.0 の入力（入れ子の Alert・<strike> / <s> / <del>・7 色の span）は、テストの
// 先行実装で showcase.md に足し、v1.1.0 の実装の出力のまま更新した**（入力を足した差分と
// 実装の差分を分けて読むため。利用者の判断）。**v1.2.0 の実装で出力が変わるのは、
// code: の目印（IMP-115, IMP-120）・入れ子の Alert が普通の引用になること（BUG-025）・
// 色の span の class="md-color-<名前>"（IMP-116）・<strike> が残ること（MD-072）である。**
// **差分がこれだけであることを読んでから -update する**（UT-214, UT-039）。
//
// **4.116.0 の実装（v1.2.0 の次の rc）では、出力が 3 種類変わる**（UT-214。4.118.0）: 行番号の目印
// （data-line と、生 HTML のブロックの前の span.line-mark。IMP-129）、行を包むこと（言語の無い・chroma の
// 知らない言語の・字下げ形式のコードブロックと図の原文の各行を span.line で。IMP-115）、Front Matter の器
// （先頭の title と description の div.front-matter。IMP-125）である。showcase.md の入力は変えていない
// （` ```nosuchlanguage `・字下げ形式・先頭の Front Matter は前からある）ため、ゴールデンはテストの先行実装では
// 更新していない。**実装で差分がこの 3 種類だけであることを読んでから更新する。** showcase.md に行を
// 足す・消すと、その後ろのすべての data-line の値が変わる（足した行の数だけ一様にずれているかを分けて読む）。
//
// **4.130.0〜4.132.0 の実装（`v1.2.0-rc.5` の次の rc）では、既にある入力の出力は変わらない**（UT-214。4.133.0）。
// 足りなかった見本（空行で分けたタスク・引用の中のコードブロック・生 HTML の <pre> / <dl> / <samp>・途中の行の
// <sup> と <sub>・表の属性・大文字の align・GitHub が体裁を付けない要素・WaveDrom のブロック 3 つ）は、テストの
// 先行実装で showcase.md に足し、直す前の実装の出力のまま更新した。**実装で出力が変わるのは 2 種類だけである**:
// 生 HTML の表の属性（colspan / rowspan / valign / width / align）と <img align="RIGHT"> の align が残ること
// （MD-072）と、最後の 3 つのコードブロック（code:7〜code:9）が WaveDrom のブロック（data-wavedrom="1"・
// wavedrom:0〜2・pre.wavedrom-source）になること（IMP-115）。**差分がこれだけであることを読んでから更新する。**
// 体裁の直し（BUG-069）は CSS だけで、HTML は変わらない。4.155.0 で足した広い画像の見本（BUG-078）も、直しは CSS だけで、
// 差分は足した 1 行と後ろの data-line のずれだけである。4.181.0 で、一番外側に直に置いた生 HTML の画像が段落で包まれる（BUG-113）。
//
// **4.186.0 の実装（v1.2.0-rc.8）では、大きく出す絵文字が span.emoji-lg で包まれる**（BUG-115）。見本（「絵文字」の節の段落 2 つと表）は、
// 直す前の出力のまま先に足した。**実装での差分が、26 種の字と U+FE0F の組の包みだけであることを読んでから更新する。**
func TestRender_Golden(t *testing.T) {
	source := readShowcase(t)

	res, err := New().Render(source, Options{BaseDir: goldenBaseDir, RefKey: goldenRefKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}
	got := []byte(res.HTML)

	if *update {
		if err := os.WriteFile(goldenPath, got, 0o644); err != nil {
			t.Fatalf("ゴールデンを書けない: %v", err)
		}
		t.Logf("ゴールデンを再生成した: %s（差分を必ず読むこと。UT-039）", goldenPath)
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("ゴールデンを読めない（-update で生成する）: %v", err)
	}

	if !bytes.Equal(got, want) {
		t.Errorf("変換結果がゴールデンと一致しない。差分を確認し、"+
			"意図した変化なら -update で更新する（UT-039）\n%s", firstDiff(want, got))
	}
}

// TestRender_GoldenExpectations は showcase.md が網羅を保っていることを見る。
//
// ゴールデンは「変わっていないこと」しか言わない。**中身が薄くなっても
// 気づけない**ため、要となる性質だけを別に主張しておく。
func TestRender_GoldenExpectations(t *testing.T) {
	res, err := New().Render(readShowcase(t), Options{BaseDir: goldenBaseDir, RefKey: goldenRefKey})
	if err != nil {
		t.Fatalf("Render がエラーを返した: %v", err)
	}

	if !res.NeedsMermaid {
		t.Error("showcase.md に Mermaid が含まれていない（MD-080）")
	}
	if !res.NeedsKaTeX {
		t.Error("showcase.md に数式が含まれていない（MD-060）")
	}
	if !res.NeedsPlantUML {
		t.Error("showcase.md に PlantUML が含まれていない（MD-083）")
	}
	if !res.NeedsWaveDrom {
		t.Error("showcase.md に WaveDrom が含まれていない、または図として扱われていない（MD-088）")
	}
	if len(res.Headings) < 10 {
		t.Errorf("見出しが %d 件しかない（MD-020, FR-040）", len(res.Headings))
	}

	// showcase.md は意図的に危険な生 HTML を含む。サニタイズ（IMP-116）が
	// 文書全体に効いていることを、ここでも直接確かめる。
	for _, ng := range []string{"<script", "onclick", "style=", "attacker-defined", "alert(1)"} {
		if strings.Contains(res.HTML, ng) {
			t.Errorf("出力に %q が残っている（MD-072, NFR-030）", ng)
		}
	}

	// 主要な記法が出力に現れていること。showcase.md から節が消えたら気づける。
	for _, want := range []string{
		"markdown-alert-note", "markdown-alert-caution",
		"math-inline", "math-block",
		"data-mermaid", "mermaid-source",
		"data-plantuml", "plantuml-source",
		"data-wavedrom", "wavedrom-source", // FR-150（4.133.0）
		"code-block", "chroma",
		"footnote-ref", "footnotes",
		"<table>", "<del>", "<kbd>", "<details>",
		"<samp>", "<dl>", "<small>", "<figcaption>",
		`colspan="2"`, `rowspan="2"`, `valign="top"`, // 生 HTML の表の属性（MD-072。4.133.0）
		`type="checkbox"`,
		"/__local/",
	} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("出力に %q がない。showcase.md の網羅が欠けている（BR-053）", want)
		}
	}
}

// readShowcase は検証用 Markdown を読む。
func readShowcase(t *testing.T) []byte {
	t.Helper()

	source, err := os.ReadFile(showcasePath)
	if err != nil {
		t.Fatalf("showcase.md を読めない: %v", err)
	}
	if bytes.ContainsRune(source, '\r') {
		t.Fatal("showcase.md に CR が含まれている。.gitattributes による LF 統一を確認すること")
	}
	return source
}

// firstDiff は最初に食い違う行を、行番号つきで返す。
//
// 出力全体を貼ると読めないため、最初の 1 か所に絞る。
func firstDiff(want, got []byte) string {
	w := strings.Split(string(want), "\n")
	g := strings.Split(string(got), "\n")

	for i := 0; i < len(w) || i < len(g); i++ {
		lw, lg := line(w, i), line(g, i)
		if lw != lg {
			return fmt.Sprintf("%d 行目\n  want: %s\n   got: %s", i+1, lw, lg)
		}
	}
	return "（行単位の差分なし。末尾の改行を確認すること）"
}

func line(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return "（行なし）"
}
