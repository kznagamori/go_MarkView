// commentmenu.js — コメントのメニュー（上端のボタン・●の右クリック・吹き出しの色の名前）の項目（IMP-249, IMP-280, IMP-282。FR-162〜
// FR-164, UI-059, UI-085, DSP-140, DSP-141。4.186.0）。
//
// 器と開閉は contextmenu.js、項目の要素は menuparts.js が持つ。ここが返すのは、項目の並び
// （{ label, disabled, run, role, checked, marksRight, swatch, key }。null は区切り、要素はそのまま置く。menuparts.js の entryItems）だけで
// ある。import してよいのは comments.js だけとする（IMP-200）。

import { swatchOf } from "./commentbubble.js";
import { deleteAllComments, deleteComment, deleteDoneComments, editComment, markComment, moveCommentsToEnd } from "./commentedit.js";
import { moveToOpenComment } from "./commentnav.js";
import { COLORS, colorName, countComments, isDoneHidden, toggleDoneHidden, toneOf } from "./commentstate.js";
import { canWriteComments, commentOfDot, deps, refresh, view } from "./commentview.js";
import { isCommentBusy } from "./commentwait.js";
import { keyLabel } from "./shortcuts.js";
import { state } from "./state.js";
import { S } from "./strings.js";
import { $ } from "./util.js";

// openCommentMenu は上端のボタンのメニューを出す（UI-059）。**書けない文書で淡色にするのは、書き込む 3 つだけ**——移動と Hide done は、
// 読むだけの操作なので、相手があれば使える（FR-162 の表）。
export function openCommentMenu(event) {
  const { open, done } = countComments(state.comments);
  const locked = !canWriteComments() || isCommentBusy();
  const move = (label, id, backwards) => ({ label, key: keyLabel(id), disabled: open === 0, run: () => moveToOpenComment(backwards) });
  deps.openButtonMenu($("btn-commentmenu"), [
    ...countRows(),
    null,
    move(S.commentNextOpen, "nextOpenComment", false),
    move(S.commentPrevOpen, "prevOpenComment", true),
    null,
    { label: S.commentHideDone, role: "menuitemcheckbox", checked: isDoneHidden(), disabled: done === 0, run: switchDoneHidden },
    null,
    { label: S.commentMoveAll, disabled: locked || open + done === 0, run: moveCommentsToEnd },
    { label: S.commentDeleteDone, disabled: locked || done === 0, run: deleteDoneComments },
    { label: S.commentDeleteAll, disabled: locked || open + done === 0, run: deleteAllComments },
  ], { byKey: event.detail === 0 });
}

function switchDoneHidden() {
  toggleDoneHidden();
  deps.focusViewer();
  refresh();
}

// dotMenu は、コメント 1 つの●の右クリックメニューの項目（UI-085）。**開いたときに指していたコメントを、一覧の版と一緒に控える**
// （開いている間に一覧が替わったら、選んでも何もしない）。**書き込みの応答を待つ間に先に見せている●は、まだ一覧に無い**ので、付けて
// いる途中の値を出す（項目は、どれも押せない。4.196.0）。
export function dotMenu(dot) {
  const { item, rev } = commentOfDot(dot);
  const comment = state.comments[item] ?? view.preview.added.comment;
  const { color, done } = comment;
  const disabled = !canWriteComments() || isCommentBusy();
  return [
    { label: done ? S.commentReopen : S.commentDone, disabled, run: () => markComment(item, color, !done, rev) },
    null,
    ...colorEntries(item, comment, rev, disabled).map((entry) => ({ ...entry, marksRight: true })), // 印は右端（DSP-140）
    null,
    { label: S.commentEdit, disabled, run: () => editComment(item, rev) },
    { label: S.commentDelete, disabled, run: () => deleteComment(item, rev) },
  ];
}

// openColorMenu は、吹き出しの色の名前のボタンの下に、4 色の一覧を出す（UI-059）。吹き出しは閉じない。
export function openColorMenu(item, event) {
  deps.openButtonMenu(event.currentTarget, colorEntries(item, state.comments[item], state.commentRev, false), { byKey: event.detail === 0, colors: true });
}

function colorEntries(item, { color: current, done }, rev, disabled) {
  return COLORS.map((color) => ({
    label: colorName(color),
    role: "menuitemradio",
    checked: color === current,
    swatch: swatchOf(toneOf([{ color, done: false }])),
    disabled,
    run: () => markComment(item, color, done, rev),
  }));
}

// countRows は数の表示の 2 行（未完了の数と色ごとの内訳、完了の数）。**押せないので、項目にしない**（role="presentation"。↑ / ↓ では
// 止まらない）。0 の色は出さない。
function countRows() {
  const { open, done, byColor } = countComments(state.comments);
  const rows = S.commentCounts(open, done).map((text) => {
    const row = document.createElement("div");
    row.className = "comment-counts";
    row.setAttribute("role", "presentation");
    row.append(text);
    return row;
  });
  for (const color of COLORS.filter((name) => byColor[name] > 0)) {
    const pair = document.createElement("span");
    pair.className = "comment-count";
    pair.setAttribute("role", "img");
    pair.setAttribute("aria-label", `${colorName(color)} ${byColor[color]}`);
    pair.append(swatchOf(toneOf([{ color, done: false }])), String(byColor[color]));
    rows[0].append(pair);
  }
  return rows;
}
