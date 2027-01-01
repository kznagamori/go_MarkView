// Package config は設定の読み書きを担う（IMP-150 系）。
//
// 依存を持たない。設定はテンポラリディレクトリにのみ置き、%APPDATA% や
// ~/.config、レジストリには書かない（UI-112, NFR-033）。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// 値の範囲（IMP-153）。
//
// **倍率の範囲と刻みはここに置かない。** 倍率は保存されず（UI-111）Normalize の
// 対象にならない。範囲と刻みは操作の上限・下限としてフロントエンドだけが持つ
// （IMP-242, FR-081）。
const (
	MinPaneWidth = 160 // UI-030, UI-040
	MinWindowW   = 640 // UI-011
	MinWindowH   = 480
)

// Config は保存する設定（IMP-150, UI-110）。
//
// **次のフィールドを定義しない。** 構造体に存在しなければ、保存も復元も
// 起こり得ない（UI-111）。
//
//   - ウィンドウ位置（X, Y）……モニタ構成が変わったときにウィンドウが画面外へ
//     配置される事故を、構造として防ぐ
//   - 表示倍率（Zoom）……セッション内の値であり、フロントエンドだけが持つ
//     （UI-115, IMP-242）
//   - 最大化状態（WindowMaximized）……起動時は常に通常状態（UI-115）
//
// 倍率と最大化状態を外したのは多重起動のためである（UI-115）。設定ファイルは
// 全インスタンスで共有され、保存は項目ごとの後勝ちになる（そのインスタンスが変えた
// 項目だけを書く。SaveChanges。4.97.0）。ウィンドウごとに変えて使う値を保存すると、
// 最後に変えたウィンドウの状態が以後すべてのウィンドウの初期値になってしまう。
//
// 同じ理由で、表示していたファイルのパス・ツリールート・履歴・検索語も持たない
// （NFR-042）。
//
// Editor だけ性格が異なる。**他の項目は「表示の快適性に関わる値」だが、
// これは「起動されるプログラム」である**（NFR-035）。絶対パス以外を保持
// しないことを Normalize で保証する（IMP-153, UI-116）。
type Config struct {
	Theme           string `json:"theme"` // "light" | "dark" | ""（OS 追従）
	OutlineVisible  bool   `json:"outlineVisible"`
	FileTreeVisible bool   `json:"fileTreeVisible"`
	OutlineWidth    int    `json:"outlineWidth"`
	FileTreeWidth   int    `json:"fileTreeWidth"`
	WindowWidth     int    `json:"windowWidth"`
	WindowHeight    int    `json:"windowHeight"`
	Editor          string `json:"editor"` // 実行ファイルの絶対パス（UI-116）

	// ツリーのフィルター（FR-037, UI-110。IMP-150。4.75.0）。種類ごとの表示・非表示。
	// Markdown は常に表示するため項目を持たない。**ツリーについて保存するのは、ペインの表示と幅と、
	// この 2 つだけ**であり、パスでも閲覧の痕跡でもない（NFR-042）。
	//
	// v1.1.0 までの設定ファイルにはこの 2 つが無く、Default() を初期値として読むため既定値で始まる
	// （IMP-151, UI-113）。**真偽値なので Normalize の対象にしない**（IMP-153。ゼロ値と「利用者が
	// 非表示を選んだ状態」を区別できない）。
	TreeShowDiagrams bool `json:"treeShowDiagrams"` // 既定 true
	TreeShowImages   bool `json:"treeShowImages"`   // 既定 false

	// 4.116.0 の 6 項目。`v1.2.0-rc.4` までの設定ファイルには無く、Default() を初期値として読むため
	// 既定値で始まる（IMP-151, UI-113）。真偽値の 3 つは Normalize の対象にしない（IMP-153）。

	// 行番号と Front Matter の見せ方（FR-028, FR-029。IMP-150。4.116.0）
	LineNumbers bool   `json:"lineNumbers"` // 既定 false
	FrontMatter string `json:"frontMatter"` // "hidden" | "table" | "source"。既定 "hidden"

	// GitHub と同じ見た目（FR-072。IMP-150。4.131.0）。FrontMatter は、この値で変えない。
	// `v1.2.0-rc.5` までの設定ファイルには無く、既定値で始まる。真偽値なので Normalize の対象にしない
	// （IMP-151, IMP-153）。
	GitHubView bool `json:"gitHubView"` // 既定 false

	// 図の PNG 保存（FR-123。4.116.0）。色（Light / Dark）・保存した場所・ファイル名は持たない
	// （UI-111, NFR-042）
	PNGScale       int  `json:"pngScale"`       // 1〜4。既定 2
	PNGTransparent bool `json:"pngTransparent"` // 既定 false（Fill）

	// ツリーの並び順（FR-038。4.116.0）。ツリールートごとに持たない（NFR-042）
	TreeSortKey  string `json:"treeSortKey"`  // "name" | "created" | "modified"。既定 "name"
	TreeSortDesc bool   `json:"treeSortDesc"` // 既定 false（昇順）

	// 4.169.0 の 6 項目。`v1.2.0-rc.6` までの設定ファイルには無く、Default() を初期値として読むため既定値で始まる
	// （IMP-151, UI-113）。

	// 図の見た目（FR-073。IMP-150）。色は、見た目が "default" のときだけ使う（ほかでも値は残す）
	MermaidTheme  string `json:"mermaidTheme"`  // "default" | "mono" | "classic" | "github"。既定 "default"
	MermaidColor  string `json:"mermaidColor"`  // "" | "indigo" | "emerald" | "rose" | "amber" | "midnight"。既定 ""
	PlantUMLTheme string `json:"plantumlTheme"` // "default" | "mono" | "classic"。既定 "default"
	PlantUMLColor string `json:"plantumlColor"` // MermaidColor と同じ値。既定 ""
	WaveDromTheme string `json:"wavedromTheme"` // "default" | "mono"。既定 "default"

	// コメントペインを出すか（FR-160。IMP-150）。コメントの内容は持たない（文書の中にある）
	CommentsVisible bool `json:"commentsVisible"` // 既定 false

	// コメントを Done にしたら灰に変えるか（FR-163。IMP-150。4.317.0）。変えるのは画面で、Go 側は保存するだけ
	CommentGrayDone bool `json:"commentGrayDone"` // 既定 true

	// 本文に重ねるボタンを出すか（FR-127。IMP-150。4.318.0）。隠すのは画面で、Go 側は保存するだけ
	OverlayButtons bool `json:"overlayButtons"` // 既定 true
}

