// PlantUML の処理系の動きの判定に対するテスト（UT-827。BUG-051・BUG-056）。
package main

import (
	"strings"
	"testing"
)

// engineOK は、いまの処理系（1.2026.10）で描いたときの結果を作る（UT-827 のケース 1）。並びは engineExamples と同じ:
// 構文エラー 2 つ・@enduml の無いシーケンス図・salt・ditaa・クラス図とそのすぐ後のシーケンス図・`!theme` の 3 つ・
// アイコン・絵文字。
//
// **PlantUML の SVG は空白を U+00A0 で書く**ため、エラーの語もその形で作る。
func engineOK() []engineResult {
	reason := "PlantUML could not render this diagram."

	return []engineResult{
		{SVG: 1, Text: "@startuml syntaxerror Syntax Error?"},
		{SVG: 1, Text: "this line is not plantuml Syntax Error?"},
		{SVG: 1, Text: "Alice Bob hello hi"},
		{SVG: 1, Text: "Login  MyName Cancel OK"},
		{Error: reason},
		// クラス図と、そのすぐ後のシーケンス図（名前の箱が上と下にある。BUG-103。4.173.0）
		{SVG: 1, Text: "CBoxCLid"},
		{SVG: 1, Text: "AliceBobAliceBobm1m2m3m4m5m6m7m8"},
		// `!theme` の 3 つ（4.172.0）: 書かない図・cerulean の図（色が違う）・同梱しないテーマの図
		{SVG: 1, Text: "Alice Bob hello", Colors: []string{"#181818", "#E2E2F0"}},
		{SVG: 1, Text: "Alice Bob hello", Colors: []string{"#2FA4E7", "#FFF"}},
		{SVG: 1, Text: "Cannot load theme sunlust Syntax Error?", Colors: []string{"#33FF02"}},
		{Error: reason},
		{Error: reason},
	}
}

