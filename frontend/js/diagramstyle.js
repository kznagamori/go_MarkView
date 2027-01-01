// diagramstyle.js — 図の見た目の枚（FR-073, UI-028, DSP-175, IMP-256。4.169.0）。
//
// ツールバーの #btn-diagramstyle で開く重ね表示の枚で、Mermaid・PlantUML・WaveDrom の見た目と色を、種類ごとに選ぶ。**作りは
// ツリーの並べ替えの枚（treesort.js）と同じ**で、違うのは中身と、選んだその場で本文の図を描き直すことだけである。
//
// **Go は変換をやり直さない**（保存するだけ。IMP-303）。描く設定は、図を描く側（lazy.js・pumlengine.js・wave.js）が state から
// 読んで組み立てる。**選んでも枚は閉じない**（見比べながら選べるようにする。UI-028）。
//
// **Esc はここで扱わない**（closetop.js の (5)）。**外のクリックでは閉じない。** モーダルではないため、Tab も閉じ込めない。
// import してよい自前のモジュールは IMP-200 のとおり。ほかの枚との排他は sheets.js、本文ペインへのフォーカスは deps で受ける。

import { COLOR_NAMES, colorsOf } from "./diagramcolors.js";
import { switchDiagramStyle } from "./lazy.js";
import { requestLineNumbers } from "./linenumbers.js";
import { keepReadingPosition } from "./readpos.js";
import { registerSheet, willOpen } from "./sheets.js";
import { saveConfig, state } from "./state.js";
import { S } from "./strings.js";
import { $, icon, placeUnder } from "./util.js";

// GROUPS は種類ごとの組（枚に並べる順）。theme / color は state と ConfigDTO の項目の名前（IMP-210, IMP-303）。styles は選べる
// 見た目で、値は config.Config（IMP-150）と同じ文字列。**WaveDrom に色は無い**（マスの色に意味がある。MD-092）。
const GROUPS = [
  { kind: "mermaid", title: S.styleMermaid, theme: "mermaidTheme", color: "mermaidColor", styles: ["default", "mono", "classic", "github"] },
  { kind: "plantuml", title: S.stylePlantUML, theme: "plantumlTheme", color: "plantumlColor", styles: ["default", "mono", "classic"] },
  { kind: "wavedrom", title: S.styleWaveDrom, theme: "wavedromTheme", color: null, styles: ["default", "mono"] },
];
const STYLE_TEXT = { default: S.styleDefault, mono: S.styleMono, classic: S.styleClassic, github: S.styleGitHub };
const COLOR_TEXT = {
  "": S.styleNone, indigo: S.styleIndigo, emerald: S.styleEmerald, rose: S.styleRose, amber: S.styleAmber, midnight: S.styleMidnight,
};

let deps = { focusViewer() {} };

// 組み立てた部品（種類 → { styles: 値 → input, colors: 値 → input, name: 選んでいる色の名前の要素 }）
const parts = new Map();

// initDiagramStyle は枚の中身を組み立てて配線する（IMP-211, IMP-256）。初めの値は state から（main.js が init.config から写す）。
// given は { focusViewer }（自動で閉じたときに、枚の中のフォーカスを本文ペインへ移す）。
export function initDiagramStyle(given) {
  deps = { ...deps, ...given };

  const sheet = $("diagramstyle");
  sheet.setAttribute("aria-label", S.styleTitle);

  const close = document.createElement("button");
  close.type = "button";
  close.className = "pane-btn ds-close";
  close.setAttribute("aria-label", S.close);
  close.appendChild(icon("icon-close"));
  close.addEventListener("click", () => closeDiagramStyle(true));
  const head = box("ds-head");
  head.append(words("span", "ds-title", S.styleTitle), close);
  sheet.append(head, ...GROUPS.map(buildGroup));

  sync();
  syncDiagramStyleButton();
  $("btn-diagramstyle").addEventListener("click", toggleDiagramStyle);
  registerSheet("diagramstyle", closeDiagramStyle);
  window.addEventListener("resize", place); // 閉じずに位置を合わせ直す（UI-028。幅は CSS がウィンドウに合わせる）
}

// toggleDiagramStyle はボタンの入口（UI-028）。開いていれば閉じてボタンへフォーカスを戻す。開くときは、同時に開かないものを
// 閉じ（後から開いた方を残す。IMP-254）、Mermaid の選んでいるラジオボタンへ移す。
export function toggleDiagramStyle() {
  if (isDiagramStyleOpen()) {
    closeDiagramStyle(true);
    return;
  }

  willOpen("diagramstyle");
  sync();
  $("diagramstyle").hidden = false;
  $("btn-diagramstyle").setAttribute("aria-expanded", "true");
  place();
  parts.get("mermaid").styles.get(chosen(GROUPS[0], "theme")).focus({ preventScroll: true });
}

export function isDiagramStyleOpen() {
  return !$("diagramstyle").hidden;
}

// isDiagramStyleFocused は枚の中にフォーカスがあるか（Esc の (5)、IMP-220 の手順 11、IMP-264 の canTakeFocus）。
// **「開いている」ではなく「中にフォーカスがある」で判定する**（BUG-039）。
export function isDiagramStyleFocused() {
  return isDiagramStyleOpen() && $("diagramstyle").contains(document.activeElement);
}

