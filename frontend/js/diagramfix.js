// diagramfix.js — 描いた Mermaid の図の、影とリンクの直し（MD-080, DSP-270, DSP-024, NFR-061, IMP-231。4.186.0）。
//
// **DOM だけを扱い、state を読まない。自前の他のモジュールも import しない**（IMP-200）。使うのは lazy.js の mountDiagram だけで、
// 本文・テーマの描き直し・PNG 保存のための描き直しのすべてがそこを通る。拡大画面は、本文の図をそのまま移す。

const SVG = "http://www.w3.org/2000/svg";

// Mermaid 13 は、影を、付ける要素の 1 つ 1 つの属性 filter="drop-shadow(4px 4px 0 rgb(0 0 0 / 0.06))" に書く。
const SHADOW = /drop-shadow\(((?:[^()]|\([^()]*\))*)\)/g; // 中身。色の関数の括弧を 1 段だけ持つ
const COLOR = /[a-z]+\([^()]*\)|#[0-9a-f]+|\b[a-z]+\b/i;
const SHAPES = ["rect", "circle", "ellipse", "path", "polygon", "polyline", "line"];

// drawShadows は、影を、どちらの環境でも出る描き方に替える（BUG-118・BUG-230）。
//
// **WebKitGTK は、SVG の中の要素に付けた CSS の関数の形（drop-shadow()）を描かない。** 両環境で同じ処理にする（分けると、
// 保存した PNG が環境で変わる）。描き方は 2 つある。
//
//   - 図形の写しを、すぐ後ろに置く（copyOf）。ぼかしの無い影だけ
//   - 同じ図の中の <filter><feDropShadow>（addFilter）。写しでは同じ見た目にならないもの。**WebKitGTK は、<filter> の付いた
//     図形を動かすたびに描き直す**ので、拡大画面のドラッグが遅くなる（NFR-012）
//
// **計算後の値をすべて読んでから差し込む**（1 つずつ交互に行うと、差し込むたびに図の全体の体裁を計算し直す）。
export function drawShadows(svg) {
  const elements = [...svg.querySelectorAll('[filter^="drop-shadow("]')];
  const values = new Map(); // 影の値 → その中身（同じ値は 1 回だけ読む）
  for (const element of elements) {
    const value = element.getAttribute("filter");
    if (!values.has(value)) values.set(value, { shadows: parseShadows(svg, value), id: "" });
  }

  const copies = elements.map((element) => copyOf(element, values.get(element.getAttribute("filter")).shadows));
  elements.forEach((element, i) => {
    if (copies[i]) {
      element.before(copies[i]);
      element.removeAttribute("filter");
      return;
    }
    const entry = values.get(element.getAttribute("filter"));
    entry.id ||= addFilter(svg, entry.shadows, `${svg.id}-shadow-${svg.querySelectorAll("feDropShadow").length}`);
    element.setAttribute("filter", `url(#${entry.id})`);
  });
}

// parseShadows は、影の値を { dx, dy, blur, color, paint, alpha } の並びにする。
//
// paint と alpha は、色を、透けない色と透け具合に分けたもの。**エンジンに計算させて読む**——影の値は Mermaid のテーマが決め、
// 資産の更新で色の書き方が変わりうる（図の themeVariables からは変えられない）。分けられなければ、paint は空。
function parseShadows(svg, value) {
  const probe = svg.appendChild(make("g", {}));
  const shadows = [...value.matchAll(SHADOW)].map(([, body]) => {
    const color = body.match(COLOR)[0];
    const [dx, dy, blur = 0] = body.replace(color, "").trim().split(/\s+/).map(parseFloat);
    probe.style.color = color;
    const [, channels = ""] = getComputedStyle(probe).color.match(/^rgba?\(([^)]+)\)$/) || [];
    const [r, g, b, alpha = 1] = channels.split(",").map(Number);
    return { dx, dy, blur, color, paint: channels ? `rgb(${r}, ${g}, ${b})` : "", alpha };
  });
  probe.remove();
  return shadows;
}

// copyOf は、影として後ろに置く、図形の写しを返す。写しでは同じ見た目にならなければ null（IMP-231 の「写し」の条件）。
//
// 線の太さと破線は、属性ごと写したものをそのまま使う（Mermaid 13 は、書き手の指定も含めて属性に書く）。**透け具合は、色にではなく
// 写しの全体に書く**（塗りと線の重なる所が濃くならない）。
// data-shadow は、図の中の図形を選ぶ処理と検査が、写しを除くための印。
function copyOf(element, shadows) {
  if (shadows.length !== 1) return null;
  const [{ dx, dy, blur, paint, alpha }] = shadows;
  const parts = [element, ...element.querySelectorAll("*")];
  if (blur !== 0 || paint === "" || !parts.every(isOpaque)) return null;

  const copy = element.cloneNode(true);
  [copy, ...copy.querySelectorAll("*")].forEach((part, i) => {
    part.removeAttribute("id");
    if (part.localName === "g") return;
    const { fill, stroke } = getComputedStyle(parts[i]);
    if (fill !== "none") part.style.fill = paint;
    if (stroke !== "none") part.style.stroke = paint;
  });
  copy.removeAttribute("filter");
  copy.dataset.shadow = "";
  copy.setAttribute("transform", `${element.getAttribute("transform") || ""} translate(${dx} ${dy})`.trim());
  copy.style.opacity = alpha;
  copy.style.pointerEvents = "none"; // 影は押せない
  return copy;
}

