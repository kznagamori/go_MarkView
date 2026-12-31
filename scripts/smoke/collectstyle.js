// collectstyle.js — 描画スモークテストのページ側で、図の見た目の設定（FR-073, MD-092, DSP-275）を替えながら描き直した
// 図の、計算後の色の事実を集める（BR-054, E2E-109 の 21, UT-835。4.172.0）。**ここでは判定しない。**
//
// **本番の switchDiagramStyle（lazy.js。IMP-230）を通す。** 設定は state に置き（IMP-210）、前の段から変わった種類だけを
// 渡す——選んだ種類だけを描き直すことも、器が新しくなったかで見える（UT-835 のケース 20）。
//
// 色は、図の種類を知らずに読む。塗りのある形・線・文字を集め、文字には「真下の地の色」を添える（文書の順に重なりを
// たどって合成する）。箱の中の文字か外の文字かは、Go 側がその地の色で決める。

import { isCopy, shadowOf } from "./_smoke_shadow.js";

const message = (error) => (error && error.message ? error.message : String(error));

// 色を #rrggbb（透けていれば #rrggbbaa）に直す。読めない値（グラデーションなど）は書かれたまま、塗りなしは空文字。
const probe = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
const colorCache = new Map();

function rgba(value) {
  if (!value || value === "none" || value === "transparent") return null;
  if (colorCache.has(value)) return colorCache.get(value);
  let parsed = null;
  if (!value.startsWith("url(")) {
    probe.clearRect(0, 0, 1, 1);
    probe.fillStyle = "#010203";
    probe.fillStyle = value;
    probe.fillRect(0, 0, 1, 1);
    const [r, g, b, a] = probe.getImageData(0, 0, 1, 1).data;
    parsed = { r, g, b, a: a / 255 };
  }
  colorCache.set(value, parsed);
  return parsed;
}

const hex = ({ r, g, b }) => "#" + [r, g, b].map((v) => Math.round(v).toString(16).padStart(2, "0")).join("");

// over は、下の色 below の上に、透け具合 alpha の色 top を重ねた色。
const over = (below, top, alpha) => ({
  r: top.r * alpha + below.r * (1 - alpha),
  g: top.g * alpha + below.g * (1 - alpha),
  b: top.b * alpha + below.b * (1 - alpha),
});

const SHAPES = "rect, circle, ellipse, polygon, path, line, polyline";
const MIN_BOX = 150; // 箱とみなす面積（px²）の下限。矢じりや点を箱に数えない

// opacityOf は、図の根までの opacity を掛けたもの。
function opacityOf(element, svg) {
  let alpha = 1;
  for (let e = element; e && e !== svg; e = e.parentElement) alpha *= Number(getComputedStyle(e).opacity);
  return alpha;
}

// shapesOf は、見えている形ごとに、塗り・線の色と、画面での位置を返す（文書の順）。
function shapesOf(svg) {
  const shapes = [];
  for (const element of svg.querySelectorAll(SHAPES)) {
    if (element.closest("defs, marker, clipPath, mask, pattern, symbol") || isCopy(element)) continue; // 影の写しも除く（4.314.0）
    const style = getComputedStyle(element);
    if (style.visibility === "hidden" || style.display === "none") continue;
    const box = element.getBoundingClientRect();
    if (box.width === 0 && box.height === 0) continue;
    const opacity = opacityOf(element, svg);
    const fill = rgba(style.fill);
    const stroke = rgba(style.stroke);
    const closed = element.localName !== "line" && element.localName !== "polyline";
    shapes.push({
      element,
      box,
      fill: closed && fill ? { ...fill, a: fill.a * Number(style.fillOpacity) * opacity } : null,
      gradient: style.stroke.startsWith("url("),
      stroke: stroke && parseFloat(style.strokeWidth) > 0 ? { ...stroke, a: stroke.a * Number(style.strokeOpacity) * opacity } : null,
    });
  }
  return shapes;
}

