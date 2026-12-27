// navigate.js — 文書を開く経路と、結果の反映（IMP-250, IMP-308, IMP-305, IMP-311, IMP-315）。
//
// ダイアログ・ツリー・リンク・履歴・再読み込み・確認画面の Open anyway から Go を呼び、戻り値
// （OpenResultDTO / LinkResultDTO）とイベントの DocumentDTO / ErrorDTO を画面へ落とす。**状態画面を
// 出すのはこのモジュールの enterStateScreen だけとする**（IMP-250）。
//
// main.js（起動・購読・ショートカット・ダイアログの配線）が 400 行の目安（IMP-011）を超えたため分けた。
// **このモジュールは main.js を import しない**（main.js が配線のためにここを import する）。

import { holdIfEditing, refuseIfEditing } from "./blockedit.js";
import * as api from "./api.js";
import { leaveDocument } from "./docswitch.js";
import { loadTreeRoot, markSelected, revealCurrent } from "./filetree.js";
import { observeHeadings, renderOutline } from "./outline.js";
import { showStateScreen } from "./overlay.js";
import { readingPlace } from "./readpos.js";
import { state } from "./state.js";
import { updateStatus, notifyError } from "./status.js";
import { $ } from "./util.js";
import { focusViewer, renderDocument, scrollToAnchor } from "./viewer.js";
import { flushZoom } from "./zoom.js";

// ErrorDTO.Kind と状態画面の対応（IMP-315 の「表示先」）。
// ここにない Kind はステータス領域に 1 行で出す。
const STATE_SCREENS = {
  "needs-confirm": "confirm-large",
  "too-large": "too-large",
  "render-error": "render-error",
};

// isStateScreenError は、error が状態画面へ出す種別かを返す（IMP-315）。
export function isStateScreenError(error) {
  return Boolean(error) && Object.prototype.hasOwnProperty.call(STATE_SCREENS, error.kind);
}

// showDocument は本文を描画し、ツリーの選択と展開を合わせる（DSP-331）。
//
// **描画とツリーの追随を 1 か所にまとめる。** 経路ごとに呼び分けると、
// どれか 1 つで追随を書き忘れたときに気付けない。
//
// **経路を開くのは、表示する文書が替わったときだけとする**（FR-014, FR-032, IMP-211。BUG-101）。同じ文書の再描画（更新の
// 検知・編集モードの書き込み）で開くと、利用者が閉じたフォルダが、保存のたびに開き直してスクロールする。F5 では、ツリーを
// 読み直す側（loadTreeRoot）が開く。
export function showDocument(doc) {
  renderDocument(doc);
  if (doc.sameDocument) markSelected();
  else revealCurrent();
}

// showError は ErrorDTO を表示先へ振り分ける（IMP-315）。
export function showError(error) {
  if (!error) return;

  const screen = STATE_SCREENS[error.kind];
  if (screen) {
    enterStateScreen(screen, error);
    return;
  }

  notifyError(error);
}

// enterStateScreen は状態画面へ移る（IMP-250, DSP-302, FR-016）。
//
// **状態画面を出すのはここだけとする**（起動時・OpenResultDTO・LinkResultDTO・error イベント。
// IMP-250, IMP-320）。error イベントで届いた状態画面の種別も同じく扱う——Go 側は既に状態画面へ
// 移っており（IMP-192）、ステータスに出すだけでは画面が前の文書のまま残る。
//
// 順序は IMP-250 のとおり: leaveDocument → state.doc を空にして state.target を入れる → 状態画面を
// 出す → アウトラインを空にする（No headings。UI-052。v1.2.0-rc.5 までは前の文書の見出しが残っていた。BUG-066）→
// ステータスとツリーの強調を合わせる。**状態画面の間のステータスの左とツリーの強調は、画面の
// 対象（state.target）から決める**（DSP-302）。v1.0.0 は state.doc を残しており、前の文書のパスと
// 強調が残っていた（BUG-012）。
//
// **先頭で docswitch.js の leaveDocument を呼ぶ**——状態画面へ移ることは文書の切り替えであり
// （1.7, DSP-352）、renderDocument の手順 0a と同じ後始末を通す（IMP-250）。
export function enterStateScreen(kind, error) {
  leaveDocument();
  state.doc = null;
  state.target = screenTarget(kind, error);

  showStateScreen(kind, withConfirm(error));
  // 倍率が大きいと、本文ペインより高くなってスクロールする（DSP-180）。前の文書の位置を残さず、上から見せる
  $("viewer").scrollTop = 0;
  renderOutline([]);
  observeHeadings($("markdown"), []);
  updateStatus();
  revealCurrent();
  // 文書を表示したときと同じく、本文ペインへフォーカスを移す（UI-051。BUG-102）。移さないと、本文のリンクから来たときに
  // フォーカスがどこにも無くなり、収まらない状態画面を PageDown で動かせない
  focusViewer();
}

