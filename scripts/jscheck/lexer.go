package main

import (
	"fmt"
	"strings"
)

// 本ファイルは JavaScript を字句に分ける。**構文は解析しない。**
//
// 正規表現で文字を探す形では足りない。コメントの中の `S.rendering` を数えると使う処理が
// 消えた文言を見逃し、文字列・正規表現・テンプレート文字列の中の `//` や引用符を
// 取り違えると、その後ろをまるごと読み落とす（UT-830）。
//
// **読み切れないときはエラーにする。** 黙って読み飛ばすと、検査が「違反なし」のまま壊れる。

type tokenKind int

const (
	kindIdent    tokenKind = iota // 識別子と予約語
	kindString                    // 文字列の中身（エスケープは解かない）。`${}` を持たないテンプレート文字列も含む
	kindTemplate                  // `${}` を持つテンプレート文字列の、文字の部分（`${}` ごとに分かれる）
	kindNumber
	kindRegex
	kindPunct // 記号。`${` と、それに対応する `}` は "(" と ")" として出す（下の lexTemplate）
)

type token struct {
	kind tokenKind
	text string
	line int
}

// is は記号 text かを返す。
func (t token) is(text string) bool { return t.kind == kindPunct && t.text == text }

// ident は識別子 text かを返す。
func (t token) ident(text string) bool { return t.kind == kindIdent && t.text == text }

// puncts は 2 文字以上をまとめて 1 つに読む記号。長いものから並べる。ほかの記号は 1 文字ずつ読む
// （`<=` や `&&` を分けて読んでも、ここの検査には影響しない）。
var puncts = []string{"===", "!==", "...", "==", "!=", "=>", "?.", "++", "--"}

// regexAfter は、直後の `/` が割り算ではなく正規表現の始まりになる予約語。
var regexAfter = map[string]bool{
	"return": true, "typeof": true, "case": true, "in": true, "of": true, "delete": true, "void": true,
	"throw": true, "new": true, "instanceof": true, "do": true, "else": true, "yield": true, "await": true,
}

type lexer struct {
	src    string
	pos    int
	line   int
	tokens []token

	braces    int    // 開いている `{` の数
	templates []int  // 開いている `${` ごとの、開いたときの braces
	parens    []bool // 開いている `(` ごとの、if / while / for / with の条件か
	condition bool   // 直前に閉じた `)` が条件だったか
}

// tokenize は src を字句に分ける。コメントと空白は落とす。
func tokenize(src string) ([]token, error) {
	l := &lexer{src: src, line: 1}
	for l.pos < len(l.src) {
		if err := l.next(); err != nil {
			return nil, err
		}
	}
	if len(l.templates) > 0 {
		return nil, fmt.Errorf("%d 行目: テンプレート文字列の ${ が閉じていない", l.line)
	}
	return l.tokens, nil
}

func (l *lexer) emit(kind tokenKind, text string, line int) {
	l.tokens = append(l.tokens, token{kind: kind, text: text, line: line})
}

// rest は残りが prefix で始まるかを返す。
func (l *lexer) rest(prefix string) bool { return strings.HasPrefix(l.src[l.pos:], prefix) }

