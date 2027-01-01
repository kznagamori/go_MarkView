package desktop

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/kznagamori/go_MarkView/internal/applog"
	"github.com/kznagamori/go_MarkView/internal/document"
	"github.com/kznagamori/go_MarkView/internal/mdfile"
	"github.com/kznagamori/go_MarkView/internal/pngsave"
	"github.com/kznagamori/go_MarkView/internal/session"
)

// 本ファイルは図の PNG 保存のバインドメソッドを持つ（IMP-197, IMP-310。FR-123。4.116.0）。
//
// **判断は internal にある**——確かめ（pngsave.Check。IMP-185）・名前と書き込み方（pngsave.DefaultName /
// EnsureExt / Plan。IMP-186）・書き込み（document.Create / Replace。IMP-107）・同じファイルか
// （session.SameFile。IMP-191）。ここはファイルシステムの問い合わせ（os.Lstat）と呼び出しと Wails の
// 保存ダイアログだけにする（IMP-012, UT-002）。
//
// **保存先のパスをフロントエンドから受け取らず、返さない**（返すのはベース名だけ。FR-123, IMP-300 の 3）。
// 保存先は Go 側が OS の保存ダイアログで得る。初めのディレクトリとファイル名も、Go 側が画面の対象
// （target）から決める。kind と number はファイル名を組み立てるためだけに使い、どの図かを Go 側で
// 確かめない（Go は描いた図を持たない）。**保存先のパスをディスクに書かず、ログにも出さない**（NFR-042）。
//
// **ioMu を取らない**（表示中の文書の読み書きではない。IMP-190）。mu は手順 1・4・6 で短く取るだけで、
// **保存ダイアログを出している間と書き込みの間は持たない**（ダイアログは利用者が閉じるまで戻らない。
// IMP-024）。**書き込み（手順 9）の間だけ pngMu を取る**——終了処理がその終わりを待てるように（IMP-194）。

// errPNGInvalid は、受け取った画像を確かめて拒んだことを表す（png-invalid。IMP-197 の手順 2・3, IMP-315）。
// kind が不正・number が負・base64 が長すぎる・base64 の誤り。pngsave.ErrInvalid / ErrTooLarge も同じ種別。
var errPNGInvalid = errors.New("the image is not valid")

// errPNGSameFile は、選んだ場所が表示中の文書そのものであることを表す（png-same-file。IMP-197 の手順 8）。
var errPNGSameFile = errors.New("the destination is the open document")

// pngFilters は保存ダイアログのファイルの種類（IMP-197 の手順 5。FR-123 の「ファイルの種類の選択は PNG
// だけ」）。名前は英語とする（UI-024。ファイル選択ダイアログの openDialogFilters と同じ書き方）。
var pngFilters = []runtime.FileFilter{{DisplayName: "PNG image", Pattern: "*.png"}}

