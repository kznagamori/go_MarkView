package renderer

import (
	"bytes"
	"fmt"
	"html"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	yaml "go.yaml.in/yaml/v3"

	"github.com/kznagamori/go_MarkView/internal/applog"
)

// 本ファイルは Front Matter（MD-073）の区間を決める前処理（IMP-111, IMP-121, IMP-125。4.116.0。BUG-042）と、
// 器と原文の組み立て（renderFrontMatter。IMP-125）を持つ。表は frontmatteryaml.go / frontmattertoml.go。

// Front Matter の区切り（MD-073, IMP-125）。
const (
	yamlFence = "---"
	tomlFence = "+++"
)

// frontMatter は前処理（preprocess）が見つけた Front Matter（MD-073, IMP-125）。
type frontMatter struct {
	Format string // "yaml" | "toml"
	Text   []byte // 開きの区切りの行から閉じの区切りの行まで（区切りの行を含む。閉じの行の後ろの改行は含めない）。原文に出す
	Body   []byte // 区切りの間（開きの行の次の行の頭から、閉じの行の頭まで）。表を作るために解釈する。2 行目から始まる
	Tail   int    // 閉じの区切りの行のすぐ後ろに続く空行の数。GitHub のエラーの原文に含まれる（data-tail。BUG-199）

	// YAML だけが持つ、Body を読んだ結果（readYAML）。区間を決めるときに 1 度だけ読み、別名の判定と表の組み立てにも使う。
	root    *yaml.Node // 一番外の対応表。読めなければ nil
	yamlErr error      // 読めない理由（*fmError）
}

// preprocess は Front Matter を本文から取り除き、goldmark に渡す本文と、本文の位置を元のソースの位置へ
// 戻すために足す量（shift）と、見つけた Front Matter（無ければ nil）を返す（IMP-111, IMP-121, IMP-125）。
//
// **前処理とずれの量はこの 1 つの関数が返す。** Render・Locate・Visible の 3 か所が同じ関数を使い、
// 区間を 1 か所で求める（器・書き換えの位置・行の目印・見える文字が同じ区間を使う。IMP-121, IMP-123, IMP-129）。
//
// **YAML（`---`）も TOML（`+++`）も、文字列として取り除き、goldmark に渡さない**（4.116.0。BUG-042）。
// goldmark-meta は使わない——`-` だけでできた行をすべて区切りとみなし、YAML を読めないと行を本文に
// 残した。区切りの規則は isFence。**閉じの区切りが無ければ Front Matter とせず、本文として描く**
// （MD-073。1 行目の水平線や書きかけの文書を消さない。GitHub とも同じ）。そのときのずれは 0。
// v1.2.0-rc.4 までの「先頭に空行を足して goldmark-meta に読ませない」処理は要らない。
//
// **YAML は、一番外が対応表（キーと値）のものだけを Front Matter とする**（MD-073。4.242.0。BUG-171。GitHub と同じ）。文字だけ・
// リスト・空・注釈だけのものは、`---` を水平線として書いた文書なので、本文として描く（README の題が消えていた）。
//
// Front Matter の行は、YAML や TOML として読めなくても本文に出さない（MD-073）。
func preprocess(source []byte) (body []byte, shift int, fm *frontMatter) {
	for _, f := range [...]struct{ fence, format string }{{yamlFence, "yaml"}, {tomlFence, "toml"}} {
		if fm, rest, ok := cutFrontMatter(source, f.fence, f.format); ok {
			if f.format == "yaml" {
				fm.root, fm.yamlErr = readYAML(fm.Body)
				if fm.yamlErr == nil && (fm.root == nil || fm.root.Kind != yaml.MappingNode) {
					break
				}
			}
			// rest は source の末尾の部分スライスである。
			return rest, len(source) - len(rest), fm
		}
	}
	return source, 0, nil
}

// cutFrontMatter は、1 行目が fence の区切りで、その後に同じ区切りの閉じがあれば、Front Matter と、
// 閉じの行の後ろの本文を返す。どちらかが無ければ ok は偽。
func cutFrontMatter(source []byte, fence, format string) (fm *frontMatter, rest []byte, ok bool) {
	first, _, hasNewline := bytes.Cut(source, []byte("\n"))
	if !hasNewline || !isFence(first, fence) {
		return nil, nil, false
	}

	// 閉じは、開きの行の後で最初の、同じ区切りだけの行（MD-073）。
	bodyStart := len(first) + 1
	for offset := bodyStart; offset < len(source); {
		line, next := source[offset:], len(source)
		if end := bytes.IndexByte(source[offset:], '\n'); end >= 0 {
			line, next = source[offset:offset+end], offset+end+1
		}
		if isFence(line, fence) {
			return &frontMatter{
				Format: format,
				Text:   source[:offset+len(line)],
				Body:   source[bodyStart:offset],
				Tail:   countBlankLines(source[next:]),
			}, source[next:], true
		}
		offset = next
	}
	return nil, nil, false
}

