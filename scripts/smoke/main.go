// smoke は同梱した資産（Mermaid / KaTeX / PlantUML / WaveDrom）が実際に描画できることを確かめる
// （BR-054, E2E-109）。
//
//	go run ./scripts/smoke
//	go run ./scripts/smoke -browser "C:\Program Files\Google\Chrome\Application\chrome.exe"
//	go run ./scripts/smoke -only engine,style   # 決めた部だけ（passes.go の名前）
//
// **これは「表示が正しいか」の検査ではない。** BR-043 により、リリースのたびに
// Mermaid / KaTeX が最新安定版へ自動更新される。そのとき破壊的変更が入っていて
// も、Go 側のテスト（`go test ./...`）は資産に触れないため何も起きない。
// この隙間を埋めるのが本スクリプトであり、問うているのは 1 つだけである
// ——「更新した資産を、今のフロントエンドのコードで描けるか」。
//
// 進め方は次のとおり。
//
//  1. testdata/smoke.md などの検証用文書（passes.go）を **本番の renderer** で HTML にする（**実行のたびに作った
//     目印の鍵を渡す**。IMP-102, IMP-110）
//  2. frontend/ を 127.0.0.1 で配り、**本番の index.html** に本文を差し込んだページを足す
//  3. ヘッドレスブラウザでそのページを開く
//  4. ページが **本番の lazy.js** で描画し、**本番の tablesort.js と refs.js** を
//     呼んで、事実を POST で返す
//  5. 返ってきた内容を検査する（判定は Go 側。ids.go / tablesort.go / refs.go）
//
// v1.1.0 で、文書の id の名前空間（AR-053。UT-813）・表の並べ替えの比較
// （FR-130。UT-814）・目印の照合（NFR-030, BUG-014。UT-815）を足した。
// v1.2.0 で、目印の照合にコードブロック（code）と修飾できるブロック（text）を足し（UT-815）、
// 見える文字の照合（本番の visible.js と renderer.VisibleTexts。FR-146。UT-817）を足した。
// **修飾の目印も付けて変換する**（TextRefs。IMP-110, BR-054）。
// `v1.1.0-rc.2` の後に、Mermaid の図の見た目（ノードと影の色。MD-080, DSP-270。UT-816。BUG-021）を
// 足した。**どれも assets 部（testdata/smoke.md）でだけ判定する。**
// 4.133.0 の仕様で、WaveDrom（UT-825）・GitHub view の切り替え（UT-826。Mermaid の見た目を表示ごとに見る。UT-816）・
// PlantUML の処理系の動き（UT-827）・画面の枠からのはみ出し（UT-828）・見出しの多い文書の速さ（UT-829）を足した。
// 4.158.0 で、Mermaid が描く間の測定を守る対策を、壊れた描画エンジンを模擬して確かめる検査（UT-833。BUG-082）を、
// 4.159.0 で、表示スケール 175 % で描く部（UT-834。BUG-083）を足した。
// 4.172.0 の仕様で、`<picture>` の選び直し（UT-811）と、図の見た目の設定の部（UT-835）と、コメントの位置の部（UT-836）を
// 足した。
//
// 1 部ごとに 60 秒で打ち切る（BR-054）。無限ループやハングは「失敗」ではなく「終わらない」
// という形で現れるため、待ち時間そのものを合否に含める。
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// mermaidKinds は BR-054 が挙げる 7 種類。**減らさない。**
//
// 判定は data-source の 1 行目の前方一致で行う。stateDiagram-v2 のように
// 版数が付く記法があるため、完全一致にはしない。
var mermaidKinds = []string{
	"flowchart",
	"sequenceDiagram",
	"classDiagram",
	"stateDiagram",
	"erDiagram",
	"gantt",
	"pie",
}

// mermaidLabelKind はラベルに id を書いた図（AR-053, IMP-231, UT-813）。
//
// **描けていることも見る。** 描けなければラベルの id が SVG の中に現れず、
// 文書の id の検査は何も見ないまま通る。flowchart と区別するため `graph` で書く。
const mermaidLabelKind = "graph LR"

