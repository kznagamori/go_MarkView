// tablebutton.js — 画面に収まらない表の Expand のボタン（FR-126, UI-053, IMP-259, DSP-176。4.186.0）。
//
// **ボタンは、表の直前に置いた高さ 0 の器（.table-actions）に入れる。** 表はそれ自体が横に動く器（DSP-122）なので、中に置くと内容と一緒に
// 流れる。包むと、末尾の余白の規則・検索・行の目印の並びに響く。
//
// **ボタンは、要る表が近くに来たときに初めて作る。** 表が 1,000 個ある文書で、すべてに作って IntersectionObserver で見張ると、L1 で
// スクロールの 1 コマが 7 ms 延びた（NFR-012）。空の器は、ただの高さ 0 のブロックで、位置も持たせない（markdown.css）。
//
// **strings.js と util.js だけを import する**（IMP-200）。

import { S } from "./strings.js";
import { $, icon, overlayScrollbarWidth } from "./util.js";

const SIZE = 28; // ボタンの一辺（DSP-124）
const GAP = 2; // 表の右端との間（DSP-176）

let deps = { onExpand() {}, focusViewer() {} };
let holders = []; // 本文の表の直前に置いた器
let tops = null; // 器の、本文の中での高さ。大きさが変わったら捨てる（スクロールのたびに全件を測り直さない）
let scrollbar = 0; // 本文に重なるスクロールバーが押下を受け取る幅（L1）。その下に置いたボタンは押せない
let frame = 0;
let placedAt = 0; // 最後に決め直したときの、本文のスクロール位置

// initTableButtons は見張りを始める。given: { onExpand(table, key, button), focusViewer() }。
export function initTableButtons(given) {
  deps = { ...deps, ...given };
  scrollbar = overlayScrollbarWidth();

  // 上下 1 画面までは決めてあるので、前から半画面動いたら決め直す
  const viewer = $("viewer");
  viewer.addEventListener("scroll", () => {
    if (Math.abs(viewer.scrollTop - placedAt) > viewer.clientHeight / 2) schedule();
  }, { passive: true });

  // 幅・倍率・図の描き終わり・ペインの開閉で決め直す
  const resized = new ResizeObserver(() => {
    tops = null;
    schedule();
  });
  for (const id of ["viewer", "markdown", "commentpane"]) resized.observe($(id));
}

// attachTableButtons は、本文の表に番号を振り、空の器を置く（IMP-220 の手順 6c の後）。
export function attachTableButtons(root) {
  // 表の中の表と、Front Matter の表は対象にしない（FR-126）
  const tables = [...root.querySelectorAll("table")].filter((table) => !table.parentElement.closest("table, .front-matter"));
  holders = tables.map((table, number) => {
    const holder = document.createElement("div");
    holder.className = "table-actions";
    holder.dataset.tableKey = `table:${number}`;
    table.before(holder);
    return holder;
  });
  tops = null;
  schedule();
}

// buttonIn は、器のボタンを返す（無ければ作る）。表は、拡大画面から戻っていれば、いつも器のすぐ後ろにある。
function buttonIn(holder) {
  if (holder.firstElementChild) return holder.firstElementChild;

  const button = document.createElement("button");
  button.type = "button";
  button.className = "media-btn media-btn-expand";
  button.dataset.tip = S.tipExpand;
  button.setAttribute("aria-label", S.tipExpand);
  button.appendChild(icon("icon-expand"));
  button.addEventListener("click", () => deps.onExpand(holder.nextElementSibling, holder.dataset.tableKey, button));
  holder.appendChild(button);
  return button;
}

// refreshTableButtons は、いま決め直す（表の拡大画面を閉じた直後。フォーカスを戻す先を、先に出しておく）。
export function refreshTableButtons() {
  cancelAnimationFrame(frame);
  tops = null;
  update();
}

function schedule() {
  if (!frame) frame = requestAnimationFrame(update);
}

// update は、出すかと位置を決める。**すべて読んでから書く**（NFR-012）。
function update() {
  frame = 0;
  if ($("app").classList.contains("is-table-expanded")) return; // 表が本文に無い（IMP-259）

  const viewer = $("viewer");
  const comments = $("commentpane");
  const pane = viewer.getBoundingClientRect();
  const edge = comments.hidden ? pane.left + viewer.clientWidth - scrollbar : comments.getBoundingClientRect().left;
  placedAt = viewer.scrollTop;
  if (!tops) tops = holders.map((holder) => holder.getBoundingClientRect().top - pane.top + placedAt);
  // 本文を差し替えて、まだ番号を振り直していない間は、前の器が残っている
  const near = holders.filter((holder, i) => holder.isConnected && tops[i] > placedAt - pane.height && tops[i] < placedAt + pane.height * 2);
  const plans = near.map((holder) => {
    const table = holder.nextElementSibling;
    const origin = holder.getBoundingClientRect();
    const box = table.getBoundingClientRect();
    const shown = table.scrollWidth > table.clientWidth + 1 || box.height > viewer.clientHeight;
    return { holder, shown, left: Math.min(box.right + GAP, edge - SIZE) - origin.left, top: box.top - origin.top };
  });

  for (const { holder, shown, left, top } of plans) {
    if (!shown && !holder.firstElementChild) continue;
    const button = buttonIn(holder);
    // 隠す前に、フォーカスを本文ペインへ移す（IMP-202）
    if (!shown && button === document.activeElement) deps.focusViewer();
    button.hidden = !shown;
    button.style.left = `${left}px`;
    button.style.top = `${top}px`;
  }
}
