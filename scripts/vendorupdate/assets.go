package main

// 本ファイルは、どの同梱資産の何を取り出すかの表を持つ（BR-042, BR-043 の「取り出すもの」）。
//
// main.go が 400 行の目安（IMP-011）に近づいたため分けた。

// asset は同梱資産 1 件の取得方法（BR-042）。
type asset struct {
	name string // vendor.json の name。**既存の値と一致させる**
	pkg  string // npm のパッケージ名
	dir  string // frontend/vendor/ の下のディレクトリ名

	// files は tarball 内のパス（package/ を除く）と、置き先の対応。
	files map[string]string

	// tree は、直下のファイルをすべて取り出す階層（下の階層は取らない）。KaTeX のフォントと Mermaid の chunks/ に使う。
	tree map[string]string

	// read は**置かずに**中身だけを読むもの（tarball 内のパス）。照合にだけ使う（BR-043 の表の 4）。
	//
	// frontend/vendor/ にあるものは実行ファイルに埋め込まれるため、画面の使わないものを置かない。
	read []string

	// preserve は入れ替えのときに**残す**階層（BR-042）。
	//
	// PlantUML の licenses/ には Viz.js / Graphviz / Expat の全文が入って
	// おり、**自動更新はこれを取りに行かない**（人が 1 度取得してコミットする）。
	// install は入れ替えの前にディレクトリごと消すため、ここに挙げておかないと
	// **CI が回った瞬間に全文が消える。** NFR-051（著作権表示と全文の保持）に
	// 直接触れる。WaveDrom と JSON5 の licenses/ も同じである。
	preserve []string
}

// 照合（BR-043）と中のものの読み取りで、置き先を直に使うものの名前。
const (
	plantUMLName = "PlantUML"
	plantUMLDir  = "plantuml"

	json5Dir    = "json5"
	json5Script = "index.min.js"

	packageJSON = "package.json"
)

var assets = []asset{
	{
		name: mermaidName,
		// すべての図種別・配置・ラベルの機能が入った配布物（MD-080。利用者の判断。4.168.0）。12 までは `mermaid`。
		pkg: "@mermaid-js/mermaid-max",
		dir: mermaidDir,
		files: map[string]string{
			"dist/mermaid-max.esm.min.mjs": "mermaid-max.esm.min.mjs",
			"LICENSE":                      "LICENSE",
			mermaidNotice:                  mermaidNotice, // 中のもの 16 件の一覧と全文。照合にも使う（mermaid.go）
		},
		// **選別しない。** 本体が、描く図の種類に要るファイルを相対の場所から読む。
		tree: map[string]string{"dist/chunks/": "chunks/"},
		// elkjs（EPL-2.0）の全文。告知には場所しか書かれていない。
		preserve: []string{"licenses"},
	},
	{
		name: "KaTeX",
		pkg:  "katex",
		dir:  "katex",
		files: map[string]string{
			"dist/katex.min.js":  "katex.min.js",
			"dist/katex.min.css": "katex.min.css",
			"LICENSE":            "LICENSE",
		},
		// **フォントを選別しない。** CSS が参照するものが 1 つでも欠けると
		// 404 になる。合計でも 1 MB 程度に収まる。
		tree: map[string]string{"dist/fonts/": "fonts/"},
	},
	{
		name: plantUMLName,
		pkg:  "@plantuml/core",
		dir:  plantUMLDir,
		// **emoji.js と openiconic.js は取らない**（AR-020）。themes.js は、置く前に配布できないテーマの行を除く
		// （themes.go の takeThemes。BR-042）。
		files: map[string]string{
			"plantuml.js":   "plantuml.js",
			"viz-global.js": "viz-global.js",
			"themes.js":     "themes.js",
			"LICENSE":       "LICENSE",
		},
		preserve: []string{"licenses"},
	},
	{
		name: waveDromName,
		pkg:  "wavedrom",
		dir:  "wavedrom",
		// **標準のスキン（skins/default.js）は取らない。** 本体に入っている（AR-020）。
		//
		// スキンを skins/ ごと取らないのは、tarball の skins/ に開発用の width.html があるためである。
		// 名前で挙げておけば、スキンの名前が変わったときに取得の失敗として気づける。
		files: map[string]string{
			"wavedrom.unpkg.min.js": "wavedrom.unpkg.min.js",
			"skins/dark.js":         "skins/dark.js",
			"skins/narrow.js":       "skins/narrow.js",
			"skins/narrower.js":     "skins/narrower.js",
			"skins/narrowerer.js":   "skins/narrowerer.js",
			"skins/lowkey.js":       "skins/lowkey.js",
			"LICENSE":               "LICENSE",
		},
		read:     []string{packageJSON},
		preserve: []string{"licenses"},
	},
	{
		name: json5Name,
		pkg:  "json5",
		dir:  json5Dir,
		files: map[string]string{
			"dist/index.min.js": json5Script,
			"LICENSE.md":        "LICENSE.md",
		},
		preserve: []string{"licenses"},
	},
}
