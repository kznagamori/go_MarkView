package renderer

import (
	"errors"
	"strconv"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	yaml "go.yaml.in/yaml/v3"
)

// tomlTable は TOML の Front Matter の表（table 要素）を返す（IMP-125。4.116.0）。中身が無ければ nil。
//
// 順（IMP-125。4.123.0 で改めた。利用者の判断）:
//  1. **先に unstable.Parser で組み立て、表にしてみる。入れ子の深さ 32 かセル 10,000 の上限を超えたら、
//     toml.Unmarshal を呼ばずに読めないとする**（行は空文字）。構文の誤りで途中までしか組み立てられなかった
//     ときも、そこまでで上限を超えていれば同じ。go-toml v2.4.3 の toml.Unmarshal はキーの数のおよそ 2 乗の
//     時間がかかり（5,000 個で 45 ms、50,000 個で 4.2 秒）、先に呼ぶとキーの多い Front Matter で止まる
//     （UT-229 のケース 14。4.120.0〜4.122.0 は先に toml.Unmarshal で確かめていた）
//  2. **上限の内なら、同じモジュールの toml.Unmarshal で読めるかを確かめ、読めたときだけ表を出す**——unstable の
//     構文解析器は構文しか見ず、同じキーを 2 度書く・表を 2 度定義するなどを誤りにしない（UT-229 のケース 10）。
//     読めないときの行は toml.Unmarshal の *toml.DecodeError の Position() の行に開きの区切りの 1 行を足した
//     ファイルの行。DecodeError でなければ空文字（重複キーの誤りには、そのまま返す経路がある）。unstable の誤り
//     からは取らない。TOML は崩れた行を報告するため near を付けない（UI-057）
//
// 組み立てた木は yaml.Node の形にし、YAML と同じ fmTable で表にする（表の形・上限・行番号を 1 か所に）。
// **値は書かれた形で出す**（MD-073）: 整数・小数・真偽値・日時は値のノードの Data（入力の生のバイト列）、
// 文字列は引用符を外してエスケープを解いた中身（Data）。どちらも引用符の付いた文字として置き、YAML の値の
// 書き直し（日時・真偽値・空）を当てない（UT-229 のケース 7）。
//
// **unstable パッケージは互換を約束しない**ため、go.mod で版を固定する（v2.4.3。IMP-010, AR-032）。
func tomlTable(body []byte, refKey string) ([]byte, error) {
	// 1. 組み立てて表にしてみる。上限を超えたら（fmError）、toml.Unmarshal を呼ばずに読めないとする。
	root, parseErr := newTOMLTree(body).build()
	table, err := newFMTable(refKey).build(root)
	if err != nil {
		return nil, err
	}

	// 2. 上限の内なら toml.Unmarshal で読めるかを確かめる。
	var check map[string]any
	if err := toml.Unmarshal(body, &check); err != nil {
		var de *toml.DecodeError
		if errors.As(err, &de) {
			row, _ := de.Position()
			return nil, &fmError{line: strconv.Itoa(row + 1)}
		}
		return nil, &fmError{}
	}
	if parseErr != nil {
		return nil, &fmError{} // unstable で読めず、toml.Unmarshal では読めた（起きない見込み）
	}
	// 区切りの間が空白と注釈だけなら table は nil（MD-073 の「中身の無い Front Matter」）。
	return table, nil
}

// tomlTree は TOML の式をファイルの順に受け取り、一番外のキーの順と入れ子の形を組み立てる（IMP-125）。
// 点で区切ったキーとインラインの表は入れ子の対応表、配列はリスト、表の配列は対応表のリスト（MD-073）。
type tomlTree struct {
	p     unstable.Parser
	lines lineIndex // 区切りの間の各行の頭の位置（一番外のキーの行。IMP-125, IMP-129）
	root  *yaml.Node
	keys  map[*yaml.Node]map[string]*yaml.Node // 対応表ごとの、キーから値のノード
}

func newTOMLTree(body []byte) *tomlTree {
	tr := &tomlTree{lines: newLineIndex(body), root: &yaml.Node{Kind: yaml.MappingNode}, keys: map[*yaml.Node]map[string]*yaml.Node{}}
	tr.p.Reset(body)
	return tr
}

// build は式をファイルの順に組み立てる。構文の誤りがあれば、そこまで組み立てた木と誤りを返す（上限を先に
// 見るため。tomlTable）。
func (tr *tomlTree) build() (*yaml.Node, error) {
	current := tr.root
	for tr.p.NextExpression() {
		e := tr.p.Expression()
		switch e.Kind {
		case unstable.KeyValue:
			tr.assign(current, e)
		case unstable.Table:
			current = tr.descendAll(tr.root, e.Key())
		case unstable.ArrayTable:
			current = tr.appendTable(e.Key())
		}
	}
	return tr.root, tr.p.Error()
}

