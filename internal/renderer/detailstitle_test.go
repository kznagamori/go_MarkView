package renderer

import (
	"strings"
	"testing"
	"time"
)

// TestRender_DetailsTitle は、題（<summary>）から始まらない折りたたみに、GitHub と同じ題 `Details` を足すことを検証する（UT-209 の
// ケース 146〜149。根拠: MD-026, MD-072, NFR-061 / IMP-116, IMP-123。BUG-200）。
//
// **ケース 146 と 147 は対で書く**——前だけなら「どの折りたたみにも足す」実装が通り、題が 2 つ並ぶ。GitHub で確かめた形は、名前の
// 後ろに「公開」（公開ファイル）と書いた。
func TestRender_DetailsTitle(t *testing.T) {
	const title = `<summary class="details-title">Details</summary>`
	for _, tt := range []struct{ name, in, want string }{
		// ケース 146: 初めの子の要素が題でなければ、開始タグのすぐ後ろに足す。題が後ろにあっても足す
		{"146 空行で区切った中身（公開）", "<details>\n\n**a**\n\n</details>\n", "<details>" + title + "\n<p><strong>a</strong></p>\n</details>\n"},
		{"146 open（公開）", "<details open>\n<ol><li>a</li></ol>\n</details>\n", "<details open=\"\">" + title + "\n<ol><li>a</li></ol>\n</details>\n"},
		{"146 大文字", "<DETAILS>\na\n</DETAILS>\n", "<details>" + title + "\na\n</details>\n"},
		{"146 空", "<details></details>\n", "<details>" + title + "</details>\n"},
		{"146 文の中", "a <details>b</details>\n", "<p>a <details>" + title + "b</details></p>\n"},
		{"146 題が段落の後ろ（公開）", "<details>\n<p>a</p>\n<summary>x</summary>\n</details>\n", "<details>" + title + "\n<p>a</p>\n<summary>x</summary>\n</details>\n"},
		{"146 題が p の中（公開）", "<details>\n<p> <summary>x</summary> </p>\n</details>\n", "<details>" + title + "\n<p> <summary>x</summary> </p>\n</details>\n"},
		{"146 題が太字の中（公開）", "<details> <strong><summary>x</summary></strong>\na\n</details>\n",
			"<details>" + title + " <strong><summary>x</summary></strong>\na\n</details>\n"},
		{"146 題のある折りたたみの中（公開）", "<details>\n<summary>x</summary>\n<details>\n<b>a</b>\n</details>\n</details>\n",
			"<details>\n<summary>x</summary>\n<details>" + title + "\n<b>a</b>\n</details>\n</details>\n"},
		{"146 並んだもの（公開）", "<details>\n<b>a</b>\n</details>\n<details>\n<b>b</b>\n</details>\n",
			"<details>" + title + "\n<b>a</b>\n</details>\n<details>" + title + "\n<b>b</b>\n</details>\n"},
		// GitHub は、足した折りたたみの中のものには足さない（公開）。題が 1 つも無いと WebView が環境ごとに違う言葉を出すので、足す
		{"146 足した中の、題が 1 つも無いもの", "<details>\n<details>\n<b>a</b>\n</details>\n</details>\n",
			"<details>" + title + "\n<details>" + title + "\n<b>a</b>\n</details>\n</details>\n"},

		// ケース 147: 題から始まれば足さない。足した折りたたみの中では、題が後ろにあっても足さない。コードの中の文字にも触れない
		{"147 題から始まる（公開）", "<details>\n<summary>x</summary>\n\na\n\n</details>\n", "<details>\n<summary>x</summary>\n<p>a</p>\n</details>\n"},
		{"147 空行の後ろの題（公開）", "<details>\n\n<summary>x</summary>\n\na\n\n</details>\n", "<details>\n<summary>x</summary>\n<p>a</p>\n</details>\n"},
		{"147 文字の後ろの題（公開）", "<details>\na\n<summary>x</summary>\n</details>\n", "<details>\na\n<summary>x</summary>\n</details>\n"},
		{"147 空の題", "<details><summary></summary>a</details>\n", "<details><summary></summary>a</details>\n"},
		{"147 足した中の、題が段落の後ろ（公開）", "<details>\n<b>a</b>\n<details>\n<p>b</p>\n<summary>x</summary>\n</details>\n</details>\n",
			"<details>" + title + "\n<b>a</b>\n<details>\n<p>b</p>\n<summary>x</summary>\n</details>\n</details>\n"},
		{"147 コードの中", "`<details>a</details>`\n", "<p><code>&lt;details&gt;a&lt;/details&gt;</code></p>\n"},
		{"147 書き手の class は残らない", "<details><summary class=\"details-title\">x</summary>a</details>\n", "<details><summary>x</summary>a</details>\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := render(t, tt.in); got != tt.want {
				t.Errorf("入力 %q\n出力 %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}

	// ケース 147（続き）: 行の目印（span.line-mark）が題の前に入っても、題から始まるものとして扱う
	t.Run("147 行の目印の後ろの題", func(t *testing.T) {
		got := renderBaseKey(t, "<details>\n\n<summary>x</summary>\n\na\n\n</details>\n", "")
		if !strings.Contains(got, `<span class="line-mark" data-line="`+testRefKey+`:3"></span><summary>x`) || strings.Contains(got, title) {
			t.Errorf("出力 %q", got)
		}
	})

	// ケース 148: 表のセルの中でも足す。修飾の照合に使う見える文字は変えない（画面の側は、足した題を数えない。IMP-266）
	t.Run("148 セルの中と見える文字", func(t *testing.T) {
		const src = "| h |\n| --- |\n| a <details>b</details> c |\n"
		if got := render(t, src); !strings.Contains(got, "a <details>"+title+"b</details> c") {
			t.Errorf("セルの中に題が無い\n出力 %q", got)
		}
	})

	// ケース 149: 深すぎる入れ子（木に組めない）でも文書は開き、多くても時間がかからない
	t.Run("149 深い入れ子", func(t *testing.T) {
		if got := render(t, strings.Repeat("<details>", 2000)+"a\n"); !strings.Contains(got, "a") {
			t.Errorf("本文が無い\n出力 %.200q", got)
		}
	})
	t.Run("149 多い", func(t *testing.T) {
		n := longCount(20000)
		start := time.Now()
		got := render(t, strings.Repeat("<details>\n\na\n\n</details>\n\n", n))
		if c := strings.Count(got, title); c != n {
			t.Errorf("題が %d 個, want %d", c, n)
		}
		if d := time.Since(start); d > longLimit(10*time.Second) {
			t.Errorf("%v かかった", d)
		}
	})
}
