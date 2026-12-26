// format.js — 選んだ文字の修飾（FR-146, FR-147, UI-020, UI-021, UI-090, IMP-265, DSP-321）。
//
// **画面の選択をソースの位置に対応付けるのは Go 側である**（IMP-123, IMP-124）。ここは、選択を「ブロックの
// 目印・見える文字の上の位置・見える文字の全体」に変えて送り、見た目を先に変えて結果で整えることだけを行う。
// **値の正規化（両端の空白・部品の全体への広げ）はしない**——2 か所で整えると、見た目と書き込まれる内容が
// 食い違う（IMP-265）。**目印の鍵を読まない**（照合は refs.js。IMP-260）。**色の値（#d1242f など）を書かない**
// ——ファイルへ書く値は Go 側が、画面の色は CSS が決める（IMP-265）。
//
// **viewer.js / overlay.js / main.js / navigate.js / docswitch.js / editmode.js を import しない**（IMP-250）。
// editmode.js（ツールバーの淡色）・viewer.js（手順 6d）・docswitch.js（leaveDocument）がこのモジュールを import する。
// 仮の見た目（包む・外す）と、選択の中の文字の修飾の読み取りは formatdom.js（状態を持たない）。

import { isEditBoxFocused, refuseIfEditing } from "./blockedit.js";
import { openColorList } from "./contextmenu.js";
import { COLOR_PREFIX, charsOf, colorOf, currentRange, inside, select, unwrap, wrap } from "./formatdom.js";
import { isOwnRef, ownRef } from "./refs.js";
import { state } from "./state.js";
import { S } from "./strings.js";
import { $, isTabKey } from "./util.js";
import { clearUntil, offsetOf, rangeAt, visibleText } from "./visible.js";

// COLORS は色の一覧（FR-147 の表の名前と順。Go 側は IMP-123 の TextColors、CSS は DSP-010 のトークン）。
export const COLORS = [
  { name: "red", label: S.colorRed },
  { name: "orange", label: S.colorOrange },
  { name: "yellow", label: S.colorYellow },
  { name: "green", label: S.colorGreen },
  { name: "blue", label: S.colorBlue },
  { name: "purple", label: S.colorPurple },
  { name: "gray", label: S.colorGray },
];
const DEFAULT_COLOR = "default";

// KINDS は修飾できるブロックの目印の種類（IMP-265 の使える条件の 3。段落・見出しなどの text と表のセル）
const KINDS = ["text", "cell"];
// TYPING は入力欄（検索バー・編集欄。FR-146 の「入力欄の中では働かない」。IMP-244 の入力欄と同じ）
const TYPING = "input.search-input, input.cell-editor, textarea.code-editor, textarea.comment-input";
const TYPING_AREAS = "#searchbar, .cell-editor-box, .code-editor-box, #commentbubble";
const BUTTONS = ["btn-strike", "btn-color"];
// STRUCK は取り消し線の要素（~~ と <del> は del、手書きの <s> と <strike>。IMP-265 の「外す操作とみなす」）
const STRUCK = "del, s, strike";

let deps = { api: null, notify() {} };

// saved は、修飾できる選択の Range の控え（IMP-265 の「L1 の選択範囲」）。**要素へフォーカスが移ると WebKit は選択を
// 解除する**ため、ツールバーの中にフォーカスがある間はこれで判定し、実行の前に当て直す（BUG-053）。
let saved = null;
// byTab は、直前の操作が Tab / Shift+Tab だったか。ツールバーに着く前に通る所（ツリーの項目・見出しのアンカー・リンク）で
// 解かれた選択を、利用者が解いた選択と見分ける（UI-021。4.134.0）
let byTab = false;
// kept は、送った修飾の控え { kind, index, start, end, block, wraps }。自分の書き込みの直後の再描画で、
// 同じ目印のブロックの同じ位置へ選択を当て直す（restoreSelection）。
let kept = null;
let scheduled = false;

