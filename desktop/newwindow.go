package desktop

import (
	"errors"
	"path/filepath"

	"github.com/kznagamori/go_MarkView/internal/applog"
	"github.com/kznagamori/go_MarkView/internal/filetree"
	"github.com/kznagamori/go_MarkView/internal/mdfile"
	"github.com/kznagamori/go_MarkView/internal/opener"
	"github.com/kznagamori/go_MarkView/internal/renderer"
	"github.com/kznagamori/go_MarkView/internal/session"
)

// 本ファイルは、もう 1 つの MarkView のウィンドウで開く操作を持つ（FR-054, IMP-196, IMP-312, IMP-310。4.186.0）。
//
// **いまのウィンドウは何も変えない。** 文書を開く処理（open）を呼ばないので、文書・履歴・target・監視・編集モードは
// 動かない。だから、編集モードの間も、編集欄が開いている間も断らない。
//
// **パスは、いまのウィンドウで開くときと同じ確かめを通す**（ツリーは filetree.Check、リンクは IMP-312 の解決）。起動する
// ものは opener.OpenNewWindow が決める（いま動いている MarkView だけ。NFR-035 の 5 つ目）。**利用者が項目を選んだときに
// だけ呼ばれる**——文書の中身や、文書を開いたことを契機に呼ばない（NFR-030）。

// OpenInNewWindow は、ツリーのファイルを、もう 1 つのウィンドウで開く（IMP-310, IMP-196, FR-054, FR-036）。
//
// 新しいウィンドウのツリールートは、いまのウィンドウと同じにする。ツリーに出ていないもの（ErrNotInTree）は何もしない。
func (a *App) OpenInNewWindow(path string) (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	root, checked, err := a.checkTreeIn(path, filetree.WantOpenable, false)
	if err != nil {
		return TreeActionDTO{Error: newTreeCheckErrorDTO(path, err)}
	}

	if err := a.openNewWindow(checked, root, ""); err != nil {
		// 確かめてから起動するまでの間に消えた。ツリーの検査の ErrMissing と同じ知らせにする。
		if errors.Is(err, opener.ErrNotFound) {
			return TreeActionDTO{Error: newTreeCheckErrorDTO(path, filetree.ErrMissing)}
		}
		return TreeActionDTO{Error: newWindowFailedDTO()}
	}
	return TreeActionDTO{}
}

// OpenLinkInNewWindow は、本文のリンクの先を、もう 1 つのウィンドウで開く（IMP-310, IMP-312, FR-054, FR-063）。
//
// 開くのは開けるファイルだけ。`#…` は、表示中の文書をその見出しから開く。Web のリンク・開けないファイル・ディレクトリでは
// 何もしない（画面が項目を出さないので、ふつうは届かない）。戻り値の Kind は external か error である。
func (a *App) OpenLinkInNewWindow(href string) (res LinkResultDTO) {
	defer recoverNewWindow(&res)

	href = renderer.WrittenHref(href)

	ref, err := parseLinkRef(href)
	if err != nil {
		return linkFailure(href, errLinkNotFound)
	}
	if ref.scheme != "" {
		return LinkResultDTO{Kind: linkExternal}
	}

	var target string
	if ref.path == "" { // 同じ文書の見出し（`#` だけなら文書の先頭）
		doc, showing, _ := a.shownDocument()
		if doc == nil || !showing {
			return linkFailure(href, errLinkNotFound)
		}
		target = doc.Path
	} else {
		abs, info, err := a.linkTarget(ref)
		if err != nil {
			return linkFailure(href, errLinkNotFound)
		}
		if info.IsDir() || !mdfile.IsOpenable(abs) {
			return LinkResultDTO{Kind: linkExternal}
		}
		target = session.ActualPath(abs)
	}

	if err := a.openNewWindow(target, a.treeRootFor(target), ref.fragment); err != nil {
		if errors.Is(err, opener.ErrNotFound) {
			return linkFailure(href, errLinkNotFound)
		}
		return LinkResultDTO{Kind: linkError, Error: newWindowFailedDTO()}
	}
	return LinkResultDTO{Kind: linkExternal}
}

// openNewWindow は、ずらす段数（UI-011）を添えて、もう 1 つの MarkView を起動する。
func (a *App) openNewWindow(path, treeRoot, anchor string) error {
	return opener.OpenNewWindow(opener.NewWindow{
		Path: path, TreeRoot: treeRoot, Anchor: anchor, Cascade: a.takeCascade(),
	})
}

// takeCascade は、次に開くウィンドウをずらす段数を返す（UI-011, IMP-193）。
//
// **開くたびに 1 段ずつ増やす。** このウィンドウの段数（App.cascade）に足すだけでは、続けて開いた 2 つが重なる。画面に収まら
// ない向きを 1 段目に戻すのは、受け取った側（session.CascadeShift）である。上限（session.MaxCascade）を超えたら 1 に戻す。位置を決めない OS（Linux）でも渡す（受け取った側が使わない）。
func (a *App) takeCascade() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.nextCascade++
	if a.nextCascade > session.MaxCascade {
		a.nextCascade = 1
	}
	return a.nextCascade
}

// treeRootFor は、リンク先を開く新しいウィンドウのツリールートを返す（FR-054, IMP-312）。
//
// いまのツリールートの中ならそのツリールート、外ならリンク先の親ディレクトリとする。
func (a *App) treeRootFor(target string) string {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, outside := session.DisplayPath(a.treeRoot, target); outside {
		return filepath.Dir(target)
	}
	return a.treeRoot
}

// newWindowFailedDTO は、新しいウィンドウを起動できなかったことを伝える（IMP-315, FR-110）。ステータスに出し、本文は残す。
func newWindowFailedDTO() *ErrorDTO {
	return &ErrorDTO{Kind: errKindNewWindowFailed, Message: "Failed to open a new window."}
}

// recoverNewWindow は、OpenLinkInNewWindow で回復したパニックを new-window-failed として返す（IMP-022, IMP-310）。
//
// **リンクをたどる操作の回復（recoverLink）を使わない。** あちらは状態画面へ移るが、この操作はいまのウィンドウを変えない。
func recoverNewWindow(res *LinkResultDTO) {
	if r := recover(); r != nil {
		applog.Recovered("app.newwindow", r)
		*res = LinkResultDTO{Kind: linkError, Error: newWindowFailedDTO()}
	}
}