// openViaDialog はファイル選択ダイアログから開く（FR-010）。
export async function openViaDialog() {
  // 編集欄が開いている間は文書を開かない（FR-140 の表の「拒む」。IMP-264）
  if (refuseIfEditing()) return;
  await recordScroll();
  handleResult(await api.openFileDialog());
}

// reloadCurrent は画面の対象を読み直す（FR-015）。
export async function reloadCurrent() {
  // 編集欄が開いている間は文書を開かない（FR-140 の表の「拒む」。IMP-264）
  if (refuseIfEditing()) return;
  await recordScroll();
  handleResult(await api.reload());

  // **ツリーも読み直す**（FR-035 の 2 番目の契機。IMP-240）。
  //
  // Reload() は画面の対象を開き直すだけでツリーに触れない（IMP-310）ため、
  // ここで続けて呼ぶ。**文書の再読み込みが失敗しても行う**——FR-035 が契機と
  // 定めているのは「再読み込み操作を行ったとき」であり、その成否ではない。
  await loadTreeRoot(state.treeRoot);
}

// goBack / goForward は表示履歴をたどる（FR-051, UI-090）。
//
// **ツールバーの戻る・進むのボタン・Alt+← / Alt+→・マウスのサイドボタンの 3 つが、この同じ入口を通る**
// （IMP-244。4.75.0。v1.1.0 はボタンが無く、キーだけだった）。端に居るときは document も error も null が
// 返り、表示は変わらない（IMP-308）。開けなかった項目は Go 側が履歴から取り除き、Error が返る（BUG-023。
// IMP-191）。ボタンの淡色は戻り値ではなく history:changed で決まる（IMP-323）。
export async function goBack() {
  // 編集欄が開いている間は文書を開かない（FR-140 の表の「拒む」。IMP-264）
  if (refuseIfEditing()) return;
  await recordScroll();
  handleResult(await api.historyBack());
}

export async function goForward() {
  // 編集欄が開いている間は文書を開かない（FR-140 の表の「拒む」。IMP-264）
  if (refuseIfEditing()) return;
  await recordScroll();
  handleResult(await api.historyForward());
}

// openFromTree はツリーで選ばれたファイルを開く（FR-033）。
// **ツリールートは変わらない**（FR-030）。判断は Go 側にある。
export async function openFromTree(path) {
  // 編集欄が開いている間は文書を開かない（FR-140 の表の「拒む」。IMP-264）
  if (refuseIfEditing()) return;
  await recordScroll();
  handleResult(await api.openFromTree(path));
}

// followLink は本文中のリンクをたどる（FR-050, IMP-330）。
//
// 判断は Go 側にある。ここは結果を描画へ落とすだけとする。
export async function followLink(href) {
  // 編集欄が開いている間は文書を開かない（FR-140 の表の「拒む」。IMP-264）
  if (refuseIfEditing()) return;
  await recordScroll();
  handleLink(await api.followLink(href));
}