func (l *lexer) next() error {
	c := l.src[l.pos]
	switch {
	case c == '\n':
		l.line++
		l.pos++
	case c == ' ' || c == '\t' || c == '\r':
		l.pos++
	case l.rest("//"):
		end := strings.IndexByte(l.src[l.pos:], '\n')
		if end < 0 {
			end = len(l.src) - l.pos
		}
		l.pos += end
	case l.rest("/*"):
		end := strings.Index(l.src[l.pos+2:], "*/")
		if end < 0 {
			return fmt.Errorf("%d 行目: コメントが閉じていない", l.line)
		}
		body := l.src[l.pos : l.pos+2+end+2]
		l.line += strings.Count(body, "\n")
		l.pos += len(body)
	case c == '"' || c == '\'':
		return l.lexString(c)
	case c == '`':
		l.pos++
		return l.lexTemplate(false)
	case c == '}' && len(l.templates) > 0 && l.templates[len(l.templates)-1] == l.braces:
		// `${…}` の終わり。テンプレート文字列の続きを読む。
		l.templates = l.templates[:len(l.templates)-1]
		l.emit(kindPunct, ")", l.line)
		l.pos++
		return l.lexTemplate(true)
	case c == '/' && l.regexAllowed():
		return l.lexRegex()
	case isDigit(c) || c == '.' && l.pos+1 < len(l.src) && isDigit(l.src[l.pos+1]):
		l.lexWhile(kindNumber, func(c byte) bool { return isWord(c) || c == '.' })
	case isWord(c) || c == '#':
		l.lexWhile(kindIdent, func(c byte) bool { return isWord(c) || c == '#' })
	default:
		l.lexPunct()
	}
	return nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// isWord は識別子に使う文字かを返す。ASCII の外（日本語など）は、すべて識別子の一部とみなす。
func isWord(c byte) bool {
	return isDigit(c) || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c == '$' || c >= 0x80
}

func (l *lexer) lexWhile(kind tokenKind, ok func(byte) bool) {
	start := l.pos
	for l.pos < len(l.src) && ok(l.src[l.pos]) {
		l.pos++
	}
	l.emit(kind, l.src[start:l.pos], l.line)
}

func (l *lexer) lexPunct() {
	text := l.src[l.pos : l.pos+1]
	for _, p := range puncts {
		if l.rest(p) {
			text = p
			break
		}
	}

	switch text {
	case "{":
		l.braces++
	case "}":
		l.braces--
	case "(":
		condition := false
		if n := len(l.tokens); n > 0 {
			last := l.tokens[n-1]
			condition = last.ident("if") || last.ident("while") || last.ident("for") || last.ident("with")
		}
		l.parens = append(l.parens, condition)
	case ")":
		l.condition = false
		if n := len(l.parens); n > 0 {
			l.condition = l.parens[n-1]
			l.parens = l.parens[:n-1]
		}
	}

	l.emit(kindPunct, text, l.line)
	l.pos += len(text)
}

func (l *lexer) lexString(quote byte) error {
	line, start := l.line, l.pos+1
	for i := start; i < len(l.src); i++ {
		switch l.src[i] {
		case '\\':
			i++ // 次の 1 文字は引用符でも改行でも終わりにしない
			if i < len(l.src) && l.src[i] == '\n' {
				l.line++
			}
		case '\n':
			return fmt.Errorf("%d 行目: 文字列が閉じていない", line)
		case quote:
			l.emit(kindString, l.src[start:i], line)
			l.pos = i + 1
			return nil
		}
	}
	return fmt.Errorf("%d 行目: 文字列が閉じていない", line)
}

// lexTemplate はテンプレート文字列の文字の部分を、閉じの引用符か `${` まで読む。
//
// `${` と対応する `}` は "(" と ")" として出す。中の式はそのまま字句に分かれるため、
// 「文字列の中の `${S.tipOpen}`」も参照として数えられる。`{` と同じ記号で出すと、
// オブジェクトのかっこと釣り合いが取れなくなったときに気づけない。
func (l *lexer) lexTemplate(continued bool) error {
	line, start := l.line, l.pos
	for i := start; i < len(l.src); i++ {
		switch {
		case l.src[i] == '\\':
			i++
			if i < len(l.src) && l.src[i] == '\n' {
				l.line++
			}
		case l.src[i] == '\n':
			l.line++
		case l.src[i] == '`':
			kind := kindString
			if continued {
				kind = kindTemplate
			}
			l.emit(kind, l.src[start:i], line)
			l.pos = i + 1
			return nil
		case strings.HasPrefix(l.src[i:], "${"):
			l.emit(kindTemplate, l.src[start:i], line)
			l.emit(kindPunct, "(", l.line)
			l.templates = append(l.templates, l.braces)
			l.pos = i + 2
			return nil
		}
	}
	return fmt.Errorf("%d 行目: テンプレート文字列が閉じていない", line)
}

// regexAllowed は、いまの `/` が割り算ではなく正規表現の始まりかを、直前の字句から決める。
func (l *lexer) regexAllowed() bool {
	if len(l.tokens) == 0 {
		return true
	}
	last := l.tokens[len(l.tokens)-1]
	switch last.kind {
	case kindIdent:
		// `x.of / 2` の of は予約語ではなく、プロパティの名前である。
		property := len(l.tokens) > 1 && (l.tokens[len(l.tokens)-2].is(".") || l.tokens[len(l.tokens)-2].is("?."))
		return regexAfter[last.text] && !property
	case kindPunct:
		switch last.text {
		case ")":
			return l.condition // `if (x) /re/.test(y)` だけが正規表現
		case "]", "++", "--":
			return false
		}
		return true
	}
	return false // 文字列・数・正規表現の後は割り算
}

func (l *lexer) lexRegex() error {
	class := false // [...] の中では `/` が終わりにならない
	for i := l.pos + 1; i < len(l.src); i++ {
		switch l.src[i] {
		case '\\':
			i++
		case '\n':
			return fmt.Errorf("%d 行目: 正規表現が閉じていない", l.line)
		case '[':
			class = true
		case ']':
			class = false
		case '/':
			if class {
				continue
			}
			end := i + 1
			for end < len(l.src) && isWord(l.src[end]) {
				end++ // フラグ
			}
			l.emit(kindRegex, l.src[l.pos:end], l.line)
			l.pos = end
			return nil
		}
	}
	return fmt.Errorf("%d 行目: 正規表現が閉じていない", l.line)
}