// SaveDiagramPNG は、フロントエンドが作った図の PNG を、OS の保存ダイアログで選んだ場所へ保存する
// （IMP-310, IMP-197, FR-123, NFR-030, NFR-031）。
//
// docSeq は画像を作った文書の版（DocumentDTO.DocSeq）、kind は "mermaid" / "plantuml" / "wavedrom"、number は
// 目印の番号（0 起点）、data は PNG の base64（data: の接頭辞なし）。
//
// **画像を確かめてから保存ダイアログを出す**（保存先のパスをフロントエンドへ返さないため）。**画像を作った
// 文書と画面の文書が違えば（docSeq が App.docSeq と違う、または状態画面へ移った）、書かずに Canceled を
// 返す**——入口・保存ダイアログを出す直前・閉じた後の 3 回確かめる（手順 1・4・6）。同じ文書の再描画では
// docSeq が変わらず、保存を続ける（FR-123）。
//
// **保存は 1 つずつだが、錠で拒まない**——文書の切り替えで取りやめた保存は、フロントエンドが結果を待たずに
// 次の保存を始めてよい（IMP-310, IMP-254）。取りやめた方は 1・4・6 のどれかで Canceled になり、その
// png:dialog は運ぶ docSeq でフロントエンドが見分ける（IMP-320）。
//
// 入口で recover する（IMP-022）。回復したパニックは png-failed（IMP-310, IMP-315）。
//
// **どの終わり方でも、結果を返し終えた後に Go が使い終えたメモリを OS へ返す**（releaseAfterSave。NFR-020 の
// 例外の「保存を終えたら元に戻ること」。利用者の判断。4.126.0）。
func (a *App) SaveDiagramPNG(docSeq uint64, kind string, number int, data string) (res SavePNGResultDTO) {
	defer releaseAfterSave()
	defer recoverPNG(&res)

	// 1. 画像を作った文書をまだ表示しているか。違えば知らせずに取りやめる。
	if !a.pngStillShown(docSeq) {
		return pngCanceled()
	}

	// 2・3. 種類と番号、base64 の長さ（復号の前）、PNG の中身を確かめる。mu の外で行う。
	png, err := decodePNG(kind, number, data)
	if err != nil {
		return SavePNGResultDTO{Error: newPNGErrorDTO("", err)}
	}

	// 4. 確かめている間に文書が切り替わっていないかを、同じ錠の中で確かめ直し、target を控えて、初めの
	// ディレクトリとファイル名を決める。切り替わった後の文書のディレクトリと名前でダイアログを出さない。
	dest, ok := a.pngDestination(docSeq, kind, number)
	if !ok {
		return pngCanceled()
	}

	// 5. png:dialog を送ってから保存ダイアログを出す。エラーは dialog-failed（まだ何も書いていない。4.130.0。
	// BUG-067）、空文字（取り消し）は Canceled。
	path, err := a.showPNGDialog(docSeq, dest)
	if err != nil {
		return SavePNGResultDTO{Error: newDialogFailedDTO()}
	}
	if path == "" {
		return pngCanceled()
	}

	// 6. ダイアログを出している間に文書が切り替わっていたら書かない（初めの名前とディレクトリが、切り替わる
	// 前の文書のものだったため。FR-123）。ほかのダイアログが重なって出ても、ここで止まる（IMP-197）。
	if !a.pngStillShown(docSeq) {
		return pngCanceled()
	}

	// 7. .png で終わらなければ足す（notes.md は notes.md.png。文書を PNG で上書きしない）。
	path, added := pngsave.EnsureExt(path)
	name := filepath.Base(path)

	// 8. 表示中の文書そのものへは保存しない（4 で控えた target と比べる）。
	if session.SameFile(path, dest.target) {
		return SavePNGResultDTO{Error: newPNGErrorDTO(name, errPNGSameFile)}
	}

	// 9. 書き込み方を決めて書く。
	if err := a.writePNG(path, added, png); err != nil {
		return SavePNGResultDTO{Error: newPNGErrorDTO(name, err)}
	}

	// 10. 成功。返すのはベース名だけ。
	return SavePNGResultDTO{Saved: true, Name: name}
}

// pngDest は保存ダイアログの初めの場所と、表示中の文書（IMP-197 の手順 4 で控えた target）。
type pngDest struct {
	target string // 画面の対象（表示中の文書）。手順 8 で保存先と比べる
	dir    string // 初めのディレクトリ（表示中の文書のディレクトリ。前回のディレクトリは覚えない。NFR-042）
	name   string // 初めのファイル名（pngsave.DefaultName）
}

// pngStillShown は、docSeq の文書をまだ表示しているかを返す（IMP-197 の手順 1・6）。
//
// **docSeq で比べ、RefKey では比べない**——RefKey は同じ文書の再描画でも変わるが、保存は同じ文書の
// 再描画では続ける（FR-123）。状態画面へ移ると docSeq が増え、showing も偽になる（IMP-192）。
func (a *App) pngStillShown(docSeq uint64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.showing && a.docSeq == docSeq
}

// pngDestination は手順 4 を行う（IMP-197）。**手順 1 と同じことを同じ錠の中でもう一度確かめ**、target を
// 控え、初めのディレクトリとファイル名を決める。切り替わっていれば ok は偽。
//
// 表示中の文書の種類（1 ファイル 1 図の Mermaid ファイルと WaveDrom ファイルなら `<文書名>.png`。FR-026, FR-151,
// IMP-186）は current から読む——
// showing が真なら current が画面の文書である（IMP-190）。設定は読まない（倍率と背景はフロントエンドが
// 画像を作るときに使い終えている）。
func (a *App) pngDestination(docSeq uint64, kind string, number int) (pngDest, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.showing || a.docSeq != docSeq || a.target == "" {
		return pngDest{}, false
	}

	single := a.current != nil &&
		(a.current.Kind == mdfile.KindMermaid || a.current.Kind == mdfile.KindWaveDrom)
	return pngDest{
		target: a.target,
		dir:    filepath.Dir(a.target),
		name:   pngsave.DefaultName(filepath.Base(a.target), kind, number, single),
	}, true
}

