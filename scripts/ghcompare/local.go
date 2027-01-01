package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/kznagamori/go_MarkView/internal/localurl"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// 本ファイルは、比べる相手の MarkView のページを立てる（BR-055）。**本物のフロントエンド（index.html・CSS・js/）を
// そのまま起動し**、GitHub view を入れた設定で文書を開かせる。文書は本物の renderer で変換する。
//
// **Wails が作るモジュール（frontend/wailsjs/。wails build が毎回生成し、gitignore の対象）は配らず、代役を配る**
// （描画スモークと同じ理由。ビルドしていない作業ツリーでも動かす）。代役が出す名前は、フロントエンドのソースが
// 参照している名前を読んで決める——名前を書き写すと、関数を足したときに読み込みごと失敗する。

// localPage は立てたページ。
type localPage struct {
	server *http.Server
	base   string // http://127.0.0.1:<port>
}

// serveLocal はページを立てる。frontend は frontend/ のディレクトリ、doc は比べる Markdown の文書。
func serveLocal(frontend, doc string) (*localPage, error) {
	source, err := os.ReadFile(doc)
	if err != nil {
		return nil, fmt.Errorf("文書を読めない: %w", err)
	}
	abs, err := filepath.Abs(doc)
	if err != nil {
		return nil, err
	}
	key, err := refKey()
	if err != nil {
		return nil, err
	}
	result, err := renderer.New().Render(source, renderer.Options{BaseDir: filepath.Dir(abs), RefKey: key})
	if err != nil {
		return nil, fmt.Errorf("文書を変換できない: %w", err)
	}

	index, err := os.ReadFile(filepath.Join(frontend, "index.html"))
	if err != nil {
		return nil, fmt.Errorf("index.html を読めない: %w", err)
	}
	app, events, err := stubNames(filepath.Join(frontend, "js"))
	if err != nil {
		return nil, err
	}

	state, err := json.Marshal(documentState(result, key, abs, len(source)))
	if err != nil {
		return nil, err
	}
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	text := func(path, kind, body string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte(body))
		})
	}
	text("/_ghcompare.html", "text/html; charset=utf-8", string(index))
	text("/_ghcompare_state.js", "text/javascript", "window.__ghcompareState = "+string(state)+";")
	text("/wailsjs/go/desktop/App.js", "text/javascript", appStub(app))
	text("/wailsjs/runtime/runtime.js", "text/javascript", runtimeStub(events))
	mux.HandleFunc(localurl.Prefix, func(w http.ResponseWriter, r *http.Request) {
		// 本文の画像（IMP-118 の /__local/）。**リポジトリの中のファイルだけを返す**
		path, ok := localurl.Decode(r.URL.EscapedPath())
		if rel, err := filepath.Rel(root, path); !ok || err != nil || strings.HasPrefix(rel, "..") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, path)
	})
	mux.Handle("/", http.FileServer(http.Dir(frontend)))

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	page := &localPage{server: &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}, base: "http://" + listener.Addr().String()}
	go func() { _ = page.server.Serve(listener) }()

	// index.html の main.js の前に、起動時の状態を置く
	const mainTag = `<script type="module" src="js/main.js"></script>`
	if !strings.Contains(string(index), mainTag) {
		page.close()
		return nil, fmt.Errorf("index.html に %s が無い", mainTag)
	}
	text("/_ghcompare_page.html", "text/html; charset=utf-8",
		strings.Replace(string(index), mainTag, `<script src="/_ghcompare_state.js"></script>`+mainTag, 1))
	return page, nil
}

// url はテーマ（light / dark）で開くページの URL を返す。
func (p *localPage) url(theme string) string { return p.base + "/_ghcompare_page.html?theme=" + theme }

func (p *localPage) close() { _ = p.server.Close() }

