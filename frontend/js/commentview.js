// commentview.js — コメントの画面の状態と、●・ハイライト・読む吹き出しの出し方（IMP-280。FR-160, UI-059。4.169.0）。
//
// comments.js（出し入れとペイン）・commentedit.js（書き込み）・commentmenu.js（メニュー）・commentnav.js（移動）が、ここの状態を
// 共有する。**コメントのモジュールの外から使うときは、comments.js だけを import する**（IMP-200）。前の 3 つを import しない（循環
// する）——吹き出しのボタンの処理は deps で受ける。

import { buttonOf, enableActions, fillReading, fitInput, placeBubble } from "./commentbubble.js";
import { DOT_SIZE, dotOf, fitPane, focusedItems, groupOf, placeDots } from "./commentdots.js";
import { hideFloat, placeFloat } from "./commentfloat.js";
import { clearMarks, showMarks } from "./commentmark.js";
import { placeOf, places, shownLine, spotOf } from "./commentplace.js";
import { visibleComments } from "./commentstate.js";
import { isCommentBusy } from "./commentwait.js";
import { refuseIfEditing } from "./blockedit.js";
import { willOpen } from "./sheets.js";
import { state } from "./state.js";
import { $ } from "./util.js";

// deps は comments.js の initComments が入れる。{ api, notify(error), focusViewer(), openButtonMenu(button, entries, options),
// isEditModeStarting() } と、吹き出しのボタンの処理 { actions（役 → (item, event) の処理。commentbubble.js の fillReading の role）,
// addAtLine(line) }。
export const deps = { api: null, notify() {}, focusViewer() {}, openButtonMenu() {}, isEditModeStarting: () => false };

// view はコメントの画面の状態。
//   reading  読む吹き出し { items: 一覧の番号, line, y, pressed: 最後に押したボタン { role, item } }。閉じていれば null
//   input    入力欄 { item（新しいものは -1）, anchor, line, y, rev, color, textarea, save, sending }。閉じていれば null。rev は開いた
//            ときの一覧の版、color は選んでいる色
//   opening  入力欄の開きかけ（openBox を待つ間）か
//   preview  応答を待つ間だけ先に見せる変化 { hidden: 消した番号の Set, changed: 直した { item, comment }, added: 付けている控え
//            { at（{ line, range }）, comment } }。無いものは省く
//   left     上端の … を押したために閉じた、読む吹き出し（reading と同じ形）。openCommentMenu が受け取って空にする（BUG-235。4.321.0）
//   flashed  行番号を押して移った先（一覧の番号）。FLASH_MS の間だけ、開いているものと同じに塗る。無ければ -1
export const view = { reading: null, input: null, opening: false, preview: null, left: null, flashed: -1 };

const FLASH_MS = 2000; // DSP-134

let painted = null; // いま塗っているもの（commentmark.js の marks）
let flashTimer = 0;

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

// listed は、いま見せるコメント [{ index, comment }] を返す（先に見せている変化と、Hide done（FR-163）を当てたもの。IMP-282）。
export function listed() {
  const { hidden, changed } = view.preview ?? {};
  const now = changed ? state.comments.map((comment, item) => (item === changed.item ? changed.comment : comment)) : state.comments;
  return visibleComments(now).filter(({ index }) => !hidden || !hidden.has(index));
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
  const marks = [];
  const add = (item, at, comment) => {
    const spot = at ? spotOf(at, scrolled) : null; // 位置をまだ求めていなければ、無い
    if (!spot) return;
    const { color, done } = comment;
    if (at.range) marks.push({ range: at.range, color, done, current: open.includes(item) || item === view.flashed });
    if ((spot.y >= top && spot.y <= bottom) || kept.includes(item)) spots.push({ item, comment, line: spot.line, y: spot.y, lost: at.lost === true });
  };
  for (const { index, comment } of listed()) add(index, places()[index], comment);
  if (view.preview && view.preview.added) add(state.comments.length, view.preview.added.at, view.preview.added.comment);
  // 新しく付ける相手の文字は、入力欄を開いている間、選んでいる色で仮に塗る（UI-059）
  if (view.input && view.input.item < 0 && view.input.anchor.range) {
    marks.push({ range: view.input.anchor.range, color: view.input.color, done: false, current: true });
  }

  paint(marks);
  placeDots(spots, open, deps.focusViewer);
  syncActions();
  moveBubble(false);
  placeFloat();
}

// paint は付けた文字を塗る（DSP-132, DSP-134）。**変わっていなければ登録し直さない**（登録のたびに、画面の全体が描き直される）。
function paint(marks) {
  const same = (mark, i) => Object.keys(mark).every((key) => mark[key] === painted[i][key]);
  if (painted && marks.length === painted.length && marks.every(same)) return;
  painted = marks;
  showMarks(marks);
}

// unpaint はハイライトを消す。
export function unpaint() {
  painted = null;
  endFlash();
  clearMarks();
}

// flash は、一覧の item 番目の文字を、しばらくの間だけ、開いているものと同じに塗る（行番号を押して移ったとき。DSP-134）。
export function flash(item) {
  endFlash();
  view.flashed = item;
  flashTimer = setTimeout(() => {
    endFlash();
    refresh();
  }, FLASH_MS);
}

// endFlash は、塗り分けをやめる（置き直しは呼び出し側が行う）。**一覧が替わったときも呼ぶ**（番号が別のコメントを指す）。
export function endFlash() {
  clearTimeout(flashTimer);
  view.flashed = -1;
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
  view.reading = { items: group.items, line: group.line, y: group.y, pressed: null };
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

// fill は読む吹き出しの中身を、いま見せる一覧で組み立てる。中のボタンにフォーカスがあれば、組み立て直した同じボタンへ、無いか
// 押せなければ吹き出しへ移す（フォーカスを body へ落とさない）。
export function fill() {
  const bubble = $("commentbubble");
  const { activeElement: active } = document;
  const focused = active !== bubble && bubble.contains(active);
  const now = new Map(listed().map(({ index, comment }) => [index, comment]));
  const items = view.reading.items.map((item) => {
    const { quote, kind, text, color, done } = now.get(item) ?? state.comments[item];
    return { item, line: shownLine(item), quote, more: kind === "line", text, color, done, lost: placeOf(item).lost };
  });
  fillReading(bubble, items, {
    onAction: (role, item, event) => {
      view.reading.pressed = { role, item };
      deps.actions[role](item, event);
    },
    onAdd: () => deps.addAtLine(view.reading.line),
  });
  syncActions();
  if (focused) (buttonOf(bubble, active.dataset) ?? bubble).focus({ preventScroll: true });
}

// refill は、開いている吹き出しを items のものに組み立て直す。**1 つも残っていなければ閉じる**（フォーカスは本文ペインへ）。
export function refill(items) {
  view.reading.items = items;
  if (items.length > 0) fill();
  else closeCommentBubble(false);
}

// focusPressed は、応答を待つ間に吹き出しへ移したフォーカスを、最後に押したボタンへ戻す（続けて色を替える・完了を外すため。
// IMP-282）。待つ間に利用者がほかの所へ移していれば奪わない。
export function focusPressed() {
  const { pressed } = view.reading;
  const bubble = $("commentbubble");
  const target = pressed && document.activeElement === bubble ? buttonOf(bubble, pressed) : null;
  if (target) target.focus({ preventScroll: true });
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
