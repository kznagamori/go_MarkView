package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kznagamori/go_MarkView/internal/localurl"
)

// 検証用ページ一式。実行ファイルへ埋め込み、作業ディレクトリに依存させない。
//
//go:embed early.js harness.js collect*.js stub-app.js stub-runtime.js
var assets embed.FS

// server は frontend/ をそのまま配りつつ、検証用のページと結果の受け口を
// 足したものを提供する。
//
// **file:// を使わない。** ES モジュール（frontend/js/ は module である）は
// file:// では同一生成元の扱いにならず、import がすべて失敗する。HTTP で
// 配れば本番の WebView と同じ経路になり、相対パス（vendor/ 以下）の解決も
// index.html と揃う。
type server struct {
	page   []byte       // 変換済みの本文を埋めた本番の index.html（buildPage）
	config []byte       // ページが最初に受け取る値（pageConfig の JSON）
	files  http.Handler // frontend/ のファイル
	result chan report  // ページから返ってきた結果

	// 届いた要求の控えと、ページが途中で知らせてきた、読めなかったファイル（delivery.go。BUG-080）。
	log  deliveryLog
	lost chan []string
}

func newServer(frontendDir, body string, config []byte) (*server, error) {
	// **Windows ではレジストリの内容が拡張子の判定に混ざる。** .js が
	// text/plain になっている環境があり、そうなるとブラウザが厳格な
	// MIME 検査でモジュールを拒む。ここで上書きしておく。
	for ext, typ := range map[string]string{
		".js":    "text/javascript; charset=utf-8",
		".css":   "text/css; charset=utf-8",
		".json":  "application/json",
		".svg":   "image/svg+xml",
		".woff":  "font/woff",
		".woff2": "font/woff2",
		".ttf":   "font/ttf",
	} {
		if err := mime.AddExtensionType(ext, typ); err != nil {
			return nil, fmt.Errorf("MIME タイプを登録できない (%s): %w", ext, err)
		}
	}

	index, err := os.ReadFile(filepath.Join(frontendDir, "index.html"))
	if err != nil {
		return nil, fmt.Errorf("本番の index.html を読めない: %w", err)
	}

	page, err := buildPage(string(index), body)
	if err != nil {
		return nil, err
	}

	return &server{
		page:   []byte(page),
		config: config,
		files:  http.FileServer(http.Dir(frontendDir)),
		// 1 つ分の余裕を持たせ、受け取り側が待つ前に届いても取りこぼさない。
		result: make(chan report, 1),
		lost:   make(chan []string, 16),
	}, nil
}

// pagePath は検証用のページのパス。
const pagePath = "/_smoke.html"

// 本番の index.html で置き換える 3 か所（IMP-202）。
const (
	pageHeadMark   = `<head>`
	pageBodyMark   = `<article id="markdown" class="markdown-body"></article>`
	pageScriptMark = `<script type="module" src="js/main.js"></script>`
)

// buildPage は本番の index.html から検証用のページを組み立てる（BR-054。4.135.0）。
//
// **枠の HTML と CSS を写して持たない。** 写すと、本番の枠が変わったときに検査だけが古い枠を見続け、画面の枠からの
// はみ出し（UT-828。BUG-057）を見逃す。違うのは 3 か所だけである: 本文に変換済みの HTML を入れることと、main.js の
// 代わりに検証のスクリプト（harness.js）を読むことと、異常を貯めるスクリプト（early.js）を先頭で読むこと。
// **main.js は読まない**——起動の手順は Go の応答を待つ。
//
// 本文は renderer がサニタイズ済みで返したもの（IMP-116）。置き換える場所がちょうど 1 つでなければ失敗にする
// （index.html の書き方が変わったことに、空のページのまま気づかないことを防ぐ）。
func buildPage(index, body string) (string, error) {
	for _, mark := range []string{pageHeadMark, pageBodyMark, pageScriptMark} {
		if n := strings.Count(index, mark); n != 1 {
			return "", fmt.Errorf("index.html に %s が %d か所ある（1 か所を期待。scripts/smoke の buildPage を直す）", mark, n)
		}
	}

	page := strings.Replace(index, pageScriptMark, `<script type="module" src="_smoke.js"></script>`, 1)
	page = strings.Replace(page, pageHeadMark, pageHeadMark+`<script src="_smoke_early.js"></script>`, 1)
	article := strings.TrimSuffix(pageBodyMark, "</article>") + body + "</article>"

	return strings.Replace(page, pageBodyMark, article, 1), nil
}

