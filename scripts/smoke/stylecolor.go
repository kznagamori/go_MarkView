package main

import (
	"fmt"
	"slices"
	"strconv"
)

// 図の見た目の判定（stylecheck.go）が使う、色の道具（UT-835）。

// vividSpread は、鮮やかな色とみなす、赤・緑・青の成分の最大と最小の差（UT-835 のケース 10）。黒と灰色にも僅かな色みが
// あるので、0 では比べない。
const vividSpread = 40

// colors は、図に現れる色のすべて（塗り・枠・線・文字）。
func (f styleFigure) colors() []string {
	var out []string
	add := func(c string) {
		if c != "" && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	for _, box := range f.Boxes {
		add(box.Fill)
		add(box.Stroke)
	}
	for _, line := range f.Lines {
		add(line)
	}
	for _, text := range f.Texts {
		add(text.Color)
	}
	return out
}

// sameColors は、2 つの図の形と文字の色が同じかを返す（並びは問わない）。
func sameColors(a, b styleFigure) bool {
	key := func(f styleFigure) []string {
		var out []string
		for _, box := range f.Boxes {
			out = append(out, fmt.Sprintf("box %s %d %s", box.Fill, box.Alpha, box.Stroke))
		}
		for _, line := range f.Lines {
			out = append(out, "line "+line)
		}
		for _, text := range f.Texts {
			out = append(out, "text "+text.Text+" "+text.Color+" "+text.Ground)
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(key(a), key(b))
}

// parseHex は #rrggbb を 0〜255 の 3 つに分ける。読めなければ ok は偽。
func parseHex(c string) (rgb [3]float64, ok bool) {
	if len(c) != 7 || c[0] != '#' {
		return rgb, false
	}
	for i := range rgb {
		v, err := strconv.ParseUint(c[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return rgb, false
		}
		rgb[i] = float64(v)
	}
	return rgb, true
}

// vivid は、鮮やかな色（灰色とみなせない色）かを返す。
func vivid(c string) bool {
	rgb, ok := parseHex(c)
	return ok && max(rgb[0], rgb[1], rgb[2])-min(rgb[0], rgb[1], rgb[2]) > vividSpread
}

// group は、Mono の入れ物（サブグラフ・名前空間・入れ子を持つ状態）の地と枠が、DSP-275 の灰色かを見る（UT-835 のケース 29。
// 4.187.0。BUG-127）。
func (j *styleJudge) group(stage styleStage, d styleDiagram, f styleFigure) {
	want := styleMonoGroup[stage.Dark]

	var grounds, borders []string
	for _, box := range f.Boxes {
		grounds = append(grounds, box.Fill)
		if box.Fill == want[0] {
			borders = append(borders, box.Stroke)
		}
	}

	for _, ground := range grounds {
		if slices.Contains(styleGroupTints, ground) {
			j.add(stage.Name, d.Name, "入れ物の地に、テーマの紫がかった %s が残っている（渡していない値がある。DSP-275, IMP-235）", ground)
			break
		}
	}

	switch {
	case !slices.Contains(grounds, want[0]):
		j.add(stage.Name, d.Name, "入れ物の地 %s が無い（図の地は %v。渡していない値がある。DSP-275, IMP-235）", want[0], grounds)
	case d.Group == groupBorder && !slices.Contains(borders, want[1]):
		j.add(stage.Name, d.Name, "入れ物の枠 %s が無い（枠は %v。DSP-275, IMP-235）", want[1], borders)
	}
}
