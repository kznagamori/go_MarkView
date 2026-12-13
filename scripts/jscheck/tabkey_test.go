// Tab キーの判定の場所の検査に対するテスト（UT-830 の tabKeyUses）。
//
// 根拠: BR-052 / IMP-244 / NFR-061。docs/bugs/2026-12-13-bug-052-shift-tab-key-webkitgtk.md。
package main

import (
	"errors"
	"reflect"
	"testing"
)

// utilOK は IMP-244 のとおりの util.js（UT-830 の tabKeyUses の表のケース 1）。
const utilOK = `// isTabKey は Tab か Shift+Tab か。
export function isTabKey(event) {
  return event.key === 'Tab' || event.code === 'Tab';
}
`

// TestTabKeyUses_Outside は、isTabKey の外の比較を 1 件ずつ拾うことを検証する
// （UT-830 の tabKeyUses の表のケース 2・3・5）。
func TestTabKeyUses_Outside(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want finding
	}{
		{
			name: "ケース 2: codeedit.js の event.key の比較（BUG-052 の形）。ファイルと行を持つ",
			src:  "function onEditorKey(event) {\n  // Tab で字下げ\n  if (event.key === \"Tab\" && !event.ctrlKey) {\n    indent();\n  }\n}\n",
			want: finding{"codeedit.js", 3, `if (event.key === "Tab" && !event.ctrlKey) {`},
		},
		{"ケース 3: 左右が逆", "a();\nif ('Tab' === e.key) b();", finding{"codeedit.js", 2, `if ('Tab' === e.key) b();`}},
		{"ケース 3: == と、変数に取り出した key", `return key == "Tab";`, finding{"codeedit.js", 1, `return key == "Tab";`}},
		{"ケース 3: !==", `if (e.key !== "Tab") return;`, finding{"codeedit.js", 1, `if (e.key !== "Tab") return;`}},
		{"ケース 3: != の左右が逆", `if ("Tab" != e.key) return;`, finding{"codeedit.js", 1, `if ("Tab" != e.key) return;`}},
		{"ケース 3: switch の case", "switch (e.key) {\n  case \"Tab\":\n    b();\n}", finding{"codeedit.js", 2, `case "Tab":`}},
		{"ケース 3: テンプレート文字列", "if (e.key === `Tab`) b();", finding{"codeedit.js", 1, "if (e.key === `Tab`) b();"}},
		{"ケース 3: 配列に並べて探す", `if (["Enter", "Tab"].includes(e.key)) b();`, finding{"codeedit.js", 1, `if (["Enter", "Tab"].includes(e.key)) b();`}},
		{"ケース 5: event.code の比較（判定を isTabKey に集める）", `if (event.code === "Tab") b();`, finding{"codeedit.js", 1, `if (event.code === "Tab") b();`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tabKeyUses([]file{{"codeedit.js", tt.src}, {"util.js", utilOK}})
			if err != nil {
				t.Fatalf("tabKeyUses() error = %v", err)
			}
			if want := []finding{tt.want}; !reflect.DeepEqual(got, want) {
				t.Errorf("tabKeyUses() = %v, want %v", got, want)
			}
		})
	}
}

// TestTabKeyUses_Util は、util.js の中でも isTabKey の外と 2 回目の比較を拾うことを検証する
// （UT-830 の tabKeyUses の表のケース 7）。
func TestTabKeyUses_Util(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want finding
	}{
		{
			name: "ケース 7: isTabKey のほかにも書いた",
			src:  utilOK + "function isShiftTab(event) {\n  return event.shiftKey && event.key === 'Tab';\n}\n",
			want: finding{"util.js", 6, "return event.shiftKey && event.key === 'Tab';"},
		},
		{
			name: "ケース 7: 比較が isTabKey より前にある",
			src:  "const isTab = (event) => event.key === 'Tab';\n" + utilOK,
			want: finding{"util.js", 1, "const isTab = (event) => event.key === 'Tab';"},
		},
		{
			name: "ケース 7: isTabKey の中に 2 か所ある",
			src:  "export function isTabKey(event) {\n  if (event.key === 'Tab' || event.code === 'Tab') return true;\n  return event.key === 'Tab';\n}\n",
			want: finding{"util.js", 3, "return event.key === 'Tab';"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tabKeyUses([]file{{"util.js", tt.src}})
			if err != nil {
				t.Fatalf("tabKeyUses() error = %v", err)
			}
			if want := []finding{tt.want}; !reflect.DeepEqual(got, want) {
				t.Errorf("tabKeyUses() = %v, want %v", got, want)
			}
		})
	}
}

