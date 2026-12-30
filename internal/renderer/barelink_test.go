package renderer

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// 本ファイルは UT-235（裸の URL とメールアドレスの自動リンク。MD-070, MD-003, IMP-138。4.163.0。BUG-093）を検証する。
//
// 期待値の形: リンク 1 つを「文字」で書く。開く URL が文字と違うもの（www. は http://、メールは mailto: が付く）は
// 「文字 -> URL」と書く。並びは文書の順。gh が nil の行は、GitHub view でも既定の表示と同じ。

// linkAttrGitHub は、GitHub view の間だけ広い範囲をリンクにする span の目印（IMP-138, IMP-120）。
const linkAttrGitHub = "data-link-github"

// bareLinksOf は変換した結果のリンクを、既定の表示のものと GitHub view のものに分けて返す。GitHub view のものは、
// 目印の付いた一番外側の span の値（GitHub がリンクにする綴り）と、span の外の a を文書の順に並べたもの。
func bareLinksOf(t *testing.T, src string) (def, gh []string, out string) {
	t.Helper()
	res, _ := renderWithKey(t, src, testRefKey)
	isRange := func(n *html.Node) bool { _, ok := domAttr(n, linkAttrGitHub); return ok }
	for _, n := range domFind(parseDOM(t, res.HTML), func(e *html.Node) bool { return e.Data == "a" || isRange(e) }) {
		if isRange(n) {
			v, _ := domAttr(n, linkAttrGitHub)
			written, ok := strings.CutPrefix(v, testRefKey+":")
			if !ok || n.Data != "span" || len(n.Attr) != 1 {
				t.Errorf("GitHub の範囲の目印の形が違う: %s", domRender(n))
			}
			if domInside(n, isRange) {
				t.Errorf("GitHub の範囲が入れ子になっている: %s", res.HTML)
			}
			gh = append(gh, written)
			continue
		}
		href, ok := domAttr(n, "href")
		if !ok || strings.HasPrefix(href, "#") {
			continue // 脚注の相互リンク
		}
		text := domText(n)
		if text == "" {
			continue // 中に別のリンクが入り、外側が空になった <a>（ブラウザの読み方と同じ）
		}
		if href != text {
			text += " -> " + href
		}
		def = append(def, text)
		if !domInside(n, isRange) {
			gh = append(gh, text)
		}
	}
	return def, gh, res.HTML
}

type bareLinkCase struct {
	name, src string
	def, gh   []string
}

func runBareLinkCases(t *testing.T, cases []bareLinkCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name+" "+tt.src, func(t *testing.T) {
			def, gh, out := bareLinksOf(t, tt.src)
			if !slices.Equal(def, tt.def) {
				t.Errorf("既定の表示のリンク = %q, want %q\n出力: %s", def, tt.def, out)
			}
			want := tt.gh
			if want == nil {
				want = tt.def
			}
			if !slices.Equal(gh, want) {
				t.Errorf("GitHub view のリンク = %q, want %q\n出力: %s", gh, want, out)
			}
		})
	}
}

