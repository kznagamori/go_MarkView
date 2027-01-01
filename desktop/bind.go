package desktop

import (
	goruntime "runtime"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/kznagamori/go_MarkView/internal/config"
	"github.com/kznagamori/go_MarkView/internal/ostheme"
	"github.com/kznagamori/go_MarkView/internal/pngsave"
	"github.com/kznagamori/go_MarkView/internal/session"
)

// 本ファイルはフロントエンドへ公開するメソッドを持つ（IMP-310）。
//
// **フロントエンドから任意のパスを開く汎用メソッドを定義しない**（IMP-300）。
// ファイルを開く経路は、ダイアログ・ドロップ・引数・ツリー・リンク・履歴の
// 6 つに限り、いずれも open（IMP-192）を通る。
//
// **各メソッドの入口で recover する**（IMP-022, FR-111）。goldmark 拡張や
// 想定外の入力で落ちても、アプリケーションごと終了させない。回復の関数は recover.go にある。
//
// **Wails のランタイムを ctx が nil のまま呼ばない。** ランタイムは nil を受け取ると
// log.Fatalf でプロセスを終わらせ、recover では止められない（Wails v2.15.0 の getFrontend）。

// GetInitialState は起動直後の状態をまとめて返す（IMP-310, FR-012, FR-013）。
//
// **起動時の表示対象が読み込めない場合もウィンドウは開いている。** ここでは
// 状態画面の種別（IMP-193 の表）を返し、フロントエンドは通常の状態画面と
// 同じ処理で描画する（IMP-250）。起動経路のためだけの専用画面を作らない。
func (a *App) GetInitialState() InitialStateDTO {
	defer recoverQuiet()

	a.mu.Lock()
	cfg, initial, anchor, startupErr := a.cfg, a.startup.Initial, a.anchor, a.startupErr
	a.mu.Unlock()

	state := InitialStateDTO{
		Config:     newConfigDTO(cfg, a.resolvedTheme()),
		Extensions: newExtensionsDTO(),
		StateKind:  stateWelcome,
		Platform:   goruntime.GOOS,

		// 図の PNG 保存の上限は pngsave の定数をそのまま渡す（IMP-303, IMP-185）。フロントエンドは数を持たない。
		PNGMaxPixels: pngsave.MaxPixels,
		PNGMaxSide:   pngsave.MaxSide,
	}

	switch {
	case startupErr != nil:
		// 引数のパスを確かめられない（存在しない・読めない・OS が受け付けない名前）。**ウィンドウは既に
		// 開いている**（FR-012）。**どの失敗でも操作案内（welcome）のまま**、理由をステータスへ添える。
		// 文書を開く経路の分類（newErrorDTO）は使わない——まだ何も開いていないのに、分類できない失敗で
		// 「描画できなかった」の画面が出る（IMP-193。4.141.0。BUG-072）。
		state.Error = newPathErrorDTO(a.startup.Requested, startupErr)

	case initial != "":
		dto, err := a.open(openRequest{path: initial, src: openFromArgs, anchor: anchor})
		if err != nil {
			state.Error = newErrorDTO(initial, err)
			state.StateKind = stateKindFor(state.Error)
			break
		}
		state.Document = dto
		state.StateKind = stateNone
	}

	// ツリールートは session.ResolveStartup が決めたもの。起動時の open は動かさない（FR-012, IMP-192）。
	state.TreeRoot = a.GetTreeRoot()

	// 戻れるか・進めるかも open のあとに読む（IMP-303, IMP-323）。起動時の積む処理はイベントの購読より
	// 前に起きるため、history:changed では取りこぼす。版は増やさない（送ったものと同じ値）。
	state.History = a.currentHistory()

	// **画面の対象（target。IMP-190）は open が設定している。** 起動時も規則は
	// IMP-192 とまったく同じであり（IMP-193）、ここで別に設定しない。
	//
	// startupErr の経路だけは open を通らないが、画面はいつも welcome である。welcome
	// では対象を持たないため、空のままで正しい（IMP-193 の表）。
	//
	// 仮にこの前提が崩れて「状態画面なのに target が空」になっても、
	// エディタで開く操作が使えないだけで、**別のファイルが開くことはない**。
	// 安全な側に倒れる（NFR-035 の 2）。

	return state
}