// initFormat はツールバーの修飾のボタンと選択の監視を配線する（IMP-265）。given: { api, notify(error) }。
export function initFormat(given) {
  deps = { ...deps, ...given };

  for (const id of BUTTONS) {
    const button = $(id);
    // **フォーカスを移さない**（UI-021, BUG-019）。WebKit は要素へフォーカスを移すと文書の選択範囲を解除する。
    // ここを外すと、L1 でだけ「押しても何も起きない」になる。mousedown も止める（NFR-061。IMP-249 と同じ）
    for (const type of ["pointerdown", "mousedown"]) button.addEventListener(type, (event) => event.preventDefault());
  }
  $("btn-strike").addEventListener("click", () => toggleStrike());
  $("btn-color").addEventListener("click", onColorButton);

  // **ツールバーへフォーカスが入るたびに、控えた選択を当て直す**（BUG-053）。途中のボタン（? と編集モード）で選択が
  // 解かれたままだと、修飾のボタンが淡色になり、フォーカスを受けられない
  $("toolbar").addEventListener("focusin", reselect);
  document.addEventListener("keydown", (event) => (byTab = isTabKey(event)), true);
  document.addEventListener("pointerdown", onPointerDown, true);
  document.addEventListener("selectionchange", onSelectionChange);
}

// canFormat は修飾を使えるかを返す（IMP-265 の使える条件の 1〜4）。
export function canFormat() {
  return target() !== null;
}

// canColor は文字色を使えるかを返す（canFormat() かつ GitHub view でない。FR-072, FR-147。4.131.0）。付けても GitHub view の
// 画面には出ず、気づかずに書き込むことになるため（利用者の判断）。取り消し線は使える。
export function canColor() {
  return !state.gitHubView && canFormat();
}

// selectionState は選択の全体の修飾を返す（右クリックメニューと色の一覧の印。UI-085, DSP-141）。
//   strike: 選択の中の文字（空白を除く）がすべて取り消し線の中、color: すべてが同じ色ならその名前（無ければ null）
export function selectionState() {
  const found = target();
  const result = { strike: false, color: null };
  if (!found) return result;

  const marks = charsOf(found).map((element) => ({ struck: inside(element, STRUCK, found.block), color: colorOf(element, found.block) }));
  if (marks.length === 0) return result;

  result.strike = marks.every((mark) => mark.struck);
  const first = marks[0].color;
  result.color = first && marks.every((mark) => mark.color === first) ? first : null;
  return result;
}

// toggleStrike は取り消し線を付ける・外す（Ctrl+Shift+X・ツールバー・メニュー）。使えなければ false。
//
// **外す操作では仮の見た目を出さない**（祖先の <del> が引いた線は子孫から消せない。FR-146, NFR-012。4.81.0）。
// 外すかどうかの正は Go 側（IMP-124 の 5）であり、ここは見た目だけを決める。
//
// **編集欄が開いている間は、入口で拒む**（IMP-244 の「各ハンドラの入口で refuseIfEditing()」。選択が無くても）。
// 編集欄の中（Save / Cancel を含む）にフォーカスがあれば入力欄の扱いで、何もしない（FR-146）。
export function toggleStrike() {
  if (isEditBoxFocused()) return false;
  if (refuseIfEditing()) return true;
  const found = target();
  if (!found) return false;

  const removing = selectionState().strike;
  reselect();
  send(found, { strike: true }, removing ? null : "fmt-pending-strike");
  return true;
}

// applyColor は色を付ける・替える・外す（色の一覧・メニューのサブメニュー）。name は COLORS の名前か "default"。
export function applyColor(name) {
  if (name !== DEFAULT_COLOR && !COLORS.some((color) => color.name === name)) return false;
  if (state.gitHubView) return false; // 入口でも確かめる（canColor。IMP-265。4.131.0）

  const found = target();
  if (!found) return false;
  if (refuseIfEditing()) return true;

  reselect();
  send(found, { color: name }, name === DEFAULT_COLOR ? "fmt-pending-default" : `fmt-pending-color ${COLOR_PREFIX}${name}`);
  return true;
}

// updateFormatButtons はツールバーの 2 つのボタンの淡色を切り替える（UI-021）。selectionchange（rAF でまとめる）と
// editmode.js の描画から呼ぶ。
// GitHub view の間は文字色だけ淡色（canColor。4.131.0）。
export function updateFormatButtons() {
  const usable = canFormat();
  $("btn-strike").disabled = !usable;
  $("btn-color").disabled = !(usable && !state.gitHubView);
}

// restoreSelection は、自分の修飾の書き込みの直後の再描画（trigger が edit）で、控えた選択を同じ目印のブロックの
// 同じ位置へ当て直す（IMP-220 の手順 6d, FR-146）。**それ以外の再描画が先に届いたら当て直さず、控えを捨てる**
// （DSP-352。4.76.0）。修飾は見える文字を変えない（IMP-124 の 9）ため、同じ位置が同じ文字を指す。
export function restoreSelection(trigger) {
  const op = kept;
  kept = null;
  if (!op || trigger !== "edit") return;

  const block = nthBlock(op.kind, op.index);
  select(block ? rangeAt(block, op.start, op.end) : null);
}

