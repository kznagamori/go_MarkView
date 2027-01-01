// collectshadow.js — 描画スモークテストのページ側で、Mermaid の図の影と、URL を付けたノードの事実を集める
// （BR-054, UT-816, UT-835。MD-080, IMP-231, DSP-270, DSP-024。BUG-117・BUG-118。4.187.0）。**ここでは判定しない。**
//
// 影の付け方は 3 つある。**CSS の関数の形（drop-shadow()）は、WebKitGTK が SVG の中の要素では描かない**ので、本番は、
// 図形の写し（data-shadow。ぼかしの無い影）か、<filter> の <feDropShadow>（ぼかしのある影と、透けた図形の影）に置き換える
// （BUG-230。4.314.0）。どの形でも、画面に出る色とずれを同じ書き方で返す。

const FUNCTION = "drop-shadow(";
const NUMBER = /^-?[\d.]+(?:px)?$/;
const COPY = "[data-shadow]";
const SHAPES = "rect, circle, ellipse, path, polygon, polyline, line";

// isCopy は、影として足した写しの中かを返す。**写しは、影の付いた要素にも、図の色を読む図形にも数えない。**
export const isCopy = (element) => element.closest(COPY) !== null;

// shadowOf は、要素の影を { value, color, leftover, lost } で返す（影が無ければ null）。
//
// value は「色 ずれ ずれ ぼかし」の文字列で、**図ごとの id を含まない**（2 つの図の影を比べられる）。leftover は
// drop-shadow() のまま残っているか。lost は、url(#…) の指す <filter> か、その中の <feDropShadow> が、同じ図に無いか
// （同じ id が前の図にもあれば、ブラウザはそちらを指すので、これも無いものとする。4.190.0）。
export function shadowOf(element, svg) {
  if (isCopy(element)) return null;
  const { filter } = getComputedStyle(element);
  if (!filter || filter === "none") return copiedShadow(element);

  if (filter.includes(FUNCTION)) {
    const color = (filter.match(/rgba?\([^)]*\)/) || [filter])[0];
    const sizes = filter.replace(color, "").replace(FUNCTION, "").replace(")", "").trim().split(/\s+/).filter((part) => NUMBER.test(part));
    return { value: [color, ...sizes.map(parseFloat)].join(" "), color, leftover: true, lost: false };
  }

  // **id で探すのは同じ図の中だけにする。** ほかの図の <filter> を指していれば、その図が消えたときに影も消える
  const id = (filter.match(/^url\(["']?#([^"')]+)["']?\)$/) || [])[1];
  const target = id ? document.getElementById(id) : null;
  const drop = target && svg.contains(target) ? target.querySelector("feDropShadow") : null;
  if (!drop) return { value: filter, color: filter, leftover: false, lost: true };

  const style = getComputedStyle(drop);
  const color = withOpacity(style.floodColor, Number(style.floodOpacity));
  const sizes = [drop.dx.baseVal, drop.dy.baseVal, drop.stdDeviationX.baseVal].map((v) => Number(v.toFixed(3)));
  return { value: [color, ...sizes].join(" "), color, drop: sizes.join(" "), leftover: false, lost: false, flat: sizes[2] === 0 };
}

// copiedShadow は、すぐ前に置いた写しで描いた影を返す（写しが無ければ null）。copy は写しの要素。
function copiedShadow(element) {
  const copy = element.previousElementSibling;
  if (!copy || !copy.matches(COPY)) return null;
  const paint = paintsOf(copy)[0] ?? "none";
  const color = paint === "none" ? paint : withOpacity(paint, Number(getComputedStyle(copy).opacity));
  const moved = matrixOf(element).inverse().multiply(matrixOf(copy)); // 元の要素の座標での、写しのずれ
  const sizes = [moved.e, moved.f, 0].map((v) => Number(v.toFixed(3)));
  return { value: [color, ...sizes].join(" "), color, drop: sizes.join(" "), leftover: false, lost: false, copy };
}

// matrixOf は、要素の transform 属性を 1 つの行列にする。
function matrixOf(element) {
  const list = element.transform.baseVal;
  let matrix = new DOMMatrix();
  for (let i = 0; i < list.numberOfItems; i++) matrix = matrix.multiply(DOMMatrix.fromMatrix(list.getItem(i).matrix));
  return matrix;
}

const shapesIn = (element) => [element, ...element.querySelectorAll("*")].filter((part) => part.matches(SHAPES));

// paintsOf は、図形の塗りと線の色（計算後。重複を除く。none は除く）。
function paintsOf(element) {
  const paints = shapesIn(element).flatMap((shape) => [getComputedStyle(shape).fill, getComputedStyle(shape).stroke]);
  return [...new Set(paints)].filter((paint) => paint !== "none");
}

// isSeeThrough は、要素かその中の図形が透けているかを返す。
function isSeeThrough(element) {
  if (getComputedStyle(element).opacity !== "1") return true;
  return shapesIn(element).some((shape) => {
    const { opacity, fillOpacity, strokeOpacity, fill, stroke } = getComputedStyle(shape);
    return [opacity, fillOpacity, strokeOpacity].some((v) => v !== "1") || [fill, stroke].some((paint) => paint.startsWith("rgba("));
  });
}

