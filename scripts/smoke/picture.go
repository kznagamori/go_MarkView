package main

import (
	"fmt"
	"strings"
)

// <picture> の出し分け（FR-022, MD-072, IMP-226, BR-054, UT-811 のケース 15〜20。4.172.0。BUG-100）。
//
// testdata/smoke.md の <picture> を、本番の picturetheme.js の applyPictureTheme で Light → Dark → Light と切り替え、
// その度に選ばれた画像を見る。**読める画像・読めない画像の枚数（checkBrokenImages）には数えない。**

// <picture> の画像のファイル名。**testdata/smoke.md と一致させる。**
const (
	pictureLight = "theme-light.png"
	pictureDark  = "theme-dark.png"
	// pictureOther は、条件を組み合わせた 1 つ目の <source>（幅の条件が成り立たない）の画像。ファイルは無い。
	pictureOther = "nosuch-dark.png"
)

// pictureReport は <picture> の事実（collectmisc.js の collectPicture と対になる）。
type pictureReport struct {
	Imported bool           `json:"imported"` // 本番の applyPictureTheme があったか
	Error    string         `json:"error"`
	Stages   []pictureStage `json:"stages"` // light / dark / light の 3 つ
}

type pictureStage struct {
	Theme        string `json:"theme"`
	Current      string `json:"current"` // 選ばれた画像のファイル名（currentSrc）
	NaturalWidth int    `json:"naturalWidth"`
	Broken       bool   `json:"broken"` // 読めない画像の表示に置き換わっている
}

// checkPicture は、テーマを切り替えるたびに、その側の画像が選び直されたかを判定する。**空なら合格。**
func checkPicture(got pictureReport) []string {
	if !got.Imported {
		return []string{"<picture>: picturetheme.js の applyPictureTheme を読めない: " + got.Error}
	}
	wants := []struct{ theme, file string }{{"light", pictureLight}, {"dark", pictureDark}, {"light", pictureLight}}
	if len(got.Stages) != len(wants) {
		return []string{fmt.Sprintf("<picture>: 結果が %d 件（%d 件を期待。文書に <picture> が無いか、途中で止まった: %s）",
			len(got.Stages), len(wants), got.Error)}
	}

	var failures []string
	for i, want := range wants {
		stage := got.Stages[i]
		at := fmt.Sprintf("<picture>: %d 回目（%s）", i+1, want.theme)
		switch {
		case stage.Broken:
			failures = append(failures, at+": 読めない画像の表示に置き換わっている（選び直しの途中の読み込みの中断を、失敗とみなした。IMP-226）")
		case stage.Current == pictureOther:
			failures = append(failures, at+": 幅の条件が成り立たない <source> が選ばれた（明暗のほかの条件を捨てている。IMP-226）")
		case stage.Current != want.file:
			failures = append(failures, fmt.Sprintf("%s: 選ばれた画像が %q（%s を期待。明暗の条件を、アプリのテーマに読み替えていない。IMP-226, MD-072）",
				at, stage.Current, want.file))
		case stage.NaturalWidth <= 0:
			failures = append(failures, at+": 選ばれた画像が読めていない")
		}
	}
	return failures
}

// countImages は変換結果の img の数を返す。**<picture> の中の img は数えない**（checkPicture が別に見る）。
func countImages(html string) int {
	n := 0
	for html != "" {
		before, rest, found := strings.Cut(html, "<picture")
		n += strings.Count(before, "<img ")
		if !found {
			break
		}
		_, html, _ = strings.Cut(rest, "</picture>")
	}
	return n
}
