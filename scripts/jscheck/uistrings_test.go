// 使われていない UI 文言の検査に対するテスト（UT-830 の unusedStrings）。
//
// 根拠: BR-052 / IMP-290。docs/bugs/2026-12-13-bug-044-open-anyway-rendering-label.md。
// 対象範囲の扱いは UT-002（`scripts/` の検証ロジックは単体テストの対象）。
//
// **実物のリポジトリを見ない**（UT-810 の NOTE と同じ理由）。実物に対する検査はコマンド自身が
// 行い、CI が実行する（BR-052）。ここで確かめるのは「拾い方が正しいか」だけである。
package main

import (
	"errors"
	"reflect"
	"testing"
)

// usesOpen は、S.open だけを使うモジュール（UT-830 のケース 1 の「ほかのファイル」）。
var usesOpen = file{name: "toolbar.js", src: `button.title = S.open;`}

// names は違反を「ファイル:行 名前」ではなく名前だけの並びにする（行は TestUnusedStrings_Line が見る）。
func names(found []finding) []string {
	var out []string
	for _, f := range found {
		out = append(out, f.text)
	}
	return out
}

// TestUnusedStrings は、参照の無い文言だけを拾うことを検証する（UT-830 の unusedStrings の表のケース 1〜6・8）。
func TestUnusedStrings(t *testing.T) {
	const twoItems = "export const S = {\n  open: \"Open\",\n  rendering: \"Rendering...\",\n};\n"

	tests := []struct {
		name  string
		files []file
		want  []string
	}{
		{
			name:  "ケース 1: 文言だけがあり、使う処理が無い（BUG-044 そのもの）",
			files: []file{{"strings.js", twoItems}, usesOpen},
			want:  []string{"rendering"},
		},
		{
			name: "ケース 4: 定義の行にだけ現れる（項目自身の値の中の参照を数えない）",
			files: []file{{"strings.js", `export const S = {
  open: "Open",
  rendering: () => S.rendering,
};`}, usesOpen},
			want: []string{"rendering"},
		},
		{
			name: "ケース 5: 名前の前方一致で使われているとしない",
			files: []file{
				{"strings.js", `export const S = { open: "Open", openAnyway: "Open anyway" };`},
				{"overlay.js", `button.textContent = S.openAnyway;`},
			},
			want: []string{"open"},
		},
		{
			name: "ケース 6: 値が関数の項目を使わない",
			files: []file{
				{"strings.js", "export const S = {\n  open: \"Open\",\n  waveSyntax: (m) => `Cannot read: ${m}`,\n};"},
				usesOpen,
			},
			want: []string{"waveSyntax"},
		},
		{
			name: "ケース 8: 参照がコメントの中にだけある",
			files: []file{
				{"strings.js", twoItems},
				usesOpen,
				{"overlay.js", "// 押したら S.rendering に変える\n/* 戻すときは\n   S.rendering を外す */\nlet pressed; // S.rendering"},
			},
			want: []string{"rendering"},
		},
		{
			name:  "ケース 2: 別のファイルが使っていれば違反なし",
			files: []file{{"strings.js", twoItems}, usesOpen, {"overlay.js", `button.textContent = S.rendering;`}},
			want:  nil,
		},
		{
			name: "ケース 3: strings.js の中の対応表からの参照も数える",
			files: []file{
				{"strings.js", "export const S = {\n  open: \"Open\",\n  notFound: (p) => `File not found: ${p}`,\n};\nconst statusText = {\n  \"not-found\": (e) => S.notFound(e.path),\n};"},
				usesOpen,
			},
			want: nil,
		},
		{
			name: "ケース 6: 値が関数の項目を使う",
			files: []file{
				{"strings.js", "export const S = {\n  open: \"Open\",\n  waveSyntax: (m) => `Cannot read: ${m}`,\n};"},
				usesOpen,
				{"wave.js", `reason.textContent = S.waveSyntax(message);`},
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := unusedStrings(tt.files)
			if err != nil {
				t.Fatalf("unusedStrings() error = %v", err)
			}
			if !reflect.DeepEqual(names(got), tt.want) {
				t.Errorf("unusedStrings() = %v, want %v", names(got), tt.want)
			}
		})
	}
}

