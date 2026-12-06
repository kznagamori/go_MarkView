package main

// editpng.go — generated/edit/ に置く、図の PNG 保存の検証用（G22。E2E-012 の表。4.119.0）。
//
//   - png-large.md: 図の PNG 保存の上限（E2E-423）。1 節の PlantUML の sequence 図は、`1x` の画素数が上限
//     （2^26 = 67,108,864。IMP-185 の MaxPixels）の 1/4 を超え上限以下になる大きさ（`2x` では上限を超える）
//   - png/: PNG の保存先（E2E-424）。exists.png・readonly.png（読み取り専用）と、Linux でだけ
//     link.png → real/target.png（シンボリックリンク。target.png の権限は 0640）
//
// work/png.md（コミットされた testdata/e2e/png.md の写し）は editwork.go が写す。

import (
	"fmt"
	"image/color"
	"runtime"
	"strings"
)

// png-large.md の 1 節の図の大きさを決める数（E2E-012）。
//
// **`1x` で 3,000 万画素前後を狙う**——W1 と L1 のフォントの違い（1 割）でも、`1x` が上限の 1/4
// （16,777,216）を超え上限（67,108,864）以下に収まるように。**幅と高さはどちらも一辺の上限 65,535 px より
// 十分小さくする**（超えると `1x` も選べず、E2E-423 の確認内容 1 が成り立たない）。参加者を増やして幅を取り、
// 縦に長くしすぎない（高さが 100,000 px を超えると描画そのものが拒まれる。MD-083。4.120.0）。
//
// **実測は `1x` で 2,710 × 10,328 px（27,990,880 画素。`2x` で 111,963,520 画素）**——PlantUML 1.2026.10・
// Windows の Edge（Chromium 158）で、描画スモーク（scripts/smoke）と同じ仕組みで描いて測った（2026-12-07）。
// Linux のフォントで幅と高さが 1 割ずつ小さくなっても約 2,270 万画素で、上限の 1/4 を超える。
// **上限の値を測って変えたら（IMP-185）、この 2 つの数を測り直し、E2E-423 の確認内容 1 と同じ変更で直す。**
const (
	pngLargeParticipants = 32 // 参加者の数（幅）
	pngLargeRounds       = 5  // 参加者の端から端までメッセージを往復させる回数（高さ。1 回で 62 本）
)

// pngLargeMD は png-large.md を返す。
func pngLargeMD() string {
	var b strings.Builder

	b.WriteString(`# 図の PNG 保存の上限

このファイルは ` + "`go run ./scripts/gentestdata -edit`" + ` が作る、**図の PNG 保存の上限**（E2E-423）の検証用です（E2E-012）。

- **1 節の図は、` + "`1x`" + ` では保存でき、` + "`2x`" + ` 以上は画素数の上限（2^26 = 67,108,864）を超える大きさ**にしてあります
  （` + "`1x`" + ` で 3,000 万画素前後。W1 と L1 のフォントの違いでも外れないように）。上限の値を測って変えたら作り直します（IMP-185）
- 2 節の小さな Mermaid の図は、保存の途中にほかの図の PNG 保存のボタンも淡色になることを見るために置いています（E2E-423 の手順 2）

## 1. 大きな PlantUML の sequence 図

参加者を横に並べ、端から端までメッセージを往復させた図です。描き終わるまで数秒かかります。

` + "```plantuml" + `
@startuml large
`)

	for i := 1; i <= pngLargeParticipants; i++ {
		fmt.Fprintf(&b, "participant \"参加者 %02d\" as P%02d\n", i, i)
	}

	for round := 1; round <= pngLargeRounds; round++ {
		// 左から右へ順に送り、右から左へ順に返す。
		for i := 1; i < pngLargeParticipants; i++ {
			fmt.Fprintf(&b, "P%02d -> P%02d : 要求 %d-%d\n", i, i+1, round, i)
		}

		for i := pngLargeParticipants; i > 1; i-- {
			fmt.Fprintf(&b, "P%02d --> P%02d : 応答 %d-%d\n", i, i-1, round, i)
		}
	}

	b.WriteString("@enduml\n```\n")

	b.WriteString(`
## 2. 小さな Mermaid の図

保存の途中は、この図の PNG 保存のボタンも淡色になります（E2E-423 の確認内容 2）。

` + "```mermaid" + `
flowchart LR
  A[開く] --> B[保存する]
` + "```" + `
`)

	return b.String()
}

// pngFiles は png/ の中身を返す（E2E-424）。**色を変えておく**——置き換えられたかが、画像ファイルとして
// 開いたときに見分けられる（置き換えると図の画像になる）。
func pngFiles() ([]editFile, error) {
	exists, err := solidPNG(120, 60, color.NRGBA{R: 0x1a, G: 0x7f, B: 0x37, A: 0xff})
	if err != nil {
		return nil, fmt.Errorf("png/exists.png を作れない: %w", err)
	}

	readonly, err := solidPNG(120, 60, color.NRGBA{R: 0x9a, G: 0x67, B: 0x00, A: 0xff})
	if err != nil {
		return nil, fmt.Errorf("png/readonly.png を作れない: %w", err)
	}

	files := []editFile{
		{path: "png/exists.png", content: exists},
		{path: "png/readonly.png", content: readonly, readOnly: true},
	}

	// シンボリックリンクの上書き（E2E-424 の手順 6）は Linux で作ったときだけ置く。リンクそのものは
	// generateEdit が作る（link.png → real/target.png）。
	if runtime.GOOS == "linux" {
		target, err := solidPNG(120, 60, color.NRGBA{R: 0x82, G: 0x50, B: 0xdf, A: 0xff})
		if err != nil {
			return nil, fmt.Errorf("png/real/target.png を作れない: %w", err)
		}

		files = append(files, editFile{path: "png/real/target.png", content: target, perm: 0o640})
	}

	return files, nil
}
