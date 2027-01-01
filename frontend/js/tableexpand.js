// tableexpand.js — 表の拡大画面（FR-126, UI-104, IMP-259, DSP-176。4.186.0）。
//
// 図と画像の拡大画面（expand.js）と同じ #expand-view に、別の操作バーと舞台を入れて使う。舞台は縦と横に動く器で、文字を選べる。
//
// **表の要素そのものを移す**（複製しない）——並べ替え（IMP-229）の状態と行の順が、本文の表と 1 つで済む。本文には、同じ大きさの代わりの
// 要素を残す。**移している間、本文の位置を求め直すもの（行番号・コメント・重ねる横スクロールバー・表のボタン）は、#app の
// is-table-expanded を見て休む。**
//
// **expand.js と互いに import しない**（IMP-200）。どちらが開いているかの振り分けは pngwire.js が行う。

import { buildTableBar, comboOf, commandOf } from "./expandbar.js";
import { pinHScroll } from "./hscroll.js";
import { holdTable } from "./readpos.js";
import { state } from "./state.js";
import { S } from "./strings.js";
import { $, isTabKey, overlayScrollbarWidth } from "./util.js";

const [MIN_ZOOM, MAX_ZOOM, STEP] = [50, 300, 10]; // 文字の大きさ（%）。本文の表示倍率と同じ刻み（FR-126, FR-081）
const [SLOW_MS, CALM_MS] = [50, 120]; // 前の反映がこれより長くかかった表では、落ち着くのを待ってまとめる（IMP-242 と同じ）
const FIXED_SHARE = 1 / 3; // 左の列を固定する幅の上限（舞台の幅に対する割合。FR-126）
const ROW_PEEK = 20; // 開くときは、行が本文ペインの上端にこれだけ（低い行では半分）残っていれば、見えていた最初の行とする

