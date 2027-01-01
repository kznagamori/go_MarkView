package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 図の見た目の設定（FR-073, MD-092, DSP-275）の部（BR-054, E2E-109 の 21, UT-835。4.172.0）。
//
// 決めた図を、設定を替えながら同じページで描き直し、色の事実を段ごと・図ごとに受け取る（collectstyle.js）。ここには、
// 決めた図・設定の段・期待する色を置く。判定は stylecheck.go。
//
// **assets 部と分ける**のは、Mono などを当てて描くと、既定の色の検査（UT-816）とぶつかるためである。

// styleRole は、図をどう見るか。
type styleRole int

const (
	roleBox      styleRole = iota // 箱を持つ図。選んだ色にそろう
	roleChart                     // 色で項目を見分けるグラフ。項目の色は残り、題や凡例の文字だけがそろう
	roleOwn                       // 図が自分で見た目を書いている。選んだ色が 1 つも無い（MD-092）
	rolePart                      // 1 つの箱だけに、図が色を書いている。ほかの箱は選んだ色（UT-835 のケース 9）
	roleError                     // 誤りのある図（処理系のエラー図）
	roleFixed                     // 処理系が見た目の指定を見ない図（salt）。どの設定でも同じ（Classic の地だけが変わる。4.177.0）
	roleKept                      // 設定を当てない図（!theme・creole・中身の無いもの）。Classic でも Default の色なしと同じ（4.177.0）
	roleWave                      // WaveDrom。形の指定なし
	roleWaveSkin                  // WaveDrom。原文が幅の形を指定している
	roleWaveReg                   // WaveDrom のビットの配置。欄に種類（type）の色がある（4.177.0）
	roleLink                      // リンクを持つ図。リンクの文字の色だけを見る（stylelinkcolor.go。BUG-241。4.331.0）
)

// followsSetting は、図の色が、書いた人や処理系の決めた色ではなく、設定のとおりになるはずかを返す。
func (r styleRole) followsSetting() bool {
	return r != roleOwn && r != rolePart && r != roleError && r != roleFixed && r != roleKept && r != roleLink
}

// styleGroup は、Mermaid の図の、ほかの部品を囲む入れ物（サブグラフ・名前空間・入れ子を持つ状態）の見方。
type styleGroup int

const (
	groupNone   styleGroup = iota
	groupGround            // 地だけを見る。入れ子を持つ状態の枠は、テーマの線の色のまま（DSP-275）
	groupBorder            // 地と枠を見る（サブグラフ・名前空間）
)

// styleDiagram は決めた図 1 つ。
type styleDiagram struct {
	Name   string
	Lang   string // mermaid / plantuml / wavedrom
	Source string
	Role   styleRole
	Own    []string // 図が自分で書いた色（roleOwn と rolePart）

	// Solid は、塗りだけで形を見せる部品（開始の丸・fork の棒）を持つ PlantUML の図か（UT-835 のケース 27。4.177.0）
	Solid bool

	// Group は、ほかの部品を囲む入れ物の見方（UT-835 のケース 29。BUG-127。4.187.0）
	Group styleGroup

	// Lifelines は、シーケンス図なら 2 回以上出る名前（engine.go の lifelineProblem。BUG-103。4.173.0）
	Lifelines []string
}

// 図が自分で書いた色。**選べる 5 色と、既定の値のどれとも違う色にする**（混ざったことを見分けるため）。
const (
	ownBox    = "#ffd000"
	ownBorder = "#7a3e00"
	ownLine   = "#00695c"
)

// styleErrorLine は、誤りのある図の、誤りの行の番号（原文の行。UT-835 のケース 17）。
const styleErrorLine = 3

