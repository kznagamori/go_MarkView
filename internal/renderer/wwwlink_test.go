package renderer

import (
	"maps"
	"slices"
	"testing"
)

// TestRender_WWWAfterRawHTML は、生 HTML のタグの直後の www. も、ほかの自動リンクと同じふつうのリンクになることを検証する
// （UT-217 のケース 34。根拠: MD-002, MD-070 / IMP-120。4.162.0）。
//
// **GitHub のファイルの表示は、これをリンクにする。** GFM の仕様の文面（行の頭・空白・* _ ~ ( の後ろでだけ始まる）と、
// コメントの描き方（Markdown API の mode=gfm）はリンクにしないが、MarkView が合わせるのはファイルの表示である（BR-055）。
// 4.160.0〜4.161.0 は、そちらを GitHub の表示と取り違え、GitHub view で文字に見せる印を付けていた（BUG-089。取り下げた）。
// 属性の並びの全体を比べるのは、見せ方を変える印がまた付いたときに落とすためである。
func TestRender_WWWAfterRawHTML(t *testing.T) {
	for _, src := range []string{
		"<del>www.example.com</del>",
		`<span style="color: #d1242f">www.example.com</span>`,
		"a <b>www.example.com</b> b",
	} {
		t.Run(src, func(t *testing.T) {
			res, els := renderWithKey(t, src, testRefKey)
			as := byTag(els, "a")
			if len(as) != 1 {
				t.Fatalf("a が %d 個, want 1\n出力: %s", len(as), res.HTML)
			}
			wantAttr(t, "href", as[0], "href", "http://www.example.com", res.HTML)
			wantAttr(t, "data-link", as[0], "data-link", "0123456789abcdef:www.example.com", res.HTML)
			if got := slices.Sorted(maps.Keys(as[0].Attrs)); !slices.Equal(got, []string{"data-link", "href"}) {
				t.Errorf("a の属性 = %q, want [data-link href]\n出力: %s", got, res.HTML)
			}
		})
	}
}
