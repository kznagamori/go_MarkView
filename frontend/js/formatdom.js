// formatdom.js — 選んだ文字の仮の見た目と、選択の中の文字の修飾の読み取り（IMP-265, DSP-321）。
//
// **状態を持たない。** 何を送るか・いつ控えるかは format.js が持つ（400 行の目安（IMP-011）を超えるため分けた。
// 4.143.0）。自前のモジュールは visible.js だけを import する。

import { rangeAt } from "./visible.js";

// UNWRAPPED は仮の見た目で包まない要素（画面が足した要素と、1 文字と数える部品。IMP-266）
const UNWRAPPED = ".heading-anchor, .sort-btn, .media-actions, .copy-btn, .math-inline, .img-broken, sup";
export const COLOR_PREFIX = "md-color-";

// wrap は範囲の中のテキストを、テキストノードごとに仮の span で包む（要素の境界をまたいで 1 つの span で包まない）。
// 包みは見える文字を変えない（IMP-266 は包みそのものを数えない）。包んだ後は、包んだ文字を選び直す。
export function wrap(range, block, className) {
  const pieces = [];
  const walker = document.createTreeWalker(block, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    if (!range.intersectsNode(node) || (node.parentElement && node.parentElement.closest(UNWRAPPED))) continue;
    const from = node === range.startContainer ? range.startOffset : 0;
    const to = node === range.endContainer ? range.endOffset : node.data.length;
    if (from < to) pieces.push({ node, from, to });
  }

  const spans = pieces.map(({ node, from, to }) => {
    if (to < node.data.length) node.splitText(to);
    const text = from > 0 ? node.splitText(from) : node;
    const span = document.createElement("span");
    span.className = className;
    text.replaceWith(span);
    span.appendChild(text);
    return span;
  });

  if (spans.length > 0) {
    const chosen = document.createRange();
    chosen.setStart(spans[0].firstChild, 0);
    const last = spans[spans.length - 1].firstChild;
    chosen.setEnd(last, last.data.length);
    select(chosen);
  }
  return spans;
}

// unwrap は仮の span を外して元に戻す。**戻すのは、その要素がまだ画面にある場合だけ**（再描画が先に届いていれば、
// 画面は既にファイルの状態を示している。DSP-321）。選択が包みの中にあったら、同じ文字を選び直す。
export function unwrap(op) {
  const live = op.wraps.filter((span) => span.isConnected);
  if (live.length === 0) return;

  const range = currentRange();
  const ours = Boolean(range) && live.some((span) => span.contains(range.startContainer) || span.contains(range.endContainer));
  for (const span of live) {
    const parent = span.parentNode;
    span.replaceWith(...span.childNodes);
    parent.normalize();
  }
  if (ours && op.block.isConnected) select(rangeAt(op.block, op.start, op.end));
}

// charsOf は範囲の中の、空白でない文字を持つテキストノードの親要素を返す（selectionState の判定に使う）。
export function charsOf(found) {
  const { block, range } = found;
  const parents = [];
  const walker = document.createTreeWalker(block, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    if (!range.intersectsNode(node) || (node.parentElement && node.parentElement.closest(UNWRAPPED))) continue;
    const from = node === range.startContainer ? range.startOffset : 0;
    const to = node === range.endContainer ? range.endOffset : node.data.length;
    if (node.data.slice(from, to).trim() !== "") parents.push(node.parentElement);
  }
  return parents;
}

// inside は element がブロックの中で selector の要素の中にあるかを返す。
export function inside(element, selector, block) {
  const found = element.closest(selector);
  return Boolean(found) && block.contains(found);
}

// colorOf は element を包む最も近い色の span の色の名前を返す（無ければ null）。class の md-color-<名前> は
// Go がサニタイズの後に付ける（IMP-116。生 HTML の class は通らない）。
export function colorOf(element, block) {
  for (let node = element; node && node !== block.parentElement; node = node.parentElement) {
    const name = [...node.classList].find((cls) => cls.startsWith(COLOR_PREFIX));
    if (name) return name.slice(COLOR_PREFIX.length);
  }
  return null;
}

export function currentRange() {
  const selection = getSelection();
  return selection && selection.rangeCount > 0 ? selection.getRangeAt(0) : null;
}

// select は Range を選択として当てる。**当て直せないことは失敗ではない**（文字が短くなっていれば例外を投げる）。
export function select(range) {
  if (!range) return;
  const selection = getSelection();
  if (!selection) return;
  try {
    selection.removeAllRanges();
    selection.addRange(range);
  } catch {
    // 当て直さないだけ
  }
}