// isFence は line が区切り fence だけの行かを返す（MD-073, IMP-125）。
//
// **区切りの後ろの空白とタブは許す**（開きも閉じも同じ規則。BUG-042 の (d)。Claude の案）。
// **行頭の空白・区切りの文字の数の違い（`----` / `++++`）・`...` は区切りとしない**（BUG-042 の (b)(c)）。
// YAML と TOML の見分けを 1 つの判定にし、片方だけの誤りを起こさない（UT-211 のケース 15）。
func isFence(line []byte, fence string) bool {
	return string(bytes.TrimRight(line, " \t")) == fence
}

// renderFrontMatter は Front Matter の器の HTML を返す（サニタイズの前。IMP-125）。fm が nil か、鍵が空なら
// 空（鍵が空なのはテストだけ。目印と同じ。IMP-120）。
//
// **Go は表と原文の両方を出し、フロントエンドが hidden で 1 つだけ見せる**（IMP-268）。Go の出力には hidden を
// 付けない（サニタイズが許さない。IMP-116）。器は構文木に入れず、Render が goldmark の出力の前に置いてから
// まとめてサニタイズに通す（迂回経路を作らない。AR-031。構文木の子の並びを変えず、walkRefs・Locate・Visible に
// 影響しない）。表は GFM の表ではないため table / cell の目印を付けない（FR-029）。
//
//   - 器: data-ref="<鍵>:frontmatter"・data-format（yaml / toml）・data-line="<鍵>:1"（開きの区切りの行。IMP-129）
//   - 読めないとき（上限を超えたときを含む）: 器に data-error="<行>"（分からなければ空文字）を付け、表を出さない。
//     **理由の文言は Go が書かない**（フロントエンドが strings.js から作る。IMP-268, IMP-290）
//   - 中身が無いとき: 表を出さない（data-error も付けない）。原文は書かれたとおり
//   - 原文: Text を chroma で色付けする（各行が span.line。行番号に使う）。**div.code-block で包まない**
//     （コピー・編集のボタンとコードブロックの目印の対象にしない。FR-060, UI-057）
//
// **組み立ての中で起きたパニックは、ここで recover し、読めないとして器を出す**（Front Matter が壊れている
// だけで本文まで状態画面にしない。FR-111）。
//
// **`GitHub view` のためのもの**（4.160.0。BUG-092）: 別名を使った YAML には器に data-alias="1" を付け（表を組めない
// ものにも。data-error と並ぶ。4.161.0）、TOML には原文を
// 本文として描いた div.front-matter-body を器の末尾に置く（frontmattergh.go）。二重引用符の中に `\'` のある YAML には、GitHub が
// エラーに書く位置を data-escape で付ける（frontmatterescape.go。4.259.0。BUG-187）。読めない YAML には、GitHub がエラーに書く原因の語を
// data-problem で付ける（frontmatterproblem.go。4.282.0。BUG-207）。GitHub がエラーと原文で出す YAML（読めないものを含む）
// には、原文の後ろに足す空行の数を data-tail で付ける（tailLines。4.273.0。BUG-199）。見せるかはフロントエンドが決める。
func renderFrontMatter(fm *frontMatter, refKey string, body goldmark.Markdown) []byte {
	if fm == nil || refKey == "" {
		return nil
	}

	// 別名の判定は木を広げずに読むので、上限を超える入力でも止まらない
	alias := yamlHasAlias(fm.root)
	// GitHub の読み手だけが断るエスケープ（4.259.0。BUG-187）。YAML だけ（TOML の root は無い）
	escape := yamlQuoteEscape(fm.Body, fm.root)
	table, err := frontMatterTable(fm, refKey, alias || escape != "")

	var b bytes.Buffer
	fmt.Fprintf(&b, `<div class="front-matter" data-ref="%s:frontmatter" data-format="%s" data-line="%s:1"`, refKey, fm.Format, refKey)
	if fe, ok := err.(*fmError); ok {
		fmt.Fprintf(&b, ` data-error="%s"`, fe.line)
		if fe.problem != "" {
			fmt.Fprintf(&b, ` data-problem="%s"`, html.EscapeString(fe.problem))
		}
		alias = alias || fe.alias
	}
	// 表を組めない（上限で読めない）ものにも付ける（4.161.0。レビューの指摘 K33）——GitHub は最初の別名で拒むので、
	// 表を組めるかに関わらず別名のエラーになる
	if alias {
		b.WriteString(` data-alias="1"`)
	}
	if escape != "" {
		fmt.Fprintf(&b, ` data-escape="%s"`, escape)
	}
	if n := tailLines(fm); n > 0 && (alias || escape != "" || err != nil) {
		fmt.Fprintf(&b, ` data-tail="%d"`, n)
	}
	b.WriteString(">")
	if err == nil && table != nil {
		b.WriteString(`<div class="front-matter-table">`)
		b.Write(table)
		b.WriteString("</div>")
	}
	b.WriteString(`<div class="front-matter-source">`)
	b.Write(highlightFrontMatter(fm))
	b.WriteString("</div>")
	b.Write(frontMatterBody(body, fm, refKey))
	b.WriteString("</div>\n")
	return b.Bytes()
}

