package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 描画スモークの部（BR-054, E2E-109）。**部ごとに 1 ページを開き、60 秒で打ち切る。**
//
//	assets    同梱資産が描けるか・本番のモジュールの関数が返す値（testdata/smoke.md。既定の表示）
//	limits    PlantUML の描けないものが理由とともに示されるか（testdata/e2e/plantuml-limits.md）
//	engine    PlantUML の処理系が、仕様・文書・検証用データの当てにしているとおりに動くか（UT-827）
//	github    GitHub view に入れる・切るを繰り返したときの見せ方（UT-826, UT-816）
//	headings  見出しの多い文書の速さ（UT-829）と、その後に、画像のある文書を開いたときの位置（UT-842。4.325.0）
//	scale     表示スケール 175 % での Mermaid のラベルと、題のある図（UT-834。4.159.0）
//	style     図の見た目の設定を替えながら描き直したときの色（UT-835。4.172.0）
//	comments  控えた文字から求めたコメントの位置と、控えの作り方（UT-836。4.172.0）
//
// engine / github / headings は 4.133.0 の仕様で足した（4.135.0 で部に分けた）。**github を assets と同じページで
// 見ない**——「描かない図のために資産を読んでいない」ことは、図を一度も描いていないページでしか確かめられない。
// engine を limits と分けるのは、同梱していない 3 つのファイルの読み込みの失敗を見逃してよいのが、engine の
// 3 つの例（アイコン・絵文字・無い名前のテーマ）だけだからである（UT-827 のケース 9）。**style を assets と分ける**のは、Mono などを当てて描くと、既定の色の
// 検査（UT-816）とぶつかるためである。
//
// main.go が 400 行の目安（IMP-011）を超えたため分けた。

// pageMode はページ（harness.js）が何をするか。**部の名前と同じにする。**
const (
	modeAssets   = "assets"
	modeLimits   = "limits"
	modeEngine   = "engine"
	modeGitHub   = "github"
	modeHeadings = "headings"
	modeScale    = "scale"
	modeStyle    = "style"
	modeComments = "comments"
)

// pass は 1 部ぶんの検証。**文書ごとに問いが違うため、検査も分ける。**
type pass struct {
	mode string
	doc  string // 表示する名前（文書のパスか、作った文書の説明）

	// scale はブラウザの表示スケール。0 なら指定しない（100 %）。
	scale float64

	// load は検証用文書の中身と、相対パスの基準のディレクトリを返す。
	load func() ([]byte, string, error)

	// verify は文書が検証の役に立つ形かを、描く前に確かめる。
	verify func(renderer.Result, string) error
	check  func(renderer.Result, goVisible, report) []string
}

// smokePasses は実行する部を順に返す。docPath は smoke.md、limitsPath は plantuml-limits.md、pngPath は png.md。
func smokePasses(docPath, limitsPath, pngPath string) []pass {
	return []pass{
		{mode: modeAssets, doc: docPath, load: fromFile(docPath), verify: verifyAssetsDoc, check: checkAssets},
		{mode: modeLimits, doc: limitsPath, load: fromFile(limitsPath), verify: verifyLimitsDoc, check: checkLimits},
		{
			mode:   modeEngine,
			doc:    fmt.Sprintf("決めた例 %d 個", len(engineExamples)),
			load:   func() ([]byte, string, error) { return loadEngineDoc(limitsPath, pngPath) },
			verify: verifyEngineDoc,
			check:  checkEngine,
		},
		{mode: modeGitHub, doc: docPath, load: fromFile(docPath), verify: verifyAssetsDoc, check: checkGitHub},
		{
			mode:   modeHeadings,
			doc:    fmt.Sprintf("見出し %d 個の文書", speedHeadings),
			load:   func() ([]byte, string, error) { return headingsDoc(), ".", nil },
			verify: verifyHeadingsDoc,
			check:  checkHeadings,
		},
		{
			mode:   modeScale,
			doc:    fmt.Sprintf("決めた図 %d 個（表示スケール %.0f %%）", len(scaleDiagrams), scaleFactor*100),
			scale:  scaleFactor,
			load:   func() ([]byte, string, error) { return scaleDoc(), ".", nil },
			verify: verifyScaleDoc,
			check:  checkScale,
		},
		{
			mode:   modeStyle,
			doc:    fmt.Sprintf("決めた図 %d 個を、見た目の設定 %d 段で", len(styleDiagrams), len(styleStages())),
			load:   func() ([]byte, string, error) { return styleDoc(), ".", nil },
			verify: verifyStyleDoc,
			check:  checkStyle,
		},
		{
			mode:   modeComments,
			doc:    fmt.Sprintf("決めた文書（%d 行）とコメント %d 個", commentsLastLine, len(commentProbes)),
			load:   func() ([]byte, string, error) { return commentsSource(), "testdata", nil },
			verify: verifyCommentsDoc,
			check:  checkComments,
		},
	}
}