// Default は UI-110 の既定値を返す（IMP-151）。
//
// Theme は空文字とし、OS のテーマ設定に追従させる判断は呼び出し側が行う
// （FR-071）。ここで light に倒すと、OS が Dark の環境でも Light で起動する。
func Default() Config {
	return Config{
		Theme:           "",
		OutlineVisible:  true,
		FileTreeVisible: false,
		OutlineWidth:    240,
		FileTreeWidth:   260,
		WindowWidth:     1280,
		WindowHeight:    860,
		Editor:          "", // 未選択。押したときに選択ウィンドウで選ぶ（UI-103）

		// ツリーのフィルター（FR-037）。図は表示し、画像は表示しない
		TreeShowDiagrams: true,
		TreeShowImages:   false,

		// 行番号は出さず、Front Matter は隠す（FR-028, FR-029）
		LineNumbers: false,
		FrontMatter: "hidden",

		// 図の PNG は 2 倍で背景を塗る（FR-123）
		PNGScale:       2,
		PNGTransparent: false,

		// ツリーは名前の昇順（FR-038）。値は filetree.SortName と同じ文字列（IMP-137）。config は
		// filetree を参照できない（IMP-012）ため、文字列で書く
		TreeSortKey:  "name",
		TreeSortDesc: false,

		// 図は、Mermaid・PlantUML・WaveDrom の既定の見た目のまま、色も選ばない（FR-073）。コメントペインは出さない（FR-160）
		MermaidTheme:    "default",
		MermaidColor:    "",
		PlantUMLTheme:   "default",
		PlantUMLColor:   "",
		WaveDromTheme:   "default",
		CommentsVisible: false,

		// コメントを Done にしたら、灰に変える（FR-163）
		CommentGrayDone: true,

		// 本文に重ねるボタンは出す（FR-127）
		OverlayButtons: true,
	}
}

// Load は設定を読み込む（IMP-151, UI-113）。
//
// **エラーを返さない。** ファイルがない・壊れている・読めない場合は Default()
// を返す。テンポラリディレクトリは OS のクリーンアップで消えうるため、
// 「設定がない」は異常ではなく通常の状態である。
//
// 読み方は Read と同じ（Default() を初期値とした構造体へ読み込み、JSON に現れない
// 項目には既定値が残る。壊れていたら途中まで書き込まれている可能性があるため、
// 丸ごと捨てる）。
func Load() Config {
	c, err := Read()
	if err != nil {
		return Default()
	}
	return c
}

// Save は設定を保存する（IMP-151, UI-112）。
//
// 失敗しても動作は継続させるため、呼び出し側はエラーを無視してよい（UI-113）。
// 同一ディレクトリの一時ファイルへ書いてから Rename で置き換えるため、
// 途中で失敗しても壊れた設定ファイルが残らない。
func Save(c Config) error {
	dir, err := Dir()
	if err != nil {
		return err
	}

	// 人が読める整形で出力する（UI-112）。
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot encode the configuration: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, "config-*.json")
	if err != nil {
		return fmt.Errorf("cannot create a temporary file: %w", err)
	}
	// 置き換えに成功した後は存在しないため、この Remove は何もしない。
	// 途中で失敗した場合に一時ファイルを残さないためのもの（UT-506）。
	defer func() { _ = os.Remove(tmp.Name()) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot write the configuration: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cannot close the temporary file: %w", err)
	}

	if err := os.Rename(tmp.Name(), filepath.Join(dir, fileName)); err != nil {
		return fmt.Errorf("cannot replace the configuration: %w", err)
	}
	return nil
}

