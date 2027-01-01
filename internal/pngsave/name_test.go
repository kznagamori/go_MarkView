package pngsave

import (
	"errors"
	"runtime"
	"testing"
)

// TestValidKind は、保存できる図の種類を検証する（UT-822 のケース 1・2。根拠: FR-123, FR-150, NFR-030 / IMP-186）。
//
// **境界で受け取った文字列をそのままファイル名に入れない**（NFR-030, IMP-300）。偽のケースを先に書く（UT-013）。
func TestValidKind(t *testing.T) {
	for _, k := range []string{"", "image", "../x", "mermaid/../x", "mermaid ", "WaveDrom", "wavejson"} { // 後の 2 つは 4.133.0
		if ValidKind(k) {
			t.Errorf("ValidKind(%q) = true, want false", k)
		}
	}
	for _, k := range []string{"mermaid", "plantuml", "wavedrom"} { // wavedrom は 4.133.0
		if !ValidKind(k) {
			t.Errorf("ValidKind(%q) = false, want true", k)
		}
	}
}

// TestDefaultName は、保存ダイアログの初めの名前を検証する（UT-822 のケース 3〜6・11。根拠: FR-123, FR-151 / IMP-186）。
//
// **番号は 0 起点で受け取り、1 起点で書く**（FR-123 の例 `design-mermaid-2.png`）。
func TestDefaultName(t *testing.T) {
	tests := []struct {
		name          string
		doc, kind     string
		number        int
		singleDiagram bool // 表示中の文書が 1 ファイル 1 図のファイルか（Mermaid ファイル・WaveDrom ファイル）
		want          string
	}{
		{"3 2 つ目の Mermaid の図", "design.md", "mermaid", 1, false, "design-mermaid-2.png"},
		{"4 1 つ目の PlantUML の図", "design.md", "plantuml", 0, false, "design-plantuml-1.png"},
		{"5 Mermaid ファイルは文書名だけ", "flow.mmd", "mermaid", 0, true, "flow.png"},
		{"6 最後の . から後ろだけを除く", "a.b.md", "mermaid", 0, false, "a.b-mermaid-1.png"},
		{"6 . で始まり他に . の無い名前は除かない", ".notes", "plantuml", 2, false, ".notes-plantuml-3.png"},
		{"6 拡張子の無い名前", "README", "mermaid", 0, false, "README-mermaid-1.png"},
		// WaveDrom ファイルも 1 ファイル 1 図のファイルであり、文書名だけ（Mermaid ファイルと同じ。4.133.0）。
		{"11 WaveDrom ファイルは文書名だけ", "bus.wavedrom", "wavedrom", 0, true, "bus.png"},
		{"11 2 つ目の WaveDrom の図", "design.md", "wavedrom", 1, false, "design-wavedrom-2.png"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DefaultName(tt.doc, tt.kind, tt.number, tt.singleDiagram); got != tt.want {
				t.Errorf("DefaultName(%q, %q, %d, %v) = %q, want %q", tt.doc, tt.kind, tt.number, tt.singleDiagram, got, tt.want)
			}
		})
	}
}

// TestEnsureExt は、.png を足すかを検証する（UT-822 のケース 7〜10・12。根拠: FR-123, FR-151 / IMP-186）。
//
// パスは OS の区切り文字で書く（Windows は `C:\d\notes.md`、Linux は `/d/notes.md`）。どちらもリテラルで持つ（UT-031）。
// **パスの最後の要素だけを見る**（ケース 9）。**文書を PNG で上書きしない**（ケース 7。FR-123）。
func TestEnsureExt(t *testing.T) {
	tests := []struct {
		name             string
		linux, windows   string
		wantLin, wantWin string
		wantAdded        bool
	}{
		{"7 文書の名前", "/d/notes.md", `C:\d\notes.md`, "/d/notes.md.png", `C:\d\notes.md.png`, true},
		{"8 小文字の .png", "/d/a.png", `C:\d\a.png`, "/d/a.png", `C:\d\a.png`, false},
		{"8 大文字の .PNG", "/d/a.PNG", `C:\d\a.PNG`, "/d/a.PNG", `C:\d\a.PNG`, false},
		{"8 混ざった .Png", "/d/a.Png", `C:\d\a.Png`, "/d/a.Png", `C:\d\a.Png`, false},
		{"9 ディレクトリの名前が .png で終わる", "/d/x.png/a", `C:\d\x.png\a`, "/d/x.png/a.png", `C:\d\x.png\a.png`, true},
		{"9 .png の後ろに拡張子", "/d/a.png.txt", `C:\d\a.png.txt`, "/d/a.png.txt.png", `C:\d\a.png.txt.png`, true},
		{"10 拡張子の無い名前", "/d/a", `C:\d\a`, "/d/a.png", `C:\d\a.png`, true},
		// 開いている WaveDrom ファイルを PNG で上書きしない（4.133.0）。
		{"12 WaveDrom ファイルの名前", "/d/bus.wavedrom", `C:\d\bus.wavedrom`, "/d/bus.wavedrom.png", `C:\d\bus.wavedrom.png`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, want := tt.linux, tt.wantLin
			if runtime.GOOS == "windows" {
				in, want = tt.windows, tt.wantWin
			}
			got, added := EnsureExt(in)
			if got != want || added != tt.wantAdded {
				t.Errorf("EnsureExt(%q) = (%q, %v), want (%q, %v)", in, got, added, want, tt.wantAdded)
			}
		})
	}
}

// TestPlan は書き込み方の判断を検証する（UT-823。根拠: FR-123, NFR-031 / IMP-186）。
//
// **ケース 4 が要である。** 「何かあれば置き換える」実装はケース 1〜3 を通り、`notes` と入力して保存すると、
// 確かめずに `notes.png` を置き換える（Linux の GTK は拡張子を足さない。FR-123。4.115.0。利用者の判断）。
// desktop が os.Lstat で exists を調べること・Create / Replace を呼び分けることは対象外（UT-002。E2E-424）。
func TestPlan(t *testing.T) {
	tests := []struct {
		name          string
		added, exists bool
		want          Action
	}{
		{"1 足していない・何も無い", false, false, ActionCreate},
		{"2 足した・何も無い", true, false, ActionCreate},
		{"3 足していない・ある（上書きの確認を通っている）", false, true, ActionReplace},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Plan(tt.added, tt.exists)
			if err != nil || got != tt.want {
				t.Errorf("Plan(%v, %v) = (%v, %v), want (%v, nil)", tt.added, tt.exists, got, err, tt.want)
			}
		})
	}

	t.Run("4 足した・ある（足した名前は上書きの確認を通っていない）", func(t *testing.T) {
		if _, err := Plan(true, true); !errors.Is(err, ErrExists) {
			t.Errorf("Plan(true, true) の誤り = %v, want ErrExists", err)
		}
	})
}