// TestRender_BareLinks は、Markdown の文字の中の裸の URL を検証する（UT-235 のケース 1〜20）。
func TestRender_BareLinks(t *testing.T) {
	a := []string{"https://example.com/a"}
	www := []string{"www.example.com/a -> http://www.example.com/a"}
	runBareLinkCases(t, []bareLinkCase{
		// 始まり: http:// と https:// は、直前が ASCII の英字でなければ始まる
		{"1 全角の記号の直後", "サイト：https://example.com/a x", a, nil},
		{"1 開きの括弧の直後", "「https://example.com/a x", a, nil},
		{"1 日本語の直後", "日本語https://example.com/a x", a, nil},
		{"1 引用符の直後", `"https://example.com/a x`, a, nil},
		{"1 数字の直後", "1https://example.com/a x", a, nil},
		{"1 コロンの直後", ":https://example.com/a x", a, nil},
		{"1 コードの直後", "`c`https://example.com/a x", a, nil},
		{"1 太字の中", "**サイト：https://example.com/a** x", a, nil},
		{"1 表のセル", "| 列 |\n| --- |\n| サイト：https://example.com/a |", a, nil},
		{"1 タスク", "- [ ] サイト：https://example.com/a", a, nil},
		{"1 脚注", "x[^1]\n\n[^1]: 注：https://example.com/a", a, nil},
		{"2 英字の直後", "ahttps://example.com/a x", nil, nil},
		{"3 大文字", "サイト：HTTPS://EXAMPLE.COM/a x", []string{"HTTPS://EXAMPLE.COM/a -> https://EXAMPLE.COM/a"}, nil},

		// ホスト
		{"4 点の無いホスト", "http://localhost:8080/a x", []string{"http://localhost:8080/a"}, nil},
		{"4 IP アドレス", "http://127.0.0.1:8080 x", []string{"http://127.0.0.1:8080"}, nil},
		{"5 下線のあるホスト", "https://example.a_b x", nil, nil},
		{"5 下線のあるホスト", "www.a_b.com x", nil, nil},
		{"5 ホストが無い", "https:// x", nil, nil},
		{"5 点で始まる", "https://.com x", nil, nil},
		{"6 ftp", "ftp://example.com/a x", nil, nil},

		// 終わり
		{"7 後ろの記号", "https://example.com/a; x", a, nil},
		{"7 後ろの記号", "https://example.com/a' x", a, nil},
		{"7 後ろの記号", `https://example.com/a" x`, a, nil},
		{"7 後ろの記号", "https://example.com/a.,:!?*_~ x", a, nil},
		{"8 対の無い括弧", "(https://example.com/a) x", a, nil},
		{"8 対のある括弧", "https://example.com/a_(b)) x", []string{"https://example.com/a_(b)"}, nil},
		{"9 後ろの文字参照", "https://example.com/a&amp; x", a, nil},
		{"9 中の文字参照は綴りのまま", "https://example.com/?a=1&amp;b=2 x", []string{"https://example.com/?a=1&amp;b=2"}, nil},
		{"10 中の記号を書式にしない", "サイト：https://example.com/__init__.py x", []string{"https://example.com/__init__.py"}, nil},
		{"10 中の記号を書式にしない", "https://example.com/a**b** x", []string{"https://example.com/a**b"}, nil},
		{"11 縦棒", "https://example.com/a|b x", []string{"https://example.com/a|b -> https://example.com/a%7Cb"}, nil},
		{"11 セルの中の縦棒", "| 列 |\n| --- |\n| https://example.com/a\\|b |", []string{"https://example.com/a|b -> https://example.com/a%7Cb"}, nil},

		// ASCII でない文字の手前で終わる（既定の表示）・空白まで続く（GitHub view）
		{"12 日本語が続く", "https://example.com/aを見る x", a, []string{"https://example.com/aを見る"}},
		{"12 全角の括弧で囲む", "（https://example.com/a） x", a, []string{"https://example.com/a）"}},
		{"12 句点", "https://example.com/a。次 x", a, []string{"https://example.com/a。次"}},
		{"12 手前の記号も落とす", "https://example.com/a.を x", a, []string{"https://example.com/a.を"}},
		{"12 開きの括弧を残さない", "https://example.com/a(日本語) x", a, []string{"https://example.com/a(日本語)"}},
		{"12 日本語のパス", "https://example.com/wiki/日本語 x", []string{"https://example.com/wiki/"}, []string{"https://example.com/wiki/日本語"}},
		{"12 www.", "www.example.com/aを見る x", www, []string{"www.example.com/aを見る"}},
		{"12 行の終わりで終わる", "https://example.com/aを\n見る x", a, []string{"https://example.com/aを"}},
		{"12 太字の中", "**https://example.com/aを見る** x", a, []string{"https://example.com/aを見る"}},
		{"12 見出し", "# https://example.com/aを見る", a, []string{"https://example.com/aを見る"}},
		{"12 ホストの中の円記号", `https://example.com\n x`, []string{"https://example.com"}, []string{`https://example.com\n`}},
		{"13 日本語のホスト", "https://日本語.jp/a x", nil, []string{"https://日本語.jp/a"}},
		{"14 飲み込んだ範囲の中の URL", "https://example.com/aとhttps://example.com/b x",
			[]string{"https://example.com/a", "https://example.com/b"}, []string{"https://example.com/aとhttps://example.com/b"}},
		{"14 範囲を入れ子にしない", "https://example.com/aとhttps://example.com/bを見る x",
			[]string{"https://example.com/a", "https://example.com/b"}, []string{"https://example.com/aとhttps://example.com/bを見る"}},
		{"15 飲み込んだ範囲の中の書式", "https://example.com/aを**見る**よ x", a, []string{"https://example.com/aを**見る**よ"}},
		{"15 生 HTML のタグで終わる", "https://example.com/aを<b>見る</b>よ x", a, []string{"https://example.com/aを"}},

		// www. の始まり
		{"16 空白の後ろ", "x www.example.com/a x", www, nil},
		{"16 全角の記号の直後", "サイト：www.example.com/a x", www, nil},
		{"16 引用符の直後", `"www.example.com/a" x`, www, nil},
		{"16 ポート", "www.example.com:8080/a x", []string{"www.example.com:8080/a -> http://www.example.com:8080/a"}, nil},
		{"16 www. だけ", "www. x", []string{"www -> http://www"}, nil},
		{"17 日本語の直後", "日本語www.example.com/a x", nil, nil},
		{"17 長音の直後", "サイトーwww.example.com/a x", nil, nil},
		{"17 英数字の直後", "1www.example.com/a wwww.example.com/a x", nil, nil},

		// 角括弧と、リンク・コードの中
		{"18 リンクでない角括弧", "[https://example.com/a] x", a, nil},
		{"18 リンクでない角括弧", "[www.example.com/a] x", www, nil},
		{"18 リンクでない角括弧の中の日本語", "[https://example.com/a）を見る] x", a, []string{"https://example.com/a）を見る"}},
		{"19 リンクの中", "[x：https://example.com/a](https://b.example/) x", []string{"x：https://example.com/a -> https://b.example/"}, nil},
		{"19 画像の代替テキスト", "![x：https://example.com/a](a.png) x", nil, nil},
		{"19 コード", "`サイト：https://example.com/a` x", nil, nil},
		{"19 山括弧", "サイト：<https://example.com/aを> x", []string{"https://example.com/aを -> https://example.com/a%E3%82%92"}, nil},
		{"20 コロンをエスケープしたもの", `http\://example.com/a x`, []string{"http://example.com/a"}, nil},
	})
}

