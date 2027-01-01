package renderer

import "testing"

// TestRender_Sanitize_DetailsOpen は、折りたたみを開いた状態で出す指定（<details open>）を、details にだけ通すことを
// 検証する（UT-209 のケース 59・60。根拠: MD-026, MD-072, NFR-030 / IMP-116。BUG-081）。
//
// **59 と 60 は両方向である。** 59 だけなら「どの要素のどの属性も通す」実装が、60 だけなら `v1.2.0-rc.5` までの
// 「open を落とす」実装が通る。**ontoggle は、開いた折りたたみが画面に出ただけで動くイベントであり、open と組で使われる
// 手口として知られている**——open を通しても、ここだけは必ず落ちていなければならない。
func TestRender_Sanitize_DetailsOpen(t *testing.T) {
	const inner = "<summary>s</summary>b"

	tests := []struct {
		name, in, tag, attr string
		keep                bool
	}{
		// ケース 60: 通さないもの（落とす側を先に置く。UT-013）。
		{"ケース60_open の無い details に足さない", "<details>" + inner + "</details>", "details", "open", false},
		{"ケース60_summary の open", "<details><summary open>s</summary>b</details>", "summary", "open", false},
		{"ケース60_p の open", "<p open>x</p>", "p", "open", false},
		{"ケース60_div の open", "<div open>x</div>", "div", "open", false},
		{"ケース60_open と一緒に書いた ontoggle", `<details open ontoggle="alert(1)">` + inner + "</details>", "details", "ontoggle", false},
		{"ケース60_大文字の ONTOGGLE", `<details ONTOGGLE=alert(1) open>` + inner + "</details>", "details", "ontoggle", false},

		// ケース 59: 書き方によらず残る。HTML では、値が何であっても書いてあれば開く（GitHub も値を見ない）。
		{"ケース59_値なし", "<details open>" + inner + "</details>", "details", "open", true},
		{"ケース59_大文字", "<details OPEN>" + inner + "</details>", "details", "open", true},
		{"ケース59_open=open", `<details open="open">` + inner + "</details>", "details", "open", true},
		{"ケース59_open=false", `<details open="false">` + inner + "</details>", "details", "open", true},
		{"ケース59_ontoggle と一緒でも open は残る", `<details open ontoggle="alert(1)">` + inner + "</details>", "details", "open", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			els := byTag(scanElements(t, res.HTML), tt.tag)
			if len(els) != 1 {
				t.Fatalf("%s が %d 個（1 個を期待。検査の前提が崩れている）\n出力: %s", tt.tag, len(els), res.HTML)
			}
			if _, ok := els[0].Attr(tt.attr); ok != tt.keep {
				t.Errorf("%s の %s の有無 = %v, want %v\n出力: %s", tt.tag, tt.attr, ok, tt.keep, res.HTML)
			}
		})
	}
}
