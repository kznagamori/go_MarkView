package main

import (
	"fmt"
	"math"
)

// 本文に重ねるボタンの非表示の検査（BR-054, E2E-109 の 26, UT-841。FR-127, UI-053, IMP-274, DSP-136。4.318.0）。
//
// ページは、ボタンのあるものを本番の関数で一通りそろえ、本番の overlaybuttons.js で消して、戻す。**既定の表示と GitHub view の
// 両方で行う**（見た目の規則が 2 つあり、片方だけで消えないことがありうる）。見え方は計算後の visibility と大きさで見る——
// GitHub view には、マウスを乗せるまで透明なボタンがあり、不透明度では見分けられない（DSP-124）。

// overlayReport はページから返る事実（collectoverlay.js と対になる）。
type overlayReport struct {
	Imported bool           `json:"imported"`
	Error    string         `json:"error"`
	Placed   int            `json:"placed"` // 消した状態のまま付けた画像のボタンのうち、置き場所の決まったものの数
	Images   int            `json:"images"` // 消した状態のまま付けた画像のボタンの数
	Views    []overlayView  `json:"views"`  // 既定の表示・GitHub view の順
	Focus    []overlayFocus `json:"focus"`
	Panel    []overlayPanel `json:"panel"`
	Saved    []overlaySaved `json:"saved"`
}

// overlayView は 1 つの表示の、消す前・消した後・戻した後。
type overlayView struct {
	GitHub bool           `json:"github"`
	Stages []overlayStage `json:"stages"`
}

type overlayStage struct {
	Pressed string `json:"pressed"` // ツールバーのボタンの aria-pressed

	Copy    overlayCount `json:"copy"`    // コピーボタン
	Diagram overlayCount `json:"diagram"` // 図のボタン（編集のボタンを除く）
	Image   overlayCount `json:"image"`   // 画像のボタン
	Table   overlayCount `json:"table"`   // 表の拡大画面のボタン

	Pens  []overlayPen `json:"pens"`  // 編集のボタン
	Sorts int          `json:"sorts"` // 見えている並べ替えのボタンの数
	Moved int          `json:"moved"` // はじめと位置か大きさの違う、本文の要素の数
}

// overlayCount は 1 種類のボタンの、見えている数と、フォーカスを受け取る数。
type overlayCount struct {
	Shown     int `json:"shown"`
	Focusable int `json:"focusable"`
}

// overlayPen は編集のボタン 1 つの見え方と、器（.code-block）の右と上からの距離（px）。
type overlayPen struct {
	Shown bool    `json:"shown"`
	Right float64 `json:"right"`
	Top   float64 `json:"top"`
}

// overlayFocus は、Name のボタンにフォーカスを置いて切り替えたときに、本文ペインへ移すよう頼んだか。
type overlayFocus struct {
	Name  string `json:"name"`
	Moved bool   `json:"moved"`
}

// overlayPanel は、切り替えたときに、図の保存の枚を閉じるよう頼んだか。
type overlayPanel struct {
	Saving bool `json:"saving"` // 保存の途中か
	Closed bool `json:"closed"`
}

// overlaySaved は、切り替えた後の状態と、設定の保存へ渡した値（渡していなければ nil）。
type overlaySaved struct {
	Shown bool  `json:"shown"`
	Sent  *bool `json:"sent"`
}

// overlayStageNames は 3 つの時点の名前。
var overlayStageNames = []string{"消す前", "消した後", "戻した後"}

// overlayFocuses は、フォーカスを置くボタンと、本文ペインへ移すべきか（IMP-274 の手順 2）。
var overlayFocuses = []overlayFocus{
	{"コピーで消す", true}, {"図で消す", true}, {"画像で消す", true}, {"表で消す", true},
	{"編集で消す", false}, {"編集で出す", false},
}

// 消した後の編集のボタンの場所（DSP-136）と、測ったときの端数の許容（px）。
const (
	overlayPenInset     = 8
	overlayPenTolerance = 0.6
)