// faultsOf は、写しが影になっていない所を返す（UT-816 のケース 28）。
function faultsOf(element, copy) {
  const [from, to] = [shapesIn(element), shapesIn(copy)];
  const name = element.localName;
  if (copy.localName !== name || from.length !== to.length) return [`${name}: 図形の種類か数が違う`];
  const faults = [];
  if (paintsOf(copy).length > 1) faults.push(`${name}: 塗りと線の色が違う`);
  if (copy.matches("[id]") || copy.querySelector("[id]")) faults.push(`${name}: id が残っている`);
  if (getComputedStyle(copy).pointerEvents !== "none") faults.push(`${name}: 押せる`);
  from.forEach((shape, i) => {
    const [a, b] = [getComputedStyle(shape), getComputedStyle(to[i])];
    const [p, q] = [shape.getBBox(), to[i].getBBox()];
    if (shape.localName !== to[i].localName) faults.push(`${name}: 図形の種類が違う`);
    if (!["x", "y", "width", "height"].every((key) => Math.abs(p[key] - q[key]) < 0.01)) faults.push(`${name}: 大きさが違う`);
    if (a.strokeWidth !== b.strokeWidth || a.strokeDasharray !== b.strokeDasharray) faults.push(`${name}: 線の太さか破線が違う`);
    if (["fill", "stroke"].some((key) => (a[key] === "none") !== (b[key] === "none"))) faults.push(`${name}: 塗りか線の有無が違う`);
  });
  return faults;
}

// withOpacity は、色に透け具合を掛けて、計算後の値と同じ書き方（rgb(…) か rgba(…)）で返す。
function withOpacity(color, opacity) {
  const parts = (color.match(/[\d.]+/g) || []).map(Number);
  const alpha = Number(((parts[3] ?? 1) * opacity).toFixed(3));
  const rgb = parts.slice(0, 3).join(", ");
  return alpha === 1 ? `rgb(${rgb})` : `rgba(${rgb}, ${alpha})`;
}

// collectShadows は、図（svg）の一覧の影の事実を返す。
//
//	shadows   影の色（重複を除く）
//	filtered  影の付いた要素の数
//	leftovers drop-shadow() のまま残った要素の数
//	lost      指す <filter> が同じ図に無いもの（重複を除く）
//	actors    シーケンス図の登場人物の箱（rect.actor）の数と、そのうち影の付いた数
//	linked    URL を付けたノード（a の中のノード）ごとの、影の有無と、ラベルの文字の色・下線
//	tinted    そのうち、書き手が文字の色を決めたもの（検証用文書では、文字が Own のノード。4.190.0）
//	copies / flatFilters / seeThrough / seeThroughCopies / badCopies / drops  影の描き方（UT-816 のケース 27〜31。4.314.0。
//	          shadowform.go の shadowForms）。**元の図形の隣に無い写しも、badCopies に数える**
export function collectShadows(svgs) {
  const shadows = new Set();
  const lost = new Set();
  const bad = new Set();
  const drops = new Set();
  const out = { filtered: 0, leftovers: 0, actors: 0, actorShadows: 0, linked: [], tinted: [], copies: 0, flatFilters: 0, seeThrough: 0, seeThroughCopies: 0 };

  for (const svg of svgs) {
    const used = new Set();
    for (const element of svg.querySelectorAll("*")) {
      if (isCopy(element)) continue;
      const shadow = shadowOf(element, svg);
      if (element.matches("rect.actor")) out.actors += 1;
      if (!shadow) continue;
      out.filtered += 1;
      shadows.add(shadow.color);
      if (shadow.leftover) out.leftovers += 1;
      if (shadow.lost) lost.add(shadow.value);
      if (element.matches("rect.actor")) out.actorShadows += 1;

      if (shadow.drop) drops.add(shadow.drop);
      const seeThrough = isSeeThrough(element);
      if (seeThrough) out.seeThrough += 1;
      if (shadow.copy) {
        used.add(shadow.copy);
        out.copies += 1;
        if (seeThrough) out.seeThroughCopies += 1;
        for (const fault of faultsOf(element, shadow.copy)) bad.add(fault);
      } else if (shadow.flat && !seeThrough) out.flatFilters += 1;
    }
    if (svg.querySelectorAll(COPY).length !== used.size) bad.add("元の図形の隣に無い写しがある");

    for (const link of svg.querySelectorAll("a")) {
      if (!link.querySelector("rect, path, polygon, circle, ellipse")) continue; // ラベルの中に書いた <a> はノードではない
      const label = lastTextParent(link);
      if (!label) continue;
      const inSVG = label.namespaceURI === "http://www.w3.org/2000/svg";
      const style = getComputedStyle(label);
      (label.textContent.trim() === "Own" ? out.tinted : out.linked).push({
        shadow: [link, ...link.querySelectorAll("*")].some((element) => shadowOf(element, svg) !== null),
        color: inSVG ? style.fill : style.color,
        underline: isUnderlined(label, svg),
      });
    }
  }

  return { ...out, shadows: [...shadows], lost: [...lost], badCopies: [...bad], drops: [...drops] };
}

// lastTextParent は、リンクの中の最後の文字を直に持つ要素を返す（文字が無ければ null）。
function lastTextParent(link) {
  const walker = document.createTreeWalker(link, NodeFilter.SHOW_TEXT);
  let found = null;
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (node.data.trim() !== "" && !node.parentElement.closest("style, title")) found = node.parentElement;
  }
  return found;
}

// isUnderlined は、文字に下線が引かれるかを返す。**下線は継承されず、囲んでいる要素のものがそのまま引かれる**ので、外へたどる。
function isUnderlined(element, svg) {
  for (let e = element; e && e !== svg; e = e.parentElement) {
    if (getComputedStyle(e).textDecorationLine.includes("underline")) return true;
    // foreignObject とインラインブロックの外の下線は、中の文字へ及ばない
    if (e.localName === "foreignObject" || getComputedStyle(e).display === "inline-block") return false;
  }
  return false;
}
