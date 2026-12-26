// commentedit.js — コメントを付ける・直す・消す・まとめ直す・すべて消す流れと、色と完了の変え方、結果の写し方（IMP-280, IMP-282。
// FR-161〜FR-163。4.169.0）。
//
// **コメントの読み取り・書く形・書き込みは Go が行う**（IMP-139, IMP-199）。Go へ渡すのは、いまの行番号・控える文字・文と、見ていた一覧の
// 版だけである。**見た目を先に変えてから送り**（NFR-012）、失敗したら戻す。画面の状態は commentview.js と共有する。

import { canSubmit, canTakeFocus, closeBox, markSubmitting, openBox, refuseIfEditing } from "./blockedit.js";
import { fillInput, fitInput, placeBubble } from "./commentbubble.js";
import { DOT_SIZE, hideGhost } from "./commentdots.js";
import { hideFloat } from "./commentfloat.js";
import { centerOf, currentIndex, placeOf, relocate, shownLine, spotOf } from "./commentplace.js";
import { anchorFromLine, anchorFromRange, rangeOfAnchor } from "./commentpos.js";
import { canWriteComments, closeCommentBubble, deps, endFlash, fill, focusPressed, listed, refill, refresh, view } from "./commentview.js";
import { isCommentBusy, sendComment, waitEpoch } from "./commentwait.js";
import { rowOfLine } from "./linerows.js";
import { willOpen } from "./sheets.js";
import { state } from "./state.js";
import { showMessage, updateStatus } from "./status.js";
import { S } from "./strings.js";
import { $ } from "./util.js";

// onListChanged は、一覧を写したときに呼ぶ（#btn-comments の黄色い点。comments.js）。
let onListChanged = () => {};

// listLines は、最後に写した一覧と一緒に届いた総行数（renewLineCount）。
let listLines = 0;

export function initCommentEdit(changed) {
  onListChanged = changed;
}

// --- 付ける・直す（FR-161） ---

// canAddComment は、選んだ範囲にコメントを付けられるか（IMP-249 の Add comment と、浮かぶボタン）。控えられる文字が無ければ偽。
export function canAddComment(range) {
  if (!range || range.collapsed || !canWriteComments() || !$("markdown").contains(range.commonAncestorContainer)) return false;
  const index = currentIndex();
  return index !== null && anchorFromRange(index, range) !== null;
}

// addCommentAt は、選んだ文字に付ける入力欄を開く。
export function addCommentAt(range) {
  if (!canAddComment(range)) return;
  const anchor = anchorFromRange(currentIndex(), range);
  openInput({ item: -1, anchor, line: anchor.line, text: "", color: "" });
}

// addAtLine は、行全体に付ける入力欄を開く。
export function addAtLine(line) {
  const index = canWriteComments() ? currentIndex() : null;
  if (index) openInput({ item: -1, anchor: anchorFromLine(index, line), line, text: "", color: "" });
}

// editComment は、一覧の item 番目を直す入力欄を開く（吹き出しと●のメニューから）。rev は、item を決めたときの一覧の版——メニューを
// 開いている間に一覧が替わっていたら、番号が別のコメントを指すので、何もしない。
export function editComment(item, rev = state.commentRev) {
  const comment = state.comments[item];
  if (!comment || rev !== state.commentRev || !canWriteComments() || !currentIndex()) return;
  openInput({ item, anchor: comment, line: shownLine(item), text: comment.text, color: comment.color });
}

