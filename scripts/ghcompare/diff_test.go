// 対応付けの結果から違いを取り出す処理に対するテスト（UT-831 の diff。4.148.0）。
//
// 根拠: BR-055 / MD-002, MD-003。
//
// **値が違っても見た目に出ないもの（両側とも幅 0 の枠の色・箇条書きでない要素の行頭の記号・下線の無い要素の下線の位置と
// 種類・地の画像の無い要素の画像の大きさ・GitHub が読み込んでいない書体）を違いにしない。** 違いにすると、本文のほとんどの要素が「確かめるもの」に出て、
// 本当の違いが埋もれる（BR-055 の書体の比べ方と同じ理由）。どのケースも、違いにする側を対で持つ（UT-033）。
package main

import (
	"reflect"
	"testing"
)

// sameAt は、同じ位置・同じ大きさで対応した要素の組を作る。スタイルは gh と mv。
func sameAt(tag string, gh, mv map[string]string) pairing {
	b := box{Width: 100, Height: 20}
	return pairing{kind: sameElement, github: &element{Tag: tag, Box: b, Style: gh}, markview: &element{Tag: tag, Box: b, Style: mv}}
}

// sized は、高さだけが違う要素の組を作る。
func sized(gh, mv float64) pairing {
	return pairing{kind: sameElement,
		github:   &element{Tag: "p", Box: box{Width: 100, Height: gh}, Style: map[string]string{}},
		markview: &element{Tag: "p", Box: box{Width: 100, Height: mv}, Style: map[string]string{}}}
}

// painted は、地の塗り方のスタイルを作る（色・画像・画像の大きさ）。
func painted(color, image, size string) map[string]string {
	return map[string]string{"background-color": color, "background-image": image, "background-size": size}
}

// kinds は違いを「種類:プロパティ」の並びにする。
func kinds(ds []difference) []string {
	out := []string{}
	for _, d := range ds {
		out = append(out, string(d.kind)+":"+d.prop)
	}
	return out
}

