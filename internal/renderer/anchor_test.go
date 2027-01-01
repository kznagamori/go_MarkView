package renderer

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestSlug は GitHub 互換のスラッグ生成規則を検証する
// （UT-202。根拠: MD-021 / IMP-117）。
//
// インライン記法を含む見出し（UT-202 ケース 8・9）は AST が要るため、
// TestRender_HeadingID が担当する。
func TestSlug(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		// UT-202 ケース 10: 何も残らない見出し（境界値を先に置く。UT-013）
		{"空文字", "", ""},
		{"記号のみ", "???", ""},

		// UT-202 ケース 1・2: 小文字化と記号の除去
		{"英語の見出し", "Hello World", "hello-world"},
		{"アポストロフィと疑問符を除去する", "What's New?", "whats-new"},

		// UT-202 ケース 3: 非 ASCII は保持する
		{"日本語の見出し", "概要", "概要"},

		// UT-202 ケース 4: 空白 1 つにつきハイフン 1 つ。**まとめない**（MD-021 の 3）
		{"空白 1 つにつきハイフン 1 つ", "a b", "a-b"},
		{"連続する空白はまとめない", "a   b", "a---b"},

		// UT-202 ケース 10・11: 全角の記号は除去し、その跡の空白は詰めない。
		// **本仕様書 90 章のアンカーがこれに当たる。** 2 つの規則が両方
		// そろって初めて #903-正引き要求--実装表示 が解決する。
		{"全角の括弧・矢印・中黒を除去する", "正引き（要求 → 実装・表示）", "正引き要求--実装表示"},
		{"記号を落とした跡の空白は詰めない", "a ! b", "a--b"},
		{"全角の読点・句点を除去する", "概要、詳細。", "概要詳細"},

		// UT-202 ケース 5: 数字と記号と日本語の組み合わせ
		{"番号付きの日本語見出し", "1. はじめに", "1-はじめに"},

		// UT-202 ケース 6: - と _ は残す
		{"アンダースコアとハイフンは保持する", "foo_bar-baz", "foo_bar-baz"},

		// UT-090 に従って追加した境界値
		{"大文字を小文字にする", "ABC", "abc"},
		// UT-202 ケース 12・22: ハイフンにするのは半角空白だけ。ほかの空白は落とす（MD-021 の 3。4.199.0。BUG-138）
		{"全角空白は落とす", "概要\u3000詳細", "概要詳細"},
		{"タブは落とす", "a\tb", "ab"},
		{"改行しない空白は落とす", "a\u00a0b", "ab"},
		{"EM SPACE は落とす", "a\u2003b", "ab"},

		// UT-202 ケース 23: 前後の半角空白も落とさない（MD-021 の 3。4.199.0。BUG-138）。見出しの中の画像の隣に残る
		{"前後の空白もハイフンにする", "  a ", "--a-"},

		// UT-202 ケース 18: İ の小文字は i と U+0307 の 2 文字（MD-021 の 2。4.199.0。BUG-138）
		{"点のある大文字の I", "İçindekiler", "i\u0307çindekiler"},
		{"語の終わりのシグマ", "ΟΔΟΣ ΑΒΓ", "οδοσ-αβγ"},

		// UT-202 ケース 19: 結合文字を残す（MD-021 の 4。4.199.0。BUG-138）。\ufe0f は異体字セレクタ、\u20e3 は囲み
		{"異体字セレクタ", "\u26a0\ufe0f 注意", "\ufe0f-注意"},
		{"キーキャップ", "1\ufe0f\u20e3 初め", "1\ufe0f\u20e3-初め"},
		{"濁点を分けた仮名", "か\u3099く", "か\u3099く"},
		{"タイ語の母音と声調", "การติดตั้ง", "การติดตั้ง"},
		{"ヒンディー語の母音", "हिन्दी", "हिन्दी"},

		// UT-202 ケース 20: 文字として使う数字・記号と、語をつなぐ記号を残す（MD-021 の 4。4.199.0。BUG-138）
		{"ローマ数字", "Ⅰ 概要", "ⅰ-概要"},
		{"漢数字のゼロ", "二〇二六年", "二〇二六年"},
		{"丸で囲んだ英字", "Ⓐ 案", "ⓐ-案"},
		{"全角の下線", "全角＿下線", "全角＿下線"},
		{"ゼロ幅接合子", "\U0001f468\u200d\U0001f4bb 開発", "\u200d-開発"},
		{"ゼロ幅非接合子", "می\u200cخواهم", "می\u200cخواهم"},

		// UT-202 ケース 21: 残さない数（MD-021 の 4）。ケース 20 を「数なら残す」と広げすぎないため
		{"丸で囲んだ数字", "① 手順", "-手順"},
		{"上付きの数字と分数", "m² と ½", "m-と-"},
		{"日本語と英語の混在", "日本語 と English", "日本語-と-english"},
		{"末尾の記号を除去する", "Note:", "note"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newSlugger().Slug(tt.in); got != tt.want {
				t.Errorf("Slug(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestSlugger_Duplicates は重複した見出しへの連番付与を検証する
// （UT-202 ケース 7。根拠: MD-021 / IMP-117）。
func TestSlugger_Duplicates(t *testing.T) {
	s := newSlugger()

	for i, want := range []string{"test", "test-1", "test-2", "test-3"} {
		if got := s.Slug("Test"); got != want {
			t.Errorf("%d 回目の Slug(\"Test\") = %q, want %q", i+1, got, want)
		}
	}

	// 連番は文書ごとに数え直す。slugger は変換 1 回ごとに作られる。
	if got := newSlugger().Slug("Test"); got != "test" {
		t.Errorf("別の slugger での Slug(\"Test\") = %q, want %q", got, "test")
	}
}

// TestSlugger_EmptyIsNotNumbered は、アンカーを持たない見出しが連番を
// 消費しないことを検証する（UT-202 ケース 10 の固定した扱い）。
//
// 空文字に連番を振ると id="-1" のような、利用者が辿れないアンカーが残る。
func TestSlugger_EmptyIsNotNumbered(t *testing.T) {
	s := newSlugger()

	for i := range 3 {
		if got := s.Slug(""); got != "" {
			t.Errorf("%d 回目の Slug(\"\") = %q, want %q", i+1, got, "")
		}
	}
}

// TestRender_HeadingID は、見出しに ID が付くこととインライン記法の除去を
// 検証する（UT-202 ケース 7〜9。根拠: MD-021, AR-053 / IMP-117）。
//
// id 属性の値は user-content- + スラッグである（AR-053）。スラッグそのものは
// TestSlug が見る。
func TestRender_HeadingID(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string // 出力 HTML に含まれること
	}{
		// UT-202 ケース 8・9: インライン記法を除いてからスラッグにする
		{"強調を除去する", "## **強調**を含む", []string{`<h2 id="user-content-強調を含む">`}},
		{"コードスパンを除去する", "## `code` を含む", []string{`<h2 id="user-content-code-を含む">`}},
		{"リンクを除去する", "## [GitHub](https://github.com) の話", []string{`<h2 id="user-content-github-の話">`}},

		// UT-202 ケース 7: 同一文書内の重複
		{
			name: "同じ見出しが 3 回",
			in:   "# Test\n# Test\n# Test",
			want: []string{`<h1 id="user-content-test">`, `<h1 id="user-content-test-1">`, `<h1 id="user-content-test-2">`},
		},

		// UT-202 ケース 10: アンカーを持たない見出しには id を出さない
		{"空の見出しに id を付けない", "#\n\npara", []string{"<h1></h1>"}},

		// UT-202 ケース 13: 空の見出しが 2 つ。2 つ目にも連番を付けない（IMP-117 の 5・6。4.78.0）
		{"空の見出しが 2 つ", "#\n\n#\n", []string{"<h1></h1>\n<h1></h1>"}},

		// UT-202 ケース 14: 生 HTML のタグを除き、中の文字だけを残す（MD-021 の 1。4.78.0）。
		// 修飾（FR-146, FR-147）を付けてもアンカーが変わらない。
		{"del のタグを除く", "## a<del>b</del>c", []string{`<h2 id="user-content-abc">`}},
		{"色の span のタグを除く", "## <span style=\"color: #d1242f\">赤</span>い", []string{`<h2 id="user-content-赤い">`}},

		// UT-202 ケース 15: 文字参照とエスケープを解いてから記号を除く（MD-021 の 1・3・4。4.78.0）。
		// & を落とした跡の空白は詰めない。
		{"文字参照を解いてから除く", "## A &amp; B", []string{`<h2 id="user-content-a--b">`}},
		{"エスケープを解いてから除く", "## a\\*b", []string{`<h2 id="user-content-ab">`}},

		// UT-202 ケース 16: インラインコードの中の文字参照は解かない（MD-021 の 1。4.84.0。利用者の判断）。
		{"インラインコードの中の文字参照", "## `&amp;`", []string{`<h2 id="user-content-amp">`}},
		{"インラインコードの中の文字参照 2", "## a `&lt;b&gt;` c", []string{`<h2 id="user-content-a-ltbgt-c">`}},

		// UT-202 ケース 18・19: id 属性にも、結合文字がそのまま出る（サニタイズが落とさない。4.199.0。BUG-138）
		{"点のある大文字の I", "## İçindekiler", []string{"<h2 id=\"user-content-i\u0307çindekiler\">"}},
		{"異体字セレクタ", "## 1\ufe0f\u20e3 初め", []string{"<h2 id=\"user-content-1\ufe0f\u20e3-初め\">"}},

		// UT-202 ケース 23・24: 画像の代替テキストは数えない。隣の空白は残る（MD-021 の 1・3。4.199.0。BUG-138）
		{"画像で始まる見出し", "## ![logo](a.png) Bar", []string{`<h2 id="user-content--bar">`}},
		{"画像で終わる見出し", "## Bar ![Build Status](a.png)", []string{`<h2 id="user-content-bar-">`}},
		{"リンクの中の画像", "## [![CI](a.png)](https://example.com) Bar", []string{`<h2 id="user-content--bar">`}},
		{"画像が 2 つだけ", "## ![a](a.png) ![b](b.png)", []string{`<h2 id="user-content--">`}},
		{"画像が 1 つだけ", "## ![logo](a.png)", []string{"<h2><img "}},
		{"生 HTML の画像", "## <img src=\"a.png\" alt=\"logo\"> Bar", []string{`<h2 id="user-content--bar">`}},

		// UT-202 ケース 25: 絵文字のショートコードは、コロンを除いた名前を数える（MD-021 の 1。4.199.0。BUG-138）
		{"ショートコード", "## :rocket: Foo", []string{`<h2 id="user-content-rocket-foo">`}},
		{"記号のあるショートコード", "## :+1: Foo", []string{`<h2 id="user-content-1-foo">`}},
		{"知らないショートコード", "## :no_such_emoji: Foo", []string{`<h2 id="user-content-no_such_emoji-foo">`}},

		// UT-202 ケース 26: 数式は、書かれたとおりの中身を数える（MD-021 の 1。4.199.0。BUG-138）
		{"数式", "## $O(\\log N)$ の話", []string{`<h2 id="user-content-olog-n-の話">`}},

		// UT-202 ケース 27: 脚注の参照は、画面に出る番号を数える（MD-021 の 1。4.199.0。BUG-138）。番号は参照の順
		{"脚注の参照", "本文[^b]\n\n## Usage[^a][^b]\n\n[^a]: x\n[^b]: y", []string{`<h2 id="user-content-usage21">`}},

		// UT-202 ケース 28: 文字で出すタグ（tagfilter の 9 つ。MD-072）は、タグの文字も数える（MD-021 の 1。4.299.0。BUG-222）
		{"文字で出すタグ", "## The <title> element", []string{`<h2 id="user-content-the-title-element">The &lt;title&gt; element</h2>`}},
		{"文字で出すタグだけ", "# <script></script>", []string{`<h1 id="user-content-scriptscript">`}},
		{"属性のある、文字で出すタグ", "## x <script src=\"a.js\"></script> y", []string{`<h2 id="user-content-x-script-srcajsscript-y">`}},
		{"大文字の閉じのタグ", "## a </STYLE > b", []string{`<h2 id="user-content-a-style--b">`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.in)

			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("出力に %q が含まれていない\n出力: %s", want, got)
				}
			}
		})
	}
}

