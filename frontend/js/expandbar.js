// expandbar.js — 拡大画面の操作バーとキーの表（FR-122, FR-126, UI-104, IMP-253, IMP-259, DSP-173, DSP-176）。
//
// expand.js が 400 行の目安（IMP-011）を超えたため、操作バーの組み立てとキーの表だけを分けた。**倍率と位置の
// 状態は expand.js（表は tableexpand.js）が持ち、押されたときの処理も渡してもらう。** このモジュールは自前のモジュールのうち
// strings.js と util.js だけを import する（expand.js の import の制約を崩さない。IMP-253）。

import { S } from "./strings.js";
import { icon } from "./util.js";

// KEYS は UI-104 の表。**ツールチップのキー表記もここから組み立てる**（strings.js に書かない。IMP-290）。
// keys の表記は shortcuts.js の keyOf と同じ形。**`+` は配列で届き方が違う**（US は Shift+`=`、JIS は
// Shift+`;`、テンキーは Shift なし）。Esc は閉じるボタンの表記のために載せるが、ここでは処理しない
// （閉じるのは IMP-244 の振り分け）。
const KEYS = {
  fit: { label: "F", keys: ["f", "Shift+f"] },
  actual: { label: "0", keys: ["0", "Ctrl+0"] },
  zoomOut: { label: "-", keys: ["-", "Shift+-", "_", "Shift+_", "Ctrl+-", "Ctrl+Shift+-", "Ctrl+_", "Ctrl+Shift+_"] },
  zoomIn: { label: "+", keys: ["+", "Shift++", "=", "Shift+=", "Ctrl++", "Ctrl+Shift++", "Ctrl+=", "Ctrl+Shift+="] },
  // 図の PNG 保存（FR-123, UI-104。4.116.0）。図のときだけ（画像では expand.js がボタンを隠し、S は何もしない）
  save: { label: "S", keys: ["s", "Shift+s"] },
  close: { label: "Esc", keys: [] },
};

// buildBar は操作バー（.expand-bar）を組み立てる（DSP-173）。actions: { fit, actual, zoomOut, zoomIn, save, close }
// の処理、isOpen: 拡大画面が開いているか。**aria-disabled のボタンと、閉じている間は押しても何もしない**（IMP-253）。
// 返す値は { bar, zoomValue, fit, actual, zoomOut, zoomIn, save, close }（ボタンは KEYS と同じ名前）。PNG 保存の
// ボタン（save）は `+` と閉じるボタンの間（DSP-173）。
export function buildBar(actions, isOpen) {
  const make = (className, tip, id) => barButton(className, `${tip} (${KEYS[id].label})`, actions[id], isOpen);
  const parts = {
    bar: document.createElement("div"),
    zoomValue: document.createElement("span"),
    fit: textButton(make("expand-fit", S.tipExpandFit, "fit"), S.expandFit),
    actual: textButton(make("expand-actual", S.tipExpandActual, "actual"), S.expandActual),
    zoomOut: iconButton(make("expand-zoom-out", S.tipZoomOut, "zoomOut"), "icon-zoom-out"),
    zoomIn: iconButton(make("expand-zoom-in", S.tipZoomIn, "zoomIn"), "icon-zoom-in"),
    save: iconButton(make("expand-png", S.tipSavePng, "save"), "icon-download"),
    close: iconButton(make("expand-close", S.tipExpandClose, "close"), "icon-close"),
  };
  parts.save.setAttribute("aria-haspopup", "dialog");
  parts.save.setAttribute("aria-expanded", "false");
  parts.bar.className = "expand-bar";
  parts.zoomValue.className = "expand-zoom-value";
  parts.bar.append(parts.fit, parts.actual, parts.zoomOut, parts.zoomValue, parts.zoomIn, parts.save, parts.close);
  return parts;
}

// buildTableBar は表の拡大画面の操作バーを組み立てる（IMP-259, DSP-176。4.186.0）。actions: { zoomOut, zoomIn, close }。返す値は
// { bar, zoomValue, zoomOut, zoomIn, close }。
export function buildTableBar(actions, isOpen) {
  const parts = {
    bar: document.createElement("div"),
    zoomValue: document.createElement("span"),
    zoomOut: iconButton(barButton("expand-zoom-out", S.tipExpandTextSmaller, actions.zoomOut, isOpen), "icon-zoom-out"),
    zoomIn: iconButton(barButton("expand-zoom-in", S.tipExpandTextLarger, actions.zoomIn, isOpen), "icon-zoom-in"),
    close: iconButton(barButton("expand-close", `${S.tipExpandClose} (${KEYS.close.label})`, actions.close, isOpen), "icon-close"),
  };
  parts.bar.className = "expand-bar";
  parts.zoomValue.className = "expand-zoom-value";
  parts.bar.append(parts.zoomOut, parts.zoomValue, parts.zoomIn, parts.close);
  return parts;
}

// commandOf はキーの組み合わせ（comboOf の表記）に当たる KEYS の名前を返す。無ければ null。
export function commandOf(combo) {
  return Object.keys(KEYS).find((name) => KEYS[name].keys.includes(combo)) || null;
}

// comboOf は KeyboardEvent を KEYS の表記へ変える（shortcuts.js の keyOf と同じ規則。1 文字のキーは小文字）。
export function comboOf(event) {
  const names = [];
  if (event.ctrlKey) names.push("Ctrl");
  if (event.altKey) names.push("Alt");
  if (event.shiftKey) names.push("Shift");
  names.push(event.key.length === 1 ? event.key.toLowerCase() : event.key);
  return names.join("+");
}

// textButton / iconButton はボタンに文字かアイコンを入れる。ツールチップと読み上げ名は `Fit (F)` の形
// （IMP-247, IMP-295）。
function textButton(button, text) {
  button.classList.add("expand-text");
  button.textContent = text;
  return button;
}

function iconButton(button, symbol) {
  button.appendChild(icon(symbol));
  return button;
}

function barButton(className, label, onClick, isOpen) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = `tb-btn ${className}`;
  button.dataset.tip = label;
  button.setAttribute("aria-label", label);
  button.addEventListener("click", () => {
    if (isOpen() && button.getAttribute("aria-disabled") !== "true") onClick();
  });
  return button;
}
