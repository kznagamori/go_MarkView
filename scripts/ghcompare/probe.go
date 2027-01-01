package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// 本ファイルは、見本の文書を GitHub の Markdown API の 2 つのモードで描かせ、食い違う所を出す（-probe。BR-055, UT-831 の probe）。
//
// **どちらのモードも、ファイルの表示（README やブロブのページ）と同じではない。** 名前から `gfm` がファイルの表示に見えるが、
// `gfm` は Issue とコメントの描き方で、`markdown` は Alert・タスクリスト・数式を描かない（BR-055 の表。2026-12-19 に実物と
// 比べた）。片方だけを見て「GitHub はこうする」と決めると、ファイルの表示と違う動きに合わせてしまう（BUG-089）。
//
// **だから、モードを選ばせない。** いつも両方を呼び、食い違う所は根拠にしないと知らせる。食い違わない所も、実物で見るまでは
// 見当である。GitHub へ送るのは、開発者が自分で書いた見本だけにする。

// apiModes は描かせるモード。順に「ファイルを描く」「コメントを描く」と説明されているもの。
var apiModes = []string{"markdown", "gfm"}

// probe は text を両方のモードで描かせ、食い違う所を出す。
func probe(w io.Writer, render func(mode, text string) (string, error), text string) error {
	out := map[string]string{}
	for _, mode := range apiModes {
		s, err := render(mode, text)
		if err != nil {
			return fmt.Errorf("mode=%s: %w", mode, err)
		}
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("mode=%s: %w", mode, errNoElements) // 食い違い 0 件として終わらない
		}
		out[mode] = s
	}

	found := compareModes(out["markdown"], out["gfm"])
	fmt.Fprintf(w, "Markdown API の 2 つのモードで食い違う所 %d 件\n", len(found))
	for _, d := range found {
		fmt.Fprintf(w, "\n  前:       %s\n  markdown: %s\n  gfm:      %s\n  後:       %s\n", d.before, orNone(d.markdown), orNone(d.gfm), d.after)
	}
	if len(found) > 0 {
		fmt.Fprintln(w, "\n食い違う所は、どちらも根拠にしない。")
	}
	fmt.Fprintln(w, "\n食い違わない所も、まだ見当である。仕様や報告書に「GitHub はこうする」と書く前に、ファイルの表示で確かめる（BR-055）:")
	fmt.Fprintln(w, "  - 見本を testdata/showcase.md に置き、push した後に go run ./scripts/ghcompare を動かす")
	fmt.Fprintln(w, "  - 公開しているリポジトリの既存のファイルを gh api repos/<owner>/<repo>/contents/<path> -H \"Accept: application/vnd.github.html\" で読む")
	return nil
}

func orNone(s string) string {
	if s == "" {
		return "（無い）"
	}
	return s
}

// disagreement は、2 つのモードの出力が食い違う所 1 つ。前後は、場所が分かるように添える 2 つずつ。
type disagreement struct {
	before, markdown, gfm, after string
}

// mergeGap は、これ以下の数だけ同じものを挟んだ食い違いを 1 つにまとめる。タグで包んだだけの違い
// （`<a …>` 文字 `</a>` と文字）が 2 つに割れない。
const mergeGap = 2

