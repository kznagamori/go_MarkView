// linkcolor.js — 描いた図の中のリンクの文字が、地に沈んで読めないとき、読める色に替える（MD-092, DSP-275, IMP-231, IMP-236。
// BUG-241。4.331.0）。
//
// 処理系は、PlantUML の [[URL 文字]] と、Mermaid のガントの URL を付けた項目の名前を、明暗にも見た目の設定にも従わない、決まった
// 色で書く。**明暗ではなく、文字の下の地で決める**——Dark でも、書き手が箱を明るい色に塗っていれば、もとの青のほうが読める。
//
// **state を読まない。** import するのは util.js だけ（IMP-200）。使うのは lazy.js の mountDiagram と pumlengine.js の paintStyled で、
// 本文・描き直し・PNG 保存のすべてがそこを通る。拡大画面は、本文の図をそのまま移す。

import { themeColor } from "./util.js";

const PUML_LINK = "#0000ff"; // 処理系の書く色
const PUML_LINK_BRIGHT = "#79c0ff";
const READABLE = 4.5; // これより低ければ、替える先を考える

// fixPlantUMLLinks は、PlantUML の図の、リンクの文字を直す。lightGround は、図の地を白くする図か（Classic を Dark で描いたとき）。
//
// **書き手が選んだ色（skinparam hyperlinkColor・!theme）は、処理系の色と違うので、替わらない。**
export function fixPlantUMLLinks(svg, dark, lightGround) {
  const links = [...svg.querySelectorAll("a text")].filter((text) => (text.getAttribute("fill") || "").toLowerCase() === PUML_LINK);
  if (links.length === 0) return;

  const page = lightGround ? "#ffffff" : canvasColor(dark);
  const shapes = [...svg.querySelectorAll("rect, circle, ellipse, polygon, path")]
    .filter((shape) => isSolid(shape) && !shape.closest("defs"))
    .map((shape) => ({ shape, box: boundsOf(shape) }));
  for (const text of links) {
    const size = number(text, "font-size");
    const x = number(text, "x") + size / 3; // 1 文字目の中央あたり（処理系は、文字の幅を書かない）。y は文字の下の線
    const y = number(text, "y") - size / 3;
    const under = shapes.findLast(({ shape, box }) => x >= box[0] && y >= box[1] && x <= box[2] && y <= box[3] && isBefore(shape, text));
    text.setAttribute("fill", readableOn(under ? under.shape.getAttribute("fill") : page, PUML_LINK, PUML_LINK_BRIGHT));
  }
}

// fixGanttLinks は、Mermaid のガントの、URL を付けた項目の名前を直す。替える先は、リンクの無い同じ種類の項目の名前の色。
// 図の中に無ければ、日付の目盛りの文字の色（項目の名前の、ふつうの色と同じ）。
export function fixGanttLinks(svg, dark) {
  const labels = [...svg.querySelectorAll('g[class*="taskText"]')];
  const plain = new Map(labels.filter((label) => !label.closest("a")).map((label) => [kindOf(label), label]));
  const tick = svg.querySelector(".tick text");
  for (const label of labels) {
    const bar = label.closest("a")?.querySelector("rect.task");
    const model = plain.get(kindOf(label)) || tick;
    if (!bar || !model) continue;

    const ground = kindOf(label).includes("Outside") ? canvasColor(dark) : getComputedStyle(bar).fill;
    const color = readableOn(ground, getComputedStyle(label).fill, getComputedStyle(model).fill);
    label.setAttribute("fill", color);
    for (const text of label.querySelectorAll(".html-label")) text.style.color = color; // HTML のラベルは color で描かれる
  }
}

// kindOf は、項目の名前の種類（ふつう・active・done・crit・帯の外）を、クラスの並びで返す。節の番号・リンクの印・左右の別は除く。
const kindOf = (label) => label.getAttribute("class").replace(/clickable|Left|Right|\d+/g, "").trim();

const canvasColor = (dark) => themeColor(dark ? "dark" : "light", "--canvas-default");

// readableOn は、地 ground の上で使う文字の色を返す。もとの色で読めるか、替えても読みやすくならなければ、もとのまま。
function readableOn(ground, color, other) {
  const now = contrast(ground, color);
  return now < READABLE && contrast(ground, other) > now ? other : color;
}

// contrast は WCAG のコントラスト比（1〜21）。
function contrast(a, b) {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (high + 0.05) / (low + 0.05);
}

// luminance は、#rrggbb か rgb(r, g, b) の相対輝度。
function luminance(color) {
  const channels = color.startsWith("#") ? [1, 3, 5].map((i) => parseInt(color.slice(i, i + 2), 16)) : color.match(/[\d.]+/g).map(Number);
  const [r, g, b] = channels.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

const number = (element, name) => parseFloat(element.getAttribute(name)) || 0;

const isBefore = (shape, text) => (shape.compareDocumentPosition(text) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;

// isSolid は、図形が、地として数えられる単色の塗りを持つかを返す（none・グラデーション・半分より透けたものは除く）。
function isSolid(shape) {
  const fill = (shape.getAttribute("fill") || "").match(/^#[\da-f]{6}([\da-f]{2})?$/i);
  return fill !== null && parseInt(fill[1] || "ff", 16) >= 128 && parseFloat(shape.getAttribute("fill-opacity") || "1") >= 0.5;
}

// boundsOf は、図形に外接する四角 [左, 上, 右, 下] を、属性の座標から求める。**getBBox を使わない**——描かせる器は隠れていて
// （DSP-272）、大きさが返らない。PlantUML は transform を使わず、path の命令は絶対座標の M・L・C・A だけで書く。
function boundsOf(shape) {
  const at = (name) => number(shape, name);
  switch (shape.localName) {
    case "rect":
      return [at("x"), at("y"), at("x") + at("width"), at("y") + at("height")];
    case "circle":
      return [at("cx") - at("r"), at("cy") - at("r"), at("cx") + at("r"), at("cy") + at("r")];
    case "ellipse":
      return [at("cx") - at("rx"), at("cy") - at("ry"), at("cx") + at("rx"), at("cy") + at("ry")];
  }

  const xs = [];
  const ys = [];
  const runs = shape.localName === "polygon" ? [["", "L", shape.getAttribute("points")]] : (shape.getAttribute("d") || "").matchAll(/([A-Z])([^A-Z]*)/g);
  for (const [, command, body] of runs) {
    const values = (body.match(/-?[\d.]+(?:e-?\d+)?/gi) || []).map(Number);
    const step = command === "A" ? 7 : 2; // 円弧は、7 つのうちの終わりの 2 つが行き先
    for (let i = step; i <= values.length; i += step) {
      xs.push(values[i - 2]);
      ys.push(values[i - 1]);
    }
  }
  return [Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)];
}
