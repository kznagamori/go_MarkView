package renderer

import (
	"strings"
	"testing"
)

// TestRender_FrontMatterTail は、GitHub が Front Matter のエラーと一緒に出す原文が、閉じの区切りの後ろの空行も含むことに合わせて、
// 空行の数を器に付けることを検証する（UT-227 のケース 37〜39。根拠: MD-073 / IMP-125, IMP-116。4.273.0。BUG-199）。
// 期待値は公開ファイルの描画から: 空行 1 行のもの 3 個・2 行のもの 1 個・3 行のもの 1 個（2026-12-30）。
func TestRender_FrontMatterTail(t *testing.T) {
	const alias = "a: &x 1\nb: *x"
	for _, c := range []struct{ name, src, want string }{
		{"37 別名で 2 行", yamlFM(alias) + "\n\n本文\n", "2"},
		{"37 逆斜線と引用符で 3 行", yamlFM(`a: "b\'c"`) + "\n\n\n本文\n", "3"},
		{"37 読めない YAML で 3 行", yamlFM("a: [1") + "\n\n\n本文\n", "3"},
		{"37 本文が無い", yamlFM(alias) + "\n\n", "2"},
		{"37 空白とタブだけの行も空行", yamlFM(alias) + "\n \t\n本文\n", "2"},
		{"37 後ろの字下げは残す", yamlFM(alias) + "\n\n    コード\n\n\n", "2"},
		{"39 多すぎる空行", yamlFM(alias) + strings.Repeat("\n", 5000) + "本文\n", "1000"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, c.src)
			wantDomAttr(t, "data-tail", fm, "data-tail", c.want, res.HTML[:min(len(res.HTML), 400)])
			// 原文そのものは変えない（既定の表示の原文は、今までどおり閉じの区切りまで）
			if src := domByClass(fm, "div", "front-matter-source"); len(src) != 1 || !strings.HasSuffix(domText(src[0]), "\n---") {
				t.Errorf("原文が閉じの区切りで終わっていない\n出力: %.400s", res.HTML)
			}
		})
	}

	for _, c := range []struct{ name, src string }{
		{"38 空行 1 行", yamlFM(alias) + "\n本文\n"},
		{"38 空行が無い", yamlFM(alias) + "本文\n"},
		{"38 表にする YAML", yamlFM("a: 1") + "\n\n\n本文\n"},
		{"38 読めない TOML", tomlFM("a = [1") + "\n\n\n本文\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, _, fm := oneFrontMatter(t, c.src)
			if v, ok := domAttr(fm, "data-tail"); ok {
				t.Errorf("data-tail = %q が付いた\n出力: %.400s", v, res.HTML)
			}
		})
	}
}
