package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// isolateTempDir は設定の保存先をテスト専用の場所へ差し替える（UT-035）。
//
// os.TempDir() が見る環境変数は OS で異なるため、両方を設定する。
// t.Setenv はテスト終了時に元へ戻す（UT-017）。
func isolateTempDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("TMPDIR", dir) // Linux / macOS
	t.Setenv("TMP", dir)    // Windows
	t.Setenv("TEMP", dir)   // Windows
	return dir
}

// writeConfig はテスト用の設定ファイルを書く。
func writeConfig(t *testing.T, content string) {
	t.Helper()

	path, err := Path()
	if err != nil {
		t.Fatalf("保存先を解決できない: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("設定ファイルを書けない: %v", err)
	}
}

// TestDefault は既定値の実数値を固定する（UI-110）。
//
// 既定値は利用者が最初に見る状態そのものであり、うっかり変わると気づきにくい。
func TestDefault(t *testing.T) {
	d := Default()

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"テーマは OS 追従（空文字）", d.Theme, ""},
		{"アウトラインは表示", d.OutlineVisible, true},
		{"ファイルツリーは非表示", d.FileTreeVisible, false},
		{"アウトライン幅", d.OutlineWidth, 240},
		{"ファイルツリー幅", d.FileTreeWidth, 260},
		{"ウィンドウ幅", d.WindowWidth, 1280},
		{"ウィンドウ高さ", d.WindowHeight, 860},
		{"エディタは未選択（空文字）", d.Editor, ""},
		// ツリーのフィルター（FR-037, UI-110。IMP-151。v1.2.0）
		{"ツリーに図を出す", d.TreeShowDiagrams, true},
		{"ツリーに画像を出さない", d.TreeShowImages, false},
		// 4.116.0 の 6 項目（FR-028, FR-029, FR-123, FR-038, UI-110。IMP-151。UT-502 のケース 8 の値）
		{"行番号を出さない", d.LineNumbers, false},
		{"Front Matter を出さない", d.FrontMatter, "hidden"},
		{"PNG の倍率は 2", d.PNGScale, 2},
		{"PNG の背景は塗る", d.PNGTransparent, false},
		{"ツリーは名前で並べる", d.TreeSortKey, "name"},
		{"ツリーは昇順", d.TreeSortDesc, false},
		// FR-072, UI-110（IMP-151。UT-502 のケース 9 の値。4.133.0）
		{"GitHub view は切", d.GitHubView, false},
		// 4.169.0 の 6 項目（FR-073, FR-160, UI-110。IMP-151。UT-502 のケース 10 の値。4.172.0）
		{"Mermaid の見た目は Default", d.MermaidTheme, "default"},
		{"Mermaid の色は選ばない", d.MermaidColor, ""},
		{"PlantUML の見た目は Default", d.PlantUMLTheme, "default"},
		{"PlantUML の色は選ばない", d.PlantUMLColor, ""},
		{"WaveDrom の見た目は Default", d.WaveDromTheme, "default"},
		{"コメントペインを出さない", d.CommentsVisible, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("= %v, want %v", tt.got, tt.want)
			}
		})
	}
}