// OpenFileDialog は OS 標準のファイル選択ダイアログを開く（IMP-310, FR-010）。
//
// キャンセルされた場合は何も返さず、表示中の内容を変更しない。**ダイアログを開けなかったときは、それと分けて
// dialog-failed を返す**（IMP-308。4.130.0。BUG-067）。**開けないファイルを選んだ
// とき（All files で選んだ場合）は not-supported とし、ツリールートも表示も変えない**
// （FR-010, IMP-192）。document.Load が ErrNotSupported を返し、開く処理は「表示を変えない
// 失敗」として扱う——ツリールートを動かすのは開けたときと状態画面を出したときだけである。
func (a *App) OpenFileDialog() (res OpenResultDTO) {
	var path string
	defer a.recoverOpen(&path, &res)

	ctx := a.context()
	if ctx == nil {
		return OpenResultDTO{}
	}

	path, err := runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		// 初めのディレクトリは現在のツリールート。未確定・無いなら OS の既定に任せる（FR-010, IMP-198）。
		// **ツリールートをそのまま渡さない**——Wails は、無いディレクトリとリンクではダイアログを出さない。
		DefaultDirectory: session.DialogDir(a.GetTreeRoot()),
		Filters:          openDialogFilters(),
	})
	// 表示中の文書はそのまま残し、ステータス領域に出す（dialog-failed は状態画面の種別ではない。FR-110）。
	if err != nil {
		return OpenResultDTO{Error: newDialogFailedDTO()}
	}
	if path == "" {
		return OpenResultDTO{}
	}
	path = session.ActualPath(path) // 実物の綴りで持つ（IMP-192。BUG-075）

	return a.openResult(path, openRequest{path: path, src: openFromDialog})
}

// OpenConfirmed は確認画面の「Open anyway」を実行する（IMP-310, FR-016）。
//
// **直前に確認画面を出したパスに対してのみ有効とする**（IMP-314）。それ以外を
// 渡された場合は拒否する。任意のサイズのファイルを無条件に開く経路を作らない。
//
// ツリールートと履歴は確認画面を出した時点で反映済みのため、ここでは動かさない
// （openFromConfirm。IMP-192）。
//
// **拒否は「何も起きなかった」として返す**（IMP-308, IMP-314）。起きるのは、Open anyway の
// 二度押し（1 回目で本文が出た後）と、確認画面の間に確認以外の失敗で確認待ちが消えた後である。
// v1.0.0 は render-error を返しており、二度押しで出たばかりの本文が状態画面に置き換わり、Go 側は
// 文書を表示中のまま食い違っていた。確認待ちが消えた後は、F5 で確認画面を出し直せる（Reload は
// 画面の対象を読み直す）。
func (a *App) OpenConfirmed(path string) (res OpenResultDTO) {
	// 画面の対象にするのは、フロントエンドから受け取った値ではなく Go 側が持つ確認待ちのパス。
	var target string
	defer a.recoverOpen(&target, &res)

	// **確認待ちを読むところから ioMu の内側で行う**（Reload と同じ）。錠の外で読むと、開くまでの間に
	// 戻る・進むなどの開く処理が済んで確認待ちが消えても、消えた確認待ちのパスを開いてしまう（IMP-314
	// の「直前に確認画面を出したパスに対してのみ有効」に反する。画面は確認の対象を表示するのに、履歴の
	// 位置は戻った先を指す）。defer は後に置いたものから動くため、パニックのときは錠を解いてから
	// recoverOpen が動く。
	a.ioMu.Lock()
	defer a.ioMu.Unlock()

	pending := a.pendingConfirmPath()
	if pending == "" || !session.SamePath(pending, path) {
		return OpenResultDTO{}
	}
	target = pending

	dto, err := a.openLocked(openRequest{path: pending, src: openFromConfirm, confirmed: true})

	return newOpenResult(pending, dto, err)
}