// frontMatterBody は renderFrontMatterBody をパニックから守って呼ぶ（FR-111。パニックしたら本文の部分を出さない）。
func frontMatterBody(md goldmark.Markdown, fm *frontMatter, refKey string) (out []byte) {
	defer func() {
		if v := recover(); v != nil {
			applog.Recovered("renderer.frontMatterBody", v)
			out = nil
		}
	}()
	return markGitHubOnlyMath(renderFrontMatterBody(md, fm), refKey)
}

// frontMatterTable は表を組み立てる。パニックは読めないとして返す（FR-111）。
//
// 値の裸の URL はリンクにする（GitHub と同じ。IMP-138）。数式にするのは `GitHub view` の間だけなので、目印を付けるのは、その間に見せる
// 表だけとする（TOML は本文の部分、GitHub が断るもの（rejected。別名と `\'`）は原文を見せる。BUG-158, BUG-187）。
func frontMatterTable(fm *frontMatter, refKey string, rejected bool) (table []byte, err error) {
	defer func() {
		if v := recover(); v != nil {
			applog.Recovered("renderer.frontMatterTable", v)
			table, err = nil, &fmError{}
		}
	}()
	if fm.Format == "toml" {
		table, err = tomlTable(fm.Body, refKey)
	} else {
		table, err = yamlTable(fm, refKey)
	}
	if err != nil || table == nil {
		return nil, err
	}
	table = linkHTMLText(table, refKey)
	if fm.Format == "yaml" && !rejected {
		table = markGitHubOnlyMath(table, refKey)
	}
	return table, nil
}

// highlightFrontMatter は原文（区切りの行を含む）を chroma の yaml / toml の字句解析器で色付けする（IMP-125）。
// IMP-114 と同じくクラスで色を付け（WithClasses(true)。style を出さない）、行番号を付けない。各行は chroma が
// span.line / span.cl で包む。
//
// **色付けの中で起きたパニックも、ここで recover する**（IMP-125。4.123.0。P40 の独立したレビュー）——Front Matter の
// 組み立ての中のパニックで本文まで状態画面にしない（FR-111）。パニックしたときと字句解析に失敗したときは
// （どちらも起きない見込み）と、色付けに時間のかかりすぎる YAML（slowToHighlight。4.256.0）は、同じ形で色を付けずに書く（writeTextLines。IMP-115 の行の包み）。
func highlightFrontMatter(fm *frontMatter) (out []byte) {
	defer func() {
		if v := recover(); v != nil {
			applog.Recovered("renderer.highlightFrontMatter", v)
			out = plainFrontMatter(fm)
		}
	}()

	if fm.Format == "yaml" && slowYAML(fm.Text) {
		return plainFrontMatter(fm)
	}
	lexer := lexers.Get(fm.Format)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	var b bytes.Buffer
	it, err := chroma.Coalesce(lexer).Tokenise(nil, string(fm.Text))
	if err == nil {
		f := chromahtml.New(chromahtml.WithClasses(true), chromahtml.WithLineNumbers(false))
		if err = f.Format(&b, styles.Fallback, it); err == nil {
			return b.Bytes()
		}
	}
	return plainFrontMatter(fm)
}

// plainFrontMatter は原文を色を付けずに、chroma と同じ形（pre.chroma の中の span.line > span.cl）で書く。
func plainFrontMatter(fm *frontMatter) []byte {
	var b bytes.Buffer
	b.WriteString(`<pre class="chroma"><code>`)
	writeTextLines(&b, fm.Text)
	b.WriteString("</code></pre>")
	return b.Bytes()
}
