// comments.js — コメントペインの出し入れと、ペインを押したときの振り分け（IMP-280。FR-160, FR-161, UI-059。4.169.0）。
//
// **コメントの画面の入口はここだけとする**——ほかのモジュール（viewer.js・docswitch.js・editmode.js・closetop.js・main.js）は、下で
// 再 export しているものを含めて、このモジュールだけを import する（IMP-200）。中身は次のとおりに分けてある。
//
//   commentview.js    画面の状態と、●・ハイライト・読む吹き出しの出し方
//   commentedit.js    付ける・直す・色と完了を変える・消す・まとめ直す・すべて消す流れ
//   commentmenu.js    上端のボタン・●・色の名前のメニューの項目（4.186.0）
//   commentnav.js     未完了のコメントの移動と、行番号を押した移動（4.186.0）
//   commentstate.js   色と完了・数・移る先の判断（画面に触れない。4.186.0）
//   commentwait.js    操作を 1 つずつにする待ち合わせ
//   commentplace.js   位置を求める時機（commentpos.js が索引と探し方、linerows.js が行の高さ）
//   commentdots.js / commentbubble.js / commentfloat.js / commentmark.js   ●・吹き出し・浮かぶボタンの要素と、塗り
//
// Go の呼び出し・知らせ・右クリックメニュー・本文ペインへのフォーカスは deps で受ける。

import { refuseIfEditing } from "./blockedit.js";
import { clearDots, dotAt, hideGhost, showGhost } from "./commentdots.js";
import { addAtLine, addCommentAt, canAddComment, deleteComment, editComment, initCommentEdit, markComment, renewInputRange, renewLineCount } from "./commentedit.js";
import { hideFloat, initFloat } from "./commentfloat.js";
import { openColorMenu, openCommentMenu } from "./commentmenu.js";
import { jumpToComment } from "./commentnav.js";
import { centerOf, originTop, rowAt, startPlaces, stopPlaces } from "./commentplace.js";
import { colorAfter, countComments } from "./commentstate.js";
import { canWriteComments, closeCommentBubble, deps, isCommentPaneShown, isInputBusy, moveBubble, openCommentBubble, refresh, syncActions, unpaint, view } from "./commentview.js";
import { endCommentPending, initCommentWait, noteCommentRender, waitForConfig } from "./commentwait.js";
import { keepReadingPosition } from "./readpos.js";
import { registerSheet } from "./sheets.js";
import { isConfigSaveDisabled, saveConfig, state } from "./state.js";
import { S } from "./strings.js";
import { setTip } from "./toolbar.js";
import { $, iconSvg, isUnknownButton, overlayScrollbarWidth } from "./util.js";

export { addCommentAt, applyCommentList, canAddComment } from "./commentedit.js";
export { dotMenu } from "./commentmenu.js";
export { moveToOpenComment } from "./commentnav.js";
export { closeCommentBubble, commentOfDot, isCommentBubbleFocused, isCommentBubbleOpen, isCommentPaneShown, openCommentBubble } from "./commentview.js";
export { isCommentBusy, isCommentPending, noteCommentRender, sendHistory } from "./commentwait.js";

