package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 本ファイルは、検査した資産の版と結果の出力を持つ（BR-043, BR-054）。CI のログで、
// どの版で何を確かめたかを後から追えるようにする。判定は check.go にあり、ここでは判定しない。
//
// main.go が 400 行の目安（IMP-011）を超えたため分けた。

// printVersions は検査対象の資産の版を出す。CI のログで「どの版で通ったか」を
// 後から追えるようにするため（BR-043）。
func printVersions(frontendDir string) {
	data, err := os.ReadFile(filepath.Join(frontendDir, "vendor", "vendor.json"))
	if err != nil {
		fmt.Printf("assets  : (vendor.json を読めない: %v)\n", err)

		return
	}

	var entries []struct {
		Name      string `json:"name"`
		Version   string `json:"version"`
		BundledIn string `json:"bundledIn"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		fmt.Printf("assets  : (vendor.json を解析できない: %v)\n", err)

		return
	}

	// **最上位の資産だけを出す**（BR-042, IMP-181 の Bundled と同じ絞り方）。
	// 同梱物の中に含まれるもの（Viz.js / Graphviz / Expat や、WaveDrom の onml など）は版を持たないことが
	// あり、"Graphviz " のように名前だけが並んでログが読みにくくなる。
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.BundledIn != "" {
			continue
		}

		parts = append(parts, entry.Name+" "+entry.Version)
	}

	fmt.Printf("assets  : %s\n", strings.Join(parts, ", "))
}

// printV110 は v1.1.0 で足した検査の事実を短く出す（BR-054 の 8〜10）。
func printV110(got report) {
	if len(got.IDs.Elements) > 0 || len(got.IDs.Headings) > 0 {
		svg := 0
		for _, el := range got.IDs.Elements {
			if el.InSVG && el.Namespace == namespaceSVG {
				svg++
			}
		}

		fmt.Printf("  ids      elements=%d (svg=%d) headings=%d plantumlDone=%t\n",
			len(got.IDs.Elements), svg, len(got.IDs.Headings), got.IDs.PlantUMLDone)
	}

	if got.Sort.Imported || got.Sort.Error != "" {
		fmt.Printf("  sort     imported=%t results=%d %s\n", got.Sort.Imported, len(got.Sort.Results), got.Sort.Error)
	}

	if got.Refs.Imported || got.Refs.Error != "" {
		fmt.Printf("  refs     imported=%t checkboxes=%d tables=%d cells=%d links=%d blocks=%d codes=%d texts=%d %s\n",
			got.Refs.Imported, len(got.Refs.Checkboxes), len(got.Refs.Tables), len(got.Refs.Cells),
			len(got.Refs.Links), len(got.Refs.Blocks), len(got.Refs.Codes), len(got.Refs.Texts), got.Refs.Error)
	}

	// 4.118.0: 行番号の目印と Front Matter の器（UT-815）。
	if got.Refs.MarksImported || got.Refs.MarksError != "" {
		fmt.Printf("  marks    imported=%t lines=%d frontMatters=%d body=%d %s\n",
			got.Refs.MarksImported, len(got.Refs.Lines), len(got.Refs.FrontMatters), got.Refs.FrontMatterBody,
			got.Refs.MarksError)
	}

	// v1.2.0: 見える文字の照合（UT-817）。
	if got.Visible.Imported || got.Visible.Error != "" {
		fmt.Printf("  visible  imported=%t blocks=%d %s\n", got.Visible.Imported, len(got.Visible.Blocks), got.Visible.Error)
	}
}

// printV133 は 4.133.0 で足した検査の事実を短く出す（BR-054 の 14〜18）。**部ごとに、集めたものだけを出す。**
func printV133(got report, mode string) {
	switch mode {
	case modeAssets:
		fmt.Printf("  wave     imported=%t light=%d dark=%d probe=%q %s\n",
			got.Wave.Imported, len(got.Wave.Light), len(got.Wave.Dark), got.Wave.Probe, got.Wave.Error)

		for _, block := range gfmWaves(smokeRefLayout, got.Wave.Dark) {
			fmt.Printf("           dark %-10s img=%d %d×%d text=%s %s\n", waveBlockName(block.Source), block.Images,
				block.Width, block.Height, block.Colors.Text, block.Error)
		}

		fmt.Printf("  limits   imported=%t results=%d %s\n",
			got.WaveLimits.Imported, len(got.WaveLimits.Results), got.WaveLimits.Error)
		fmt.Printf("  frame    html %d×%d in %d×%d, body %d×%d in %d×%d\n",
			got.Overflow.HTML.ScrollWidth, got.Overflow.HTML.ScrollHeight, got.Overflow.HTML.ClientWidth,
			got.Overflow.HTML.ClientHeight, got.Overflow.Body.ScrollWidth, got.Overflow.Body.ScrollHeight,
			got.Overflow.Body.ClientWidth, got.Overflow.Body.ClientHeight)
		// 描く間の測定を守る対策（1 段目・2 段目）と、壊れた描画エンジンの模擬 A / B（UT-833。BUG-082）
		s := got.Stale
		fmt.Printf("  stale    imported=%t substituted=%d checked=%d mismatched=%d normal=%q %s\n",
			s.Imported, s.Substituted, s.Checked, s.Mismatched, s.NormalViewBox, s.Missing)
		fmt.Printf("           A: viewBox=%q rendered=%d substituted=%d reason=%q %s\n",
			s.A.ViewBox, s.A.Rendered, s.A.Substituted, s.A.Error, s.A.Failure)
		fmt.Printf("           B: viewBox=%q rendered=%d source=%d reason=%q %s\n",
			s.B.ViewBox, s.B.Rendered, s.B.Source, s.B.Error, s.B.Failure)

	case modeEngine:
		for i, res := range got.Engine.Results {
			name := "?"
			if i < len(engineExamples) {
				name = engineExamples[i].Name
			}

			fmt.Printf("  engine   svg=%d syntaxError=%t %s  %s\n",
				res.SVG, strings.Contains(strings.ReplaceAll(res.Text, " ", " "), engineErrorWord), name, res.Error)
		}

	case modeGitHub:
		fmt.Printf("  github   imported=%t stages=%d %s\n", got.GitHub.Imported, len(got.GitHub.Stages), got.GitHub.Error)

	case modeHeadings:
		fmt.Printf("  speed    headings=%d items=%d current=%d render=%.0f observe=%.0f sync=%.0f ms %s\n",
			got.Speed.Headings, got.Speed.Items, got.Speed.Current, got.Speed.RenderMS, got.Speed.ObserveMS,
			got.Speed.SyncMS, got.Speed.Error)

	case modeScale:
		fmt.Printf("  scale    dpr=%v snapped=%d checked=%d diagrams=%d\n", got.Scale.DPR, got.Scale.Snapped, got.Scale.Checked, len(got.Scale.Diagrams))

		for _, d := range got.Scale.Diagrams {
			fmt.Printf("           svg=%d scale=%.2f title=%q labels=%d %s\n", d.SVG, d.Scale, d.Title, len(d.Labels), d.Error)
		}
	}
}

func printResult(got report, failures []string, mode string) {
	fmt.Printf("engine  : %s\n", got.UserAgent)
	fmt.Printf("elapsed : %d ms\n\n", got.ElapsedMS)

	for _, block := range got.Mermaid {
		// look と影も出す（UT-816）。描かれないブロック（偽装したもの）は look が空になる。
		fmt.Printf("  mermaid  %-18s svg=%d  %d×%d  look=%s filter=%d\n",
			block.Head, block.SVG, block.Width, block.Height, strings.Join(block.Looks, ","), block.Filtered)
	}

	for _, block := range got.PlantUML {
		// **理由まで出す。** plantUMLKinds 以外の図は合否に効かないため、
		// 出さないと「描けなかったが理由が分からない」行になる。
		fmt.Printf("  plantuml %-22s svg=%d  %d×%d  %s\n",
			block.Head, block.SVG, block.Width, block.Height, block.Error)
	}

	for _, block := range got.PlantUMLRejected {
		fmt.Printf("  rejected %-22s svg=%d  %s\n", block.Head, block.SVG, block.Error)
	}

	if got.Math.Total > 0 {
		fmt.Printf("  katex    %d / %d rendered\n", got.Math.KaTeX, got.Math.Total)
	}

	if mode == modeAssets {
		printV110(got)
	}

	printV133(got, mode)

	if len(got.Images.Imgs) > 0 || len(got.Images.Broken) > 0 {
		fmt.Printf("  images   img=%d broken=%d legacy=%d\n", len(got.Images.Imgs), len(got.Images.Broken), got.Images.Legacy)

		for _, el := range got.Images.Broken {
			fmt.Printf("           broken <%s> %q\n", el.TagName, el.Text)
		}
	}

	fmt.Println()

	if len(failures) == 0 {
		fmt.Println("OK")

		return
	}

	fmt.Println("FAILED")
	for _, failure := range failures {
		fmt.Println("  - " + failure)
	}
}
