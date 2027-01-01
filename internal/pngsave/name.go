package pngsave

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
)

// ValidKind は図の種類が保存できるもの（"mermaid" / "plantuml" / "wavedrom"）かを返す（IMP-186）。
// **kind を名前に入れる前に、必ずこれで確かめる**（境界で受け取った文字列をそのままファイル名に入れない。
// IMP-300, NFR-030）。
func ValidKind(kind string) bool {
	return kind == "mermaid" || kind == "plantuml" || kind == "wavedrom"
}

// DefaultName は保存ダイアログの初めのファイル名を返す（IMP-186, FR-123）。
// docName は表示中の文書のファイル名（ベース名）。number は目印の番号（0 起点）。
// singleDiagram は表示中の文書が 1 ファイル 1 図のファイル（Mermaid ファイル FR-026・WaveDrom ファイル FR-151）か。
//
// `<文書名>-<kind>-<number+1>.png` を返し、1 ファイル 1 図のファイルでは `<文書名>.png` を返す。
// 拡張子として除くのは最後の `.` から後ろだけとし、`.` で始まり他に `.` の無い名前は除かない。
//
// 文書名はファイルシステムに実在する名前であり、ファイル名に使えない文字を含まないため、置き換えない。
// kind は呼び出し側が ValidKind で確かめてから渡す（IMP-197）。
func DefaultName(docName, kind string, number int, singleDiagram bool) string {
	base := docName
	// i が 0（`.notes`）なら除かない。-1（`README`）も除かない。
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	if singleDiagram {
		return base + ".png"
	}
	return base + "-" + kind + "-" + strconv.Itoa(number+1) + ".png"
}

// EnsureExt は path が .png（大文字小文字を問わない）で終わらなければ .png を足し、足したかを返す
// （IMP-186）。**パスの最後の要素だけ**を見る（filepath.Ext は最後の区切り文字より後ろだけを見る）。
//
// 文書の名前（`notes.md`）を選んでも `notes.md.png` になり、**文書を PNG で上書きしない**（FR-123）。
// 足したかを返すのは、足した名前のファイルが既にあれば保存しないため（Plan）。
func EnsureExt(path string) (string, bool) {
	if strings.EqualFold(filepath.Ext(path), ".png") {
		return path, false
	}
	return path + ".png", true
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
// 何も無ければ ActionCreate。あって、足していなければ ActionReplace（保存ダイアログの上書きの確認を
// 通っている）。**あって、足していれば ErrExists**（足した名前は確認を通っていない。Linux の GTK は
// 拡張子を足さない。FR-123）。判断を desktop に置かないのは、単体テストの対象にするため（UT-823）。
func Plan(added, exists bool) (Action, error) {
	switch {
	case !exists:
		return ActionCreate, nil
	case !added:
		return ActionReplace, nil
	default:
		return 0, ErrExists
	}
}