// initComments はコメントのボタン・ペイン・吹き出し・浮かぶボタンを配線する（IMP-211, IMP-202 の担当）。
// given: { api, notify(error), focusViewer(), openButtonMenu(button, entries, options), isEditModeStarting() }。
export function initComments(given) {
  // 吹き出しのボタンの役と処理（commentbubble.js の fillReading）
  const actions = {
    color: openColorMenu,
    line: jumpToComment,
    quote: jumpToComment,
    done: (item) => markComment(item, colorAfter(state.comments[item], state.commentGrayDone), !state.comments[item].done),
    edit: (item) => editComment(item),
    delete: (item) => deleteComment(item),
  };
  Object.assign(deps, given, { actions, addAtLine });

  // 重なる形のスクロールバー（WebKitGTK）の下に、●の列を置かない（DSP-132）。幅は CSS が使う
  $("viewer-frame").style.setProperty("--overlay-scrollbar-width", `${overlayScrollbarWidth()}px`);

  const menuButton = $("btn-commentmenu");
  menuButton.append(iconSvg("icon-more"));
  setTip(menuButton, S.commentMenu, "");
  menuButton.addEventListener("click", openCommentMenu);

  const pane = $("commentpane");
  let unknown = false; // 左ボタンに化けて届いた、サイドボタンの押下か（IMP-244。L1）
  pane.addEventListener("pointerdown", (event) => (unknown = isUnknownButton(event)));
  pane.addEventListener("click", (event) => {
    if (event.button !== 0) return; // 古い WebKitGTK は、中ボタンでも click を出す（BUG-016）
    const byMouse = event.detail > 0; // キーで押した●は 0
    if (!(byMouse && (unknown || event.detail > 1))) onPaneClick(event); // ダブルクリックの 2 回目は数えない
  });
  pane.addEventListener("pointermove", onPaneMove);
  pane.addEventListener("pointerleave", hideGhost);

  $("commentbubble").tabIndex = -1; // 開いたときにフォーカスを移す先（UI-059）
  window.addEventListener("pointerdown", onPointerDown, true);
  window.addEventListener("resize", () => moveBubble(true));
  registerSheet("commentbubble", closeCommentBubble);

  initCommentWait(syncActions);
  initCommentEdit(() => syncButton());
  initFloat({ canAdd: canAddComment, add: addCommentAt });
  syncButton();
}

// --- 出し入れ（FR-160） ---

// isUsable は、コメントペインを出せる文書か（UI-021）。**設定を保存しないウィンドウでは出さない**（IMP-211）。
function isUsable() {
  return Boolean(state.doc) && state.doc.kind === "markdown" && !isConfigSaveDisabled();
}

// toggleComments はボタンと Ctrl+Shift+K の共通の入口（IMP-244）。Markdown の文書を表示していなければ何もしない。**コメントの入力欄が
// 開いていれば拒む**（入力を捨てない。FR-140）。セルとコードブロックの編集欄なら拒まない。
export function toggleComments() {
  if ($("btn-comments").disabled) return;
  if (isInputBusy() && refuseIfEditing()) return;

  state.commentsVisible = !state.commentsVisible;
  closeCommentBubble(false);
  hideFloat();
  // ●か上端のボタンにフォーカスがあれば、隠す前に本文ペインへ（UI-051。隠した後では body へ落ちる）
  if (!state.commentsVisible && $("commentpane").contains(document.activeElement)) deps.focusViewer();

  keepReadingPosition(() => {
    layoutPane();
    if (isCommentPaneShown()) start($("markdown"));
    else stop();
  });
  syncButton();
  waitForConfig(saveConfig());
}

// prepareComments は IMP-220 の手順 0c。一覧を写し、ペインを出すかを**本文を差し替える前に**決める（幅の分だけ折り返しが変わり、
// スクロール位置の決め方に効く）。
export function prepareComments(doc) {
  closeCommentBubble(false);
  hideFloat();
  stop();
  if (doc.commentRev >= state.commentRev) {
    state.comments = doc.comments ?? [];
    state.commentRev = doc.commentRev;
  }
  renewLineCount(doc);
  view.preview = null;
  noteCommentRender();
  layoutPane();
  syncButton();
}

// attachComments は IMP-220 の手順 10b。差し替えた本文で位置を求めて置く（置くのは次のフレーム以降）。
export function attachComments(root) {
  if (isCommentPaneShown()) start(root);
}

// clearComments は IMP-250 の leaveDocument。前の文書のコメントの画面をすべて解く。**版は戻さない**（文書をまたいで大きくなる）。
export function clearComments() {
  endCommentPending(true);
  view.preview = null;
  closeCommentBubble(false);
  hideFloat();
  stop();
  state.comments = [];
  $("commentpane").hidden = true;
  $("viewer").classList.remove("has-comments");
  syncButton(false);
}

