package main

import "testing"

// UT-833: Mermaid が描く間の測定を守る対策の判定（MD-080, FR-023, NFR-061, IMP-231。BUG-082）。期待値は人が書いた
// リテラル（UT-031）。
func TestCheckStale(t *testing.T) {
	const reason = "Mermaid could not lay out this diagram correctly in this environment."
	const vb = "4 4 1765 321.55"
	ok := staleReport{
		Imported: true, Substituted: 0, Checked: 12, Mismatched: 0, NormalViewBox: vb, Expected: reason,
		A: staleDrawn{ViewBox: vb, Rendered: 1, Substituted: 9},
		B: staleDrawn{Error: reason, Source: 1},
	}

	cases := []struct {
		name   string
		change func(*staleReport)
		want   int // 失敗の数
	}{
		{"すべて満たす", func(*staleReport) {}, 0},
		{"対策のモジュールが無い", func(s *staleReport) { s.Imported = false }, 1},
		{"正常なエンジンで 1 段目が値を差し替えた", func(s *staleReport) { s.Substituted = 1 }, 1},
		{"2 段目が何も確かめていない", func(s *staleReport) { s.Checked = 0 }, 1},
		{"2 段目が正常な図を弾いた", func(s *staleReport) { s.Mismatched = 1 }, 1},
		{"検査を行えない", func(s *staleReport) { s.Missing = "鍵の合う flowchart の図が文書に無い" }, 1},
		{"模擬 A で模擬が効いていない", func(s *staleReport) { s.A.Substituted = 0 }, 1},
		{"模擬 A で図が崩れた（枠が違う）", func(s *staleReport) { s.A.ViewBox = "-104 -107 16496 16499" }, 1},
		{"模擬 A で理由が出た（1 段目が効かず 2 段目が止めた）", func(s *staleReport) { s.A.Rendered = 0; s.A.Error = reason }, 1},
		{"模擬 B で崩れた図が出た", func(s *staleReport) { s.B.Rendered = 1; s.B.Error = ""; s.B.Source = 0 }, 3},
		{"模擬 B で理由が違う", func(s *staleReport) { s.B.Error = "Parse error" }, 1},
		{"strings.js に文言が無い", func(s *staleReport) { s.Expected = ""; s.B.Error = "" }, 1},
		{"模擬 A の描画が例外で止まった", func(s *staleReport) { s.A.Failure = "drawMermaid: x" }, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := ok
			c.change(&s)
			if got := checkStale(s); len(got) != c.want {
				t.Errorf("失敗が %d 件（%d 件を期待）: %v", len(got), c.want, got)
			}
		})
	}
}