// checkOverlay は、本文に重ねるボタンの非表示を判定する（UT-841。**空なら合格**）。
func checkOverlay(got overlayReport) []string {
	var failures []string
	add := func(format string, args ...any) {
		failures = append(failures, "本文に重ねるボタン: "+fmt.Sprintf(format, args...))
	}
	if !got.Imported || got.Error != "" {
		add("%s", got.Error)
		return failures
	}

	if got.Images == 0 || got.Placed != got.Images {
		add("消したまま付けた画像のボタン %d 個のうち、置き場所が決まったのは %d 個（IMP-274。display: none で消すと決まらない）", got.Images, got.Placed)
	}

	if len(got.Views) != 2 || got.Views[0].GitHub || !got.Views[1].GitHub {
		add("表示が %d 件（既定の表示と GitHub view の 2 件を期待）", len(got.Views))
	}
	for _, view := range got.Views {
		name := "既定の表示"
		if view.GitHub {
			name = "GitHub view"
		}
		if len(view.Stages) != len(overlayStageNames) {
			add("%s: 時点が %d 件（%d 件を期待）", name, len(view.Stages), len(overlayStageNames))
			continue
		}
		for i, stage := range view.Stages {
			for _, failure := range checkOverlayStage(view.Stages[0], stage, i == 1, view.GitHub) {
				add("%s %s: %s", name, overlayStageNames[i], failure)
			}
		}
	}

	if len(got.Focus) != len(overlayFocuses) {
		add("フォーカスの結果が %d 件（%d 件を期待）", len(got.Focus), len(overlayFocuses))
	} else {
		for i, want := range overlayFocuses {
			if got.Focus[i] != want {
				add("フォーカス: %q で本文ペインへ移した = %t（%q で %t を期待。IMP-274 の 2）", got.Focus[i].Name, got.Focus[i].Moved, want.Name, want.Moved)
			}
		}
	}

	if len(got.Panel) != 2 || got.Panel[0].Saving || !got.Panel[1].Saving {
		add("保存の枚の結果が %d 件（保存の途中でないとき・途中の 2 件を期待）", len(got.Panel))
	} else if !got.Panel[0].Closed || got.Panel[1].Closed {
		add("図の保存の枚を閉じた = %t・保存の途中に閉じた = %t（true・false を期待。FR-127）", got.Panel[0].Closed, got.Panel[1].Closed)
	}

	if len(got.Saved) != 2 || got.Saved[0].Shown == got.Saved[1].Shown {
		add("設定の保存の結果が %d 件（消したとき・出したときの 2 件を期待）", len(got.Saved))
	}
	for _, saved := range got.Saved {
		switch {
		case saved.Sent == nil:
			add("設定の保存に overlayButtons が無い（ほかの設定を変えただけで、次の起動からボタンが消える。IMP-210）")
		case *saved.Sent != saved.Shown:
			add("表示 = %t のときに、設定へ %t を渡した（IMP-274 の 3・4）", saved.Shown, *saved.Sent)
		}
	}
	return failures
}

// checkOverlayStage は 1 つの時点を、消す前（first）と比べる。hidden は消した後か。
func checkOverlayStage(first, stage overlayStage, hidden, gitHub bool) []string {
	var failures []string
	add := func(format string, args ...any) { failures = append(failures, fmt.Sprintf(format, args...)) }

	if want := fmt.Sprint(!hidden); stage.Pressed != want {
		add("ツールバーのボタンの aria-pressed が %q（%q を期待。UI-021）", stage.Pressed, want)
	}

	for _, kind := range []struct {
		name       string
		first, got overlayCount
	}{
		{"コピー", first.Copy, stage.Copy}, {"図", first.Diagram, stage.Diagram}, {"画像", first.Image, stage.Image}, {"表", first.Table, stage.Table},
	} {
		want := kind.first
		if hidden {
			want = overlayCount{}
		}
		switch {
		case kind.first.Shown == 0:
			add("%sのボタンが、消す前に 1 つも見えていない（検査が何も見ていない）", kind.name)
		case kind.got.Shown != want.Shown:
			add("見えている%sのボタンが %d 個（%d 個を期待。FR-127）", kind.name, kind.got.Shown, want.Shown)
		case kind.got.Focusable != want.Focusable:
			add("フォーカスを受け取る%sのボタンが %d 個（%d 個を期待。FR-127）", kind.name, kind.got.Focusable, want.Focusable)
		}
	}

	if len(first.Pens) == 0 || len(stage.Pens) != len(first.Pens) {
		add("編集のボタンが %d 個（はじめは %d 個）", len(stage.Pens), len(first.Pens))
	}
	for i, pen := range stage.Pens {
		away := math.Abs(pen.Right-overlayPenInset) > overlayPenTolerance || math.Abs(pen.Top-overlayPenInset) > overlayPenTolerance
		if !pen.Shown || hidden && away {
			add("編集のボタン %d: 見えている = %t・器の右から %.1fpx・上から %.1fpx（右上の %dpx を期待。DSP-136）", i, pen.Shown, pen.Right, pen.Top, overlayPenInset)
		}
	}

	// GitHub view では、並べ替えのボタンをもともと出さない（FR-130）
	if stage.Sorts != first.Sorts || !gitHub && first.Sorts == 0 {
		add("並べ替えのボタンが %d 個（はじめは %d 個。FR-127）", stage.Sorts, first.Sorts)
	}
	if stage.Moved != 0 {
		add("本文の要素が %d 個、はじめと違う位置か大きさになった（DSP-136）", stage.Moved)
	}
	return failures
}