// documentState は GetInitialState の代役が返す値（InitialStateDTO の形。IMP-303）。**GitHub view を入れ、ペインを隠す**
// （本文の幅を GitHub に合わせやすくするため）。テーマは開くときの URL の theme で決める（代役が差し替える）。
func documentState(result renderer.Result, key, path string, size int) map[string]any {
	return map[string]any{
		"config": map[string]any{
			"theme": "light", "outlineVisible": false, "fileTreeVisible": false, "outlineWidth": 240, "fileTreeWidth": 260,
			"treeShowDiagrams": true, "treeShowImages": false, "lineNumbers": false, "frontMatter": "hidden",
			"pngScale": 2, "pngTransparent": false, "treeSortKey": "name", "treeSortDesc": false, "gitHubView": true,
		},
		"extensions": map[string]any{"markdown": []string{".md"}, "diagrams": []string{}, "images": []string{}},
		"history":    map[string]any{"canBack": false, "canForward": false, "seq": 0},
		"treeRoot":   "",
		"document": map[string]any{
			"path": path, "displayPath": filepath.Base(path), "name": filepath.Base(path), "outsideTree": true,
			"html": result.HTML, "headings": result.Headings, "lineCount": 1, "encoding": "UTF-8",
			"needsMermaid": result.NeedsMermaid, "needsKaTeX": result.NeedsKaTeX, "needsPlantUML": result.NeedsPlantUML,
			"needsWaveDrom": result.NeedsWaveDrom, "scroll": map[string]any{"mode": "top", "anchor": "", "top": 0},
			"warnings": []string{}, "sameDocument": false, "trigger": "open", "refKey": key, "editable": false,
			"editMode": false, "editSeq": 1, "kind": "markdown", "fileSize": size, "noDiagrams": false, "textRefs": false, "docSeq": 1,
		},
		"stateKind": "", "error": nil, "pngMaxPixels": 1 << 26, "pngMaxSide": 32767,
	}
}

func refKey() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var (
	appCall     = regexp.MustCompile(`\bApp\.([A-Z][A-Za-z0-9]*)\b`)
	runtimeLine = regexp.MustCompile(`import\s*\{([^}]*)\}\s*from\s*"\.\./wailsjs/runtime/runtime\.js"`)
)

// stubNames は、フロントエンドのソースが参照している App のメソッドと、runtime から取り込む名前を集める。
func stubNames(dir string) (app, runtimeNames []string, err error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.js"))
	if err != nil {
		return nil, nil, err
	}
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, nil, err
		}
		for _, m := range appCall.FindAllStringSubmatch(string(b), -1) {
			if !slices.Contains(app, m[1]) {
				app = append(app, m[1])
			}
		}
		for _, m := range runtimeLine.FindAllStringSubmatch(string(b), -1) {
			for _, name := range strings.Split(m[1], ",") {
				if name = strings.TrimSpace(name); name != "" && !slices.Contains(runtimeNames, name) {
					runtimeNames = append(runtimeNames, name)
				}
			}
		}
	}
	if !slices.Contains(app, "GetInitialState") {
		return nil, nil, fmt.Errorf("frontend/js に App.GetInitialState の呼び出しが無い（%s）", dir)
	}
	return app, runtimeNames, nil
}

// appStub は wailsjs/go/desktop/App.js の代役を作る。GetInitialState はページの状態を返し、テーマを URL の theme に
// する。ほかは何もしない（null で解決する）。
func appStub(names []string) string {
	var b strings.Builder
	b.WriteString("// ghcompare の代役（BR-055）。scripts/ghcompare/local.go が作る\n")
	b.WriteString("const theme = new URLSearchParams(location.search).get(\"theme\") === \"dark\" ? \"dark\" : \"light\";\n")
	for _, name := range names {
		if name == "GetInitialState" {
			b.WriteString("export function GetInitialState() { const s = structuredClone(window.__ghcompareState); s.config.theme = theme; return Promise.resolve(s); }\n")
			continue
		}
		fmt.Fprintf(&b, "export function %s() { return Promise.resolve(null); }\n", name)
	}
	return b.String()
}

// runtimeStub は wailsjs/runtime/runtime.js の代役を作る。購読は何もせず、外す関数を返す。
func runtimeStub(names []string) string {
	var b strings.Builder
	b.WriteString("// ghcompare の代役（BR-055）。scripts/ghcompare/local.go が作る\n")
	for _, name := range names {
		fmt.Fprintf(&b, "export function %s() { return () => {}; }\n", name)
	}
	return b.String()
}