// judge は 1 部の結果を判定する。
//
// **本番の lazy.js を読めなければ、それだけを 1 件で報告する**（UT-819 のケース 19。4.135.0）。どの部も描く前に
// 止まっており、残りの検査を並べると、本当の原因が埋もれる（UT-811 のケース 8 と同じ考え方）。
func judge(p pass, rendered renderer.Result, visible goVisible, got report) []string {
	if got.LoadError != "" {
		return []string{"本番の lazy.js を読めない（puml.js・wave.js・waveskin.js のどれかが壊れていても、ここに来る）: " + got.LoadError}
	}

	return p.check(rendered, visible, got)
}

// fromFile は path の文書を読む load を返す。
func fromFile(path string) func() ([]byte, string, error) {
	return func() ([]byte, string, error) {
		source, err := os.ReadFile(path)
		if err != nil {
			return nil, "", fmt.Errorf("検証用文書を読めない: %w", err)
		}

		return source, filepath.Dir(path), nil
	}
}

// verifyAssetsDoc は同梱資産の検証用文書が要件を満たすかを見る。
func verifyAssetsDoc(rendered renderer.Result, path string) error {
	if !rendered.NeedsMermaid || !rendered.NeedsKaTeX {
		return fmt.Errorf("%s に Mermaid（%t）と数式（%t）の両方が必要", path, rendered.NeedsMermaid, rendered.NeedsKaTeX)
	}

	if got := countImages(rendered.HTML); got != smokeImageCount {
		return fmt.Errorf("%s の画像が %d 枚（%d 枚を期待。IMP-226 の検査に要る）", path, got, smokeImageCount)
	}

	if !strings.Contains(rendered.HTML, `alt="`+brokenImageAlt+`"`) {
		return fmt.Errorf("%s に代替テキスト %q の画像が見つからない（IMP-226 の検査に要る）", path, brokenImageAlt)
	}

	return nil
}

// selectPasses は、only（カンマ区切りの部の名前。空ならすべて）で動かす部を選ぶ。**知らない名前はエラーにする**——黙って
// 飛ばすと、何も描かずに「合格」になる（UT-819 のケース 29。4.173.0）。
func selectPasses(all []pass, only string) ([]pass, error) {
	if only == "" {
		return all, nil
	}

	var out []pass

	for _, name := range strings.Split(only, ",") {
		i := slices.IndexFunc(all, func(p pass) bool { return p.mode == name })
		if i < 0 {
			return nil, fmt.Errorf("部 %q は無い（-only）", name)
		}

		out = append(out, all[i])
	}

	return out, nil
}

// verifyLimitsDoc は PlantUML の制限の検証用文書が要件を満たすかを見る。
func verifyLimitsDoc(rendered renderer.Result, path string) error {
	if !rendered.NeedsPlantUML {
		return fmt.Errorf("%s に PlantUML のブロックが必要", path)
	}

	if got := strings.Count(rendered.HTML, `data-puml-error=`); got != len(limitsRejected) {
		return fmt.Errorf("%s の拒否ブロックが %d 件（%d 件を期待。MD-084, IMP-119）", path, got, len(limitsRejected))
	}

	return nil
}