// handleResult は OpenResultDTO を描画へ落とす（IMP-308）。**リンクの応答（document / error の形が同じ）もここを通る。**
//
// document も error も null のときは何も起きなかったことを意味する。
// 表示を変えない（履歴の端、ダイアログの取り消し、確認待ちでない Open anyway など）。
//
// **入口で拒んだ後、応答を待つ間に編集欄が開くことがある**（その間のダブルクリック）。そのときは画面を差し替えずに
// 控え、閉じた時点で当てる（IMP-264 の表の「保留する」。main.js の購読と同じ）。
//
// 戻り値は、画面を本文か状態画面に差し替えたか（openConfirmed が使う。IMP-250）。
function handleResult(result) {
  if (!result) return false;

  if (result.error) {
    const screen = isStateScreenError(result.error);
    if (screen && holdIfEditing({ type: "state", error: result.error })) return false;
    showError(result.error);
    return screen;
  }
  if (!result.document || holdIfEditing({ type: "doc", doc: result.document })) return false;

  showDocument(result.document);
  return true;
}

// handleLink は LinkResultDTO を種類ごとに振り分ける（IMP-305）。
//
// **画面を差し替える応答（document と error）は handleResult に渡し、ここに同じ処理を書かない**（IMP-250。BUG-112）。
// v1.2.0-rc.6 まではここにも書いており、error だけが、待つ間に開いた編集欄のために控えること（IMP-264）を忘れていた。
//
// **状態画面にするのは、状態画面の種別（リンク先が大きい・変換に失敗した）だけ**（IMP-223, IMP-315）。OS への委譲に失敗した
// open-failed（許可されていないスキーム・既定のアプリケーションが無い）は、ほかの種別と同じくステータスに出して本文を残す
// （FR-053。BUG-013）。分けるのは showError が持つ。
function handleLink(result) {
  if (!result) return;

  switch (result.kind) {
    case "anchor":
      scrollToAnchor(result.anchor);
      return;

    case "external":
      // Go 側が既に OS へ委譲済み。表示は変えない（FR-053）。
      return;

    default:
      handleResult(result);
  }
}

// screenTarget は状態画面の対象を ErrorDTO から作る（IMP-210, IMP-307）。welcome では null。
//
// **表示用のパスは Go 側が決めた displayPath / outsideTree をそのまま使う。** ここで相対化しない
// （IMP-300 の 2）。
function screenTarget(kind, error) {
  if (kind === "welcome" || !error) return null;

  return {
    path: error.path || "",
    displayPath: error.displayPath || "",
    outsideTree: error.outsideTree === true,
    // 対象の種類（mdfile.KindOf の文字列。IMP-307。4.75.0）。状態画面の間のボタンの淡色に使う（UI-021）
    targetKind: error.targetKind || "",
  };
}

// withConfirm は確認画面のボタンに処理を結び付ける（FR-016, IMP-314）。
function withConfirm(error) {
  if (!error) return null;

  return Object.assign({}, error, { onConfirm: openConfirmed });
}

// openConfirmed は確認待ちのファイルを開き、画面を差し替えたかを返す（Open anyway を元に戻すかに使う。BUG-044）。
async function openConfirmed(path) {
  return handleResult(await api.openConfirmed(path));
}

// recordScroll は現在のスクロール位置を履歴へ記録する（IMP-311）。
//
// **文書を離れる直前に 1 回だけ呼ぶ。** スクロールのたびには呼ばない。
// **docswitch.js の leaveDocument（画面の状態の後始末。IMP-250）と呼び分ける**——v1.0.0 はこの関数を
// main.js の leaveDocument と呼んでおり、同じ名前が 2 つあると呼ぶべきほうを取り違える。
export async function recordScroll() {
  if (!state.doc) return;

  flushZoom(); // 反映を待っている倍率があれば、先に済ませる（IMP-242）
  const { top, anchor } = readingPlace();
  try {
    await api.setScrollTop(top, anchor);
  } catch {
    // **記録できなくても、文書を開く操作は続ける**（IMP-311。BUG-136）。失うのは戻ったときの位置だけである
  }
}