// TestRender_BareEmails は、裸のメールアドレスを検証する（UT-235 のケース 21〜23）。
func TestRender_BareEmails(t *testing.T) {
	foo := []string{"foo@example.com -> mailto:foo@example.com"}
	runBareLinkCases(t, []bareLinkCase{
		{"21 空白の後ろ", "x foo@example.com x", foo, nil},
		{"21 全角の記号の直後", "サポート：foo@example.com x", foo, nil},
		{"21 日本語の直後", "日本語foo@example.com x", foo, nil},
		{"21 日本語が続く", "foo@example.comを見る x", foo, nil},
		{"21 角括弧の中", "[foo@example.com] x", foo, nil},
		{"21 記号の入ったもの", "a.b-c_d+e@example.co.jp. x", []string{"a.b-c_d+e@example.co.jp -> mailto:a.b-c_d+e@example.co.jp"}, nil},
		{"21 エスケープの入ったもの", `foo\_bar@example.com x`, []string{"foo_bar@example.com -> mailto:foo_bar@example.com"}, nil},
		{"21 mailto: の付いたもの", "連絡先：mailto:foo@example.com x", []string{"mailto:foo@example.com"}, nil},
		{"21 2 つ目の @ から", "foo@bar@example.com x", []string{"bar@example.com -> mailto:bar@example.com"}, nil},
		{"22 点が無い", "foo@example x", nil, nil},
		{"22 数字で終わる", "foo@example.1 foo@example.com-1 x", nil, nil},
		{"22 名前が無い", "@example.com x", nil, nil},
		{"22 xmpp:", "xmpp:foo@example.com x", nil, nil},
		{"23 リンクの中", "[a foo@example.com](https://b.example/) x", []string{"a foo@example.com -> https://b.example/"}, nil},
	})
}

