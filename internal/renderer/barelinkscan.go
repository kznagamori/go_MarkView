package renderer

// このファイルは、裸の URL とメールアドレスの始まりと終わりを決める（IMP-138, MD-070, MD-003。4.163.0。BUG-093）。
// 構文木にも HTML にも依存せず、文字の並びだけを見る。
//
// **GitHub のファイルの表示は、2 段でリンクにする。** 決まりが違うので、2 つとも持つ。
//
//   1. Markdown を読むとき（schemeLink・wwwLink・emailLinks）: 終わりは ASCII の空白か `<`。点の無いホストも受け付ける
//   2. 変換した HTML の文字に対して（htmlLinks）: 1 で残った文字（生 HTML・Front Matter の表・角括弧の中など）。終わりは
//      全角の空白を含む空白。対の無い閉じの全角の括弧も落とす。点の無いホストとメールは受け付けない
//
// **終わりは 2 つ求める。** GitHub は、後ろに空白なしで続く日本語もリンクに入れる（`（https://example.com/a）` の `）`）。
// 既定の表示では、ASCII でない文字の手前で終える（利用者の判断。MD-003 の 1 つ目の表）。

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// linkHit は裸の URL かメールアドレス 1 つ。位置は、調べた文字の並びの上のバイトの位置。
type linkHit struct {
	start int
	stop  int // 既定の表示のリンクの終わり。start と同じなら、既定の表示ではリンクにしない
	full  int // GitHub のリンクの終わり（stop 以上）
	// prefix は、書かれた文字の前に足して開く URL にするもの（`http://` / `mailto:` / 空）。
	prefix string
	// inner は [stop, full) の中の、既定の表示だけのリンク（GitHub では 1 つのリンクの文字の一部）。
	inner []linkHit
}

// githubOnly は h を GitHub の範囲だけのリンクにする（既定の表示の終わりを当てない）。TOML の Front Matter の本文に使う
// ——`GitHub view` でしか見せないので、既定の表示の範囲と、それを広げる目印が要らない（IMP-125, IMP-138。BUG-099）。
func (h linkHit) githubOnly() linkHit {
	h.stop, h.inner = h.full, nil
	return h
}

