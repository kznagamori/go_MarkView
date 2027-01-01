package renderer

import (
	"testing"
)

// TestRender_Sanitize_LinesAndFrontMatter は、行番号の目印と Front Matter の器のために通す要素・属性と、
// 書き手の hidden を落とすことを検証する（UT-209 のケース 40〜45。根拠: MD-072, AR-031, NFR-030, FR-028,
// FR-029 / IMP-116, IMP-125, IMP-129。4.116.0・4.118.0）。
//
// **ケース 40・42・43 と 41・44・45 は両方向である。** 40・42・43 を欠くと、行番号の目印と Front Matter の
// 器をサニタイズが落とす実装が通り、行番号も Front Matter も一切出ない。41・44 を欠くと、どの要素にも
// どの値でも data-line を通す実装が通る。**形を縛っても偽装は防げない**（鍵の照合は画面の refs.js の
// lineOf / ownFrontMatter。UT-815）。
func TestRender_Sanitize_LinesAndFrontMatter(t *testing.T) {
	const key = "0123456789abcdef"
	const line = `data-line="` + key + `:3"`

	tests := []struct {
		name string
		in   string
		tag  string
		attr string
		want string // 残るべき値（drop が偽のとき）
		drop bool
	}{
		// ケース 40: data-line は p / h2 / li / hr / thead / tr / div / span に残る。
		{"ケース40_p", `<p ` + line + `>x</p>`, "p", "data-line", key + ":3", false},
		{"ケース40_h2", `<h2 ` + line + `>x</h2>`, "h2", "data-line", key + ":3", false},
		{"ケース40_li", `<ul><li ` + line + `>x</li></ul>`, "li", "data-line", key + ":3", false},
		{"ケース40_hr", `<hr ` + line + `>`, "hr", "data-line", key + ":3", false},
		{"ケース40_thead", `<table><thead ` + line + `><tr><th>x</th></tr></thead><tbody><tr><td>y</td></tr></tbody></table>`, "thead", "data-line", key + ":3", false},
		{"ケース40_tr", `<table><tbody><tr ` + line + `><td>x</td></tr></tbody></table>`, "tr", "data-line", key + ":3", false},
		{"ケース40_div", `<div ` + line + `>x</div>`, "div", "data-line", key + ":3", false},
		{"ケース40_span", `<span ` + line + `>x</span>`, "span", "data-line", key + ":3", false},

		// ケース 41: td / a / img / table / pre の data-line は落ちる。要素は残る。
		{"ケース41_td", `<table><tbody><tr><td ` + line + `>x</td></tr></tbody></table>`, "td", "data-line", "", true},
		{"ケース41_a", `<a href="https://example.com/" ` + line + `>x</a>`, "a", "data-line", "", true},
		{"ケース41_img", `<img src="https://example.com/a.png" alt="a" ` + line + `>`, "img", "data-line", "", true},
		{"ケース41_table", `<table ` + line + `><tbody><tr><td>x</td></tr></tbody></table>`, "table", "data-line", "", true},
		{"ケース41_pre", `<pre ` + line + `>x</pre>`, "pre", "data-line", "", true},
		// 値の形を縛る（行は 1 以上で、先頭に 0 を付けない）。
		{"ケース41_行が0", `<p data-line="` + key + `:0">x</p>`, "p", "data-line", "", true},
		{"ケース41_先頭に0", `<p data-line="` + key + `:03">x</p>`, "p", "data-line", "", true},
		{"ケース41_数でない", `<p data-line="` + key + `:x">x</p>`, "p", "data-line", "", true},
		{"ケース41_鍵が15文字", `<p data-line="0123456789abcde:3">x</p>`, "p", "data-line", "", true},
		{"ケース41_区切りが2つ", `<p data-line="` + key + `:3:4">x</p>`, "p", "data-line", "", true},

		// ケース 42: IMP-116 の許可する語（IMP-125, IMP-129）。
		{"ケース42_line-mark", `<span class="line-mark">x</span>`, "span", "class", "line-mark", false},
		{"ケース42_front-matter", `<div class="front-matter">x</div>`, "div", "class", "front-matter", false},
		{"ケース42_front-matter-table", `<div class="front-matter-table">x</div>`, "div", "class", "front-matter-table", false},
		{"ケース42_front-matter-source", `<div class="front-matter-source">x</div>`, "div", "class", "front-matter-source", false},

		// ケース 43: Front Matter の器の属性は div に残る。
		{"ケース43_data-ref", `<div data-ref="` + key + `:frontmatter">x</div>`, "div", "data-ref", key + ":frontmatter", false},
		{"ケース43_yaml", `<div data-format="yaml">x</div>`, "div", "data-format", "yaml", false},
		{"ケース43_toml", `<div data-format="toml">x</div>`, "div", "data-format", "toml", false},
		{"ケース43_data-error12", `<div data-error="12">x</div>`, "div", "data-error", "12", false},
		{"ケース43_data-error空", `<div data-error="">x</div>`, "div", "data-error", "", false},

		// ケース 44: 形と要素を外れたものは落ちる。
		{"ケース44_番号付き", `<div data-ref="` + key + `:frontmatter:0">x</div>`, "div", "data-ref", "", true},
		{"ケース44_span", `<span data-ref="` + key + `:frontmatter">x</span>`, "span", "data-ref", "", true},
		{"ケース44_table", `<table data-ref="` + key + `:frontmatter"><tbody><tr><td>x</td></tr></tbody></table>`, "table", "data-ref", "", true},
		{"ケース44_json", `<div data-format="json">x</div>`, "div", "data-format", "", true},
		{"ケース44_data-errorが数でない", `<div data-error="x">x</div>`, "div", "data-error", "", true},
		{"ケース44_pのdata-format", `<p data-format="yaml">x</p>`, "p", "data-format", "", true},

		// ケース 45: 書き手が生 HTML で本文の一部を隠せない（hidden が落ち、要素と文字は残る）。
		{"ケース45_div", `<div hidden>x</div>`, "div", "hidden", "", true},
		{"ケース45_p", `<p hidden>x</p>`, "p", "hidden", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			els := byTag(scanElements(t, res.HTML), tt.tag)
			if len(els) == 0 {
				t.Fatalf("%s が出力に無い（要素は残すこと）\n出力: %s", tt.tag, res.HTML)
			}

			got, ok := els[0].Attr(tt.attr)
			switch {
			case tt.drop && ok:
				t.Errorf("%s の %s=%q が残っている（落とすこと）\n出力: %s", tt.tag, tt.attr, got, res.HTML)
			case !tt.drop && (!ok || got != tt.want):
				t.Errorf("%s の %s = %q（有無 %v）, want %q\n出力: %s", tt.tag, tt.attr, got, ok, tt.want, res.HTML)
			}
			// ケース 45: 要素と文字は残る。
			if tt.attr == "hidden" && els[0].Text != "x" {
				t.Errorf("%s の文字 = %q, want %q\n出力: %s", tt.tag, els[0].Text, "x", res.HTML)
			}
		})
	}
}
