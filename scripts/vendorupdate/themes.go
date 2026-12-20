package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// 本ファイルは、PlantUML の組み込みのテーマ（themes.js）の取捨を持つ（BR-042 の「PlantUML のテーマ」, BR-043, BR-052,
// NFR-051。4.172.0）。
//
// themes.js には、テーマの定義が 1 行に 1 つずつ（`g.PLANTUML_THEMES["<名前>"]="…";`）入っている。**テーマごとに作者と
// ライセンスが違い、定義の先頭の `license:` の行に書かれている**（1.2026.10 では 44 種のうち 1 つが GPL）。配布できない
// ものは、その行を丸ごと取り除く。残りの行は 1 バイトも変えない。
//
// TODO(v1.2.0): 取り込み（assets に themes.js を足し、stripThemes を通して removedThemes と増減を書く）と、ci.yml の手順
// （-check-themes）は、themes.js を同梱する実装で足す。ここにあるのは判定だけである（UT-818 のケース 21〜28）。

// themesScript は frontend/vendor/ からの themes.js の位置。
const themesScript = plantUMLDir + "/themes.js"

// themesEntry は、Apache-2.0 のテーマの全文を記録した 1 件の名前（BR-042）。
//
// viz-global.js の中のものではないので、告知との照合（BR-043 の照合 1）では数えない。
const themesEntry = "PlantUML themes (Apache-2.0)"

// themePattern は、テーマの定義の行（名前と、定義の文字列の綴り）。
var themePattern = regexp.MustCompile(`^\s*g\.PLANTUML_THEMES\[("(?:[^"\\]|\\.)*")\]\s*=\s*("(?:[^"\\]|\\.)*");?\s*$`)

// themeLicenses は、themes.js に書かれるライセンスの書き方（小文字）と、NFR-051 の一覧の種別の対応。
//
// **ここに無い書き方は、配布できないものとして除く**（BR-042。テーマが 1 つ使えないだけで、アプリは動く）。空欄と、行の
// 無いものは、パッケージ全体のライセンス（MIT）とみなす。
var themeLicenses = map[string]string{
	"":                            "mit",
	"mit":                         "mit",
	"mit license":                 "mit",
	"the mit license":             "mit",
	"apache-2.0":                  "apache-2.0",
	"apache license 2.0":          "apache-2.0",
	"apache license, version 2.0": "apache-2.0",
	"bsd-2-clause":                "bsd-2-clause",
	"bsd-3-clause":                "bsd-3-clause",
	"isc":                         "isc",
}

// theme は themes.js の 1 行。
type theme struct {
	name    string
	license string // 書かれたままの値（行が無ければ空）
}

// allowed は、配布してよいテーマかを返す。
func (t theme) allowed() bool {
	return allowedSPDX[themeLicenses[strings.ToLower(t.license)]]
}

// parseTheme は 1 行がテーマの定義なら読む。
func parseTheme(line []byte) (theme, bool) {
	m := themePattern.FindSubmatch(line)
	if m == nil {
		return theme{}, false
	}
	name, err := strconv.Unquote(string(m[1]))
	if err != nil {
		return theme{}, false
	}
	return theme{name: name, license: licenseOf(string(m[2]))}, true
}

// licenseOf は、定義の文字列の綴りから、先頭の `---` の間の `license:` の行の値を取り出す。
//
// **見るのはその行だけとする。** 定義の全体から語を探すと、説明の文に `MIT` や `GPL` と書いてあるだけで判定が変わる
// （UT-818 のケース 24）。綴りは JavaScript の文字列なので、行の区切りは `\n` の 2 文字で書かれている。
func licenseOf(literal string) string {
	head := strings.TrimPrefix(strings.Trim(literal, `"`), `---\n`)
	if end := strings.Index(head, `\n---`); end >= 0 {
		head = head[:end]
	}
	for _, line := range strings.Split(head, `\n`) {
		if v, ok := strings.CutPrefix(line, "license:"); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// stripThemes は themes.js から、配布できないテーマの行を除いたものと、除いた名前（書かれた順）を返す。
//
// **テーマの行が 1 つも読み取れなければエラーにする**——形が変わったときに、除くものが 0 件のまま通らないようにする。
func stripThemes(script []byte) (kept []byte, removed []string, err error) {
	kept = make([]byte, 0, len(script))
	found := 0
	for _, line := range bytes.SplitAfter(script, []byte("\n")) {
		t, ok := parseTheme(line)
		if ok {
			found++
			if !t.allowed() {
				removed = append(removed, t.name)
				continue
			}
		}
		kept = append(kept, line...)
	}
	if found == 0 {
		return nil, nil, fmt.Errorf("themes.js からテーマの行を 1 つも読み取れない（形が変わった可能性。BR-042）")
	}
	return kept, removed, nil
}

// checkThemes は、同梱した themes.js に、配布できないテーマが残っていないことを確かめる（-check-themes。BR-052）。
//
// **取り込みのときと同じ関数で見る。** 人が手で差し替えたときに残っていても、ほかに気づく所が無い。
func checkThemes(vendorDir string) error {
	script, err := os.ReadFile(filepath.Join(vendorDir, filepath.FromSlash(themesScript)))
	if err != nil {
		return fmt.Errorf("themes.js を読めない: %w", err)
	}
	_, left, err := stripThemes(script)
	if err != nil {
		return err
	}
	if len(left) > 0 {
		return fmt.Errorf("配布できないテーマが themes.js に残っている: %s（取り込みは scripts/vendorupdate で行う。BR-042, NFR-051）",
			strings.Join(left, ", "))
	}
	return nil
}

// themeChanges は、前の記録（removedThemes）と今回除いたものの違いを返す。増えたものと、無くなったもの。
//
// リリースノートに書くためのもので（BR-051）、**違っていてもリリースは止めない**（BR-043）。
func themeChanges(before, after []string) (added, gone []string) {
	for _, name := range after {
		if !slices.Contains(before, name) {
			added = append(added, name)
		}
	}
	for _, name := range before {
		if !slices.Contains(after, name) {
			gone = append(gone, name)
		}
	}
	return added, gone
}
