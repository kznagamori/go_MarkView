// redraw.js — 同じ文書の再描画で引き継ぐ状態の控えと当て直し（IMP-220 の手順 0a・1・6a・11, DSP-352, FR-014）。
//
// viewer.js が 400 行の目安（IMP-011）を超えるため分けた。**呼び出しの順序は viewer.js の renderDocument が決める**
// （IMP-220）。**このモジュールは viewer.js / overlay.js / main.js / navigate.js / docswitch.js を import しない。**

import { captureCodeViews } from "./codeview.js";
import { captureMedia } from "./media.js";
import { isOwnRef } from "./refs.js";
import { captureSort } from "./tablesort.js";

// openByDocument は、文書に open と書かれていて、はじめから開いている <details>（BUG-081）。読み手が開閉を変えたかを、
// いまの状態と比べて見分けるために持つ。本文を差し替えた要素は、誰も持たなくなれば消える。
let openByDocument = new WeakSet();

// noteDetails は、差し替えた直後の（まだ誰も触っていない）<details> の開閉を控える（IMP-220 の手順 1）。
export function noteDetails(markdown) {
  openByDocument = new WeakSet(markdown.querySelectorAll("details[open]"));
}

// captureRedraw は、同じ文書の再描画（1.7）で引き継ぐ状態を差し替える前の DOM から控える
// （IMP-220 の手順 0a, DSP-352）。**state.doc を差し替える前に呼ぶ**（前の描画の鍵で照合する）。
//
//   details      **開閉が文書に書かれたものと違う** <details> の、順番（#markdown の中の出現順）といまの開閉
//   checkbox     フォーカスのあるチェックボックスの順番（鍵の合う task の目印を持つものの中で）。無ければ -1
//   sort         表の並べ替えの写し（IMP-229 の captureSort）。無ければ null
//   media        原寸表示の写し（IMP-228 の captureMedia）。無ければ null
//   codeViews    コードの表示にした図の写し（IMP-257 の captureCodeViews）。無ければ null
//
// **チェックボックスの順番は目印の番号を読まずに数える。** 鍵を読むのは refs.js だけであり（IMP-260）、
// 鍵の合う task の要素を文書の順に並べたときの位置は、目印の番号（Go 側が文書の順に振る。IMP-120）と
// 一致する。
export function captureRedraw(markdown) {
  const details = [];
  markdown.querySelectorAll("details").forEach((element, index) => {
    if (element.open !== openByDocument.has(element)) details.push({ index, open: element.open });
  });

  const active = document.activeElement;
  const checkbox = markdown.contains(active) ? ownTaskCheckboxes(markdown).indexOf(active) : -1;

  return { details, checkbox, sort: captureSort(), media: captureMedia(), codeViews: captureCodeViews() };
}

// restoreDetails は控えた順番の <details> を、控えた開閉に戻す（IMP-220 の手順 6a, FR-014）。
//
// **開いたものだけでなく、閉じたものも戻す**——はじめから開いている折りたたみ（<details open>）を閉じた読み手に、再描画の
// たびに開いて見せない。**触っていないものは文書のとおりのままにする**——書き手がエディタで open を書き足せば開き、
// 消せば閉じる。順番が文書の中に無くなっていれば何もしない（折りたたみを消す編集の後など）。
export function restoreDetails(markdown, details) {
  const all = markdown.querySelectorAll("details");
  for (const { index, open } of details) {
    if (index < all.length) all[index].open = open;
  }
}

// ownTaskCheckboxes は鍵の合うタスクのチェックボックスを文書の順に返す（IMP-260）。
export function ownTaskCheckboxes(markdown) {
  return [...markdown.querySelectorAll('input[type="checkbox"]')].filter((input) => isOwnRef(input, "task"));
}
