package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
)

// 言語とクラスの組ごとのコードの色（DSP-013, IMP-114, MD-003。4.131.0 に GitHub view（FR-072）のために作り、4.150.0 から既定の
// 表示でも使う。利用者の判断）。
//
// GitHub と chroma では単語の分け方が違うため、上の 1 組目の色をそのまま当てると、同じ色になるのは見本の文字の 6 割ほどしか
// ない。**言語とクラスの組ごとに、GitHub で一番多く使われている色の系統（pl-*）を当てる**（同じ見本で 93 %）。
//
// **ここは人が書いたデータである**（IMP-114）。値は、13 言語の見本（実現性検討の code.md）を GitHub の Markdown API で色付けした
// ものと MarkView の出力を、文字ごとに突き合わせて求めた（2026-12-16。BR-055。Light 60.5 % → 93.2 %、Dark 67.3 % → 93.2 %）。
// markdown の 2 行だけは、公開ページの計算後の値から採った（2026-12-28。4.222.0）。
// **使う色は GitHub がコードに使う色の組に限る**（DSP-013）。1 組目と同じ色になる組は書かない。表に無い言語とクラスは 1 組目の
// 色のまま。**genchroma はネットワークに出ない**（CI が毎回実行し、生成物との差を見る。BR-041）——GitHub が変わったら、比べ
// 直してこの表を人が直す（**既定の表示にも効くため、変えるときは利用者が決める**。MD-002）。
//
// lang は見本の言語指定で、chroma の字句解析器を引く名前。gh は GitHub の系統で、太さを決める（boldFamilies）。
type gitHubColor struct {
	lang, class, gh, light, dark string
}

var gitHubColors = []gitHubColor{
	{"c", "cp", "pl-k", "#cf222e", "#ff7b72"},
	{"c", "cpf", "pl-s", "#0a3069", "#a5d6ff"},
	{"c", "kt", "pl-smi", "#1f2328", "#f0f6fc"},
	{"c", "nf", "pl-en", "#6639ba", "#d2a8ff"},
	{"css", "k", "pl-c1", "#0550ae", "#79c0ff"},
	{"css", "kt", "pl-smi", "#1f2328", "#f0f6fc"},
	{"css", "mh", "pl-pds", "#0a3069", "#a5d6ff"},
	{"css", "nc", "pl-c1", "#0550ae", "#79c0ff"},
	{"css", "nd", "pl-c1", "#0550ae", "#79c0ff"},
	{"css", "nt", "pl-c1", "#0550ae", "#79c0ff"},
	{"css", "nv", "pl-c1", "#0550ae", "#79c0ff"},
	{"diff", "gu", "pl-mdr", "#8250df", "#d2a8ff"},
	{"go", "kc", "pl-c1", "#0550ae", "#79c0ff"},
	{"go", "kt", "pl-smi", "#1f2328", "#f0f6fc"},
	{"go", "nf", "pl-c1", "#0550ae", "#79c0ff"},
	{"go", "nx", "pl-s1", "#1f2328", "#f0f6fc"},
	{"go", "o", "pl-c1", "#0550ae", "#79c0ff"},
	{"html", "cp", "pl-c1", "#0550ae", "#79c0ff"},
	{"html", "nt", "pl-ent", "#0550ae", "#7ee787"},
	{"html", "s", "(地)", "#1f2328", "#f0f6fc"},
	{"js", "nx", "pl-k", "#cf222e", "#ff7b72"},
	{"js", "o", "pl-c1", "#0550ae", "#79c0ff"},
	{"js", "si", "pl-kos", "#1f2328", "#f0f6fc"},
	{"json", "kc", "pl-c1", "#0550ae", "#79c0ff"},
	{"json", "nt", "pl-ent", "#0550ae", "#7ee787"},
	{"markdown", "gh", "pl-mh", "#0550ae", "#1f6feb"},
	{"markdown", "gu", "pl-mh", "#0550ae", "#1f6feb"},
	{"python", "kc", "pl-c1", "#0550ae", "#79c0ff"},
	{"python", "nb", "pl-en", "#6639ba", "#d2a8ff"},
	{"python", "nc", "pl-v", "#953800", "#ffa657"},
	{"python", "nf", "pl-en", "#6639ba", "#d2a8ff"},
	{"python", "o", "pl-c1", "#0550ae", "#79c0ff"},
	{"python", "si", "pl-kos", "#1f2328", "#f0f6fc"},
	{"rust", "fm", "pl-en", "#6639ba", "#d2a8ff"},
	{"rust", "kt", "pl-smi", "#1f2328", "#f0f6fc"},
	{"rust", "nf", "pl-en", "#6639ba", "#d2a8ff"},
	{"sh", "nb", "pl-c1", "#0550ae", "#79c0ff"},
	{"sh", "o", "pl-k", "#cf222e", "#ff7b72"},
	{"sh", "p", "pl-k", "#cf222e", "#ff7b72"},
	{"sql", "o", "pl-k", "#cf222e", "#ff7b72"},
	{"ts", "kt", "pl-smi", "#1f2328", "#f0f6fc"},
	{"ts", "nx", "pl-c1", "#0550ae", "#79c0ff"},
	{"ts", "o", "pl-c1", "#0550ae", "#79c0ff"},
	{"yaml", "l", "pl-s", "#0a3069", "#a5d6ff"},
	{"yaml", "nt", "pl-ent", "#0550ae", "#7ee787"},
}

