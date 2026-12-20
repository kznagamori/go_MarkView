// commentview.js — コメントの画面の状態と、●・ハイライト・読む吹き出しの出し方（IMP-280。FR-160, UI-059。4.169.0）。
//
// comments.js（出し入れとペイン）と commentedit.js（付ける・直す・消す・まとめ直す）が、ここの状態を共有する。**この 3 つの外から使う
// ときは、comments.js だけを import する**（IMP-200）。commentedit.js を import しない（循環する）——吹き出しのボタンの処理は deps で
// 受ける。

import { enableActions, fillReading, fitInput, placeBubble } from "./commentbubble.js";
import { DOT_SIZE, dotOf, fitPane, focusedItems, groupOf, placeDots } from "./commentdots.js";
import { hideFloat, placeFloat } from "./commentfloat.js";
import { clearMarks, showMarks } from "./commentmark.js";
import { placeOf, places, shownLine, spotOf } from "./commentplace.js";
import { isCommentBusy } from "./commentwait.js";
import { refuseIfEditing } from "./blockedit.js";
import { willOpen } from "./sheets.js";
import { state } from "./state.js";
import { $ } from "./util.js";

// deps は comments.js の initComments が入れる。{ api, notify(error), focusViewer(), openButtonMenu(button, items),
// isEditModeStarting() } と、吹き出しのボタンの処理 { editComment(item), deleteComment(item), addAtLine(line) }。
export const deps = { api: null, notify() {}, focusViewer() {}, openButtonMenu() {}, isEditModeStarting: () => false };

// view はコメントの画面の状態。
//   reading  読む吹き出し { items: 一覧の番号, line, y }。閉じていれば null
//   input    入力欄 { item（新しいものは -1）, anchor, line, y, rev, textarea, save, sending }。閉じていれば null。rev は開いたときの一覧の版
//   opening  入力欄の開きかけ（openBox を待つ間）か
//   preview  応答を待つ間だけ先に見せる変化 { hidden: Set, added: 付けている控え（{ line, range }）| null }
export const view = { reading: null, input: null, opening: false, preview: null };

let painted = null; // いま塗っているもの { ranges, strong }

// isCommentPaneShown は、設定が真で、Markdown の文書を表示しているか（IMP-244, IMP-249, IMP-263）。
export function isCommentPaneShown() {
  return !$("commentpane").hidden;
}

// canWriteComments は、コメントを書ける文書を、ペインを出して表示しているか（FR-161 の「書けないとき」）。
export function canWriteComments() {
  return isCommentPaneShown() && state.editable;
}

// --- 置く（●・ハイライト） ---

// opened は、吹き出しか入力欄を開いているコメントの番号。
function opened() {
  if (view.input) return view.input.item < 0 ? [] : [view.input.item];
  return view.reading ? view.reading.items : [];
}

// refresh は●・ハイライト・吹き出し・浮かぶボタンを、いまの位置へ置き直す。**●は見えている範囲（と上下に 1 画面）だけに置く**
// （FR-160）。フォーカスのある●は、範囲を外れても残す（消すとフォーカスが body へ落ちる）。
//
// **塗るのは、見えている文字だけ**（●と同じ判定）。閉じた折りたたみの中の範囲を渡すと、WebKitGTK は、その後ろに見えている別の文字を
// 塗る（L1 で見つけた）。
export function refresh(scrolled = false) {
  if (!isCommentPaneShown()) return;

  fitPane();
  $("commentpane").classList.toggle("is-readonly", !state.editable);
  const viewer = $("viewer");
  const top = viewer.scrollTop - viewer.clientHeight;
  const bottom = viewer.scrollTop + viewer.clientHeight * 2;
  const kept = focusedItems();
  const open = opened();
  const spots = [];
  const ranges = [];
  const strong = [];
  const add = (item, at) => {
    const spot = spotOf(at, scrolled);
    if (!spot) return;
    if (at.range) ranges.push(at.range);
    if (at.range && open.includes(item)) strong.push(at.range);
    if ((spot.y >= top && spot.y <= bottom) || kept.includes(item)) spots.push({ item, line: spot.line, y: spot.y, lost: at.lost === true });
  };
  places().forEach((at, item) => {
    if (!view.preview || !view.preview.hidden.has(item)) add(item, at);
  });
  if (view.preview && view.preview.added) add(state.comments.length, view.preview.added);
  // 新しく付ける相手の文字は、入力欄を開いている間、仮に塗る（UI-059）
  if (view.input && view.input.item < 0 && view.input.anchor.range) {
    ranges.push(view.input.anchor.range);
    strong.push(view.input.anchor.range);
  }

  paint(ranges, strong);
  placeDots(spots, open, deps.focusViewer);
  syncActions();
  moveBubble(false);
  placeFloat();
}

