package main

import "fmt"

// 描く間の測定を守る対策（IMP-231 の 1 段目と 2 段目）の検査（BR-054, E2E-109, MD-080, NFR-061, UT-833。BUG-082）。

// staleReport は、その事実。ページの collectstale.js と対になる。
type staleReport struct {
	Imported      bool       `json:"imported"`      // freshmeasure.js と lazy.js の whenLayoutVerified があるか
	Substituted   int        `json:"substituted"`   // 文書を描く間に 1 段目が複製の値を使った回数（正常なエンジンでは 0）
	Checked       int        `json:"checked"`       // 2 段目が確かめた図の数
	Mismatched    int        `json:"mismatched"`    // そのうち、そろっていなかった図の数（正常なエンジンでは 0）
	NormalViewBox string     `json:"normalViewBox"` // 模擬に使う flowchart を、ふつうに描いたときの viewBox
	Expected      string     `json:"expected"`      // strings.js の mermaidMisLaid
	A             staleDrawn `json:"a"`             // 模擬 A（作ったばかりの要素は正しく測れる）
	B             staleDrawn `json:"b"`             // 模擬 B（作ったばかりの要素も古い）
	Missing       string     `json:"missing"`       // 検査を行えなかった理由
}

type staleDrawn struct {
	ViewBox     string `json:"viewBox"`
	Error       string `json:"error"`       // .mermaid-error の文言
	Rendered    int    `json:"rendered"`    // .mermaid-rendered の数
	Source      int    `json:"source"`      // 原文の pre の数
	Substituted int    `json:"substituted"` // この描画で 1 段目が複製の値を使った回数
	Failure     string `json:"failure"`
}

// checkStale は、2 段の対策が正常なエンジンで図を変えないことと、壊れた描画エンジンの模擬で効くことを検査する（UT-833）。
//
//   - 正常なエンジン: 1 段目は一度も複製の値を使わない。2 段目は 1 つ以上の図を確かめ、どれも弾かない
//   - 模擬 A: 1 段目が複製の値を使い（模擬が効いている）、図はふつうに描いたときと同じ viewBox で出て、理由は出ない
//   - 模擬 B: 2 段目が崩れた図を止め、理由（mermaidMisLaid）を出し、原文の pre を 1 つ残す
func checkStale(s staleReport) []string {
	var failures []string
	add := func(format string, args ...any) { failures = append(failures, fmt.Sprintf(format, args...)) }

	if !s.Imported {
		add("Mermaid の測定の対策: freshmeasure.js か lazy.js の whenLayoutVerified がない（IMP-231 が未実装。BUG-082）")
	}
	if s.Substituted != 0 {
		add("Mermaid の測定の対策: 正常なエンジンで 1 段目が複製の値を %d 回使った（0 回を期待。図が変わっている）", s.Substituted)
	}
	if s.Checked == 0 {
		add("Mermaid の測定の対策: 2 段目が図を 1 つも確かめていない（図種別の名前が変わったなら FITTED を見直す）")
	}
	if s.Mismatched != 0 {
		add("Mermaid の測定の対策: 正常な図 %d 個で、2 段目が枠と中身のずれを見つけた（正常な図を弾いている）", s.Mismatched)
	}
	if s.Missing != "" {
		return append(failures, "Mermaid の測定の対策: "+s.Missing)
	}

	a := s.A
	if a.Failure != "" {
		add("模擬 A: %s", a.Failure)
	}
	if a.Substituted == 0 {
		add("模擬 A: 1 段目が複製の値を一度も使っていない（模擬が効いていない）")
	}
	if a.Error != "" || a.Rendered != 1 {
		add("模擬 A: 図が出ていない（rendered=%d 理由=%q）。1 段目で正常に描けることを期待", a.Rendered, a.Error)
	} else if a.ViewBox != s.NormalViewBox {
		add("模擬 A: viewBox が %q（ふつうに描いたときの %q を期待）", a.ViewBox, s.NormalViewBox)
	}

	b := s.B
	if b.Failure != "" {
		add("模擬 B: %s", b.Failure)
	}
	switch {
	case s.Expected == "":
		add("模擬 B: strings.js に mermaidMisLaid がない")
	case b.Error != s.Expected:
		add("模擬 B: 理由が %q（%q を期待）", b.Error, s.Expected)
	}
	if b.Rendered != 0 {
		add("模擬 B: 崩れた図が %d 個出た（出さないことを期待）", b.Rendered)
	}
	if b.Source != 1 {
		add("模擬 B: 原文の pre が %d 個（1 個を期待）", b.Source)
	}

	return failures
}
