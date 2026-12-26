// MarkView は Markdown の閲覧に特化した軽量デスクトップアプリケーションである。
//
// 本ファイルはエントリポイントであり、担うのは以下の 3 つに限る。
//
//   - コマンドラインオプションの解析（FR-012）
//   - 実行環境に依存する値（カレントディレクトリ、実行ファイルの位置）の取得
//   - Wails の起動
//
// 表示対象とツリールートを決める判断は internal/session が持つ（IMP-193）。
// ここに判断を書くと package main のテストとなり、テストバイナリに Wails
// （Linux では cgo と WebKitGTK）がリンクされてしまう（IMP-012, UT-002）。
//
// Wails にバインドする App 型と、その周り（バインドメソッド・境界の型・エラーの分類）は
// desktop パッケージにある（IMP-011）。ここに残すのは go:embed と、Wails に依存しない
// 起動前の処理と、options.App の組み立てである。go:embed はパッケージのディレクトリより
// 上を参照できないため、埋め込みはルートのこのファイルに置く（IMP-030）。
package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/kznagamori/go_MarkView/desktop"
	"github.com/kznagamori/go_MarkView/internal/applog"
	"github.com/kznagamori/go_MarkView/internal/assetsrv"
	"github.com/kznagamori/go_MarkView/internal/buildinfo"
	"github.com/kznagamori/go_MarkView/internal/config"
	"github.com/kznagamori/go_MarkView/internal/session"
)

// 埋め込み資産（IMP-030）。all: を付け、_ や . で始まるファイルも含める。
//
//go:embed all:frontend
var frontendFS embed.FS

// アプリケーションアイコン（IMP-032, UI-025）。
//
// Linux ではウィンドウとタスクバーのアイコンとして Wails のオプションへ渡す。
// Windows は実行ファイルのリソースから OS が解決するため、icon.ico は
// 埋め込まない。二重に持つとサイズを無駄に増やす（NFR-021）。
//
//go:embed assets/icon.png
var appIconPNG []byte

// OSS ライセンス一覧（FR-101, BR-040, IMP-030）。
//
// **実行時に外部から取得しない。** ビルド時に埋め込んだものだけを表示する
// （FR-101）。中身は scripts/genlicenses が生成する。ファイルが無いと
// ビルドが失敗するため、生成漏れのまま配布されることはない。
//
//go:embed licenses/THIRD_PARTY.md
var thirdPartyLicenses string

