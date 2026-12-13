package renderer

import (
	"net/url"
	"runtime"
	"strings"
)

// このファイルは、Windows のドライブ文字で始まる絶対パスのリンク（`[x](C:/docs/a.md)`）の形を持つ
// （IMP-120, IMP-118, IMP-312。4.141.0。BUG-074）。
//
// サニタイズ（IMP-116）は `C:/docs/a.md` を `c:` というスキームの URL と読んで href を落とす。**許可するスキームは
// 増やさず**、先頭に `/` を付けた形（ファイルの URL で使われる書き方。相対の URL として通る）で出し、開くときに戻す。
// **付ける側と戻す側の形を 2 か所に書かない。**

// isDrivePath は、p が「ドライブ文字・`:`・`/` か `\`」で始まるかを返す。`C:foo.md`（ドライブの中の相対パス）は含めない。
func isDrivePath(p string) bool {
	if len(p) < 3 || p[1] != ':' || (p[2] != '/' && p[2] != '\\') {
		return false
	}
	return p[0] >= 'a' && p[0] <= 'z' || p[0] >= 'A' && p[0] <= 'Z'
}

// slashDrive は、リンクの宛先がドライブ文字で始まるなら、先頭に / を付けて返す。渡された列は変えない。
func slashDrive(dest []byte) []byte {
	if !isDrivePath(string(dest)) {
		return dest
	}
	return append([]byte("/"), dest...)
}

// WrittenHref は、画面から届いたリンク先（a の href）を、slashDrive が付けた / を除いて、書かれたとおりの形へ戻す
// （IMP-312）。区切りの `\` は、goldmark が href へ出すときに `%5C` にしているため、解いてから見分ける。
func WrittenHref(href string) string {
	rest, ok := strings.CutPrefix(href, "/")
	if !ok {
		return href
	}
	if plain, err := url.PathUnescape(rest); err != nil || !isDrivePath(plain) {
		return href
	}
	return rest
}

// upperDrive は、Windows で、参照に書かれたドライブ文字を大文字にそろえる（IMP-118）。リンクの経路では net/url が
// ドライブ文字をスキームと読んで小文字にし、ツリーの行のパスと一致しなくなる（DSP-330）。
func upperDrive(ref string) string {
	if runtime.GOOS != "windows" || !isDrivePath(ref) {
		return ref
	}
	return strings.ToUpper(ref[:1]) + ref[1:]
}
