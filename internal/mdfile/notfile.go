package mdfile

import "io/fs"

// notFileModes は、ファイルとして扱わない種類のビットである（ディレクトリは IsDir で見る）。
const notFileModes = fs.ModeNamedPipe | fs.ModeDevice | fs.ModeCharDevice | fs.ModeSocket

// NotFile は、文書として読み書き・配信してはならないもの（ディレクトリ・名前付きパイプ・デバイス・
// ソケット）かを返す（IMP-105。BUG-034。4.105.0）。fi は os.Stat の結果。
//
// **Mode().IsRegular() では判定しない。** Go 1.23 から、Windows の再解析ポイント（OneDrive の
// クラウドのファイルなど）は ModeIrregular になり、IsRegular が偽を返す（UT-105 のケース 16）。
// 文書の読み込みと書き込み（document）・画像の配信（assetsrv）・エディタに渡す文書の検査
// （opener.OpenWith の手順 4）・ツリーの種類の判定（filetree.Classify）が、この 1 つを使う。
// **エディタの実行ファイルの検査（IMP-171 の手順 2, IMP-172）は対象にしない**——起動するプログラムは
// 通常のファイルに限る（NFR-035）。
//
// 見るのは Mode() だけである。FIFO を読むと書き手が現れるまで戻らず、デバイスは中身を読んでしまう
// （Linux。IMP-102 の 4.87.0）。
func NotFile(fi fs.FileInfo) bool {
	m := fi.Mode()

	return m.IsDir() || m&notFileModes != 0
}