// exit code。FR-012 が定める。
const (
	exitOK         = 0
	exitRunError   = 1 // ウィンドウを起動できなかった
	exitUsageError = 2 // 未知のオプション（FR-012）
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run は main の本体。終了コードを返す。
//
// 引数と出力先を受け取る形にしているのは、動作を追いやすくするためである。
// ただし本関数は package main に属し、単体テストの対象外とする（UT-002）。
// オプションの扱いは E2E-102 / E2E-103 / E2E-105 が検証する。
func run(args []string, stdout, stderr io.Writer) int {
	action, opts := parseArgs(args)

	if action != actionRun {
		// ウィンドウを開かずに標準出力・標準エラーへ書く経路に入る前に、
		// 親プロセスのコンソールへ繋ぎ直す（Windows のみ実体がある）。
		// Wails が作る Windows の実行ファイルは GUI サブシステムであり、
		// これを行わないとターミナルに何も表示されない。
		attachConsole()
		stdout, stderr = os.Stdout, os.Stderr
	}

	switch action {
	case actionVersion:
		printVersion(stdout)
		return exitOK
	case actionHelp:
		printUsage(stdout)
		return exitOK
	case actionUnknownOption:
		// 使用方法は標準エラーへ出す。存在しないパス（起動して案内を出す）と
		// 異なり、オプションの指定誤りは利用者が気づくべき入力の誤りである
		// ため、黙って無視せず終了コードで知らせる（FR-012）。
		printUsage(stderr)
		return exitUsageError
	}

	// 起動対象が読めなくてもウィンドウは必ず開く（FR-012）。エラーは
	// App が保持し、GetInitialState で状態画面とステータスへ渡す（IMP-193）。
	startup, startupErr := resolveStartup(opts)

	start := desktop.StartOptions{Anchor: opts.anchor, Cascade: session.ParseCascade(opts.cascade)}
	if err := launch(startup, startupErr, start); err != nil {
		fmt.Fprintf(stderr, "MarkView: %v\n", err)
		return exitRunError
	}
	return exitOK
}

// launch は Wails のウィンドウを起動する。戻るのはウィンドウを閉じた後。
//
// 設定はここで読む。ウィンドウの初期サイズが Wails の起動オプションとして
// 必要であり、App より先に必要になるためである（UI-011, UI-110, IMP-193）。
// **位置は保存も復元もしない。** 常にプライマリモニタの中央に置く
// （UI-111。中央寄せは App.onStartup）。
func launch(startup session.Startup, startupErr error, start desktop.StartOptions) error {
	silenceDefaultLogger()

	// 設定がない・壊れている場合も既定値で起動する。Load はエラーを
	// 返さない（UI-113, IMP-151）。
	cfg := config.Load()

	buildinfo.SetVendorJSON(readVendorJSON())
	app := desktop.NewApp(startup, startupErr, start, cfg, thirdPartyLicenses)
	hooks := desktop.LifecycleOf(app)

	return wails.Run(&options.App{
		Title:     desktop.AppTitle, // 文書未表示時のタイトル（UI-013）
		Width:     cfg.WindowWidth,
		Height:    cfg.WindowHeight,
		MinWidth:  640, // UI-011
		MinHeight: 480,

		// WindowStartState は指定しない。最大化状態も位置も復元しないため、
		// 常に既定の options.Normal で開く（UI-111, UI-115）。

		// **EnableDefaultContextMenu は指定しない（偽のまま）**（AR-060, FR-063, IMP-193）。
		// Wails v2.15.0 はリリースビルドでこれが偽なら、Windows では WebView2 の
		// AreDefaultContextMenusEnabled を偽にし、Linux では WebKitGTK のメニューを止める。
		// **真にしてはならない**——標準のメニューには「戻る」「再読み込み」「検証」が含まれる。
		// 開発ビルド（wails dev、-debug）では、Wails はこの指定に関わらず標準のメニューを出す
		// ため、フロントエンドが contextmenu を常に preventDefault() する（IMP-249）。

		AssetServer: &assetserver.Options{
			// Assets を渡さず Handler だけを使う。埋め込み資産の
			// Content-Type を自前の表で決めるためである（IMP-160, IMP-162）。
			// Wails は /wails/runtime.js の配信と index.html への
			// スクリプト挿入を、この Handler より前で行う。
			Handler: assetsrv.New(frontendAssets(), appIconPNG),
		},

		// **ファイルドロップは既定で無効である**（IMP-245, FR-011）。
		// これを渡さないと runtime.OnFileDrop のコールバックが呼ばれない。
		// 受け口となる要素は CSS の --wails-drop-target で決まるため、
		// #app に指定してウィンドウ全体を対象にする（UI-070）。
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},

		OnStartup: hooks.OnStartup,

		// ウィンドウの大きさは閉じる直前に取り込む。OnShutdown では
		// ウィンドウが既に破棄されており、読み出すと落ちる（IMP-194）。
		OnBeforeClose: hooks.OnBeforeClose,
		OnShutdown:    hooks.OnShutdown,

		// **バインドするのは App だけ**（IMP-190）。App の公開メソッドはすべてフロントエンドから
		// 呼べるため、ライフサイクルの関数は公開メソッドにせず desktop.LifecycleOf で取り出す
		// （IMP-300）。
		Bind: []any{app},

		// Windows は実行ファイルのリソースからアイコンを取るため指定不要。
		// Linux は埋め込んだ PNG を明示的に渡す（IMP-032）。
		Linux: &linux.Options{Icon: appIconPNG},

		// WebView2 のユーザデータ領域をテンポラリへ寄せる（AR-004, NFR-033）。
		//
		// **指定しないと %APPDATA%\MarkView.exe が使われる。** 既定値は
		// go-webview2 が os.Getenv("AppData") と実行ファイル名から組み立てる。
		// 数十 MB になりうるため、設定ファイル（IMP-152）と同じ %TEMP%\MarkView
		// の下にまとめ、利用者が 1 か所を消せば痕跡が残らない状態にする。
		//
		// **環境変数では代替できない。** go-webview2 は環境生成の直前に
		// WEBVIEW2_USER_DATA_FOLDER を自身の計算値で上書きするため、外から
		// 与えた値もレジストリの設定も効かない。このオプションが唯一の手段。
		//
		// config.Dir() を使わず os.TempDir() から直接組み立てる。config.Dir()
		// はディレクトリを作成しエラーを返しうるが、ここは起動を止めてはならない
		// （FR-012）。ディレクトリは WebView2 が自分で作る。
		//
		// Linux には対応するオプションが無く、WebKitGTK の既定に従う（AR-004）。
		Windows: &windows.Options{
			WebviewUserDataPath: filepath.Join(os.TempDir(), "MarkView", "webview2"),
		},
	})
}

