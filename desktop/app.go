package desktop

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/kznagamori/go_MarkView/internal/config"
	"github.com/kznagamori/go_MarkView/internal/document"
	"github.com/kznagamori/go_MarkView/internal/renderer"
	"github.com/kznagamori/go_MarkView/internal/session"
	"github.com/kznagamori/go_MarkView/internal/watcher"
)

// Go からフロントエンドへ送るイベント名（IMP-320）。
//
// 一方向の通知であり、フロントエンドは起動時に 1 度だけ購読する（IMP-322）。
const (
	eventDocumentOpened  = "document:opened"   // 呼び出し以外で表示対象が変わった（FR-011）
	eventDocumentChanged = "document:changed"  // 表示中ファイルの更新を検知した（FR-014）
	eventDocumentRemoved = "document:removed"  // 表示中ファイルが削除された（FR-014）
	eventTreeRootChanged = "tree:root-changed" // ツリールートが変わった（ダイアログ・ドロップ。TreeRootDTO を運ぶ。IMP-319）
	eventHistoryChanged  = "history:changed"   // 表示履歴が変わった（積む・戻る・進む・取り除く。FR-051, IMP-323）
	eventError           = "error"             // 非同期処理で発生したエラー（FR-110）
	eventPNGDialog       = "png:dialog"        // 図の PNG 保存の保存ダイアログを出す直前（受け取った docSeq を運ぶ。FR-123, IMP-197）
)

