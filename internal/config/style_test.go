package config

import "testing"

// style_test.go は、4.169.0 の 6 項目（図の見た目の 5 つと、コメントペインを出すか。FR-073, FR-160）の
// 既定と丸めのケースを持つ（UT-502〜UT-504。4.172.0）。

// normalizeCase は TestNormalize の 1 行。
type normalizeCase struct {
	name string
	in   Config
	want Config
}

// checkStyleDefaults は、6 項目と、Done にしたら灰に変えるかと、本文に重ねるボタンを出すかが既定（UT-502 のケース 10〜12 の値）かを見る。期待はリテラルで書く（UT-031）。
func checkStyleDefaults(t *testing.T, c Config) {
	t.Helper()

	if c.MermaidTheme != "default" || c.MermaidColor != "" || c.PlantUMLTheme != "default" ||
		c.PlantUMLColor != "" || c.WaveDromTheme != "default" || c.CommentsVisible {
		t.Errorf("6 項目 = (%q, %q, %q, %q, %q, %v), want 既定の (default, 空, default, 空, default, false)",
			c.MermaidTheme, c.MermaidColor, c.PlantUMLTheme, c.PlantUMLColor, c.WaveDromTheme, c.CommentsVisible)
	}
	if !c.CommentGrayDone {
		t.Error("CommentGrayDone = false, want 既定の true（FR-163）")
	}
	if !c.OverlayButtons {
		t.Error("OverlayButtons = false, want 既定の true（FR-127）")
	}
}

// styleCases は、図の見た目の 5 つの丸めを返す（UT-504 のケース 22〜26。根拠: FR-073, UI-113 / IMP-153）。
//
// **許す値は種類ごとに違う**——github は Mermaid だけ、classic は WaveDrom に無い。1 つの一覧で 3 つを見る実装を、
// ケース 22 の後ろの 2 つが捕まえる。
func styleCases(d Config) []normalizeCase {
	mermaid := func(v string) Config { return with(d, func(c *Config) { c.MermaidTheme = v }) }
	plantuml := func(v string) Config { return with(d, func(c *Config) { c.PlantUMLTheme = v }) }
	wavedrom := func(v string) Config { return with(d, func(c *Config) { c.WaveDromTheme = v }) }
	mermaidColor := func(v string) Config { return with(d, func(c *Config) { c.MermaidColor = v }) }
	plantumlColor := func(v string) Config { return with(d, func(c *Config) { c.PlantUMLColor = v }) }

	cases := []normalizeCase{
		{"22: Mermaid に無い見た目", mermaid("neo"), mermaid("default")},
		{"22: Mermaid の見た目が大文字", mermaid("Mono"), mermaid("default")},
		{"22: Mermaid の見た目が空文字", mermaid(""), mermaid("default")},
		{"22: PlantUML に github は無い", plantuml("github"), plantuml("default")},
		{"22: WaveDrom に classic は無い", wavedrom("classic"), wavedrom("default")},
	}
	// 23: 22 と両方向。そのまま残る
	for _, v := range []string{"default", "mono", "classic", "github"} {
		cases = append(cases, normalizeCase{"23: Mermaid の " + v, mermaid(v), mermaid(v)})
	}
	for _, v := range []string{"default", "mono", "classic"} {
		cases = append(cases, normalizeCase{"23: PlantUML の " + v, plantuml(v), plantuml(v)})
	}
	for _, v := range []string{"default", "mono"} {
		cases = append(cases, normalizeCase{"23: WaveDrom の " + v, wavedrom(v), wavedrom(v)})
	}
	// 24: 一覧に無い色は、色を選ばない
	for _, v := range []string{"red", "Indigo", "#4f46e5"} {
		cases = append(cases,
			normalizeCase{"24: Mermaid の色 " + v, mermaidColor(v), mermaidColor("")},
			normalizeCase{"24: PlantUML の色 " + v, plantumlColor(v), plantumlColor("")})
	}
	// 25: 5 色と空文字はそのまま
	for _, v := range []string{"indigo", "emerald", "rose", "amber", "midnight", ""} {
		cases = append(cases,
			normalizeCase{"25: Mermaid の色 " + v, mermaidColor(v), mermaidColor(v)},
			normalizeCase{"25: PlantUML の色 " + v, plantumlColor(v), plantumlColor(v)})
	}
	// 26: 使わない色を消さない（見た目を Default に戻したときの色。FR-073）
	unused := with(d, func(c *Config) { c.MermaidTheme, c.MermaidColor = "mono", "indigo" })
	return append(cases, normalizeCase{"26: 見た目が Default でないときの色", unused, unused})
}