// TestCheckPlantUMLEngine は UT-827 のケース 1〜8 を検証する。
func TestCheckPlantUMLEngine(t *testing.T) {
	const (
		limitsError = iota // plantuml-limits.md の 2 節
		pngError           // png.md の 3 節
		noEnd              // @enduml の無いシーケンス図
		salt
		ditaa
		class
		afterClass   // クラス図のすぐ後の、宣言の無いシーケンス図
		themeNone    // !theme の無い図
		themeUsed    // !theme cerulean
		themeRemoved // !theme sunlust
		icon
		emoji
	)

	figure := engineResult{SVG: 1, Text: "Alice Bob"}
	errorFigure := engineResult{SVG: 1, Text: "Syntax Error?"}
	reason := engineResult{Error: "PlantUML could not render this diagram."}

	tests := []struct {
		name   string
		mutate func([]engineResult) []engineResult
		want   []string
	}{
		{
			name:   "2 png.md の 3 節が普通の図になれば落ちる（BUG-056 そのもの）",
			mutate: func(r []engineResult) []engineResult { r[pngError] = figure; return r },
			want:   []string{"png.md の 3 節）: 普通の図になった（エラー図を期待）"},
		},
		{
			name:   "3 plantuml-limits.md の 2 節で理由の行が出れば落ちる（構文エラーは図で返る。FR-024）",
			mutate: func(r []engineResult) []engineResult { r[limitsError] = reason; return r },
			want:   []string{"plantuml-limits.md の 2 節）: 図にならず、理由が出た"},
		},
		{
			name:   "4 @enduml の無いシーケンス図で理由の行が出れば落ちる（BUG-051 の逆向き）",
			mutate: func(r []engineResult) []engineResult { r[noEnd] = reason; return r },
			want:   []string{"@enduml の無いシーケンス図: 図にならず、理由が出た"},
		},
		{
			name:   "4 @enduml の無いシーケンス図がエラー図になっても落ちる",
			mutate: func(r []engineResult) []engineResult { r[noEnd] = errorFigure; return r },
			want:   []string{"@enduml の無いシーケンス図: エラー図になった"},
		},
		{
			name:   "5 salt で理由の行が出れば落ちる（文書が「描ける」としている）",
			mutate: func(r []engineResult) []engineResult { r[salt] = reason; return r },
			want:   []string{"salt（plantuml-limits.md の 7 節）: 図にならず、理由が出た"},
		},
		{
			name:   "5 salt がエラー図になっても落ちる",
			mutate: func(r []engineResult) []engineResult { r[salt] = errorFigure; return r },
			want:   []string{"salt（plantuml-limits.md の 7 節）: エラー図になった"},
		},
		{
			name: "1 salt の図に Cancel の文字が無ければ落ちる（別の図を見ていない）",
			mutate: func(r []engineResult) []engineResult {
				r[salt] = engineResult{SVG: 1, Text: "Login MyName OK"}
				return r
			},
			want: []string{`salt（plantuml-limits.md の 7 節）: 図の文字に "Cancel" が無い`},
		},
		{
			name:   "6 ditaa が普通の図になれば落ちる（描けるようになった）",
			mutate: func(r []engineResult) []engineResult { r[ditaa] = figure; return r },
			want:   []string{"ditaa（plantuml-limits.md の 8 節）: 普通の図になった"},
		},
		{
			name:   "1 ditaa で図も理由も出なければ落ちる（空白になっている）",
			mutate: func(r []engineResult) []engineResult { r[ditaa] = engineResult{}; return r },
			want:   []string{"ditaa（plantuml-limits.md の 8 節）: 図にならず、理由も出ない"},
		},
		{
			name:   "7・13 例が 1 つ足りない（11 個）なら落ちる",
			mutate: func(r []engineResult) []engineResult { return append(r[:themeUsed], r[themeRemoved:]...) },
			want:   []string{"結果が 11 件（12 件を期待"},
		},
		{
			name:   "7 一覧に無い例があれば落ちる",
			mutate: func(r []engineResult) []engineResult { return append(r, figure) },
			want:   []string{"結果が 13 件（12 件を期待"},
		},
		{
			name:   "8 アイコンを使った図が普通の図になれば落ちる（描けるようになった）",
			mutate: func(r []engineResult) []engineResult { r[icon] = figure; return r },
			want:   []string{"アイコン（<&key>）: 普通の図になった"},
		},
		{
			name:   "8 絵文字を使った図が普通の図になれば落ちる",
			mutate: func(r []engineResult) []engineResult { r[emoji] = figure; return r },
			want:   []string{"絵文字（<:smile:>）: 普通の図になった"},
		},
		{
			name: "1・10 いまの処理系の動きなら合格する",
		},
		{
			name:   "11 !theme を書いた図と書かない図の色が同じなら落ちる（themes.js が効いていない）",
			mutate: func(r []engineResult) []engineResult { r[themeUsed].Colors = r[themeNone].Colors; return r },
			want:   []string{"!theme が効いていない"},
		},
		{
			name:   "12 除いたテーマの図が普通の図になれば落ちる（除いていないか、黙って無視している）",
			mutate: func(r []engineResult) []engineResult { r[themeRemoved] = figure; return r },
			want:   []string{"!theme sunlust（ライセンスの理由で同梱しないテーマ）: 普通の図になった"},
		},
		{
			name:   "10 !theme を書いた図が描けなければ落ちる",
			mutate: func(r []engineResult) []engineResult { r[themeUsed] = reason; return r },
			want:   []string{"!theme cerulean: 図にならず、理由が出た"},
		},
		{
			name: "15 クラス図のすぐ後のシーケンス図が、クラス図になれば落ちる（BUG-103 そのもの）",
			mutate: func(r []engineResult) []engineResult {
				r[afterClass] = engineResult{SVG: 1, Text: "CAliceCBobm1m2m3m4m5m6m7m8"}
				return r
			},
			want: []string{"クラス図のすぐ後の、宣言の無いシーケンス図: シーケンス図になっていない"},
		},
		{
			name:   "15 クラス図が描けなければ落ちる（前の図が無いまま通らない）",
			mutate: func(r []engineResult) []engineResult { r[class] = reason; return r },
			want:   []string{"クラス図: 図にならず、理由が出た"},
		},
		{
			name:   "1 ditaa がエラー図になっても合格する（図にならないことだけを見る）",
			mutate: func(r []engineResult) []engineResult { r[ditaa] = errorFigure; return r },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := engineOK()
			if tt.mutate != nil {
				results = tt.mutate(results)
			}

			expectExactly(t, checkPlantUMLEngine(engineReport{Imported: true, Results: results}), tt.want)
		})
	}

	t.Run("描画の関数が無ければ、失敗は 1 件だけ", func(t *testing.T) {
		expectExactly(t, checkPlantUMLEngine(engineReport{}), []string{"drawPlantUML が無い"})
	})
}

