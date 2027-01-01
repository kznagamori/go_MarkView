package renderer

import (
	"bytes"
	"errors"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	yaml "go.yaml.in/yaml/v3"

	"github.com/kznagamori/go_MarkView/internal/applog"
)

// 本ファイルは Front Matter の表を組み立てる（IMP-125。4.116.0）。YAML は go.yaml.in/yaml/v3 の Node で読み、
// TOML（frontmattertoml.go）も同じ Node の形に組み立ててから、ここの fmTable で表にする（表の形・深さと
// セルの数え方・行番号の付け方を 1 か所にする）。

// 表の上限（MD-073, IMP-125。4.117.0）。超えたら表を作らず読めないとする（行は空文字）。
const (
	fmMaxDepth = 32    // 入れ子の深さ。一番外のノードを 1 と数え、対応表かリストに入るたびに 1 足す
	fmMaxCells = 10000 // 表に出す th と td の数（入れ子の表の中も数える）
)

// errFMLimit は上限を超えたこと（自分を指す合成を含む）を表す。読めないとし、行は空文字にする。
var errFMLimit = errors.New("front matter exceeds the limits")

// fmError は Front Matter を表にできないこと（読めない・上限を超えた）を表す。line は器の data-error の値
// （ファイルの行。分からなければ空文字。IMP-125）。problem と alias は、読めない YAML に GitHub が書くもの（yamlProblem。4.282.0）。
type fmError struct {
	line    string
	problem string // 原因の語。器の data-problem の値。無ければ空文字
	alias   bool   // 錨の無い別名か。器に data-alias を付ける
}

func (e *fmError) Error() string { return "front matter cannot be read (line " + e.line + ")" }

// yamlLinePattern は go.yaml.in/yaml/v3 の誤りの文言から行を取る（"yaml: line 2: …"）。
var yamlLinePattern = regexp.MustCompile(`\bline ([0-9]+)\b`)

// yamlEndPattern は YAML の終わりの印（`...`）の行の頭。**行の頭にあり、後ろが空白・タブ・行の終わりのものだけ**である——字下げした
// `...` は値の一部、`...x` は普通の文字（yaml.v3 と同じ見分け方）。
var yamlEndPattern = regexp.MustCompile(`(?m)^\.\.\.(?:[ \t]|$)`)