// start は 127.0.0.1 の空きポートで待ち受け、検証用ページの URL を返す。
//
// **ポートを固定しない。** 開発機で他のプロセスと衝突すると、原因が
// 「資産が壊れている」のか「ポートが埋まっている」のか区別できなくなる。
func (s *server) start() (string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("待ち受けを開始できない: %w", err)
	}

	go http.Serve(listener, s) //nolint:errcheck // 停止はプロセスの終了で行う

	return "http://" + listener.Addr().String() + pagePath, nil
}

// ServeHTTP は応答を返し、届いたことと、その結果を控える（BUG-080）。
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.EscapedPath()
	s.log.arrived(path)

	rec := &recorder{ResponseWriter: w, status: http.StatusOK}
	s.serve(rec, r)
	s.log.finished(path, rec.status, rec.err)
}

func (s *server) serve(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case pagePath:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(s.page) //nolint:errcheck

		return

	case "/_smoke.js":
		s.serveAsset(w, "harness.js")

		return

	case "/_smoke_early.js":
		// 起きた異常を、ほかの何よりも先に貯め始める（4.135.0）。
		s.serveAsset(w, "early.js")

		return

	case "/_smoke_collect.js":
		s.serveAsset(w, "collect.js")

		return

	case "/_smoke_shadow.js":
		// Mermaid の図の影と、URL を付けたノード（UT-816, UT-835。BUG-117・BUG-118。4.187.0）。
		s.serveAsset(w, "collectshadow.js")

		return

	case "/_smoke_marks.js":
		// 行番号の目印と Front Matter の器の事実を集める（BR-054, UT-815。4.118.0）。
		s.serveAsset(w, "collectmarks.js")

		return

	case "/_smoke_wave.js":
		// WaveDrom の描画と大きさの見積もり（UT-825。4.133.0）。
		s.serveAsset(w, "collectwave.js")

		return

	case "/_smoke_github.js":
		// GitHub view の切り替え（UT-826。4.133.0）。
		s.serveAsset(w, "collectgithub.js")

		return

	case "/_smoke_items.js":
		// リストの項目の印と項目の高さ（UT-826 のケース 63〜75・81〜84。4.309.0 で分けた）。
		s.serveAsset(w, "collectitems.js")

		return

	case "/_smoke_measure.js":
		// Mermaid が描く間に SVG を測らないこと（UT-833。BUG-082。4.168.0）。
		s.serveAsset(w, "collectmeasure.js")

		return

	case "/_smoke_codeview.js":
		// 図とコードの切り替え（UT-838。4.187.0）。
		s.serveAsset(w, "collectcodeview.js")
		return

	case "/_smoke_overlay.js":
		// 本文に重ねるボタンの非表示（UT-841。4.318.0）。
		s.serveAsset(w, "collectoverlay.js")
		return

	case "/_smoke_bodyplace.js":
		// 本文の置き場所（UT-844。4.329.0）。
		s.serveAsset(w, "collectbodyplace.js")

		return

	case "/_smoke_frontmatter.js":
		// Front Matter の見た目（UT-845。4.335.0）。
		s.serveAsset(w, "collectfrontmatter.js")
		return

	case "/_smoke_ring.js":
		// 図の中のリンクのフォーカスの枠（UT-843。4.326.0）。
		s.serveAsset(w, "collectring.js")
		return

	case "/_smoke_comments.js":
		// コメントの位置と控え（UT-836。4.172.0）。
		s.serveAsset(w, "collectcomments.js")
		return

	case "/_smoke_style.js":
		// 図の見た目の設定（UT-835。4.172.0）。
		s.serveAsset(w, "collectstyle.js")
		return

	case "/_smoke_place.js":
		// 画像のある文書を開いたときの位置（UT-842。4.325.0）。
		s.serveAsset(w, "collectplace.js")
		return

	case "/_smoke_misc.js":
		// 処理系の動き・画面の枠・見出しの多い文書の速さ（UT-827〜UT-829。4.133.0）。
		s.serveAsset(w, "collectmisc.js")

		return

	case "/_config":
		// 部の名前・目印の鍵と、本番の関数に渡す入力（pageConfig。BR-054）。**期待値は渡さない。**
		w.Header().Set("Content-Type", "application/json")
		w.Write(s.config) //nolint:errcheck

		return

	case "/_lost":
		// 読めなかったファイルの知らせ（early.js）。どれが届いていないかは collect が見分ける。
		s.receiveLost(w, r)

		return

	case "/_result":
		s.receive(w, r)

		return
	}

	// **ローカル画像を配る**（AR-040, IMP-160）。renderer は画像の src を
	// /__local/<絶対パスをエスケープしたもの> へ書き換えるため（IMP-118）、
	// ここを配らないと検証用文書の画像がすべて 404 になる。
	//
	// **本物の assetsrv は使わない。** あちらは MIME の絞り込みや SVG の
	// 扱い（NFR-031）を持つが、ここで問うのは「読める画像は読め、無い画像は
	// 読めない」ことだけである。**判定を増やすと、配信側の不具合と
	// フロントエンドの不具合を切り分けられなくなる。**
	if strings.HasPrefix(r.URL.EscapedPath(), localurl.Prefix) {
		s.serveLocal(w, r)

		return
	}

	// 遅れて届く画像（place.go。UT-842。4.325.0）。
	if strings.HasPrefix(r.URL.Path, latePrefix) {
		serveLate(w, r)

		return
	}

	// Wails のバインディングは本物を配らず代役で済ませる（stub-app.js の注記）。
	if strings.HasPrefix(r.URL.Path, "/wailsjs/") {
		switch r.URL.Path {
		case "/wailsjs/runtime/runtime.js":
			s.serveAsset(w, "stub-runtime.js")
		default:
			s.serveAsset(w, "stub-app.js")
		}

		return
	}

	s.files.ServeHTTP(w, r)
}