// styleDiagrams は決めた図の一覧（UT-835 の表）。**原文はここに持つ**——手動テストの検証用データは節の番号で指しており、
// 検査のために節を足せない（06 章 BR-054）。ラベルは英語にする（CI の Linux に日本語の書体が無くても読める）。
var styleDiagrams = []styleDiagram{
	{Name: "flowchart", Lang: "mermaid", Role: roleBox, Group: groupBorder, Source: "flowchart LR\n  subgraph group1 [Group title]\n    A[Start box] -- edge label --> B{Choice}\n  end\n  B --> C[(Store)]"},
	// 文字が箱の外にあるか、箱が無い形（4.177.0）
	{Name: "箱の無い形の flowchart", Lang: "mermaid", Role: roleBox, Source: "flowchart LR\n  A[Box] --> B@{ shape: text, label: \"plain\" }\n  B --> C@{ shape: brace, label: \"comment\" }\n  C --> D@{ icon: \"x:y\", form: \"square\", label: \"below\", pos: \"b\" }"},
	{Name: clickFlow, Lang: "mermaid", Role: roleBox, Source: clickFlowSource}, // 部品の作りが変わる（styleclick.go。BUG-242）
	{Name: "sequenceDiagram", Lang: "mermaid", Role: roleBox, Source: "sequenceDiagram\n  autonumber\n  title Sequence title\n  participant A as Alice\n  actor B as Bob\n  participant S@{ \"type\" : \"database\" } as Store\n  A->>B: message one\n  Note over A,B: note text\n  loop every day\n    B-->>A: message two\n  end"},
	{Name: "classDiagram", Lang: "mermaid", Role: roleBox, Group: groupBorder, Source: "classDiagram\n  namespace Shapes {\n    class Circle {\n      +int radius\n      +area() int\n    }\n  }\n  class Owner\n  Owner \"1\" --> \"*\" Circle : owns\n  Contract ()-- Owner\n  note for Owner \"class note\""},
	{Name: "erDiagram", Lang: "mermaid", Role: roleBox, Source: "erDiagram\n  CUSTOMER ||--o{ ORDER : places\n  CUSTOMER {\n    string name\n    int age\n  }"},
	{Name: "stateDiagram", Lang: "mermaid", Role: roleBox, Group: groupGround, Source: "stateDiagram-v2\n  [*] --> Idle\n  Idle --> Busy : begin\n  state Busy {\n    Reading --> Writing\n    state Writing {\n      Draft --> Final\n    }\n  }\n  note right of Idle : state note"},
	// 要求図と C4 は、テーマの色と別に決まった色を持つ（4.177.0）
	{Name: "requirementDiagram", Lang: "mermaid", Role: roleBox, Source: "requirementDiagram\n  requirement test_req {\n    id: 1\n    text: the test text.\n    risk: high\n    verifymethod: test\n  }\n  element test_entity {\n    type: simulation\n  }\n  test_entity - satisfies -> test_req"},
	{Name: "C4Context", Lang: "mermaid", Role: roleBox, Source: "C4Context\n  title System title\n  Person(user, \"Customer\", \"A customer\")\n  System(bank, \"Banking\", \"Lets customers\")\n  System_Ext(mail, \"Mail\", \"Sends mails\")\n  Rel(user, bank, \"Uses\")\n  Rel(bank, mail, \"Sends\")"},
	{Name: "pie", Lang: "mermaid", Role: roleChart, Source: "pie title Pie title\n  \"Alpha\" : 40\n  \"Beta\" : 30\n  \"Gamma\" : 20\n  \"Delta\" : 10"},
	{Name: "xychart", Lang: "mermaid", Role: roleChart, Source: "xychart-beta\n  title \"Chart title\"\n  x-axis [jan, feb, mar]\n  y-axis \"Amount\" 0 --> 10\n  bar [3, 7, 5]\n  line [2, 6, 8]"},
	{Name: "gitGraph", Lang: "mermaid", Role: roleChart, Source: "gitGraph\n  commit\n  branch develop\n  commit\n  checkout main\n  commit"},
	{Name: "timeline", Lang: "mermaid", Role: roleChart, Source: "timeline\n  title Timeline title\n  section One\n    2002 : Alpha\n    2004 : Beta : Gamma\n  section Two\n    2005 : Delta"},
	{Name: "theme: forest", Lang: "mermaid", Role: roleOwn, Source: "---\nconfig:\n  theme: forest\n---\nflowchart LR\n  A[Own theme] --> B[Second]"},
	// **3 つとも書く**——地だけを書くと、枠に残る既定の色が、Indigo の Dark の値と同じなので見分けられない
	{Name: "themeVariables", Lang: "mermaid", Role: roleOwn, Own: []string{ownBox, ownBorder, ownLine},
		Source: "%%{init: {\"themeVariables\": {\"mainBkg\": \"" + ownBox + "\", \"nodeBorder\": \"" + ownBorder + "\", \"lineColor\": \"" + ownLine + "\"}}}%%\nflowchart LR\n  A[Own variables] --> B[Second]\n  click A \"https://example.com/smoke-own\""},
	{Name: "classDef", Lang: "mermaid", Role: rolePart, Own: []string{ownBox, ownBorder},
		Source: "flowchart LR\n  A[Painted]:::hot --> B[Plain] --> C[Third]\n  click A \"https://example.com/smoke-hot\"\n  click B \"https://example.com/smoke-style\"\n  classDef hot fill:" + ownBox + ",stroke:" + ownBorder + ",color:#000000"},
	{Name: linkGantt, Lang: "mermaid", Role: roleLink, Source: linkGanttSource},
	{Name: linkOnlyGantt, Lang: "mermaid", Role: roleLink, Source: linkOnlyGanttSource},

	{Name: "PlantUML のシーケンス図", Lang: "plantuml", Role: roleBox, Source: "@startuml\ntitle Sequence title\nactor Alice\ndatabase Store\nparticipant Server\nAlice -> Server : message one\nnote right : note text\nalt yes\n  Server -> Store : message two\nelse no\n  Server --> Alice : message three\nend\n@enduml"},
	{Name: "PlantUML の class 図", Lang: "plantuml", Role: roleBox, Source: "@startuml\npackage Shapes {\n  class Circle {\n    +radius : int\n  }\n}\nclass Owner\nOwner --> Circle : owns\nContract ()- Owner\n@enduml"},
	// **クラス図のすぐ後に置く。** 短くても、色を当てると 10 行を超える——前の図の種類が残っていれば、クラス図になる
	// （BUG-103。UT-835 のケース 24。4.173.0）
	{Name: "@startuml を省いたブロック", Lang: "plantuml", Role: roleBox, Source: "Alice -> Bob : no start line\nBob --> Alice : reply", Lifelines: []string{"Alice", "Bob"}},
	{Name: "PlantUML のアクティビティ図", Lang: "plantuml", Role: roleBox, Solid: true, Source: "@startuml\nstart\nfork\n  :one;\nfork again\n  :two;\nend fork\npartition Work {\n  if (ready) then (yes)\n    :do it;\n  else (no)\n    :wait;\n  endif\n}\nstop\n@enduml"},
	{Name: "PlantUML のコンポーネント図", Lang: "plantuml", Role: roleBox, Source: "@startuml\npackage Server {\n  [Reader] --> [Writer] : inner arrow\n}\n[Client] --> [Reader] : outer arrow\ncomponent Hub {\n  port inlet\n  component Core\n}\n@enduml"},
	{Name: "PlantUML の状態遷移図", Lang: "plantuml", Role: roleBox, Solid: true, Source: "@startuml\n[*] --> Idle\nIdle --> Busy : begin\nstate Busy {\n  state gate <<entryPoint>>\n  gate --> Reading\n  Reading --> Writing : inner\n}\n@enduml"},
	{Name: "PlantUML のガント", Lang: "plantuml", Role: roleChart, Source: "@startgantt\n[Design] requires 5 days\n[Build] requires 8 days\n[Build] starts at [Design]'s end\n@endgantt"},
	// 箱の中の文字と、箱の無い文字を、1 つの指定で決める図（4.177.0）
	{Name: "PlantUML の EBNF", Lang: "plantuml", Role: roleChart, Source: "@startebnf\ntitle EBNF title\nletter = \"A\" | \"a\";\nword = letter , [ digits ] , ? special ? ;\n@endebnf"},
	{Name: "PlantUML の正規表現", Lang: "plantuml", Role: roleChart, Source: "@startregex\ntitle Regex title\n(ab|cd)+[0-9a-f]{2,4}\\d?x*\n@endregex"},
	{Name: "skinparam の図", Lang: "plantuml", Role: rolePart, Own: []string{ownBox, ownBorder},
		Source: "@startuml\nskinparam ParticipantBackgroundColor " + ownBox + "\nskinparam ParticipantBorderColor " + ownBorder + "\nparticipant Own\nOwn -> Own : call\n@enduml"},
	{Name: linkPlantUML, Lang: "plantuml", Role: roleLink, Source: linkPlantUMLSource},
	{Name: "PlantUML の salt", Lang: "plantuml", Role: roleFixed, Source: "@startsalt\n{\n  Name | \"text\"\n  [Cancel] | [OK]\n}\n@endsalt"},
	{Name: "!theme の図", Lang: "plantuml", Role: roleKept, Source: "@startuml\n!theme cerulean\nAlice -> Bob : own theme\n@enduml"},
	{Name: "creole の図", Lang: "plantuml", Role: roleKept, Source: "@startcreole\n== Title\ntext **bold**\n@endcreole"},
	{Name: "中身の無い図", Lang: "plantuml", Role: roleKept, Source: "@startuml\n' only a comment\n@enduml"},
	{Name: "誤りのある図", Lang: "plantuml", Role: roleError, Source: "@startuml\nAlice -> Bob : fine\nthis line is not plantuml\n@enduml"},

	{Name: "WaveDrom（形の指定なし）", Lang: "wavedrom", Role: roleWave, Source: "{ signal: [{ name: \"clk\", wave: \"p....\", node: \".a\" }, { name: \"data\", wave: \"x345x\", data: [\"a\", \"b\", \"c\"], node: \"...b\", over: \"2244\", under: \"6677\" }], edge: [\"a~>b arrow\"] }"},
	{Name: "WaveDrom（narrow）", Lang: "wavedrom", Role: roleWaveSkin, Source: "{ signal: [{ name: \"clk\", wave: \"p....\" }, { name: \"data\", wave: \"x345x\", data: [\"a\", \"b\", \"c\"] }], config: { skin: \"narrow\" } }"},
	{Name: "WaveDrom（ビットの配置）", Lang: "wavedrom", Role: roleWaveReg, Source: "{ reg: [{ bits: 7, name: \"op\", type: 2 }, { bits: 5, name: \"rd\", type: 3 }, { bits: 3, name: \"f3\", type: 4 }, { bits: 5, name: \"rs1\", type: 5 }, { bits: 5, name: \"rs2\", type: 6 }, { bits: 7, name: \"f7\", type: 7 }], config: { bits: 32 } }"},
}