// readYAML は YAML の Front Matter の中身を読み、一番外のノードを返す（IMP-125）。空白と注釈だけなら nil。
//
// **go.yaml.in/yaml/v3 の yaml.Unmarshal(Body, &node) だけで読む**（AR-032。v3 で読めなければ読めないとする）。
// 値の型・引用符の有無・キーの行を Node から取る。読めないときの行は、v3 の誤りの line（区切りの間の 1 起点）に
// 開きの区切りの 1 行を足したファイルの行（v3 は崩れた行の手前を報告しうる。フロントエンドが near を付ける）。
// **v3 の行（誤りの line とキーの Node.Line）は LF の行に直してから使う**（yamlLines。4.123.0）。
//
// **終わりの印（`...`）より後ろは、yaml.v3 に渡さない**（4.255.0。BUG-183）。v3 は 1 つ目の文書だけを返すが、印の先まで読み進めて、
// そこでの誤りを返す。印の後ろは YAML とは限らない（pandoc の文書では本文になる）ので、読める Front Matter まで読めないとしていた。
//
// パニックは読めないとして返す（FR-111。区間を決める所から呼ぶので、文書ごと状態画面にしない）。
func readYAML(body []byte) (root *yaml.Node, err error) {
	defer func() {
		if v := recover(); v != nil {
			applog.Recovered("renderer.readYAML", v)
			root, err = nil, &fmError{}
		}
	}()

	if m := yamlEndPattern.FindIndex(body); m != nil {
		body = body[:m[0]]
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		line := ""
		if m := yamlLinePattern.FindStringSubmatch(err.Error()); m != nil {
			if n, convErr := strconv.Atoi(m[1]); convErr == nil {
				line = strconv.Itoa(newYAMLLines(body).line(n) + 1)
			}
		}
		problem, alias := yamlProblem(err)
		return nil, &fmError{line: line, problem: problem, alias: alias}
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	return doc.Content[0], nil
}

// yamlTable は YAML の Front Matter の表（table 要素）を返す（IMP-125）。中身が無ければ（`{}`）nil（表を出さない）。
func yamlTable(fm *frontMatter, refKey string) ([]byte, error) {
	if fm.yamlErr != nil {
		return nil, fm.yamlErr
	}
	t := newFMTable(refKey)
	t.lines = newYAMLLines(fm.Body)
	return t.build(fm.root)
}

// yamlLines は go.yaml.in/yaml/v3 の行を、区切りの間の LF の行に直す（IMP-125, IMP-129。4.123.0）。
//
// **yaml.v3 は LF のほかに U+0085（NEL）・U+2028（LS）・U+2029（PS）も改行と数える**が、行番号（IMP-129）は
// LF だけを数える（正規化後のテキスト）。直さないと、値の中に LS などがあるとき、後ろのキーの行番号と読めない
// ときの行が 1 つずつずれる（UT-228 のケース 18。P40 の独立したレビュー）。3 つのどれも無ければ nil（直さない）。
type yamlLines struct {
	starts []int     // yaml.v3 の各行の頭の位置
	lf     lineIndex // LF の各行の頭の位置
}

func newYAMLLines(body []byte) *yamlLines {
	if !bytes.Contains(body, []byte("\u0085")) && !bytes.Contains(body, []byte("\u2028")) && !bytes.Contains(body, []byte("\u2029")) {
		return nil
	}
	y := &yamlLines{starts: []int{0}, lf: newLineIndex(body)}
	for i := 0; i < len(body); {
		r, size := utf8.DecodeRune(body[i:])
		i += size
		switch r {
		case '\n', '\u0085', '\u2028', '\u2029':
			y.starts = append(y.starts, i)
		}
	}
	return y
}

// line は yaml.v3 の行 n（1 起点）を LF の行（1 起点）に直す。直さないとき（nil）と範囲の外は n のまま。
func (y *yamlLines) line(n int) int {
	if y == nil || n < 1 || n > len(y.starts) {
		return n
	}
	return y.lf.Line(y.starts[n-1])
}

// fmTable は Front Matter の表の HTML を組み立てる（IMP-125）。
//
// 表の形は MD-073 の表（いまの GitHub の描き方）: 一番外の対応表は縦の表（1 キー 1 行。行に行番号の目印）、
// 入れ子の対応表は横の表、リストは見出しの無い 1 行の表。
// **Node を自分で辿るので、yaml.v3 の Unmarshal が持つ別名の抑えは効かない**——深さとセルの数を数え、
// 上限を超えた時点で組み立てを打ち切る（別名を広げきってから数えない。UT-228 のケース 16）。
type fmTable struct {
	buf     bytes.Buffer
	refKey  string
	lines   *yamlLines // YAML の行を LF の行に直す（TOML と、直さなくてよい YAML では nil）
	cells   int
	entries map[*yaml.Node][]fmEntry // 対応表ごとの、合成を広げた後の項目（何度も広げない）
	merging map[*yaml.Node]bool      // 合成を広げている途中の対応表（自分を指す合成で止まるため）
}

// fmEntry は対応表の 1 項目（合成で足したものを含む）。line は行番号に使うキーの行（区切りの間の 1 起点。
// 合成で足したキーは << の行）。
type fmEntry struct {
	key, value *yaml.Node
	line       int
}

func newFMTable(refKey string) *fmTable {
	return &fmTable{refKey: refKey, entries: map[*yaml.Node][]fmEntry{}, merging: map[*yaml.Node]bool{}}
}

// build は一番外の対応表から表を組み立てる。項目が無ければ nil を返す（YAML の一番外が対応表でないものは、preprocess が本文に
// している。TOML の一番外はいつも対応表）。
func (t *fmTable) build(root *yaml.Node) ([]byte, error) {
	if err := t.vertical(root); err != nil {
		if errors.Is(err, errFMLimit) {
			return nil, &fmError{}
		}
		return nil, err
	}
	if t.buf.Len() == 0 {
		return nil, nil
	}
	return t.buf.Bytes(), nil
}

// vertical は一番外の対応表を縦の表にする（深さ 1）。各行の tr に、キーの行の行番号の目印を付ける
// （開きの区切りの 1 行を足したファイルの行。IMP-129）。入れ子の表には付けない。
func (t *fmTable) vertical(m *yaml.Node) error {
	es, err := t.mappingEntries(m)
	if err != nil || len(es) == 0 {
		return err
	}
	t.buf.WriteString("<table><tbody>")
	for _, e := range es {
		if err := t.cell(); err != nil {
			return err
		}
		if err := t.cell(); err != nil {
			return err
		}
		t.buf.WriteString(`<tr data-line="` + t.refKey + ":" + strconv.Itoa(t.lines.line(e.line)+1) + `"><th>`)
		t.buf.WriteString(html.EscapeString(yamlKey(e.key)))
		t.buf.WriteString("</th><td>")
		if err := t.value(e.value, 2); err != nil {
			return err
		}
		t.buf.WriteString("</td></tr>")
	}
	t.buf.WriteString("</tbody></table>")
	return nil
}

// value はセルの中身を書く。n は深さ depth に置かれた値（別名は、別名の位置に先のノードを置いたものとして
// その位置から数える。自分を指す別名は、広げるたびに深くなる）。
func (t *fmTable) value(n *yaml.Node, depth int) error {
	n = resolveAlias(n)
	switch n.Kind {
	case yaml.ScalarNode:
		t.buf.WriteString(html.EscapeString(yamlScalar(n)))
		return nil
	case yaml.MappingNode:
		if depth > fmMaxDepth {
			return errFMLimit
		}
		return t.horizontal(n, depth)
	case yaml.SequenceNode:
		if depth > fmMaxDepth {
			return errFMLimit
		}
		if len(n.Content) == 0 {
			return nil
		}
		return t.row(n, depth)
	}
	return nil
}

// horizontal は入れ子の対応表を横の表にする（キーを見出しの 1 行に、値をその下の 1 行に並べる）。
func (t *fmTable) horizontal(m *yaml.Node, depth int) error {
	es, err := t.mappingEntries(m)
	if err != nil || len(es) == 0 {
		return err
	}
	t.buf.WriteString("<table><thead><tr>")
	for _, e := range es {
		if err := t.cell(); err != nil {
			return err
		}
		t.buf.WriteString("<th>" + html.EscapeString(yamlKey(e.key)) + "</th>")
	}
	t.buf.WriteString("</tr></thead><tbody><tr>")
	for _, e := range es {
		if err := t.cell(); err != nil {
			return err
		}
		t.buf.WriteString("<td>")
		if err := t.value(e.value, depth+1); err != nil {
			return err
		}
		t.buf.WriteString("</td>")
	}
	t.buf.WriteString("</tr></tbody></table>")
	return nil
}

// row はリストを見出しの無い 1 行の表にする（リストの中の対応表は、セルの中の横の表）。
func (t *fmTable) row(s *yaml.Node, depth int) error {
	t.buf.WriteString("<table><tbody><tr>")
	for _, item := range s.Content {
		if err := t.cell(); err != nil {
			return err
		}
		t.buf.WriteString("<td>")
		if err := t.value(item, depth+1); err != nil {
			return err
		}
		t.buf.WriteString("</td>")
	}
	t.buf.WriteString("</tr></tbody></table>")
	return nil
}

// cell はセルを 1 つ数え、上限を超えたら errFMLimit を返す。
func (t *fmTable) cell() error {
	t.cells++
	if t.cells > fmMaxCells {
		return errFMLimit
	}
	return nil
}

// mappingEntries は対応表の項目を、別名の合成（`<<: *base`。キーの Tag が !!merge）を広げて返す（IMP-125）。
//
// 合成は、先の対応表（列なら先頭から順に）のキーのうち、その対応表に無いものを `<<` の位置に足す（YAML 1.1 の
// 合成の意味。位置は Claude の案）。合成で足したキーの行は `<<` の行。先の対応表がさらに合成を持てば、それも
// 広げた後の項目を使う。**同じ対応表は 1 度しか広げない**（別名で何度も参照されても）。自分を指す合成は
// 上限を超えたものとして扱う。合成の値が対応表でなければ、ふつうの項目（キー `<<`）として出す。
func (t *fmTable) mappingEntries(m *yaml.Node) ([]fmEntry, error) {
	if es, ok := t.entries[m]; ok {
		return es, nil
	}
	if t.merging[m] {
		return nil, errFMLimit
	}
	t.merging[m] = true
	defer delete(t.merging, m)

	own := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if k := m.Content[i]; !isMergeKey(k) {
			own[yamlKey(k)] = true
		}
	}
	added := map[string]bool{}
	var out []fmEntry
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		sources := mergeSources(k, v)
		if sources == nil {
			out = append(out, fmEntry{key: k, value: v, line: k.Line})
			continue
		}
		for _, src := range sources {
			es, err := t.mappingEntries(src)
			if err != nil {
				return nil, err
			}
			for _, e := range es {
				name := yamlKey(e.key)
				if own[name] || added[name] {
					continue
				}
				added[name] = true
				out = append(out, fmEntry{key: e.key, value: e.value, line: k.Line})
			}
		}
	}
	t.entries[m] = out
	return out, nil
}