// openInput は入力欄を開く。job: { item, anchor, line, text, color }（付けるときの色はいつも黄。FR-163）。開いている編集欄があれば
// 拒み、**編集モードを始めている途中なら何もしない**（開けると、始めたときの描き直しを外部の更新とみなして、確定できなくなる。
// IMP-260）。
async function openInput(job) {
  if (isCommentBusy() || deps.isEditModeStarting() || refuseIfEditing()) return;
  const at = job.item < 0 ? { line: job.line, range: job.anchor.range } : placeOf(job.item);
  const row = rowOfLine(at.line);
  const target = at.range ? at.range.startContainer.parentElement : row && row.element;
  const spot = spotOf(at) ?? view.reading ?? (row && { y: centerOf(row) });
  if (!target || !spot) return;

  const { y } = spot;
  closeCommentBubble(false);
  const epoch = waitEpoch();
  const bubble = $("commentbubble");
  const focus = () => view.input && view.input.textarea.focus({ preventScroll: true });
  view.opening = true; // 器は 1 つなので、待つ間に読む吹き出しを開かせない（開くと、後で入力欄ごと消える）
  const ok = await openBox(target, { cancel: cancelInput, focus, root: () => bubble });
  view.opening = false;
  if (!ok) return;
  if (epoch !== waitEpoch() || !canWriteComments()) {
    closeBox();
    return;
  }

  willOpen("commentbubble"); // 待つ間に開いた枚とメニューを閉じる
  hideFloat();
  hideGhost();
  const { quote = "", kind } = job.anchor;
  const head = { line: job.line, quote, more: kind === "line", text: job.text, color: job.color };
  const parts = fillInput(bubble, head, { onSave: commit, onCancel: cancelInput, onInput, onKey: onInputKey, onColor });
  // **書き込みは、開いたときの一覧の版で送る**（送る直前の版に付け替えない。IMP-280）。番号は、その一覧の中のものである
  view.input = { ...job, ...parts, y, rev: state.commentRev, sending: false };
  bubble.hidden = false;
  syncSave();
  fitInput(parts.textarea);
  placeBubble(bubble, y - DOT_SIZE / 2);
  focus();
  parts.textarea.setSelectionRange(job.text.length, job.text.length);
  refresh();
}

// onInput は、入力のたびに Save を合わせる。**高さが伸びて見えている範囲の下へはみ出したら、上へずらす**（Save と Cancel が隠れる。
// DSP-133）。
function onInput() {
  syncSave();
  const bubble = $("commentbubble");
  if (bubble.getBoundingClientRect().bottom > $("viewer").getBoundingClientRect().bottom) placeBubble(bubble, view.input.y - DOT_SIZE / 2);
}

// onColor は色を選んだとき。確定の応答を待つ間は選べない（偽を返す）。仮のハイライトの色も合わせる。
function onColor(color) {
  if (view.input.sending) return false;
  view.input.color = color;
  refresh();
  return true;
}

// renewInputRange は、付ける相手の文字の範囲を取り直す（本文の文字のノードが、検索の印などで替わった。commentplace.js から）。
export function renewInputRange(index) {
  const { input } = view;
  if (input && input.item < 0 && input.anchor.range) input.anchor.range = rangeOfAnchor(index, input.anchor) ?? input.anchor.range;
}

// syncSave は、入力が空白だけの間と、確定の応答を待つ間に、Save を押せなくする（FR-161）。
function syncSave() {
  view.input.save.disabled = view.input.sending || view.input.textarea.value.trim() === "";
}

// onInputKey は入力欄のキー。Ctrl+Enter で確定し、Enter は改行（検索の移動へ回さない）。**Tab は奪わない**（Cancel・Save へ移る。
// コードではないため字下げに使わない）。Esc はここで扱わない（closetop.js の (4)）。IME の変換中は何もしない。
function onInputKey(event) {
  if (event.isComposing || event.keyCode === 229 || event.key !== "Enter") return;
  event.stopPropagation();
  if (!event.ctrlKey) return;
  event.preventDefault();
  commit();
}

// closeInput は入力欄を片づけ、控えた描き直しを当てる（blockedit.js の closeBox）。フォーカスは呼び出し側が移す（hidden の中に残すと
// body へ落ちる）。
function closeInput() {
  if (!view.input) return;
  view.input = null;
  const bubble = $("commentbubble");
  bubble.hidden = true;
  bubble.classList.remove("is-input");
  bubble.replaceChildren();
  refresh();
  closeBox();
}

// cancelInput は取り消して、本文ペインへフォーカスを戻す（Cancel と Esc。UI-059）。確定の応答を待つ間は何もしない。
function cancelInput() {
  if (view.input && view.input.sending) return;
  closeInput();
  deps.focusViewer();
}