// closeDiagramStyle は枚を閉じる。閉じたら true、開いていなければ false。restoreFocus の意味はほかの枚と同じ（利用者が閉じたら
// 真でボタンへ戻す。自動で閉じるときは偽で、枚の中にフォーカスがあれば本文ペインへ移す。treesort.js）。
export function closeDiagramStyle(restoreFocus) {
  const sheet = $("diagramstyle");
  if (sheet.hidden) return false;

  const hadFocus = sheet.contains(document.activeElement);
  sheet.hidden = true;
  $("btn-diagramstyle").setAttribute("aria-expanded", "false");

  if (restoreFocus) $("btn-diagramstyle").focus({ preventScroll: true });
  else if (hadFocus) deps.focusViewer();
  return true;
}

// syncDiagramStyleButton は、GitHub view の間だけボタンを淡色にする（UI-021, FR-073。githubview.js が呼ぶ）。Mermaid をいつも
// GitHub の見た目で描くためである。**設定の値は変えない**（切ると、選んでいた見た目に戻る）。
export function syncDiagramStyleButton() {
  $("btn-diagramstyle").disabled = state.gitHubView;
}

// buildGroup は 1 つの種類の組を作る（UI-028）。見出しと、見た目のラジオボタンの行と、（あれば）色の行。
function buildGroup(group) {
  const root = box("ds-group");
  const part = { styles: new Map(), colors: new Map(), name: null };
  parts.set(group.kind, part);

  const row = box("ds-styles", group.title);
  for (const value of group.styles) {
    const label = document.createElement("label");
    label.className = "ds-style";
    label.append(radio(group, "theme", value, part.styles), words("span", "", STYLE_TEXT[value]));
    row.appendChild(label);
  }
  root.append(words("div", "ds-name", group.title), row);
  if (group.color) root.appendChild(buildColors(group, part));
  return root;
}

// buildColors は色の行を作る（UI-028, DSP-175）。見本の塗りと枠は DSP-275 の箱の地と枠で、**Light と Dark の両方の値を CSS の変数に
// 置く**——テーマを切り替えたときに、CSS だけで入れ替わる（IMP-243）。色だけで区別させないよう、選んでいる色の名前を右に出す。
function buildColors(group, part) {
  const row = box("ds-colors", S.styleColor);
  row.appendChild(words("span", "ds-color-label", S.styleColor));
  for (const value of ["", ...COLOR_NAMES]) {
    const label = document.createElement("label");
    label.className = "ds-swatch";
    label.dataset.tip = COLOR_TEXT[value];
    if (value === "") label.classList.add("is-none");
    else {
      for (const [theme, dark] of [["light", false], ["dark", true]]) {
        const colors = colorsOf(value, dark);
        label.style.setProperty(`--ds-${theme}-box`, colors.box);
        label.style.setProperty(`--ds-${theme}-border`, colors.border);
      }
    }
    const input = radio(group, "color", value, part.colors);
    input.setAttribute("aria-label", COLOR_TEXT[value]);
    label.appendChild(input);
    row.appendChild(label);
  }
  part.name = words("span", "ds-color-name", "");
  row.appendChild(part.name);
  return row;
}

// radio は選択肢のラジオボタンを作り、選ばれたら当てる。what は 'theme'（見た目）か 'color'（色）。
function radio(group, what, value, into) {
  const input = document.createElement("input");
  input.type = "radio";
  input.name = `style-${group.kind}-${what}`;
  input.value = value;
  input.addEventListener("change", () => {
    if (input.checked) choose(group, what, value);
  });
  into.set(value, input);
  return input;
}

// choose は選んだ値を写して設定に保存し、**その種類の図だけを描き直す**（FR-073, IMP-256）。待たない——続けて選ばれたら、後の
// 描き直しが前の描画の世代を止める（IMP-230）。最後に選んだものになる。
//
// 図の高さが変わるので、読んでいた所を保つ。描き終えたら行番号の置き直しを頼む（描き直しの間は高さを固定しており、本文の
// 大きさの変化では気づけないことがある。IMP-243）。図の無い文書では、資産を読まずに戻る。
function choose(group, what, value) {
  state[group[what]] = value;
  sync();
  saveConfig();
  keepReadingPosition(() => switchDiagramStyle($("markdown"), [group.kind]).then(requestLineNumbers));
}

// chosen は state のいまの値を返す。知らない値なら既定（Go の Normalize と同じ。UI-113）。
function chosen(group, what) {
  const value = state[group[what]];
  const known = what === "theme" ? group.styles.includes(value) : value in COLOR_TEXT;
  return known ? value : what === "theme" ? "default" : "";
}

// sync はラジオボタンと色の名前を state に合わせる。**見た目が Default でなければ色を押せなくする**（選んでいた色は残す。FR-073）。
function sync() {
  for (const group of GROUPS) {
    const part = parts.get(group.kind);
    const style = chosen(group, "theme");
    part.styles.get(style).checked = true;
    if (!group.color) continue;

    const color = chosen(group, "color");
    part.colors.get(color).checked = true;
    part.name.textContent = COLOR_TEXT[color];
    for (const input of part.colors.values()) input.disabled = style !== "default";
  }
}

// place は枚をボタンの下に、左端をそろえて置く（DSP-175）。
function place() {
  const sheet = $("diagramstyle");
  if (!sheet.hidden) placeUnder(sheet, $("btn-diagramstyle"), "left");
}

// box は器の要素を作る。label を渡すと、その名前のラジオボタンの組（radiogroup）にする。
function box(className, label = "") {
  const element = document.createElement("div");
  element.className = className;
  if (label) {
    element.setAttribute("role", "radiogroup");
    element.setAttribute("aria-label", label);
  }
  return element;
}

// words は文言だけを持つ要素を作る（textContent。IMP-220）。
function words(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  element.textContent = text;
  return element;
}
