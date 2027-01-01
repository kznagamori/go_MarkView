package main

import "slices"

// 色を選んだ Mermaid の図の、ほかの部品を囲む入れ物（サブグラフ・名前空間・複合状態）の地（UT-835 のケース 45〜47。DSP-275,
// IMP-235。4.336.0。BUG-245）。
//
// **地が透明でも、画面の色は変わらないので、色の表（palette）では見えない。** 影の付いた部品に塗りが無いことを、直に見る。

// containerGround は、入れ物の地の色（DSP-275。画面の地の色。Midnight の Light だけは薄い水色）。
func containerGround(stage styleStage) string {
	switch {
	case stage.Name == "light/midnight":
		return styleContainer
	case stage.Dark:
		return "#0d1117"
	default:
		return "#ffffff"
	}
}

// container は、入れ物が透けずに塗られているかと、影が部品の内側に透けないかを見る。line は「線」の色（入れ物の枠）。
func (j *styleJudge) container(stage styleStage, d styleDiagram, f styleFigure, line string) {
	if f.Hollow > 0 {
		j.add(stage.Name, d.Name, "影の付いた部品のうち %d 個に塗りが無い（影が内側に透ける。DSP-275, BUG-245）", f.Hollow)
	}
	if d.Group == groupNone {
		return
	}

	want := containerGround(stage)
	if !slices.ContainsFunc(f.Boxes, func(b styleBox) bool {
		return b.Fill == want && b.Alpha == 100 && (d.Group == groupGround || b.Stroke == line)
	}) {
		j.add(stage.Name, d.Name, "入れ物の地 %s（枠 %s）が無い（箱は %v。DSP-275, IMP-235, BUG-245）", want, line, f.Boxes)
	}
}
