package renderer

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// tomlFM は Front Matter の中身を +++ で囲む（行番号は開きの区切りを 1 行目と数える）。
func tomlFM(body string) string { return "+++\n" + body + "\n+++\n" }

// TestRender_FrontMatterTOML は TOML の Front Matter の表を検証する
// （UT-229 のケース 1〜13。根拠: MD-073, FR-029, UI-057, FR-111 / IMP-125。4.118.0）。
//
// **go-toml/v2 の unstable パッケージは互換を約束しない**（IMP-125）——版を上げてこのテストが落ちたら、
// 組み立てを新しい版に合わせる（AR-032, IMP-010）。ケース 7・8 が「書かれたまま」の要である
// （toml.Unmarshal の結果から書き出す実装は 0x1F を 31 にする）。ケース 9 は Parser.Range(Data) を使う
// 実装の panic を、ケース 10 は unstable の構文解析器だけで読める・読めないを決める実装を捕まえる。
func TestRender_FrontMatterTOML(t *testing.T) {
	// 表の形（ケース 1〜6）。
	for _, tt := range []struct {
		name, body, want string
		lines            []int // 一番外の各行の data-line（nil なら見ない）
	}{
		// ケース 1: 縦の表で書かれた順。
		{"1 縦の表", "b = 1\na = \"s\"", "V{b=1;a=s}", []int{2, 3}},
		// ケース 2: 点で区切ったキーは入れ子の対応表。行は最初に現れた式の行。
		{"2 点で区切ったキー", "a.b = 1\na.c = 2", "V{a=H[b,c|1,2]}", []int{2}},
		// ケース 3: インラインの表も同じ形。
		{"3 インラインの表", "a = { b = 1, c = 2 }", "V{a=H[b,c|1,2]}", []int{2}},
		// ケース 4: [t] の行。表の式は位置を持たないため、その中のキーのノードの位置を使う。
		{"4 表の見出し", "x = 1\n[t]\ny = 2", "V{x=1;t=H[y|2]}", []int{2, 3}},
		// ケース 5: 配列は見出しの無い 1 行の表。
		{"5 配列", "a = [1, 2]", "V{a=R[1,2]}", nil},
		// ケース 6: 表の配列は、1 行の表の各セルに横の表。
		{"6 表の配列", "[[p]]\nn = 1\n[[p]]\nn = 2", "V{p=R[H[n|1],H[n|2]]}", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, table := fmTopTable(t, tomlFM(tt.body))
			if got := describeTable(table); got != tt.want {
				t.Errorf("表 = %s, want %s\n出力: %s", got, tt.want, res.HTML)
			}
			if tt.lines != nil {
				if got := topRowLines(table); !reflect.DeepEqual(got, tt.lines) {
					t.Errorf("行の data-line = %v, want %v\n出力: %s", got, tt.lines, res.HTML)
				}
			}
		})
	}

	// ケース 7: 整数・小数・真偽値・日時は書かれたまま（値のノードの生のバイト列）。f・g は、YAML の時差の
	// 付いた日時の書き直し（UT-228 のケース 9）を TOML にも当てる実装を捕まえる（4.120.0）。
	t.Run("7 書かれたまま", func(t *testing.T) {
		res, table := fmTopTable(t, tomlFM("a = 0x1F\nb = 1_000\nc = 1e3\nd = 1979-05-27 07:32:00\ne = true\nf = 1979-05-27T07:32:00Z\ng = 1979-05-27T00:32:00-07:00"))
		wantValues(t, res, table, [][2]string{
			{"a", "0x1F"}, {"b", "1_000"}, {"c", "1e3"}, {"d", "1979-05-27 07:32:00"},
			{"e", "true"}, {"f", "1979-05-27T07:32:00Z"}, {"g", "1979-05-27T00:32:00-07:00"},
		})
	})

	// ケース 8: 文字列は引用符を外し、エスケープを解いた中身（Claude の案）。
	t.Run("8 文字列", func(t *testing.T) {
		res, table := fmTopTable(t, tomlFM("a = \"x\\ty\"\nb = 'r\\n'\nc = \"\"\"\nl1\nl2\"\"\""))
		wantValues(t, res, table, [][2]string{{"a", "x\ty"}, {"b", `r\n`}, {"c", "l1\nl2"}})
	})

	// ケース 9: 引用符の付いたキーにエスケープを含む。キーのノードの Raw を使い、Range(Data) で panic しない。
	t.Run("9 エスケープを含むキー", func(t *testing.T) {
		res, table := fmTopTable(t, tomlFM("\"a\\u0062\" = 1\nc = 2"))
		if got := describeTable(table); got != "V{ab=1;c=2}" {
			t.Errorf("表 = %s, want V{ab=1;c=2}\n出力: %s", got, res.HTML)
		}
		if got := topRowLines(table); !reflect.DeepEqual(got, []int{2, 3}) {
			t.Errorf("行の data-line = %v, want [2 3]\n出力: %s", got, res.HTML)
		}
	})

	// ケース 10: 同じキーを 2 度 / 表を 2 度。構文だけを見る unstable の構文解析器は誤りにしないため、
	// toml.Unmarshal でも確かめる。data-error は 3 か空文字（誤りの種類で行が取れない経路がある）。
	for _, body := range []string{"a = 1\na = 2", "[t]\n[t]"} {
		t.Run("10 意味の誤り "+strings.ReplaceAll(body, "\n", "⏎"), func(t *testing.T) {
			res, v := fmUnreadable(t, tomlFM(body))
			if v != "3" && v != "" {
				t.Errorf("data-error = %q, want \"3\" か空文字\n出力: %s", v, res.HTML)
			}
		})
	}

	// ケース 11: 見出しの段の深さ。一番外の縦の表を 1 と数え、見出しの各段の対応表で 1 ずつ足す。
	// 31 段は深さ 32（表になる）、32 段は深さ 33（読めない）。数え方は UT-228 のケース 14 と同じ。
	t.Run("11 31段は表になる", func(t *testing.T) {
		res, table := fmTopTable(t, tomlFM(tableHeader(31)+"\nx = 1"))
		if _, ok := topValue(table, "k1"); !ok {
			t.Errorf("キー k1 の行が無い\n出力: %.2000s", res.HTML)
		}
	})
	t.Run("11 32段は読めない", func(t *testing.T) {
		res, v := fmUnreadable(t, tomlFM(tableHeader(32)+"\nx = 1"))
		if v != "" {
			t.Errorf("data-error = %q, want 空文字\n出力: %.2000s", v, res.HTML)
		}
	})

	// ケース 12: セルの数。a の th・td の 2 つと項目の数で数える（UT-228 のケース 15 と同じ数え方）。
	// 9,998 個は 10,000（表になる）、9,999 個は 10,001（読めない）。
	t.Run("12 セル10000は表になる", func(t *testing.T) {
		res, table := fmTopTable(t, tomlFM("a = ["+numberList(9998)+"]"))
		if n := len(domByTag(table, "td")); n != 1+9998 {
			t.Errorf("td が %d 個, want %d\n出力: %.2000s", n, 1+9998, res.HTML)
		}
	})
	t.Run("12 セル10001は読めない", func(t *testing.T) {
		res, v := fmUnreadable(t, tomlFM("a = ["+numberList(9999)+"]"))
		if v != "" {
			t.Errorf("data-error = %q, want 空文字\n出力: %.2000s", v, res.HTML)
		}
	})

	// ケース 14: 一番外のキーが 100,000 個。打ち切り時間の中で終わり、読めない（セルが 10,000 を超える）。
	// キーごとに Parser.Shape で行を求める実装（Shape は毎回入力の先頭から改行を数える）と、先に toml.Unmarshal で
	// 確かめる実装（キーの数のおよそ 2 乗）は終わらない
	// （50,000 個でそれぞれ 28 秒・4.2 秒。IMP-125。4.123.0。P40 の独立したレビューとその確かめ）。
	t.Run("14 キー100000個", func(t *testing.T) {
		var b strings.Builder
		for i := range longCount(100000) { // `-race` の 12,500 個でも、セルは 10,000 を超える
			b.WriteString("k" + strconv.Itoa(i+1) + " = 1\n")
		}
		var (
			res Result
			err error
		)
		withinLimit(t, func() {
			res, err = New().Render([]byte(tomlFM(strings.TrimSuffix(b.String(), "\n"))), Options{RefKey: testRefKey})
		})
		if err != nil {
			t.Fatalf("Render がエラーを返した: %v", err)
		}
		fms := domByClass(parseDOM(t, res.HTML), "div", "front-matter")
		if len(fms) != 1 {
			t.Fatalf("div.front-matter が %d 個, want 1", len(fms))
		}
		if v, ok := domAttr(fms[0], "data-error"); !ok || v != "" {
			t.Errorf("data-error = %q（有無 %v）, want 空文字\n出力: %.500s", v, ok, res.HTML)
		}
	})

	// ケース 13: 値の無い式。行は toml.Unmarshal の誤りから取る（UT-227 のケース 9）。
	t.Run("13 値の無い式", func(t *testing.T) {
		res, v := fmUnreadable(t, tomlFM("a = "))
		if v != "2" {
			t.Errorf("data-error = %q, want \"2\"\n出力: %s", v, res.HTML)
		}
	})
}

// tableHeader は n 段の表の見出し [k1.k2.…kn] を返す。
func tableHeader(n int) string {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = "k" + strconv.Itoa(i+1)
	}
	return "[" + strings.Join(keys, ".") + "]"
}

// numberList は 1 から n までの数を , で区切って返す。
func numberList(n int) string {
	nums := make([]string, n)
	for i := range nums {
		nums[i] = strconv.Itoa(i + 1)
	}
	return strings.Join(nums, ", ")
}
