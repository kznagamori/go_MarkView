package renderer

// このファイルは画像の URL の書き換え（IMP-118。<picture> の source の srcset を含む）と、Markdown の中の参照の解決
// （AR-042）を持つ。
// renderer.go が 400 行の目安（IMP-011）を超えたため分けた（v1.2.0）。

import (
	"crypto/rand"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/localurl"
	"github.com/kznagamori/go_MarkView/internal/mdfile"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// baseDirKey は変換 1 回分の基準ディレクトリを parser.Context へ置く鍵（IMP-118）。
var baseDirKey = parser.NewContextKey()

// imageMarkKey は、画像の記法から書き換えた URL の末尾に付けた印を parser.Context へ置く鍵（BUG-033）。
var imageMarkKey = parser.NewContextKey()

// imageMarkPrefix は印の頭。印は "#" + この頭 + 変換ごとの乱数であり、URL のフラグメントになる
// （localurl.Encode は # をエスケープするため、Go が作る画像の URL にほかのフラグメントは無い）。
const imageMarkPrefix = "#mv-img-"

// remoteSchemes は書き換えずにそのまま渡す URL の接頭辞（IMP-118, MD-071）。
var remoteSchemes = []string{"http://", "https://", "data:"}

// imageTransformer は画像の src を配信用 URL へ書き換える（IMP-118）。
//
// リンク（a href）は書き換えない。クリック時にフロントエンドが捕捉して Go 側へ
// 渡すため、元の値のまま保持する必要がある（AR-060, IMP-223）。
type imageTransformer struct{}

func (imageTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	// 基準ディレクトリを置くのは Render だけである。Locate と Visible は同じパーサーを通るが、
	// URL を出さないため書き換えない——**画像ごとの os.Stat を呼ばない**（IMP-118）。書き換えて
	// も位置の数え方は変わらない。
	baseDir, ok := pc.Get(baseDirKey).(string)
	if !ok {
		return
	}

	// サニタイズの後の走査を行うなら（walksAround）、そこで生 HTML の img の src も書き換える（BUG-033）。その走査では、
	// ここで書き換えた URL と書き手が生 HTML に書いた src を**形で見分けられない**（書き手も /__local/… を
	// 書ける。UT-210 のケース 15・16）。**ここで書き換えたローカルの URL の末尾に変換ごとの乱数の印を付け、
	// 走査で外す**——印の無い src だけを、書き手のものとして書き換える。書き手は印を知りようがない
	// （生 HTML と GFM の区別は乱数の鍵でだけ行う。IMP-120 と同じ考え方。NFR-030）。
	needsMark := walksAround(pc)
	mark := ""

	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		img, ok := n.(*ast.Image)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}

		u := rewriteImageURL(string(img.Destination), baseDir)
		if needsMark && strings.HasPrefix(u, localurl.Prefix) {
			if mark == "" {
				mark = imageMarkPrefix + rand.Text()
			}
			u += mark
		}
		img.Destination = []byte(u)
		return ast.WalkContinue, nil
	})

	if mark != "" {
		pc.Set(imageMarkKey, mark)
	}
}

// rawImages は、サニタイズの後の走査（sanitizeAfter）で生 HTML の img の src を書き換えるための値である
// （IMP-118, IMP-116。BUG-033）。ゼロ値なら書き換えない（図と画像のファイルの描画は生 HTML を持たない）。
type rawImages struct {
	on      bool
	baseDir string // 表示中のファイルのディレクトリ（AR-042）。画像の記法と同じ基準
	mark    string // 画像の記法から書き換えた URL の末尾の印（imageTransformer）。空なら印の付いた画像は無い
}

// 生 HTML の img の src の扱いの結果。
const (
	imgUnchanged = iota // 書き換えない（http / https / data: と、src の無い img）
	imgMarked           // 画像の記法から書き換えた URL。印を外すだけ
	imgRewritten        // 書き手が生 HTML に書いた src を、画像の記法と同じ規則で書き換えた
)