func TestDiff(t *testing.T) {
	const (
		ghFonts = `"Mona Sans VF", -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans Backtick Fix", "Noto Sans", Helvetica, Arial, sans-serif`
		mvFonts = `-apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif`
	)
	const (
		clear      = "rgba(0, 0, 0, 0)"
		solidLight = "linear-gradient(rgb(255, 235, 233), rgb(255, 235, 233))"
		solidDark  = "linear-gradient(rgba(248, 81, 73, 0.1), rgba(248, 81, 73, 0.1))"
	)
	tests := []struct {
		name  string
		pairs []pairing
		want  []string
	}{
		// ケース 1
		{"段落の行の高さ", []pairing{sameAt("p", map[string]string{"line-height": "25.6px"}, map[string]string{"line-height": "24px"})}, []string{"style:line-height"}},

		// ケース 2
		{"両側とも幅 0 の枠の色", []pairing{sameAt("p",
			map[string]string{"border-bottom-width": "0px", "border-bottom-color": "rgb(1, 2, 3)"},
			map[string]string{"border-bottom-width": "0px", "border-bottom-color": "rgb(4, 5, 6)"})}, []string{}},
		{"片側だけ幅のある枠", []pairing{sameAt("h2",
			map[string]string{"border-bottom-width": "1px", "border-bottom-color": "rgb(1, 2, 3)"},
			map[string]string{"border-bottom-width": "0px", "border-bottom-color": "rgb(4, 5, 6)"})}, []string{"style:border-bottom-color", "style:border-bottom-width"}},

		// ケース 3
		{"段落の行頭の記号", []pairing{sameAt("p", map[string]string{"list-style-type": "disc"}, map[string]string{"list-style-type": "none"})}, []string{}},
		{"項目の行頭の記号", []pairing{sameAt("li", map[string]string{"list-style-type": "disc"}, map[string]string{"list-style-type": "none"})}, []string{"style:list-style-type"}},

		// ケース 4
		{"下線の無い要素の下線の位置と種類", []pairing{sameAt("p",
			map[string]string{"text-decoration-line": "none", "text-underline-offset": "3.2px", "text-decoration-style": "solid"},
			map[string]string{"text-decoration-line": "none", "text-underline-offset": "auto", "text-decoration-style": "dotted"})}, []string{}},
		{"下線のある要素の下線の位置", []pairing{sameAt("a",
			map[string]string{"text-decoration-line": "underline", "text-underline-offset": "3.2px"},
			map[string]string{"text-decoration-line": "underline", "text-underline-offset": "auto"})}, []string{"style:text-underline-offset"}},

		// ケース 8（4.148.0）
		{"読めている画像の文字の色", []pairing{sameAt("img", map[string]string{"color": "rgb(9, 105, 218)"}, map[string]string{"color": "rgb(31, 35, 40)"})}, []string{}},
		{"段落の文字の色", []pairing{sameAt("p", map[string]string{"color": "rgb(9, 105, 218)"}, map[string]string{"color": "rgb(31, 35, 40)"})}, []string{"style:color"}},

		// ケース 5
		{"GitHub が読み込んでいない書体を除けば同じ", []pairing{sameAt("p", map[string]string{"font-family": ghFonts}, map[string]string{"font-family": mvFonts})}, []string{}},
		{"除いても違う書体", []pairing{sameAt("p", map[string]string{"font-family": ghFonts},
			map[string]string{"font-family": mvFonts + `, "Yu Gothic UI"`})}, []string{"style:font-family"}},

		// ケース 6
		{"高さの違いが 0.5px", []pairing{sized(20, 20.5)}, []string{}},
		{"高さの違いが 1px", []pairing{sized(20, 21)}, []string{"size:height"}},

		// ケース 9（4.199.0。BUG-138）: 見出しのアンカー。collect.js が、計算後の値と並べて渡す
		{"見出しのアンカー", []pairing{sameAt("h3", map[string]string{"anchor": "user-content-第1章概要"}, map[string]string{"anchor": "user-content-第1章-概要"})}, []string{"style:anchor"}},
		{"MarkView にだけアンカーが無い見出し", []pairing{sameAt("h1", map[string]string{"anchor": "user-content-a"}, map[string]string{"anchor": ""})}, []string{"style:anchor"}},

		// ケース 10（4.254.0。BUG-182）: 地を background-image のグラデーションで塗ったもの。値は GitHub の実物の計算後のもの
		{"1 色のグラデーションと同じ地の色", []pairing{sameAt("div", painted(clear, solidLight, "auto"), painted("rgb(255, 235, 233)", "none", "auto"))}, []string{}},
		{"透けた 1 色のグラデーションと同じ地の色", []pairing{sameAt("div", painted(clear, solidDark, "auto"), painted("rgba(248, 81, 73, 0.1)", "none", "auto"))}, []string{}},
		{"MarkView の側が 1 色のグラデーション", []pairing{sameAt("div", painted("rgb(255, 235, 233)", "none", "auto"), painted(clear, solidLight, "auto"))}, []string{}},
		{"1 色のグラデーションと違う地の色", []pairing{sameAt("div", painted(clear, solidLight, "auto"), painted("rgb(255, 248, 197)", "none", "auto"))}, []string{"style:background-color"}},
		{"1 色のグラデーションと地の無いもの", []pairing{sameAt("div", painted(clear, solidLight, "auto"), painted(clear, "none", "auto"))}, []string{"style:background-color"}},
		{"2 色のグラデーション", []pairing{sameAt("div", painted(clear, "linear-gradient(rgb(255, 235, 233), rgb(255, 255, 255))", "auto"), painted("rgb(255, 235, 233)", "none", "auto"))},
			[]string{"style:background-color", "style:background-image"}},
		{"一部だけを塗る 1 色のグラデーション", []pairing{sameAt("div", painted(clear, solidLight, "100% 1px"), painted("rgb(255, 235, 233)", "none", "auto"))},
			[]string{"style:background-color", "style:background-image", "style:background-size"}},
		{"下に別の地の色がある 1 色のグラデーション", []pairing{sameAt("div", painted("rgb(255, 255, 255)", solidDark, "auto"), painted("rgba(248, 81, 73, 0.1)", "none", "auto"))},
			[]string{"style:background-color", "style:background-image"}},
		{"地の画像の無い要素の、地の画像の大きさ", []pairing{sameAt("p", painted(clear, "none", "100% 1px"), painted(clear, "none", "auto"))}, []string{}},

		// ケース 7
		{"片方にだけある要素と、文字の違う要素", []pairing{
			{kind: onlyGitHub, github: &element{Tag: "p", Text: "a"}},
			{kind: textDiffers, github: &element{Tag: "p", Text: "a"}, markview: &element{Tag: "p", Text: "b"}},
		}, []string{"only-github:", "text:"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kinds(diff(tt.pairs)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("diff = %q, want %q", got, tt.want)
			}
		})
	}
}

// ケース 10 の続き（BUG-182）: 出力には、透明ではなく塗った色を出す。集めた要素そのものは書き換えない（-dump は集めたまま出す）。
func TestDiffShowsPaintedColor(t *testing.T) {
	const image = "linear-gradient(rgb(255, 235, 233), rgb(255, 235, 233))"
	p := sameAt("div", painted("rgba(0, 0, 0, 0)", image, "auto"), painted("rgb(255, 248, 197)", "none", "auto"))
	ds := diff([]pairing{p})
	if len(ds) != 1 {
		t.Fatalf("違い = %q, want 1 件", kinds(ds))
	}
	if got := ds[0].github.Style["background-color"]; got != "rgb(255, 235, 233)" {
		t.Errorf("GitHub の側の地の色 = %q, want %q", got, "rgb(255, 235, 233)")
	}
	if got := p.github.Style["background-color"]; got != "rgba(0, 0, 0, 0)" {
		t.Errorf("集めた要素の地の色 = %q。書き換えない", got)
	}
}
