// commentfloat.js — 文字を選ぶと浮かぶ Comment のボタン（#commentbtn。IMP-280, UI-059, DSP-133。FR-161。4.169.0）。
//
// **選び終わってから出す**（ドラッグの途中では出さない）。selectionchange では消すことだけを行う。押しても選択を失わないよう、
// フォーカスを移さない——**WebKit は要素へフォーカスを移すと文書の選択範囲を解除する**（BUG-019）。押したときに使うのは、出したときに
// 控えた範囲である。
//
// 自前のモジュールは strings.js と util.js だけを import する（IMP-200）。付けられるかの判断と、押したときの処理は comments.js が渡す。

import { S } from "./strings.js";
import { $, iconSvg } from "./util.js";

const GAP = 4; // 選択の終わりの右下から空ける幅（DSP-133）
const MARGIN = 8; // 本文ペインの左右の端から空ける幅

let deps = { canAdd: () => false, add() {} };
let range = null; // 出したときに控えた選択範囲。出していなければ null

// initFloat はボタンを組み立てて配線する。given: { canAdd(range), add(range) }。
export function initFloat(given) {
  deps = { ...deps, ...given };

  const button = $("commentbtn");
  button.append(iconSvg("icon-comments"), document.createTextNode(S.commentButton));
  // **Tab では移れないようにする**——WebKit では、移った時点で選択が外れてボタンが消え、フォーカスが body へ落ちる。文字を選ぶ操作と
  // 同じく、マウスで使う（UI-059 のキーボードの制限）
  button.tabIndex = -1;
  for (const type of ["pointerdown", "mousedown"]) button.addEventListener(type, (event) => event.preventDefault());
  button.addEventListener("click", () => {
    const chosen = range;
    hideFloat();
    if (chosen) deps.add(chosen);
  });

  document.addEventListener("selectionchange", () => {
    if (range && !isSame(selected(), range)) hideFloat();
  });
  // 選択は、押した所を離した後に決まる（選択の中をクリックしたときは、離してから外れる）ので、次のタスクで見る
  for (const type of ["pointerup", "keyup"]) document.addEventListener(type, () => setTimeout(showFloat));
}

// showFloat は、いまの選択にコメントを付けられれば、ボタンを出す。
function showFloat() {
  const chosen = selected();
  if (!chosen || (range && isSame(chosen, range))) return;
  if (!deps.canAdd(chosen)) {
    hideFloat();
    return;
  }
  range = chosen.cloneRange();
  $("commentbtn").hidden = false;
  placeFloat();
}

export function hideFloat() {
  range = null;
  $("commentbtn").hidden = true;
}

// placeFloat は、ボタンを選択の終わりの右下に置く。#viewer の右端（コメントペインの手前）に収める。
export function placeFloat() {
  if (!range) return;

  const rect = endOf(range);
  if (!rect) {
    hideFloat();
    return;
  }
  const button = $("commentbtn");
  const viewer = $("viewer");
  const frame = viewer.getBoundingClientRect();
  const limit = $("commentpane").offsetLeft - MARGIN - button.offsetWidth;
  const left = Math.max(MARGIN, Math.min(rect.right - frame.left - viewer.clientLeft + GAP, limit));
  button.style.setProperty("--float-left", `${Math.round(left)}px`);
  button.style.setProperty("--float-top", `${Math.round(rect.bottom - frame.top - viewer.clientTop + viewer.scrollTop + GAP)}px`);
}

function selected() {
  const selection = getSelection();
  return selection && selection.rangeCount > 0 && !selection.isCollapsed ? selection.getRangeAt(0) : null;
}

function isSame(a, b) {
  return a !== null && a.startContainer === b.startContainer && a.startOffset === b.startOffset && a.endContainer === b.endContainer && a.endOffset === b.endOffset;
}

// endOf は、選択の中の最後の文字の矩形を返す。**範囲の全体の矩形を求めない**——全選択では、大きな文書で数百 ms 止まる。段落を 3 回
// 押して選ぶと、終わりが次の段落の頭になるので、文字のある所まで前へたどる。
function endOf(range) {
  const { endContainer, endOffset, commonAncestorContainer: root } = range;
  const walker = document.createTreeWalker(root.nodeType === Node.TEXT_NODE ? root.parentNode : root, NodeFilter.SHOW_TEXT);
  let node = endContainer;
  let stop = endOffset;
  if (node.nodeType !== Node.TEXT_NODE) {
    // 終わりが要素なら、その位置の前にある最後の文字
    walker.currentNode = endContainer.childNodes[endOffset] ?? lastInside(endContainer);
    node = endContainer.childNodes[endOffset] ? walker.previousNode() : lastText(walker);
    stop = node ? node.length : 0;
  } else {
    walker.currentNode = node;
  }

  for (; node; node = walker.previousNode(), stop = node ? node.length : 0) {
    for (let i = stop; i > 0; i -= 1) {
      if (/\s/.test(node.data[i - 1])) continue;
      const one = document.createRange();
      one.setStart(node, i - 1);
      one.setEnd(node, i);
      if (range.comparePoint(node, i - 1) < 0) return null;
      const rect = one.getBoundingClientRect();
      if (rect.height > 0) return rect;
      break;
    }
  }
  return null;
}

function lastInside(element) {
  let node = element;
  while (node.lastChild) node = node.lastChild;
  return node;
}

function lastText(walker) {
  const { currentNode } = walker;
  return currentNode.nodeType === Node.TEXT_NODE ? currentNode : walker.previousNode();
}
