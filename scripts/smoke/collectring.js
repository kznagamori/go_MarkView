// collectring.js — 描画スモークテストのページ側で、図の中のリンクのフォーカスの枠の事実を集める
// （BR-054, E2E-109 の 28, UT-843。DSP-016, IMP-296, IMP-255, NFR-061。BUG-237。4.326.0）。
//
// **ここでも判定しない。** 本番の linkring.js を動かし、図の中の SVG のリンクへ順にフォーカスを移して、枠の見え方を返す。
// github 部で、図をすべて描いた後に呼ぶ。

const message = (error) => (error && error.message ? error.message : String(error));

const RING = ".link-ring";

export async function collectLinkRing({ state, root }, report) {
  let ring;
  let png;
  try {
    [ring, png] = await Promise.all([import("./js/linkring.js"), import("./js/pngimage.js")]);
    for (const name of ["initLinkRing", "isRingOnly", "dropRings"]) {
      if (typeof ring[name] !== "function") throw new Error(`linkring.js に ${name} がない（IMP-296 が未実装）`);
    }
  } catch (error) {
    report.error = message(error);
    return;
  }

  report.imported = true;
  try {
    ring.initLinkRing(root);
    const links = [...root.querySelectorAll("svg a")];
    report.links = links.map((link) => readLink(root, link));
    report.changes = watchChanges(ring, root, links[0]);
    report.png = await readPng(png, state, links.find((link) => link.closest(".plantuml-rendered")));
  } catch (error) {
    report.error = message(error);
  }
  document.activeElement?.blur();
}

// accentOf は --accent-fg を、計算後の色の書き方で返す。
function accentOf() {
  const probe = document.getElementById("app").appendChild(document.createElement("span"));
  probe.style.color = "var(--accent-fg)";
  const { color } = getComputedStyle(probe);
  probe.remove();
  return color;
}

// edgesOf は、要素の外接の四角の縁を画面の座標で返す。**getBoundingClientRect は線の太さを含むので使わない**
// （ノードの枠の線と、フォーカスの枠の線の太さの違いが、位置のずれに見える）。
function edgesOf(element) {
  const box = element.getBBox();
  const matrix = element.getScreenCTM();
  const from = new DOMPoint(box.x, box.y).matrixTransform(matrix);
  const to = new DOMPoint(box.x + box.width, box.y + box.height).matrixTransform(matrix);
  return [from.x, from.y, to.x, to.y];
}

// readLink は、リンク 1 つにフォーカスを移して、枠を読む。
function readLink(root, link) {
  const edges = edgesOf(link);
  link.focus({ preventScroll: true });

  const rings = [...root.querySelectorAll(RING)];
  const ring = link.querySelector(`:scope > ${RING}`);
  const seen = {
    name: link.textContent.trim(),
    kind: link.closest(".plantuml-rendered") ? "plantuml" : "mermaid",
    shapes: link.querySelectorAll(`:is(rect, path, polygon, circle, ellipse):not(${RING})`).length,
    keyboard: link.matches(":focus-visible"),
    rings: rings.length,
    own: Boolean(ring),
    shown: false, fill: "", stroke: "", width: "", effect: "", gap: 0,
    accent: accentOf(),
    outline: getComputedStyle(link).outlineStyle,
    left: 0,
  };
  if (ring) {
    const style = getComputedStyle(ring);
    const at = ring.getBoundingClientRect();
    seen.shown = style.display !== "none" && style.visibility === "visible" && at.width > 0 && at.height > 0;
    Object.assign(seen, { fill: style.fill, stroke: style.stroke, width: style.strokeWidth, effect: style.vectorEffect });
    seen.gap = Math.max(...edgesOf(ring).map((edge, i) => Math.abs(edge - edges[i])));
  }
  link.blur();
  seen.left = root.querySelectorAll(RING).length;
  return seen;
}

// watchChanges は、枠の出し入れと、本文の変化を、isRingOnly が見分けるかを返す。
function watchChanges(ring, root, link) {
  const observer = new MutationObserver(() => {});
  observer.observe(root, { childList: true, subtree: true });
  const read = (change) => {
    change();
    return ring.isRingOnly(observer.takeRecords());
  };
  const extra = document.createElement("span");
  const result = {
    placed: read(() => link.focus({ preventScroll: true })),
    removed: read(() => link.blur()),
    text: read(() => root.append(extra)),
    both: read(() => {
      link.focus({ preventScroll: true });
      extra.remove();
    }),
  };
  link.blur();
  observer.disconnect();
  return result;
}

// readPng は、枠を出したまま図を保存の画像にし、画像にする SVG に枠が入ったかを返す。
async function readPng(png, state, link) {
  if (!link) return { made: false, rings: 0 };
  link.focus({ preventScroll: true });
  const texts = [];
  const { serializeToString } = XMLSerializer.prototype;
  XMLSerializer.prototype.serializeToString = function watched(node) {
    const text = serializeToString.call(this, node);
    texts.push(text);
    return text;
  };
  try {
    await png.makePng(link.ownerSVGElement, { kind: "plantuml", source: "@startuml\n@enduml", colors: state.theme, scale: 1, transparent: false });
  } finally {
    XMLSerializer.prototype.serializeToString = serializeToString;
  }
  return { made: texts.length === 1, rings: texts.filter((text) => text.includes("link-ring")).length };
}
