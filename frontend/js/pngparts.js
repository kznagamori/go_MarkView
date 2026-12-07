// pngparts.js — 図の保存の枚の部品（UI-058, IMP-254, DSP-174）。
//
// pngpanel.js が 400 行の目安（IMP-011）を超えたため、枚の中身の組み立てとラジオボタンの読み方を分けた。**状態を
// 持たない**（menuparts.js と同じ形）。自前のモジュールのうち strings.js と util.js だけを import する。開閉・保存の
// 流れ・フォーカスは pngpanel.js に残す。

import { S } from "./strings.js";
import { icon } from "./util.js";

// 倍率（FR-123, UI-058）
export const SCALES = [1, 2, 3, 4];

// buildPanel は #pngpanel の中身（見出しと閉じるボタン・3 組のラジオボタン・注意の行・画素数と Save...）を組み立てて、
// 部品を返す（DSP-174）。handlers: { onClose, onScale(value), onBackground(value), onSave }。返す値の scale / colors /
// background は値 → input の Map。
export function buildPanel(panel, handlers) {
  panel.setAttribute("aria-label", S.pngTitle);
  const head = document.createElement("div");
  head.className = "pngpanel-head";
  const title = document.createElement("span");
  title.className = "pngpanel-title";
  title.textContent = S.pngTitle;
  const close = document.createElement("button");
  close.type = "button";
  close.className = "pane-btn pngpanel-close";
  close.setAttribute("aria-label", S.close);
  close.appendChild(icon("icon-close"));
  close.addEventListener("click", handlers.onClose);
  head.append(title, close);

  const scale = group(S.pngScale, "png-scale", SCALES.map((n) => [String(n), S.pngScaleValue(n)]), handlers.onScale);
  const colors = group(S.pngColors, "png-colors", [["light", S.pngLight], ["dark", S.pngDark]], () => {});
  const background = group(S.pngBackground, "png-background", [["fill", S.pngFill], ["transparent", S.pngTransparent]], handlers.onBackground);

  // 1x でも作れない図の注意の行（UI-058）と、下の行（画素数と Save...）
  const note = document.createElement("p");
  note.className = "pngpanel-note";
  note.textContent = S.pngTooLarge;
  note.hidden = true;
  const foot = document.createElement("div");
  foot.className = "pngpanel-foot";
  const size = document.createElement("span");
  size.className = "pngpanel-size";
  const save = document.createElement("button");
  save.type = "button";
  save.className = "pngpanel-save";
  save.textContent = S.pngSave;
  save.addEventListener("click", () => {
    if (save.getAttribute("aria-disabled") !== "true") handlers.onSave();
  });
  foot.append(size, save);

  panel.append(head, scale.element, colors.element, background.element, note, foot);
  return { panel, close, scale: scale.inputs, colors: colors.inputs, background: background.inputs, note, size, save };
}

// tabItems は Tab で止まる部品を枚の中の順に返す（閉じるボタン・各組の止まるラジオボタン・Save...。押せないものを除く）。
export function tabItems(els) {
  return [els.close, ...[els.scale, els.colors, els.background].map(tabStop), els.save].filter((el) => el && !el.disabled);
}

// checked は組の選んでいる値を返す。無ければ空文字。
export function checked(map) {
  const input = [...map.values()].find((candidate) => candidate.checked);
  return input ? input.value : "";
}

// tabStop は組の中で Tab が止まるラジオボタン（選んでいるもの。押せなければ最初の押せるもの）。
function tabStop(map) {
  const inputs = [...map.values()].filter((input) => !input.disabled);
  return inputs.find((input) => input.checked) || inputs[0] || null;
}

// group はラジオボタンの組（role="radiogroup" の器・組の名前・label.pngpanel-option）を作る（DSP-174）。
function group(name, inputName, options, onChange) {
  const element = document.createElement("div");
  element.className = "pngpanel-group";
  element.setAttribute("role", "radiogroup");
  element.setAttribute("aria-label", name);
  const head = document.createElement("span");
  head.className = "pngpanel-group-name";
  head.textContent = name;
  element.appendChild(head);
  const inputs = new Map();
  for (const [value, text] of options) {
    const label = document.createElement("label");
    label.className = "pngpanel-option";
    const input = document.createElement("input");
    input.type = "radio";
    input.name = inputName;
    input.value = value;
    input.addEventListener("change", () => {
      if (input.checked) onChange(value);
    });
    const span = document.createElement("span");
    span.textContent = text;
    label.append(input, span);
    element.appendChild(label);
    inputs.set(value, input);
  }
  return { element, inputs };
}
