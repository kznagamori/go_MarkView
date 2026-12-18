package renderer

import "testing"

// TestRender_PlainLinkMark は、生 HTML のタグの直後の www. の自動リンクにだけ data-plain を付けることを検証する
// （UT-217 のケース 34〜36。根拠: MD-070, NFR-030 / IMP-120, IMP-116。4.160.0。BUG-089）。
func TestRender_PlainLinkMark(t *testing.T) {
	// ケース 34: 付く
	for _, src := range []string{
		"<del>www.example.com</del>",
		`<span style="color: #d1242f">www.example.com</span>`,
		"a <b>www.example.com</b> b",
	} {
		t.Run("34 "+src, func(t *testing.T) {
			res, els := renderWithKey(t, src, testRefKey)
			as := byTag(els, "a")
			if len(as) != 1 {
				t.Fatalf("a が %d 個, want 1\n出力: %s", len(as), res.HTML)
			}
			wantAttr(t, "data-plain", as[0], "data-plain", ref("www"), res.HTML)
			wantAttr(t, "data-link", as[0], "data-link", ref("www.example.com"), res.HTML)
		})
	}

	// ケース 35: 付かない（GFM でもリンクになる形）
	for _, src := range []string{
		"www.example.com",
		"a www.example.com",
		"~~www.example.com~~",
		"(www.example.com)",
		"*www.example.com*",
		"<b>https://example.com</b>",
		"<https://example.com>",
		"[t](https://example.com)",
		"<b> www.example.com</b>",
	} {
		t.Run("35 "+src, func(t *testing.T) {
			res, els := renderWithKey(t, src, testRefKey)
			as := byTag(els, "a")
			if len(as) == 0 {
				t.Fatalf("a が無い\n出力: %s", res.HTML)
			}
			for _, a := range as {
				wantNoAttr(t, "data-plain", a, "data-plain", res.HTML)
			}
		})
	}

	// ケース 36: 鍵が空なら付けない
	t.Run("36 鍵が空", func(t *testing.T) {
		res, els := renderWithKey(t, "<del>www.example.com</del>", "")
		for _, a := range byTag(els, "a") {
			wantNoAttr(t, "data-plain", a, "data-plain", res.HTML)
		}
	})
}
