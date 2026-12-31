package main

import "testing"

// okFrontMatter は、正しい実装の結果を返す（UT-845 のケース 1）。
func okFrontMatter() frontMatterReport {
	got := frontMatterReport{Imported: true, Rows: []frontMatterRow{{2, 0, 0.8}, {3, 2, 0.8}, {4, 0, 0.8}, {5, 1, 0.8}}}
	for _, l := range []struct{ theme, view, l, nt, p string }{
		{"light", "", "rgb(10, 48, 105)", "rgb(5, 80, 174)", "rgb(31, 35, 40)"},
		{"light", "github", "rgb(10, 48, 105)", "rgb(5, 80, 174)", "rgb(31, 35, 40)"},
		{"dark", "", "rgb(165, 214, 255)", "rgb(126, 231, 135)", "rgb(240, 246, 252)"},
		{"dark", "github", "rgb(165, 214, 255)", "rgb(126, 231, 135)", "rgb(240, 246, 252)"},
	} {
		tokens := func() []tokenLook {
			return []tokenLook{{"l", l.l, "400"}, {"nt", l.nt, "400"}, {"p", l.p, "400"}}
		}
		got.Looks = append(got.Looks, frontMatterLook{Theme: l.theme, View: l.view, Source: tokens(), Code: tokens()})
	}
	return got
}

// TestCheckFrontMatter は、Front Matter の見た目の判定を見る（UT-845。根拠: FR-028, FR-029, UI-056, UI-057, MD-030, BR-054 /
// IMP-114, IMP-267, DSP-013, DSP-131。BUG-244・BUG-246）。
func TestCheckFrontMatter(t *testing.T) {
	const l, nt = 0, 1

	tests := []struct {
		name   string
		mutate func(*frontMatterReport)
		want   []string
	}{
		{"1 正しい結果は通る", func(*frontMatterReport) {}, nil},
		{"2 Light のキーが共通の色なら落ちる（BUG-244 の形）", func(r *frontMatterReport) { r.Looks[0].Source[nt].Color = "rgb(17, 99, 41)" },
			[]string{"light・GitHub view false: 原文の字句の色", `原文の .nt の色が "rgb(17, 99, 41)"`}},
		{"2 Dark の値が本文の色なら落ちる", func(r *frontMatterReport) { r.Looks[3].Source[l].Color = "rgb(240, 246, 252)" },
			[]string{"dark・GitHub view true: 原文の字句の色", `原文の .l の色が "rgb(240, 246, 252)"`}},
		{"3 両方とも共通の色なら落ちる", func(r *frontMatterReport) {
			r.Looks[1].Source[nt].Color, r.Looks[1].Code[nt].Color = "rgb(17, 99, 41)", "rgb(17, 99, 41)"
		}, []string{`light・GitHub view true: 原文の .nt の色が "rgb(17, 99, 41)"`}},
		{"4 太さだけが違っても落ちる", func(r *frontMatterReport) { r.Looks[2].Code[2].Weight = "700" }, []string{"dark・GitHub view false: 原文の字句の色"}},
		{"4 種類がコードに 1 つ多ければ落ちる", func(r *frontMatterReport) {
			r.Looks[2].Code = append(r.Looks[2].Code, tokenLook{"s", "rgb(165, 214, 255)", "400"})
		}, []string{"dark・GitHub view false: 原文の字句の色"}},
		{"5 キーが 1 つも無ければ落ちる", func(r *frontMatterReport) {
			r.Looks[0].Source = append(r.Looks[0].Source[:nt:nt], r.Looks[0].Source[nt+1:]...)
			r.Looks[0].Code = append(r.Looks[0].Code[:nt:nt], r.Looks[0].Code[nt+1:]...)
		}, []string{`light・GitHub view false: 原文の .nt の色が ""`}},
		{"5 1 とおり足りなければ落ちる", func(r *frontMatterReport) { r.Looks = r.Looks[1:] }, []string{"light・GitHub view false: 結果が無い"}},
		{"6 器が無ければ 1 件だけ", func(r *frontMatterReport) { *r = frontMatterReport{Error: "Front Matter の原文が無い"} }, []string{"Front Matter の原文が無い"}},
		{"6 途中で止まれば 1 件だけ", func(r *frontMatterReport) { r.Error = "x is null" }, []string{"x is null"}},
		{"8 ちょうど 2px のずれは通す", func(r *frontMatterReport) { r.Rows[1].Gap = -2 }, nil},
		{"8 2.1px なら落ちる", func(r *frontMatterReport) { r.Rows[0].Gap = 2.1 }, []string{"2 行目（値の入れ子 0 段）の番号が、値の文字と 2.1 px"}},
		{"8 入れ子の行の番号が上に浮いていれば落ちる（BUG-246 の形）", func(r *frontMatterReport) { r.Rows[1].Gap, r.Rows[3].Gap = -6.2, -6.2 },
			[]string{"3 行目（値の入れ子 2 段）の番号が、値の文字と -6.2 px", "5 行目（値の入れ子 1 段）の番号が、値の文字と -6.2 px"}},
		{"9 行が足りなければ落ちる", func(r *frontMatterReport) { r.Rows = r.Rows[:3] }, []string{"表の行が"}},
		{"9 行の順が違えば落ちる", func(r *frontMatterReport) { r.Rows[0], r.Rows[1] = r.Rows[1], r.Rows[0] }, []string{"表の行が"}},
		{"10 入れ子の深さが違えば落ちる", func(r *frontMatterReport) { r.Rows[1].Depth = 1 }, []string{"表の行が"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := okFrontMatter()
			tt.mutate(&got)
			failures := checkFrontMatter(got)
			if len(tt.want) == 0 {
				wantFailures(t, failures, 0, "")
				return
			}
			for _, want := range tt.want {
				wantFailures(t, failures, len(tt.want), want)
			}
		})
	}
}