// styleDoc は決めた図を 1 つの文書に並べる（並びは styleDiagrams と同じ）。
func styleDoc() []byte {
	var b strings.Builder
	for _, d := range styleDiagrams {
		fmt.Fprintf(&b, "%s:\n\n```%s\n%s\n```\n\n", d.Name, d.Lang, d.Source)
	}
	return []byte(b.String())
}

// verifyStyleDoc は、作った文書に、図の数だけ描くブロックがあるかを見る。
func verifyStyleDoc(rendered renderer.Result, path string) error {
	for _, lang := range []string{"mermaid", "plantuml", "wavedrom"} {
		want := 0
		for _, d := range styleDiagrams {
			if d.Lang == lang {
				want++
			}
		}
		if got := strings.Count(rendered.HTML, `data-`+lang+`="1"`); got != want {
			return fmt.Errorf("%s の %s のブロックが %d 件（%d 件を期待）", path, lang, got, want)
		}
	}
	return nil
}

// styleStage は 1 段の設定。**キーは本番の state と同じ名前にする**（collectstyle.js がそのまま写す。IMP-210）。
type styleStage struct {
	Name          string `json:"name"`
	Dark          bool   `json:"dark"`
	View          bool   `json:"view"` // GitHub view を入れる
	MermaidTheme  string `json:"mermaidTheme"`
	MermaidColor  string `json:"mermaidColor"`
	PlantUMLTheme string `json:"plantumlTheme"`
	PlantUMLColor string `json:"plantumlColor"`
	WaveDromTheme string `json:"wavedromTheme"`
}