// App は Wails にバインドする唯一の型である（IMP-190）。判断を伴うロジックを置かない（desktop.go）。
//
// **状態の変更はすべて mu で保護する**（IMP-024）。バインドメソッドは複数の
// ゴルーチンから同時に呼ばれうる。**edit だけは例外で、ioMu で保護する**（IMP-190）。
//
// **錠を取る順序は常に ioMu → mu とする。** 逆にするとデッドロックする（IMP-024）。
// ioMu は文書を開く処理（IMP-192）・編集モードの切り替えと書き込み（IMP-195）・コメントの書き込み（IMP-199）・
// 削除の受け取り（IMP-195）の全体を包む。**sync.Mutex は再入できない**——ioMu を持ったまま
// 文書を開くときは、錠を取らない openLocked を呼ぶ（IMP-192）。
type App struct {
	ctx context.Context
	mu  sync.Mutex

	renderer *renderer.Renderer
	watcher  *watcher.Watcher
	cfg      config.Config
	licenses string // OSS ライセンス一覧（FR-101）。main.go が埋め込んだものを受け取る

	// savedCfg は、このインスタンスが前回設定ファイルとそろえた値（起動時に読んだ値か、前回保存した値）
	// （UI-115, IMP-194。4.97.0）。
	//
	// 保存のときは、cfg がこれと違う項目だけをファイルへ書き、他の項目は他のインスタンスが書いた値を残す
	// （config.SaveChanges）。**保存に成功したら cfg に置き換える。** v1.2.0-rc.1 までは cfg をまるごと
	// 書いており、テーマに触れていないウィンドウも、起動時に読んだ古いテーマを書き戻した（BUG-031）。
	savedCfg config.Config

	treeRoot string             // ツリールートの絶対パス（FR-030）
	current  *document.Document // 表示中の文書。未表示なら nil
	history  *session.History   // 表示履歴（IMP-191）

	// target は画面がいま対象にしているファイルの絶対パス（IMP-190）。
	//
	// 本文を表示していればその文書、状態画面を出していればその対象。文書
	// 未表示（welcome）なら空。「エディタで開く」（FR-090）と**再読み込み**（FR-015,
	// IMP-310）が使う。**状態画面の間の `F5` は、current ではなくこの対象を読み直す**
	// （v1.0.0 は current を読み直していた。BUG-012）。
	//
	// **current と取り違えない。** current は「読み込みと変換に成功した文書」
	// であり、状態画面（confirm-large / too-large / render-error）を出して
	// いる間は**前に開いていた文書のまま残る**。一方 target は画面が示して
	// いる対象であり、**ウィンドウタイトル（UI-013）と常に一致する。**
	//
	// ここで current を渡すと、利用者が `big.md — too large` の画面を見ながら
	// 押したのに前の文書がエディタで開く。**エラーも出ないため気づけない**
	// （NFR-035 の 2）。
	//
	// **更新するのは開く処理（openLocked の commit）だけである**（IMP-192）。判定は
	// classifyOpen に 1 つだけ置き、ウィンドウタイトルも同じ値から決める。
	target string

	// showing は、画面が current を表示しているか（IMP-190, IMP-192）。
	//
	// 状態画面（confirm-large / too-large / render-error）と文書未表示では偽。
	// **target と current.Path を比べて代わりにしない。** 表示中の文書を読み直したら
	// 50 MB を超えていた場合、状態画面の対象は current と同じファイルになる。
	//
	// 使う場面は 3 つある。DocumentDTO.SameDocument（直前が状態画面なら同じファイルでも
	// 偽）、監視のイベントの照合（状態画面の間のイベントは読み直さずに捨てる。BUG-012）、
	// 編集モードの判断（EditSession.CanStart / Check。IMP-109）。
	showing bool

	// currentConfirmed は、current を確認画面の Open anyway で開いたか、その同意を
	// 引き継いで読み直したか（FR-016, IMP-192）。
	//
	// 同じファイルの読み直し（監視・再読み込み・書き込みの後）で LoadOptions.Confirmed を
	// 渡すために持つ。**持たないと、確認して開いた 10 MB 超の文書が保存や F5 のたびに
	// 確認画面へ戻り、書き込みの直後の読み直しで編集モードが黙って終わる**（FR-140, FR-143）。
	currentConfirmed bool

	// pendingConfirm は確認画面を表示中のファイル（FR-016）。
	//
	// OpenConfirmed が受け付ける対象をこの 1 つに限定するために保持する
	// （IMP-314）。任意のサイズのファイルを無条件に開く経路を作らない。
	pendingConfirm string

	// pendingScroll は、確認画面を出した操作が求めていた位置（FR-016, IMP-190, IMP-192。4.132.0）。
	//
	// アンカー付きのリンクなら anchor、履歴の移動なら restore、それ以外は top。**Open anyway は確認画面を出した操作の
	// 続き**であり、その描画の Scroll に使う（v1.2.0-rc.5 までは、確認画面を挟むとどれも先頭になっていた）。Mode が
	// 空なら控えは無い。
	//
	// **pendingConfirm と一緒に立てるが、捨てる時点は違う。** 捨てるのは画面が確認画面でなくなったとき（文書を表示
	// した・別の種類の状態画面になった）だけ。表示を変えない失敗では残す——確認画面はそのまま出ており、F5 で出し
	// 直せる（IMP-314）。
	pendingScroll ScrollDTO

	// pendingEditor は BrowseEditor で選ばれた「確定前の候補」（IMP-310）。
	//
	// OpenInEditor("custom") が受け付ける対象をこの 1 つに限定するために
	// 保持する。pendingConfirm（IMP-314）とまったく同じ考え方であり、
	// **フロントエンドから任意の実行ファイルを起動する経路を作らない**
	// ためのものである（IMP-300 の 3, NFR-035）。
	//
	// **ListEditors が捨てる。** 押すたびに選択ウィンドウを出す設計であり
	// （UI-103）、初期選択は設定に保存されたエディタから決まる。Browse した
	// まま閉じた候補が次に開いたときも残っていると、「閉じた場合は何も
	// 保存しない」（FR-091）が破れて見える。
	pendingEditor string

	// editorTarget はエディタ選択ウィンドウを開いた時点で控えた、エディタで開くファイル（IMP-190,
	// FR-091。4.75.0）。
	//
	// ListEditors なら target（**文字のファイルのときだけ**。画像・文書未表示なら空）、ListEditorsForTree
	// なら IMP-135 で確かめたファイル。**OpenInEditor はこれを開き**、起動の成否に関わらず終わったら
	// 捨てる。ウィンドウを閉じたら（CloseEditor）も捨てる。フロントエンドへ渡さない（ベース名だけを
	// EditorListDTO.FileName に載せる）。v1.1.0 は押した時点の target を開いており、**ウィンドウを
	// 開いている間にドロップで文書が切り替わると、ウィンドウに出ている名前と違うファイルが開いた**。
	editorTarget string

	// editBoxOpen は、フロントエンドで編集欄（セル・コードブロック）が開いているか（SetEditBoxOpen。
	// IMP-190, IMP-313。4.75.0）。
	//
	// **ドロップを拒むためにだけ使う**（FR-140）。Linux ではドロップが JavaScript を通らずに Go へ届く
	// ため、フロントエンドだけでは止められない。**書き込みの判断には使わない**（IMP-109 が正）。
	editBoxOpen bool

	// closing は、OnBeforeClose を過ぎたか（IMP-194。4.105.0。BUG-032）。
	//
	// 立った後の captureWindowState は何もしない——フロントエンドから遅れて届いた NoteWindowSize と
	// 保存の予約が、破棄されつつあるウィンドウのランタイムを呼ばない。
	closing bool

	// pendingSource は確認画面を出したときの経路（IMP-192, IMP-314）。
	//
	// OpenConfirmed で開き直すとき、ツリールートと履歴を二重に動かさない
	// ために保持する。確認の時点でどちらも反映済みである。
	pendingSource openSource

	// historySeq は history:changed（IMP-323）の版。送るたびに 1 増やす（nextHistoryDTO）。
	//
	// イベントとバインドメソッドの戻り値は到着順が決まっていない。フロントエンドはそれまでに受け取った
	// 版より小さいものを捨てる（EditModeDTO.Seq と同じ考え方。IMP-316）。
	historySeq uint64

	// docSeq は表示している文書の版（IMP-190, IMP-192。4.116.0）。
	//
	// **文書が切り替わるたびに 1 増やし、同じ文書の再描画（SameDocument が真）では変えない。状態画面へ
	// 移ったときも増やす**（同じファイルの再描画で状態画面へ移ったときも。図が無くなる）。表示を変えない
	// 失敗では変えない。変えるのは開く処理の反映（commit）だけである。DocumentDTO.DocSeq に載せる（IMP-302）。
	//
	// **図の PNG 保存の途中に文書が切り替わったら取りやめるためにだけ使う**（FR-123, IMP-197）。RefKey で
	// 代えない——RefKey は同じ文書の再描画でも変わるが、保存は同じ文書の再描画では続ける。
	docSeq uint64

	// startup は起動時に決定した表示対象とツリールート（IMP-193）。
	startup session.Startup

	// startupErr は起動時の対象解決で起きた失敗（IMP-193 の表）。
	//
	// **ウィンドウは必ず開く**（FR-012）。ここに残しておき、フロントエンドが
	// GetInitialState を呼んだ時点でステータス表示へ渡す。
	startupErr error

	// anchor は起動時の文書で移る見出し（--anchor。FR-012, FR-054, IMP-193）。空なら先頭。起動時の openRequest だけが使う。
	anchor string

	// cascade は、このウィンドウを中央からずらした段数（UI-011, IMP-193）。起動時は --cascade の値で、中央へ戻したら 0。
	// nextCascade は、このウィンドウから最後に開いたウィンドウに渡した段数（takeCascade が 1 ずつ増やす）。
	cascade, nextCascade int

	// saveTimer は設定保存のデバウンス（UI-114）。
	//
	// 変更のたびに書くと、ペイン幅のドラッグ中に何十回も書き込むことになる。
	saveTimer *time.Timer

	// ioMu は表示中ファイルの読み直しと書き込みを 1 つずつ順に行うための錠（FR-143, IMP-190）。
	//
	// **mu だけでは、読み直しの途中に書き込みが割り込み、自分の書き込みを外部の変更と
	// 取り違える**（FR-143, FR-144）。読み込みと変換は mu の外で行う（IMP-192）が、ioMu の
	// 内側で行う。
	ioMu sync.Mutex

	// pngMu は図の PNG の書き込み（document.Replace / Create）の間だけ取る錠（IMP-190, IMP-197。4.117.0）。
	//
	// 表示中のファイルの読み書きではないため ioMu を取らない（外部の更新の読み直しと編集モードの書き込みを、
	// 大きな PNG の書き込みで待たせない）。**終了処理がその書き込みの終わりを待てるようにするためにある**
	// （IMP-194。待たずに終わると保存先に一時ファイルが残りうる。NFR-031）。**PNG の書き込みは、持っている間に
	// ioMu と mu を取らない。** 終了処理だけは ioMu → pngMu → mu の順に取る（取ったまま終わる）。
	pngMu sync.Mutex

	// edit は編集モードの状態と判断（IMP-109）。Go 側が正（IMP-300 の 4）。
	//
	// **ioMu の内側でだけ触る。** 触る経路（開く処理・編集モードのバインド・削除の受け取り）は
	// すべて ioMu を取るため、mu で包まない（Plan の構文解析の間 mu を持ち続けない）。
	edit document.EditSession
}

