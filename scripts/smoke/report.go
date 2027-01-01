package main

// ページ（harness.js / collect.js）から返る結果の型（BR-054）。**ページは事実だけを返し、判定は Go 側で行う。**
// main.go から分けた（400 行の目安。IMP-011。v1.2.0 で見える文字の照合の結果が増えたため）。

// report はページから返る結果（harness.js と対になる）。
type report struct {
	Mermaid          []diagramBlock `json:"mermaid"`
	PlantUML         []diagramBlock `json:"plantuml"`
	PlantUMLRejected []diagramBlock `json:"plantumlRejected"`
	Math             mathResult     `json:"math"`
	Images           imageReport    `json:"images"`
	Errors           []string       `json:"errors"`
	Console          []string       `json:"console"`
	ElapsedMS        int            `json:"elapsedMs"`
	UserAgent        string         `json:"userAgent"`
	Fatal            string         `json:"fatal"`
	LoadError        string         `json:"loadError"` // 本番の lazy.js を読めなかった理由（judge。UT-819 のケース 19）
	Lost             []string       `json:"lost"`      // ブラウザが読めなかったファイルのパス（delivery.go。BUG-080）

	// v1.1.0 で足した検査（BR-054, E2E-109 の 8〜10）。
	IDs  idReport   `json:"ids"`
	Sort sortReport `json:"sort"`
	Refs refReport  `json:"refs"`

	// v1.2.0 で足した検査（BR-054, E2E-109 の 12。UT-817）。
	Visible visibleReport `json:"visible"`

	// 4.133.0 の検査（E2E-109 の 14〜18。UT-825〜UT-829）。**部ごとに、集めるものだけが入る**（passes.go）。
	Wave       waveReport      `json:"wave"`       // assets 部
	WaveLimits waveLimitReport `json:"waveLimits"` // assets 部
	Overflow   overflowReport  `json:"overflow"`   // assets 部
	GitHub     githubReport    `json:"github"`     // github 部
	Engine     engineReport    `json:"engine"`     // engine 部
	Speed      speedReport     `json:"speed"`      // headings 部
	Places     placesReport    `json:"places"`     // headings 部（place.go。4.325.0）

	Measure measureReport `json:"measure"` // assets 部（collectmeasure.js。4.168.0）
	Scale   scaleReport   `json:"scale"`   // scale 部（4.159.0）
	Style   styleReport   `json:"style"`   // style 部（4.172.0）

	Comments commentsReport `json:"comments"` // comments 部（4.172.0）
	CodeView codeViewReport `json:"codeView"` // assets 部と github 部（codeview.go。4.187.0）
	Overlay  overlayReport  `json:"overlay"`  // github 部（overlay.go。4.318.0）
	LinkRing linkRingReport `json:"linkRing"` // github 部（linkring.go。4.326.0）

	BodyPlace bodyPlaceReport `json:"bodyPlace"` // github 部（bodyplace.go。4.329.0）

	FrontMatter frontMatterReport `json:"frontMatter"` // github 部（frontmatter.go。4.335.0）

	Search searchReport `json:"search"` // assets 部（search.go。4.198.0）

	Picture pictureReport `json:"picture"` // assets 部（picture.go。4.172.0）
	// ThemesLoaded は、ページが PlantUML のテーマの定義（themes.js）を読み込んだか（assets 部。UT-827 のケース 14。4.172.0）。
	ThemesLoaded bool `json:"themesLoaded"`
}

// imageReport は読み込みに失敗した画像の扱い（IMP-226, DSP-123）。
type imageReport struct {
	Imgs     []imageInfo  `json:"imgs"`
	Broken   []brokenInfo `json:"broken"`
	Legacy   int          `json:"legacy"` // img.is-broken の数。4.32.0 より前のフック
	Imported bool         `json:"imported"`
	Error    string       `json:"error"`
}

type imageInfo struct {
	Alt          string `json:"alt"`
	ClassName    string `json:"className"`
	Complete     bool   `json:"complete"`
	NaturalWidth int    `json:"naturalWidth"`
	InDiagram    bool   `json:"inDiagram"` // 図の器（.wavedrom-rendered）の中か（IMP-228。UT-811 のケース 14）
}

type brokenInfo struct {
	TagName   string `json:"tagName"`
	ClassName string `json:"className"`
	Text      string `json:"text"`
}

type diagramBlock struct {
	Index  int    `json:"index"`
	Block  int    `json:"block"` // 図のブロックの一覧（refReport.Blocks）の何番目か。無ければ -1
	Head   string `json:"head"`
	SVG    int    `json:"svg"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Error  string `json:"error"`

	// Mermaid だけが返す（collect.js の collectMermaid と collectLook。UT-816, UT-819 のケース 28）。
	Text      int      `json:"text"`      // 図の中の、見える文字の数
	Nodes     []string `json:"nodes"`     // フローチャートのノードの、計算後の地と枠の色の組（重複を除く）
	EdgeBoxes []string `json:"edgeBoxes"` // フローチャートの線のラベルの箱の、計算後の枠の色（重複を除く）

	// 影と、URL を付けたノード（collectshadow.js。UT-816 のケース 20〜26。BUG-117・BUG-118。4.187.0）。
	Shadows      []string     `json:"shadows"`      // 影の色（重複を除く）
	Filtered     int          `json:"filtered"`     // 影の付いた要素の数
	Leftovers    int          `json:"leftovers"`    // drop-shadow() のまま残った要素の数（WebKitGTK は描かない）
	Lost         []string     `json:"lost"`         // 指す <filter> が同じ図に無い filter の値
	Actors       int          `json:"actors"`       // シーケンス図の登場人物の箱の数
	ActorShadows int          `json:"actorShadows"` // そのうち影の付いた数
	Linked       []linkedNode `json:"linked"`       // URL を付けたノード（書き手が文字の色を決めたものを除く）
	Tinted       []linkedNode `json:"tinted"`       // そのうち、書き手が文字の色を決めたもの（4.190.0）

	shadowForms // 影の描き方（UT-816 のケース 27〜31。4.314.0）
}

// linkedNode は、click で URL を付けた Mermaid のノード 1 つ（MD-081, DSP-024）。
type linkedNode struct {
	Shadow    bool   `json:"shadow"`    // 影があるか
	Color     string `json:"color"`     // ラベルの文字の、計算後の色
	Underline bool   `json:"underline"` // ラベルの文字に下線が引かれるか
}

type mathResult struct {
	Total  int      `json:"total"`
	KaTeX  int      `json:"katex"`
	Failed []string `json:"failed"`
	Late   lateMath `json:"late"` // 描く相手の選び方（latemath.go。4.320.0）
}