// plantUMLKinds は BR-054 が挙げる 2 種類。**両方を見る。**
//
// **要さない図（sequence）が描けても、Graphviz が動いているとは言えない**（BR-054）。
// class が描けて初めて、viz-global.js が効いていることが分かる。
//
// 判定は data-source の 1 行目の前方一致で行う。検証用文書は図に名前を
// 付けており（@startuml sequence）、種別をそこで見分ける。
var plantUMLKinds = []string{
	"@startuml sequence",
	"@startuml class",
}

// 画像の検査に使う値（FR-022, IMP-226, DSP-123）。**testdata/smoke.md と
// 一致させる。** 片方だけを変えると、検査は 0 件で通るのではなく
// 「見つからない」で落ちる（そう作ってある）。
const (
	okImageAlt      = "読める画像"
	brokenImageAlt  = "この画像は読み込みに失敗します"
	smokeImageCount = 5 // 読める 3 枚 + 失敗する 2 枚（v1.2.0 で大きさの無い SVG を、rc.3 で生 HTML の画像を足した）

	// noSizeImageAlt は固有の大きさを持たない SVG（e2e/images/nosize.svg）の代替テキスト（FR-027, IMP-226。
	// 4.80.0。UT-811 のケース 10・11）。**読める画像であり、naturalWidth が 0 になりうる。**
	noSizeImageAlt = "大きさの無い SVG"

	// rawHTMLImageAlt は生 HTML の <img> に相対パスで書いた画像（e2e/docs/img/sample.png）の代替テキスト（FR-022,
	// MD-072, IMP-116, IMP-118。4.106.0。UT-811 のケース 12・13。BUG-033）。**読める画像である。** src を書き換えないと
	// ページの URL として解かれて 404 になり、.img-broken に置き換わる（v1.0.0〜v1.2.0-rc.2）。
	rawHTMLImageAlt = "生 HTML で書いた読める画像"
)

// readableImageAlts は読める画像の代替テキスト。残る img はこれだけである（過検出の検査）。
var readableImageAlts = []string{okImageAlt, noSizeImageAlt, rawHTMLImageAlt}

// plantuml-limits.md のブロック名（E2E-012, BUG-010）。**testdata と一致させる。**
//
// **名前で見分ける。** どのブロックも先頭行が `@startuml` のままでは区別できず、
// 「6 節が理由表示になっているか」を機械で確かめられない。
var (
	limitsDrawn = []string{
		"@startuml normal",
		"@startuml syntaxerror",
		"@startuml toolarge",
		"@startsalt",
		"@startditaa",
		"@startuml nearlimit", // 9 節。上限のすぐ下で、描ける（BUG-030。4.96.0）
	}
	limitsRejected = []string{
		"@startuml include",
		"@startuml includeurl",
		"@startuml stdlib",
	}
)

// nearLimitMinHeight は 9 節（@startuml nearlimit）の図に期待する高さの下限（px）。実測は Windows の Chromium で
// 90,120 px、**Linux の CI の Chrome で 79,212 px**（PlantUML 1.2026.9。図の高さはフォントで変わる）。**上限が
// 4096 px や処理系の既定の 8192 px のままなら、この図は描かれない**（BUG-030）。どちらの環境でも、処理系の版で
// メッセージの間隔が少し変わっても落ちないよう、実測より 2 割以上低く置く（v1.2.0-rc.2 の前に 80,000 から下げた。
// 80,000 は Windows の実測だけで決めており、Linux の CI で落ちた）。
const nearLimitMinHeight = 60000

// safeBuffer はブラウザの標準エラーを受ける。別のゴルーチンが書くため保護する。
type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "smoke:", err)
		os.Exit(1)
	}
}

