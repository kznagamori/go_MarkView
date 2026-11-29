package mdfile

import "io/fs"

// NotFile は、文書として読み書き・配信してはならないもの（ディレクトリ・名前付きパイプ・デバイス・
// ソケット）かを返す（IMP-105。BUG-034。4.105.0）。fi は os.Stat の結果。
//
// **Mode().IsRegular() では判定しない。** Go 1.23 から、Windows の再解析ポイント（OneDrive の
// クラウドのファイルなど）は ModeIrregular になり、IsRegular が偽を返す（UT-105 のケース 16）。
// 文書の読み込みと書き込み（document）・画像の配信（assetsrv）・エディタに渡す文書の検査
// （opener.OpenWith の手順 4）・ツリーの種類の判定（filetree.Classify）が、この 1 つを使う。
//
// TODO(v1.2.0): 未実装（rc.3 のテストの先行実装で置いたスタブ）。
func NotFile(fi fs.FileInfo) bool {
	return false
}