// isMergeKey はキーが合成（`<<`。Tag が !!merge）かを返す。
func isMergeKey(k *yaml.Node) bool {
	return k.Kind == yaml.ScalarNode && k.ShortTag() == "!!merge"
}

// mergeSources は合成のキー k と値 v から、合成する対応表を順に返す。合成でないか、値が対応表
// （の別名）か対応表の列でなければ nil。
func mergeSources(k, v *yaml.Node) []*yaml.Node {
	if !isMergeKey(k) {
		return nil
	}
	v = resolveAlias(v)
	switch v.Kind {
	case yaml.MappingNode:
		return []*yaml.Node{v}
	case yaml.SequenceNode:
		var out []*yaml.Node
		for _, item := range v.Content {
			item = resolveAlias(item)
			if item.Kind != yaml.MappingNode {
				return nil
			}
			out = append(out, item)
		}
		return out
	}
	return nil
}

// resolveAlias は別名なら先のノードを返す（先が無ければ空の文字）。
func resolveAlias(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		if n.Alias == nil {
			return &yaml.Node{Kind: yaml.ScalarNode}
		}
		return n.Alias
	}
	return n
}

// yamlKey はキーのセルの文字を返す。キーが文字でなければ（リストや対応表をキーにしたもの）その Value
// （無ければ空文字）を出す（Claude の案。IMP-125）。キーは書かれたまま出し、値の書き直しを当てない。
func yamlKey(k *yaml.Node) string {
	return resolveAlias(k).Value
}