// pendingConfirmPath は確認待ちのパスを返す（IMP-314）。
func (a *App) pendingConfirmPath() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.pendingConfirm
}

// FollowLink は本文中のリンクを処理する（IMP-310, FR-050, FR-053）。
//
// 判定は IMP-312 が定める順序で行う。**失敗も戻り値で伝える。** パニックを
// 回復した場合も Kind == linkError として返すため、error を返さない。
func (a *App) FollowLink(href string) (res LinkResultDTO) {
	defer a.recoverLink(href, &res)

	return a.followLink(href)
}

// Reload は画面の対象（target）を読み直す（IMP-310, FR-015）。
//
// **表示中の文書（current）を開き直さない。** 状態画面の間はその対象をもう一度開く
// （confirm-large なら確認画面、render-error なら変換をやり直す）。v1.0.0 は current を開き
// 直しており、状態画面を見ながら F5 を押すと画面に無い前の文書が表示された（BUG-012）。
//
// 画面の対象が無い（文書未表示）なら何もしない（IMP-308）。スクロール位置はフロントエンドが
// 保持している現在値を使う（IMP-321）。確認して開いた文書の同意は開く処理が引き継ぐ（FR-016）。
func (a *App) Reload() (res OpenResultDTO) {
	var target string
	defer a.recoverOpen(&target, &res)

	// **target を読むところから ioMu の内側で行う。** 錠の外で読むと、読み直すまでの間に別の
	// 文書を開く処理が済み、画面に無くなった古い対象を読み直してしまう（IMP-190）。
	// defer は後に置いたものから動くため、パニックのときは錠を解いてから recoverOpen が動く。
	a.ioMu.Lock()
	defer a.ioMu.Unlock()

	target = a.screenTarget()
	if target == "" {
		return OpenResultDTO{}
	}

	dto, err := a.openLocked(openRequest{path: target, src: openFromReload})

	return newOpenResult(target, dto, err)
}

// screenTarget は画面の対象を返す（IMP-190）。
func (a *App) screenTarget() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.target
}

// GetTreeRoot はツリールートの絶対パスを返す（IMP-310, FR-030）。
// 未確定なら空文字を返す。
func (a *App) GetTreeRoot() string {
	defer recoverQuiet()

	a.mu.Lock()
	defer a.mu.Unlock()

	return a.treeRoot
}

// SetScrollTop は現在のスクロール位置を履歴へ記録する（IMP-310, IMP-311）。anchor は、図と数式を描き終える前に離れるときの、
// 上端に保っていた行き先（見出しなどの名前）。無ければ空（4.196.0）。
//
// フロントエンドは**文書を離れる直前に 1 回だけ**呼ぶ。スクロールのたびには
// 呼ばない。
func (a *App) SetScrollTop(top int, anchor string) {
	defer recoverQuiet()

	a.mu.Lock()
	defer a.mu.Unlock()

	a.history.SetScrollTop(top, anchor)
}