// assign はキーと値の式（kv）を表 m に置く。点で区切ったキーは入れ子の対応表を辿る（無ければ作る）。
func (tr *tomlTree) assign(m *yaml.Node, kv *unstable.Node) {
	it := kv.Key()
	var parts []*unstable.Node
	for it.Next() {
		parts = append(parts, it.Node())
	}
	if len(parts) == 0 {
		return
	}
	for _, part := range parts[:len(parts)-1] {
		m = tr.child(m, part)
	}
	tr.set(m, parts[len(parts)-1], tr.value(kv.Value()))
}

// descendAll は [a.b] の見出しのキーを辿り、最後の対応表を返す。
func (tr *tomlTree) descendAll(m *yaml.Node, it unstable.Iterator) *yaml.Node {
	for it.Next() {
		m = tr.child(m, it.Node())
	}
	return m
}

// appendTable は [[a.b]] の見出しで、b の表の配列に新しい対応表を足して返す。
func (tr *tomlTree) appendTable(it unstable.Iterator) *yaml.Node {
	var parts []*unstable.Node
	for it.Next() {
		parts = append(parts, it.Node())
	}
	m := tr.root
	for _, part := range parts[:len(parts)-1] {
		m = tr.child(m, part)
	}
	last := parts[len(parts)-1]
	seq := tr.keys[m][string(last.Data)]
	if seq == nil || seq.Kind != yaml.SequenceNode {
		seq = &yaml.Node{Kind: yaml.SequenceNode}
		tr.set(m, last, seq)
	}
	item := &yaml.Node{Kind: yaml.MappingNode}
	seq.Content = append(seq.Content, item)
	return item
}

// child は対応表 m のキー part の対応表を返す（無ければ作る。表の配列なら最後の項目）。
func (tr *tomlTree) child(m *yaml.Node, part *unstable.Node) *yaml.Node {
	v := tr.keys[m][string(part.Data)]
	switch {
	case v == nil:
		v = &yaml.Node{Kind: yaml.MappingNode}
		tr.set(m, part, v)
	case v.Kind == yaml.SequenceNode && len(v.Content) > 0:
		v = v.Content[len(v.Content)-1]
	}
	return v
}

// set は対応表 m にキー part の値 v を置く。**行は一番外のキーだけに付ける**: そのキーが最初に現れた式の
// キーのノードの Raw の頭（Raw.Offset）を、区切りの間の行の索引で行に直す（区切りの間の 1 起点。fmTable が
// 開きの区切りの 1 行を足す。IMP-125）。
// **Parser.Shape は使わない**——go-toml v2.4.3 の Shape は呼ぶたびに入力の先頭から改行を数え、キーの数 × 大きさの
// 時間がかかる（キー 50,000 個で 28 秒。UT-229 のケース 14。4.123.0）。
// **Parser.Range(Data) も使わない**——エスケープを含む引用符付きのキーの Data は新しく確保され、入力を指さず
// panic する（UT-229 のケース 9）。キーのノードの Raw はいつも入力を指す。
func (tr *tomlTree) set(m *yaml.Node, part *unstable.Node, v *yaml.Node) {
	name := string(part.Data)
	if tr.keys[m] == nil {
		tr.keys[m] = map[string]*yaml.Node{}
	}
	if _, ok := tr.keys[m][name]; ok {
		// toml.Unmarshal で読めたものだけが来るため、同じキーを 2 度置くことはない。念のため上書きしない。
		return
	}
	tr.keys[m][name] = v
	// Tag を !!str にする（キーの名前が `<<` でも、YAML の合成として扱わない）。
	key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}
	if m == tr.root {
		key.Line = tr.lines.Line(int(part.Raw.Offset))
	}
	m.Content = append(m.Content, key, v)
}

// value は値のノードを yaml.Node にする。
func (tr *tomlTree) value(n *unstable.Node) *yaml.Node {
	switch n.Kind {
	case unstable.Array:
		seq := &yaml.Node{Kind: yaml.SequenceNode}
		it := n.Children()
		for it.Next() {
			seq.Content = append(seq.Content, tr.value(it.Node()))
		}
		return seq
	case unstable.InlineTable:
		m := &yaml.Node{Kind: yaml.MappingNode}
		it := n.Children()
		for it.Next() {
			if kv := it.Node(); kv.Kind == unstable.KeyValue {
				tr.assign(m, kv)
			}
		}
		return m
	default:
		// 文字列は解いた中身、それ以外は入力の生のバイト列（どちらも Data）。引用符の付いた文字として置き、
		// YAML の値の書き直しを当てない。
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.DoubleQuotedStyle, Value: string(n.Data)}
	}
}