// frontendAssets は埋め込みの frontend/ を根とした FS を返す。
//
// go:embed は frontend/ を含んだ形で保持するため、そのままでは
// assetsrv が index.html を引けない。
func frontendAssets() fs.FS {
	sub, err := fs.Sub(frontendFS, "frontend")
	if err != nil {
		// go:embed の対象が変わらない限り起こらない。起きた場合も
		// ウィンドウは開き、資産が 404 になるだけとする（FR-111）。
		return frontendFS
	}
	return sub
}

// readVendorJSON は同梱資産の情報を読む（IMP-181, BR-042）。
//
// go:embed はパッケージのディレクトリより上を参照できないため、main.go が
// 読んで buildinfo へ渡す。**読めなくてもエラーにしない。** 情報ダイアログの
// Bundled 行が空になるだけで、文書の閲覧は続けられる（FR-111）。
//
// TODO(T6-1): frontend/vendor/ を用意するまでは常に読めない。
func readVendorJSON() []byte {
	data, err := frontendFS.ReadFile("frontend/vendor/vendor.json")
	if err != nil {
		return nil
	}
	return data
}

// action は解析結果として選ばれる動作。
type action int

const (
	actionRun action = iota
	actionVersion
	actionHelp
	actionUnknownOption
)

// launchArgs は、ウィンドウを開くときの引数（FR-012）。オプションの値は、渡されなければ空文字。
type launchArgs struct {
	positional []string // 最初の 1 つが開くパス

	// 新しいウィンドウで開く（FR-054）ときに MarkView 自身が付ける 3 つ（4.186.0）。値の良し悪しはここで見ない
	// （session と desktop が見る。使えない値でも起動は止めない）。
	treeRoot, anchor, cascade string
}

// parseArgs はコマンドライン引数を解析する（FR-012）。
//
// 判定できるオプションが現れた時点でそれを採る。したがって
// "--version --nosuch" はバージョンを表示し、"--nosuch --version" は
// 使用方法をエラー出力へ出す。先に書かれたほうが効く、という単純な規則とする。
//
// 位置引数は 2 つ目以降を無視する（E2E-105 のケース 4）。
//
// **値を取るオプションは `--名前=値` の形だけを受け付ける**（IMP-193）。`=` の無い `--tree-root` は、知らないオプションと
// 同じ（次の引数を値として読まない）。同じものが 2 つあれば、後ろを使う。
func parseArgs(args []string) (action, launchArgs) {
	var opts launchArgs

	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			opts.positional = append(opts.positional, a)
			continue
		}

		name, value, hasValue := strings.Cut(a, "=")
		switch {
		case a == "-v" || a == "--version":
			return actionVersion, launchArgs{}
		case a == "-h" || a == "--help":
			return actionHelp, launchArgs{}
		case hasValue && name == "--tree-root":
			opts.treeRoot = value
		case hasValue && name == "--anchor":
			opts.anchor = value
		case hasValue && name == "--cascade":
			opts.cascade = value
		default:
			return actionUnknownOption, launchArgs{}
		}
	}
	return actionRun, opts
}