// UpdateConfig は設定を更新する（IMP-310, UI-110, UI-114）。
//
// ウィンドウの大きさは ConfigDTO に含まれない。保存の直前と、大きさが変わったとき
// （NoteWindowSize）に Wails のランタイムから読み出す（IMP-194）。ここで書き換えないため、
// 保存済みの値がフロントエンド経由で失われることはない。
//
// 表示倍率と最大化状態は保存しないため、そもそも受け取る先がない
// （UI-111, UI-115, IMP-150）。
func (a *App) UpdateConfig(patch ConfigDTO) {
	defer recoverQuiet()

	a.mu.Lock()
	defer a.mu.Unlock()

	// **テーマは、このウィンドウで利用者が選んだとき（light / dark）だけ受け取る**（FR-071, IMP-303）。
	// フロントエンドは切り替えるまで空文字を送る。空文字で保存値を書き換えると、保存したテーマのある
	// ウィンドウでペインを開閉しただけで、テーマが OS の設定への追従へ戻る（v1.2.0-rc.1 まで。BUG-031）。
	a.cfg.Theme = config.ThemeFromPatch(a.cfg.Theme, patch.Theme)
	a.cfg.OutlineVisible = patch.OutlineVisible
	a.cfg.FileTreeVisible = patch.FileTreeVisible
	a.cfg.OutlineWidth = patch.OutlineWidth
	a.cfg.FileTreeWidth = patch.FileTreeWidth

	// ツリーのフィルターは**すぐに App.cfg に写す**（保存は UI-114 の契機）。以後の ReadDir とツリーの
	// 操作の検査がこの値で絞る（FR-037, IMP-134, IMP-196, IMP-303）。フロントエンドは送信が終わるのを
	// 待ってから ReadDir を呼ぶ（IMP-271）。
	a.cfg.TreeShowDiagrams = patch.TreeShowDiagrams
	a.cfg.TreeShowImages = patch.TreeShowImages

	// v1.2.0 の追加要望の 7 つ（UI-110。4.116.0 と、GitHub view の 4.131.0）も**すぐに App.cfg に写す**（IMP-303）。
	// テーマと違い、往路と復路で同じ意味であり、送り返された値をそのまま写す（変えていなければ SaveChanges が
	// 書かない。UI-115, IMP-151）。**ツリーの並び順は、以後の ReadDir がこの値で並べる**（IMP-196。フロントエンドは
	// 送信が終わるのを待ってから ReadDir を呼ぶ。IMP-272）。行番号と Front Matter の見せ方と GitHub view は Go 側の
	// 変換を変えず（IMP-302）、PNG 保存の倍率と背景は保存の枚で選んだその場で届く（IMP-254）。
	a.cfg.LineNumbers = patch.LineNumbers
	a.cfg.FrontMatter = patch.FrontMatter
	a.cfg.PNGScale = patch.PNGScale
	a.cfg.PNGTransparent = patch.PNGTransparent
	a.cfg.TreeSortKey = patch.TreeSortKey
	a.cfg.TreeSortDesc = patch.TreeSortDesc
	a.cfg.GitHubView = patch.GitHubView

	// v1.2.0-rc.7 の追加要望の 6 つ（図の見た目の 5 つと、コメントペインを出すか。4.169.0）も同じ（IMP-303）。図の見た目は
	// Go 側の変換を変えない（描く設定を組み立てるのは画面。IMP-235, IMP-236）。
	a.cfg.MermaidTheme = patch.MermaidTheme
	a.cfg.MermaidColor = patch.MermaidColor
	a.cfg.PlantUMLTheme = patch.PlantUMLTheme
	a.cfg.PlantUMLColor = patch.PlantUMLColor
	a.cfg.WaveDromTheme = patch.WaveDromTheme
	a.cfg.CommentsVisible = patch.CommentsVisible
	a.cfg.CommentGrayDone = patch.CommentGrayDone // FR-163（4.317.0）。Done の後の色を決めるのは画面（IMP-282）
	a.cfg.OverlayButtons = patch.OverlayButtons   // FR-127（4.318.0）。隠すのは画面（IMP-274）

	// 受け取った値も範囲外なら既定値へ戻す（IMP-153。知らない frontMatter は hidden、1〜4 の外の pngScale は 2、
	// 知らない treeSortKey は name、知らない図の見た目は default）。フロントエンドを信頼できる入力元として扱わない。
	a.cfg.Normalize()

	a.scheduleSave()
}

// NoteWindowSize はいまのウィンドウの大きさを App.cfg に控える（IMP-310, IMP-194, UI-110, UI-111,
// UI-114。4.104.0。BUG-032）。
//
// フロントエンドがウィンドウの resize を受けて間引いて呼ぶ（連続するリサイズの最後に必ず 1 回。
// IMP-246）。**値は受け取らない**——大きさは Go 側が Wails のランタイムから読む（IMP-300 の 2。
// フロントエンドの innerWidth は WebView の大きさで、ウィンドウの外枠を含まない）。
//
// **ディスクへは書かず、保存も予約しない**（UI-114 の例外。書くのは保存の予約と OnShutdown）。
// 最大化・最小化している間と、OnBeforeClose の後は何もしない（captureWindowState の中で判定する）。
// 最大化を解いたときも resize が届くため、そのときの通常の大きさも控えられる。
func (a *App) NoteWindowSize() {
	defer recoverQuiet()

	a.captureWindowState()
}