// contains は、画面の点が形の塗りの中にあるかを返す。
function contains(shape, x, y) {
  const { box, element } = shape;
  if (x < box.left || x > box.right || y < box.top || y > box.bottom) return false;
  const matrix = element.getScreenCTM();
  if (!matrix || typeof element.isPointInFill !== "function") return true;
  const point = new DOMPoint(x, y).matrixTransform(matrix.inverse());
  try {
    return element.isPointInFill(point);
  } catch {
    return true;
  }
}

// textsOf は、文字のまとまりごとに、文字の色と、その中央の真下の地の色を返す。
function textsOf(svg, shapes, canvas) {
  const out = [];
  const walker = document.createTreeWalker(svg, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    const text = node.data.replace(/[\s\u00a0]+/g, " ").trim();
    const parent = node.parentElement;
    if (text === "" || parent.closest("defs, style, title, desc, script")) continue;
    const range = document.createRange();
    range.selectNodeContents(node);
    const box = range.getBoundingClientRect();
    if (box.width === 0 || box.height === 0) continue;
    const style = getComputedStyle(parent);
    if (style.visibility === "hidden") continue;
    const inSVG = parent.namespaceURI === "http://www.w3.org/2000/svg";
    const color = rgba(inSVG ? style.fill : style.color);
    if (!color) continue;

    const x = box.left + box.width / 2;
    const y = box.top + box.height / 2;
    let ground = canvas;
    let base = "canvas";
    for (const shape of shapes) {
      if (!shape.fill || shape.fill.a === 0) continue;
      if (!(shape.element.compareDocumentPosition(node) & Node.DOCUMENT_POSITION_FOLLOWING)) continue;
      if (!contains(shape, x, y)) continue;
      ground = over(ground, shape.fill, shape.fill.a);
      base = shape.element.localName;
    }
    // HTML のラベルの、要素の地（線のラベルの下敷きなど）。外側から重ねる
    const chain = [];
    for (let e = parent; e && e !== svg && !inSVG; e = e.parentElement) {
      if (e.localName === "foreignObject") break;
      chain.unshift(e);
    }
    for (const e of chain) {
      const bg = rgba(getComputedStyle(e).backgroundColor);
      if (!bg || bg.a === 0) continue;
      ground = over(ground, bg, bg.a);
      base = "label";
    }
    out.push({ text: text.slice(0, 40), color: hex(over(ground, color, color.a)), ground: hex(ground), base, link: parent.closest("a") !== null });
  }
  return out;
}

// unique は、同じ中身を 1 つにまとめる（結果を小さくする）。
function unique(list) {
  const seen = new Map();
  for (const item of list) seen.set(JSON.stringify(item), item);
  return [...seen.values()];
}

