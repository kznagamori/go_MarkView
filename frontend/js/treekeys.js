// treekeys.js — ファイルツリーのキーボード操作と、Tab の着地点（UI-031, IMP-248, DSP-330）。
//
// **展開・折りたたみ・開く処理は filetree.js が持ち、関数で受け取る**（filetree.js が 400 行の目安（IMP-011）を超えるため
// 分けた。4.143.0）。自前のモジュールは treenodes.js と util.js だけを import する（filetree.js を import しない）。

import { childGroup, rowOf } from "./treenodes.js";
import { $ } from "./util.js";

// KEY_ACTIVE は「キーで選んだ項目」の印（4.130.0。BUG-054）。フォーカスリングはこの印でも出す——WebKitGTK は、マウスで
// 押した後にスクリプトの focus() で移した項目へ :focus-visible を立てず、どこにいるかが見えなかった。
const KEY_ACTIVE = "is-key-active";

// left は、フォーカスがツリーの外へ出たときに印の付いていた項目。メニューやダイアログを閉じて同じ項目へ戻ったら、印も戻す
// （WebKitGTK は、スクリプトで戻したフォーカスに :focus-visible を立てないことがある。UI-031）。
let left = null;

let actions = { activate: async () => {}, expand: async () => {}, collapse() {} };

// initTreeKeys はツリーのキーと着地点を配線する。given: { activate(item), expand(item), collapse(item) }。
export function initTreeKeys(given) {
  actions = given;

  const tree = $("tree");
  tree.addEventListener("keydown", onKeyDown);
  // **roving tabindex の付け替えはここ 1 か所で行う**（IMP-248）。
  // クリック・Tab・キーでの移動のどれで来ても同じ規則になる。
  tree.addEventListener("focusin", onFocusIn);
  // 印は、マウスを押したときと、フォーカスがツリーの外へ出たときに外す。**ウィンドウがフォーカスを失っただけなら
  // 残す**（戻ったときも同じ項目にいる。そのときも focusout は届くが、activeElement はその項目のままである）
  tree.addEventListener("pointerdown", () => {
    left = null;
    markKeyActive(null);
  });
  tree.addEventListener("focusout", (event) => {
    const inside = event.relatedTarget instanceof Node && tree.contains(event.relatedTarget);
    if (inside || document.activeElement === event.target) return;
    left = isKeyActive(event.target) ? event.target : null;
    markKeyActive(null);
  });
}

// onKeyDown はツリーのキーボード操作を扱う（UI-031, IMP-248）。扱ったら、いまの項目（↑ / ↓ では移った先）に印を付け、
// 見える所へ出す（マウスで遠くへスクロールした後や、端で動けなかったときも、いまどこにいるかが見えるように）。
function onKeyDown(event) {
  // **修飾キー付きは扱わない。** Alt+← / Alt+→ は履歴の移動、Alt+↑ は「上へ」である
  // （UI-090, IMP-244）。ここで奪うと戻れなくなる。
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;

  const item = event.target.closest("li[data-path]");
  if (!item) return;

  const expanded = item.getAttribute("aria-expanded") === "true";
  let at = item;

  switch (event.key) {
    case "ArrowDown":
      at = moveFocus(item, 1);
      break;

    case "ArrowUp":
      at = moveFocus(item, -1);
      break;

    case "ArrowRight":
      // **展開するだけ。子へは移らない**（UI-031）。
      if (isDir(item) && !expanded) actions.expand(item);
      break;

    case "ArrowLeft":
      // **折りたたむだけ。親へは移らない**（UI-031, IMP-248 の NOTE）。
      if (isDir(item) && expanded) actions.collapse(item);
      break;

    case "Enter":
      actions.activate(item);
      break;

    default:
      // 他のキーは素通りさせる。
      return;
  }

  event.preventDefault();
  markKeyActive(at);
  // **block を省かない。** 既定値では本文ペインまで動きうる。**li ではなく行を見る**——開いた li は配下の全体を含み、
  // ペインより高いと「もう見えている」とみなされて動かない（子から ↑ で戻った行が見えなかった。UI-031）
  rowOf(at).scrollIntoView({ block: "nearest" });
}

// onFocusIn は着地点を、いまフォーカスした項目へ移す（IMP-248）。
function onFocusIn(event) {
  const item = event.target.closest("li[data-path]");
  if (!item) return;
  setRovingTarget(item);
  if (item === left) markKeyActive(item);
  left = null;
}

// markKeyActive は「キーで選んだ項目」の印を item へ移す。null なら外すだけ（同時に 1 つだけ）。
export function markKeyActive(item) {
  for (const other of $("tree").querySelectorAll(`.${KEY_ACTIVE}`)) other.classList.remove(KEY_ACTIVE);
  if (item) item.classList.add(KEY_ACTIVE);
}

// isKeyActive は item に「キーで選んだ項目」の印が付いているかを返す（ツリーを組み直しても引き継ぐため。IMP-273）。
export function isKeyActive(item) {
  return item.classList.contains(KEY_ACTIVE);
}

function isDir(item) {
  return item.dataset.dir === "true";
}

// moveFocus は見えている項目の間を 1 つ動き、いまいる項目を返す（IMP-248）。端では動かない。
function moveFocus(item, step) {
  const items = visibleItems();
  const next = items[items.indexOf(item) + step];
  if (!next) return item;

  next.focus({ preventScroll: true });
  return next;
}

// visibleItems は見えている項目を上から順に返す（IMP-248）。
//
// **折りたたまれた中へは降りない。** 群は hidden 属性で切り替えており
// （IMP-202）、hidden ならその配下は見えていない。
// 切り詰めの行（li.tree-more）は data-path を持たないため入らない。
function visibleItems() {
  const out = [];

  walkVisible($("tree"), out);

  return out;
}

function walkVisible(container, out) {
  for (const item of container.children) {
    if (!item.dataset.path) continue;

    out.push(item);

    const group = childGroup(item);
    if (group && !group.hidden) walkVisible(group, out);
  }
}

// refreshFocusTarget は Tab の着地点を 1 つに保つ（IMP-248 の roving tabindex）。
//
// **ツリーを組み直すたびに呼ぶ。** 着地点の要素が組み直しで消えると、
// Tab がツリーを素通りする。
export function refreshFocusTarget() {
  const items = visibleItems();
  if (items.length === 0) return;

  const focused = items.find((item) => item === document.activeElement);
  const selected = items.find((item) => item.classList.contains("selected"));

  setRovingTarget(focused || selected || items[0]);
}

// setRovingTarget は tabindex="0" を 1 つだけにする（IMP-248）。
function setRovingTarget(wanted) {
  for (const item of $("tree").querySelectorAll("li[data-path]")) {
    item.tabIndex = item === wanted ? 0 : -1;
  }
}

// focusTree はツリーの着地点（tabindex="0" の項目）へフォーカスを移す。項目が無ければ false（IMP-270, IMP-273, DSP-330）。
export function focusTree() {
  const landing = $("tree").querySelector('li.tree-item[tabindex="0"]');
  if (landing) landing.focus({ preventScroll: true });
  return Boolean(landing);
}