// スクロールするキー（UI-104）。舞台にフォーカスがあれば、WebView が動かす
const SCROLL_KEYS = ["ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "PageUp", "PageDown", "Home", "End"];

let deps = { focusViewer() {}, onClosed() {} };
let parts = null;

// view は開いている間の状態。閉じていれば null。
//   table / key / opener / placeholder  移した表と、戻すための控え
//   others   #expand-view に元から入っていたもの（図と画像の操作バーと舞台）
//   zoom     文字の大きさ
//   lent     本文が描き直される間、表を本文へ返しているときの、舞台の位置 { scrollTop, scrollLeft }（lendTable）。ほかは null
//   head     上端に固定した見出し（無ければ null）、fixed は固定した左の列の幅（固定しなければ 0）、merged はセルの結合があるか
//   left / opened  本文の表の横の位置と、開いた直後の舞台の横の位置（動かしていなければ、本文の位置をそのまま戻す）
let view = null;
let slow = false;
let frame = 0;
let timer = 0;

// initTableExpand は操作バーと舞台を作る。given: { focusViewer(), onClosed() }。onClosed は、表を本文へ戻した後、フォーカスを戻す前に呼ぶ。
export function initTableExpand(given) {
  deps = { ...deps, ...given };
  const actions = {
    zoomOut: () => setZoom(view.zoom - STEP),
    zoomIn: () => setZoom(view.zoom + STEP),
    close: () => closeTableExpand(),
  };
  parts = { stage: document.createElement("div"), ...buildTableBar(actions, isTableExpandOpen) };
  parts.stage.tabIndex = -1;
  for (const element of [parts.bar, parts.stage]) {
    element.addEventListener("wheel", onWheel, { passive: false });
    element.addEventListener("keydown", trapTab);
  }
  new ResizeObserver(fixColumn).observe(parts.stage, { box: "border-box" });
}

export function isTableExpandOpen() {
  return view !== null;
}

// openTableExpand は表を移して開く。key は表の番号（`table:<n>`）、opener は押したボタン。
export function openTableExpand(table, key, opener) {
  if (view || !table.isConnected) return;
  holdTable(table); // 図を描いている途中でも、本文の表の高さを保つ（IMP-267。4.196.0）

  const from = placeOf(table, $("viewer").getBoundingClientRect().top, startEdge(table), table.scrollLeft !== 0, ROW_PEEK);
  view = { table: null, key, opener, placeholder: null, others: [], zoom: 100, lent: null, head: null, fixed: 0, merged: false, left: table.scrollLeft, opened: 0, unpin() {} };
  slow = false;
  $("app").classList.add("is-table-expanded");

  // 本文の表と同じ規則（文字・罫線・しま模様・GitHub view）を当てるため、本文と同じクラスを持たせる（DSP-176）
  // 左の列は、固定するものとして組み、広ければ外す（大きな表で、組み直しが 1 回で済む）
  parts.stage.className = "expand-stage markdown-body is-column-fixed";
  parts.stage.classList.toggle("is-markdown", state.doc !== null && state.doc.kind === "markdown");
  parts.stage.style.setProperty("--table-zoom", "100");
  showZoom();

  const root = $("expand-view");
  view.others = [...root.childNodes];
  root.replaceChildren(parts.bar, parts.stage);
  root.classList.add("is-table");
  moveIn(table);
  root.hidden = false;
  $("statusbar").toggleAttribute("inert", true); // 覆わないが、操作は受け付けない（UI-104）

  fixColumn();
  goTo({ ...from, down: 0 }); // 途中まで見えていた行は、行の頭から見せる
  view.opened = parts.stage.scrollLeft;
  // スクロールバーが重なる形（L1）では、元のものは薄れて見えなくなる（FR-125 と同じ理由）
  if (overlayScrollbarWidth() > 0) view.unpin = pinHScroll(parts.stage, root);
  parts.stage.focus({ preventScroll: true });
}

// closeTableExpand は表を本文へ戻して閉じる。閉じたら true、開いていなければ false。
export function closeTableExpand() {
  if (!view) return false;

  const { table, key, opener, placeholder, left, opened } = view;
  const { stage } = parts;
  const moved = Math.abs(stage.scrollLeft - opened) > 1;
  const atEnd = Math.abs(stage.scrollLeft) >= stage.scrollWidth - stage.clientWidth - 1;
  const at = placeOf(table, 0, startEdge(stage) + (isRtl(table) ? -view.fixed : view.fixed), stage.scrollLeft !== 0);
  const viewer = $("viewer");
  const top = viewer.scrollTop;
  hide();

  if (placeholder.isConnected) {
    placeholder.replaceWith(table);
    if (!moved) table.scrollLeft = left;
    else if (atEnd) table.scrollLeft = isRtl(table) ? -table.scrollWidth : table.scrollWidth;
    else scrollToColumn(table, table, startEdge(table), at);
    viewer.scrollTop = top; // 本文は動かさない（FR-122）
  } else {
    table.remove(); // 同じ番号の表が無くなった
  }
  deps.onClosed();

  const again = document.querySelector(`.table-actions[data-table-key="${key}"] > button`);
  const back = [opener, again].find((button) => button && button.isConnected && !button.hidden);
  if (back) back.focus({ preventScroll: true });
  else deps.focusViewer();
  return true;
}

// lendTable は、同じ文書が描き直される前に、開いている表を本文の元の所へ返す（IMP-220 の手順 0a。4.196.0）。**描き直しの手順は、どれも
// 本文の中だけを見る**——折りたたみの順番・数式・編集の印・行の目印から、表が抜け落ちない。手順 10c の onTablesReady が、新しい表を移す。
export function lendTable() {
  if (!view || !view.placeholder.isConnected) return;
  const { stage } = parts;
  view.lent = { scrollTop: stage.scrollTop, scrollLeft: stage.scrollLeft };
  if (view.table.contains(document.activeElement)) stage.focus({ preventScroll: true });
  if (view.head) view.head.classList.remove("is-table-head");
  view.placeholder.replaceWith(view.table);
}

// onTablesReady は、同じ文書が描き直された後に、開いていた表と同じ番号の新しい表を舞台へ移す（FR-122, DSP-352）。無ければ閉じる。
export function onTablesReady(root) {
  if (!view) return;

  const actions = root.querySelector(`.table-actions[data-table-key="${view.key}"]`);
  if (!actions) {
    closeTableExpand();
    return;
  }
  const { stage } = parts;
  const { scrollTop, scrollLeft } = view.lent ?? stage;
  view.lent = null;
  moveIn(actions.nextElementSibling);
  fixColumn();
  stage.scrollTop = scrollTop;
  stage.scrollLeft = scrollLeft;
}

// dropTableExpand は、文書の切り替えと状態画面への移行で、移していた表を捨てて閉じる。フォーカスは戻さない（IMP-250）。
export function dropTableExpand() {
  if (!view) return;
  const { table } = view;
  hide();
  table.remove();
}

// handleTableExpandKey は UI-104 の表のキーを扱う（扱ったら true）。Esc は IMP-244 の振り分けが先に閉じる。Ctrl+C と、スクロールの
// キーは、WebView の既定の動作に任せる（false）。
export function handleTableExpandKey(event) {
  if (!view) return false;

  const combo = comboOf(event);
  if (combo === "Ctrl+a") {
    getSelection().selectAllChildren(view.table);
    return true;
  }
  // 操作バーのボタンにフォーカスがあっても、表を動かせるようにする
  if (SCROLL_KEYS.includes(combo) && !parts.stage.contains(document.activeElement)) parts.stage.focus({ preventScroll: true });

  const id = commandOf(combo);
  if (id === "actual") setZoom(100);
  else if (id === "zoomIn" || id === "zoomOut") parts[id].click();
  else return false;
  return true;
}

// moveIn は表を舞台へ移し、元の位置に同じ大きさの代わりの要素を置く。
function moveIn(table) {
  const box = table.getBoundingClientRect();
  const style = getComputedStyle(table);
  const placeholder = document.createElement("span");
  placeholder.className = "expand-placeholder";
  placeholder.style.setProperty("--placeholder-width", `${box.width}px`);
  placeholder.style.setProperty("--placeholder-height", `${box.height}px`);
  placeholder.style.margin = style.margin;
  placeholder.style.cssFloat = style.float;
  table.replaceWith(placeholder);
  parts.stage.replaceChildren(table);
  parts.stage.dir = isRtl(table) ? "rtl" : "ltr";

  view.table = table;
  view.placeholder = placeholder;
  view.merged = [...table.querySelectorAll("[colspan], [rowspan]")].some((cell) => cell.closest("table") === table && (cell.colSpan > 1 || cell.rowSpan > 1));
  view.head = headOf(table);
  if (view.head) view.head.classList.add("is-table-head");
}

// headOf は、上端に固定する見出しを返す。thead（2 行でも丸ごと）か、thead の無い表（生 HTML）では、すべて th でできた先頭の行。
function headOf(table) {
  if (table.tHead) return table.tHead;
  const first = table.rows[0];
  return first && table.rows.length > 1 && [...first.cells].every((cell) => cell.matches("th") && cell.rowSpan === 1) ? first : null;
}

function hide() {
  const root = $("expand-view");
  view.unpin();
  if (view.head) view.head.classList.remove("is-table-head");
  cancelAnimationFrame(frame);
  clearTimeout(timer);
  frame = 0;
  root.hidden = true;
  root.classList.remove("is-table");
  root.replaceChildren(...view.others);
  $("statusbar").toggleAttribute("inert", false);
  $("app").classList.remove("is-table-expanded");
  view = null;
}

// fixColumn は、左の列を固定するかを決める（FR-126）。開いたとき・文字の大きさ・ウィンドウの幅が変わったとき。
function fixColumn() {
  if (!view) return;
  const first = view.merged || !view.table.rows[0] ? null : view.table.rows[0].cells[0];
  const width = first ? first.getBoundingClientRect().width : 0;
  view.fixed = width <= parts.stage.clientWidth * FIXED_SHARE ? width : 0;
  parts.stage.classList.toggle("is-column-fixed", view.fixed > 0);
}

// setZoom は文字の大きさを変える。**数字はその場で変え、表への反映は 1 回にまとめる**（大きな表では、1 回に 1 秒近くかかる）。
function setZoom(percent) {
  const next = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, percent));
  if (next === view.zoom) return;

  view.zoom = next;
  showZoom();
  if (slow) {
    clearTimeout(timer);
    timer = setTimeout(applyZoom, CALM_MS);
  } else if (!frame) {
    frame = requestAnimationFrame(applyZoom);
  }
}

