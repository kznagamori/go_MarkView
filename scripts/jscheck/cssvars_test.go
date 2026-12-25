// CSS の変数を書く所の検査に対するテスト（UT-830 の cssVarWrites）。
//
// 根拠: BR-052 / NFR-012 / IMP-246。docs/bugs/2026-12-26-bug-121-first-resize-style-recalc.md。
package main

import (
	"reflect"
	"strings"
	"testing"
)

// TestCSSVarWrites は、一覧と、書いている所の突き合わせを検証する（UT-830 の cssVarWrites の表）。
func TestCSSVarWrites(t *testing.T) {
	depth := cssVar{"outline.js", "--depth", "項目 1 つだけに書く"}
	pane := cssVar{"panes.js", "--pane-*-width", "ドラッグ中のペインだけに書く"}

	tests := []struct {
		name    string
		files   []file
		allowed []cssVar
		extra   []finding
		missing []cssVar
	}{
		{
			name:    "1: 一覧のとおり",
			files:   []file{{"outline.js", `item.style.setProperty("--depth", String(depth));`}},
			allowed: []cssVar{depth},
		},
		{
			name:    "2: 一覧に無い変数（BUG-121 の形）。ファイルと行を持つ",
			files:   []file{{"outline.js", "item.style.setProperty(\"--depth\", d);\n  $(\"viewer-frame\").style.setProperty(\"--scrollbar\", w);\n"}},
			allowed: []cssVar{depth},
			extra:   []finding{{"outline.js", 2, `$("viewer-frame").style.setProperty("--scrollbar", w);`}},
		},
		{
			name:    "3: 一覧にある変数を、別のファイルも書く",
			files:   []file{{"outline.js", `item.style.setProperty("--depth", d);`}, {"viewer.js", `root.style.setProperty("--depth", d);`}},
			allowed: []cssVar{depth},
			extra:   []finding{{"viewer.js", 1, `root.style.setProperty("--depth", d);`}},
		},
		{
			name:    "4: 一覧にあるのに、書いている所が無い",
			files:   []file{{"outline.js", `item.style.setProperty("width", w);`}},
			allowed: []cssVar{depth},
			missing: []cssVar{depth},
		},
		{
			name:    "5: コメントの中にだけある",
			files:   []file{{"outline.js", `// item.style.setProperty("--depth", d);`}},
			allowed: []cssVar{depth},
			missing: []cssVar{depth},
		},
		{
			name:    "6: テンプレート文字列。式の所は * にする",
			files:   []file{{"panes.js", "$(\"app\").style.setProperty(`--pane-${name}-width`, `${f(w)}px`);"}},
			allowed: []cssVar{pane},
		},
		{
			name:    "6: テンプレート文字列の、違う名前",
			files:   []file{{"panes.js", "app.style.setProperty(`--pane-${f(name)}-width`, w); app.style.setProperty(`--pane-${name}`, w);"}},
			allowed: []cssVar{pane},
			extra:   []finding{{"panes.js", 1, "app.style.setProperty(`--pane-${f(name)}-width`, w); app.style.setProperty(`--pane-${name}`, w);"}},
		},
		{
			name:  "7: 名前を変数で渡す",
			files: []file{{"a.js", `root.style.setProperty(name, value);`}},
			extra: []finding{{"a.js", 1, `root.style.setProperty(name, value);`}},
		},
		{
			name:    "7: 名前を式で組み立てる。頭の部分が一覧にあっても通さない",
			files:   []file{{"outline.js", `item.style.setProperty("--depth", d); item.style.setProperty("--depth" + name, d);`}},
			allowed: []cssVar{depth},
			extra:   []finding{{"outline.js", 1, `item.style.setProperty("--depth", d); item.style.setProperty("--depth" + name, d);`}},
		},
		{
			name:    "7: テンプレート文字列の後ろに式で足す",
			files:   []file{{"panes.js", "a.setProperty(`--pane-${n}-width`, w); a.setProperty(`--pane-${n}-width` + x, w);"}},
			allowed: []cssVar{pane},
			extra:   []finding{{"panes.js", 1, "a.setProperty(`--pane-${n}-width`, w); a.setProperty(`--pane-${n}-width` + x, w);"}},
		},
		{
			name:    "7: 一覧に ? と書いても通さない",
			files:   []file{{"a.js", `root.style.setProperty(name, value);`}},
			allowed: []cssVar{{"a.js", "?", "分からない"}},
			extra:   []finding{{"a.js", 1, `root.style.setProperty(name, value);`}},
			missing: []cssVar{{"a.js", "?", "分からない"}},
		},
		{
			name:  "8: 変数でない体裁と、読むだけの getPropertyValue・消す removeProperty",
			files: []file{{"a.js", `s.setProperty("width", w); s.getPropertyValue("--depth"); s.removeProperty("--depth");`}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extra, missing, err := cssVarWrites(tt.files, tt.allowed)
			if err != nil {
				t.Fatalf("cssVarWrites() error = %v", err)
			}
			if !reflect.DeepEqual(extra, tt.extra) {
				t.Errorf("一覧に無いもの = %v, want %v", extra, tt.extra)
			}
			if !reflect.DeepEqual(missing, tt.missing) {
				t.Errorf("書いている所が無いもの = %v, want %v", missing, tt.missing)
			}
		})
	}
}

// TestCSSVarWrites_Unreadable は、読み切れないファイルをエラーにすることを検証する（UT-830 の cssVarWrites の表のケース 9）。
func TestCSSVarWrites_Unreadable(t *testing.T) {
	_, _, err := cssVarWrites([]file{{"a.js", `s.setProperty("--depth`}}, nil)
	if err == nil || !strings.Contains(err.Error(), "a.js") {
		t.Errorf("cssVarWrites() error = %v, want a.js を含むエラー", err)
	}
}

// TestCSSVars_Reasons は、道具の持つ一覧のどの行にも理由があり、同じ行が 2 つ無いことを検証する
// （UT-830 の cssVarWrites の表のケース 10）。**理由の無い行は、確かめずに足したものと区別できない。**
func TestCSSVars_Reasons(t *testing.T) {
	seen := map[string]bool{}
	for _, v := range cssVars {
		if v.why == "" {
			t.Errorf("%s の %s に理由が無い", v.file, v.name)
		}
		if k := v.file + " " + v.name; seen[k] {
			t.Errorf("%s が 2 つある", k)
		} else {
			seen[k] = true
		}
	}
	if len(seen) == 0 {
		t.Error("一覧が空")
	}
}