// TestUnusedStrings_Line は、違反が定義のファイルと行を持つことを検証する（UT-830 のケース 1）。
// **どこを消すか・どこから使うかを決めるのに、定義の場所が要る。**
func TestUnusedStrings_Line(t *testing.T) {
	src := "// 見出し\n/* 2 行の\n   コメント */\nexport const S = {\n  open: \"Open\",\n  rendering: \"Rendering...\",\n};\n"

	got, err := unusedStrings([]file{{"strings.js", src}, usesOpen})
	if err != nil {
		t.Fatalf("unusedStrings() error = %v", err)
	}
	if want := []finding{{file: "strings.js", line: 6, text: "rendering"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("unusedStrings() = %v, want %v", got, want)
	}
}

// TestUnusedStrings_NoItems は、項目を読み取れないときに失敗することを検証する（UT-830 のケース 7）。
//
// **0 件を「違反なし」にしない。** strings.js の書き方が変わると、検査が緑のまま何も見なくなる。
func TestUnusedStrings_NoItems(t *testing.T) {
	tests := []struct {
		name  string
		files []file
	}{
		{"S の宣言が無い（名前が変わった）", []file{{"strings.js", `export const TEXT = { open: "Open" };`}, usesOpen}},
		{"S が { } で始まらない", []file{{"strings.js", `export const S = Object.freeze({ open: "Open" });`}, usesOpen}},
		{"S の項目が 1 つも無い", []file{{"strings.js", `export const S = {};`}, usesOpen}},
		{"strings.js が無い（場所が変わった）", []file{usesOpen}},
		{"ファイルが 1 つも無い", nil},
		// 読めない項目を飛ばすと、その項目だけが検査から外れる
		{"読めない形の項目がある（別のオブジェクトの展開）", []file{{"strings.js", `export const S = { open: "Open", ...MORE };`}, usesOpen}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := unusedStrings(tt.files)
			if !errors.Is(err, errNoStrings) {
				t.Errorf("unusedStrings() = %v, %v, want errNoStrings", got, err)
			}
		})
	}
}

// TestUnusedStrings_Source は、実物の strings.js と、それを使うモジュールの書き方で、拾い方が崩れない
// ことを検証する（UT-830。ケース 1〜8 が、そこで使われている書き方でも成り立つこと）。
//
// どのケースも、文言の `used` は使われ、`unused` は使われていない。**字句の取り違えは、どちらかの側の
// 誤りとして現れる**——参照を読み落とせば used が、文字やコメントを参照と読めば unused が変わる。
func TestUnusedStrings_Source(t *testing.T) {
	const defs = "export const S = { used: \"U\", unused: \"N\" };\n"

	tests := []struct {
		name  string
		defs  string
		other string
	}{
		{"値に , と } と引用符を含む", "export const S = {\n  used: \"a, b } \\\" c\",\n  unused: 'it\\'s {',\n};", "x(S.used);"},
		{"値がコメントと行をまたぐ関数", "export const S = {\n  // used: 説明 }, S.unused\n  used: (a, b) =>\n    (a ? `${a}, ${b}` : { b }.b), // 末尾\n  unused: () => { return [1, 2]; },\n};", "x(S.used(1, 2));"},
		{"入れ子の値の中の名前は項目ではない", "export const S = {\n  used: { inner: 1, deep: { more: 2 } },\n  unused: \"N\",\n};", "x(S.used.inner);"},
		{"ほかの項目の値の中の参照は数える", "export const S = { used: () => S.inner, inner: \"I\", unused: \"N\" };", "x(S.used());"},
		{"テンプレート文字列の ${} の中の参照", defs, "t = `${S.used} (${keyLabel(`a${1}`)}) S.unused`;"},
		{"${} の中の { } の後の参照", defs, "t = `${{ a: 1 }.a + S.used} S.unused`;"},
		{"文字列の中は参照ではない", defs, "a = \"S.unused\"; b = 'S.unused'; c = S.used;"},
		{"文字列の中の // はコメントではない", defs, "a = \"https://example.com\"; b = S.used;"},
		{"正規表現の中の // と引用符", defs, "a = /[/\"'`]\\/\\//.test(b); c = S.used;"},
		{"if の条件の後の正規表現", defs, "if (ok) /\"/.exec(a); c = S.used;"},
		{"割り算は正規表現ではない", defs, "a = (w + 1) / 2; b = S.used; c = h / 2; d = list[0] / 2;"},
		{"ほかのオブジェクトの S は参照ではない", defs, "a = keys.S.unused; b = S.used;"},
		{"文字列で引く参照", defs, "a = S[\"used\"]; b = CSS.unused;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := unusedStrings([]file{{"strings.js", tt.defs}, {"a.js", tt.other}})
			if err != nil {
				t.Fatalf("unusedStrings() error = %v", err)
			}
			if want := []string{"unused"}; !reflect.DeepEqual(names(got), want) {
				t.Errorf("unusedStrings() = %v, want %v", names(got), want)
			}
		})
	}
}

// TestUnusedStrings_BrokenSource は、字句に分けられないソースで失敗することを検証する（UT-830 のケース 7 と
// 同じ理由）。読み飛ばすと、その後ろの参照と違反をまるごと見落とす。
func TestUnusedStrings_BrokenSource(t *testing.T) {
	for _, src := range []string{"a = \"閉じていない\nb = c\";", "/* 閉じていない", "a = `${b", "a = `閉じていない", "a = /[閉じていない\n"} {
		t.Run(src, func(t *testing.T) {
			files := []file{{"strings.js", `export const S = { open: "Open" };`}, usesOpen, {"broken.js", src}}
			if got, err := unusedStrings(files); err == nil {
				t.Errorf("unusedStrings() = %v, nil, want エラー", got)
			}
			if _, err := tabKeyUses(files); err == nil || errors.Is(err, errNoTabKey) {
				t.Errorf("tabKeyUses() error = %v, want 読み取りのエラー", err)
			}
		})
	}
}
