package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// PlantUML の処理系の動きの検査（BR-054, E2E-109 の 16, FR-024, MD-083, MD-086, IMP-126, IMP-233, UT-827。BUG-051・
// BUG-056）。
//
// **仕様・利用者向け文書・検証用データが処理系の動きとして当てにしているもの**が、資産の更新（BR-043）で変わって
// いないかを見る。**落ちたら、MarkView が壊れたとは限らない**——期待と一緒に、仕様（MD-083・MD-086）・利用者向け
// 文書・検証用データ（E2E-012）・手動テストの確認内容（E2E-240, E2E-391, E2E-422）を直す。

// engineWant は例に期待する動き。
type engineWant int

const (
	wantErrorFigure engineWant = iota // エラー図（svg があり、処理系のエラーの語を含む）
	wantFigure                        // 普通の図（svg があり、エラーの語が無い）
	wantNoFigure                      // 普通の図にならない（理由の行か、エラー図）
	wantReason                        // svg が無く、理由の行がある
	wantThemeError                    // テーマを読めなかったことを書いた図（4.172.0）
)

// engineExample は決めた例 1 つ。Section があれば Limits / PNG の文書の節から、無ければ Source から原文を取る。
type engineExample struct {
	Name    string
	Doc     string // engineDocLimits / engineDocPNG。原文を自分で持つ例では空
	Section string // 見出しの頭（`## 2.`）
	Source  string // アイコンと絵文字と、@enduml の無い図の原文
	Want    engineWant
	Words   []string // 図の文字に含まれるはずの語

	// Lifelines は、シーケンス図として描けていれば 2 回以上出る名前（上と下の箱。BUG-103。4.173.0）
	Lifelines []string
}

const (
	engineDocLimits = "plantuml-limits.md"
	engineDocPNG    = "png.md"
)

// engineErrorWord は処理系のエラー図が必ず持つ語。
const engineErrorWord = "Syntax Error?"

// engineThemeWord は、同梱していないテーマの名前を書いたときの図が持つ語（BR-042, MD-083。4.172.0）。
const engineThemeWord = "Cannot load theme"

// `!theme` の例の名前（UT-827 のケース 10〜12。4.172.0）。1 つ目と 2 つ目は、図の色を比べる。
const (
	engineThemeNone    = "!theme の無い図"
	engineThemeUsed    = "!theme cerulean"
	engineThemeRemoved = "!theme sunlust（ライセンスの理由で同梱しないテーマ）"
)

// themeSource は `!theme` の例の原文。**3 つとも中身は同じ 2 行のシーケンス図にする**（色の違いが、テーマだけで決まる）。
func themeSource(directive string) string {
	return "@startuml\n" + directive + "participant Alice\nAlice -> Bob : hello\n@enduml"
}

// engineLongSequence は、参加者の宣言が無い 10 行のシーケンス図（`@start…` と `@end…` を含む。BUG-103。4.173.0）。
//
// **クラス図としても読める原文である**（`Alice -> Bob : …` は関連の矢印になる）。処理系は、10 行以上の原文では前に描けた
// 図の種類を先に試すので、クラス図のすぐ後に描くと、クラス図になる（1.2026.7・1.2026.8・1.2026.10 で確かめた）。
const engineLongSequence = "@startuml\nAlice -> Bob : m1\nBob -> Alice : m2\nAlice -> Bob : m3\nBob -> Alice : m4\n" +
	"Alice -> Bob : m5\nBob -> Alice : m6\nAlice -> Bob : m7\nBob -> Alice : m8\n@enduml"

// engineExamples は決めた例の一覧（UT-827 のケース 1）。**アイコンと絵文字の例は、原文もここに持つ**——
// testdata/e2e/plantuml-limits.md に節を足さない（手動テストが節の番号で指している。4.134.0）。
//
// **アイコンと絵文字は最後に置く。** 処理系が、同梱していない openiconic.js と emoji.js を読みに行って失敗する。
var engineExamples = []engineExample{
	{Name: "構文エラー（plantuml-limits.md の 2 節）", Doc: engineDocLimits, Section: "## 2.", Want: wantErrorFigure},
	{Name: "構文エラー（png.md の 3 節）", Doc: engineDocPNG, Section: "## 3.", Want: wantErrorFigure},
	{Name: "@enduml の無いシーケンス図", Source: "@startuml\nAlice -> Bob : hello\nBob --> Alice : hi", Want: wantFigure},
	{Name: "salt（plantuml-limits.md の 7 節）", Doc: engineDocLimits, Section: "## 7.", Want: wantFigure, Words: []string{"Login", "Cancel"}},
	{Name: "ditaa（plantuml-limits.md の 8 節）", Doc: engineDocLimits, Section: "## 8.", Want: wantNoFigure},
	// **この 2 つは、この順で続けて置く**（前の図の種類が、次の図に残らないこと。BUG-103, MD-083, IMP-233。4.173.0）
	{Name: "クラス図", Source: "@startuml\nclass Box\nclass Lid\nBox --> Lid\n@enduml", Want: wantFigure, Words: []string{"Box", "Lid"}},
	{Name: "クラス図のすぐ後の、宣言の無いシーケンス図", Source: engineLongSequence, Want: wantFigure, Lifelines: []string{"Alice", "Bob"}},
	// **書かない図を先に、書いた図を後に描く**——処理系の本体を読んだ後に themes.js を読む順でも効くことを、同じページで見る
	// （IMP-236。4.172.0）
	{Name: engineThemeNone, Source: themeSource(""), Want: wantFigure},
	{Name: engineThemeUsed, Source: themeSource("!theme cerulean\n"), Want: wantFigure},
	{Name: engineThemeRemoved, Source: themeSource("!theme sunlust\n"), Want: wantThemeError},
	{Name: "アイコン（<&key>）", Source: "@startuml\nAlice -> Bob : <&key> login\n@enduml", Want: wantReason},
	{Name: "絵文字（<:smile:>）", Source: "@startuml\nAlice -> Bob : <:smile:> hi\n@enduml", Want: wantReason},
}