// TestRender_Headings は見出しの抽出を検証する
// （UT-203。根拠: FR-040 / IMP-110, IMP-117）。
func TestRender_Headings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Heading
	}{
		// UT-203 ケース 5: 見出しがない場合は nil ではなく空スライス
		{
			name: "見出しのない文書",
			in:   "para\n\npara2",
			want: []Heading{},
		},

		// UT-203 ケース 3: コードブロック内は見出しではない
		{
			name: "コードブロック内の # は見出しではない",
			in:   "```\n# not heading\n```",
			want: []Heading{},
		},

		// UT-203 ケース 1: レベルと順序
		{
			name: "3 レベルの見出し",
			in:   "# A\n## B\n### C",
			want: []Heading{
				{Level: 1, Text: "A", ID: "user-content-a"},
				{Level: 2, Text: "B", ID: "user-content-b"},
				{Level: 3, Text: "C", ID: "user-content-c"},
			},
		},

		// UT-203 ケース 2: レベルの飛びは補正しない
		{
			name: "レベルが飛んでいても補正しない",
			in:   "# A\n### C",
			want: []Heading{
				{Level: 1, Text: "A", ID: "user-content-a"},
				{Level: 3, Text: "C", ID: "user-content-c"},
			},
		},

		// UT-203 ケース 4: プレーンテキスト化
		{
			name: "強調を含む見出し",
			in:   "## **強調**見出し",
			want: []Heading{{Level: 2, Text: "強調見出し", ID: "user-content-強調見出し"}},
		},

		// UT-203 ケース 6: Setext 形式
		{
			name: "Setext 形式の見出し",
			in:   "A\n===",
			want: []Heading{{Level: 1, Text: "A", ID: "user-content-a"}},
		},

		// UT-090 に従って追加した境界値
		{
			name: "引用の中の見出しも拾う",
			in:   "> # A",
			want: []Heading{{Level: 1, Text: "A", ID: "user-content-a"}},
		},
		{
			// 自動リンクは子を持たないため、ラベルを直接拾う必要がある。
			name: "自動リンクの見出し",
			in:   "## https://example.com",
			want: []Heading{{Level: 2, Text: "https://example.com", ID: "user-content-httpsexamplecom"}},
		},
		{
			// 絵文字のショートコードは専用のノードになる（IMP-147）。アンカーには名前が入る（UT-202 ケース 25。
			// 4.199.0。BUG-138）。見出しの文字には絵文字の字が入る（UT-203 ケース 10。4.201.0。BUG-140）。
			name: "絵文字を含む見出し",
			in:   "## :sparkles: A\n\n## :warning: A",
			want: []Heading{
				{Level: 2, Text: "✨ A", ID: "user-content-sparkles-a"},
				{Level: 2, Text: "\u26a0\ufe0f A", ID: "user-content-warning-a"}, // 字の後ろの U+FE0F がスラッグに残らない
			},
		},
		{
			// UT-203 ケース 24: 数式は書いたとおりの中身を出す（FR-040。4.201.0。BUG-140）
			name: "数式を含む見出し",
			in:   "## 計算量 $O(n)$\n\n## $a<b$ と `$x$`\n\n## [:rocket: $x$](a.md)",
			want: []Heading{
				{Level: 2, Text: "計算量 O(n)", ID: "user-content-計算量-on"},
				{Level: 2, Text: "a<b と $x$", ID: "user-content-ab-と-x"},
				{Level: 2, Text: "🚀 x", ID: "user-content-rocket-x"},
			},
		},
		{
			// UT-203 ケース 25: 代替テキストの中のショートコードは文字のまま（本文の alt も同じ。4.208.0。BUG-147）、数式は
			// 本文の alt にも入らない（画像だけの見出しで見る。4.215.0。BUG-154）。脚注の番号は出さない
			name: "代替テキストの中の絵文字と、脚注の参照",
			in:   "## ![:rocket: $x$ logo](a.png)\n\n## 使い方[^1]\n\n[^1]: n",
			want: []Heading{
				{Level: 2, Text: ":rocket: logo", ID: ""},
				{Level: 2, Text: "使い方", ID: "user-content-使い方1"},
			},
		},
		{
			// UT-203 ケース 26: 行のつなぎ目は、見出しの文字では半角空白 1 つ、スラッグでは無し
			name: "2 行以上の見出し",
			in:   "Foo\nbar\n===\n\nA $x$\n:rocket:\nB\n---\n\nFoo  \nbar\n===\n\n## A $x$<br>B<BR/>C",
			want: []Heading{
				{Level: 1, Text: "Foo bar", ID: "user-content-foobar"},
				{Level: 2, Text: "A x 🚀 B", ID: "user-content-a-xrocketb"},
				{Level: 1, Text: "Foo bar", ID: "user-content-foobar-1"},
				{Level: 2, Text: "A x B C", ID: "user-content-a-xbc"},
			},
		},
		{
			// UT-203 ケース 10: 画像の代替テキストは、ほかに文字があれば、見出しの文字にもアンカーにも入らない（FR-040。
			// 4.215.0。BUG-154。4.214.0 までは見出しの文字に入れていた）
			name: "画像を含む見出し",
			in:   "## ![logo](a.png) Bar",
			want: []Heading{{Level: 2, Text: "Bar", ID: "user-content--bar"}},
		},
		{
			// UT-203 ケース 27: 画像だけの見出しは、代替テキストを見出しの文字にする。HTML で書いた画像も同じ（FR-040。
			// 4.215.0。BUG-154）。アンカーには入らない（MD-021 の 1）
			name: "画像だけの見出し",
			in: `# <img alt="ロゴ" src="a.png">` + "\n\n" +
				`## <IMG SRC="a.png" ALT='A &amp; "B"'/>` + "\n\n" +
				`## [<img src="a.png" alt="x">](b.md) <a href="c.md"><img src="a.png" alt="y"></a>` + "\n\n" +
				`## <image src="a.png" alt="z">` + "\n\n" +
				`## <img src="a.png" alt=":rocket: $x$">` + "\n\n" +
				"<img\nsrc=\"a.png\" alt=\"a\nb\">\n---\n\n" +
				`## ![a](a.png) <img src="b.png" alt="b">[^1]` + "\n\n" +
				`## &nbsp;<img src="a.png" alt="c">` + "\n\n[^1]: n",
			want: []Heading{
				{Level: 1, Text: "ロゴ", ID: ""},
				{Level: 2, Text: `A & "B"`, ID: ""},
				{Level: 2, Text: "x y", ID: "user-content--"},
				{Level: 2, Text: "z", ID: ""},
				{Level: 2, Text: ":rocket: $x$", ID: ""},
				{Level: 2, Text: "a b", ID: ""},
				{Level: 2, Text: "a b", ID: "user-content--1"},
				{Level: 2, Text: "\u00a0c", ID: ""},
			},
		},
		{
			// UT-203 ケース 28: ほかに文字があれば、代替テキストを入れない。画像を除いた跡の空白は詰める
			name: "画像と文字のある見出し",
			in: `## <img src="a.png" alt="x"> A` + "\n\n" +
				"## A ![x](a.png) B\n\n" +
				`## 14.1<img src="a.png" alt="Spacer">An overview` + "\n\n" +
				"## :rocket: ![x](a.png)\n\n" +
				"## $x$ ![y](a.png)\n\n" +
				"## `c` ![y](a.png)",
			want: []Heading{
				{Level: 2, Text: "A", ID: "user-content--a"},
				{Level: 2, Text: "A B", ID: "user-content-a--b"},
				{Level: 2, Text: "14.1An overview", ID: "user-content-141an-overview"},
				{Level: 2, Text: "🚀", ID: "user-content-rocket-"},
				{Level: 2, Text: "x", ID: "user-content-x-"},
				{Level: 2, Text: "c", ID: "user-content-c-"},
			},
		},
		{
			// UT-203 ケース 29: 画像として出ないものの alt は使わない
			name: "画像ではないものの alt",
			in: `## <!-- <img src="a.png" alt="x"> -->` + "\n\n" +
				`## <image alt="x">` + "\n\n" +
				`## <span alt="x"></span></img>` + "\n\n" +
				`## <img src="a.png">` + "\n\n" +
				`## ![a <img src="b.png" alt="x"> b](a.png)`,
			want: []Heading{{Level: 2}, {Level: 2}, {Level: 2}, {Level: 2}, {Level: 2, Text: "a b"}},
		},
		{
			// UT-203 ケース 32: 文字で出すタグ（tagfilter の 9 つ。MD-072）は、画面に出る文字を入れる（FR-040, MD-021 の 1。
			// 4.299.0。BUG-222）。画面に出ない所（代替テキスト・ほかのタグの属性・注釈）のものは入れない
			name: "文字で出すタグのある見出し",
			in: "## The <title> element\n\n" +
				"# <script></script>\n\n" +
				"## `<title>` と <title x=\"&amp;\\*\">:rocket:</title>\n\n" +
				"a <title\nx>b</title>\n---\n\n" +
				"## <title x=\"<b>\">c\n\n" +
				"## ![a <title> b](a.png)\n\n" +
				"## <span title=\"<title>\">d</span><!-- <title> -->\n\n" +
				"## <img src=\"a.png\" alt=\"<title>\">",
			want: []Heading{
				{Level: 2, Text: "The <title> element", ID: "user-content-the-title-element"},
				{Level: 1, Text: "<script></script>", ID: "user-content-scriptscript"},
				{Level: 2, Text: `<title> と <title x="&\*">:rocket:</title>`, ID: "user-content-title-と-title-xrockettitle"},
				{Level: 2, Text: "a <title x>b</title>", ID: "user-content-a-titlexbtitle"},
				{Level: 2, Text: `<title x="">c`, ID: "user-content-title-xc"},
				{Level: 2, Text: "a b", ID: ""},
				{Level: 2, Text: "d", ID: "user-content-d"},
				{Level: 2, Text: "<title>", ID: ""}, // 画像だけの見出しの代替テキスト（ケース 27）。アンカーには入らない
			},
		},
		{
			name: "レベル 6 の見出し",
			in:   "###### F",
			want: []Heading{{Level: 6, Text: "F", ID: "user-content-f"}},
		},
		{
			name: "アンカーを持たない見出しは ID が空になる",
			in:   "# ???",
			want: []Heading{{Level: 1, Text: "???", ID: ""}},
		},
		{
			// UT-203 ケース 8: 生 HTML のタグを除き、文字参照を解く（MD-021 の 1、IMP-117。4.78.0）。
			// アウトラインに &amp; を出さない。
			name: "生 HTML のタグと文字参照を含む見出し",
			in:   "## <del>a</del> &amp; b",
			want: []Heading{{Level: 2, Text: "a & b", ID: "user-content-a--b"}},
		},
		{
			// UT-203 ケース 8 の 2 つ目: エスケープも解く（MD-021 の 1、IMP-117 の 1。4.84.0）。
			// goldmark の文字のノードはエスケープを書かれたとおり（\*）に持つ（実測）。スラッグは記号を
			// 落とすため UT-202 のケース 15 では見えず、見出しの文字（アウトライン）にだけ出る。
			name: "エスケープを含む見出し",
			in:   "## a\\*b",
			want: []Heading{{Level: 2, Text: "a*b", ID: "user-content-ab"}},
		},
		{
			// UT-202 ケース 16: インラインコードの中の文字参照は解かない（MD-021 の 1、IMP-117 の 1。4.84.0）。
			// 本文で文字どおりに表示される文字と同じにする。解くと Text が & になり、アンカーも失う。
			name: "インラインコードの中の文字参照",
			in:   "## `&amp;`\n\n## a `&lt;b&gt;` c",
			want: []Heading{
				{Level: 2, Text: "&amp;", ID: "user-content-amp"},
				{Level: 2, Text: "a &lt;b&gt; c", ID: "user-content-a-ltbgt-c"},
			},
		},
		{
			// UT-203 ケース 9: 数値の文字参照は描画（goldmark の Writer）と同じ規則で解く（10 進は基数 10、
			// 16 進は 6 桁まで。4.86.0。独立したレビューの指摘——`&#065;` を 8 進と読み `5` にし、16 進の
			// 7 桁も解いていた）。スラッグも画面の文字から作る。
			name: "数値の文字参照を含む見出し",
			in:   "## &#065;bc &#x0000041;",
			want: []Heading{{Level: 2, Text: "Abc &#x0000041;", ID: "user-content-abc-x0000041"}},
		},
		{
			// UT-203 ケース 9 の 2 つ目: インラインコードの中の改行は半角空白 1 つ（本文の code の中と同じ。
			// 4.86.0。独立したレビューの指摘）。スラッグは変わらない。
			name: "複数行のインラインコードを含む見出し",
			in:   "`a\nb`\n===",
			want: []Heading{{Level: 1, Text: "a b", ID: "user-content-a-b"}},
		},
		{
			// UT-203 ケース 7: ID は user-content- に続く部分が UT-202 の規則と一致する
			// （接頭辞は AR-053。UT-219）
			name: "重複した見出しの ID に連番が付く",
			in:   "# Test\n# Test",
			want: []Heading{
				{Level: 1, Text: "Test", ID: "user-content-test"},
				{Level: 1, Text: "Test", ID: "user-content-test-1"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render(%q) がエラーを返した: %v", tt.in, err)
			}
			if !reflect.DeepEqual(res.Headings, tt.want) {
				t.Errorf("Headings = %+v, want %+v", res.Headings, tt.want)
			}
		})
	}
}

// TestRender_HeadingFilteredTags は、文字で出すタグのある見出しの文字とアンカーが、Markdown で書いても HTML で書いても同じになる
// ことを、9 つのタグで見る（UT-203 ケース 33。根拠: FR-040, MD-021 / IMP-117。4.299.0。BUG-222）。
func TestRender_HeadingFilteredTags(t *testing.T) {
	for _, tag := range []string{"title", "textarea", "style", "xmp", "iframe", "noembed", "noframes", "script", "plaintext"} {
		in := "a <" + tag + ` src="b.c"> d </` + tag + "> e"
		text, slug := in, "user-content-a-"+tag+"-srcbc-d-"+tag+"-e"
		want := []Heading{{Level: 2, Text: text, ID: slug}, {Level: 2, Text: text, ID: slug + "-1"}}

		res, err := New().Render([]byte("## "+in+"\n\n<h2>"+in+"</h2>\n"), Options{})
		if err != nil {
			t.Fatalf("%s: Render がエラーを返した: %v", tag, err)
		}
		if !slices.Equal(res.Headings, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tag, res.Headings, want)
		}
	}
}