// StartOptions は、起動のオプションのうち、ウィンドウの側で使うもの（FR-012, FR-054, IMP-193。4.186.0）。
type StartOptions struct {
	Anchor  string // --anchor。起動時の文書で移る見出し。空なら先頭
	Cascade int    // --cascade。中央からずらす段数（session.ParseCascade を通した値）
}

// NewApp は App を生成する（IMP-193）。
//
// startup と cfg は main.go が解決した結果を渡す。cfg をここで読まないのは、
// ウィンドウの初期サイズ（UI-011）が Wails の起動オプションとして必要であり、
// main.go が先に持っていなければならないためである。licenses も main.go が渡す——
// go:embed はパッケージのディレクトリより上を参照できない（IMP-030）。
//
// **ファイルパス・履歴・ツリールートをディスクへ書き出す経路を持たない**
// （NFR-042）。config.Config にそれらのフィールドが存在しないことで構造的に
// 保証している（IMP-150）。
func NewApp(startup session.Startup, startupErr error, start StartOptions, cfg config.Config, licenses string) *App {
	return &App{
		startup:    startup,
		startupErr: startupErr,
		cfg:        cfg,
		savedCfg:   cfg,
		licenses:   licenses,
		renderer:   renderer.New(),
		history:    session.NewHistory(),
		treeRoot:   startup.TreeRoot,

		// リンクのアンカー（IMP-312）と同じく、# を含まない形で持つ。付けて渡されても、1 つだけ除く（IMP-193）。
		anchor:      strings.TrimPrefix(start.Anchor, "#"),
		cascade:     start.Cascade,
		nextCascade: start.Cascade,
	}
}

