package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_FrontMatterEscape は、GitHub の YAML の読み手だけが断るエスケープ（二重引用符の中の `\'`）のある Front Matter の器に、
// GitHub がエラーに書く行と桁を付けることを検証する（UT-227 のケース 33〜36。根拠: MD-073 / IMP-125, IMP-116。4.259.0。BUG-187）。
// 表は今どおり出す（見せ方を決めるのはフロントエンド）。
func TestRender_FrontMatterEscape(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"33 値", yamlFM(`title: "Smale\'s Problems"`), "1:8"},
		// 公開ファイルの形。GitHub は「at line 7 column 32」と出す（2026-12-29 に、GitHub のファイルの表示で見た）
		{"33 リストの 2 つ目", yamlFM("title: \"Remarks on 14th Smale's Problem\"\ndate: 2019-01-07T00:00:00+00:00\nurl: /articles/lorenz-attractor\n" +
			"# weight: 1\n# aliases: [\"/first\"]\ntags: [\"Math\"]\nkeywords: [\"Lorenz Attractor\", \"Smale\\'s Problems\", \"Warwick Tucker\"]"), "7:32"},
		{"33 キー", yamlFM(`"a\'b": 1`), "1:1"},
		{"33 日本語の後ろ", yamlFM(`題名: "a\'b"`), "1:5"},
		{"33 2 つあれば初めのもの", yamlFM("a: {b: [1, \"x\\'\"]}\nc: \"y\\'\""), "1:12"},
		{"33 行をまたぐ値", yamlFM("a: 1\nb: \"x\n  y\\'z\""), "2:4"},
		{"33 錨と型の後ろ", yamlFM(`a: &x !!str "b\'c"`), "1:13"},
		{"33 錨の後ろの注釈と改行", yamlFM("a: &x # \"z\"\n  \"b\\'c\""), "2:3"},
		{"33 ほかのエスケープの後ろ", yamlFM(`a: "\\\"\'"`), "1:4"},
		{"33 行の区切りの文字の後ろ", yamlFM("a: \"x\u2028y\"\nb: \"z\\'\""), "3:4"},
		{"33 別名もある", yamlFM("a: &x 1\nb: *x\nc: \"y\\'\""), "3:4"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, c.src)
			wantDomAttr(t, "data-escape", fm, "data-escape", c.want, res.HTML)
			if len(domByClass(fm, "div", "front-matter-table")) != 1 {
				t.Errorf("表が無い（表は今どおり出す）\n出力: %s", res.HTML)
			}
			if _, ok := domAttr(fm, "data-alias"); ok != strings.Contains(c.src, "*x") {
				t.Errorf("data-alias の有無 = %v\n出力: %s", ok, res.HTML)
			}
		})
	}

	for _, c := range []struct{ name, src string }{
		{"34 引用符の無い値", yamlFM(`a: b\'c`)},
		{"34 単一引用符", yamlFM(`a: 'b\'`)},
		{"34 逆斜線そのものの後ろ", yamlFM(`a: "b\\'c"`)},
		{"34 逆斜線の無い引用符", yamlFM(`a: "b'c"`)},
		{"34 注釈の中", yamlFM("# \"b\\'c\"\na: \"x\" # \"y\\'\"")},
		{"34 改行を残す値", yamlFM("a: |\n  \"b\\'c\"")},
		{"34 終わりの印の後ろ", yamlFM("a: 1\n...\nb: \"c\\'\"")},
		{"34 読めない YAML", yamlFM("a: \"b\\'c\"\nd: [1")},
		{"34 読めない TOML", tomlFM(`a = "b\'c"`)},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, c.src)
			if v, ok := domAttr(fm, "data-escape"); ok {
				t.Errorf("data-escape = %q が付いた\n出力: %s", v, res.HTML)
			}
		})
	}

	// ケース 35: 既定の表示の表は変えず、数式の目印は付けない（GitHub view では原文を見せる。ケース 27 の別名と同じ）
	t.Run("35 表の値と数式の目印", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, yamlFM("title: \"it\\'s\"\nf: 式 $x$"))
		tables := domByClass(fm, "div", "front-matter-table")
		if len(tables) != 1 || !strings.Contains(domText(tables[0]), "it's") || !strings.Contains(domText(tables[0]), "式 $x$") {
			t.Errorf("表の値が違う\n出力: %s", res.HTML)
		}
		if strings.Contains(res.HTML, "data-math-only-github") {
			t.Errorf("数式の目印が付いた\n出力: %s", res.HTML)
		}
	})

	t.Run("36 二重引用符の値が多い", func(t *testing.T) {
		src := yamlFM("a:\n" + strings.Repeat("  - \"あいう\"\n", 9000) + "b: \"c\\'\"")
		start := time.Now()
		res, _, fm := oneFrontMatter(t, src)
		if d := time.Since(start); d > longLimit(10*time.Second) {
			t.Errorf("%v かかった", d)
		}
		wantDomAttr(t, "data-escape", fm, "data-escape", "9002:4", res.HTML[:200])
	})
}
