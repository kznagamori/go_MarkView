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
