package desktop

import (
	"github.com/kznagamori/go_MarkView/internal/config"
	"github.com/kznagamori/go_MarkView/internal/mdfile"
)

// 本ファイルは、起動直後の状態と設定の境界の型を定める（IMP-303）。
// dto.go が 400 行の目安（IMP-011）を超えるため分けた。履歴の型（HistoryDTO）は dto_tree.go にある。

// ConfigDTO はフロントエンドへ渡す設定（IMP-303）。
//
// **表示倍率を含めない。** 倍率は保存しない（UI-111, UI-115）ため、往路では
// 渡すものがなく、復路でも Go 側に受け取る先がない（IMP-150）。倍率は
// フロントエンドの state だけが持つ（IMP-210, IMP-242）。
//
// **ウィンドウの大きさも含めない。** 保存の直前に Wails のランタイムから
// 直接読み出す（IMP-194）。最大化状態はそもそも保存しない（UI-111）。
//
// **ツリーのフィルター（TreeShowDiagrams / TreeShowImages）は往路も復路も同じ意味である**
// （FR-037。IMP-303）。Go 側は UpdateConfig で受け取った値をすぐに App.cfg に写し、以後の
// ReadDir とツリーの操作の検査がその値で絞る（IMP-134, IMP-196）。
//
// **v1.2.0 の追加要望の 6 つ（行番号・Front Matter の見せ方・PNG 保存の倍率と背景・ツリーの並び順。
// UI-110。4.116.0）と GitHub view（FR-072。4.131.0）も、往路と復路で同じ意味である**（IMP-303）。テーマと違い
// 「このウィンドウで選んだか」を区別しない——起動したときの値をそのまま送り返しても、config.SaveChanges は
// 変えていない項目を書かない（UI-115, IMP-151）。**行番号と Front Matter の見せ方と GitHub view は Go 側の変換を
// 変えない**（目印と器は常に出す。IMP-302）ため、Go 側は保存するだけである。並び順は ReadDir が App.cfg から
// 読む（引数で受け取らない。IMP-196）。
//
// **v1.2.0-rc.7 の追加要望の 6 つ（図の見た目の 5 つと CommentsVisible。4.169.0）も同じ意味である。** 図の見た目は、描く
// 設定を画面が組み立てる（IMP-235, IMP-236）ので、Go 側は保存するだけである。CommentsVisible は、コメントの書き込みを
// 受け付けるかの判断にも使う（IMP-109 の CanComment）。**CommentGrayDone（FR-163。4.317.0）も同じ意味で、Go 側は保存するだけ
// である**——Done の後の色を決めるのは画面（IMP-282）。**OverlayButtons（FR-127。4.318.0）も同じ**——隠すのは画面（IMP-274）。
type ConfigDTO struct {
	Theme           string `json:"theme"` // "light" | "dark"（解決済み。FR-071）
	OutlineVisible  bool   `json:"outlineVisible"`
	FileTreeVisible bool   `json:"fileTreeVisible"`
	OutlineWidth    int    `json:"outlineWidth"`
	FileTreeWidth   int    `json:"fileTreeWidth"`

	TreeShowDiagrams bool `json:"treeShowDiagrams"` // ツリーのフィルター（FR-037）
	TreeShowImages   bool `json:"treeShowImages"`

	// v1.2.0 の追加要望（4.116.0）。
	LineNumbers    bool   `json:"lineNumbers"`    // 行番号を出すか（FR-028）
	FrontMatter    string `json:"frontMatter"`    // "hidden" | "table" | "source"（FR-029）
	PNGScale       int    `json:"pngScale"`       // 図の PNG 保存の倍率 1〜4（FR-123）
	PNGTransparent bool   `json:"pngTransparent"` // 図の PNG 保存の背景を透明にするか（FR-123）
	TreeSortKey    string `json:"treeSortKey"`    // "name" | "created" | "modified"（FR-038）
	TreeSortDesc   bool   `json:"treeSortDesc"`   // ツリーの並びを降順にするか（FR-038）
	GitHubView     bool   `json:"gitHubView"`     // GitHub と同じ見た目にするか（FR-072。4.131.0）

	// v1.2.0-rc.7 の追加要望（4.169.0）。許す値は config.Config（IMP-150）
	MermaidTheme    string `json:"mermaidTheme"`    // "default" | "mono" | "classic" | "github"（FR-073）
	MermaidColor    string `json:"mermaidColor"`    // "" | "indigo" | "emerald" | "rose" | "amber" | "midnight"
	PlantUMLTheme   string `json:"plantumlTheme"`   // "default" | "mono" | "classic"
	PlantUMLColor   string `json:"plantumlColor"`   // MermaidColor と同じ
	WaveDromTheme   string `json:"wavedromTheme"`   // "default" | "mono"
	CommentsVisible bool   `json:"commentsVisible"` // コメントペインを出すか（FR-160）
	CommentGrayDone bool   `json:"commentGrayDone"` // コメントを Done にしたら灰に変えるか（FR-163。4.317.0）
	OverlayButtons  bool   `json:"overlayButtons"`  // 本文に重ねるボタンを出すか（FR-127。4.318.0）
}