// shortEnd は、ASCII でない文字の手前までの文字に同じ決まり（end）を当てた、既定の表示の終わりを返す。host はホスト（`www.`
// を含む）の始まり。end は、渡した並びの中の start から始まるリンクの終わりを返す（リンクでなければ start）。
//
//   - 切った後ろに開きの括弧が残れば、それも落とす（`https://example.com/a(日本語)` の `(`）
//   - ホストの中の `\` の手前でも切る。GitHub は `https://example.com\n` の全体をリンクにするが、開けない URL であり、
//     サニタイズ（IMP-116）がリンクごと落とす
//
// short が偽なら、b は GitHub のリンクの終わりまでであり、切る所が無ければそれを返す。
func shortEnd(b []byte, start, host int, short bool, end func(b []byte) int) int {
	cut := start
	for cut < len(b) && b[cut] < utf8.RuneSelf {
		cut++
	}
	if host < cut {
		if i := bytes.IndexAny(b[host:cut], `/?#\`); i >= 0 && b[host+i] == '\\' {
			cut = host + i
		}
	}
	if cut == len(b) && !short {
		return cut // 切る所が無い。GitHub と同じ
	}
	if cut < len(b) {
		for i := cut; i > start && bytes.IndexByte([]byte("([{?!.,:;*_~'\""), b[i-1]) >= 0; i-- {
			if bytes.IndexByte([]byte("([{"), b[i-1]) >= 0 {
				cut = i - 1
			}
		}
	}
	return end(b[:cut])
}

// schemeLink は b[colon] の `:` を、`http://` か `https://` の URL の一部として読む（1 段目）。
//
// 始まりは、`:` の前に並ぶ ASCII の英字の全体。それが http か https でなければ始まらない（`ahttps://` は始まらず、
// `：https://`・`1https://` は始まる）。short なら既定の表示の範囲だけを求める（GitHub の別のリンクの中。範囲を求め直すと、
// 空白の無い長い 1 行で時間が 2 乗に伸びる）。
func schemeLink(b []byte, colon int, short bool) (linkHit, bool) {
	start, ok := schemeStart(b, 0, colon)
	if !ok {
		return linkHit{}, false
	}
	host := colon + len("://")
	return findLink(b, linkHit{start: start}, host, short, func(b []byte) int {
		if len(b) <= host || !isHostChar(b[host:]) {
			return start
		}
		if _, ok := scanHost(b[host:]); !ok {
			return start
		}
		return trimMarkdownURL(b, start, markdownURLEnd(b, host))
	})
}

// wwwLink は b[at:] を `www.` で始まる URL として読む（1 段目）。前の文字の条件は呼び出し側が見る。
func wwwLink(b []byte, at int, short bool) (linkHit, bool) {
	if !bytes.HasPrefix(b[at:], []byte("www.")) {
		return linkHit{}, false
	}
	return findLink(b, linkHit{start: at, prefix: "http://"}, at, short, func(b []byte) int {
		if dots, ok := scanHost(b[at:]); !ok || dots == 0 {
			return at
		}
		return trimMarkdownURL(b, at, markdownURLEnd(b, at))
	})
}

// findLink は、決まり end で h の 2 つの終わりを求める。short なら既定の表示の終わりだけ（full も同じにする）。
// リンクでなければ偽。GitHub だけがリンクにするものは stop を start と同じにする。
func findLink(b []byte, h linkHit, host int, short bool, end func(b []byte) int) (linkHit, bool) {
	if short {
		h.stop = shortEnd(b, h.start, host, true, end)
		h.full = h.stop
		return h, h.stop > host
	}
	h.full = end(b)
	if h.full <= h.start {
		return linkHit{}, false
	}
	if h.stop = shortEnd(b[:h.full], h.start, host, false, end); h.stop <= host {
		h.stop = h.start
	}
	return h, true
}

// schemeStart は `:` の前の `http` / `https`（大文字と小文字を区別しない）の始まりを返す。
func schemeStart(b []byte, from, colon int) (int, bool) {
	if !bytes.HasPrefix(b[colon:], []byte("://")) {
		return 0, false
	}
	start := colon
	for start > from && isASCIILetter(b[start-1]) {
		start--
	}
	scheme := b[start:colon]
	return start, bytes.EqualFold(scheme, []byte("http")) || bytes.EqualFold(scheme, []byte("https"))
}

// scanHost はホストの並びの点の数を返す。最後の 2 つの区切りに `_` があれば偽（どちらの段も、そのホストを受け付けない）。
// cmark-gfm の check_domain と同じ読み方（点が 11 以上なら `_` を見ない）。
func scanHost(b []byte) (dots int, ok bool) {
	prev, last := 0, 0
	for i := 1; i < len(b)-1; i++ {
		if b[i] == '\\' && i < len(b)-2 {
			i++
		}
		switch {
		case b[i] == '_':
			last++
		case b[i] == '.':
			prev, last = last, 0
			dots++
		case b[i] != '-' && !isHostChar(b[i:]):
			return dots, prev+last == 0 || dots > 10
		}
	}
	return dots, prev+last == 0 || dots > 10
}

// isHostChar は b の先頭の 1 文字がホストに使えるか（空白でも約物でもない）を返す。文字の途中のバイトは使えない。
func isHostChar(b []byte) bool {
	r, size := utf8.DecodeRune(b)
	if r == utf8.RuneError && size <= 1 {
		return false
	}
	return !unicode.IsSpace(r) && !isPunctRune(r)
}

// isPunctRune は約物か（ASCII は記号をすべて含む）を返す。
func isPunctRune(r rune) bool {
	if r < utf8.RuneSelf {
		return r > ' ' && r != 0x7f && !isASCIIAlnum(r)
	}
	return unicode.IsPunct(r)
}

// markdownURLEnd は from から、ASCII の空白か `<` までの終わりを返す（1 段目）。
func markdownURLEnd(b []byte, from int) int {
	for i := from; i < len(b); i++ {
		if b[i] == '<' || b[i] == ' ' || ('\t' <= b[i] && b[i] <= '\r') {
			return i
		}
	}
	return len(b)
}

// trimMarkdownURL は b[start:end] の後ろの記号・文字参照・対の無い `)` を落とした終わりを返す（1 段目。cmark-gfm の
// autolink_delim と同じ）。
func trimMarkdownURL(b []byte, start, end int) int {
	opening := bytes.Count(b[start:end], []byte("("))
	closing := bytes.Count(b[start:end], []byte(")"))
	for end > start {
		switch b[end-1] {
		case '?', '!', '.', ',', ':', '*', '_', '~', '\'', '"':
			end--
		case ')':
			if closing <= opening {
				return end
			}
			closing--
			end--
		case ';':
			i := end - 2
			for i > start && isASCIILetter(b[i]) {
				i--
			}
			if i < end-2 && b[i] == '&' {
				end = i
			} else {
				end--
			}
		default:
			return end
		}
	}
	return end
}

// emailLinks は b の中のメールアドレスを前から順に返す（1 段目。cmark-gfm の postprocess_text と同じ）。
//
// 始まりは `@` の前の英数字と `.+-_` の並び（前に日本語や全角の記号があってもよい）。終わりは英数字・`-`・`_` と、後ろに
// 英数字が続く `.` の並びで、点が 1 つ以上あり、英字で終わるもの。日本語は入らないため、終わりは 1 つしかない。
//
// `mailto:` が付いていれば、それもリンクの文字に入れる。**`xmpp:` の付いたものはリンクにしない**——GitHub は xmpp: の
// リンクにするが、MarkView が開くのは http / https / mailto だけである（FR-050）。
func emailLinks(b []byte) []linkHit {
	var hits []linkHit
	done := 0 // ここより前は、もう見た
	for {
		i := bytes.IndexByte(b[done:], '@')
		if i < 0 {
			return hits
		}
		at := done + i
		start := at
		for start > done && (isASCIIAlnum(rune(b[start-1])) || bytes.IndexByte([]byte(".+-_"), b[start-1]) >= 0) {
			start--
		}
		if start == at {
			done = at + 1
			continue
		}
		end, dots := at+1, 0
		for ; end < len(b); end++ {
			if b[end] == '.' && end+1 < len(b) && isASCIIAlnum(rune(b[end+1])) {
				dots++
			} else if !isASCIIAlnum(rune(b[end])) && b[end] != '-' && b[end] != '_' {
				break
			}
		}
		if end < len(b) && b[end] == '@' {
			done = at + 1 // 2 つ目の @ の前から読み直す
			continue
		}
		if dots > 0 && isASCIILetter(b[end-1]) && !hasProtocol(b[done:start], "xmpp:") {
			h := linkHit{start: start, stop: end, full: end, prefix: "mailto:"}
			if hasProtocol(b[done:start], "mailto:") {
				h.start -= len("mailto:")
				h.prefix = ""
			}
			hits = append(hits, h)
		}
		done = end
	}
}

// hasProtocol は b が protocol で終わり、その前が英数字でないかを返す。
func hasProtocol(b []byte, protocol string) bool {
	rest, ok := bytes.CutSuffix(b, []byte(protocol))
	return ok && (len(rest) == 0 || !isASCIIAlnum(rune(rest[len(rest)-1])))
}

// htmlLinks は、変換した後の HTML の 1 つの文字のノード b（文字参照を解いたもの）の、from より後ろから始まるリンクを、前から
// 順に返す（2 段目。GitHub が使う Rinku と同じ）。short なら既定の表示の範囲だけを求める（GitHub の別のリンクの中）。
func htmlLinks(b []byte, from int, short bool) []linkHit {
	var hits []linkHit
	for i := from; i < len(b); i++ {
		h, host := linkHit{start: i}, i
		switch b[i] {
		case ':':
			start, ok := schemeStart(b, from, i)
			host = i + len("://")
			if !ok || host >= len(b) || !isASCIIAlnum(rune(b[host])) {
				continue
			}
			h.start = start
		case 'w', 'W':
			if i+4 > len(b) || !bytes.EqualFold(b[i:i+4], []byte("www.")) || !startsWWW(b[:i]) {
				continue
			}
			h.prefix = "http://"
		default:
			continue
		}
		if dots, ok := scanHost(b[host:]); !ok || dots == 0 {
			continue
		}
		h, ok := findLink(b, h, host, short, func(b []byte) int { return htmlURLEnd(b, h.start, host) })
		if !ok {
			continue
		}
		if h.stop < h.full {
			h.inner = htmlLinks(b[:h.full], max(h.stop, i+1), true)
		}
		hits = append(hits, h)
		i = h.full - 1
	}
	return hits
}

// startsWWW は、before の後ろで `www.` が始まってよいか（何も無い・空白・約物の後ろ）を返す。
func startsWWW(before []byte) bool {
	if len(before) == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRune(before)
	return unicode.IsSpace(r) || isPunctRune(r)
}

// closingPairs は、2 段目で後ろから落とす閉じの文字と、対の開きの文字。
var closingPairs = map[rune]rune{
	'"': '"', '\'': '\'', ')': '(', ']': '[', '}': '{',
	'）': '（', '」': '「', '』': '『', '】': '【', '》': '《', '〉': '〈',
}

// htmlURLEnd は、start から始まり、ホスト（`www.` からの並びを含む）が host から始まる URL の終わりを返す（2 段目）。
// リンクでなければ start。
//
// 後ろの記号・引用符・対の無い閉じの括弧を落とす。GitHub が見ているのは文字参照のままの HTML なので、後ろの `&`・`<`・`>`
// （`&amp;`・`&lt;`・`&gt;`）も落ちる。**1 段目と違い、`*`・`_`・`~` は落とさない。**
func htmlURLEnd(b []byte, start, host int) int {
	if len(b) <= host {
		return start
	}
	if dots, ok := scanHost(b[host:]); !ok || dots == 0 {
		return start
	}
	end := len(b)
	if i := bytes.IndexFunc(b[host:], unicode.IsSpace); i >= 0 {
		end = host + i
	}
	count := map[rune]int{}
	for _, r := range string(b[start:end]) {
		count[r]++
	}
	for end > start {
		last, size := utf8.DecodeLastRune(b[start:end])
		open, ok := closingPairs[last]
		switch {
		case strings.ContainsRune("?!.,:;&<>", last):
		case ok && (open == last || count[last] > count[open]):
			count[last]--
		default:
			return end
		}
		end -= size
	}
	return end
}

// isASCIIAlnum は ASCII の英数字かどうかを返す。
func isASCIIAlnum(r rune) bool {
	return ('0' <= r && r <= '9') || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z')
}
