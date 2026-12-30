package renderer

import (
	"strings"
	"testing"
)

// TestRender_FrontMatterProblem は、読めない YAML の器に、GitHub がエラーに書くのと同じ原因の語を付けることを検証する
// （UT-227 のケース 40〜43。根拠: MD-073 / IMP-125, IMP-116。4.282.0。BUG-207）。
// 期待値は、40 の初めの 4 つが公開ファイルの GitHub の描画（15 個。2026-12-30）、残りは GitHub が使う読み手（libyaml 0.2.5）の出力から。
func TestRender_FrontMatterProblem(t *testing.T) {
	head := func(html string) string { return html[:min(len(html), 500)] }

	for _, c := range []struct{ name, body, want string }{
		{"40 値の中のコロン", "title: Lab: Zero to Hero\nlevel: 300", "mapping values are not allowed in this context"},
		{"40 キーだけの行", "title: a\n------------\nb: c", "could not find expected ':'"},
		{"40 改行を残す値の中のタブ", "title: a\nabstract: |\n\tThe model", "found a tab character where an indentation space is expected"},
		{"40 タブで下げたリスト", "title: a\ntags:\n\t- b", "found character that cannot start any token"},
		{"40 閉じていない角括弧", "title: a\ntags: [a, b", "did not find expected ',' or ']'"},
		{"40 太字の記号で始まる値", "title: **a** b", "did not find expected alphabetic or numeric character"},
		{"40 制御文字", "title: a\x01b", "control characters are not allowed"},
		{"40 HTML の記号を含む文", "title: !<x y", "did not find the expected '>'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, yamlFM(c.body)+"\n本文\n")
			wantDomAttr(t, "原因", fm, "data-problem", c.want, head(res.HTML))
			if _, ok := domAttr(fm, "data-error"); !ok {
				t.Errorf("data-error が無い（既定の表示の理由の行に要る）\n出力: %s", head(res.HTML))
			}
			if v, ok := domAttr(fm, "data-alias"); ok {
				t.Errorf("data-alias = %q が付いた\n出力: %s", v, head(res.HTML))
			}
		})
	}

	// ケース 41: 錨の無い別名は、GitHub の読み手では構文の誤りではない。別名のエラーになる（見込み。公開ファイルに例が無い）
	t.Run("41 錨の無い別名", func(t *testing.T) {
		res, _, fm := oneFrontMatter(t, yamlFM("title: a\nname: *who")+"\n本文\n")
		wantDomAttr(t, "別名", fm, "data-alias", "1", head(res.HTML))
		if v, ok := domAttr(fm, "data-problem"); ok {
			t.Errorf("data-problem = %q が付いた\n出力: %s", v, head(res.HTML))
		}
		if _, ok := domAttr(fm, "data-error"); !ok {
			t.Errorf("data-error が無い\n出力: %s", head(res.HTML))
		}
	})

	// ケース 42・43: 付けないもの（40 と両方向）。43 は、読めない理由が MarkView の側の上限にあるもの
	for _, c := range []struct{ name, src string }{
		{"42 読める YAML", yamlFM("title: a")},
		{"42 別名", yamlFM("a: &x 1\nb: *x")},
		{"42 逆斜線と引用符", yamlFM(`a: "b\'c"`)},
		{"42 読めない TOML", tomlFM("a = [1")},
		{"43 入れ子の上限", yamlFM("a: " + strings.Repeat("[", 40) + strings.Repeat("]", 40))},
		{"43 読み手の入れ子の上限", yamlFM("a: " + strings.Repeat("[", 10001))},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, c.src+"\n本文\n")
			if v, ok := domAttr(fm, "data-problem"); ok {
				t.Errorf("data-problem = %q が付いた\n出力: %s", v, head(res.HTML))
			}
		})
	}
}
