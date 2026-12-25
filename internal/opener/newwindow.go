package opener

// newwindow.go は、いま動いている MarkView をもう 1 つ起動する（IMP-174。FR-054, NFR-035 の 5 つ目。4.186.0）。

// NewWindow は、もう 1 つ起動する MarkView に渡すもの。**ほかの引数を足す項目を作らない**（NFR-035）。
type NewWindow struct {
	Path     string // 開くファイルの絶対パス。呼び出し側が確かめたもの
	TreeRoot string // ツリールートの絶対パス。空なら渡さない
	Anchor   string // 見出し（# を除く）。空なら渡さない
	Cascade  int    // 中央からずらす段数（UI-011）。0 なら渡さない
}

// OpenNewWindow は、いま動いている MarkView の実行ファイルを、もう 1 つ起動する。
//
// **起動するものは os.Executable() の値に限る。** 引数・設定・環境変数から実行ファイルを受け取らない（NFR-035）。
//
// TODO(v1.2.0): 宣言だけのスタブ。実装で置き換える（UT-707 が赤）。
func OpenNewWindow(w NewWindow) error {
	return nil
}
