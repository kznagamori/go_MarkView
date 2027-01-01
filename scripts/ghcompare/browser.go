package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/net/websocket"
)

// 本ファイルは、Chromium 系のブラウザをヘッドレスで起動し、DevTools の口でページを開いてスクリプトを動かす（BR-055）。
//
// **描画スモーク（BR-054）と同じく Chromium 系を使う**——Windows の WebView2 と同じエンジンである。描画スモークと違い、
// GitHub の実物のページ（別のオリジン）でスクリプトを動かすため、ページへ結果を POST させる形は取れない。DevTools の
// Runtime.evaluate で動かして値を受け取る。**GitHub へはログインせずに開く**（毎回空のプロファイルで起動する）。

// ErrNoBrowser はヘッドレスブラウザが見つからないことを表す（IMP-021）。
var ErrNoBrowser = errors.New("no Chromium-based browser found")

// findBrowser は使うブラウザの実行ファイルを探す。明示指定 → 環境変数（描画スモークと同じ MARKVIEW_SMOKE_BROWSER）→
// OS ごとの既定の順。
func findBrowser(explicit string) (string, error) {
	if explicit == "" {
		explicit = os.Getenv("MARKVIEW_SMOKE_BROWSER")
	}
	if explicit != "" {
		if path, err := exec.LookPath(explicit); err == nil {
			return path, nil
		}
		return "", fmt.Errorf("%w: %s", ErrNoBrowser, explicit)
	}
	for _, name := range browserCandidates() {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("%w: -browser か MARKVIEW_SMOKE_BROWSER で指定できる", ErrNoBrowser)
}

func browserCandidates() []string {
	if runtime.GOOS != "windows" {
		return []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable"}
	}
	var list []string
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		if base != "" {
			list = append(list,
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return append(list, "msedge.exe", "chrome.exe")
}

// devtools は起動したブラウザの 1 つのタブとの接続。
type devtools struct {
	cmd     *exec.Cmd
	profile string
	conn    *websocket.Conn
	id      int
}

// openBrowser はブラウザをヘッドレスで起動し、最初のタブへつなぐ。幅と高さは CSS の px。
func openBrowser(path string, width, height int) (*devtools, error) {
	profile, err := os.MkdirTemp("", "markview-ghcompare-")
	if err != nil {
		return nil, fmt.Errorf("一時プロファイルを作れない: %w", err)
	}
	d := &devtools{profile: profile}

	d.cmd = exec.Command(path, "--headless=new", "--disable-gpu", "--no-sandbox", "--disable-dev-shm-usage", "--no-first-run",
		"--no-default-browser-check", "--disable-extensions", "--force-device-scale-factor=1", "--lang=ja",
		"--remote-debugging-port=0", "--remote-allow-origins=*",
		fmt.Sprintf("--window-size=%d,%d", width, height), "--user-data-dir="+profile, "about:blank")
	if err := d.cmd.Start(); err != nil {
		d.close()
		return nil, fmt.Errorf("ブラウザを起動できない (%s): %w", path, err)
	}

	port, err := waitPort(profile)
	if err != nil {
		d.close()
		return nil, err
	}
	target, err := pageTarget(port)
	if err != nil {
		d.close()
		return nil, err
	}
	config, err := websocket.NewConfig(target, "http://127.0.0.1/")
	if err == nil {
		d.conn, err = websocket.DialConfig(config)
	}
	if err != nil {
		d.close()
		return nil, fmt.Errorf("DevTools につながらない: %w", err)
	}
	d.conn.MaxPayloadBytes = 1 << 28

	_, err = d.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": width, "height": height, "deviceScaleFactor": 1, "mobile": false})
	if err != nil {
		d.close()
		return nil, err
	}
	return d, nil
}

// waitPort は、ブラウザがプロファイルに書く DevToolsActivePort から口の番号を読む（起動から最大 15 秒）。
func waitPort(profile string) (string, error) {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort")); err == nil {
			if port := strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0]); port != "" {
				return port, nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "", errors.New("ブラウザの DevTools の口が開かない")
}

// pageTarget はタブの一覧から、ページの websocket の URL を返す。
func pageTarget(port string) (string, error) {
	res, err := http.Get("http://127.0.0.1:" + port + "/json/list")
	if err != nil {
		return "", fmt.Errorf("タブの一覧を読めない: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck

	var tabs []struct{ Type, WebSocketDebuggerURL string }
	if err := json.NewDecoder(res.Body).Decode(&tabs); err != nil {
		return "", fmt.Errorf("タブの一覧を読めない: %w", err)
	}
	for _, t := range tabs {
		if t.Type == "page" && t.WebSocketDebuggerURL != "" {
			return t.WebSocketDebuggerURL, nil
		}
	}
	return "", errors.New("ブラウザにタブが無い")
}

// call は DevTools の命令を 1 つ送り、結果を待つ。途中に届く通知（id の無いもの）は読み捨てる。
func (d *devtools) call(method string, params map[string]any) (json.RawMessage, error) {
	d.id++
	if err := websocket.JSON.Send(d.conn, map[string]any{"id": d.id, "method": method, "params": params}); err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	for {
		var m struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := websocket.JSON.Receive(d.conn, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", method, err)
		}
		if m.ID != d.id {
			continue
		}
		if m.Error != nil {
			return nil, fmt.Errorf("%s: %s", method, m.Error)
		}
		return m.Result, nil
	}
}

// open はテーマ（light / dark。prefers-color-scheme）を当ててから URL を開き、読み込みが終わるまで待つ。
func (d *devtools) open(url, theme string) error {
	features := []map[string]string{{"name": "prefers-color-scheme", "value": theme}}
	if _, err := d.call("Emulation.setEmulatedMedia", map[string]any{"features": features}); err != nil {
		return err
	}
	if _, err := d.call("Page.navigate", map[string]any{"url": url}); err != nil {
		return err
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(300 * time.Millisecond)
		state, err := d.eval(`document.readyState === "complete" && location.href !== "about:blank" ? "ok" : ""`)
		if err == nil && state == "ok" {
			return nil
		}
	}
	return fmt.Errorf("ページを読み込めない: %s", url)
}

// eval は式（Promise なら待つ）を評価し、文字列で受け取る。文字列でない値は JSON にする。
func (d *devtools) eval(expr string) (string, error) {
	raw, err := d.call("Runtime.evaluate", map[string]any{"expression": expr, "awaitPromise": true, "returnByValue": true})
	if err != nil {
		return "", err
	}
	var r struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", err
	}
	if r.ExceptionDetails != nil {
		return "", fmt.Errorf("ページのスクリプトが失敗した: %s", r.ExceptionDetails)
	}
	if s, ok := r.Result.Value.(string); ok {
		return s, nil
	}
	b, err := json.Marshal(r.Result.Value)
	return string(b), err
}

// close はブラウザを止め、プロファイルを消す。
func (d *devtools) close() {
	if d.conn != nil {
		_ = d.conn.Close()
	}
	if d.cmd != nil && d.cmd.Process != nil {
		// Windows では子プロセス（描画など）ごと止める。親だけを止めるとプロファイルをつかんだまま残る
		if runtime.GOOS == "windows" {
			_ = exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(d.cmd.Process.Pid)).Run()
		}
		_ = d.cmd.Process.Kill()
		_ = d.cmd.Wait()
	}
	// ブラウザの子プロセスが手放すまで、少し待ってから消す
	for range 20 {
		if os.RemoveAll(d.profile) == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}