// styleColorNames は選べる 5 色（DSP-275）。
var styleColorNames = []string{"indigo", "emerald", "rose", "amber", "midnight"}

// 段の名前の後ろ（明暗の後に付ける）。
const (
	stageNone    = "default"
	stageMono    = "mono"
	stageClassic = "classic"
	stageGitHub  = "github"
	stageView    = "github-view" // 設定ではなく、GitHub view を入れて描いたもの（比べる相手）
	stageBack    = "default-again"
)

// stageName は段の名前（"light/indigo" の形）。
func stageName(dark bool, name string) string {
	if dark {
		return "dark/" + name
	}
	return "light/" + name
}

// styleStages は、当てる設定の並び（Light と Dark で同じ）。
//
// **github の段では PlantUML の設定を変えない**——Mermaid の設定だけを替えたときに、PlantUML の図が描き直されないことを
// 見る（UT-835 のケース 20。IMP-230, NFR-012）。**最後は色なしの Default に戻す**（前の設定が残らない。ケース 19）。
func styleStages() []styleStage {
	var out []styleStage
	for _, dark := range []bool{false, true} {
		add := func(name string, view bool, mermaid, mermaidColor, plantuml, plantumlColor, wave string) {
			out = append(out, styleStage{stageName(dark, name), dark, view, mermaid, mermaidColor, plantuml, plantumlColor, wave})
		}
		add(stageNone, false, "default", "", "default", "", "default")
		for _, color := range styleColorNames {
			add(color, false, "default", color, "default", color, "default")
		}
		add(stageMono, false, "mono", "", "mono", "", "mono")
		add(stageClassic, false, "classic", "", "classic", "", "mono")
		add(stageGitHub, false, "github", "", "classic", "", "mono")
		add(stageView, true, "default", "", "classic", "", "mono")
		add(stageBack, false, "default", "", "default", "", "default")
	}
	return out
}

