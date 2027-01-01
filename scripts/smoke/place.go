package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// 画像のある文書を開いたときの位置の検査（BR-054, UT-842。FR-014, FR-051, IMP-220, IMP-228。BUG-233。4.325.0）。
//
// ページは、本番の renderDocument で、画像のある決めた文書を場面ごとに開き、落ち着いた後の位置を返す（collectplace.js）。

// placeScenes は、ページが返す場面の名前。順に並ぶ。
var placeScenes = []string{"anchor", "restore", "clamped", "again", "broken", "ready", "scrolled", "late", "none"}

const (
	placeTolerance = 2.0  // 位置のずれの許容（px）。端数の丸めの分。ちょうどは合格とする
	placeHoldMS    = 2900 // 届かない画像を、少なくともこれだけは待つ（ミリ秒。決めた上限は 3,000。計り方のゆれの分を引く）
)

// placesReport は位置の検査の結果（collectplace.js と対になる）。
type placesReport struct {
	Imported bool         `json:"imported"` // viewer.js を読めたか
	Error    string       `json:"error"`
	Scenes   []placeScene `json:"scenes"`
}

type placeScene struct {
	Name  string `json:"name"`
	Error string `json:"error"` // 途中で止まった理由

	Offset float64 `json:"offset"` // 本文ペインの上端から、行き先の見出しまで
	Top    float64 `json:"top"`    // 終わりの scrollTop
	Want   float64 `json:"want"`   // 控えた値か、利用者が動かした先

	Held            bool    `json:"held"`            // 開いた直後に、位置を保っていたか
	HeldMS          float64 `json:"heldMs"`          // 保っていた時間
	HeldWhenArrived bool    `json:"heldWhenArrived"` // 画像が届いたときに、まだ保っていたか

	Before float64 `json:"before"` // 開いた直後の本文の高さ
	After  float64 `json:"after"`  // 終わりの本文の高さ
}

// checkPlaces は、画像のある文書の位置を判定する（UT-842）。**空なら合格。**
func checkPlaces(got placesReport) []string {
	if !got.Imported {
		return []string{"画像のある文書の位置: viewer.js を読めない: " + got.Error}
	}

	var names []string
	for _, s := range got.Scenes {
		names = append(names, s.Name)
	}
	if !slices.Equal(names, placeScenes) {
		return []string{fmt.Sprintf("画像のある文書の位置: 場面が %v（%v を期待。途中で止まっている）", names, placeScenes)}
	}

	var failures []string
	fail := func(s placeScene, format string, args ...any) {
		failures = append(failures, fmt.Sprintf("画像のある文書の位置（%s）: ", s.Name)+fmt.Sprintf(format, args...))
	}

	for _, s := range got.Scenes {
		if s.Error != "" {
			fail(s, "途中で止まった: %s", s.Error)
			continue
		}

		switch s.Name {
		case "restore", "clamped", "again":
			if math.Abs(s.Top-s.Want) > placeTolerance {
				fail(s, "位置が %.0f（控えた値は %.0f。画像を読み終えるまで保っていない。FR-014, FR-051, IMP-220）", s.Top, s.Want)
			}
		case "scrolled":
			if math.Abs(s.Top-s.Want) > placeTolerance {
				fail(s, "利用者が %.0f へ動かしたのに、%.0f へ引き戻した（FR-014, IMP-220）", s.Want, s.Top)
			}
		case "late":
			checkPlaceLimit(s, fail)
		case "none":
			if s.Held {
				fail(s, "待つものが無いのに、位置を保つ処理が動いた（IMP-220）")
			}

			fallthrough
		default:
			if math.Abs(s.Offset) > placeTolerance {
				fail(s, "見出しが本文ペインの上端から %.0f px ずれた（FR-050, IMP-220, IMP-228）", s.Offset)
			}
		}

		if slices.Contains([]string{"anchor", "restore", "clamped", "again", "broken", "scrolled"}, s.Name) && s.Before == s.After {
			fail(s, "本文の高さが変わっていない（画像が遅れて届いておらず、検査が何も見ていない）")
		}
	}

	return failures
}

// checkPlaceLimit は、いつまでも届かない画像を待つのを、決めた時間でやめたかを見る。
func checkPlaceLimit(s placeScene, fail func(placeScene, string, ...any)) {
	switch {
	case !s.Held:
		fail(s, "開いた直後に、位置を保っていない（画像を待っていない。IMP-220）")
	case s.HeldWhenArrived:
		fail(s, "3 秒を過ぎても、画像が届くまで待ち続けた（IMP-220）")
	case s.HeldMS < placeHoldMS:
		fail(s, "待つのを %.0f ms でやめた（3 秒は待つ。IMP-220）", s.HeldMS)
	}
}

// latePrefix は、遅れて届く画像のパスの頭（`/_late/<ミリ秒>/<名前>`）。
const latePrefix = "/_late/"

// noSizeSVG は固有の大きさを持たない SVG（testdata/e2e/images/nosize.svg と同じ形。BUG-029）。
const noSizeSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 400"><rect width="900" height="400" fill="#4a90d9"/></svg>`

// serveLate は、決めた時間だけ待ってから画像を返す。**無い名前は 404**（読めない画像の場面）。
func serveLate(w http.ResponseWriter, r *http.Request) {
	wait, name, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, latePrefix), "/")
	ms, err := strconv.Atoi(wait)
	if !ok || err != nil {
		http.NotFound(w, r)

		return
	}

	time.Sleep(time.Duration(ms) * time.Millisecond)

	// 読み終えた画像の場面（ready）は、ブラウザの控えから出させる
	w.Header().Set("Cache-Control", "max-age=60")

	switch name {
	case "photo.png": // 本文より広い（原寸表示にできる）
		var b bytes.Buffer
		if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 2400, 900))); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "image/png")
		w.Write(b.Bytes()) //nolint:errcheck

	case "nosize.svg":
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte(noSizeSVG)) //nolint:errcheck

	default:
		http.NotFound(w, r)
	}
}
