// linkring.js — 図の中のリンクのフォーカスの枠（DSP-016, IMP-296, UI-021, NFR-061。4.326.0）。
//
// WebKitGTK は、SVG の中の要素に付けた outline を描かない（計算後の値は正しく、:focus-visible も当たっている）。
// キーボードで図の中のリンク（Mermaid の click・PlantUML の [[URL]]）へ移っても、枠がどこにも見えなかった（BUG-237）。
// **outline が実際に描かれたかを測る方法は無い**ので、両方の環境で同じ四角を、リンクの中に置いて示す。
//
// **見せるかどうかは CSS が決める**（components.css の .link-ring。:focus-visible のときだけ）。ここは置くだけにする——
// フォーカスを受けた時点では、:focus-visible がまだ決まっていないことがある。
//
// **自前の他のモジュールを import しない**（IMP-200。描画スモーク（UT-843）が直接読む）。

const SVG_NS = "http://www.w3.org/2000/svg";
const RING = "link-ring";

// initLinkRing は root（#markdown）の中のフォーカスの出入りを受ける（main.js が 1 回だけ呼ぶ）。
export function initLinkRing(root) {
  root.addEventListener("focusin", (event) => place(event.target));
  root.addEventListener("focusout", (event) => dropRings(event.target));
}

// place は、SVG のリンクの最後の子に、リンクを囲む四角を足す。**大きさは <a> の座標のまま使う**——図の縮小・原寸表示・
// 位置の変化に、求め直さずに付いていく。測れなければ足さない（base.css の outline が残る）。
function place(link) {
  if (link.localName !== "a" || !link.ownerSVGElement) return;

  let box;
  try {
    box = link.getBBox();
  } catch {
    return;
  }
  if (box.width <= 0 && box.height <= 0) return;

  dropRings(link);
  const ring = document.createElementNS(SVG_NS, "rect");
  ring.setAttribute("class", RING);
  for (const name of ["x", "y", "width", "height"]) ring.setAttribute(name, String(box[name]));
  link.append(ring);
}

// dropRings は element の中の枠を除く（フォーカスが離れたとき・図の PNG 保存の複製。IMP-255）。
export function dropRings(element) {
  for (const ring of element.querySelectorAll(`.${RING}`)) ring.remove();
}

// isRingOnly は、MutationObserver の知らせが、枠の出し入れだけかを返す。本文の変化を見張る所（commentplace.js・
// hscroll.js）が、位置を求め直さずに済ませるために使う（文字も大きさも変わらない）。
export function isRingOnly(records) {
  return records.every((record) => {
    const nodes = [...record.addedNodes, ...record.removedNodes];
    return nodes.length > 0 && nodes.every((node) => node.nodeType === Node.ELEMENT_NODE && node.classList.contains(RING));
  });
}