// TestConfig_NoWindowPosition は、保存してはならない項目が構造体にないことを
// 検証する（UT-505。根拠: FR-140, UI-111, NFR-042 / IMP-150）。
//
// **将来フィールドが追加されたら落ちるテストであることに意味がある。**
// 構造体にフィールドがなければ保存も復元も起こり得ない、という構造的な保証を
// 守るためのもので、キーの集合を完全一致で比べている。
func TestConfig_NoWindowPosition(t *testing.T) {
	data, err := json.Marshal(Default())
	if err != nil {
		t.Fatalf("JSON へ書き出せない: %v", err)
	}

	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("JSON を読めない: %v", err)
	}

	// UI-110 が定める保存項目と 1 対 1 で対応させる。**ここへ足すのは、
	// UI-110 に追加したときだけである。** editor は 4.6.0 で加わった
	// （UI-116。実行ファイルの絶対パスであり、閲覧の痕跡ではない。NFR-042）。
	//
	// UT-505 ケース 8: キーの集合が次の 25 個と一致する（4.118.0。gitHubView は 4.133.0、図の見た目とコメントペインの 6 つは 4.172.0、commentGrayDone は 4.317.0、overlayButtons は 4.318.0）。**図の PNG 保存の色・保存した
	// ディレクトリ・ファイル名と、ツリールートごとの並び順を持たない**（FR-123, FR-038, UI-111, NFR-042。IMP-150）。
	want := map[string]bool{
		"theme":          true,
		"outlineVisible": true, "fileTreeVisible": true,
		"outlineWidth": true, "fileTreeWidth": true,
		"windowWidth": true, "windowHeight": true,
		"editor": true,
		// ツリーのフィルター（FR-037。v1.2.0）
		"treeShowDiagrams": true, "treeShowImages": true,
		// 4.116.0 の 6 項目（FR-028, FR-029, FR-123, FR-038）
		"lineNumbers": true, "frontMatter": true,
		"pngScale": true, "pngTransparent": true,
		"treeSortKey": true, "treeSortDesc": true,
		// GitHub と同じ見た目（FR-072。4.131.0）
		"gitHubView": true,
		// 図の見た目と、コメントペインを出すか（FR-073, FR-160。4.169.0）。コメントの内容は持たない
		"mermaidTheme": true, "mermaidColor": true,
		"plantumlTheme": true, "plantumlColor": true,
		"wavedromTheme": true, "commentsVisible": true,
		// コメントを Done にしたら灰に変えるか（FR-163。4.317.0）
		"commentGrayDone": true,
		// 本文に重ねるボタンを出すか（FR-127。4.318.0）
		"overlayButtons": true,
	}
	if len(want) != 25 {
		t.Fatalf("表のキーは %d 個、UT-505 のケース 8 は 25 個", len(want))
	}

	for k := range m {
		if !want[k] {
			t.Errorf("設定に想定外のキー %q がある。UI-111 / NFR-042 が禁じる項目でないか確認すること", k)
		}
	}
	for k := range want {
		if _, ok := m[k]; !ok {
			t.Errorf("設定に %q がない（UI-110）", k)
		}
	}

	// UT-505 ケース 7: ツリーについて書き出すのは、ペインの表示と幅と、フィルターの 2 つと、
	// 並び順の 2 つだけ（FR-030, FR-037, FR-038, NFR-042。IMP-150。並び順は 4.116.0）。
	// 名前に tree を含むキーを、大文字小文字を区別せずに集めて比べる。
	treeKeys := map[string]bool{
		"fileTreeVisible": true, "fileTreeWidth": true,
		"treeShowDiagrams": true, "treeShowImages": true,
		"treeSortKey": true, "treeSortDesc": true,
	}
	for k := range m {
		if strings.Contains(strings.ToLower(k), "tree") && !treeKeys[k] {
			t.Errorf("ツリーについて想定外のキー %q がある（FR-030, NFR-042）", k)
		}
	}

	// 具体的に禁じられているキーは名指しでも見る。
	for _, ng := range []string{
		"x", "y", "positionX", "positionY", "windowX", "windowY",
		"zoom", "windowMaximized",
		"path", "file", "lastFile", "recent", "history", "treeRoot", "search",
		// UT-505 ケース 7: ツリーの展開の状態も保存しない（NFR-042）
		"expanded", "treeExpanded",
	} {
		if _, ok := m[ng]; ok {
			t.Errorf("保存してはならないキー %q がある（UI-111, NFR-042）", ng)
		}
	}

	// UT-505 ケース 6: 編集モードの状態を保存しない（UI-111, FR-140）。
	// 起動時は常に編集モードでなく、多重起動で後勝ちになる値にしない。
	// 表記の揺れで見落とさないよう、大文字小文字を区別せずに探す。
	for k := range m {
		if strings.EqualFold(k, "editMode") {
			t.Errorf("保存してはならないキー %q がある（UI-111, FR-140）", k)
		}
	}
}

// TestLoad_IgnoresForbiddenKeys は UT-505 ケース 5 を検証する。
//
// 位置・倍率・最大化状態を含む JSON を読み込んでも、構造体にフィールドが
// ないため無視される（UI-111, UI-115）。
func TestLoad_IgnoresForbiddenKeys(t *testing.T) {
	isolateTempDir(t)
	writeConfig(t, `{"theme":"dark","zoom":150,"windowMaximized":true,`+
		`"x":100,"y":200,"lastFile":"/secret/a.md"}`)

	c := Load()

	if c.Theme != "dark" {
		t.Errorf("Theme = %q, want dark（既知の項目は読める）", c.Theme)
	}

	// 読み込んだ設定を書き出しても、禁じた項目は現れない。
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, ng := range []string{
		`"x"`, `"y"`, "lastFile", "secret", "zoom", "windowMaximized",
	} {
		if strings.Contains(string(data), ng) {
			t.Errorf("書き出した設定に %q が含まれている: %s", ng, data)
		}
	}
}

// TestLoad_Fallback は設定が読めない場合の既定値へのフォールバックを検証する
// （UT-502。根拠: UI-113 / IMP-151）。
//
// **Load はエラーを返さない。** テンポラリディレクトリは OS のクリーンアップで
// 消えうるため、「設定がない」は異常ではなく通常の状態である。
func TestLoad_Fallback(t *testing.T) {
	tests := []struct {
		name    string
		content string // 空文字はファイルを作らないことを示す
		create  bool
	}{
		{"存在しない", "", false},
		{"空のファイル", "", true},
		{"壊れた JSON", "{", true},
		{"閉じていない配列", "[1,2", true},
		{"null", "null", true},
		{"JSON ではない", "not json at all", true},
		{"配列", "[1,2,3]", true},
		// 有効な項目を読んだ後に型が違う項目が来る。途中まで反映した値を
		// そのまま返す実装は、ここで落ちる。
		{"途中まで有効な JSON", `{"theme":"dark","outlineWidth":"abc"}`, true},
		{"数値", "42", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateTempDir(t)
			if tt.create {
				writeConfig(t, tt.content)
			}

			got := Load()
			if got != Default() {
				t.Errorf("Load() = %+v, want %+v", got, Default())
			}
			// UT-502 ケース 7: Default() のツリーのフィルター（FR-037 の既定。IMP-151）
			if !got.TreeShowDiagrams || got.TreeShowImages {
				t.Errorf("ツリーのフィルター = (%v, %v), want (true, false)", got.TreeShowDiagrams, got.TreeShowImages)
			}
			// UT-502 ケース 8: Default() の 4.116.0 の 6 項目（FR-028, FR-029, FR-123, FR-038 の既定。IMP-151）
			checkNewDefaults(t, got)
			checkGitHubViewOff(t, got) // UT-502 ケース 9
			checkStyleDefaults(t, got) // UT-502 ケース 10・11
		})
	}

	// UT-502 ケース 5: 読み取り権限がない（Linux。実行ユーザが root なら Skip。UT-035）
	t.Run("読み取り権限がない", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Windows では読み取り権限を落としたファイルを再現できない（UT-502 ケース 5）")
		}
		if os.Geteuid() == 0 {
			t.Skip("実行ユーザが root のため、権限を無視して読める（UT-502 ケース 5。UT-035）")
		}
		isolateTempDir(t)
		writeConfig(t, `{"theme":"dark"}`)
		path, err := Path()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
		if got := Load(); got != Default() {
			t.Errorf("Load() = %+v, want %+v", got, Default())
		}
	})

	// UT-502 ケース 6: ディレクトリが作成できない（テンポラリの場所に通常のファイルを置く）
	t.Run("ディレクトリが作成できない", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TMPDIR", file)
		t.Setenv("TMP", file)
		t.Setenv("TEMP", file)
		got := Load()
		if got != Default() {
			t.Errorf("Load() = %+v, want %+v", got, Default())
		}
		checkNewDefaults(t, got)   // UT-502 ケース 8
		checkGitHubViewOff(t, got) // UT-502 ケース 9
		checkStyleDefaults(t, got) // UT-502 ケース 10・11
	})
}