// figureOf は、図 1 つの事実。svg は図の器の中の SVG（無ければ形も文字も空）。
function figureOf(block, kind, canvas) {
  const holder = block.querySelector(`:scope > .${kind}-rendered`);
  const line = block.querySelector(`:scope > .${kind}-error`);
  const svg = holder ? holder.querySelector("svg") : null;
  const figure = {
    kind,
    svg: svg ? 1 : 0,
    error: line ? line.textContent.trim() : "",
    holder: holder ? holder.dataset.smokeHolder || "" : "",
    height: holder ? holder.getBoundingClientRect().height : 0,
    lightGround: holder ? holder.classList.contains("is-light-ground") : false,
    boxes: [],
    lines: [],
    texts: [],
    tags: [],
    shadows: [],
    hollow: 0,
    frames: [],
    words: svg ? svg.textContent.replaceAll("\u00a0", " ") : "",
    width: svg ? svg.viewBox.baseVal?.width || svg.getBoundingClientRect().width : 0,
  };
  if (!svg) return figure;

  // 器の白い地（PlantUML の Classic。DSP-272）は、文字の下の地に数える
  const own = rgba(getComputedStyle(holder).backgroundColor);
  const ground = own && own.a > 0 ? over(canvas, own, own.a) : canvas;
  const shapes = shapesOf(svg);
  const area = (shape) => shape.box.width * shape.box.height;
  figure.boxes = unique(
    shapes
      .filter((s) => s.fill && s.fill.a > 0 && area(s) >= MIN_BOX)
      .map((s) => ({ fill: hex(s.fill), alpha: Math.round(s.fill.a * 100), stroke: s.stroke ? hex(s.stroke) : "" })),
  );
  // Mermaid の箱の枠（UT-835 のケース 30〜33。4.322.0）。URL を付けたノードは a の中にある
  if (kind === "mermaid") {
    figure.frames = unique(
      shapes
        .filter((s) => (s.gradient || s.stroke) && s.fill && area(s) >= MIN_BOX)
        .map((s) => ({ link: s.element.closest("a") !== null, stroke: s.gradient ? "gradient" : hex(s.stroke) })),
    );
  }
  figure.lines = unique(shapes.filter((s) => s.stroke && s.stroke.a > 0 && (!s.fill || s.fill.a === 0)).map((s) => hex(s.stroke)));
  figure.texts = unique(textsOf(svg, shapes, ground));
  figure.tags = [...new Set([...svg.querySelectorAll("foreignObject *")].map((e) => e.localName))].sort();
  // **filter の値をそのまま返さない**——<filter> の id は図ごとに違い、同じ影でも違って見える（IMP-231。4.187.0）
  figure.shadows = [...new Set([...svg.querySelectorAll("*")].map((e) => shadowOf(e, svg)).filter((s) => s !== null).map((s) => s.value))].sort();
  figure.hollow = hollowShadows(svg);
  return figure;
}

// hollowShadows は、影の付いた部品のうち、中の図形のどれにも塗りの無いものの数（UT-835 のケース 47。4.336.0。BUG-245）。**塗りが
// 無いと、枠の線の影が、部品の内側に透けて見える。**
function hollowShadows(svg) {
  let count = 0;
  for (const element of svg.querySelectorAll("*")) {
    if (isCopy(element) || shadowOf(element, svg) === null) continue;
    const parts = [element, ...element.querySelectorAll("*")].filter((part) => part.matches(SHAPES) && !isCopy(part));
    if (parts.length > 0 && parts.every((part) => (rgba(getComputedStyle(part).fill)?.a ?? 0) === 0)) count += 1;
  }
  return count;
}

// waveFigure は WaveDrom の図 1 つの事実。**図は img（data: の SVG）なので、その SVG を、画面の外の影の木（shadow root）に
// 入れて色を読む**——本文の DOM に入れると、WaveDrom の `text { … }` の規則がほかの図の見た目まで変える（IMP-234）。
function waveFigure(block, canvas) {
  const img = block.querySelector(":scope > .wavedrom-rendered img");
  if (!img) return figureOf(block, "wavedrom", canvas);

  const host = document.createElement("div");
  host.style.cssText = "position: fixed; left: -20000px; top: 0";
  document.body.append(host);
  const shadow = host.attachShadow({ mode: "open" });
  shadow.innerHTML = `<div><div class="wavedrom-rendered">${decodeURIComponent(img.src.slice(img.src.indexOf(",") + 1))}</div></div>`;
  const figure = figureOf(shadow.firstElementChild, "wavedrom", canvas);

  // 波形のマスは、<defs> の中の絵を <use> で並べたものなので、使われている絵の色を足す
  const used = new Set([...shadow.querySelectorAll("use")].map((use) => (use.getAttribute("xlink:href") || use.getAttribute("href") || "").slice(1)));
  const marks = [];
  for (const group of shadow.querySelectorAll("defs [id]")) {
    if (!used.has(group.id)) continue;
    for (const shape of group.querySelectorAll(SHAPES)) {
      const style = getComputedStyle(shape);
      const fill = rgba(style.fill);
      const stroke = rgba(style.stroke);
      marks.push({ fill: fill && fill.a > 0 ? hex(fill) : "", alpha: 100, stroke: stroke && stroke.a > 0 ? hex(stroke) : "" });
    }
  }
  figure.boxes = unique([...figure.boxes, ...marks]);
  // 矢じり（<marker>）の塗り。figureOf は <defs> の中を飛ばすので、別に足す（4.177.0）
  const heads = [...shadow.querySelectorAll("marker *")].map((shape) => rgba(getComputedStyle(shape).fill)).filter((fill) => fill && fill.a > 0);
  figure.lines = [...new Set([...figure.lines, ...heads.map(hex)])];
  host.remove();
  return { ...figure, holder: img.closest(".wavedrom-rendered").dataset.smokeHolder || "", width: Number(img.getAttribute("width")) || 0 };
}