// compareModes は、2 つの出力の食い違う所を、文書の順に返す。
func compareModes(markdown, gfm string) []disagreement {
	a, b := htmlWords(markdown), htmlWords(gfm)

	// 同じ単語の並び（最長共通部分列）。後ろから長さを埋め、前から順に取り出す（pair.go の align と同じ形）
	length := make([][]int32, len(a)+1)
	for i := range length {
		length[i] = make([]int32, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				length[i][j] = length[i+1][j+1] + 1
			} else {
				length[i][j] = max(length[i+1][j], length[i][j+1])
			}
		}
	}

	type span struct{ a0, a1, b0, b1 int }
	var spans []span
	for i, j := 0, 0; i < len(a) || j < len(b); {
		if i < len(a) && j < len(b) && a[i] == b[j] {
			i++
			j++
			continue
		}
		s := span{a0: i, b0: j}
		for (i < len(a) || j < len(b)) && !(i < len(a) && j < len(b) && a[i] == b[j]) {
			if j == len(b) || i < len(a) && length[i+1][j] >= length[i][j+1] {
				i++
			} else {
				j++
			}
		}
		s.a1, s.b1 = i, j
		if n := len(spans); n > 0 && s.a0-spans[n-1].a1 <= mergeGap {
			spans[n-1].a1, spans[n-1].b1 = s.a1, s.b1
			continue
		}
		spans = append(spans, s)
	}

	out := make([]disagreement, 0, len(spans))
	for _, s := range spans {
		out = append(out, disagreement{
			before:   strings.Join(a[max(0, s.a0-2):s.a0], " "),
			markdown: strings.Join(a[s.a0:s.a1], " "),
			gfm:      strings.Join(b[s.b0:s.b1], " "),
			after:    strings.Join(a[s.a1:min(len(a), s.a1+2)], " "),
		})
	}
	return out
}

// htmlWords は HTML を、タグと単語の並びにする。**2 つのモードの書き方の違いと分かっていて見た目に関わらないもの**
// （見出しのアンカー・アイコン・段落の中の改行の <br>・印のクラスと属性・URL の空白の書き方）は落とす。
func htmlWords(s string) []string {
	nodes, err := html.ParseFragment(strings.NewReader(s), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return []string{s} // 文字列からは起きない。起きたら、全体を 1 つの違いとして見せる
	}
	var words []string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		switch {
		case n.Type == html.TextNode:
			words = append(words, strings.Fields(n.Data)...)
			return
		case n.Type != html.ElementNode || n.Data == "svg" || n.Data == "br" && len(n.Attr) == 0 || n.Data == "a" && hasClass(n, "anchor"):
			return
		}
		wrapper := n.Data == "markdown-accessiblity-table" || hasClass(n, "markdown-heading")
		if !wrapper {
			words = append(words, startTag(n))
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if !wrapper && !slices.Contains([]string{"br", "col", "hr", "img", "input", "source", "wbr"}, n.Data) {
			words = append(words, "</"+n.Data+">")
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return words
}

func hasClass(n *html.Node, class string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool {
		return a.Key == "class" && slices.Contains(strings.Fields(a.Val), class)
	})
}

// idHash は、脚注の id と参照の末尾の、描くたびに変わる部分。
var idHash = regexp.MustCompile(`-[0-9a-f]{32}`)

// startTag は、見た目に関わらない属性を落とした開きのタグ。
func startTag(n *html.Node) string {
	var b strings.Builder
	b.WriteString("<" + n.Data)
	for _, a := range n.Attr {
		v := idHash.ReplaceAllString(a.Val, "")
		switch {
		case slices.Contains([]string{"rel", "target", "role", "dir"}, a.Key),
			strings.HasPrefix(a.Key, "data-"), strings.HasPrefix(a.Key, "aria-"),
			a.Key == "style" && v == "max-width: 100%;":
			continue
		case a.Key == "class":
			v = strings.Join(slices.DeleteFunc(strings.Fields(v), func(c string) bool { return c == "notranslate" || c == "heading-element" }), " ")
			if v == "" {
				continue
			}
		case a.Key == "href" || a.Key == "src":
			if u, err := url.PathUnescape(v); err == nil {
				v = u
			}
		case v == a.Key: // nowrap="nowrap" と nowrap=""
			v = ""
		}
		fmt.Fprintf(&b, " %s=\"%s\"", a.Key, v)
	}
	return b.String() + ">"
}

// markdownAPI は、GitHub の Markdown API に描かせた HTML を返す（ログインしない）。
func markdownAPI(mode, text string) (string, error) {
	body, err := json.Marshal(map[string]string{"mode": mode, "text": text})
	if err != nil {
		return "", err
	}
	client := http.Client{Timeout: 30 * time.Second}
	res, err := client.Post("https://api.github.com/markdown", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer res.Body.Close() //nolint:errcheck
	out, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK {
		return "", errors.New(res.Status)
	}
	return string(out), nil
}