// checkNewDefaults は、4.116.0 の 6 項目が既定値であることを確かめる（UT-502 のケース 8、UT-503 のケース 7。
// FR-028, FR-029, FR-123, FR-038 の既定。IMP-151）。**値はリテラルで書く**——Default() と比べると、
// Default() が既定を入れ忘れても通る（UT-031）。
func checkNewDefaults(t *testing.T, c Config) {
	t.Helper()
	if c.LineNumbers || c.FrontMatter != "hidden" || c.PNGScale != 2 || c.PNGTransparent ||
		c.TreeSortKey != "name" || c.TreeSortDesc {
		t.Errorf("6 項目 = (lineNumbers %v, frontMatter %q, pngScale %d, pngTransparent %v, treeSortKey %q, treeSortDesc %v), "+
			"want (false, \"hidden\", 2, false, \"name\", false)",
			c.LineNumbers, c.FrontMatter, c.PNGScale, c.PNGTransparent, c.TreeSortKey, c.TreeSortDesc)
	}
}

// checkGitHubViewOff は、GitHub と同じ見た目が既定の「切」であることを確かめる（UT-502 のケース 9、UT-503 の
// ケース 9。FR-072 の既定。IMP-151。4.133.0）。
func checkGitHubViewOff(t *testing.T, c Config) {
	t.Helper()
	if c.GitHubView {
		t.Error("gitHubView = true, want false")
	}
}