// isOpaque は、要素が、単色の写しで同じ影になる図形（か、その入れ物）かを返す。
function isOpaque(element) {
  const { opacity, fillOpacity, strokeOpacity, fill, stroke } = getComputedStyle(element);
  if (opacity !== "1") return false;
  if (element.localName === "g") return true;
  const solid = [fill, stroke].every((paint) => paint === "none" || paint.startsWith("rgb("));
  return SHAPES.includes(element.localName) && solid && fillOpacity === "1" && strokeOpacity === "1";
}

// addFilter は shadows の影を描く <filter> を図へ足し、id を返す。<filter> は値ごとに 1 つで、その図の <defs> に置く。
//
// **id は図の id を頭に付ける**——ほかの図の <filter> を指すと、その図が消えたり描き直されたりしたときに影も消える。
// **色は sRGB で混ぜる**（color-interpolation-filters。既定の linearRGB では、CSS の drop-shadow() と、ぼけた縁の濃さが違う）。
function addFilter(svg, shadows, id) {
  const filter = make("filter", { id, x: "-50%", y: "-50%", width: "200%", height: "200%", "color-interpolation-filters": "sRGB" });
  for (const { dx, dy, blur, color } of shadows) {
    filter.append(make("feDropShadow", { dx, dy, stdDeviation: blur, "flood-color": color }));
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

const GRADIENT = "url(";

const isGradient = (shape) => shape.getAttribute("stroke").startsWith(GRADIENT);

// linkFrames は、URL を付けたノード（a の中）の、枠の色を持つ図形を、文書の順に返す。**ラベルの中は数えない**——描いた図には中身が
// 差し込まれていて、写す元の SVG とは数が違う。
const linkFrames = (root) => [...root.querySelectorAll("a [stroke]")].filter((shape) => !shape.closest("foreignObject"));

// hasGradientLink は、描いた SVG の文字列に、枠がグラデーションの、URL を付けたノードがあるかを返す。
export function hasGradientLink(svg) {
  return svg.includes("<a ") && linkFrames(new DOMParser().parseFromString(svg, "text/html")).some(isGradient);
}

// githubLinks は、GitHub の見た目の図で、GitHub には無い影を外し、URL を付けたノードの文字をリンクの見た目にする（BUG-117）。
// Mermaid に渡す影の値は 1 つで、図のすべての箱に効くため、描いた後に外す。**drawShadows より先に呼ぶ。**
//
//   - シーケンス図の登場人物（箱とデータベースの形）と、click で URL を付けたノード（a の中）には、影を付けない
//   - URL を付けたノードの文字は、リンクの色（linkColor）と下線にする。**書き手が文字の色を決めたノード（style・classDef の
//     color）は、その色のままで下線だけを付ける**（GitHub の実物も同じ。青にすると、濃い地の上の白い文字が読めなくなる）。
//     そのノードでは、Mermaid が文字を包む g に fill を書く。**色は値で受ける**——var() で書くと、図だけを画像に読む PNG 保存
//     （IMP-255）で効かない
//   - URL を付けたノードの枠が、Dark のグラデーションなら、1 色に戻す（BUG-236。4.322.0）。plain は、同じ図をグラデーションなしで
//     描いた SVG の文字列（要らなければ空。lazy.js の renderOnce）で、**同じ順番の図形の枠の色を写す**——色は、図が themeVariables
//     や theme で決めていることがある。画面には入れず、読むだけにする
export function githubLinks(svg, linkColor, plain) {
  const flat = plain ? linkFrames(new DOMParser().parseFromString(plain, "text/html")) : [];
  linkFrames(svg).forEach((shape, i) => {
    const stroke = flat[i]?.getAttribute("stroke");
    if (stroke && isGradient(shape) && !isGradient(flat[i])) shape.setAttribute("stroke", stroke);
  });
  for (const element of svg.querySelectorAll(".actor[filter], a[filter], a [filter]")) element.removeAttribute("filter");
  for (const label of svg.querySelectorAll("a .html-label, a text")) {
    label.style.textDecoration = "underline";
    if (!label.closest("a g[fill]")) Object.assign(label.style, { color: linkColor, fill: linkColor });
  }
}