// styleColors は、1 つの設定で図に当てる 5 つの色（DSP-275）。
type styleColors struct {
	Box, Border, Line, Inner, Outer string
}

// styleContainer は、Midnight の Light で、入れ物（サブグラフ・パッケージなど）と、箱の外に名前が出る部品に敷く地。
const styleContainer = "#e0f2fe"

// stylePalette は DSP-275 の表。**人が書いたリテラルにする**（UT-031）。diagramcolors.js から読み取らない——値を取り違え
// たとき、期待も一緒に変わる。
var stylePalette = map[string]styleColors{
	"light/indigo":   {"#eef2ff", "#4f46e5", "#6366f1", "#1e1b4b", "#1e1b4b"},
	"dark/indigo":    {"#23254a", "#8a8ff5", "#c7d2fe", "#e0e7ff", "#e0e7ff"},
	"light/emerald":  {"#ecfdf5", "#059669", "#059669", "#064e3b", "#064e3b"},
	"dark/emerald":   {"#06281f", "#34d399", "#6ee7b7", "#d1fae5", "#d1fae5"},
	"light/rose":     {"#fff1f2", "#e0095f", "#e11d48", "#881337", "#881337"},
	"dark/rose":      {"#3b0a1d", "#fb7185", "#fda4af", "#ffe4e6", "#ffe4e6"},
	"light/amber":    {"#fffbeb", "#d97706", "#d97706", "#78350f", "#78350f"},
	"dark/amber":     {"#33210a", "#fbbf24", "#fcd34d", "#fef3c7", "#fef3c7"},
	"light/midnight": {"#0f172a", "#38bdf8", "#0284c7", "#f8fafc", "#0f172a"},
	"dark/midnight":  {"#0f172a", "#38bdf8", "#38bdf8", "#f8fafc", "#f8fafc"},
}

// styleMonoInk は、PlantUML の Mono の箱の地と、線の色（DSP-275）。
var styleMonoInk = map[bool][2]string{false: {"#ffffff", "#1f2328"}, true: {"#0d1117", "#e6edf3"}}