// TestLoad_Partial は部分的な設定の読み込みを検証する
// （UT-503。根拠: UI-113 / IMP-151）。
func TestLoad_Partial(t *testing.T) {
	tests := []struct {
		name    string
		content string
		check   func(*testing.T, Config)
	}{
		{
			name:    "一部の項目だけ",
			content: `{"theme":"dark"}`,
			check: func(t *testing.T, c Config) {
				if c.Theme != "dark" {
					t.Errorf("Theme = %q, want dark", c.Theme)
				}
				if c.OutlineWidth != Default().OutlineWidth {
					t.Errorf("OutlineWidth = %d, want 既定値", c.OutlineWidth)
				}
				if c.WindowWidth != Default().WindowWidth {
					t.Errorf("WindowWidth = %d, want 既定値", c.WindowWidth)
				}
			},
		},
		{
			name:    "未知のキーを含む",
			content: `{"outlineWidth":300,"unknownKey":"x","another":123}`,
			check: func(t *testing.T, c Config) {
				if c.OutlineWidth != 300 {
					t.Errorf("OutlineWidth = %d, want 300（未知のキーは無視する）", c.OutlineWidth)
				}
			},
		},
		{
			name:    "型の違う値",
			content: `{"outlineWidth":"abc"}`,
			check: func(t *testing.T, c Config) {
				if c != Default() {
					t.Errorf("Load() = %+v, want 既定値 %+v", c, Default())
				}
			},
		},
		{
			// UT-503 ケース 4: 保存しない項目のキーが混ざっていても、
			// 無視したうえで他の項目を正しく読む（UI-111, UI-115）。
			name:    "保存しない項目のキーを含む",
			content: `{"zoom":150,"windowMaximized":true,"theme":"dark"}`,
			check: func(t *testing.T, c Config) {
				if c.Theme != "dark" {
					t.Errorf("Theme = %q, want dark（他の項目は読める）", c.Theme)
				}
				if c != withTheme(Default(), "dark") {
					t.Errorf("Load() = %+v, want テーマ以外は既定値", c)
				}
			},
		},
		{
			// 読み込みの経路でも Normalize が働くことを見る（UI-113）。
			name:    "範囲外の値は丸められる",
			content: `{"outlineWidth":-5,"theme":"blue"}`,
			check: func(t *testing.T, c Config) {
				if c.OutlineWidth != Default().OutlineWidth {
					t.Errorf("OutlineWidth = %d, want 既定値 %d", c.OutlineWidth, Default().OutlineWidth)
				}
				if c.Theme != Default().Theme {
					t.Errorf("Theme = %q, want 既定値 %q", c.Theme, Default().Theme)
				}
			},
		},
		{
			// UT-503 ケース 5: v1.1.0 の設定ファイル（ツリーのフィルターのキーが無い）
			name:    "v1.1.0 の設定ファイル",
			content: `{"theme":"dark","outlineVisible":true,"fileTreeVisible":true,"outlineWidth":240,"fileTreeWidth":260,"windowWidth":1280,"windowHeight":860,"editor":""}`,
			check: func(t *testing.T, c Config) {
				if !c.TreeShowDiagrams || c.TreeShowImages {
					t.Errorf("ツリーのフィルター = (%v, %v), want 既定の (true, false)", c.TreeShowDiagrams, c.TreeShowImages)
				}
				if c.Theme != "dark" || !c.FileTreeVisible {
					t.Errorf("Theme / FileTreeVisible = %q / %v, want 書いた値の dark / true", c.Theme, c.FileTreeVisible)
				}
			},
		},
		{
			// UT-503 ケース 7: v1.2.0-rc.4 の設定ファイル（4.116.0 の 6 項目のキーが無い。4.118.0）
			name:    "v1.2.0-rc.4 の設定ファイル",
			content: `{"theme":"dark","outlineVisible":true,"fileTreeVisible":true,"outlineWidth":240,"fileTreeWidth":300,"windowWidth":1280,"windowHeight":860,"editor":"","treeShowDiagrams":false,"treeShowImages":true}`,
			check: func(t *testing.T, c Config) {
				checkNewDefaults(t, c)
				if c.Theme != "dark" || !c.FileTreeVisible || c.FileTreeWidth != 300 || c.TreeShowDiagrams || !c.TreeShowImages {
					t.Errorf("他の項目 = (%q, %v, %d, %v, %v), want 書いた値の (dark, true, 300, false, true)",
						c.Theme, c.FileTreeVisible, c.FileTreeWidth, c.TreeShowDiagrams, c.TreeShowImages)
				}
			},
		},
		{
			// UT-503 ケース 8: 6 項目を既定と違う値で書いた（真偽値の真と、既定と違う文字列と数を既定へ戻さない）
			name:    "4.116.0 の 6 項目を書いた",
			content: `{"lineNumbers":true,"frontMatter":"source","pngScale":4,"pngTransparent":true,"treeSortKey":"modified","treeSortDesc":true}`,
			check: func(t *testing.T, c Config) {
				if !c.LineNumbers || c.FrontMatter != "source" || c.PNGScale != 4 || !c.PNGTransparent ||
					c.TreeSortKey != "modified" || !c.TreeSortDesc {
					t.Errorf("6 項目 = (%v, %q, %d, %v, %q, %v), want 書いた値の (true, \"source\", 4, true, \"modified\", true)",
						c.LineNumbers, c.FrontMatter, c.PNGScale, c.PNGTransparent, c.TreeSortKey, c.TreeSortDesc)
				}
			},
		},
		{
			// UT-503 ケース 9: v1.2.0-rc.5 の設定ファイル（gitHubView のキーが無い。FR-072。4.133.0）
			name: "v1.2.0-rc.5 の設定ファイル",
			content: `{"theme":"dark","outlineVisible":true,"fileTreeVisible":true,"outlineWidth":240,"fileTreeWidth":300,"windowWidth":1280,"windowHeight":860,"editor":"","treeShowDiagrams":true,"treeShowImages":false,` +
				`"lineNumbers":true,"frontMatter":"source","pngScale":3,"pngTransparent":false,"treeSortKey":"modified","treeSortDesc":true}`,
			check: func(t *testing.T, c Config) {
				checkGitHubViewOff(t, c)
				if c.Theme != "dark" || c.FrontMatter != "source" || !c.LineNumbers || c.PNGScale != 3 || c.TreeSortKey != "modified" || c.FileTreeWidth != 300 {
					t.Errorf("他の項目 = (%q, %q, %v, %d, %q, %d), want 書いた値の (dark, source, true, 3, modified, 300)",
						c.Theme, c.FrontMatter, c.LineNumbers, c.PNGScale, c.TreeSortKey, c.FileTreeWidth)
				}
			},
		},
		{
			// UT-503 ケース 10: GitHub view を入れていても、保存している Front Matter の見せ方は変えない
			// （表で見せるのは画面であり、設定ではない。FR-029, FR-072。4.133.0）
			name:    "gitHubView が true",
			content: `{"gitHubView":true,"frontMatter":"hidden"}`,
			check: func(t *testing.T, c Config) {
				if !c.GitHubView || c.FrontMatter != "hidden" {
					t.Errorf("gitHubView / frontMatter = %v / %q, want true / hidden", c.GitHubView, c.FrontMatter)
				}
			},
		},
		{
			// UT-503 ケース 11: v1.2.0-rc.6 の設定ファイル（4.169.0 の 6 項目のキーが無い。4.172.0）
			name: "v1.2.0-rc.6 の設定ファイル",
			content: `{"theme":"dark","outlineVisible":true,"fileTreeVisible":true,"outlineWidth":240,"fileTreeWidth":300,"windowWidth":1280,"windowHeight":860,"editor":"","treeShowDiagrams":true,"treeShowImages":false,` +
				`"lineNumbers":true,"frontMatter":"source","gitHubView":true,"pngScale":3,"pngTransparent":false,"treeSortKey":"modified","treeSortDesc":true}`,
			check: func(t *testing.T, c Config) {
				checkStyleDefaults(t, c)
				if c.Theme != "dark" || !c.GitHubView || c.FrontMatter != "source" || c.PNGScale != 3 || c.FileTreeWidth != 300 {
					t.Errorf("他の項目 = (%q, %v, %q, %d, %d), want 書いた値の (dark, true, source, 3, 300)",
						c.Theme, c.GitHubView, c.FrontMatter, c.PNGScale, c.FileTreeWidth)
				}
			},
		},
		{
			// UT-503 ケース 12: 6 項目を既定と違う値で書いた。**見た目が Default でなくても、色はそのまま残る**
			// （Default に戻したときの色。FR-073。4.172.0）
			name:    "4.169.0 の 6 項目を書いた",
			content: `{"mermaidTheme":"default","mermaidColor":"rose","plantumlTheme":"classic","plantumlColor":"amber","wavedromTheme":"mono","commentsVisible":true}`,
			check: func(t *testing.T, c Config) {
				if c.MermaidTheme != "default" || c.MermaidColor != "rose" || c.PlantUMLTheme != "classic" ||
					c.PlantUMLColor != "amber" || c.WaveDromTheme != "mono" || !c.CommentsVisible {
					t.Errorf("6 項目 = (%q, %q, %q, %q, %q, %v), want 書いた値の (default, rose, classic, amber, mono, true)",
						c.MermaidTheme, c.MermaidColor, c.PlantUMLTheme, c.PlantUMLColor, c.WaveDromTheme, c.CommentsVisible)
				}
			},
		},
		{
			// UT-503 ケース 13: v1.2.0-rc.8 の設定ファイル（commentGrayDone のキーが無い。FR-163。4.317.0）
			name:    "commentGrayDone の無い設定",
			content: `{"theme":"dark","commentsVisible":true}`,
			check: func(t *testing.T, c Config) {
				if !c.CommentGrayDone || c.Theme != "dark" || !c.CommentsVisible {
					t.Errorf("(CommentGrayDone, Theme, CommentsVisible) = (%v, %q, %v), want (true, dark, true)",
						c.CommentGrayDone, c.Theme, c.CommentsVisible)
				}
			},
		},
		{
			// UT-503 ケース 13: 切った設定（既定の真に戻さない）
			name:    "commentGrayDone が false",
			content: `{"commentGrayDone":false}`,
			check: func(t *testing.T, c Config) {
				if c.CommentGrayDone {
					t.Error("CommentGrayDone = true, want false")
				}
			},
		},
		{
			// UT-503 ケース 14: v1.2.0-rc.8 の設定ファイル（overlayButtons のキーが無い。FR-127。4.318.0）
			name:    "overlayButtons の無い設定",
			content: `{"theme":"dark","commentsVisible":true}`,
			check: func(t *testing.T, c Config) {
				if !c.OverlayButtons || c.Theme != "dark" || !c.CommentsVisible {
					t.Errorf("(OverlayButtons, Theme, CommentsVisible) = (%v, %q, %v), want (true, dark, true)",
						c.OverlayButtons, c.Theme, c.CommentsVisible)
				}
			},
		},
		{
			// UT-503 ケース 14: 消した設定（既定の真に戻さない）
			name:    "overlayButtons が false",
			content: `{"overlayButtons":false}`,
			check: func(t *testing.T, c Config) {
				if c.OverlayButtons {
					t.Error("OverlayButtons = true, want false")
				}
			},
		},
		{
			// UT-503 ケース 6: 図を隠した設定（既定の真に戻さない）
			name:    "treeShowDiagrams が false",
			content: `{"treeShowDiagrams":false}`,
			check: func(t *testing.T, c Config) {
				if c.TreeShowDiagrams || c.TreeShowImages {
					t.Errorf("ツリーのフィルター = (%v, %v), want (false, false)", c.TreeShowDiagrams, c.TreeShowImages)
				}
			},
		},
		{
			// UT-503 ケース 6: 画像を出す設定
			name:    "treeShowImages が true",
			content: `{"treeShowImages":true}`,
			check: func(t *testing.T, c Config) {
				if !c.TreeShowDiagrams || !c.TreeShowImages {
					t.Errorf("ツリーのフィルター = (%v, %v), want (true, true)", c.TreeShowDiagrams, c.TreeShowImages)
				}
			},
		},
		{
			name:    "false を明示した項目",
			content: `{"outlineVisible":false}`,
			check: func(t *testing.T, c Config) {
				if c.OutlineVisible {
					t.Error("OutlineVisible = true, want false（明示した false が既定値に戻っている）")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateTempDir(t)
			writeConfig(t, tt.content)

			tt.check(t, Load())
		})
	}
}

// TestNormalize は範囲外の値の丸めを検証する
// （UT-504。根拠: UI-113 / IMP-153）。
//
// **範囲外・ゼロ値・負値はすべて既定値へ置き換える。最小値へ切り詰めない。**
// 保存された値が範囲外になるのはファイルが壊れた場合であり、その値を元に
// 復元しようとするより既定値から始めるほうが確実である（IMP-153）。
func TestNormalize(t *testing.T) {
	d := Default()

	// エディタの検証用（UT-504 ケース 12〜13）。**存在するものと、しない
	// ものを両方用意する。** Normalize は存在を見ないことが規定であり
	// （IMP-153）、後から存在確認を足すとケース 12 で落ちる。
	dir := t.TempDir()
	absentEditor := filepath.Join(dir, "no-such-editor"+exeSuffix())
	existingEditor := filepath.Join(dir, "editor"+exeSuffix())
	if err := os.WriteFile(existingEditor, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []normalizeCase{
		// 真偽値は範囲の概念を持たないため Normalize の対象外である。
		// ゼロ値の false を既定値の true へ戻すと、利用者が閉じた
		// アウトラインが毎回開いてしまう（UT-503 の「false を明示した項目」）。
		{"ゼロ値の構造体", Config{}, zeroNormalized()},

		// UT-504 ケース 1〜3: アウトライン幅
		{"アウトライン幅が負", withOutlineWidth(d, -10), d},
		{"アウトライン幅が下限未満", withOutlineWidth(d, MinPaneWidth-1), d},
		{"アウトライン幅が下限ちょうど", withOutlineWidth(d, MinPaneWidth), withOutlineWidth(d, MinPaneWidth)},

		// UT-504 ケース 4: ツリー幅
		{"ツリー幅が 0", withFileTreeWidth(d, 0), d},
		{"ツリー幅が下限未満", withFileTreeWidth(d, MinPaneWidth-1), d},
		{"ツリー幅が下限ちょうど", withFileTreeWidth(d, MinPaneWidth), withFileTreeWidth(d, MinPaneWidth)},

		// UT-504 ケース 5〜7: ウィンドウサイズ
		//
		// **1 以上で最小より小さい値は、最小に合わせる**（4.187.0。それまでは既定値へ戻していた。BUG-119）。Linux で最小まで
		// 縮めて閉じると保存される値であり、壊れた値ではない。期待はリテラルで書く（UT-031）。
		{"ウィンドウ幅が下限未満", withWindowSize(d, 639, 860), withWindowSize(d, 640, 860)},
		{"ウィンドウ幅が下限ちょうど", withWindowSize(d, MinWindowW, d.WindowHeight), withWindowSize(d, MinWindowW, d.WindowHeight)},
		{"ウィンドウ高さが下限未満", withWindowSize(d, 1280, 479), withWindowSize(d, 1280, 480)},
		{"ウィンドウ高さが下限ちょうど", withWindowSize(d, d.WindowWidth, MinWindowH), withWindowSize(d, d.WindowWidth, MinWindowH)},

		// UT-504 ケース 27〜29: 0 以下は壊れた値なので既定値。幅と高さは別々に見る（4.187.0）
		{"ウィンドウ幅が 1", withWindowSize(d, 1, 860), withWindowSize(d, 640, 860)},
		{"ウィンドウ幅が 0", withWindowSize(d, 0, 860), withWindowSize(d, 1280, 860)},
		{"ウィンドウ幅が -1", withWindowSize(d, -1, 860), withWindowSize(d, 1280, 860)},
		{"ウィンドウ高さが 1", withWindowSize(d, 1280, 1), withWindowSize(d, 1280, 480)},
		{"ウィンドウ高さが 0", withWindowSize(d, 1280, 0), withWindowSize(d, 1280, 860)},
		{"ウィンドウ高さが -1", withWindowSize(d, 1280, -1), withWindowSize(d, 1280, 860)},
		{"BUG-119 で保存されていた値", withWindowSize(d, 588, 391), withWindowSize(d, 640, 480)},
		{"幅だけが小さい", withWindowSize(d, 588, 900), withWindowSize(d, 640, 900)},
		{"高さだけが小さい", withWindowSize(d, 1000, 391), withWindowSize(d, 1000, 480)},

		// UT-504 ケース 8: テーマ
		{"未知のテーマ", withTheme(d, "blue"), d},
		{"テーマが light", withTheme(d, "light"), withTheme(d, "light")},
		{"テーマが dark", withTheme(d, "dark"), withTheme(d, "dark")},
		{"テーマが大文字", withTheme(d, "Dark"), d},

		// 上限のない項目は大きくてもそのまま（ペイン幅の上限は実行時の
		// ウィンドウ幅に依存するため、フロントエンド側で制限する。IMP-153）
		{"アウトライン幅が非常に大きい", withOutlineWidth(d, 100000), withOutlineWidth(d, 100000)},

		// UT-504 ケース 9〜11: エディタが絶対パスでない（UI-116, NFR-035 の 5）
		//
		// **設定ファイルが書き換えられた場合に、$PATH や作業ディレクトリの
		// 内容によって起動されるプログラムが変わることを防ぐ。** 設定に
		// 実行に繋がる値が入るのは Editor が初めてであり、ここが最後の砦になる。
		{"エディタが実行ファイル名だけ", withEditor(d, "notepad.exe"), d},
		{"エディタが相対パス", withEditor(d, "./editor"), d},
		{"エディタがコマンド名", withEditor(d, "vim"), d},
		{"エディタが空文字", withEditor(d, ""), d},

		// UT-504 ケース 12〜13: 絶対パスならそのまま残す
		//
		// **存在するかどうかはここでは見ない**（IMP-153）。設定を読むのは
		// 起動時の 1 回だけであり、その後にアンインストールされうる。存在の
		// 確認は起動の直前に行う（IMP-171）。
		{"エディタが絶対パス（存在しない）", withEditor(d, absentEditor), withEditor(d, absentEditor)},
		{"エディタが絶対パス（存在する）", withEditor(d, existingEditor), withEditor(d, existingEditor)},

		// UT-504 ケース 14: 既定が真の真偽値が偽のまま残る（真偽値は丸めの対象にしない。IMP-153）。
		// 落とすと、図を隠した利用者のツリーに、起動のたびに図が戻る（FR-037）。
		{"TreeShowDiagrams が false", withTreeShowDiagrams(d, false), withTreeShowDiagrams(d, false)},

		// UT-504 ケース 15〜21: 4.116.0 の 6 項目（FR-028, FR-029, FR-038, FR-123。IMP-153。4.118.0）。
		// 期待の既定値はリテラルで書く（Default() と比べると、既定を入れ忘れても通る。UT-031）。
		{"FrontMatter が一覧に無い", with(d, func(c *Config) { c.FrontMatter = "bogus" }), with(d, func(c *Config) { c.FrontMatter = "hidden" })},
		{"FrontMatter が空文字", with(d, func(c *Config) { c.FrontMatter = "" }), with(d, func(c *Config) { c.FrontMatter = "hidden" })},
		{"FrontMatter が table", with(d, func(c *Config) { c.FrontMatter = "table" }), with(d, func(c *Config) { c.FrontMatter = "table" })},
		{"FrontMatter が source", with(d, func(c *Config) { c.FrontMatter = "source" }), with(d, func(c *Config) { c.FrontMatter = "source" })},
		{"TreeSortKey が一覧に無い", with(d, func(c *Config) { c.TreeSortKey = "size" }), with(d, func(c *Config) { c.TreeSortKey = "name" })},
		{"TreeSortKey が空文字", with(d, func(c *Config) { c.TreeSortKey = "" }), with(d, func(c *Config) { c.TreeSortKey = "name" })},
		{"TreeSortKey が created", with(d, func(c *Config) { c.TreeSortKey = "created" }), with(d, func(c *Config) { c.TreeSortKey = "created" })},
		{"TreeSortKey が modified", with(d, func(c *Config) { c.TreeSortKey = "modified" }), with(d, func(c *Config) { c.TreeSortKey = "modified" })},
		// 最寄りの 1 や 4 へ切り詰めない（IMP-153）
		{"PNGScale が 0", with(d, func(c *Config) { c.PNGScale = 0 }), with(d, func(c *Config) { c.PNGScale = 2 })},
		{"PNGScale が 5", with(d, func(c *Config) { c.PNGScale = 5 }), with(d, func(c *Config) { c.PNGScale = 2 })},
		{"PNGScale が -1", with(d, func(c *Config) { c.PNGScale = -1 }), with(d, func(c *Config) { c.PNGScale = 2 })},
		{"PNGScale が下限ちょうど", with(d, func(c *Config) { c.PNGScale = 1 }), with(d, func(c *Config) { c.PNGScale = 1 })},
		{"PNGScale が上限ちょうど", with(d, func(c *Config) { c.PNGScale = 4 }), with(d, func(c *Config) { c.PNGScale = 4 })},
		// 真偽値は丸めない（ケース 14 と同じ）
		{"LineNumbers が true", with(d, func(c *Config) { c.LineNumbers = true }), with(d, func(c *Config) { c.LineNumbers = true })},
		{"PNGTransparent が true", with(d, func(c *Config) { c.PNGTransparent = true }), with(d, func(c *Config) { c.PNGTransparent = true })},
		{"TreeSortDesc が true", with(d, func(c *Config) { c.TreeSortDesc = true }), with(d, func(c *Config) { c.TreeSortDesc = true })},
		{"GitHubView が true", with(d, func(c *Config) { c.GitHubView = true }), with(d, func(c *Config) { c.GitHubView = true })},                   // 4.133.0
		{"CommentsVisible が true", with(d, func(c *Config) { c.CommentsVisible = true }), with(d, func(c *Config) { c.CommentsVisible = true })},    // 4.172.0
		{"CommentGrayDone が false", with(d, func(c *Config) { c.CommentGrayDone = false }), with(d, func(c *Config) { c.CommentGrayDone = false })}, // 4.317.0
		{"OverlayButtons が false", with(d, func(c *Config) { c.OverlayButtons = false }), with(d, func(c *Config) { c.OverlayButtons = false })},    // 4.318.0
	}
	tests = append(tests, styleCases(d)...) // ケース 22〜26

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.in
			got.Normalize()

			if got != tt.want {
				t.Errorf("Normalize() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// zeroNormalized はゼロ値の Config を Normalize した結果を返す。
//
// 数値と文字列は既定値へ戻るが、真偽値はゼロ値のまま残る。
func zeroNormalized() Config {
	c := Default()
	c.OutlineVisible = false
	c.TreeShowDiagrams = false // 既定が真の真偽値もゼロ値のまま残る（UT-504 ケース 14）
	c.CommentGrayDone = false  // 同じ（4.317.0）
	c.OverlayButtons = false   // 同じ（4.318.0）
	return c
}

func withTreeShowDiagrams(c Config, v bool) Config { c.TreeShowDiagrams = v; return c }

// with は c の写しに set を当てて返す（UT-504 のケース 15〜21）。
func with(c Config, set func(*Config)) Config { set(&c); return c }

func withTheme(c Config, v string) Config  { c.Theme = v; return c }
func withEditor(c Config, v string) Config { c.Editor = v; return c }

// exeSuffix は実行ファイルの拡張子を返す。
func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}
func withOutlineWidth(c Config, v int) Config  { c.OutlineWidth = v; return c }
func withFileTreeWidth(c Config, v int) Config { c.FileTreeWidth = v; return c }
func withWindowSize(c Config, w, h int) Config { c.WindowWidth, c.WindowHeight = w, h; return c }

// TestSave は保存と読み戻しを検証する（UT-506。根拠: UI-112 / IMP-151）。
func TestSave(t *testing.T) {
	t.Run("保存した内容を読み戻せる", func(t *testing.T) {
		isolateTempDir(t)

		want := Default()
		want.Theme = "dark"
		want.OutlineWidth = 300
		want.FileTreeVisible = true

		if err := Save(want); err != nil {
			t.Fatalf("Save がエラーを返した: %v", err)
		}
		if got := Load(); got != want {
			t.Errorf("Load() = %+v, want %+v", got, want)
		}
	})

	t.Run("上書き保存で置き換わる", func(t *testing.T) {
		isolateTempDir(t)

		first := Default()
		first.OutlineWidth = 300
		if err := Save(first); err != nil {
			t.Fatal(err)
		}

		second := Default()
		second.OutlineWidth = 400
		if err := Save(second); err != nil {
			t.Fatal(err)
		}

		if got := Load(); got.OutlineWidth != 400 {
			t.Errorf("OutlineWidth = %d, want 400", got.OutlineWidth)
		}
	})

	t.Run("一時ファイルを残さない", func(t *testing.T) {
		isolateTempDir(t)

		for range 100 {
			if err := Save(Default()); err != nil {
				t.Fatalf("Save がエラーを返した: %v", err)
			}
		}

		dir, err := Dir()
		if err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}

		if len(entries) != 1 || entries[0].Name() != fileName {
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			t.Errorf("設定ディレクトリの中身 = %v, want [%s] のみ", names, fileName)
		}
	})

	t.Run("保存に失敗しても一時ファイルを残さない", func(t *testing.T) {
		// 置き換え先と同じ名前のディレクトリを作り、Rename を失敗させる。
		isolateTempDir(t)

		dir, err := Dir()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, fileName), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := Save(Default()); err == nil {
			t.Error("Save がエラーを返さない")
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 {
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			t.Errorf("設定ディレクトリの中身 = %v, want 一時ファイルなし", names)
		}
	})

	t.Run("人が読める整形で保存する", func(t *testing.T) {
		isolateTempDir(t)

		if err := Save(Default()); err != nil {
			t.Fatal(err)
		}

		path, err := Path()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), "\n  \"theme\"") {
			t.Errorf("整形されていない（UI-112）: %s", data)
		}
	})
}

// TestDir は保存先の解決を検証する（UT-501。根拠: UI-112, NFR-033 / IMP-152）。
func TestDir(t *testing.T) {
	t.Run("テンポラリディレクトリの下に作る", func(t *testing.T) {
		root := isolateTempDir(t)

		dir, err := Dir()
		if err != nil {
			t.Fatalf("Dir がエラーを返した: %v", err)
		}
		if filepath.Dir(dir) != root {
			t.Errorf("Dir() = %q, want %q の直下", dir, root)
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Errorf("ディレクトリが作られていない: %v", err)
		}
	})

	t.Run("Path はディレクトリと config.json をつなぐ", func(t *testing.T) {
		isolateTempDir(t)

		dir, err := Dir()
		if err != nil {
			t.Fatal(err)
		}
		path, err := Path()
		if err != nil {
			t.Fatal(err)
		}
		if path != filepath.Join(dir, "config.json") {
			t.Errorf("Path() = %q, want %q", path, filepath.Join(dir, "config.json"))
		}
	})

	// UT-501 ケース 6: 利用者の設定領域を使わない
	//
	// 環境変数を差し替えず、実際の保存先を見る。dirPath は作成しない。
	// Windows のテンポラリは AppData\Local\Temp の下にあるため、
	// 「appdata を含まない」では判定できない。os.UserConfigDir()
	//（Windows: AppData\Roaming、Linux: ~/.config）の下にないことを見る。
	t.Run("利用者の設定領域を使わない", func(t *testing.T) {
		got := dirPath()

		if cfgDir, err := os.UserConfigDir(); err == nil {
			if strings.HasPrefix(got, cfgDir) {
				t.Errorf("保存先 %q が利用者の設定領域 %q の下にある（NFR-033）", got, cfgDir)
			}
		}

		lower := strings.ToLower(filepath.ToSlash(got))
		for _, ng := range []string{"roaming", "/.config/", "application data"} {
			if strings.Contains(lower, ng) {
				t.Errorf("保存先 %q に %q が含まれる（NFR-033）", got, ng)
			}
		}
	})
}

// TestDirName は OS ごとのディレクトリ名を検証する（UT-501。根拠: UI-112）。
func TestDirName(t *testing.T) {
	name := dirName()

	if runtime.GOOS == "windows" {
		// %TEMP% は利用者ごとに分かれているため、名前に利用者を含めない。
		if name != "MarkView" {
			t.Errorf("dirName() = %q, want MarkView", name)
		}
		return
	}

	// /tmp は共有されるため、利用者 ID を含める（UI-112）。
	want := "MarkView-" + strconv.Itoa(os.Getuid())
	if name != want {
		t.Errorf("dirName() = %q, want %q", name, want)
	}
}

// TestDirPath_DefaultTempRoot は TMPDIR 未設定時の保存先を検証する
// （UT-501 ケース 2）。
//
// 実際に作成すると /tmp にディレクトリが残るため、パスの組み立てだけを見る。
func TestDirPath_DefaultTempRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("TMPDIR は Linux / macOS の変数（UT-501 ケース 2）")
	}

	t.Setenv("TMPDIR", "")

	if got := dirPath(); !strings.HasPrefix(got, "/tmp/MarkView-") {
		t.Errorf("dirPath() = %q, want /tmp/MarkView-<uid>", got)
	}
}

// TestDir_Permissions はパーミッションを検証する（UT-501 ケース 4・5）。
//
// Windows のパーミッションビットは実質的に無視されるため、Linux でのみ確認する。
func TestDir_Permissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows ではパーミッションビットが働かない（UT-501 ケース 4・5）")
	}

	isolateTempDir(t)

	if err := Save(Default()); err != nil {
		t.Fatalf("Save がエラーを返した: %v", err)
	}

	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("ディレクトリのパーミッション = %o, want 700（UI-112）", perm)
	}

	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	finfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := finfo.Mode().Perm(); perm != 0o600 {
		t.Errorf("ファイルのパーミッション = %o, want 600（UI-112）", perm)
	}
}
