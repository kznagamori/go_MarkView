// diagramfix.js — 描いた Mermaid の図の、影の直し（MD-080, DSP-270, NFR-061, IMP-231。4.186.0）。
//
// **DOM だけを扱い、state を読まない。自前の他のモジュールも import しない**（IMP-200）。使うのは lazy.js の mountDiagram だけで、
// 本文・テーマの描き直し・PNG 保存のための描き直しのすべてがそこを通る。拡大画面は、本文の図をそのまま移す。

const SVG = "http://www.w3.org/2000/svg";

// Mermaid 13 は、影を、付ける要素の 1 つ 1 つの属性 filter="drop-shadow(4px 4px 0 rgb(0 0 0 / 0.06))" に書く。
const SHADOW = /drop-shadow\(((?:[^()]|\([^()]*\))*)\)/g; // 中身。色の関数の括弧を 1 段だけ持つ
const COLOR = /[a-z]+\([^()]*\)|#[0-9a-f]+|\b[a-z]+\b/i;

// shadowFilters は、影を、同じ図の中の <filter><feDropShadow> に替える（BUG-118）。
//
// **WebKitGTK は、SVG の中の要素に付けた CSS の関数の形（drop-shadow()）を描かない。** 両環境で同じ処理にする（分けると、
// 保存した PNG が環境で変わる）。<filter> は値ごとに 1 つ作り、その図の <defs> に置く。**id は図の id を頭に付ける**——ほかの
// 図の <filter> を指すと、その図が消えたり描き直されたりしたときに影も消える。
export function shadowFilters(svg) {
  const ids = new Map();
  for (const element of svg.querySelectorAll('[filter^="drop-shadow("]')) {
    const value = element.getAttribute("filter");
    if (!ids.has(value)) ids.set(value, addFilter(svg, value, `${svg.id}-shadow-${ids.size}`));
    element.setAttribute("filter", `url(#${ids.get(value)})`);
  }
}

// addFilter は value の影を描く <filter> を図へ足し、id を返す。
//
// **色は sRGB で混ぜる**（color-interpolation-filters。既定の linearRGB では、CSS の drop-shadow() と、ぼけた縁の濃さが違う）。
function addFilter(svg, value, id) {
  const filter = make("filter", { id, x: "-50%", y: "-50%", width: "200%", height: "200%", "color-interpolation-filters": "sRGB" });
  for (const [, body] of value.matchAll(SHADOW)) {
    const color = body.match(COLOR)[0];
    const [dx, dy, stdDeviation = 0] = body.replace(color, "").trim().split(/\s+/).map(parseFloat);
    filter.append(make("feDropShadow", { dx, dy, stdDeviation, "flood-color": color }));
  }

  let defs = svg.querySelector(":scope > defs");
  if (!defs) svg.append((defs = make("defs", {})));
  defs.append(filter);
  return id;
}

function make(name, attributes) {
  const element = document.createElementNS(SVG, name);
  for (const [key, text] of Object.entries(attributes)) element.setAttribute(key, text);
  return element;
}
