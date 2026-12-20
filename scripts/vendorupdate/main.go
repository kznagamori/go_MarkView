// vendorupdate は同梱資産（Mermaid / KaTeX / PlantUML / WaveDrom / JSON5）を最新安定版へ更新する
// （BR-043 の手順 1〜3）。
//
//	go run ./scripts/vendorupdate                 # frontend/vendor/ を更新する
//	go run ./scripts/vendorupdate -dir /tmp/试し   # 別の場所へ出して確かめる
//	go run ./scripts/vendorupdate -check-themes   # 取り込まずに、配布できないテーマが残っていないかを調べる（BR-052）
//
// **リリース CI がプレリリースタグで呼ぶ。** 開発者が明示的に更新しなくても、
// rc を打つたびに新しい Mermaid が取り込まれる。ライセンスの再生成（BR-040）
// と描画スモークテスト（BR-054）、コミットとタグの付け替えはワークフローの
// 担当であり、このスクリプトは**ファイルと vendor.json を書き換えるところまで**。
//
// # 取得に失敗しても止めない
//
// BR-043 は「取得に失敗した場合、リリースを中止しない」と定めている。
// ネットワークやレジストリの都合でリリースが止まると、利用者へ新しい版を
// 届けられなくなる。**失敗しても終了コードは 0** とし、更新したかどうかを
// 標準出力と GITHUB_OUTPUT で伝える。呼び出し側が判断する。
//
// # 一部だけ更新しない
//
// 5 つのうち 1 つでも取れなければ、**どれも更新しない**。半端に新しい
// 組み合わせを作らないためで、リリースノート（BR-051）に書く内容も
// 「更新した / しなかった」の 2 通りで済む。
//
// # 中止を意味する 2 つの理由
//
// `license-rejected` と `notice-mismatch` は、**取得の失敗とは扱いが違う**。
// 前者は NFR-051 が許容しないライセンスの版を掴んだこと、後者は同梱物の
// 構成が変わったことを指し、**どちらもリリースを中止する**（BR-043）。
// 終了コードは 0 のままとし、reason で呼び出し側へ伝える。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// allowedSPDX は NFR-051 が許容するライセンス種別。
//
// **増やすのは意図的な行為とする。** 一覧に無いものが現れたら、その資産を
// 更新せず、リリースを中止する（reason は license-rejected。BR-043）。判断を人へ戻す。
// `@plantuml/core` は 1.2026.5 以前が GPL-3.0-or-later であり、**この検査が
// 無いと上流のライセンス変更が黙って入る。**
var allowedSPDX = map[string]bool{
	"mit":          true,
	"bsd-2-clause": true,
	"bsd-3-clause": true,
	"apache-2.0":   true,
	"isc":          true,
	"ofl-1.1":      true,
	"epl-2.0":      true,
}

// result は 1 件の資産の取得結果。
type result struct {
	name   string
	before string
	after  string
	source string
	spdx   string // npm が申告するライセンス種別（BR-043, NFR-051）
	err    error

	// read は、置かずに中身だけを読んだファイル（asset.read）。
	read map[string][]byte
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "vendorupdate:", err)
		os.Exit(1)
	}
}

func run() error {
	dir := flag.String("dir", filepath.Join("frontend", "vendor"), "同梱資産の置き場")
	timeout := flag.Duration("timeout", 3*time.Minute, "取得の打ち切り")
	themesOnly := flag.Bool("check-themes", false, "取り込まずに、配布できない PlantUML のテーマが残っていないかだけを調べる（BR-052）")
	flag.Parse()

	if *themesOnly {
		return checkThemes(*dir)
	}

	manifest := filepath.Join(*dir, "vendor.json")

	current, err := readManifest(manifest)
	if err != nil {
		// **これは想定外**。リポジトリに必ずある（BR-042）。
		return err
	}

	// 取得は一時ディレクトリへ行い、**全部そろってから置き換える**。
	staging, err := os.MkdirTemp("", "markview-vendor-")
	if err != nil {
		return fmt.Errorf("作業ディレクトリを作れない: %w", err)
	}
	defer os.RemoveAll(staging) //nolint:errcheck // 一時ディレクトリ

	results := make([]result, 0, len(assets))
	ok := true

	for _, a := range assets {
		got := download(a, staging, *timeout, versionOf(current, a.name))
		results = append(results, got)

		if got.err != nil {
			ok = false
		}
	}

	report(results)

	if !ok {
		fmt.Println("\n更新しない。コミット済みの版でビルドを続ける（BR-043）")

		return emit(false, "fetch-failed", results, themeDiff{})
	}

	// **ライセンスを確かめる**（BR-043, NFR-051）。許容しない版を掴んだら
	// 更新せずに続ける。取得の失敗とは扱いが違い、中止を意味する。
	if bad := rejected(results); len(bad) > 0 {
		fmt.Printf("\n許容しないライセンスの版を掴んだ: %s\n", strings.Join(bad, ", "))
		fmt.Println("更新しない。リリースを中止する（BR-043, NFR-051）")

		return emit(false, "license-rejected", results, themeDiff{})
	}

	if unchanged(results) {
		fmt.Println("\nどれも最新版だった。更新しない")

		return emit(false, "already-latest", results, themeDiff{})
	}

	sources, err := readBundled(staging, results)
	if err != nil {
		// 取得できたものを読めないのは、こちらの側の問題である。
		return err
	}

	// **告知と、WaveDrom・JSON5・Mermaid の中のものを照合する**（BR-043）。入れ替えの前に行う。ここで中止すれば
	// リポジトリの状態は変わらない。
	current, err = collate(*dir, filepath.Join(staging, plantUMLDir, "viz-global.js"), current)
	if err == nil {
		err = collateBundled(results, sources, current)
	}
	if err == nil {
		current, err = collateMermaid(results, sources.mermaidNotices, current)
	}

	// **配布できない PlantUML のテーマを除く**（BR-042）。これも入れ替えの前に行う。
	var themes themeDiff
	if err == nil {
		current, themes, err = takeThemes(staging, current)
	}
	if err != nil {
		fmt.Println("\n告知と記録が食い違う。リリースを中止する（BR-043）")
		fmt.Println(" ", err)

		return emit(false, "notice-mismatch", results, themeDiff{})
	}

	if err := install(*dir, staging, results, current); err != nil {
		// ここまで来ての失敗は書き込み側の問題であり、握りつぶさない。
		return err
	}

	fmt.Println("\n更新した")

	return emit(true, "updated", results, themes)
}