func run() error {
	docPath := flag.String("doc", filepath.Join("testdata", "smoke.md"), "同梱資産の検証用 Markdown")
	limitsPath := flag.String("limits", filepath.Join("testdata", "e2e", "plantuml-limits.md"),
		"PlantUML の制限の検証用 Markdown（E2E-012）")
	pngPath := flag.String("png", filepath.Join("testdata", "e2e", "png.md"),
		"図の PNG 保存の検証用 Markdown（エラー図の例。UT-827, E2E-012）")
	frontendDir := flag.String("frontend", "frontend", "配信するフロントエンドのディレクトリ")
	browserPath := flag.String("browser", "", "使用するブラウザ（未指定なら自動で探す）")
	timeout := flag.Duration("timeout", 60*time.Second, "1 部あたりの打ち切り時間（BR-054）")
	only := flag.String("only", "", "動かす部の名前（カンマ区切り。直している間に使う。CI とリリースの前は付けずにすべて動かす）")
	flag.Parse()

	printVersions(*frontendDir)

	browser, err := findBrowser(*browserPath)
	if err != nil {
		return err
	}

	fmt.Printf("browser : %s\n", browser)

	// **目印の鍵は、アプリと同じく実行のたびに作って渡す**（IMP-102, IMP-110）。
	// 検証用文書の偽の目印は、この鍵を知らずに書いたものとして照合される。
	refKey, err := newRefKey()
	if err != nil {
		return err
	}

	passes, err := selectPasses(smokePasses(*docPath, *limitsPath, *pngPath), *only)
	if err != nil {
		return err
	}

	total := 0

	for _, p := range passes {
		// ファイルがサーバーに届かなかったときだけ、その部をやり直す（delivery.go。BUG-080）。
		count, err := retryPass(func() passResult {
			count, lost, err := runPass(p, *frontendDir, browser, refKey, *timeout)

			return passResult{failures: count, lost: lost, err: err}
		})
		if err != nil {
			return err
		}

		total += count
	}

	if total > 0 {
		return fmt.Errorf("描画スモークテストに失敗した（%d 件）", total)
	}

	return nil
}

// newRefKey は目印の鍵を作る。crypto/rand の 8 バイトを 16 進 16 文字にする（IMP-102）。
func newRefKey() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("目印の鍵を作れない: %w", err)
	}

	return hex.EncodeToString(b[:]), nil
}

// pageConfig はページが最初に受け取る値（/_config）。**期待値は渡さない。**
type pageConfig struct {
	Mode      string          `json:"mode"` // 部の名前（passes.go）
	RefKey    string          `json:"refKey"`
	SortCases []sortCaseInput `json:"sortCases"`
	// SearchCases は決めた検索（UT-840。4.198.0）。
	SearchCases []searchCaseInput `json:"searchCases"`

	// WaveLimits は見積もりに渡す WaveJSON の原文（UT-825）、Headings は本文の見出し（outline.js に渡す。UT-829）。
	WaveLimits []string      `json:"waveLimits"`
	Headings   []pageHeading `json:"headings"`

	// StyleStages は図の見た目の設定の段（UT-835。4.172.0）。**期待する色は渡さない。**
	StyleStages []styleStage `json:"styleStages"`
	// Comments は決めたコメントと選択（UT-836。4.172.0）。**期待する行と控えは渡さない。**
	Comments commentsConfig `json:"comments"`
}

// pageHeading は見出し 1 つ（HeadingDTO。IMP-302）。
type pageHeading struct {
	Level int    `json:"level"`
	ID    string `json:"id"`
	Text  string `json:"text"`
}

// pageHeadings は変換結果の見出しを、ページへ渡す形にする。
func pageHeadings(rendered renderer.Result) []pageHeading {
	headings := make([]pageHeading, len(rendered.Headings))
	for i, h := range rendered.Headings {
		headings[i] = pageHeading{Level: h.Level, ID: h.ID, Text: h.Text}
	}

	return headings
}

