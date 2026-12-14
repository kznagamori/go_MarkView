// menukeys.js — 右クリックメニューの中のキーと、「キーで選んだ項目」の印（UI-085, IMP-249, DSP-140, DSP-141）。
//
// 右クリックメニュー・ツリーのメニュー・ツールバーの文字色の一覧（#contextmenu）と、Text color のサブメニュー
// （#contextsubmenu）が使う。**開閉・フォーカスの戻し・選択範囲の控えは contextmenu.js が持つ**（400 行の目安
// （IMP-011）を超えるため分けた。4.143.0）。**util.js だけを import する。**
//
// **項目の塗りを :focus-visible に頼らない**（NFR-061。4.130.0。BUG-054）。WebKitGTK は、マウスで開いた後にスクリプトの
// focus() で移した項目へ :focus-visible を立てず、どの項目を選んでいるか見えなかった。印（is-active）を自分で付ける。

import { isTabKey } from "./util.js";

const ACTIVE = "is-active";

// 最後に見たマウスの位置。**項目が開いた所にマウスが止まっていると、エンジンが mousemove を作って届けることがある**
// ため、位置が変わったときだけ「動いた」とみなす。
const pointer = { x: -1, y: -1 };

// initMenuKeys は、マウスが項目の上で動いたら印を外すよう配線する（:hover と 2 か所を塗らない。IMP-249）。
export function initMenuKeys(roots) {
  window.addEventListener(
    "mousemove",
    (event) => {
      if (event.clientX === pointer.x && event.clientY === pointer.y) return;
      pointer.x = event.clientX;
      pointer.y = event.clientY;

      const item = event.target instanceof Element ? event.target.closest(".contextmenu-item") : null;
      const root = item && roots.find((element) => element.contains(item));
      if (root) markActive(root, null);
    },
    true,
  );
}

// markActive は root の中の印を item へ移す。item が null なら外すだけ。**印は 1 つのメニューに 1 つ**（サブメニューを
// 開いている間は、親の Text color とサブメニューの項目に 1 つずつ）。
export function markActive(root, item) {
  for (const other of root.querySelectorAll(`.${ACTIVE}`)) other.classList.remove(ACTIVE);
  if (item) item.classList.add(ACTIVE);
}

// hasModifier は、メニューの中の操作として扱わない修飾キーが押されているかを返す（Alt+↑ は「上へ」の割り当てであり、
// メニューの表示中は何もしない。UI-035, UI-090, IMP-249）。
export function hasModifier(event) {
  return event.altKey || event.ctrlKey || event.metaKey;
}

// handleMenuKey は ↑ / ↓ で使える項目の間を巡回し、Enter / Space で実行する。Tab は何もしない（メニューの外へ出さない）。
// 扱ったキーなら true。**これらは閉じる契機ではない**（UI-085）。given: { run(item), moved() }。moved はフォーカスを移した
// 後に呼ぶ（選択範囲を当て直す。BUG-019）。
export function handleMenuKey(root, event, { run, moved }) {
  if (isTabKey(event)) return true;
  if (hasModifier(event)) return false;

  const items = [...root.querySelectorAll(".contextmenu-item:not(:disabled)")];
  const index = items.indexOf(document.activeElement);

  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    const step = event.key === "ArrowDown" ? 1 : -1;
    const next = items[index < 0 ? (step > 0 ? 0 : items.length - 1) : (index + step + items.length) % items.length];
    if (next) next.focus({ preventScroll: true });
    markActive(root, next || null);
    moved();
    return true;
  }
  if (event.key === "Enter" || event.key === " ") {
    if (index >= 0) run(items[index]);
    return true;
  }
  return false;
}