// TestTabKeyUses_NoTabKey は、util.js に判定が見つからないときに失敗することを検証する
// （UT-830 の tabKeyUses の表のケース 6）。
//
// **ほかに違反が無くても通さない。** 判定が消えたか、書き方が変わって拾えていない。
func TestTabKeyUses_NoTabKey(t *testing.T) {
	tests := []struct {
		name  string
		files []file
	}{
		{"util.js に比較が 1 つも無い", []file{{"util.js", "export function isTabKey(event) {\n  return event.keyCode === 9;\n}\n"}}},
		{"event.code の比較しか無い", []file{{"util.js", "export function isTabKey(event) {\n  return event.code === 'Tab';\n}\n"}}},
		{"isTabKey が無い", []file{{"util.js", "export function formatSize(n) {\n  return `${n} B`;\n}\n"}}},
		{"isTabKey が別のファイルにある", []file{{"keys.js", utilOK}}},
		{"util.js が無い", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tabKeyUses(tt.files)
			if !errors.Is(err, errNoTabKey) {
				t.Errorf("tabKeyUses() = %v, %v, want errNoTabKey", got, err)
			}
		})
	}
}

// TestTabKeyUses_NoTabCode は、isTabKey が event.key しか見ていないときに失敗することを検証する
// （UT-830 の tabKeyUses の表のケース 9。4.135.0）。**判定が 1 か所に集まっていても、WebKitGTK の Shift+Tab で
// 働かない**（BUG-052 の直しが半分だけの形）。
func TestTabKeyUses_NoTabCode(t *testing.T) {
	got, err := tabKeyUses([]file{
		{"overlay.js", "if (!isTabKey(event)) return;"},
		{"util.js", "export function isTabKey(event) {\n  return event.key === 'Tab';\n}\n"},
	})
	if !errors.Is(err, errNoTabCode) {
		t.Errorf("tabKeyUses() = %v, %v, want errNoTabCode", got, err)
	}
	if len(got) != 0 {
		t.Errorf("tabKeyUses() = %v, want 違反の一覧は空（場所は合っている）", got)
	}
}

// TestTabKeyUses_NoTabKeyKeepsFindings は、isTabKey がまだ無い形でも、散らばった比較を一緒に返すことを
// 検証する（UT-830 の tabKeyUses の表のケース 2 と 6 が重なる形。BUG-052 を直す前の実物がこれである）。
func TestTabKeyUses_NoTabKeyKeepsFindings(t *testing.T) {
	got, err := tabKeyUses([]file{
		{"overlay.js", `if (event.key !== "Tab") return;`},
		{"util.js", "export function formatSize(n) {\n  return `${n} B`;\n}\n"},
	})
	if !errors.Is(err, errNoTabKey) {
		t.Errorf("tabKeyUses() error = %v, want errNoTabKey", err)
	}
	if want := []finding{{"overlay.js", 1, `if (event.key !== "Tab") return;`}}; !reflect.DeepEqual(got, want) {
		t.Errorf("tabKeyUses() = %v, want %v", got, want)
	}
}

// TestTabKeyUses_NoOverDetection は、正しい形と、比較でない "Tab" を拾わないことを検証する
// （UT-830 の tabKeyUses の表のケース 1・4・8）。**過検出は「検査が厳しすぎる」で片づけられ、やがて検査ごと外される。**
func TestTabKeyUses_NoOverDetection(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"ケース 1: ほかのファイルは isTabKey を使うだけ", `if (!isTabKey(event)) return;`},
		{"ケース 4: ツールチップの文言", `button.title = "Tab / Shift+Tab";`},
		{"ケース 4: aria-label にちょうど Tab", `button.setAttribute("aria-label", "Tab");`},
		{"ケース 4: 代入と、引数の既定値と、対応表の値", `const label = "Tab"; function f(name = "Tab") {} const keys = { tab: "Tab", list: ["Tab"] };`},
		{"ケース 4: TabList との比較", `if (kind === "TabList") b();`},
		{"ケース 4: 比較の式の、別の枝の値", `const label = key === "Enter" ? "Tab" : other;`},
		{"ケース 8: 行のコメント", `// event.key === "Tab" とは書かない`},
		{"ケース 8: 行をまたぐコメントと、式の後のコメント", "/* event.key === \"Tab\"\n   は L1 で働かない */\na(); // case \"Tab\":"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tabKeyUses([]file{{"codeedit.js", tt.src}, {"util.js", utilOK}})
			if err != nil {
				t.Fatalf("tabKeyUses() error = %v", err)
			}
			if len(got) != 0 {
				t.Errorf("tabKeyUses() = %v, want 違反なし", got)
			}
		})
	}
}
