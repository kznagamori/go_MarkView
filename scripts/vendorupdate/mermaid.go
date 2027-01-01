package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// 本ファイルは、Mermaid の中のものの照合を持つ（BR-042, BR-043 の表の 5。4.168.0）。
//
// @mermaid-js/mermaid-max の .mjs には、ほかの作者のものが 16 件入っている。**一覧と著作権表示は配布物の
// THIRD_PARTY_NOTICES が正**であり、本体と一緒に取り直す。ここで見るのは、記録（vendor.json）がその一覧に合っているか——
// 合っていなければ、ライセンスを表示しないものを配ることになる（NFR-051, FR-101）。

const (
	mermaidName    = "Mermaid"
	mermaidDir     = "mermaid"
	mermaidNotice  = "THIRD_PARTY_NOTICES"
	spdxLine       = "SPDX-License-Identifier:"
	mermaidHeading = "---" // 見出しの下の線。名前と同じ長さの `-` が並ぶ
)

// licensePhrases は、SPDX の行が無い見出しで、その種別と分かる文字。
var licensePhrases = map[string]string{
	"MIT":          "MIT License",
	"BSD-3-Clause": "BSD 3-Clause License",
	"ISC":          "ISC License",
}

// bundledVersion は「（どのファイルに入っているか）: 名前 版」の行から、版を取り出す。
var bundledVersion = regexp.MustCompile(`\.mjs\): \S.*? (\d+\.\d+\.\d+)\b`)

// noticeSection は、告知の見出し 1 つと、その下の文。
type noticeSection struct {
	name string
	body string
}

// mermaidSections は告知を見出しごとに分ける。見出しは、名前の行の下に、**同じ長さの `-` の線**が並ぶもの。初めの表題
// （下は `=` の線）は数えない。
//
// 長さを見るのは、ライセンスの全文の中の区切り線を見出しと取り違えないためである。
func mermaidSections(notices string) []noticeSection {
	lines := strings.Split(strings.ReplaceAll(notices, "\r\n", "\n"), "\n")

	var sections []noticeSection

	start := 0

	flush := func(end int) {
		if len(sections) > 0 {
			sections[len(sections)-1].body = strings.Join(lines[start:end], "\n")
		}
	}

	for i := 1; i < len(lines); i++ {
		name, rule := strings.TrimRight(lines[i-1], " "), lines[i]
		if name == "" || !strings.HasPrefix(rule, mermaidHeading) || strings.Trim(rule, "-") != "" || len([]rune(name)) != len(rule) {
			continue
		}

		flush(i - 1)
		sections = append(sections, noticeSection{name: name})
		start = i + 1
	}

	flush(len(lines))

	return sections
}

// collateMermaid は、取得した告知を vendor.json の記録と突き合わせ、版を書き戻した記録を返す（BR-043 の表の 5）。
// 食い違えばエラーを返し、呼び出し側がリリースを中止する（notice-mismatch）。
//
// **更新していなければ見ない**（前の更新のときに確かめた中身と同じである）。
func collateMermaid(results []result, notices []byte, entries []entry) ([]entry, error) {
	if !wasUpdated(results, mermaidName) {
		return entries, nil
	}

	sections := mermaidSections(string(notices))
	if len(sections) == 0 {
		return nil, fmt.Errorf("mermaid の %s から見出しを 1 つも読み取れない（形が変わった可能性）", mermaidNotice)
	}

	named := make([]string, 0, len(sections))
	for _, s := range sections {
		named = append(named, s.name)
	}
	slices.Sort(named)

	if recorded := bundledNames(entries, mermaidName); !sameStrings(recorded, named) {
		return nil, fmt.Errorf(
			"mermaid の %s と vendor.json の同梱物が食い違う（告知だけ: %s / 記録だけ: %s）"+
				"。ライセンスを表示しないものが入ったか、入っていたものが消えた（NFR-051, FR-101）",
			mermaidNotice, orDash(strings.Join(without(named, recorded), ", ")), orDash(strings.Join(without(recorded, named), ", ")))
	}

	updated := slices.Clone(entries)

	for i, e := range updated {
		if e.BundledIn != mermaidName {
			continue
		}

		at := slices.IndexFunc(sections, func(s noticeSection) bool { return s.name == e.Name })

		if !statesLicense(sections[at].body, e.SPDX) {
			return nil, fmt.Errorf("mermaid の %s の %s に、記録したライセンス（%s）が見当たらない。上流で変わったなら、NFR-051 の一覧と突き合わせて記録を直す",
				mermaidNotice, e.Name, orDash(e.SPDX))
		}

		// 版は書き戻す（失敗にしない）。書かれていない見出しは、空のままにする。
		if m := bundledVersion.FindStringSubmatch(sections[at].body); m != nil && m[1] != e.Version {
			fmt.Printf("  告知に合わせて %s の版を %s -> %s へ直す\n", e.Name, orDash(e.Version), m[1])
			updated[i].Version = m[1]
		}
	}

	return updated, nil
}

// statesLicense は、見出しの下の文が、その種別のライセンスを示しているかを返す。**SPDX の行があれば、その行だけで決める**
// ——2 つから選べるもの（`EPL-2.0 OR GPL-3.0-or-later`）は、記録した側が行にあればよい。
func statesLicense(body, spdx string) bool {
	if _, after, ok := strings.Cut(body, spdxLine); ok {
		line, _, _ := strings.Cut(after, "\n")

		return spdx != "" && slices.Contains(strings.Split(strings.TrimSpace(line), " OR "), spdx)
	}

	phrase, ok := licensePhrases[spdx]

	return ok && strings.Contains(body, phrase)
}

// without は a から b にあるものを除いて返す（食い違いの報告に使う）。
func without(a, b []string) []string {
	var out []string

	for _, s := range a {
		if !slices.Contains(b, s) {
			out = append(out, s)
		}
	}

	return out
}