// TestRender_BareLinksInHTML は、生 HTML と Front Matter の中の裸の URL を検証する（UT-235 のケース 24〜31）。
func TestRender_BareLinksInHTML(t *testing.T) {
	a := []string{"https://example.com/a"}
	www := []string{"www.example.com/a -> http://www.example.com/a"}
	runBareLinkCases(t, []bareLinkCase{
		{"24 表のセル", "<table><tr><td>https://example.com/a</td></tr></table>", a, nil},
		{"24 全角の記号の直後", "<div>サイト：https://example.com/a x</div>", a, nil},
		{"24 www.", "<div>www.example.com/a x</div>", www, nil},
		{"24 summary と details", "<details><summary>https://example.com/s</summary>https://example.com/a</details>",
			[]string{"https://example.com/s", "https://example.com/a"}, nil},
		{"24 段落の中の samp", "x <samp>www.example.com/a</samp> x", www, nil},
		{"24 段落の中の tt（4.279.0。BUG-205）", "x <tt>www.example.com/a</tt> x", www, nil},
		{"24 HTML のブロックの中の tt", "<div><tt>www.example.com/a</tt></div>", www, nil},
		{"25 pre", "<pre>https://example.com/a x</pre>", nil, nil},
		{"25 code と kbd", "<div><code>https://example.com/a</code> <kbd>https://example.com/a</kbd></div>", nil, nil},
		{"25 段落の中の code と kbd の www.", "x <code>：www.example.com/a</code> <kbd>[https://example.com/a]</kbd> x", nil, nil},
		{"25 a", `<div><a href="https://b.example/">https://example.com/a</a></div>`, []string{"https://example.com/a -> https://b.example/"}, nil},
		{"25 属性の値", `<div title="https://example.com/a">x</div>`, nil, nil},
		{"25 メール", "<div>foo@example.com x</div>", nil, nil},
		{"25 点の無いホスト", "<div>http://localhost:8080/a x</div>", nil, nil},
		{"25 日本語のホスト", "<div>https://日本語.jp/a x</div>", nil, nil},
		{"26 閉じの全角の括弧を落とす", "<div>（https://example.com/a） x</div>", a, nil},
		{"26 記号と括弧を繰り返し落とす", `<div>("https://example.com/a.")) x</div>`, a, nil},
		{"26 閉じのかぎ括弧", "<div>「https://example.com/a」 x</div>", a, nil},
		{"26 対のある括弧は残す", "<div>https://example.com/a(b) x</div>", []string{"https://example.com/a(b)"}, nil},
		{"26 全角の空白で終わる", "<div>https://example.com/a　次 x</div>", a, nil},
		{"26 後ろの記号", "<div>https://example.com/a.!?,:; x</div>", a, nil},
		{"26 星と下線は残す", "<div>https://example.com/a*_ x</div>", []string{"https://example.com/a*_"}, nil},
		{"26 文字参照を解いた文字", "<div>https://example.com/?a=1&amp;b=2 x</div>", []string{"https://example.com/?a=1&b=2"}, nil},
		{"26 後ろの &lt;", "<div>&lt;https://example.com/a&gt; x</div>", a, nil},
		{"27 日本語が続く", "<div>https://example.com/a）を見る x</div>", a, []string{"https://example.com/a）を見る"}},
		{"27 www. に日本語が続く", "<div>www.example.com/aを見る x</div>", www, []string{"www.example.com/aを見る"}},
		{"27 飲み込んだ範囲の中の URL", "<div>https://example.com/a、www.example.com/aを見る x</div>",
			[]string{"https://example.com/a", "www.example.com/a -> http://www.example.com/a"}, []string{"https://example.com/a、www.example.com/aを見る"}},
		{"28 文字で出すタグの中", `x <iframe src="https://example.com/a" width="1"></iframe> x`, a, nil},
		{"29 a の中の URL は中のほうがリンクになる", `x <a href="https://b.example/">https://example.com/a</a> x`, a, nil},
	})

	// ケース 30: Front Matter の表の値の URL はリンク、メールは文字。原文はどちらも文字。
	t.Run("30 Front Matter（YAML）", func(t *testing.T) {
		def, gh, out := bareLinksOf(t, "---\nurl: https://example.com/a\nlist: [www.example.com/a]\nmail: foo@example.com\n---\n\n# T\n")
		want := []string{"https://example.com/a", "www.example.com/a -> http://www.example.com/a"}
		if !slices.Equal(def, want) || !slices.Equal(gh, want) {
			t.Errorf("リンク = %q / %q, want %q\n出力: %s", def, gh, want, out)
		}
	})
	// ケース 31: TOML の本文の部分（GitHub view）は本文と同じ。表は値の引用符の中の URL がリンクになる。
	t.Run("31 Front Matter（TOML）", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, tomlFM(`url = "https://example.com/a"`)+"# T\n")
		for _, class := range []string{"front-matter-table", "front-matter-body"} {
			as := domByTag(domByClass(fm, "div", class)[0], "a")
			if len(as) != 1 || domText(as[0]) != "https://example.com/a" {
				t.Errorf("%s のリンクが %d 個\n出力: %s", class, len(as), res.HTML)
			}
		}
	})
}