function applyZoom() {
  frame = 0;
  const begin = performance.now();
  const { stage } = parts;
  const at = placeInStage();
  stage.style.setProperty("--table-zoom", String(view.zoom));
  fixColumn();
  goTo(at);
  slow = performance.now() - begin > SLOW_MS;
}

function showZoom() {
  parts.zoomValue.textContent = S.expandZoom(view.zoom);
  parts.zoomOut.setAttribute("aria-disabled", String(view.zoom <= MIN_ZOOM));
  parts.zoomIn.setAttribute("aria-disabled", String(view.zoom >= MAX_ZOOM));
}

function onWheel(event) {
  if (!view || !event.ctrlKey || event.deltaY === 0) return;
  event.preventDefault();
  setZoom(view.zoom + (event.deltaY < 0 ? STEP : -STEP));
}

// trapTab は、操作バーと並べ替えのボタンの間を巡らせる（UI-104）。
function trapTab(event) {
  if (!isTabKey(event)) return;
  event.preventDefault();

  // GitHub view の間は、並べ替えのボタンを出していない（DSP-024）
  const buttons = [...parts.bar.querySelectorAll("button"), ...parts.stage.querySelectorAll(".sort-btn")].filter((button) => button.getClientRects().length > 0);
  const index = buttons.indexOf(document.activeElement);
  const next = event.shiftKey ? (index > 0 ? index : buttons.length) - 1 : (index + 1) % buttons.length;
  buttons[next].focus({ preventScroll: true });
  if (parts.stage.contains(buttons[next])) reveal(buttons[next].closest("th"));
}