// yamlTimestamp は Psych（Ruby の YAML）の日時の正規表現のうち、`Z` か時差を持つもの（IMP-125 の値の規則 1）。
var yamlTimestamp = regexp.MustCompile(`^(-?[0-9]{4})-([0-9]{1,2})-([0-9]{1,2})(?:[Tt]|\s+)([0-9]{1,2}):([0-9]{2}):([0-9]{2})(?:\.[0-9]*)?\s*(?:(Z)|([-+])([0-9]{1,2}):?([0-9]{2})?)$`)

// yamlScalar は値のセルの文字を返す（MD-073 の値の書き方。IMP-125）。
//
// **引用符の無い値（Style が 0）だけを書き直す**: 時差の付いた日時は `YYYY-MM-DD HH:MM:SS ±HHMM`（`Z` は `UTC`。
// 書かれた時差のまま。時刻を UTC に直さない）、真偽値は true / false、null / ~ / 空は空のセル。それ以外
// （時差の無い日時・日付だけ・数・文字）は書かれたまま。**yaml.v3 の Tag では見分けない**——時差の前に空白の
// ある日時を v3 は !!str と読み、yes / no を YAML 1.2 の読み方で文字と読む（UT-228 のケース 9・11）。
// 引用符の付いた値・複数行の値・タグの付いた値は、いつも Value のまま。
func yamlScalar(n *yaml.Node) string {
	v := n.Value
	if n.Style != 0 {
		return v
	}
	switch strings.ToLower(v) {
	case "", "~", "null":
		return ""
	case "true", "yes", "on":
		return "true"
	case "false", "no", "off":
		return "false"
	}
	if m := yamlTimestamp.FindStringSubmatch(v); m != nil {
		date := m[1] + "-" + pad2(m[2]) + "-" + pad2(m[3]) + " " + pad2(m[4]) + ":" + m[5] + ":" + m[6]
		if m[7] == "Z" {
			return date + " UTC"
		}
		return date + " " + m[8] + pad2(m[9]) + pad2(m[10])
	}
	return v
}

// pad2 は数字の並びを 2 桁にそろえる（空なら 00）。
func pad2(s string) string {
	for len(s) < 2 {
		s = "0" + s
	}
	return s
}