// runPass は 1 部ぶんを走らせ、失敗の件数を返す。**サーバーに届かなかったファイルがあれば、検査せずにその名前を返す**
// （描けたかどうかを言えない。BUG-080）。
func runPass(p pass, frontendDir, browser, refKey string, timeout time.Duration) (int, []string, error) {
	fmt.Printf("\n== %s : %s\n", p.mode, p.doc)

	source, baseDir, err := p.load()
	if err != nil {
		return 0, nil, err
	}

	// **修飾の目印も付けて描く**（TextRefs。IMP-110, BR-054）。目印の照合（code / text）と見える文字の
	// 照合が、修飾できるブロックの目印を要る。
	r := renderer.New()
	rendered, err := r.Render(source, renderer.Options{BaseDir: baseDir, RefKey: refKey, TextRefs: true})
	if err != nil {
		return 0, nil, fmt.Errorf("検証用文書を変換できない: %w", err)
	}

	// **Go 側の見える文字は Go の中に置き、ページへ渡さない**（IMP-266。UT-817）。失敗は判定が報告する。
	texts, textsErr := r.VisibleTexts(source)
	visible := goVisible{Texts: texts, Err: textsErr}

	// **文書が検証の役に立つ形かをここで確かめる。** 誤って対象を落とした
	// 文書を渡すと、以降の検査はすべて 0 件で通ってしまう（UT-033）。
	if err := p.verify(rendered, p.doc); err != nil {
		return 0, nil, err
	}

	config, err := json.Marshal(pageConfig{
		Mode: p.mode, RefKey: refKey, SortCases: sortCaseInputs(), WaveLimits: waveLimitInputs(), Headings: pageHeadings(rendered),
		StyleStages: styleStages(), Comments: commentsInput(), SearchCases: searchCaseInputs(),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("ページへ渡す値を組み立てられない: %w", err)
	}

	srv, err := newServer(frontendDir, rendered.HTML, config)
	if err != nil {
		return 0, nil, err
	}

	url, err := srv.start()
	if err != nil {
		return 0, nil, err
	}

	fmt.Printf("page    : %s\n\n", url)

	got, lost, err := collect(srv, browser, url, p.scale, timeout)
	if err != nil || len(lost) > 0 {
		return 0, lost, err
	}

	failures := judge(p, rendered, visible, got)
	printResult(got, failures, p.mode)

	return len(failures), nil, nil
}

// collect はブラウザを起動し、ページからの結果を待つ。**ページのファイルがサーバーに届いていなければ、その名前を返す**
// （delivery.go の undelivered。BUG-080）。
func collect(srv *server, browser, url string, scale float64, timeout time.Duration) (report, []string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var stderr safeBuffer

	cmd, cleanup, err := launch(ctx, browser, url, scale, &stderr)
	if err != nil {
		return report{}, nil, err
	}
	defer cleanup()

	// 結果が決まったら、ブラウザはもう要らない。
	stop := func() {
		cancel()
		cmd.Wait() //nolint:errcheck // 取り消しによる終了なので状態は見ない
	}

	for {
		select {
		case got := <-srv.result:
			stop()

			return got, undelivered(got.Lost, srv.log.snapshot()), nil

		case paths := <-srv.lost:
			// サーバーが 404 を返したものなどは、ここでは何もせず、検査の結果を待つ。
			if lost := undelivered(paths, srv.log.snapshot()); len(lost) > 0 {
				stop()

				return report{}, lost, nil
			}

		case <-ctx.Done():
			cmd.Wait() //nolint:errcheck

			// ページそのものが届いていなければ、結果が返るはずがない。
			if lost := undelivered([]string{pagePath}, srv.log.snapshot()); len(lost) > 0 {
				return report{}, lost, nil
			}

			return report{}, nil, fmt.Errorf("%s 以内に結果が返らなかった（BR-054）\n--- ブラウザの出力 ---\n%s", timeout, stderr.String())
		}
	}
}
