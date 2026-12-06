package pngsave

import "errors"

// ValidKind は図の種類が保存できるもの（"mermaid" / "plantuml"）かを返す（IMP-186）。
// **kind を名前に入れる前に、必ずこれで確かめる**（境界で受け取った文字列をそのままファイル名に入れない。
// IMP-300, NFR-030）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-822 のケース 1 が赤）。
func ValidKind(kind string) bool {
	return false
}

// DefaultName は保存ダイアログの初めのファイル名を返す（IMP-186, FR-123）。
// docName は表示中の文書のファイル名（ベース名）。number は目印の番号（0 起点）。
// mermaidFile は表示中の文書が Mermaid ファイル（FR-026）か。
//
// `<文書名>-<kind>-<number+1>.png` を返し、Mermaid ファイルでは `<文書名>.png` を返す。
// 拡張子として除くのは最後の `.` から後ろだけとし、`.` で始まり他に `.` の無い名前は除かない。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-822 のケース 3〜6 が赤）。
func DefaultName(docName, kind string, number int, mermaidFile bool) string {
	return ""
}

// EnsureExt は path が .png（大文字小文字を問わない）で終わらなければ .png を足し、足したかを返す
// （IMP-186）。**パスの最後の要素だけ**を見る。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-822 のケース 7・9・10 が赤）。
func EnsureExt(path string) (string, bool) {
	return path, false
}

// Action は書き込み方（IMP-186）。
type Action int

const (
	ActionCreate  Action = iota + 1 // 新しいファイルを作る（document.Create。IMP-107）
	ActionReplace                   // 既にあるファイルを置き換える（document.Replace。IMP-107）
)

// ErrExists は、.png を足した名前のファイルが既にあることを表す（png-exists。IMP-315）。
// 足した名前は保存ダイアログの上書きの確認を通っていない（FR-123）。
var ErrExists = errors.New("file already exists")

// Plan は、保存ダイアログで選んだ名前に EnsureExt が .png を足したか（added）と、
// 足した後の名前に既に何かあるか（exists。desktop が os.Lstat で調べる）から、書き込み方を決める（IMP-186）。
//
// 何も無ければ ActionCreate。あって、足していなければ ActionReplace。あって、足していれば ErrExists。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-823 が赤）。
func Plan(added, exists bool) (Action, error) {
	return 0, nil
}