// clearFormatState は控えた選択と Range を捨てる（leaveDocument から。IMP-250。4.76.0）。
export function clearFormatState() {
  saved = null;
  kept = null;
}

function onColorButton(event) {
  if (!canColor()) return;
  if (refuseIfEditing()) return;

  // 控えた選択を当て直してから開く（一覧は開く前の選択を控える。BUG-019）。キーで押した click は detail が 0
  reselect();
  openColorList($("btn-color"), { byKey: event.detail === 0 });
}

// reselect は、ツールバーの中にフォーカスがある間（控えた Range で判定する間）、控えた Range を選択に当て直す（IMP-265）。
// 修飾できない控え（編集モードを終えた後など）は当てない。
function reselect() {
  const found = inToolbar() ? target() : null;
  if (found) select(found.range);
}

// onSelectionChange は修飾できる選択の Range を控え、ボタンの淡色を requestAnimationFrame でまとめて切り替える。
//
// **修飾できない選択になったら控えを捨てる**——捨てないと、本文を押して選択を解いてからツールバーへ移ったときに、古い
// 選択が戻る（4.130.0）。**捨てないのは、選択が空になり、それがフォーカスの移動で解かれたとみなせるときだけ**（BUG-053）:
// ツールバーの中にフォーカスがある・直前の操作が Tab だった。空でなければ選び直したもの（Ctrl+A など）なので、どこに
// フォーカスがあっても捨てる。
function onSelectionChange() {
  const range = currentRange();
  const found = selectionTarget(range);
  if (found) saved = found.range.cloneRange();
  else if (!isEmpty(range) || !(inToolbar() || byTab)) saved = null;

  if (scheduled) return;
  scheduled = true;
  requestAnimationFrame(() => {
    scheduled = false;
    // 修飾のボタンの上で Ctrl+A を押すと、そのボタンが淡色になる。**先に隣の「編集モード」のボタンへ移す**（淡色にすると
    // フォーカスが body へ落ちる。移し先は群を隠すときと同じ。IMP-260）。選んだばかりの選択は当て直す（WebKit は解く）
    if (BUTTONS.includes(document.activeElement?.id) && !canFormat()) {
      const range = currentRange()?.cloneRange();
      $("btn-editmode").focus({ preventScroll: true });
      select(range);
    }
    updateFormatButtons();
  });
}

// onPointerDown は、押下を「Tab での移動ではない」と控える。**本文の中の押下では、選択がもう空なら控えを捨てる**——ツリーなどを
// 通って空になった後に本文を押しても selectionchange が届かず、そのまま戻ると古い選択が戻る（IMP-265。4.134.0）。
function onPointerDown(event) {
  byTab = false;
  if ($("viewer").contains(event.target) && isEmpty(currentRange())) saved = null;
}

// target は修飾の対象 { block, kind, range, start, end } を返す。使えなければ null。
// **ツールバーの中にフォーカスがある間は控えた Range で判定する**（IMP-265 の使える条件の 2。4.130.0 で、修飾の 2 つの
// ボタンからツールバーの全体に広げた。Shift+Tab は途中のボタンを 1 つずつ通る）。
function target() {
  return selectionTarget(inToolbar() ? liveSaved() : currentRange());
}

function selectionTarget(range) {
  if (!state.editMode || !state.doc || !state.doc.textRefs) return null;
  if (!range || range.collapsed || isTyping(range)) return null;

  // 両端が同じ 1 つの修飾できるブロックの見える文字の中にある（使える条件の 3）。**ブロックは始まりの端から決め、
  // 終わりの端はそのブロックの中の位置として求める**——別のブロックや、リストの項目の数えない部分（入れ子のブロック）に
  // あれば offsetOf は -1 を返す（始まりだけが -1 になることは文書の順から起こらない）。
  // 位置は、始まりを start、終わりを end の端で求める（部品の中の端は部品を含む側。IMP-266。4.92.0）
  const block = blockOf(range.startContainer);
  if (!block) return null;

  const start = offsetOf(block, range.startContainer, range.startOffset, "start");
  const end = offsetOf(block, range.endContainer, range.endOffset, "end");
  if (start >= 0 && end < 0) return tripleClicked(block, range, start);
  if (end <= start) return null;

  return { block, kind: kindOf(block), range, start, end };
}