// paint は付けた文字を塗る（DSP-132）。strong は、吹き出しか入力欄を開いている相手（濃く塗る）。**変わっていなければ登録し直さない**
// （登録のたびに、画面の全体が描き直される）。
function paint(ranges, strong) {
  const same = (a, b) => a.length === b.length && a.every((range, i) => range === b[i]);
  if (painted && same(ranges, painted.ranges) && same(strong, painted.strong)) return;
  painted = { ranges, strong };
  showMarks(ranges, strong);
}

// unpaint はハイライトを消す。
export function unpaint() {
  painted = null;
  clearMarks();
}

// syncActions は、読む吹き出しの中のボタンの押せる・押せないを合わせる（FR-161 の「書けないとき」と、前の操作が済むまでの間）。
export function syncActions() {
  if (view.reading) enableActions($("commentbubble"), canWriteComments() && !isCommentBusy());
}

// --- 読む吹き出し（UI-059） ---

// commentOfDot は、●がコメント 1 つのものなら { item, rev } を、2 つ以上をまとめたものなら null を返す（IMP-249 の 2a。1 つなら
// メニュー、2 つ以上なら吹き出し）。rev はいまの一覧の版で、メニューで選んだときに、番号が同じコメントを指しているかを確かめる。
export function commentOfDot(dot) {
  const group = groupOf(dot);
  return group && group.items.length === 1 ? { item: group.items[0], rev: state.commentRev } : null;
}

// isInputBusy は、コメントの入力欄が開いているか、開きかけか。
export function isInputBusy() {
  return view.input !== null || view.opening;
}

// openCommentBubble は●のコメントを読ませる（●を押した・2 つ以上の●を右クリックした）。**コメントの入力欄が開いていれば拒む**
// （器は 1 つで、入力を捨てない）。
export function openCommentBubble(dot) {
  const group = groupOf(dot);
  if (!group || (isInputBusy() && refuseIfEditing())) return;

  willOpen("commentbubble");
  hideFloat();
  view.reading = { items: group.items, line: group.line, y: group.y };
  fill();
  const bubble = $("commentbubble");
  bubble.hidden = false;
  placeBubble(bubble, group.y - DOT_SIZE / 2);
  bubble.focus({ preventScroll: true });
  refresh();
}

export function isCommentBubbleOpen() {
  return view.reading !== null;
}

// isCommentBubbleFocused は、読む吹き出しの中にフォーカスがあるか（IMP-244 の Esc の (5)）。
export function isCommentBubbleFocused() {
  return view.reading !== null && $("commentbubble").contains(document.activeElement);
}

// closeCommentBubble は読む吹き出しを閉じる。閉じたら true。**入力欄は閉じない**（入力を捨てない。FR-140）。restoreFocus は、利用者が
// 閉じた（Esc・同じ●）なら真で●へ戻す。自動で閉じるときは偽で、中にフォーカスがあれば本文ペインへ移す。
export function closeCommentBubble(restoreFocus) {
  if (!view.reading) return false;

  const bubble = $("commentbubble");
  const dot = dotOf(view.reading.items[0]);
  if (restoreFocus && dot) dot.focus({ preventScroll: true });
  else if (bubble.contains(document.activeElement)) deps.focusViewer();
  view.reading = null;
  bubble.hidden = true;
  bubble.replaceChildren();
  refresh();
  return true;
}

// fill は読む吹き出しの中身を、いまの一覧で組み立てる。
export function fill() {
  const items = view.reading.items.map((item) => {
    const { quote, kind, text } = state.comments[item];
    return { line: shownLine(item), quote, more: kind === "line", text, lost: placeOf(item).lost };
  });
  fillReading($("commentbubble"), items, {
    onEdit: (i) => deps.editComment(view.reading.items[i]),
    onDelete: (i) => deps.deleteComment(view.reading.items[i]),
    onAdd: () => deps.addAtLine(view.reading.line),
  });
  syncActions();
}

// refill は、開いている吹き出しを items のものに組み立て直す。押したボタンは無くなるので、フォーカスは吹き出しへ移す。
export function refill(items) {
  const bubble = $("commentbubble");
  const focused = bubble.contains(document.activeElement);
  view.reading.items = items;
  fill();
  if (focused) bubble.focus({ preventScroll: true });
}

// moveBubble は、付けた相手の高さが動いたら、開いている吹き出しと入力欄を合わせ直す（UI-059）。**動いていなければ触らない**——
// スクロールしただけのときに、見えている範囲へ引き戻さない。相手が見えなくなったら、その場に残す。
export function moveBubble(always) {
  const open = view.input ?? view.reading;
  if (!open) return;

  const at = view.input && view.input.item < 0 ? { line: view.input.line, range: view.input.anchor.range } : placeOf(view.input ? view.input.item : view.reading.items[0]);
  const spot = at ? spotOf(at) : null;
  if (!spot || (!always && Math.abs(spot.y - open.y) <= 0.5)) return;
  open.y = spot.y;
  if (view.input) fitInput(view.input.textarea);
  placeBubble($("commentbubble"), spot.y - DOT_SIZE / 2);
}