// commit は入力を確定する（FR-161）。**●とハイライトを先に出してから**送る（NFR-012）。入力欄は readonly にする——disabled にすると、
// その時点でフォーカスが body へ落ちる。
async function commit() {
  const job = view.input;
  if (!job || job.sending || job.save.disabled || isCommentBusy() || !canSubmit()) return;

  markSubmitting(true);
  job.sending = true;
  job.textarea.focus({ preventScroll: true }); // Save を押したときも。押せなくしたボタンにフォーカスを残さない
  job.textarea.readOnly = true;
  syncSave();
  const saved = state.comments[job.item]; // 新しいものには無い
  const look = { ...saved, color: job.color, done: Boolean(saved && saved.done) };
  view.preview = job.item < 0 ? { added: { at: job.anchor, comment: look } } : { changed: { item: job.item, comment: look } };
  refresh();

  const { line, kind, before = "", quote = "", after = "" } = job.item < 0 ? job.anchor : renewed(job.item);
  const comment = { line, kind, before, quote, after, text: job.textarea.value, color: job.color };
  const { api } = deps;
  const result = await sendComment(() => (job.item < 0 ? api.addComment(comment, job.rev) : api.updateComment(job.item, comment, job.rev)));
  if (!result || view.input !== job) return;

  // 待つ間に利用者が移した先（検索バーなど）から、フォーカスを奪わない（UI-059）
  const { activeElement } = document;
  const held = activeElement === document.body || $("commentbubble").contains(activeElement);
  if (!result.error && !result.stale) {
    applyResult(result);
    closeInput();
    if (held) deps.focusViewer();
    return;
  }
  // 失敗したら、入力を残して書ける状態に戻す。先に出した●は消す（DSP-321）
  view.preview = null;
  markSubmitting(false);
  job.sending = false;
  job.textarea.readOnly = false;
  syncSave();
  refresh();
  if (result.error) deps.notify(result.error);
  else canSubmit(); // 外部の更新か削除を控えていれば、それを知らせる（FR-143）
  if (held && canTakeFocus()) job.textarea.focus({ preventScroll: true });
}

// renewed は、直すコメントの控えを、いま●が出ている所のものに作り直す（FR-161）。見つかっていないものは、受け取ったまま返す
// （行番号が文書の行数を超えていても、丸めない）。
function renewed(item) {
  const comment = state.comments[item];
  const index = currentIndex();
  const at = placeOf(item);
  if (!index || at.lost) return comment;
  if (at.range) return anchorFromRange(index, at.range) ?? comment;
  return comment.kind === "line" ? anchorFromLine(index, at.line) : { ...comment, line: shownLine(item) };
}

// --- 色と完了を変える・消す・まとめ直す・すべて消す（FR-161〜FR-163） ---

// changeOne は、一覧のコメント 1 つを変えるか消す流れ（markComment と deleteComment）。preview を先に見せてから call で送り、失敗したら
// 戻す。**開いている吹き出しは閉じず、中身だけを替える**（見せるものが残らなければ閉じる）。
async function changeOne(preview, call, removed) {
  const before = view.reading ? view.reading.items : [];
  view.preview = preview;
  const shown = new Set(listed().map(({ index }) => index));
  if (view.reading) refill(before.filter((item) => shown.has(item)));
  const own = view.reading; // 待つ間に、利用者が別の●を開くことがある
  refresh();

  const result = await sendComment(call);
  if (!result) return;
  if (result.error) deps.notify(result.error);
  // 消した分だけ、後ろの番号が詰まる。失敗したら、変える前の中身に戻す
  if (removed >= 0 && view.reading && result.list) view.reading.items = view.reading.items.map((item) => (item > removed ? item - 1 : item));
  applyResult(result);
  if (!own || view.reading !== own) return;
  if (!result.changed) refill(before);
  if (removed < 0) focusPressed(); // 消したときは戻さない（同じ番号が次のコメントを指し、続けて消してしまう）
}

// markComment は、一覧の item 番目の色と完了を変える（吹き出しと●のメニューから。FR-163）。Hide done の間に完了にしたものは、●ごと
// 見えなくなる。rev は editComment と同じ。
export async function markComment(item, color, done, rev = state.commentRev) {
  const comment = state.comments[item];
  if (!comment || rev !== state.commentRev || !canWriteComments() || isCommentBusy() || refuseIfEditing()) return;
  if (comment.color === color && comment.done === done) return;
  await changeOne({ changed: { item, comment: { ...comment, color, done } } }, () => deps.api.markComment(item, color, done, state.commentRev), -1);
}

