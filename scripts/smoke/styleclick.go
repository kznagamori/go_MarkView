package main

// `click` を付けたフローチャートの部品の文字の検査（UT-835 のケース 41〜44。MD-092, DSP-275, IMP-235。BUG-242。4.332.0）。
//
// Mermaid は、`click` で URL を付けた部品の形と名前を a の中に入れ、説明を付けた部品の前に title を入れる。部品の作りが変わるので、
// 「箱の外にある文字」の見分け（lazy.js の isOutsideLabel）が取り違えやすい。**取り違えると、Midnight の Light で、文字が
// 地と同じ色になる**（ほかの色では、箱の中と外の文字が同じ色なので見えない）。
//
// 色そのものは palette と、文字が読めるかの検査が見る。ここでは、それらが見るはずのものが、図の中にあることを確かめる。

// clickFlow は、`click` の付け方を並べた図の名前。
const clickFlow = "click を付けた flowchart"

const clickFlowSource = "flowchart LR\n" +
	"  A[linked box] --> B[linked tip box]\n" +
	"  B --> C@{ shape: text, label: \"linked plain\" }\n" +
	"  C --> D@{ icon: \"x:y\", form: \"square\", label: \"linked tip below\", pos: \"b\" }\n" +
	"  D --> E@{ shape: text, label: \"tip plain\" }\n" +
	"  click A \"https://example.com/smoke-a\"\n" +
	"  click B \"https://example.com/smoke-b\" \"tip text\"\n" +
	"  click C \"https://example.com/smoke-c\"\n" +
	"  click D \"https://example.com/smoke-d\" \"tip text\"\n" +
	"  click E callback \"tip text\""

// clickText は、clickFlow の部品の文字 1 つ。
type clickText struct {
	Text   string
	Inside bool // 塗った箱の中か
	Link   bool // URL を付けたか
}

var clickTexts = []clickText{
	{"linked box", true, true},
	{"linked tip box", true, true},
	{"linked plain", false, true},
	{"linked tip below", false, true},
	{"tip plain", false, false},
}

// clickLabels は、決めた文字が図の中にあり、箱の中のはずのものは箱の地の上に、外のはずのものはそれ以外の地の上にあるかを見る。
func (j *styleJudge) clickLabels(stage styleStage, d styleDiagram, f styleFigure, box string) {
	for _, want := range clickTexts {
		found := false
		for _, text := range f.Texts {
			if text.Text != want.Text {
				continue
			}
			found = true
			if text.Link != want.Link {
				j.add(stage.Name, d.Name, "文字 %q が a の中にあるか = %v（%v を期待。部品の作りが変わった。IMP-235）", want.Text, text.Link, want.Link)
			}
			if inside := text.Ground == box; inside != want.Inside {
				j.add(stage.Name, d.Name, "文字 %q が箱の中にあるか = %v（%v を期待。地は %s。見本の形が変わった）", want.Text, inside, want.Inside, text.Ground)
			}
		}
		if !found {
			j.add(stage.Name, d.Name, "文字 %q が図の中に無い（検査が何も見ていない）", want.Text)
		}
	}
}
