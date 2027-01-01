package renderer

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// yamlFM は Front Matter の中身を --- で囲む（行番号は開きの区切りを 1 行目と数える）。
func yamlFM(body string) string { return "---\n" + body + "\n---\n" }

// TestRender_FrontMatterYAML は YAML の Front Matter の表を検証する
// （UT-228 のケース 1〜17。ケース 19 は TestRender_FrontMatterYAMLEnd。根拠: MD-073, FR-029, UI-057, FR-111 / IMP-125。4.118.0）。
//
// **期待の表は MD-073 の表（いまの GitHub の描き方）による。** 表の形は fmtable_test.go の短い書き方で
// 比べる。ケース 9 と 10・13 は両方向である——9 だけなら「日時らしいものをすべて書き直す」実装が、
// 10・13 だけなら「何も書き直さない」実装が通る。yaml.v3 の Tag（!!timestamp / !!bool）で見分ける
// 実装は、9 の a（時差の前に空白。v3 は !!str と読む）と 11 の a・d（YAML 1.2 では文字）で落ちる。
func TestRender_FrontMatterYAML(t *testing.T) {
	// 表の形（ケース 1〜8・17）。
	for _, tt := range []struct {
		name, body, want string
	}{
		// ケース 1: 縦の表。キーはファイルに書かれた順（並べ替えない）。
		{"1 縦の表", "b: 1\na: 2", "V{b=1;a=2}"},
		// ケース 2: 入れ子の対応表は横の表。
		{"2 入れ子の対応表", "author: {name: n, mail: m}", "V{author=H[name,mail|n,m]}"},
		// ケース 3: リストは見出しの無い 1 行の表。
		{"3 リスト", "tags: [a, b]", "V{tags=R[a,b]}"},
		// ケース 4: リストの中の対応表は、1 行の表のセルの中の横の表。
		{"4 リストの中の対応表", "items: [{a: 1}, {a: 2}]", "V{items=R[H[a|1],H[a|2]]}"},
		// ケース 6: 別名は先のノードで描く。
		{"6 別名", "base: &b x\nref: *b", "V{base=x;ref=x}"},
		// ケース 7: 合成で足すのは、その対応表に無いキーだけ。<< の位置に足す。上書きされた y は 3。
		{"7 入れ子の合成", "base: &b {x: 1, y: 2}\nobj: {<<: *b, y: 3, z: 4}", "V{base=H[x,y|1,2];obj=H[x,y,z|1,3,4]}"},
		// ケース 8: 一番外の合成。
		{"8 一番外の合成", "base: &b {x: 1}\n<<: *b\ny: 2", "V{base=H[x|1];x=1;y=2}"},
		// ケース 17: キーが文字でなければ Value を出す（Claude の案）。
		{"17 キーがリスト", "? [a, b]\n: v", "V{=v}"},
		{"17 キーが数", "1: x", "V{1=x}"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, table := fmTopTable(t, yamlFM(tt.body))
			if got := describeTable(table); got != tt.want {
				t.Errorf("表 = %s, want %s\n出力: %s", got, tt.want, res.HTML)
			}
		})
	}

	// ケース 1: 各行の tr の data-line がキーの行。
	t.Run("1 行の目印", func(t *testing.T) {
		res, table := fmTopTable(t, yamlFM("b: 1\na: 2"))
		if got := topRowLines(table); !reflect.DeepEqual(got, []int{2, 3}) {
			t.Errorf("行の data-line = %v, want [2 3]\n出力: %s", got, res.HTML)
		}
	})

	// ケース 2: 入れ子の表の tr / thead に data-line が無い（行の目印は一番外の行だけ）。
	t.Run("2 入れ子の表に行の目印が無い", func(t *testing.T) {
		res, table := fmTopTable(t, yamlFM("author: {name: n, mail: m}"))
		for _, inner := range domFind(table, func(n *html.Node) bool { return n.Data == "table" }) {
			for _, n := range domFind(inner, func(n *html.Node) bool { _, ok := domAttr(n, "data-line"); return ok }) {
				t.Errorf("入れ子の表の <%s> に data-line がある\n出力: %s", n.Data, res.HTML)
			}
			if _, ok := domAttr(inner, "data-line"); ok {
				t.Errorf("入れ子の table に data-line がある\n出力: %s", res.HTML)
			}
		}
	})

	// ケース 8: 合成で足したキーの行番号は << のキーの行。
	t.Run("8 合成で足したキーの行", func(t *testing.T) {
		res, table := fmTopTable(t, yamlFM("base: &b {x: 1}\n<<: *b\ny: 2"))
		if got := topRowLines(table); !reflect.DeepEqual(got, []int{2, 3, 4}) {
			t.Errorf("行の data-line = %v, want [2 3 4]（x は << の行の 3）\n出力: %s", got, res.HTML)
		}
	})

	// ケース 18: yaml.v3 は U+2028（LS）・U+2029（PS）・U+0085（NEL）も改行と数えるが、行番号は LF だけを
	// 数える（IMP-125, IMP-129。4.123.0。P40 の独立したレビュー）。yaml.v3 の行をそのまま使う実装は 4 を付ける。
	for _, tt := range []struct{ name, sep string }{
		{"LS", "\u2028"}, {"PS", "\u2029"}, {"NEL", "\u0085"},
	} {
		t.Run("18 引用符の値の中の"+tt.name, func(t *testing.T) {
			res, table := fmTopTable(t, yamlFM("a: \"x"+tt.sep+"y\"\nb: 2"))
			if got := topRowLines(table); !reflect.DeepEqual(got, []int{2, 3}) {
				t.Errorf("行の data-line = %v, want [2 3]（b は 3 行目）\n出力: %s", got, res.HTML)
			}
		})
	}
	// ケース 18: 引用符の無い値の中の LS は読めない。行はファイルの 2 行目（yaml.v3 の行のままなら 3）。
	t.Run("18 引用符の無い値の中のLS", func(t *testing.T) {
		res, v := fmUnreadable(t, yamlFM("a: x\u2028y\nb: 2"))
		if v != "2" {
			t.Errorf("data-error = %q, want \"2\"\n出力: %s", v, res.HTML)
		}
	})

	// 値の書き方（ケース 9〜13）。
	for _, tt := range []struct {
		name, body string
		want       [][2]string
	}{
		// ケース 9: 時差の付いた日時だけを書き直す。時刻を UTC に直さない。秒より細かい部分を落とし、桁をそろえる。
		{"9 時差の付いた日時", "a: 2021-06-03 00:00:00 +09:00\nb: 2021-06-03T00:00:00Z\nc: 2021-6-3 1:02:03.456 +9\nd: 2021-06-03 12:00:00 -05:30",
			[][2]string{{"a", "2021-06-03 00:00:00 +0900"}, {"b", "2021-06-03 00:00:00 UTC"}, {"c", "2021-06-03 01:02:03 +0900"}, {"d", "2021-06-03 12:00:00 -0530"}}},
		// ケース 10: 時差の無い日時・日付だけ・数は書かれたまま。
		{"10 書かれたまま", "a: 2021-06-03 00:00:00\nb: 2021-06-03\nc: 1_000\nd: 0x1F\ne: 1e3\nf: .5",
			[][2]string{{"a", "2021-06-03 00:00:00"}, {"b", "2021-06-03"}, {"c", "1_000"}, {"d", "0x1F"}, {"e", "1e3"}, {"f", ".5"}}},
		// ケース 11: 真偽値（大文字小文字を問わない）。
		{"11 真偽値", "a: yes\nb: On\nc: TRUE\nd: no\ne: off\nf: False",
			[][2]string{{"a", "true"}, {"b", "true"}, {"c", "true"}, {"d", "false"}, {"e", "false"}, {"f", "false"}}},
		// ケース 12: 空。
		{"12 空", "a: null\nb: ~\nc: NULL\nd:",
			[][2]string{{"a", ""}, {"b", ""}, {"c", ""}, {"d", ""}}},
		// ケース 13: 引用符の付いた値はいつも書かれたまま（引用符は出さない）。複数行の値は改行を文字のまま。
		{"13 引用符と複数行", "a: \"yes\"\nb: '2021-06-03T00:00:00Z'\nc: \"null\"\nd: |\n  x\n  y",
			[][2]string{{"a", "yes"}, {"b", "2021-06-03T00:00:00Z"}, {"c", "null"}, {"d", "x\ny\n"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, table := fmTopTable(t, yamlFM(tt.body))
			wantValues(t, res, table, tt.want)
		})
	}

	// ケース 14: 入れ子の深さ。一番外のノードを 1 と数え、対応表とリストに入るたびに 1 足す。
	// 31 重のリストは深さ 32（表になる）、32 重は深さ 33（読めない）。境界の両側を書く（4.117.0・4.118.0）。
	t.Run("14 深さ32は表になる", func(t *testing.T) {
		res, table := fmTopTable(t, yamlFM("a: "+strings.Repeat("[", 31)+"x"+strings.Repeat("]", 31)))
		if _, ok := topValue(table, "a"); !ok {
			t.Errorf("キー a の行が無い\n出力: %.2000s", res.HTML)
		}
	})
	t.Run("14 深さ33は読めない", func(t *testing.T) {
		res, v := fmUnreadable(t, yamlFM("a: "+strings.Repeat("[", 32)+"x"+strings.Repeat("]", 32)))
		if v != "" {
			t.Errorf("data-error = %q, want 空文字（上限を超えたときは行を出さない）\n出力: %.2000s", v, res.HTML)
		}
	})

	// ケース 15: 表のセルの数。表に出す th と td の数で、入れ子の表の中も数える。
	t.Run("15 セル10000は表になる", func(t *testing.T) {
		res, table := fmTopTable(t, yamlFM("a:\n"+strings.TrimSuffix(strings.Repeat("- x\n", 9998), "\n")))
		if n := len(domByTag(table, "td")); n != 9999 {
			t.Errorf("td が %d 個, want 9999（と th が 1 個）\n出力: %.2000s", n, res.HTML)
		}
	})
	t.Run("15 セル10001は読めない", func(t *testing.T) {
		res, v := fmUnreadable(t, yamlFM("a:\n"+strings.TrimSuffix(strings.Repeat("- x\n", 9999), "\n")))
		if v != "" {
			t.Errorf("data-error = %q, want 空文字\n出力: %.2000s", v, res.HTML)
		}
	})

	// ケース 16: 自分を指す別名と、別名を何重にも広げる入力。panic せず、止まらずに読めないとする。
	// 上限で打ち切り、別名を広げきらない。本文は描く（FR-111, NFR-012）。
	for _, tt := range []struct{ name, body string }{
		{"自分を指す別名", "a: &a [*a]"},
		{"別名を9段広げる", aliasBomb(9)},
	} {
		t.Run("16 "+tt.name, func(t *testing.T) {
			var (
				res Result
				err error
			)
			withinLimit(t, func() {
				res, err = New().Render([]byte(yamlFM(tt.body)+"# T\n"), Options{RefKey: testRefKey})
			})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			doc := parseDOM(t, res.HTML)
			fms := domByClass(doc, "div", "front-matter")
			if len(fms) != 1 {
				t.Fatalf("div.front-matter が %d 個, want 1\n出力: %.2000s", len(fms), res.HTML)
			}
			if v, ok := domAttr(fms[0], "data-error"); !ok || v != "" {
				t.Errorf("data-error = %q（有無 %v）, want 空文字\n出力: %.2000s", v, ok, res.HTML)
			}
			if n := len(domByClass(fms[0], "div", "front-matter-table")); n != 0 {
				t.Errorf("div.front-matter-table が %d 個, want 0\n出力: %.2000s", n, res.HTML)
			}
			if h1 := domByTag(doc, "h1"); len(h1) != 1 || domText(h1[0]) != "T" {
				t.Errorf("本文の h1 が描かれていない\n出力: %.2000s", res.HTML)
			}
		})
	}
}

