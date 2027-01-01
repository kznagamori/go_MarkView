package renderer

// このファイルは、生 HTML の <pre lang="…"> を、同じ言語のフェンス付きのコードブロックと同じ HTML へ置き換える
// （IMP-115, MD-030。4.160.0。BUG-088）。
//
// GitHub の変換は、フェンス付きのコードブロックを `<pre lang="go"><code>…` の形で出し、後の処理が lang の付いた pre を
// 見て色付け・数式・図にする。そのため、生 HTML で同じ形を書いても同じに扱われる。MarkView は、中の文字を取り出して
// フェンス付きのコードブロックを組み立て、**本文と同じ goldmark にもう一度通す**——色付け・図のブロック・数式・
// PlantUML の取り込み指令の検査（MD-084）・Needs… の旗が、フェンス付きと同じになる。結果は本文と一緒にサニタイズ
// （IMP-116）を通る（迂回経路を作らない。AR-031）。

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/parser"
	"golang.org/x/net/html"
)

// preLangName は言語指定にしてよい名前（小文字にした後）。合わなければ言語指定の無い囲いにする。
var preLangName = regexp.MustCompile(`^[a-z0-9_+#.-]+$`)

// preLangRef は、変換し直した出力の目印（番号 0）。h の付いた番号へ書き換える。
var preLangRef = regexp.MustCompile(`data-ref="([0-9a-f]{16}):(code|mermaid|plantuml|wavedrom):0"`)

// preLangNeeds は、置き換えたブロックが要る資産（Result の Needs…）。
type preLangNeeds struct{ katex, mermaid, plantuml, wavedrom bool }

// replacePreLang は converted（本文の goldmark の出力）の、lang の付いた pre を置き換える。置き換えるものが無ければ
// converted をそのまま返す。**閉じの </pre> が無いものは置き換えない**（入れ子の pre は数えて対を取る）。
//
// 目印（IMP-120）は `<鍵>:<種類>:h<n>` にする。n は種類ごとに数え、walkRefs の番号（フェンス付きのブロック）とは
// 重ならない。**h の付いた目印は書き換え（FR-145）の対象にしない**（document.ParseRef が拒む。フロントエンドは編集の
// ボタンを出さない。IMP-260）。
func (r *Renderer) replacePreLang(converted []byte, opts Options) ([]byte, preLangNeeds) {
	var needs preLangNeeds
	if !hasPreTag(converted) {
		return converted, needs
	}

	var out bytes.Buffer
	counts := map[string]int{}
	written := 0 // converted の、out へ写し終えた位置
	pos := 0     // 読み終えた位置（トークンの Raw をつないだ長さ）
	z := html.NewTokenizer(bytes.NewReader(converted))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		start := pos
		pos += len(z.Raw())
		if tt != html.StartTagToken {
			continue
		}
		lang, ok := preLang(z.Token())
		if !ok {
			continue
		}

		text, closed := collectPre(z, &pos)
		if !closed {
			break // 閉じが無い。ここから後ろは書かれたとおり
		}
		block, n, ok := r.fencedFromPre(text, lang, opts)
		if !ok {
			continue
		}
		out.Write(converted[written:start])
		out.Write(renumberPreLang(block, counts))
		written = pos
		needs.katex = needs.katex || n.katex
		needs.mermaid = needs.mermaid || n.mermaid
		needs.plantuml = needs.plantuml || n.plantuml
		needs.wavedrom = needs.wavedrom || n.wavedrom
	}
	if written == 0 {
		return converted, needs
	}
	out.Write(converted[written:])
	return out.Bytes(), needs
}

// preLang は pre の開きのタグの lang の値（前後の空白を除く）を返す。lang が無いか空なら偽。
func preLang(tok html.Token) (string, bool) {
	if tok.Data != "pre" {
		return "", false
	}
	for _, a := range tok.Attr {
		if a.Key == "lang" {
			v := strings.TrimSpace(a.Val)
			return v, v != ""
		}
	}
	return "", false
}

// collectPre は pre の開きの直後から、対の閉じまでの文字を集める（タグは落とし、文字参照は解いた値。開きの直後の
// 改行 1 つは落とす——HTML の読み方と同じ）。pos は読み進めた位置。閉じが無ければ偽。
func collectPre(z *html.Tokenizer, pos *int) (string, bool) {
	var b strings.Builder
	depth := 1
	first := true
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return "", false
		}
		*pos += len(z.Raw())
		switch tt {
		case html.TextToken:
			text := string(z.Text())
			if first {
				text = strings.TrimPrefix(text, "\n")
			}
			b.WriteString(text)
		case html.StartTagToken:
			if name, _ := z.TagName(); string(name) == "pre" {
				depth++
			}
		case html.EndTagToken:
			if name, _ := z.TagName(); string(name) == "pre" {
				depth--
				if depth == 0 {
					return b.String(), true
				}
			}
		}
		first = false
	}
}

// fencedFromPre は、中の文字と言語から組み立てたフェンス付きのコードブロックを、本文と同じ goldmark で変換する
// （同じ鍵。TextRefs と行の目印は付けない）。変換できなければ偽（その pre は書かれたとおりに残す）。
func (r *Renderer) fencedFromPre(text, lang string, opts Options) ([]byte, preLangNeeds, bool) {
	lang = strings.ToLower(lang)
	if !preLangName.MatchString(lang) {
		lang = ""
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	fence := strings.Repeat("`", max(3, longestRun(text, '`')+1))
	source := []byte(fence + lang + "\n" + text + fence + "\n")

	pc := parser.NewContext()
	pc.Set(baseDirKey, opts.BaseDir)
	pc.Set(refKeyKey, opts.RefKey)
	pc.Set(textRefsKey, false)
	var buf bytes.Buffer
	if err := r.md.Convert(source, &buf, parser.WithContext(pc)); err != nil {
		return nil, preLangNeeds{}, false
	}
	var n preLangNeeds
	n.katex, _ = pc.Get(needsKaTeXKey).(bool)
	n.mermaid, _ = pc.Get(needsMermaidKey).(bool)
	n.plantuml, _ = pc.Get(needsPlantUMLKey).(bool)
	n.wavedrom, _ = pc.Get(needsWaveDromKey).(bool)
	return buf.Bytes(), n, true
}

// renumberPreLang は、変換し直したブロックの目印 `<鍵>:<種類>:0` を `<鍵>:<種類>:h<n>` に書き換える（種類ごとに数える）。
func renumberPreLang(block []byte, counts map[string]int) []byte {
	return preLangRef.ReplaceAllFunc(block, func(m []byte) []byte {
		sub := preLangRef.FindSubmatch(m)
		kind := string(sub[2])
		n := counts[kind]
		counts[kind]++
		return []byte(`data-ref="` + string(sub[1]) + ":" + kind + ":h" + strconv.Itoa(n) + `"`)
	})
}

// hasPreTag は b に `<pre`（大文字と小文字を区別しない）があるかを返す（文書を写さずに見る）。
func hasPreTag(b []byte) bool {
	for i := bytes.IndexByte(b, '<'); i >= 0 && i+4 <= len(b); {
		if (b[i+1]|0x20) == 'p' && (b[i+2]|0x20) == 'r' && (b[i+3]|0x20) == 'e' {
			return true
		}
		next := bytes.IndexByte(b[i+1:], '<')
		if next < 0 {
			return false
		}
		i += 1 + next
	}
	return false
}

// longestRun は s の中の c の最も長い並びの長さを返す。
func longestRun(s string, c byte) int {
	longest, run := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}
