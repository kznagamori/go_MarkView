// imageframe.js — 本文の画像を包む器（IMP-228, DSP-124）。
//
// media.js が 400 行の目安（IMP-011）を超えるため、状態を持たない組み立てと見分けの部分を分けた。**包む前と、位置と大きさを
// 変えない**（段落の中の流れを崩さない）。**自前のモジュールのうち util.js だけを import する。**

import { $, imageUnit } from "./util.js";

// frameImage は読み込めた画像を `span.media-image > span.media-frame > img` に包み、{ outer, frame } を返す。
//
// **img が <picture> の直接の子なら、<picture> の要素ごと包む**（IMP-228。BUG-100）——img だけを包むと <source> が効かなくなる。
// align・大きさを読む相手は中の img のまま。
export function frameImage(img) {
  const outer = document.createElement("span");
  outer.className = "media-image";
  writeAlign(outer, img);
  writePercent(outer, img);

  const frame = document.createElement("span");
  frame.className = "media-frame";

  const unit = imageUnit(img);
  unit.replaceWith(outer);
  frame.appendChild(unit);
  outer.appendChild(frame);
  return { outer, frame };
}

// writeAlign は生 HTML の img の align を器へ写す。
//
// left / right は器が回り込む（IMP-228, DSP-121, DSP-124。BUG-041）。包むと img の回り込みは inline-block の器の中に閉じ、
// 本文に効かない。値は読むだけで、img の属性は書き換えない（値の形は IMP-116 が縛る。大文字も通すので、小文字にして比べる）。
//
// 文字との縦の位置（top・middle・absmiddle など。center も）は、**包む前の img の計算後の vertical-align を器へ写す**
// （4.160.0。BUG-085）。値の読み替えはエンジンの規則のまま使う（表を持たない）。器の高さを画像の高さにする印
// （is-align-inline）も付ける——器が 1 行分の高さを持つと、画像ではなく器の中央が文字にそろう（BUG-096）。
function writeAlign(outer, img) {
  const align = (img.getAttribute("align") || "").toLowerCase();
  if (align === "left" || align === "right") outer.classList.add(`is-align-${align}`);
  else if (align) {
    outer.classList.add("is-align-inline");
    outer.style.verticalAlign = getComputedStyle(img).verticalAlign;
  }
}

// writePercent は `width` が `%` の画像の割合を器へ写す（IMP-228, DSP-124。BUG-100）。
//
// 器は中身に合わせて縮む inline-block なので、img に割合を付けたままでは「自分の大きさの割合」になる。**値の頭の数だけを
// 読む**——`width=50%/>` と書くと値は `50%/` になり、そのまま CSS に入れると無効になる。割合になるのは、**数のすぐ後ろに `%` が
// ある値だけ**である（ブラウザの読み方と同じ。BUG-148）: `50.%` は 50 %、`50 %` は 50px。`200px`・`200px;` の形は、ブラウザが
// 数字として読むので何もしない。左右の余白（hspace）も器へ写す（中の画像は器の幅いっぱいなので、残すと器からはみ出す）。
function writePercent(outer, img) {
  const width = img.getAttribute("width") || "";
  if (!/^\s*\d+(?:\.\d*)?%/.test(width)) return;

  outer.classList.add("is-percent");
  outer.style.setProperty("--media-percent", `${parseFloat(width)}%`);
  if (img.hasAttribute("hspace")) outer.style.setProperty("--media-hspace", getComputedStyle(img).marginLeft);
}

// keepScrollTop は、いまの本文ペインの位置を控え、それを戻す関数を返す（IMP-228。BUG-233）。
//
// 大きさを持たない SVG は、器に入れてから is-fluid が付くまで高さが 0 になる。classifyImage がその間に幅を測ると、本文が一瞬短く
// 組まれ、下のほうを見ていると、エンジンが位置を上へ切り詰める——高さは戻るが、位置は戻らない。**控えるのは、器に入れる前**とする
// （入れた後では、読むだけで切り詰められる）。
export function keepScrollTop() {
  const viewer = $("viewer");
  const top = viewer.scrollTop;
  return () => {
    if (viewer.scrollTop !== top) viewer.scrollTop = top;
  };
}

// classifyImage は、固有の大きさを持たない画像（width / height の無い SVG）を見分け、器を本文の幅いっぱいに
// する（BUG-029, IMP-228, DSP-124）。**naturalWidth が 0 か、器が描かれているのに画像の幅が 0 に縮んだもの**。
// 器（inline-block）は中身に合わせて縮むため、大きさを持たない SVG はその中で幅 0 になる（包む前は本文の幅
// いっぱいに描かれる。GitHub と同じ）。**naturalWidth だけでは見分けられない**——Chromium は 300 と返す。
// 器が描かれていない（閉じた <details> の中）ときは決めずに残し、media.js の scheduleUpdate（toggle と幅の変化）で決め直す。
// **書き手が width / height を指定した画像（生 HTML。数字・px・%。IMP-116）は見分けず、その大きさで描く。**
export function classifyImage(entry) {
  if (entry.fluid !== null) return;

  const img = entry.target;
  if (img.hasAttribute("width") || img.hasAttribute("height")) entry.fluid = false;
  else if (img.naturalWidth === 0) entry.fluid = true;
  else if (entry.outer.getClientRects().length === 0) return;
  else entry.fluid = img.getBoundingClientRect().width === 0;
  entry.outer.classList.toggle("is-fluid", entry.fluid);
}