// resolveStartup は実行環境から cwd と exeDir を求め、session へ渡す。
//
// os.Getwd と os.Executable の呼び出しをここで行うのは、session を
// 実行環境から切り離してテストできるようにするためである（IMP-193, UT-035）。
func resolveStartup(opts launchArgs) (session.Startup, error) {
	cwd, err := os.Getwd()
	if err != nil {
		// カレントディレクトリが失われている（削除された等）。
		// 起動は続けるため、空文字のまま session へ渡す。
		cwd = ""
	}

	return session.ResolveStartup(opts.positional, opts.treeRoot, cwd, executableDir())
}

// executableDir は実行ファイルが置かれたディレクトリを返す。
// シンボリックリンクは解決してから求める（FR-013）。
// 求められない場合は空文字を返し、探索の対象から外す。
func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

// silenceDefaultLogger は標準ロガーの出力先を捨てる（NFR-041, IMP-023）。
//
// **既定ではログを出さない**という要求は、自分が書かなければ満たせるもの
// ではない。**依存ライブラリが標準の log パッケージへ直接書く。**
// go-webview2 は環境の初期化に成功したことを log.Printf で報告しており
// （v1.0.22 の pkg/edge/chromium.go:318）、そのままだと配布物が起動のたびに
// 標準エラーへ 1 行出す。2026-09-02 に E2E-104 のケース 5 で検出した。
//
// MarkView 自身は log/slog を使う（IMP-023）。標準ロガーを黙らせても
// 自前のログには影響しない。MARKVIEW_DEBUG=1 のときは調査の助けになるため
// そのまま出す。
//
// **ここでも環境変数を直接読まない。** 判定は applog が持つ（IMP-023）。
// 判定が散れば、そのうち 1 か所が漏れて配布物が出力を始める。
func silenceDefaultLogger() {
	if applog.Enabled() {
		return
	}

	log.SetOutput(io.Discard)
}

// printVersion はバージョン情報を出力する（FR-012, BR-030, E2E-102）。
// 文言はすべて英語とする（UI-024）。
func printVersion(w io.Writer) {
	fmt.Fprintf(w, "MarkView %s\n", buildinfo.Version)
	fmt.Fprintf(w, "commit: %s\n", buildinfo.Commit)
	fmt.Fprintf(w, "built:  %s\n", buildinfo.BuildTime)
}

// printUsage は使用方法を出力する（FR-012, E2E-103）。
// 文言はすべて英語とする（UI-024）。
func printUsage(w io.Writer) {
	fmt.Fprint(w, `MarkView - a lightweight Markdown viewer.

Usage:
  MarkView [options] [path]

Arguments:
  path            A Markdown file to open, or a directory to browse.
                  When omitted, MarkView looks for README.md in the current
                  directory, then in the directory of the executable.

Options:
  -v, --version   Print version information and exit.
  -h, --help      Print this help and exit.

  --tree-root=<directory>
                  Use this directory as the root of the file tree.
  --anchor=<heading>
                  Go to this heading after opening the file (without "#").
  --cascade=<steps>
                  Shift the window from the center of the screen by 0 to 20
                  steps (Windows only).

  MarkView itself adds the last three options when it opens a file in a new
  window.
`)
}