// TestDropMissingFiles は、処理系が自分で読みに行く資産の読み込みの失敗だけを見逃すことを検証する（UT-827 のケース 9）。
func TestDropMissingFiles(t *testing.T) {
	const page = "resource: SCRIPT http://127.0.0.1:50000/"

	tests := []struct {
		name   string
		errors []string
		want   []string
	}{
		{
			name:   "9 openiconic.js と emoji.js の失敗だけなら残らない（過検出の検査）",
			errors: []string{page + "vendor/plantuml/openiconic.js", page + "vendor/plantuml/emoji.js"},
		},
		{
			name:   "9 処理系がページの直下から読みに行く themes.js の失敗は残らない（知らないテーマの名前。4.172.0）",
			errors: []string{page + "themes.js"},
		},
		{
			name:   "9 本番が読む themes.js の失敗は残る",
			errors: []string{page + "themes.js", page + "vendor/plantuml/themes.js"},
			want:   []string{page + "vendor/plantuml/themes.js"},
		},
		{
			name:   "9 viz-global.js の失敗は残る（除くのは決めた名前だけ）",
			errors: []string{page + "vendor/plantuml/emoji.js", page + "vendor/plantuml/viz-global.js"},
			want:   []string{page + "vendor/plantuml/viz-global.js"},
		},
		{
			name:   "9 名前の後ろだけが同じ別の資産は残る",
			errors: []string{page + "vendor/plantuml/my-emoji.js"},
			want:   []string{page + "vendor/plantuml/my-emoji.js"},
		},
		{
			name:   "9 読み込みの失敗でないエラーは、名前を含んでいても残る",
			errors: []string{"error: cannot read /emoji.js"},
			want:   []string{"error: cannot read /emoji.js"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dropMissingFiles(tt.errors)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("残ったもの %q、期待 %q", got, tt.want)
			}
		})
	}
}

// TestCheckThemesUnread は、`!theme` の無い文書でテーマの定義を読まないことの判定を検証する（UT-827 のケース 14。MD-085。
// 4.172.0）。
func TestCheckThemesUnread(t *testing.T) {
	expectExactly(t, checkThemesUnread(report{}), nil)
	expectExactly(t, checkThemesUnread(report{ThemesLoaded: true}), []string{"themes.js）を読み込んだ"})
}

// TestSectionFence は、検証用文書から例の原文を取り出す関数を検証する（UT-827）。**節を取り違えると、別の図を見て
// 「動きが変わっていない」と答える。**
func TestSectionFence(t *testing.T) {
	const doc = "# 題\n\n## 1. 普通\n\n```plantuml\nA -> B\n```\n\n## 2. 文章だけ\n\n```text\nx\n```\n\n## 3. 例\n\n```plantuml\n@startuml\nC -> D\n@enduml\n```\n"

	if got, err := sectionFence(doc, "## 3."); err != nil || got != "@startuml\nC -> D\n@enduml" {
		t.Errorf("3 節: %q, %v", got, err)
	}

	for _, section := range []string{
		"## 2.", // ブロックの無い節で、次の節のブロックを拾わない
		"## 9.", // 無い節
	} {
		if got, err := sectionFence(doc, section); err == nil {
			t.Errorf("%s: エラーを期待したが %q", section, got)
		}
	}
}