// collectStyle は、Go が渡す段（設定と明暗）を順に当て、段ごと・図ごとの事実を返す。
export async function collectStyle(lazy, state, root, stages, report) {
  const out = report.style;
  if (typeof lazy.switchDiagramStyle !== "function") {
    out.error = "lazy.js に switchDiagramStyle がない（IMP-230, FR-073 が未実装）";
    return;
  }
  out.imported = true;

  const app = document.getElementById("app");
  const keys = { mermaid: ["mermaidTheme", "mermaidColor"], plantuml: ["plantumlTheme", "plantumlColor"], wavedrom: ["wavedromTheme"] };
  let holders = 0;
  let before = null;

  try {
    for (const stage of stages) {
      // GitHub view を切るのと設定の変更は、別の操作である（入れている間は設定のボタンが押せない。UI-021）。先に切る
      if (state.gitHubView && !stage.view) {
        state.gitHubView = false;
        delete app.dataset.view;
        await lazy.switchDiagramView(root, true);
      }
      const changed = Object.keys(keys).filter((kind) => keys[kind].some((key) => state[key] !== stage[key]));
      for (const key of Object.values(keys).flat()) state[key] = stage[key];
      const theme = stage.dark ? "dark" : "light";
      const themed = before !== null && before.dark !== stage.dark;
      const viewed = state.gitHubView !== stage.view;
      state.theme = theme;
      state.gitHubView = stage.view;
      app.dataset.theme = theme; // 配色（theme.js。IMP-243）
      if (stage.view) app.dataset.view = "github"; // GitHub view（githubview.js。IMP-269）

      // はじめの段は文書の描画、明暗の切り替えはすべての描き直し、GitHub view を入れるのは switchDiagramView、ほかは設定の
      // 変更（本番で呼ばれるものと同じ関数。IMP-220, IMP-243, IMP-269, IMP-256）
      if (before === null) await lazy.drawDiagrams(root, true);
      else if (themed) await lazy.redrawDiagrams(root);
      else if (viewed) await lazy.switchDiagramView(root, true);
      else await lazy.switchDiagramStyle(root, changed);
      before = stage;

      for (const holder of root.querySelectorAll(".mermaid-rendered, .plantuml-rendered, .wavedrom-rendered")) {
        if (!holder.dataset.smokeHolder) holder.dataset.smokeHolder = String((holders += 1));
      }
      for (const img of root.querySelectorAll(".wavedrom-rendered img")) if (!img.complete) await img.decode().catch(() => {});

      const canvas = rgba(getComputedStyle(root).getPropertyValue("--canvas-default").trim()) || { r: 255, g: 255, b: 255 };
      out.stages.push({
        name: stage.name,
        figures: [...root.querySelectorAll(".code-block[data-mermaid], .code-block[data-plantuml], .code-block[data-wavedrom]")].map((block) => {
          if (block.hasAttribute("data-wavedrom")) return waveFigure(block, canvas);
          const kind = block.hasAttribute("data-mermaid") ? "mermaid" : "plantuml";
          return figureOf(block, kind, canvas);
        }),
      });
    }
  } catch (error) {
    out.error = message(error);
  }
}