// engineMissingFiles は、処理系が自分で読みに行き、必ず失敗する資産の名前（アイコンと絵文字の例。AR-020, MD-083）。
// **この名前の読み込みの失敗だけを、JavaScript のエラーに数えない**（UT-827 のケース 9）。
//
// themes.js は、**知らないテーマの名前を書いたとき**に、処理系がページの直下から読みに行く（4.172.0 の実装の準備で
// 気づいた）。**本番が読む vendor/plantuml/themes.js の失敗は、今までどおり落とす**（dropMissingFiles）。
var engineMissingFiles = []string{"openiconic.js", "emoji.js", "themes.js"}

// themesFile は、本番が読むテーマの定義。**この読み込みの失敗は見逃さない。**
const themesFile = "vendor/plantuml/themes.js"

// loadEngineDoc は例を 1 つの文書に並べる。**並びは engineExamples と同じ**（ページは順に返すだけ）。
func loadEngineDoc(limitsPath, pngPath string) ([]byte, string, error) {
	docs := map[string]string{}

	for name, path := range map[string]string{engineDocLimits: limitsPath, engineDocPNG: pngPath} {
		source, err := os.ReadFile(path)
		if err != nil {
			return nil, "", fmt.Errorf("検証用文書を読めない: %w", err)
		}

		docs[name] = strings.ReplaceAll(string(source), "\r\n", "\n")
	}

	var b strings.Builder

	for _, example := range engineExamples {
		source := example.Source

		if example.Doc != "" {
			found, err := sectionFence(docs[example.Doc], example.Section)
			if err != nil {
				return nil, "", fmt.Errorf("%s: %w", example.Doc, err)
			}

			source = found
		}

		fmt.Fprintf(&b, "%s:\n\n```plantuml\n%s\n```\n\n", example.Name, source)
	}

	return []byte(b.String()), filepath.Dir(limitsPath), nil
}

// sectionFence は、見出しの頭が section の節の、最初の ```plantuml のブロックの中身を返す。
func sectionFence(doc, section string) (string, error) {
	_, rest, ok := strings.Cut("\n"+doc, "\n"+section)
	if !ok {
		return "", fmt.Errorf("節 %q が見つからない", section)
	}

	// 次の節の手前まで。
	rest, _, _ = strings.Cut(rest, "\n## ")

	_, rest, ok = strings.Cut(rest, "\n```plantuml\n")
	if !ok {
		return "", fmt.Errorf("節 %q に ```plantuml のブロックが無い", section)
	}

	body, _, ok := strings.Cut(rest, "\n```")
	if !ok {
		return "", fmt.Errorf("節 %q のブロックが閉じていない", section)
	}

	return body, nil
}

// verifyEngineDoc は作った文書に、例の数だけ描くブロックがあるかを見る。
func verifyEngineDoc(rendered renderer.Result, path string) error {
	if got := strings.Count(rendered.HTML, `data-plantuml="1"`); got != len(engineExamples) {
		return fmt.Errorf("%s の描く PlantUML のブロックが %d 件（%d 件を期待）", path, got, len(engineExamples))
	}

	return nil
}

// engineReport は例ごとの事実（collectmisc.js の collectEngine と対になる）。並びは文書の順。
type engineReport struct {
	Imported bool           `json:"imported"` // PlantUML の描画の関数があったか
	Results  []engineResult `json:"results"`
}

type engineResult struct {
	SVG   int    `json:"svg"`   // 図の器の中の svg の数
	Text  string `json:"text"`  // svg の中の文字
	Error string `json:"error"` // 理由の行

	Colors []string `json:"colors"` // 図の中の塗りと線の色（4.172.0）
}

// checkEngine は engine 部の判定。**除くのは、処理系が自分で読みに行く名前の失敗だけ**で、ほかの資産の失敗は今までどおり落とす。
func checkEngine(_ renderer.Result, _ goVisible, got report) []string {
	got.Errors = dropMissingFiles(got.Errors)

	return append(checkCommon(got), checkPlantUMLEngine(got.Engine)...)
}