// TestRender_BareLinkShape は、出力の形を検証する（UT-235 のケース 32〜35）。
func TestRender_BareLinkShape(t *testing.T) {
	const k = testRefKey
	for _, tt := range []struct{ name, src, want string }{
		{"32 広い範囲の span", "見る：https://example.com/aを見る x",
			`見る：<span data-link-github="` + k + `:https://example.com/aを見る"><a href="https://example.com/a" data-link="` + k + `:https://example.com/a">https://example.com/a</a>を見る</span> x`},
		{"32 既定ではリンクにしないもの", "https://日本語.jp x",
			`<span data-link-github="` + k + `:https://日本語.jp">https://日本語.jp</span> x`},
		{"33 生 HTML の中", "<div>www.example.com/aを見る x</div>",
			`<div><span data-link-github="` + k + `:www.example.com/aを見る"><a href="http://www.example.com/a" data-link="` + k + `:www.example.com/a">www.example.com/a</a>を見る</span> x</div>`},
		{"34 飲み込む範囲にかかる太字の手前で止める", "https://example.com/aを**見る 強い**よ x",
			`<span data-link-github="` + k + `:https://example.com/aを**見る"><a href="https://example.com/a" data-link="` + k + `:https://example.com/a">https://example.com/a</a>を</span><strong>見る 強い</strong>よ x`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if res, _ := renderWithKey(t, tt.src, k); !strings.Contains(res.HTML, tt.want) {
				t.Errorf("出力に無い: %s\n出力: %s", tt.want, res.HTML)
			}
		})
	}
	t.Run("35 鍵が空なら目印を付けない", func(t *testing.T) {
		for _, src := range []string{"https://example.com/aを見る", "<div>https://example.com/aを見る</div>"} {
			if got := render(t, src); !strings.Contains(got, `<a href="https://example.com/a">https://example.com/a</a>を見る`) {
				t.Errorf("目印の無い形ではない\n出力: %s", got)
			}
		}
	})
	// 空白の無い長い 1 行。URL ごとに行の終わりまで見る実装は、時間が URL の数の 2 乗に伸びる（UT-213 と同じ打ち切り）
	for _, unit := range []string{"https://a.bあ", "(www.a.bあ", "、https://あ"} {
		for _, wrap := range []string{"", "<div>"} {
			t.Run("37 長い 1 行 "+wrap+unit, func(t *testing.T) {
				if _, err := renderWithin(t, wrap+strings.Repeat(unit, longCount(1<<19/len(unit))), Options{RefKey: k}, renderLimit()); err != nil {
					t.Error(err)
				}
			})
		}
	}
	t.Run("36 数式とコードの中は変えない", func(t *testing.T) {
		src := "<div>x</div>\n\n$x：https://example.com/a$ と ```www.example.com```\n\n$$\nhttps://example.com/a\n$$\n\n```mermaid\nA[：www.example.com/a]\n```\n"
		if def, gh, out := bareLinksOf(t, src); len(def)+len(gh) != 0 {
			t.Errorf("リンクになった: %q %q\n出力: %s", def, gh, out)
		}
	})
}