// rewrite は img のトークンの src を扱い、結果を返す。**どの画像も 1 回だけ書き換える**——印の付いた src
// （画像の記法から書き換えたもの）は印を外すだけにし、もう一度書き換えない（UT-210 のケース 16）。
// 印の無い src は、書き手が書いた /__local/… も含めて rewriteImageURL に通す（ケース 15）。
//
// サニタイズが src ごと落とした img（ドライブ文字で始まる絶対パス・空白を含むパス）は、ここでは
// 書き換えられない（MD-072 の制限。ケース 17）。
func (ri rawImages) rewrite(tok *html.Token) int {
	result := imgUnchanged
	for i, a := range tok.Attr {
		if a.Key != "src" {
			continue
		}
		if ri.mark != "" && strings.HasSuffix(a.Val, ri.mark) {
			tok.Attr[i].Val = strings.TrimSuffix(a.Val, ri.mark)
			result = max(result, imgMarked)
			continue
		}
		if v := rewriteImageURL(a.Val, ri.baseDir); v != a.Val {
			tok.Attr[i].Val = v
			result = imgRewritten
		}
	}
	return result
}

// dropBadSource は、`media` か `type` が書いてあって、許す形に合わない `source` の `srcset` を消し、消したかを返す
// （サニタイズの前の走査。IMP-116。BUG-100）。
//
// サニタイズは形に合わない属性だけを落とす。**条件の無い source が残ると、いつもそれが選ばれる**ので、要素ごと落としたい。
// 書いてあったかはサニタイズの後では分からないため、ここで印として srcset を消しておく（srcset の無い source は、
// サニタイズの後の走査（rewriteSource）が取り除く）。
func dropBadSource(tok *html.Token) bool {
	bad := false
	for _, a := range tok.Attr {
		switch a.Key {
		case "media":
			bad = bad || !sourceMediaPattern.MatchString(a.Val)
		case "type":
			bad = bad || !sourceTypePattern.MatchString(a.Val)
		}
	}
	if !bad {
		return false
	}
	tok.Attr = slices.DeleteFunc(tok.Attr, func(a html.Attribute) bool { return a.Key == "srcset" })
	return true
}

// rewriteSource は source の srcset を組み立て直し、候補が残ったかを返す（偽なら、呼び出し側がタグごと取り除く。IMP-116,
// IMP-118, MD-072。BUG-100）。同じ属性を 2 つ書いたものは、ブラウザと同じく初めのものだけを使う。
func (ri rawImages) rewriteSource(tok *html.Token) bool {
	i := slices.IndexFunc(tok.Attr, func(a html.Attribute) bool { return a.Key == "srcset" })
	if !ri.on || i < 0 {
		return false
	}
	tok.Attr[i].Val = ri.srcset(tok.Attr[i].Val)
	seen := false
	tok.Attr = slices.DeleteFunc(tok.Attr, func(a html.Attribute) bool {
		again := a.Key == "srcset" && seen
		seen = seen || a.Key == "srcset"
		return again
	})
	return tok.Attr[i].Val != ""
}

// srcset は、値 s を HTML の決まりで候補（場所と添え書き）に分け、通してよいものだけを書き換えてつなぎ直す。
//
// 場所は空白までの並び。**場所が `,` で終わっていれば、末尾の `,` を除いてそこで候補が終わり、そうでなければ続く `,` までが
// 添え書きになる**（`a.png, b.png 2x` は候補 2 つ）。
func (ri rawImages) srcset(s string) string {
	const space = " \t\n\f\r"
	var out []string
	for {
		s = strings.TrimLeft(s, space+",")
		if s == "" {
			return strings.Join(out, ", ")
		}
		end := strings.IndexAny(s, space)
		if end < 0 {
			end = len(s)
		}
		loc, desc := s[:end], ""
		s = s[end:]
		if strings.HasSuffix(loc, ",") {
			loc = strings.TrimRight(loc, ",")
		} else {
			desc, s, _ = strings.Cut(s, ",")
			desc = strings.Trim(desc, space)
		}
		if desc != "" && !srcsetWidth.MatchString(desc) && !srcsetDensity.MatchString(desc) {
			continue
		}
		u, ok := ri.sourceURL(loc)
		if !ok {
			continue
		}
		if desc != "" {
			u += " " + desc
		}
		out = append(out, u)
	}
}