// showPNGDialog は png:dialog を送ってから OS の保存ダイアログを出す（IMP-197 の手順 5, IMP-320）。
// 取り消したら空文字を返す。**mu を持たずに呼ぶ**（利用者が閉じるまで戻らない）。
//
// **初めのディレクトリは session.DialogDir を通す**（IMP-198。4.130.0。BUG-067）——無ければ（消された）空になり、
// OS の既定から始まる。Wails v2.15.0 の runtime.SaveFileDialog は、無いディレクトリとリンクを渡すと、
// ダイアログを出さずにエラーを返す（v1.2.0-rc.5 までは、ジャンクションの中の文書で保存ダイアログが出なかった）。
// **Wails のランタイムを ctx が nil のまま呼ばない**（log.Fatalf でプロセスが終わる。bind.go）。
func (a *App) showPNGDialog(docSeq uint64, dest pngDest) (string, error) {
	ctx := a.context()
	if ctx == nil {
		return "", errors.New("the window is not ready")
	}

	// 受け取った docSeq を運ぶ（4.117.0）。フロントエンドは、今の保存の docSeq と同じときだけ
	// Preparing the PNG... を消す（取りやめた保存の知らせで、次の保存の知らせを消さない。IMP-254）。
	a.emit(eventPNGDialog, docSeq)

	return runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{
		DefaultDirectory:     session.DialogDir(dest.dir),
		DefaultFilename:      dest.name,
		Filters:              pngFilters,
		CanCreateDirectories: true,
	})
}

// decodePNG は手順 2・3 を行う（IMP-197, IMP-185）。種類と番号を確かめ、**base64 の長さを
// pngsave.MaxBase64Len と比べてから**復号し（復号に使うメモリを縛る。NFR-020）、pngsave.Check で
// 署名・IHDR・一辺と面積を確かめる。失敗は png-invalid になるエラー。
func decodePNG(kind string, number int, data string) ([]byte, error) {
	if !pngsave.ValidKind(kind) || number < 0 {
		return nil, errPNGInvalid
	}
	if int64(len(data)) > pngsave.MaxBase64Len {
		return nil, errPNGInvalid
	}

	png, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, errPNGInvalid
	}
	if _, _, err := pngsave.Check(png); err != nil {
		return nil, err // pngsave.ErrInvalid / ErrTooLarge（どちらも png-invalid）
	}

	return png, nil
}

// writePNG は手順 9 を行う（IMP-197, IMP-186, IMP-107）。os.Lstat で何かあるか（リンクも「ある」）を見て、
// **pngsave.Plan に書き込み方を決めさせ**（.png を足した名前が既にあれば pngsave.ErrExists）、**pngMu を
// 取って** document.Replace（読み取り専用は置き換えない・リンクは実体・権限は元のまま）か
// document.Create（0666 から umask を引いた権限）を呼ぶ。どちらも一時ファイルを残さない（NFR-031）。
//
// **pngMu を持っている間に ioMu と mu を取らない**（終了処理は ioMu → pngMu → mu の順に取る。IMP-190）。
func (a *App) writePNG(path string, added bool, png []byte) error {
	// 「存在しない」以外の失敗（上位のディレクトリを辿れないなど）も「無い」として Create へ渡す——Create が
	// もう一度 Lstat し、Replace と同じ規則でエラーを分ける（IMP-107）。
	_, lerr := os.Lstat(path)
	action, err := pngsave.Plan(added, lerr == nil)
	if err != nil {
		return err
	}

	a.pngMu.Lock()
	defer a.pngMu.Unlock()

	if action == pngsave.ActionReplace {
		return document.Replace(path, png)
	}
	return document.Create(path, png)
}

// pngReleaseDelay は、SaveDiagramPNG が戻ってから、Go が使い終えたメモリを OS へ返すまでの間（releaseAfterSave）。
const pngReleaseDelay = time.Second

// releaseAfterSave は、SaveDiagramPNG が結果を返し終えた後に、Go が使い終えたメモリを OS へ返す
// （debug.FreeOSMemory。GC を走らせてから返す。NFR-020 の例外。利用者の判断。4.126.0）。
//
// 受け取った base64（6,200 万画素の図で約 5 MB）と復号したバイト列は、保存を終えると Go のゴミになるが、手元で
// 何もしていない間は GC が走らず、W1 で 110 秒たっても 36 MB がヒープに残り、MarkView のプロセスは 60 → 127 MB の
// まま戻らなかった（90.6.5 の PNG の上限の行の実測。2026-12-07）。**戻る前ではなく、少し後に呼ぶ**——Wails が引数の文字列と
// メッセージを手放すのは、バインドメソッドが戻って応答を送った後である。間を置いて別のゴルーチンで呼ぶため、
// 結果を返すのは遅れない。保存が続いても、そのたびに呼ぶだけで害は無い。
// 残る約 29 MB は Go のヒープの外（WebView2 からメッセージを受けたときのネイティブのメモリと見立てる）で、Go からは
// 返せない（NFR-020 の例外に書く）。
func releaseAfterSave() {
	time.AfterFunc(pngReleaseDelay, debug.FreeOSMemory)
}

// recoverPNG は、SaveDiagramPNG で回復したパニックを png-failed として返す（IMP-022, IMP-310, IMP-315）。
// pngMu は writePNG が defer で解く。
func recoverPNG(res *SavePNGResultDTO) {
	if r := recover(); r != nil {
		applog.Recovered("app.png", r)
		*res = SavePNGResultDTO{Error: newPNGErrorDTO("", fmt.Errorf("%w: %v", errPanic, r))}
	}
}