// emit はフロントエンドへイベントを送る（IMP-320）。
//
// ウィンドウが生成される前（ctx が nil）は何もしない。購読側がいない時点で
// 送っても届かず、落ちる理由もない（FR-111）。
func (a *App) emit(name string, payload any) {
	ctx := a.context()
	if ctx == nil {
		return
	}

	runtime.EventsEmit(ctx, name, payload)
}

// setWindowTitle はウィンドウタイトルを更新する（UI-013）。
//
// **フロントエンドからは変えられない。** WebView の document.title を
// ネイティブのウィンドウタイトルへ反映する仕組みを Wails v2 は持たないため、
// 表示対象が変わるたびに Go 側から呼ぶ。
//
// name が空ならアプリケーション名だけにする（文書未表示時。UI-013）。
func (a *App) setWindowTitle(name string) {
	ctx := a.context()
	if ctx == nil {
		return
	}

	title := AppTitle
	if name != "" {
		title = name + " - " + AppTitle
	}

	runtime.WindowSetTitle(ctx, title)
}

// context は Wails のコンテキストを返す。ウィンドウ生成前は nil。
func (a *App) context() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.ctx
}

// setTreeRoot はツリールートを変更し、変わったときだけ true を返す
// （FR-030）。
//
// **呼び出し側は mu を保持していること。**
//
// 比較は session.SamePath で行う。Windows では大文字小文字が違うだけの
// パスを別のルートとみなさない（IMP-025）。単純な != で比べると、同じ場所を
// 指しているのに tree:root-changed を送り、ツリーが無用に組み直される。
func (a *App) setTreeRoot(root string) bool {
	root = filepath.Clean(root)
	if session.SamePath(a.treeRoot, root) {
		return false
	}

	a.treeRoot = root
	return true
}
