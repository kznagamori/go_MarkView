package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// 本ファイルは、WaveDrom と JSON5 の中のものの照合を持つ（BR-042, BR-043 の表の 4）。
//
// どちらも viz-global.js のような告知を持たない。**同梱の構成が変わったことは、WaveDrom は package.json の
// dependencies、JSON5 は index.min.js の中の文字列でしか捕まえられない。**

// vendor.json の名前（BR-042）。
const (
	waveDromName = "WaveDrom"
	json5Name    = "JSON5"
	coreJSName   = "core-js"
)

// notBundled は、wavedrom の dependencies にあるが、配布物（wavedrom.unpkg.min.js）に入っていないもの。
//
// **json5 はコマンドライン版だけが使う。** 除かずに比べると、正しい組み合わせで毎回リリースが止まる（BR-042）。
const notBundled = "json5"

// coreJSHolder は core-js の著作権者の名前。年（`© 2019`）は比べない——年の更新は権利者の変更ではない
// （BR-043 の照合 2 と同じ）。
const coreJSHolder = "Denis Pushkarev"

// bundledSources は照合 4・5 に要る、取得した中身。
type bundledSources struct {
	waveDromPackage []byte // wavedrom の package.json
	json5Script     []byte // json5 の dist/index.min.js
	mermaidNotices  []byte // mermaid の THIRD_PARTY_NOTICES（照合 5。mermaid.go）
}

// readBundled は、照合 4・5 に要る中身を、取得したものから集める。
//
// package.json は frontend/vendor/ に置かない（asset.read）ため、取得の結果から取る。
func readBundled(staging string, results []result) (bundledSources, error) {
	var src bundledSources

	for _, got := range results {
		if got.name == waveDromName {
			src.waveDromPackage = got.read[packageJSON]
		}
	}

	script, err := os.ReadFile(filepath.Join(staging, json5Dir, json5Script))
	if err != nil {
		return src, fmt.Errorf("取得した json5 を読めない: %w", err)
	}
	src.json5Script = script

	src.mermaidNotices, err = os.ReadFile(filepath.Join(staging, mermaidDir, mermaidNotice))
	if err != nil {
		return src, fmt.Errorf("取得した mermaid の告知を読めない: %w", err)
	}

	return src, nil
}

// collateBundled は、取得した WaveDrom と JSON5 の中のものを vendor.json の記録と突き合わせる（BR-043 の表の 4）。
// 食い違えばエラーを返し、呼び出し側がリリースを中止する（notice-mismatch）。
//
// **更新していないものは見ない**（BR-043。版が変わっていなければ、前の更新のときに確かめた中身と同じである）。
func collateBundled(results []result, src bundledSources, entries []entry) error {
	if wasUpdated(results, waveDromName) {
		if err := collateWaveDrom(src.waveDromPackage, entries); err != nil {
			return err
		}
	}
	if wasUpdated(results, json5Name) {
		return collateJSON5(src.json5Script, entries)
	}
	return nil
}

// wasUpdated は、その資産を新しい版で取得したかを返す。
func wasUpdated(results []result, name string) bool {
	return slices.ContainsFunc(results, func(got result) bool {
		return got.name == name && got.err == nil && got.before != got.after
	})
}

// collateWaveDrom は、package.json の dependencies から notBundled を除いた名前が、記録と過不足なく一致する
// ことを確かめる。**開発用の依存（devDependencies）は数えない**——配布物に入らない。
func collateWaveDrom(packageJSON []byte, entries []entry) error {
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(packageJSON, &pkg); err != nil {
		return fmt.Errorf("wavedrom の package.json を読めない: %w", err)
	}

	var named []string
	for name := range pkg.Dependencies {
		if name != notBundled {
			named = append(named, name)
		}
	}
	slices.Sort(named)

	recorded := bundledNames(entries, waveDromName)
	if len(named) == 0 || !sameStrings(recorded, named) {
		return fmt.Errorf(
			"wavedrom の dependencies と vendor.json の同梱物が食い違う（dependencies: %s / 記録: %s）"+
				"。ライセンスの全文を持たないものが入ったか、入っていたものが消えた（NFR-051, FR-101）",
			orDash(strings.Join(named, ", ")), orDash(strings.Join(recorded, ", ")))
	}
	return nil
}

// collateJSON5 は、index.min.js の中に、記録した版の core-js と、その著作権表示があることを確かめる。
func collateJSON5(script []byte, entries []entry) error {
	recorded := bundledNames(entries, json5Name)
	if !sameStrings(recorded, []string{coreJSName}) {
		return fmt.Errorf("JSON5 の同梱物の記録が %s だけでない（記録: %s）", coreJSName, orDash(strings.Join(recorded, ", ")))
	}

	version := findEntry(entries, coreJSName).Version
	if version == "" || !bytes.Contains(script, []byte(`version:"`+version+`"`)) {
		return fmt.Errorf("json5 の index.min.js に、記録した版の %s（%s）が見当たらない", coreJSName, orDash(version))
	}
	if !bytes.Contains(script, []byte(coreJSHolder)) {
		return fmt.Errorf("json5 の index.min.js に、%s の著作権表示（%s）が見当たらない", coreJSName, coreJSHolder)
	}
	return nil
}