// install は staging の内容を本番へ移し、vendor.json を書き換える。
func install(dir, staging string, results []result, current []entry) error {
	for _, a := range assets {
		target := filepath.Join(dir, a.dir)

		// **消す前に、残すものを staging へ写す**（BR-042）。
		for _, keep := range a.preserve {
			if err := copyTree(filepath.Join(target, keep), filepath.Join(staging, a.dir, keep)); err != nil {
				return fmt.Errorf("%s/%s を残せない: %w", a.dir, keep, err)
			}
		}

		// **消してから置く。** 版によってフォントの構成が変わりうるため、
		// 上書きだけでは古いファイルが残る。
		if err := os.RemoveAll(target); err != nil {
			return fmt.Errorf("%s を消せない: %w", target, err)
		}

		if err := moveDir(filepath.Join(staging, a.dir), target); err != nil {
			return fmt.Errorf("%s へ移せない: %w", target, err)
		}
	}

	fetched := time.Now().UTC().Format("2006-01-02")

	updated := make([]entry, 0, len(current))

	for _, e := range current {
		for _, got := range results {
			if got.name == e.Name {
				e.Version = got.after
				e.Source = got.source
				e.Fetched = fetched
				// 取得したライセンス種別も書き戻す（BR-043 の手順 3）。
				if got.spdx != "" {
					e.SPDX = got.spdx
				}
			}
		}

		// Mermaid の中のものは、一覧と全文を本体と一緒に取り直している（BR-042 の表）。取得元と日付もそろえる。
		if e.BundledIn == mermaidName && e.License == mermaidDir+"/"+mermaidNotice {
			e.Source, e.Fetched = sourceOf(results, mermaidName), fetched
		}

		updated = append(updated, e)
	}

	return writeManifest(filepath.Join(dir, "vendor.json"), updated)
}

// sourceOf は、その資産の取得元を返す。
func sourceOf(results []result, name string) string {
	for _, got := range results {
		if got.name == name {
			return got.source
		}
	}

	return ""
}

func report(results []result) {
	fmt.Printf("%-10s %-12s %-12s %s\n", "資産", "現在", "最新", "状態")

	for _, got := range results {
		state := "更新できる"
		latest := got.after

		switch {
		case got.err != nil:
			state = "取得できない: " + got.err.Error()
			latest = "" // 分からないものを分かったように書かない
		case got.before == got.after:
			state = "最新"
		}

		fmt.Printf("%-10s %-12s %-12s %s\n", got.name, got.before, orDash(latest), state)
	}
}

func unchanged(results []result) bool {
	for _, got := range results {
		if got.before != got.after {
			return false
		}
	}

	return true
}

// emit は結果をワークフローへ渡す（BR-051 のリリースノートに使う）。
//
// **「更新しなかった」を 2 通りに分ける。** BR-051 は取得に失敗した場合に
// その旨をリリースノートへ書くことを求めており、「既に最新だった」と
// 同じ扱いにはできない。
//
// **除いたテーマの増減も渡す**（BR-043, BR-051）。変わらなければ、どちらも空の行になる。
func emit(updated bool, reason string, results []result, themes themeDiff) error {
	path := os.Getenv("GITHUB_OUTPUT")
	if path == "" {
		return nil
	}

	text := fmt.Sprintf("updated=%t\nreason=%s\n", updated, reason)

	for _, got := range results {
		key := lower(got.name)
		text += fmt.Sprintf("%s_before=%s\n", key, got.before)
		text += fmt.Sprintf("%s_after=%s\n", key, orDash(got.after))
	}

	text += fmt.Sprintf("themes_added=%s\nthemes_gone=%s\n", outputNames(themes.added), outputNames(themes.gone))

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("GITHUB_OUTPUT へ書けない: %w", err)
	}

	if _, err := file.WriteString(text); err != nil {
		file.Close() //nolint:errcheck

		return err
	}

	return file.Close()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}

	return s
}

// rejected は NFR-051 が許容しないライセンスの資産名を返す（BR-043）。
//
// **申告が空のものも許容しない。** 分からないものを通すと、検査を置いた
// 意味がなくなる。
func rejected(results []result) []string {
	var bad []string

	for _, got := range results {
		if !allowedSPDX[strings.ToLower(strings.TrimSpace(got.spdx))] {
			bad = append(bad, fmt.Sprintf("%s %s (%s)", got.name, got.after, orDash(got.spdx)))
		}
	}

	return bad
}

func lower(s string) string {
	out := []byte(s)
	for i := range out {
		if out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}

	return string(out)
}