// deleteComment は、一覧の item 番目を消す。**●から先に除いて見せる**。確認は出さない（Ctrl+Z で戻せる）。吹き出しに残りがあれば
// 出し直し、無ければ閉じて本文ペインへフォーカスを移す。rev は editComment と同じ。
export async function deleteComment(item, rev = state.commentRev) {
  if (!state.comments[item] || rev !== state.commentRev || !canWriteComments() || isCommentBusy() || refuseIfEditing()) return;

  if (!view.reading) deps.focusViewer(); // ●のメニューから。●が無くなる前に移す
  await changeOne({ hidden: new Set([item]) }, () => deps.api.deleteComment(item, state.commentRev), item);
}

// moveCommentsToEnd は、途中のコメントを末尾へ移し、行番号をいま●が出ている行に書き直す（FR-162）。●は動かないので、先に見せる
// ものは無い。**閉じた折りたたみの中のものも番号を渡す**（位置は求めてある）。
export async function moveCommentsToEnd() {
  if (!canWriteComments() || isCommentBusy() || refuseIfEditing() || !currentIndex()) return;

  closeCommentBubble(false);
  deps.focusViewer();
  const lines = state.comments.map((_, item) => shownLine(item));
  const result = await sendComment(() => deps.api.moveCommentsToEnd(lines, state.commentRev));
  if (!result) return;
  applyResult(result);
  if (result.changed) showMessage(result.count > 0 ? S.commentsMoved(result.count) : S.commentsRenumbered, "info");
  else if (result.error) deps.notify(result.error);
  else if (!result.stale) showMessage(S.commentsInPlace, "info");
}

// deleteAllComments はすべてのコメントを、deleteDoneComments は完了したものをすべて消す（FR-162, FR-163）。
export const deleteAllComments = () => deleteMany(() => true, () => deps.api.deleteAllComments(state.commentRev));
export const deleteDoneComments = () => deleteMany(({ done }) => done, () => deps.api.deleteDoneComments(state.commentRev));

// deleteMany は、matches に合うものをまとめて消す流れ。**●とハイライトを先に消して見せる**。
async function deleteMany(matches, call) {
  if (!canWriteComments() || isCommentBusy() || refuseIfEditing()) return;

  closeCommentBubble(false);
  deps.focusViewer();
  const items = [...state.comments.keys()].filter((item) => matches(state.comments[item]));
  view.preview = { hidden: new Set(items) };
  refresh();
  const result = await sendComment(call);
  if (!result) return;
  applyResult(result);
  if (result.changed) showMessage(S.commentsDeleted(result.count), "info");
  else if (result.error) deps.notify(result.error);
}

// --- 結果を写す ---

// applyResult は応答（CommentResultDTO）を画面へ写す。描き直しを待つ間は、先に見せた変化を残す（document:changed を写すと消える）。
function applyResult(result) {
  if (!(result.redraw && isCommentBusy())) view.preview = null;
  if (adopt(result.list) && view.reading) {
    if (view.reading.items.every((item) => item < state.comments.length)) fill();
    else closeCommentBubble(false);
  }
  refresh();
}

// applyCommentList は Go が返した新しい一覧（CommentListDTO か null）を写して置き直す（取り消し・やり直し。IMP-263）。**本文を描き
// 直さない**（FR-161）。どのコメントが増えて減ったかは分からないので、開いている吹き出しは閉じる。
export function applyCommentList(list) {
  if (!list) return;
  closeCommentBubble(false);
  adopt(list);
  refresh();
}

// adopt は一覧を写し、写したら true を返す。null なら何も写さない——新しい一覧は document:changed と一緒に届く。**ペインを隠して
// いても写す**（編集モードの取り消しは、コメントの操作まで戻す。FR-161）。
function adopt(list) {
  if (!list || list.rev < state.commentRev || !state.doc) return false;

  endFlash(); // 番号が別のコメントを指すようになる
  state.comments = list.comments;
  state.commentRev = list.rev;
  state.doc.lineCount = list.lineCount;
  listLines = list.lineCount;
  updateStatus();
  onListChanged();
  relocate();
  return true;
}

// renewLineCount は、一覧より古い描き直しを当てるときに、総行数を一覧と一緒に届いた値へ直す（IMP-220 の 0c）。入力欄を開いている間に
// 控えた描き直し（自分のチェックボックスの書き込みなど）は、その後に足したコメントの行を数えていない。
export function renewLineCount(doc) {
  if (doc.commentRev < state.commentRev && listLines > 0) doc.lineCount = listLines;
}