// reveal は、見出しのセルが見える所まで横に動かす（固定した左の列の下に隠さない）。縦は動かさない——見出しは、いつも上端に見えている。
function reveal(cell) {
  const { stage } = parts;
  if (view.fixed > 0 && cell.cellIndex === 0) return;

  const box = stage.getBoundingClientRect();
  const [left, right] = [box.left + stage.clientLeft, box.left + stage.clientLeft + stage.clientWidth];
  const [near, far] = isRtl(view.table) ? [left, right - view.fixed] : [left + view.fixed, right];
  const rect = cell.getBoundingClientRect();
  if (rect.left < near) stage.scrollLeft += rect.left - near;
  else if (rect.right > far) stage.scrollLeft += Math.min(rect.right - far, rect.left - near);
}

const isRtl = (table) => getComputedStyle(table).direction === "rtl";

// startEdge は、器の始まりの端（左端。右から左に書く表では右端）の横の位置。
function startEdge(scroller) {
  const left = scroller.getBoundingClientRect().left + scroller.clientLeft;
  return isRtl(scroller) ? left + scroller.clientWidth : left;
}

// placeOf は、表のうち、高さ top と横の位置 edge に見えている所を { row, down, column, across } で返す。down と across は、その行と列の中の
// 割合。**表の幅も行の高さも、移した先と文字の大きさで変わる**ので、px では持たない。見出しより上なら row は、scrolled が偽（横の始まり）
// なら column は null。peek px より少ししか残っていない行は、次の行にする。
function placeOf(table, top, edge, scrolled, peek = 1) {
  const rows = [...table.rows].filter((row) => !row.parentElement.matches("thead") && !row.matches(".is-table-head"));
  const boxes = rows.map((row) => row.getBoundingClientRect());
  const at = boxes.findIndex((box) => box.bottom - top >= Math.min(peek, box.height / 2));
  const row = at > 0 || (at === 0 && boxes[0].top < top + 1) ? rows[at] : null;
  const down = row ? Math.max(0, (top - boxes[at].top) / boxes[at].height) : 0;
  if (!scrolled) return { row, down, column: null, across: 0 };

  const rtl = isRtl(table);
  for (const column of table.rows[0].cells) {
    const box = column.getBoundingClientRect();
    const passed = rtl ? box.right - edge : edge - box.left;
    if (passed < box.width - 1) return { row, down, column, across: Math.max(0, passed / box.width) };
  }
  return { row, down, column: null, across: 0 };
}

// headBottom は、固定した見出しの下端の高さ（見出しが無ければ、舞台の上端）。
function headBottom() {
  const top = parts.stage.getBoundingClientRect().top;
  return view.head ? top + view.head.getBoundingClientRect().height : top;
}

function placeInStage() {
  const { stage } = parts;
  const edge = startEdge(stage) + (isRtl(view.table) ? -view.fixed : view.fixed);
  const at = placeOf(view.table, headBottom(), edge, stage.scrollLeft !== 0);
  return stage.scrollTop === 0 ? { ...at, row: null } : at;
}

// goTo は、placeOf で求めた所が、固定した見出しのすぐ下・固定した左の列のすぐ隣に来るように、舞台を動かす。
function goTo(at) {
  const { stage } = parts;
  if (at.row) {
    const box = at.row.getBoundingClientRect();
    stage.scrollTop += box.top + box.height * at.down - headBottom();
  } else {
    stage.scrollTop = 0;
  }
  scrollToColumn(stage, view.table, startEdge(stage) + (isRtl(view.table) ? -view.fixed : view.fixed), at);
}

// scrollToColumn は、器 scroller を、列 at.column の中の割合 at.across の所が、横の位置 edge に来るように動かす。
function scrollToColumn(scroller, table, edge, at) {
  if (!at.column) {
    scroller.scrollLeft = 0;
    return;
  }
  const box = at.column.getBoundingClientRect();
  if (isRtl(table)) scroller.scrollLeft += box.right - box.width * at.across - edge;
  else scroller.scrollLeft += box.left + box.width * at.across - edge;
}