// dropMissingFiles は、処理系が自分で読みに行く資産の読み込みの失敗を除く（UT-827 のケース 9）。
func dropMissingFiles(errors []string) []string {
	var out []string

	for _, message := range errors {
		missing := false

		for _, name := range engineMissingFiles {
			if strings.HasPrefix(message, resourceErrorPrefix) && strings.HasSuffix(message, "/"+name) &&
				!strings.HasSuffix(message, "/"+themesFile) {
				missing = true
			}
		}

		if !missing {
			out = append(out, message)
		}
	}

	return out
}

// resourceErrorPrefix は、資産の読み込みの失敗をページが記録するときの頭（harness.js）。
const resourceErrorPrefix = "resource: "

// checkPlantUMLEngine は例ごとの動きを期待と比べる（UT-827）。**空なら合格。**
func checkPlantUMLEngine(got engineReport) []string {
	if !got.Imported {
		return []string{"PlantUML の処理系の動き: lazy.js に drawPlantUML が無い"}
	}

	if len(got.Results) != len(engineExamples) {
		return []string{fmt.Sprintf("PlantUML の処理系の動き: 結果が %d 件（%d 件を期待。検証用データと検査の食い違い）",
			len(got.Results), len(engineExamples))}
	}

	var failures []string

	for i, example := range engineExamples {
		if problem := engineProblem(example, got.Results[i]); problem != "" {
			failures = append(failures, fmt.Sprintf(
				"PlantUML の処理系の動きが変わった: %s: %s（期待と一緒に、仕様 MD-083 / MD-086・利用者向け文書・検証用データ・手動テストの確認内容を直す。BR-054）",
				example.Name, problem))
		}
	}
	return append(failures, checkThemeColors(got.Results)...)
}

// checkThemeColors は、`!theme` を書いた図と書かない図の色が違うかを見る（UT-827 のケース 11。4.172.0）。
//
// **色の値は決めない**（テーマの作者が変えうる）。同じなら、themes.js を読んでいないか、効いていない——v1.0.0 から
// v1.2.0-rc.6 までは、何も知らせずに無視していた。
func checkThemeColors(results []engineResult) []string {
	at := func(name string) engineResult {
		return results[slices.IndexFunc(engineExamples, func(e engineExample) bool { return e.Name == name })]
	}
	none, used := at(engineThemeNone), at(engineThemeUsed)
	if none.SVG > 0 && used.SVG > 0 && slices.Equal(none.Colors, used.Colors) {
		return []string{fmt.Sprintf("PlantUML の !theme が効いていない: 書いた図と書かない図の色が同じ（%d 色。themes.js を読んでいない。MD-083, IMP-236）",
			len(none.Colors))}
	}
	return nil
}

// checkThemesUnread は、`!theme` を 1 度も書いていない文書（assets 部）で、themes.js を読んでいないことを見る
// （UT-827 のケース 14。MD-085, NFR-013。4.172.0）。
func checkThemesUnread(got report) []string {
	if got.ThemesLoaded {
		return []string{"!theme の無い文書で、PlantUML のテーマの定義（themes.js）を読み込んだ（MD-085, NFR-013）"}
	}
	return nil
}

// engineProblem は 1 つの例の食い違いを返す。無ければ空。
func engineProblem(example engineExample, res engineResult) string {
	// PlantUML の SVG は空白を U+00A0 で書く。
	text := strings.ReplaceAll(res.Text, "\u00a0", " ")

	figure := res.SVG > 0
	errorFigure := figure && strings.Contains(text, engineErrorWord)

	actual := "図にならず、理由も出ない"

	switch {
	case errorFigure:
		actual = "エラー図になった"
	case figure:
		actual = "普通の図になった"
	case res.Error != "":
		actual = "図にならず、理由が出た（" + res.Error + "）"
	}

	ok, want := false, ""

	switch example.Want {
	case wantErrorFigure:
		ok, want = errorFigure, "エラー図"
	case wantFigure:
		ok, want = figure && !errorFigure, "普通の図"
	case wantNoFigure:
		ok, want = errorFigure || (!figure && res.Error != ""), "図にならない（理由の行か、エラー図）"
	case wantReason:
		ok, want = !figure && res.Error != "", "図が無く、理由の行"
	case wantThemeError:
		ok, want = figure && strings.Contains(text, engineThemeWord), fmt.Sprintf("%q の図", engineThemeWord)
	}

	if !ok {
		return actual + "（" + want + "を期待）"
	}

	for _, word := range example.Words {
		if !strings.Contains(text, word) {
			return fmt.Sprintf("図の文字に %q が無い", word)
		}
	}
	return lifelineProblem(text, example.Lifelines)
}

// lifelineProblem は、names がシーケンス図の参加者として描かれているかを見る（BUG-103）。シーケンス図なら、名前の箱が
// 上と下に 1 つずつあるので 2 回以上出る。クラス図になっていると 1 回だけである。
func lifelineProblem(text string, names []string) string {
	for _, name := range names {
		if n := strings.Count(text, name); n < 2 {
			return fmt.Sprintf("シーケンス図になっていない（%q が %d 回。前に描いた図の種類で描いている。BUG-103, MD-083, IMP-233）", name, n)
		}
	}

	return ""
}