// endCommentWait は、応答や描き直しを待つのをやめ、書けるかどうかを合わせ直す（IMP-280 の「1 つずつ」）。error イベント（書き込みの
// 後の読み直しだけが失敗した。document:changed は届かない）と、削除の知らせ（書けなくなる）で main.js が呼ぶ。
export function endCommentWait() {
  endCommentPending(false);
  view.preview = null;
  if (!state.editable) {
    hideFloat();
    hideGhost();
  }
  refresh();
}

// start と stop は、本文の見張り（commentplace.js）と、出しているものの始めと終わり。
function start(root) {
  startPlaces(root, { refresh, relocated: renewInputRange });
}

function stop() {
  stopPlaces();
  clearDots();
  unpaint();
}

// layoutPane はペインを出すかを決めて当てる。幅の分の余白は CSS（has-comments。DSP-132）で、本文を包む #markdown-frame が取る（IMP-202。BUG-240）。
function layoutPane() {
  const shown = state.commentsVisible && isUsable();
  $("commentpane").hidden = !shown;
  $("viewer").classList.toggle("has-comments", shown);
}

// syncButton は #btn-comments の淡色・押した見た目・黄色い点（**未完了のコメントがあるときだけ**。FR-163）を合わせる（UI-021, DSP-101）。点を出している間だけ、支援技術に対する
// 名前で「コメントがある」ことを伝える（ツールチップは変えない）。
function syncButton(usable = isUsable()) {
  const button = $("btn-comments");
  const shown = isCommentPaneShown();
  const marked = usable && !shown && countComments(state.comments).open > 0;
  button.disabled = !usable;
  button.setAttribute("aria-pressed", String(shown));
  button.toggleAttribute("data-has-comments", marked);
  setTip(button, S.tipComments, "comments");
  if (marked) button.setAttribute("aria-label", S.tipCommentsMarked);
}

// --- ペインを押す（FR-161） ---

// onPointerDown は、読む吹き出しの外を押したら閉じる。**●の高さ（●の左右も。FR-161）では閉じず、続く click で決める**（閉じると、
// 同じ●の click が開き直す）。
// 左ボタン以外と、左ボタンに化けて届くサイドボタン（L1。BUG-064）では閉じない。**吹き出しの色の名前から出した一覧（#contextmenu）の
// 中も、吹き出しの続きとみなす**（右クリックメニューは、開くときに吹き出しを閉じている。IMP-254）。
//
// **上端の … を押して閉じるときは、閉じる前の吹き出しを控える**（メニューの移動が、そこから数える。IMP-282。BUG-235。4.321.0）。
function onPointerDown(event) {
  if (event.button !== 0 || isUnknownButton(event)) return;
  view.left = $("btn-commentmenu").contains(event.target) ? view.reading : null;
  if (!view.reading) return;
  if ($("commentbubble").contains(event.target) || $("contextmenu").contains(event.target)) return;
  const inPane = event.target instanceof Element && event.target.closest("#commentpane") && !event.target.closest("#btn-commentmenu");
  if (inPane && dotAt(event.clientY - originTop())) return;
  closeCommentBubble(false);
}

function onPaneMove(event) {
  const y = event.clientY - originTop();
  const onButton = event.target instanceof Element && event.target.closest("#btn-commentmenu, .comment-dot");
  const row = canWriteComments() && !isInputBusy() && !onButton && !dotAt(y) ? rowAt(y) : null;
  if (row) showGhost(centerOf(row));
  else hideGhost();
}

// onPaneClick は、●なら開く・閉じる、何も無い所ならその行への入力欄を開く。●の左右も●を押したことにする。
function onPaneClick(event) {
  if (!(event.target instanceof Element) || event.target.closest("#btn-commentmenu")) return;

  const y = event.clientY - originTop();
  const dot = event.target.closest(".comment-dot") ?? dotAt(y);
  if (dot) {
    // 開いている●をもう一度押したら閉じる（フォーカスは●へ戻す。UI-059）
    if (view.reading && dot.getAttribute("aria-expanded") === "true") closeCommentBubble(true);
    else openCommentBubble(dot);
    return;
  }
  const row = rowAt(y);
  if (row) addAtLine(row.line);
}