// ExtensionsDTO は開けるファイルの拡張子の並び（mdfile の定義。IMP-105, IMP-303）。
//
// **フィルターの文言の拡張子の並びを mdfile の定義から渡すためにある**（FR-037 の「2 か所に
// 書かない」）。文言の枠は strings.js に置き（IMP-290）、拡張子の並びは書かない。
type ExtensionsDTO struct {
	Markdown []string `json:"markdown"` // mdfile.Extensions
	Diagrams []string `json:"diagrams"` // PlantUMLExtensions・MermaidExtensions・WaveDromExtensions の順
	Images   []string `json:"images"`   // ImageTypes の Ext
}

// InitialStateDTO は起動直後にフロントエンドが必要とするすべてを返す
// （IMP-303, FR-012, FR-013, UI-110）。
type InitialStateDTO struct {
	Config     ConfigDTO     `json:"config"`
	Extensions ExtensionsDTO `json:"extensions"` // ツリーのフィルターの文言に出す拡張子（FR-037）
	History    HistoryDTO    `json:"history"`    // 戻れるか・進めるか（FR-051, IMP-323）
	TreeRoot   string        `json:"treeRoot"`   // 絶対パス。未確定なら空文字
	Document   *DocumentDTO  `json:"document"`   // 表示対象がなければ null

	// StateKind は本文ペインに出す状態画面の種別（IMP-250）。
	//
	// welcome 以外になるのは、起動時の引数に大きすぎるファイルや壊れた
	// ファイルが指定された場合である（FR-012）。起動経路のためだけの専用画面を
	// 作らず、通常の状態画面と同じ処理で描画させる。
	StateKind string    `json:"stateKind"`
	Error     *ErrorDTO `json:"error"` // 状態画面に数値などを要する場合

	// PNGMaxPixels / PNGMaxSide は図の PNG 保存の大きさの上限（FR-123。IMP-303。4.116.0）。保存の枚で
	// 作れない倍率を淡色にするためにある（UI-058, IMP-254）。**値の正は Go の pngsave（IMP-185）であり、
	// フロントエンドに数を書き写さない**——Go 側は受け取った画像を同じ値で確かめる（IMP-197）ため、2 か所に
	// 書くと、枚では選べたのに保存で png-invalid になる食い違いが起きうる。設定ではないため ConfigDTO に置かない。
	PNGMaxPixels int64 `json:"pngMaxPixels"` // 面積の上限（pngsave.MaxPixels）
	PNGMaxSide   int   `json:"pngMaxSide"`   // 一辺の上限（pngsave.MaxSide）

	// Platform は OS の名前（runtime.GOOS。"windows" / "linux"）。フロントエンドは #app の data-platform に入れる
	// （IMP-211。4.186.0）。使うのは DSP-011（L1 の部品の色）と DSP-020（L1 の書体の並び）だけ。機能は分けない。
	Platform string `json:"platform"`
}

// newConfigDTO は設定をフロントエンドへ渡す形へ写す（IMP-303）。
//
// theme は OS 設定への追従（FR-071）まで解決した値を渡す。フロントエンドで
// prefers-color-scheme を判定して上書きさせないためである。
func newConfigDTO(cfg config.Config, theme string) ConfigDTO {
	return ConfigDTO{
		Theme:           theme,
		OutlineVisible:  cfg.OutlineVisible,
		FileTreeVisible: cfg.FileTreeVisible,
		OutlineWidth:    cfg.OutlineWidth,
		FileTreeWidth:   cfg.FileTreeWidth,

		TreeShowDiagrams: cfg.TreeShowDiagrams,
		TreeShowImages:   cfg.TreeShowImages,

		LineNumbers:    cfg.LineNumbers,
		FrontMatter:    cfg.FrontMatter,
		PNGScale:       cfg.PNGScale,
		PNGTransparent: cfg.PNGTransparent,
		TreeSortKey:    cfg.TreeSortKey,
		TreeSortDesc:   cfg.TreeSortDesc,
		GitHubView:     cfg.GitHubView,

		MermaidTheme:    cfg.MermaidTheme,
		MermaidColor:    cfg.MermaidColor,
		PlantUMLTheme:   cfg.PlantUMLTheme,
		PlantUMLColor:   cfg.PlantUMLColor,
		WaveDromTheme:   cfg.WaveDromTheme,
		CommentsVisible: cfg.CommentsVisible,
		CommentGrayDone: cfg.CommentGrayDone,
		OverlayButtons:  cfg.OverlayButtons,
	}
}

// newExtensionsDTO は mdfile の拡張子の定義を並べる（IMP-303, IMP-105）。
//
// **新しいスライスへ写す。** mdfile の一覧はパッケージの変数であり、append で後ろに足すと
// 容量しだいで元の配列を書き換えうる。並びは mdfile の定義のまま（FR-037 の文言の並び）。
func newExtensionsDTO() ExtensionsDTO {
	diagrams := make([]string, 0,
		len(mdfile.PlantUMLExtensions)+len(mdfile.MermaidExtensions)+len(mdfile.WaveDromExtensions))
	diagrams = append(diagrams, mdfile.PlantUMLExtensions...)
	diagrams = append(diagrams, mdfile.MermaidExtensions...)
	diagrams = append(diagrams, mdfile.WaveDromExtensions...)

	images := make([]string, 0, len(mdfile.ImageTypes))
	for _, t := range mdfile.ImageTypes {
		images = append(images, t.Ext)
	}

	return ExtensionsDTO{
		Markdown: append([]string(nil), mdfile.Extensions...),
		Diagrams: diagrams,
		Images:   images,
	}
}