// tripleClicked は、終わりの端がブロックの外にある選択のうち、**そこまでの間に見える文字が 1 つも無いもの**を、ブロックの
// 文字の終わりまでを選んだものとして返す（FR-146。BUG-125）。3 回クリックの選択の終わりは、次のブロックの先頭（文書の
// 最後では本文の外の要素の先頭）になる。1 文字でもあれば、2 つのブロックにまたがる選択なので null。
function tripleClicked(block, range, start) {
  const end = [...visibleText(block)].length;
  if (end <= start || !clearUntil(block, $("markdown"), range.endContainer, range.endOffset)) return null;

  const whole = rangeAt(block, start, end);
  const trimmed = range.cloneRange();
  trimmed.setEnd(whole.endContainer, whole.endOffset);
  return { block, kind: kindOf(block), range: trimmed, start, end };
}

function kindOf(block) {
  return KINDS.find((kind) => isOwnRef(block, kind));
}

// isTyping は選択の端かフォーカスが入力欄（検索バー・編集欄）にあるかを返す（使える条件の 4）。**Chromium では
// どちらも構造が保証する**（入力欄にフォーカスがあると選択の端は入力欄の位置へ移り、検索バーは本文の外・編集欄では
// 潰れた範囲になる）が、選択の表し方をエンジンに委ねない（NFR-061）。
function isTyping(range) {
  const active = document.activeElement;
  if (active instanceof Element && active.matches(TYPING)) return true;
  return [range.startContainer, range.endContainer].some((node) => {
    const element = node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement;
    return Boolean(element && element.closest(TYPING_AREAS));
  });
}

// blockOf は node から祖先へたどり、鍵の合う text か cell の目印を持つ最も近い要素を返す（#markdown の中だけ）。
function blockOf(node) {
  const markdown = $("markdown");
  let element = node && (node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement);
  for (; element && element !== markdown; element = element.parentElement) {
    if (!markdown.contains(element)) return null;
    if (KINDS.some((kind) => isOwnRef(element, kind))) return element;
  }
  return null;
}

// nthBlock / indexOf は、同じ種類の鍵の合うブロックを文書の順に並べたときの位置で引く（再描画の後の「同じ目印」）。
// **目印の番号を読まずに数える**（鍵を読むのは refs.js だけ。IMP-260）。mediabuttons.js の diagramNumberOf と同じ考え方。
function ownBlocks(kind) {
  return [...$("markdown").querySelectorAll("[data-ref]")].filter((element) => isOwnRef(element, kind));
}

function indexOf(block, kind) {
  return ownBlocks(kind).indexOf(block);
}

function nthBlock(kind, index) {
  return index >= 0 ? ownBlocks(kind)[index] || null : null;
}

// send は修飾の指示を送る（IMP-265 の「送るもの」）。pendingClass があれば、送る前に選んだ文字を仮の span で包む。
function send(found, style, pendingClass) {
  const { block, kind, start, end } = found;
  const ref = ownRef(block, kind);
  const visible = visibleText(block);

  const op = { kind, index: indexOf(block, kind), start, end, block, wraps: [] };
  if (pendingClass) op.wraps = wrap(found.range, block, pendingClass);
  kept = op;

  deps.api
    .applyFormat(ref, start, end, visible, style)
    .then((result) => settle(op, result))
    .catch(() => settle(op, null));
}

// settle は結果で整える（DSP-321）。changed なら再描画を待つ（notice が format-widened なら警告）。changed が偽・
// stale・error なら仮の見た目を外し、当て直しの控えを捨てる。error は知らせる（format-rejected は警告。IMP-315）。
function settle(op, result) {
  if (result && result.changed) {
    if (result.notice) deps.notify({ kind: result.notice });
    return;
  }

  if (kept === op) kept = null;
  unwrap(op);
  if (result && result.error) deps.notify(result.error);
}

function isEmpty(range) {
  return !range || range.collapsed;
}

function inToolbar() {
  return $("toolbar").contains(document.activeElement);
}

// liveSaved は控えた Range を返す。控えた位置が DOM から外れていれば（再描画・文書の切り替え）null。
function liveSaved() {
  return saved && saved.startContainer.isConnected && saved.endContainer.isConnected ? saved : null;
}
