package renderer

// commentblocks.go は、文書の一番外側に単独で置かれた注釈の位置（IMP-139。FR-160, MD-093）を持つ。
//
// **形（MD-093）が合うかはここで見ない**（中身の読み方は document の ParseComments）。Render と Locate は、同じ関数で
// これを求める（IMP-121 の「2 か所に書かない」）。
//
// TODO(v1.2.0): 型の宣言だけ。求める関数は実装で足す（UT-233 が赤）。

// CommentBlock は、文書の一番外側に単独で置かれた注釈のブロック 1 つ（IMP-139。4.170.0）。
type CommentBlock struct {
	Span      Span // 行の頭から、行末の改行の手前まで（正規化後のテキストの上）
	AfterList bool // 前にある、注釈でない直近のブロックがリストか（取り除き方の 2）
}

// CommentBlocks は、注釈のブロックをファイルに書かれた順に持つ（IMP-139。4.170.0）。
//
// Items[Tail:] は、ファイルの最後まで続けて並ぶもの（形の合わない注釈も含む）。無ければ Tail == len(Items)。
type CommentBlocks struct {
	Items []CommentBlock
	Tail  int
}