// TestRender_FrontMatterYAMLEnd は、YAML の終わりの印（行の頭の `...`）より後ろを読まないことを検証する
// （UT-228 のケース 19。根拠: MD-073 / IMP-125。4.255.0。BUG-183。GitHub は公開ファイル 4 個とも、印の手前までを表にする）。
//
// yaml.v3 は、1 つ目の文書だけを返すのに、印の先まで読み進めて、そこでの誤りを返す。後ろが普通の文章だと、読める
// Front Matter まで読めないとされる。
func TestRender_FrontMatterYAMLEnd(t *testing.T) {
	for _, tt := range []struct {
		name, body, want string
	}{
		{"後ろに : が 2 つある文章", "title: T\n...\n\n本文の題\n=====\n\n値: x: y", "V{title=T}"},
		{"後ろがコードで始まる", "title: T\nn: 1\n... \n`x` と y", "V{title=T;n=1}"},
		{"後ろが斜体で始まる", "title: T\n...\t\n*x* y", "V{title=T}"},
		{"後ろが無い", "title: T\n...", "V{title=T}"},
		// 印ではないもの。切ると、後ろのキーが消える
		{"字下げした ... は値の一部", "a: |\n  x\n  ...\nb: 2", "V{a=x\n...\n;b=2}"},
		{"すぐ後ろに文字が続く ...", "a: 1\n...x: 2\nb: 3", "V{a=1;...x=2;b=3}"},
		{"値の終わりの ...", "a: 続く...\nb: ...", "V{a=続く...;b=...}"},
	} {
		t.Run("19 "+tt.name, func(t *testing.T) {
			res, table := fmTopTable(t, yamlFM(tt.body))
			if got := describeTable(table); got != tt.want {
				t.Errorf("表 = %q, want %q\n出力: %s", got, tt.want, res.HTML)
			}
		})
	}

	// 印の後ろは、表にも本文にも出ない。原文には、閉じの区切りまで書かれたとおりに出る。
	t.Run("19 後ろの文字は原文にだけ出る", func(t *testing.T) {
		res, table := fmTopTable(t, yamlFM("title: T\n...\n\n値: x: y")+"# 後\n")
		if got := domText(table); strings.Contains(got, "値") {
			t.Errorf("表に印の後ろの文字が出た: %q", got)
		}
		src := domByClass(parseDOM(t, res.HTML), "div", "front-matter-source")
		if len(src) != 1 || !strings.Contains(domText(src[0]), "...\n\n値: x: y\n---") {
			t.Errorf("原文に印の後ろの行が無い\n出力: %s", res.HTML)
		}
		if n := strings.Count(stripTags(res.HTML), "値: x: y"); n != 1 {
			t.Errorf("印の後ろの文字が %d 回出た, want 1（原文だけ）\n出力: %s", n, res.HTML)
		}
	})

	// 印の手前が読めなければ、今までどおり読めない。
	t.Run("19 印の手前が読めない", func(t *testing.T) {
		fmUnreadable(t, yamlFM("a: [1, 2\n...\nb: 2"))
	})
}

// aliasBomb は、10 個の x のリストの別名を、10 個ずつ levels 段に重ねた YAML を返す
// （UT-228 のケース 16。広げきると 10^levels 個のセルになる）。
func aliasBomb(levels int) string {
	names := "abcdefghijklmnopqrstuvwxyz"
	var b strings.Builder
	b.WriteString("a: &a [" + strings.TrimSuffix(strings.Repeat("x, ", 10), ", ") + "]")
	for i := 1; i < levels; i++ {
		prev, cur := string(names[i-1]), string(names[i])
		b.WriteString("\n" + cur + ": &" + cur + " [" + strings.TrimSuffix(strings.Repeat("*"+prev+", ", 10), ", ") + "]")
	}
	return b.String()
}