// 図の見た目と色の値（FR-073。IMP-153。4.169.0）。**許す見た目は図の種類ごとに違う**——github は Mermaid だけ、classic は
// WaveDrom に無い。1 つの一覧で 3 つを見ると、画面に無い組み合わせが保存値から入り込む。
var (
	mermaidThemes  = []string{"default", "mono", "classic", "github"}
	plantumlThemes = []string{"default", "mono", "classic"}
	wavedromThemes = []string{"default", "mono"}

	// diagramColors は Mermaid と PlantUML に共通の色。空文字は「色を選ばない」
	diagramColors = []string{"", "indigo", "emerald", "rose", "amber", "midnight"}
)

// windowSide は、保存されたウィンドウの幅か高さを丸める（IMP-153, UI-113。4.186.0。BUG-119）。
//
// **1 以上で最小より小さい値は、最小に合わせる**（壊れた値ではない）。GTK は、影とタイトルバーまで最小の大きさに
// 数えるため、Linux で最小まで縮めて閉じると 588 × 391 が保存される。既定値へ戻すと、次の起動で 1280 × 860 になる。
func windowSide(saved, minimum, fallback int) int {
	if saved <= 0 {
		return fallback
	}
	return max(saved, minimum)
}

// Normalize は範囲外の値を既定値へ丸める（IMP-153, UI-113）。
//
// **範囲外・ゼロ値・負値はすべて既定値へ置き換える。** 最小値へ切り詰めない。
// 保存された値が範囲外になるのはファイルが壊れた場合であり、その値を元に
// 復元しようとするより、既定値から始めるほうが確実である。**例外はウィンドウの大きさだけ**（windowSide）。
func (c *Config) Normalize() {
	d := Default()

	if c.Theme != "light" && c.Theme != "dark" {
		c.Theme = d.Theme
	}
	if c.OutlineWidth < MinPaneWidth {
		c.OutlineWidth = d.OutlineWidth
	}
	if c.FileTreeWidth < MinPaneWidth {
		c.FileTreeWidth = d.FileTreeWidth
	}
	c.WindowWidth = windowSide(c.WindowWidth, MinWindowW, d.WindowWidth)
	c.WindowHeight = windowSide(c.WindowHeight, MinWindowH, d.WindowHeight)

	// 4.116.0 の項目（IMP-153）。一覧に無い文字列と範囲外の倍率は既定値へ戻す。
	// **倍率を最寄りの 1 や 4 へ切り詰めない**（上と同じ理由）。
	switch c.FrontMatter {
	case "hidden", "table", "source":
	default:
		c.FrontMatter = d.FrontMatter
	}
	switch c.TreeSortKey {
	case "name", "created", "modified":
	default:
		c.TreeSortKey = d.TreeSortKey
	}
	if c.PNGScale < 1 || c.PNGScale > 4 {
		c.PNGScale = d.PNGScale
	}

	// 4.169.0 の項目（FR-073, IMP-153）。**見た目が default でないときも、色の値は消さない**——見た目を default に戻したときに、
	// 前に選んだ色で出すためである。
	for _, item := range []struct {
		value    *string
		allowed  []string
		fallback string
	}{
		{&c.MermaidTheme, mermaidThemes, d.MermaidTheme},
		{&c.MermaidColor, diagramColors, d.MermaidColor},
		{&c.PlantUMLTheme, plantumlThemes, d.PlantUMLTheme},
		{&c.PlantUMLColor, diagramColors, d.PlantUMLColor},
		{&c.WaveDromTheme, wavedromThemes, d.WaveDromTheme},
	} {
		if !slices.Contains(item.allowed, *item.value) {
			*item.value = item.fallback
		}
	}

	// Editor だけは「起動されるプログラム」であり、丸める理由が他と異なる
	// （NFR-035）。**絶対パスでなければ空にする**（IMP-153, UI-116）。
	// 相対パスやコマンド名を残すと、$PATH や作業ディレクトリの内容で起動対象が
	// 変わる。設定ファイルは書き換えられうるため、ここが最後の砦になる。
	//
	// **存在するかどうかはここでは見ない。** 設定を当てるために読むのは起動時の 1 回だけで
	// あり（UI-115）、その後にアンインストールされうる。存在の確認は起動の
	// 直前に行う（IMP-171）。ここで消すと、一時的に外していただけの利用者の
	// 選択が黙って失われる。
	//
	// Windows の `\dir\file.exe` のようなドライブ相対パスも IsAbs は偽を返す。
	// カレントドライブで起動対象が変わるため、それでよい。
	if !filepath.IsAbs(c.Editor) {
		c.Editor = d.Editor
	}
}