// GetAbout はアプリケーション情報を返す（IMP-310, FR-100, FR-101）。
func (a *App) GetAbout() AboutDTO {
	defer recoverQuiet()

	// WebView の版は OS ごとに取り方が違うため、Wails との境界（このパッケージ）で解決する
	// （webview_windows.go / webview_other.go。IMP-181）。**取得に失敗した
	// ときだけ空文字になり**、Environment が当該区画ごと省く。
	return newAboutDTO(a.licenses, webviewVersion())
}

// Quit はアプリケーションを終了する（IMP-310, UI-090）。
//
// Ctrl+Q の受け口である。Alt+F4 と閉じるボタンは OS とウィンドウマネージャが
// 処理するが、Ctrl+Q はアプリケーション側で受けるほかない。
//
// **終了処理そのものは Wails に任せる。** ここで設定を保存しない。
// OnBeforeClose / OnShutdown の経路（IMP-194）を通ることで、閉じるボタンで
// 終了した場合とまったく同じ後始末になる。
func (a *App) Quit() {
	defer recoverQuiet()

	runtime.Quit(a.context())
}

// resolvedTheme は OS 設定への追従まで解決したテーマを返す（FR-071, IMP-303）。
//
// 設定に light / dark が入っていればそれを使う。空文字は「まだ利用者が
// 選んでいない」ことを表し、このときだけ OS の設定へ追従する。
//
// **Wails v2 のランタイムには OS のテーマを取得する API がない**ため、
// ostheme が OS ごとの設定を直接読む（IMP-175）。読めなかった場合は
// FR-071 の「判定できない場合は Light テーマとする」に従う。
//
// ostheme.Detect は Linux で外部コマンドを起動するが、ここへ来るのは設定に
// テーマが記録されていないときだけであり、通常は初回起動の 1 回に限られる。
func (a *App) resolvedTheme() string {
	a.mu.Lock()
	theme := a.cfg.Theme
	a.mu.Unlock()

	if theme == "light" || theme == "dark" {
		return theme
	}

	if detected := ostheme.Detect(); detected != ostheme.Unknown {
		return detected
	}

	return "light"
}

// openDialogFilters はファイル選択ダイアログのフィルタを組み立てる（FR-010, IMP-310）。
//
//	Supported files  開けるファイルの 3 種類すべて（既定。先頭に置く）
//	Markdown files   *.md;*.markdown;*.mdown;*.mkd
//	Diagrams         PlantUML・Mermaid・WaveDrom の拡張子
//	Images           画像の拡張子
//	All files        *.*
//
// フィルタ名は英語とする（UI-024）。**拡張子の定義は mdfile が唯一の正である**（IMP-105）。
// ここに並べ直さず、ツリーのフィルターの文言（ExtensionsDTO。IMP-303）と同じ組み立てを使う。
func openDialogFilters() []runtime.FileFilter {
	ext := newExtensionsDTO()

	supported := make([]string, 0, len(ext.Markdown)+len(ext.Diagrams)+len(ext.Images))
	supported = append(supported, ext.Markdown...)
	supported = append(supported, ext.Diagrams...)
	supported = append(supported, ext.Images...)

	return []runtime.FileFilter{
		{DisplayName: "Supported files", Pattern: filterPattern(supported)},
		{DisplayName: "Markdown files", Pattern: filterPattern(ext.Markdown)},
		{DisplayName: "Diagrams", Pattern: filterPattern(ext.Diagrams)},
		{DisplayName: "Images", Pattern: filterPattern(ext.Images)},
		{DisplayName: "All files", Pattern: "*.*"},
	}
}

// filterPattern は拡張子の並びをダイアログのパターン（*.md;*.markdown）にする（FR-010）。
func filterPattern(exts []string) string {
	patterns := make([]string, 0, len(exts))
	for _, ext := range exts {
		patterns = append(patterns, "*"+ext)
	}

	return strings.Join(patterns, ";")
}
