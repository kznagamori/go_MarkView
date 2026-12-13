package renderer

import (
	"runtime"
	"testing"
)

// TestRender_DriveLink は、ドライブ文字で始まる絶対パスのリンクがサニタイズを通ることと、許可するスキームが
// 増えていないことを検証する（UT-209 ケース 57・58。根拠: FR-050, MD-072 / IMP-116, IMP-120。4.141.0。BUG-074）。
//
// **57 と 58 は対で意味を持つ。** 57 だけなら「1 文字のスキームを許可する」実装も通るが、それでは
// ドライブの中の相対パス（`C:foo.md`）と生 HTML のリンク・画像（MD-072 の制限）まで通る。
func TestRender_DriveLink(t *testing.T) {
	kept := []struct {
		name string
		in   string
		href string
		link string // data-link の鍵の後ろ（書かれたとおり）
	}{
		{"区切りがスラッシュ", "[a](C:/docs/a.md)", "/C:/docs/a.md", "C:/docs/a.md"},
		{"区切りがバックスラッシュ", `[a](c:\docs\a.md)`, "/c:%5Cdocs%5Ca.md", `c:\docs\a.md`},
		{"参照リンクとフラグメント", "[a][r]\n\n[r]: C:/docs/a.md#x", "/C:/docs/a.md#x", "C:/docs/a.md#x"},
	}
	for _, tt := range kept {
		t.Run("ケース57_"+tt.name, func(t *testing.T) {
			res, els := renderWithKey(t, tt.in, testRefKey)

			anchors := byTag(els, "a")
			wantCount(t, "a", anchors, 1, res.HTML)
			wantAttr(t, "リンク", anchors[0], "href", tt.href, res.HTML)
			wantAttr(t, "リンク", anchors[0], "data-link", ref(tt.link), res.HTML)
		})
	}

	dropped := []struct {
		name string
		in   string
	}{
		{"ドライブの中の相対パス", "[a](C:foo.md)"},
		{"javascript", "[a](javascript:alert(1))"},
		{"2 文字のスキーム", "[a](CC:/x.md)"},
		{"生 HTML", `<a href="C:/docs/a.md">a</a>`},
	}
	for _, tt := range dropped {
		t.Run("ケース58_"+tt.name, func(t *testing.T) {
			res, els := renderWithKey(t, tt.in, testRefKey)

			// サニタイズは、属性の無くなった a を要素ごと除くことがある。残っていれば href が無いことを見る。
			for _, a := range byTag(els, "a") {
				wantNoAttr(t, "リンク", a, "href", res.HTML)
			}
		})
	}
}

// TestResolveRef_DriveLetter は、参照に書かれたドライブ文字を大文字にそろえることを検証する
// （UT-210 ケース 19。根拠: DSP-330, AR-042 / IMP-118, IMP-312。4.141.0。BUG-074）。
//
// net/url がスキームと読んで小文字にするため、そのままではツリーの行のパスと一致せず、強調されない。
// **相対パスでは、基準のディレクトリのドライブ文字を変えない**——ツリーの行も同じ綴りで始まっている。
func TestResolveRef_DriveLetter(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("ドライブ文字は Windows だけ")
	}

	tests := []struct {
		name, ref, baseDir, want string
	}{
		{"区切りがスラッシュ", "c:/docs/a.md", `D:\base`, `C:\docs\a.md`},
		{"区切りがバックスラッシュ", `c:\docs\a.md`, `D:\base`, `C:\docs\a.md`},
		{"ほかの部分の大小は変えない", "c:/Docs/a.MD", `D:\base`, `C:\Docs\a.MD`},
		{"相対パスは基準の綴りのまま", "b.md", `c:\docs`, `c:\docs\b.md`},
	}
	for _, tt := range tests {
		t.Run("ケース19_"+tt.name, func(t *testing.T) {
			if got := ResolveRef(tt.ref, tt.baseDir); got != tt.want {
				t.Errorf("ResolveRef(%q, %q) = %q, want %q", tt.ref, tt.baseDir, got, tt.want)
			}
		})
	}
}

// TestWrittenHref は、画面から届いたリンク先を、書かれたとおりの形へ戻すことを検証する
// （UT-210 ケース 20。根拠: FR-050 / IMP-120, IMP-312。4.141.0。BUG-074）。
func TestWrittenHref(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"/C:/docs/a.md", "C:/docs/a.md"},
		{"/c:%5Cdocs%5Ca.md", "c:%5Cdocs%5Ca.md"},
		{"/docs/a.md", "/docs/a.md"},
		{"/C", "/C"},
		{"C:/docs/a.md", "C:/docs/a.md"},
		{"./a.md", "./a.md"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run("ケース20_"+tt.in, func(t *testing.T) {
			if got := WrittenHref(tt.in); got != tt.want {
				t.Errorf("WrittenHref(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