// sourceURL は srcset の候補の場所を、img の src と同じ規則（rewriteImageURL）で書き換える。通さないものは偽。
//
//   - `data:` と、ドライブ文字で始まるもの（img の src の制限と同じ）は通さない
//   - ローカルのものは、**拡張子が画像の配信できるもの（mdfile の表。IMP-105, IMP-161）だけを通す**——選ばれてから配信を
//     拒まれると、img の画像へは戻らず、壊れた画像になる（FR-022）
//   - `file:` や `javascript:` などのスキームは、ローカルのパスとして読む（画像の記法と同じ。配信されない）
func (ri rawImages) sourceURL(loc string) (string, bool) {
	switch {
	case hasScheme(loc, "http://"), hasScheme(loc, "https://"):
		return loc, true
	case hasScheme(loc, "data:"), len(loc) >= 2 && loc[1] == ':' && isASCIILetter(loc[0]):
		return "", false
	}
	if mdfile.KindOf(ResolveRef(loc, ri.baseDir)) != mdfile.KindImage {
		return "", false
	}
	return rewriteImageURL(loc, ri.baseDir), true
}

// hasScheme は s が prefix で始まるか（大文字と小文字を区別しない）を返す。
func hasScheme(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// rewriteImageURL は画像の src を WebView から取得できる形へ変換する（IMP-118）。
//
//	http:// https://   → そのまま（MD-071）
//	data:              → そのまま
//	絶対パス・相対パス → /__local/<エスケープ済み絶対パス>?v=<版>（AR-040）
//
// 相対パスは baseDir（表示中ファイルのディレクトリ）を基準に解決する。
// ツリールートを基準にしてはならない（AR-042）。
//
// 上記以外のスキーム（file: や javascript: 等）はローカルパスとして扱う。
// 結果は存在しないパスとなり配信されないため、素通しするより安全である。
//
// **ローカルの画像にはファイルの版を付ける**（BUG-026。IMP-118）。WebView2 も WebKitGTK も、
// ページの中で一度読んだ画像を、Cache-Control: no-store でも同じ URL なら使い回す。MarkView は
// ページを遷移しないため、URL がパスだけで決まると、画像を書き換えて F5 を押してもウィンドウを
// 閉じるまで古い画像が出続けた。**版が変われば URL が変わって取り直され、変わらなければ取り直さない**
// （再描画でちらつかない）。版は localurl.Version で作る（画像ファイルの表示と同じ関数。IMP-128）。
// os.Stat に失敗したら付けない（404 になるだけである）。配信側はクエリを見ない（IMP-161）。
func rewriteImageURL(src, baseDir string) string {
	if src == "" {
		return src
	}

	for _, scheme := range remoteSchemes {
		if hasScheme(src, scheme) {
			return src
		}
	}

	path := ResolveRef(src, baseDir)
	u := localurl.Encode(path)

	if fi, err := os.Stat(path); err == nil {
		u += "?v=" + localurl.Version(fi)
	}

	return u
}

// ResolveRef は Markdown 内の参照をローカルの絶対パスへ解決する（AR-042）。
//
// **画像（IMP-118）とリンク遷移（IMP-312）が同じ規則を使う。** 別々に書くと、
// [x](./a.png) が開くファイルと ![x](./a.png) が表示するファイルが食い違いうる。
//
// 基準は baseDir、すなわち表示中ファイルのディレクトリである。ツリールートを
// 基準にしてはならない（AR-042）。スキームの判定は呼び出し側が済ませておく。
func ResolveRef(ref, baseDir string) string {
	// Markdown の宛先は URL であり、空白などは %20 で書かれうる。
	// ファイルパスへ戻してから解決する。復号できない場合は元の文字列を使う。
	path := ref
	if decoded, err := url.PathUnescape(path); err == nil {
		path = decoded
	}
	path = upperDrive(path) // 参照に書かれたドライブ文字だけ。相対パスは基準の綴りのまま（BUG-074）

	// 先頭が / のパスは OS を問わず絶対として扱う。Markdown の URL は POSIX
	// 形式で書かれるが、Windows の filepath.IsAbs はドライブレターを要求し、
	// /abs/a.png を相対と判定してしまう。
	if !strings.HasPrefix(path, "/") && !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}

	return filepath.Clean(path)
}