// boldFamilies は、GitHub が太字にする系統（DSP-013, IMP-114。4.222.0。公開ファイルの計算後の値で確かめたものだけを入れる）。
var boldFamilies = map[string]bool{
	"pl-mh":  true, // Markdown の見出しの行
	"pl-mdr": true, // diff の範囲の行（@@ -1,3 +1,4 @@）。4.223.0
}

// frontMatterFormats は、Front Matter の原文（UI-057）にもなる言語。値は器の data-format（IMP-125）。原文は .code-block でも
// data-lang でもないので、選択子を別に並べる（DSP-013。4.335.0。BUG-244）。
var frontMatterFormats = map[string]bool{"yaml": true, "toml": true}

// writeGitHubView は言語とクラスの組ごとの色（と太さ）を書く。**選択子は data-lang（IMP-115）の値で、大文字と小文字を区別しない**（i。
// data-lang は書かれたとおりに出る）。Dark は #app[data-theme="dark"] と書き、詳細度で Light の行に勝たせる。4.149.0 までは
// #app[data-view="github"] .is-markdown の下に書き、GitHub view の間だけ効いた。
func writeGitHubView(b *bytes.Buffer) error {
	b.WriteString(`
/* --- 言語とクラスの組ごとの色（DSP-013, IMP-114。4.131.0。4.150.0 から既定の表示でも使う） ---
   言語とクラスの組ごとに、GitHub で一番多く使われている色を当てる。言語は data-lang で選び、chroma が同じ字句解析器を引く
   名前（別名と拡張子）をすべて並べる。表に無い組は上の色のまま。YAML は、Front Matter の原文にも同じ色を当てる（4.335.0） */
`)

	for _, theme := range []string{"light", "dark"} {
		app := `#app`
		if theme == "dark" {
			app = `#app[data-theme="dark"]`
		}

		for _, c := range gitHubColors {
			names, err := langNames(c.lang)
			if err != nil {
				return err
			}

			color := c.light
			if theme == "dark" {
				color = c.dark
			}

			weight := ""
			if theme == "light" && boldFamilies[c.gh] { // 太さはテーマで変わらない。Light の行は Dark でも効く
				weight = "  font-weight: bold;\n"
			}

			source := ""
			if frontMatterFormats[c.lang] {
				source = fmt.Sprintf(",\n%s .markdown-body .front-matter[data-format=\"%s\"] > .front-matter-source .%s", app, c.lang, c.class)
			}

			fmt.Fprintf(b, "\n%s .markdown-body .code-block:is(%s) .%s%s {\n  color: %s;\n%s}\n", app, names, c.class, source, color, weight)
		}
	}

	return nil
}

// langNames は、言語指定 lang で chroma が引く字句解析器と同じものを引く名前（名前・別名・"*.拡張子" の拡張子）を、
// [data-lang="…" i] の並びにして返す。MarkView の色付けも lexers.Get で引く（IMP-114）ため、同じ言語として扱える。
func langNames(lang string) (string, error) {
	lexer := lexers.Get(lang)
	if lexer == nil {
		return "", fmt.Errorf("言語 %q の字句解析器が無い（GitHub view の表）", lang)
	}

	config := lexer.Config()
	candidates := append([]string{strings.ToLower(config.Name)}, config.Aliases...)
	for _, glob := range config.Filenames {
		ext, ok := strings.CutPrefix(glob, "*.")
		if ok && !strings.ContainsAny(ext, "*?[]{}.") {
			candidates = append(candidates, ext)
		}
	}

	seen := map[string]bool{}
	var names []string
	for _, name := range candidates {
		name = strings.ToLower(name)
		if seen[name] || !simpleName(name) {
			continue
		}
		seen[name] = true
		if found := lexers.Get(name); found != nil && found.Config().Name == config.Name {
			names = append(names, `[data-lang="`+name+`" i]`)
		}
	}

	sort.Strings(names)
	return strings.Join(names, ", "), nil
}

// simpleName は、CSS の属性値にそのまま書ける名前か（英数字と - _ + だけ）。
func simpleName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '+') {
			return false
		}
	}
	return true
}
