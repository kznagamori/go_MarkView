// ghcompare は、GitHub の実物のページの本文と、MarkView の `GitHub view`（FR-072）の本文を、
// 要素ごとの計算後のスタイルで比べ、違いを一覧に出す開発用の道具である（BR-055, MD-002）。
//
//	go run ./scripts/ghcompare                          # 公開しているリポジトリの検証用文書を GitHub とローカルの両方で開いて比べる
//	go run ./scripts/ghcompare -url <URL> -doc <文書>   # 比べる GitHub のページと、MarkView で開く作業ツリーの文書を指定する
//	go run ./scripts/ghcompare -probe <見本.md>         # push していない書き方の見当を付ける（Markdown API。probe.go）
//
// **rc を打つ前に人が動かす。CI には入れない**（GitHub の側の変化と通信の失敗で落ちるため）。
// 合否も出さない。違いは「確かめるもの」と「受け入れた違い」（MD-003 の 2 つ目の表）に分けて出す。
//
// 流れ: ブラウザ（Chromium 系。browser.go）で GitHub のページ（ログインしない）と MarkView のページ（本物のフロントエンドを
// GitHub view で起動する。local.go）を Light と Dark で開き、同じスクリプト（collect.js）で本文の要素を集める →
// 対応付け（pair.go）→ 値の違いの取り出し（diff.go）→ 振り分け（classify.go）→ 出力（report.go）。
// 判定の単体テストは UT-831。
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//go:embed collect.js
var collectScript string

// defaultURL は比べる GitHub のページ（rc を打つ作業ブランチの検証用文書。E2E-205 の手順 1）。
const defaultURL = "https://github.com/kznagamori/go_MarkView/blob/develop/work/testdata/showcase.md"

func main() {
	url := flag.String("url", defaultURL, "比べる GitHub のページ（ブロブの URL）")
	doc := flag.String("doc", "testdata/showcase.md", "MarkView で開く作業ツリーの文書（-url と同じ中身のもの）")
	frontend := flag.String("frontend", "frontend", "MarkView のフロントエンドのディレクトリ")
	browser := flag.String("browser", "", "使うブラウザ（既定は自動で探す。MARKVIEW_SMOKE_BROWSER でも指定できる）")
	themes := flag.String("themes", "light,dark", "比べるテーマ（, で区切る）")
	dump := flag.String("dump", "", "集めた要素を JSON で書き出すディレクトリ（違いの元を調べるとき）")
	sample := flag.String("probe", "", "Markdown API の 2 つのモードで描かせて食い違いを出す見本の文書（自分で書いたものだけ。GitHub へ送る）")
	flag.Parse()

	if *sample != "" {
		text, err := os.ReadFile(*sample)
		if err == nil {
			err = probe(os.Stdout, markdownAPI, string(text))
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "ghcompare:", err)
			os.Exit(1)
		}
		return
	}

	if err := run(*url, *doc, *frontend, *browser, *dump, strings.Split(*themes, ",")); err != nil {
		fmt.Fprintln(os.Stderr, "ghcompare:", err)
		os.Exit(1)
	}
}

// page は collect.js が返すもの。
type page struct {
	Error        string    `json:"error"`
	ContentWidth float64   `json:"contentWidth"`
	Elements     []element `json:"elements"`
}

func run(url, doc, frontend, browserFlag, dump string, themes []string) error {
	warnIfDifferent(url, doc)

	path, err := findBrowser(browserFlag)
	if err != nil {
		return err
	}
	local, err := serveLocal(frontend, doc)
	if err != nil {
		return err
	}
	defer local.close()

	d, err := openBrowser(path, 1400, 1000)
	if err != nil {
		return err
	}
	defer d.close()

	fmt.Printf("GitHub:   %s\nMarkView: %s（GitHub view）\n", url, doc)
	for _, theme := range themes {
		theme = strings.TrimSpace(theme)
		github, err := collect(d, url, theme, true, 0)
		if err != nil {
			return fmt.Errorf("GitHub（%s）: %w", theme, err)
		}
		markview, err := collect(d, local.url(theme), theme, false, github.ContentWidth)
		if err != nil {
			return fmt.Errorf("MarkView（%s）: %w", theme, err)
		}
		if err := writeDump(dump, theme, github, markview); err != nil {
			return err
		}
		pairs, err := pair(github.Elements, markview.Elements)
		if err != nil {
			return fmt.Errorf("%s: %w", theme, err) // 違い 0 件として終わらない（UT-831 の pair のケース 5）
		}
		report(os.Stdout, theme, github, markview, pairs, diff(pairs))
	}
	return nil
}

// collect はページを開き、collect.js で本文の要素を集める。
func collect(d *devtools, url, theme string, github bool, width float64) (page, error) {
	if err := d.open(url, theme); err != nil {
		return page{}, err
	}
	options, err := json.Marshal(map[string]any{"github": github, "width": width})
	if err != nil {
		return page{}, err
	}
	raw, err := d.eval("(async () => { const OPTIONS = " + string(options) + ";\n" + collectScript + "\n})()")
	if err != nil {
		return page{}, err
	}
	var p page
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return page{}, fmt.Errorf("集めた結果を読めない: %w", err)
	}
	if p.Error != "" {
		return page{}, fmt.Errorf("%s", p.Error)
	}
	return p, nil
}

// writeDump は、dir が空でなければ、集めた要素を github-<テーマ>.json と markview-<テーマ>.json に書く。
func writeDump(dir, theme string, github, markview page) error {
	if dir == "" {
		return nil
	}
	for name, p := range map[string]page{"github": github, "markview": markview} {
		b, err := json.MarshalIndent(p, "", " ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name+"-"+theme+".json"), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// warnIfDifferent は、GitHub の文書の中身と作業ツリーの文書が違えば知らせる（push していない変更がある）。止めない。
func warnIfDifferent(url, doc string) {
	raw := strings.Replace(url, "/blob/", "/raw/", 1)
	res, err := http.Get(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ghcompare: GitHub の文書を取れない（中身を突き合わせずに続ける）:", err)
		return
	}
	defer res.Body.Close() //nolint:errcheck
	remote, err := io.ReadAll(res.Body)
	local, lerr := os.ReadFile(doc)
	if err != nil || lerr != nil || res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "ghcompare: GitHub の文書か作業ツリーの文書を読めない（中身を突き合わせずに続ける）")
		return
	}
	normalize := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	if !bytes.Equal(normalize(remote), normalize(local)) {
		fmt.Fprintln(os.Stderr, "ghcompare: **GitHub の文書と作業ツリーの文書の中身が違う**（push していない変更がある）。違いの一部はそのためである")
	}
}