// styleMonoGroup は、Mermaid の Mono の入れ物の地と枠の色（DSP-275。4.186.0。BUG-127）。**テーマのままでは、Dark の地が紫がかった
// 暗い色（#1e1a2e・#16141f）になる**——鮮やかな色の検査（ケース 10）では、色みが弱すぎて見つからない。
var styleMonoGroup = map[bool][2]string{false: {"#f6f8fa", "#8c959f"}, true: {"#161b22", "#8b949e"}}

// styleGroupTints は、Mermaid 13 のテーマが入れ物に付ける、紫がかった地（Light と Dark）。渡し忘れた変数が 1 つでもあれば残る——
// 状態の入れ物は、題の地・中の地・入れ子の地を別の変数で決めるので、灰色が 1 つあることだけでは足りない。
var styleGroupTints = []string{"#f9f9fb", "#1e1a2e", "#16141f"}

// styleGrays は Mono の円グラフの、はじめの 4 つの項目の色（DSP-275。4.177.0。利用者が候補の画像から選んだ）。stylePalette と同じく、
// diagramcolors.js から読み取らない。
var styleGrays = map[bool][]string{
	false: {"#9aa4ae", "#eaeef2", "#c4ccd4", "#7d8793"},
	true:  {"#57606a", "#21262d", "#444c56", "#161b22"},
}

// styleRegTypes は、ビットの配置の図で使っている欄の種類（type）の数。
const styleRegTypes = 6

// styleReport は段ごとの事実（collectstyle.js と対になる）。
type styleReport struct {
	Imported bool               `json:"imported"` // 本番の switchDiagramStyle があったか
	Error    string             `json:"error"`
	Stages   []styleStageResult `json:"stages"`
}

type styleStageResult struct {
	Name    string        `json:"name"`
	Figures []styleFigure `json:"figures"` // styleDiagrams と同じ並び
}

// styleFigure は図 1 つの事実。色は #rrggbb（読めない塗りは空文字）。
type styleFigure struct {
	Kind        string      `json:"kind"`
	SVG         int         `json:"svg"`
	Error       string      `json:"error"`
	Holder      string      `json:"holder"` // 図の器の通し番号。描き直すと新しくなる
	Height      float64     `json:"height"` // 器の高さ
	Width       float64     `json:"width"`  // 図の本来の幅
	LightGround bool        `json:"lightGround"`
	Boxes       []styleBox  `json:"boxes"`   // 塗りのある、箱とみなせる大きさの形
	Lines       []string    `json:"lines"`   // 塗りの無い形の線の色（WaveDrom では、図に現れる色のすべて）
	Texts       []styleText `json:"texts"`   // 文字と、その真下の地
	Tags        []string    `json:"tags"`    // Mermaid のラベルの中の要素の名前
	Shadows     []string    `json:"shadows"` // 影（計算後の filter）
	Hollow      int         `json:"hollow"`  // 影の付いた部品のうち、塗りの無いものの数（stylecontainer.go。4.336.0）
	Words       string      `json:"words"`   // 図の中の文字
	Frames      []nodeFrame `json:"frames"`  // Mermaid の箱の枠（stylelink.go。4.322.0）
}

type styleBox struct {
	Fill   string `json:"fill"`
	Alpha  int    `json:"alpha"` // 塗りの透け具合（0〜100）
	Stroke string `json:"stroke"`
}

type styleText struct {
	Text   string `json:"text"`
	Color  string `json:"color"`
	Ground string `json:"ground"`
	Base   string `json:"base"` // 真下にあったもの（canvas / label / 形の名前）
	Link   bool   `json:"link"` // a の中の文字か（styleclick.go。4.332.0）
}

// contrast は WCAG のコントラスト比（1〜21）を返す。読めない色は 1（読めないものとして落とす）。
func contrast(a, b string) float64 {
	luminance := func(c string) (float64, bool) {
		rgb, ok := parseHex(c)
		for i, v := range rgb {
			v /= 255
			if v <= 0.04045 {
				rgb[i] = v / 12.92
			} else {
				rgb[i] = math.Pow((v+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2], ok
	}
	la, ok1 := luminance(a)
	lb, ok2 := luminance(b)
	if !ok1 || !ok2 {
		return 1
	}
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