// serveLocal は /__local/ のパスを解いてファイルを返す。
//
// **無いファイルは 404 のままにする。** 検証用文書はわざと失敗する画像を
// 含んでおり（testdata/smoke.md）、ここで代わりの画像を返してしまうと
// IMP-226 の検査が成立しない。
func (s *server) serveLocal(w http.ResponseWriter, r *http.Request) {
	path, ok := localurl.Decode(r.URL.EscapedPath())
	if !ok {
		http.NotFound(w, r)

		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)

		return
	}

	http.ServeContent(w, r, path, time.Time{}, bytes.NewReader(data))
}

func (s *server) serveAsset(w http.ResponseWriter, name string) {
	data, err := assets.ReadFile(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Write(data) //nolint:errcheck
}

func (s *server) receiveLost(w http.ResponseWriter, r *http.Request) {
	var lost []string
	if err := json.NewDecoder(r.Body).Decode(&lost); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	w.WriteHeader(http.StatusNoContent)

	select {
	case s.lost <- lost:
	default: // 受け取り側が終わっている。最後の結果（report.Lost）にも同じものが入る
	}
}

func (s *server) receive(w http.ResponseWriter, r *http.Request) {
	var got report
	if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	w.WriteHeader(http.StatusNoContent)

	select {
	case s.result <- got:
	default: // 2 通目は捨てる。最初の 1 通で判断する。
	}
}
