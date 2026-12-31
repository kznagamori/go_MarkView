package session

// DropPaths は、ドロップで届いたパスから、空のものを除いて返す（FR-011, IMP-313。4.339.0。BUG-248）。
// 渡した一覧は書き換えない。順も変えない（先頭の開けるファイルを採るため）。
//
// **Linux の Wails v2.15.0 は、ファイルでないもの（data: や https: の URI）が落とされると、空の文字列を 1 つのパスとして
// 渡す。** 図の画像をマウスでなぞり、窓の中で離すだけで届く。
func DropPaths(paths []string) []string {
	var kept []string
	for _, p := range paths {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return kept
}
