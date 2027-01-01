// outline.js — アウトラインペイン（FR-040〜043, IMP-222, IMP-224, DSP-113, DSP-340）。
//
// 見出しは Go 側が返す DocumentDTO.headings から作る（IMP-117）。
// **HTML を走査して見出しを抽出しない。** 抽出規則を 2 か所に持たないため。

import { moveTo } from "./readpos.js";
import { S } from "./strings.js";
import { $, clear, findHeading, openAncestorDetails } from "./util.js";
import { flushZoom } from "./zoom.js";

// 現在位置を決める線は、本文ペインの上から 15 %（FR-042, IMP-222）。**線より上のすべてを見張る**（4.130.0。BUG-061）。
// 見出しは「線より上か下か」の 2 つに分かれ、現在位置が変わるときは必ずどれかの見出しが線をまたぐ。上端から 15 % の
// 帯だけを見張ると、帯を飛び越えた移動（スクロールバー・End / Home）は「無い → 無い」で通知が来ず、強調が止まる。
const ABOVE_LINE = "10000000px 0px -85% 0px";
const LINE_RATIO = 0.15;

let observer = null;
let order = []; // 文書順の見出し { id, element }。observeHeadings が本文を差し替えるたびに作り直す
let active = ""; // いま強調している見出し ID
let deps = {}; // main.js が渡すもの（initOutline）

// initOutline はアウトラインを初期化する（IMP-211）。
//
// クリックは #outline の 1 か所で受ける（IMP-322 と同じ考え方）。deps は focusViewer（IMP-220。viewer.js を import すると循環する）。
export function initOutline(handlers) {
  deps = handlers;
  $("outline").addEventListener("click", onClick);
}

// renderOutline は見出し一覧を組み立てる（IMP-224）。
export function renderOutline(headings) {
  const list = $("outline");
  clear(list);
  active = "";

  if (!headings || headings.length === 0) {
    list.appendChild(emptyItem());
    return;
  }

  const depths = relativeDepths(headings);

  headings.forEach((heading, index) => {
    list.appendChild(createItem(heading, depths[index]));
  });
}

// observeHeadings はスクロール連動の監視対象を作り直す（IMP-222, FR-042）。
//
// **スクロールイベントで全見出しの座標を計算する方式を採らない**（AR-051）。**要素はここで 1 回だけ引いて控える**
// （syncActive では引き直さない。BUG-043）。
export function observeHeadings(root, headings) {
  if (observer) observer.disconnect();

  order = [];

  observer = new IntersectionObserver(syncActive, {
    root: $("viewer"),
    rootMargin: ABOVE_LINE,
    threshold: 0,
  });

  for (const heading of headings || []) {
    if (!heading.id) continue; // アンカーを持たない見出しは移動先にできない

    // **完全な id で見出しの要素だけを探す**（findHeading。IMP-222, AR-053）。root は #markdown。
    const element = findHeading(heading.id);
    if (!element || !root.contains(element)) continue;

    order.push({ id: heading.id, element });
    observer.observe(element);
  }
}

// syncActive は現在位置を判定して強調を移す（FR-042, DSP-340）。
//
// **監視は「いつ計算するか」だけに使い、判定はその時点の実座標で行う。** entry の履歴を
// 積み上げて現在位置を持つ方式だと、通知を 1 つ落としたところで古い状態が残る。
// 位置をプログラムから飛ばしたとき（アウトラインのクリック、アンカー移動、位置の復元）は、
// 通知を待たずに呼ばれる（すぐ変えるため。IMP-222）。
//
// 座標を読むのは見出しが線をまたいだときだけであり、スクロールのたびではない（AR-051）。
export function syncActive() {
  const viewer = $("viewer");
  const line = viewer.getBoundingClientRect().top + viewer.clientHeight * LINE_RATIO;

  // 判定は「線より上にある最後の見出し」（FR-042）。
  let found = "";
  for (const { id, element } of order) {
    if (element.getBoundingClientRect().top > line) break;

    found = id;
  }

  setActive(found);
}

// setActive は強調を移す。**変わったときだけ DOM を触る**（IMP-222）。
function setActive(id) {
  if (id === active) return;

  const list = $("outline");
  const previous = list.querySelector(".outline-item.current");
  if (previous) previous.classList.remove("current");

  active = id;
  if (!id) return;

  const item = itemFor(list, id);
  if (!item) return;

  item.classList.add("current");
  ensureVisible(item);
}

// ensureVisible はアウトラインペインの外に出た項目だけを引き寄せる（IMP-222）。
//
// **見える範囲の上端は、上に留まる見出しの行の下端**（4.130.0。BUG-060）。ペインの上端で見ると、見出しの行の下に
// 隠れた項目を「見えている」とみなす。動かす先は、項目の scroll-margin-top（DSP-113）がずらす。
function ensureVisible(item) {
  const pane = $("pane-outline");
  const itemBox = item.getBoundingClientRect();
  const top = pane.querySelector(".pane-title").getBoundingClientRect().bottom;

  if (itemBox.top < top || itemBox.bottom > pane.getBoundingClientRect().bottom) {
    item.scrollIntoView({ block: "nearest" });
  }
}

// onClick は本文の該当見出しへ移動する（FR-041）。
//
// **スムーススクロールを使わない。** 即座に移動する。
function onClick(event) {
  const item = event.target.closest("li[data-id]");
  if (!item) return;

  // 項目はフォーカスを受け取らないので、押すと body へ落ちている。戻さないと、続けて押した PageDown で本文が動かない（UI-051。BUG-243）
  deps.focusViewer();

  // **findInDocument と document.getElementById を使わない**（IMP-224, AR-053）。前者は接頭辞を
  // 補って先に探すため `## user-content-foo` の見出しへ移り、後者は画面の要素に当たる（BUG-011）。
  const target = findHeading(item.dataset.id);
  if (!target) return;

  // **アウトラインは折りたたみの中の見出しも項目として並べる**（IMP-224）。
  openAncestorDetails(target);
  flushZoom(); // 反映を待っている倍率があれば、先に済ませる（IMP-242）
  moveTo({ element: target }); // 本文のリンクと同じく、図を描き終えるまで上端に保つ（FR-014。4.196.0）
  syncActive();
}

// relativeDepths は見出しの相対的な深さを返す（FR-040）。
//
// **レベルが飛んでいても段は飛ばさない。** `#` の次が `###` でも 1 段下げる。
// ソース上の階層をそのまま反映しつつ、見た目が不自然に深くなるのを避ける。
function relativeDepths(headings) {
  const stack = [];

  return headings.map((heading) => {
    while (stack.length > 0 && stack[stack.length - 1] >= heading.level) {
      stack.pop();
    }
    const depth = stack.length;
    stack.push(heading.level);

    return depth;
  });
}

function createItem(heading, depth) {
  const item = document.createElement("li");
  item.className = "outline-item";
  item.dataset.level = String(heading.level);
  item.style.setProperty("--depth", String(depth));

  if (heading.id) item.dataset.id = heading.id;

  const text = document.createElement("span");
  text.className = "outline-text";
  text.textContent = heading.text;
  // 長い見出しは 1 行で省略し、全文はツールチップで示す（DSP-113）。
  text.title = heading.text;
  item.appendChild(text);

  return item;
}

function emptyItem() {
  const item = document.createElement("li");
  item.className = "outline-empty";
  item.textContent = S.noHeadings;

  return item;
}

function itemFor(list, id) {
  for (const item of list.children) {
    if (item.dataset.id === id) return item;
  }

  return null;
}
