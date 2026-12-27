// expand.js — 拡大画面（FR-122, UI-104, IMP-253, DSP-173）。対象 1 つだけを、ステータス領域を除くウィンドウ
// いっぱいに表示する。独立した OS ウィンドウではなく #expand-view に描く（AR-060。全面を覆う #overlay は使わない）。
//
// **対象は複製せず、本文の要素そのものを移す**（IMP-253）。Mermaid の SVG は id を持ち、中の <style> と
// 矢印（url(#…)）が参照する。複製すると id が 2 つになる。画像は複製すると取り直しが起きうる（FR-120）。
//
// **viewer.js / main.js / docswitch.js / shortcuts.js / zoom.js を import しない**（それぞれから呼ばれ、循環する）。
// 本文ペインへのフォーカスは main.js が渡す deps.focusViewer で戻す（IMP-220）。

import { buildBar, comboOf, commandOf } from "./expandbar.js";
import { naturalSize, scheduleUpdate } from "./media.js";
import { state } from "./state.js";
import { S } from "./strings.js";
import { $, imageUnit, isTabKey } from "./util.js";

// 倍率の範囲と 1 段（FR-122, UI-104）、方向キーの移動量、舞台に残す最小の幅、タッチパッドの細かいホイールを
// 1 段にまとめる間隔（IMP-253）。
const [MIN_SCALE, MAX_SCALE, STEP, PAN, KEEP, WHEEL_MS] = [0.1, 10, 1.25, 40, 48, 50];

// 操作バーとキーの表（UI-104 の表）は expandbar.js にある。

// 方向キーはスクロールと同じ向きに見える範囲を動かす（→ で右側が見える。中身は左へ動く）。
const ARROWS = { ArrowLeft: [PAN, 0], ArrowRight: [-PAN, 0], ArrowUp: [0, PAN], ArrowDown: [0, -PAN] };

let deps = { focusViewer() {}, onSavePng() {}, isPngPanelFromExpand: () => false, onClosing() {} };
let parts = null;

// view は開いている間の状態。閉じていれば null。
//   key / target / opener / placeholder / savedMaxWidth  移した要素と、戻すための控え
//   width / height  本来の大きさ。scale / x / y / fit  倍率と位置（IMP-253）
//   waiting  再描画の後、同じ鍵の対象の知らせを待っているか
let view = null;

let lastWheel = -Infinity;
let drag = null;
let dragFrame = 0;
let stageSize = { width: 0, height: 0 };

// initExpand は操作バーと舞台を組み立てて配線する（IMP-211, IMP-253）。deps: { focusViewer, onSavePng(key, target,
// button), isPngPanelFromExpand(), onClosing() }（後の 3 つは 4.116.0。IMP-254 へは main.js がつなぐ）。
export function initExpand(given) {
  deps = Object.assign({}, deps, given);

  const root = $("expand-view");
  root.setAttribute("aria-label", S.expandTitle);

  // **拡大画面から開いた保存の枚を開いている間は、PNG 保存以外のボタンを働かせない**（UI-058, UI-104）
  const unlessPanel = (fn) => () => {
    if (!deps.isPngPanelFromExpand()) fn();
  };
  const actions = {
    fit: unlessPanel(() => applyFit()),
    actual: unlessPanel(() => zoomAtCenter(1)),
    zoomOut: unlessPanel(() => zoomAtCenter(view.scale / STEP)),
    zoomIn: unlessPanel(() => zoomAtCenter(view.scale * STEP)),
    save: () => {
      if (!parts.save.hidden) deps.onSavePng(view.key, view.target, parts.save);
    },
    close: unlessPanel(() => closeExpand()),
  };
  parts = Object.assign({ root, stage: document.createElement("div"), content: document.createElement("div") }, buildBar(actions, isExpandOpen));
  parts.stage.className = "expand-stage";
  parts.content.className = "expand-content";
  parts.stage.appendChild(parts.content);
  root.append(parts.bar, parts.stage);

  root.addEventListener("keydown", trapTab);
  // 枚の間は、働かない操作バーのボタンを押してもフォーカスを移さない（Tab は枚の中を巡る。UI-104。4.126.0）。PNG 保存の
  // ボタンは枚を閉じる入口なので止めない
  parts.bar.addEventListener("mousedown", (event) => {
    if (deps.isPngPanelFromExpand() && !parts.save.contains(event.target)) event.preventDefault();
  });
  parts.stage.addEventListener("wheel", onWheel, { passive: false });
  parts.stage.addEventListener("pointerdown", onPointerDown);
  parts.stage.addEventListener("pointermove", onPointerMove);
  parts.stage.addEventListener("pointerup", endDrag);
  parts.stage.addEventListener("pointercancel", endDrag);
  // 画像の既定のドラッグ（ドラッグ＆ドロップ）を始めない。移動に使う（UI-104）
  parts.stage.addEventListener("dragstart", (event) => event.preventDefault());
  window.addEventListener("resize", onResize);
}

// openExpand は対象を拡大画面へ移して開く（FR-122）。target: svg / img、key: IMP-228 の鍵、opener: 押したボタン。
export function openExpand(target, key, opener) {
  if (view || !parts || !target || !target.isConnected) return;

  view = { key, opener, target: null, placeholder: null, savedMaxWidth: undefined, scale: 1, x: 0, y: 0, fit: true, waiting: false };
  moveIn(target);

  // 画像ファイルの画像なら、画像の範囲に市松模様を敷く（FR-027, DSP-129, DSP-173）。判断は DocumentDTO.kind で行う
  parts.root.classList.toggle("is-image-file", state.doc !== null && state.doc.kind === "image");
  // PNG 保存のボタンは図のときだけ（鍵で決める。UI-104, DSP-173。4.116.0）
  parts.save.hidden = !/^(mermaid|plantuml|wavedrom):/.test(key);
  parts.root.hidden = false;
  // ステータス領域は覆わないが、操作も受け付けない。表示の更新は止まらない（UI-104）
  $("statusbar").toggleAttribute("inert", true);

  measureStage();
  applyFit();
  parts.fit.focus({ preventScroll: true });
}

// closeExpand は拡大画面を閉じる。閉じたら true、開いていなければ false（IMP-244 の Esc の振り分け）。
export function closeExpand() {
  if (!view) return false;

  // 先に拡大画面から開いた保存の枚を閉じる（保存の途中でも閉じ、保存は続ける。UI-058, IMP-254。4.116.0）
  deps.onClosing();
  const { key, opener } = view;
  restoreTarget(true);
  hide();
  scheduleUpdate(); // 開いている間に <picture> が選び直した画像を、本文の中で決め直す（media.js。BUG-100）

  // **閉じた状態にしてから戻す**（focusViewer は拡大画面の表示中は何もしない。IMP-220）。再描画の後のボタンは
  // 画面の外にありうるため preventScroll（DSP-350）。
  const sameKey = document.querySelector(`.media-actions[data-media-key="${key}"] .media-btn-expand`);
  const back = [opener, sameKey].find((button) => button && button.isConnected && !button.hidden);
  if (back) back.focus({ preventScroll: true });
  else deps.focusViewer();
  return true;
}

export function isExpandOpen() {
  return view !== null;
}

// handleExpandKey は UI-104 の表のキーを扱う（IMP-244 から。扱ったら true）。
//
// **Esc は扱わない**（IMP-244 の振り分けが先に閉じる）。**Enter / Space はフォーカスしているボタンの既定の
// 実行に任せる**（false）。
export function handleExpandKey(event) {
  if (!view) return false;

  // **拡大画面から開いた保存の枚の間は S（枚を閉じる）だけを扱う**（方向キーは枚のラジオボタンの既定の動作に
  // 任せる。UI-058, UI-104, IMP-253。4.116.0）。図でなければ S は何もしない
  const combo = comboOf(event);
  const id = commandOf(combo);
  if (deps.isPngPanelFromExpand() && id !== "save") return false;
  if (id === "save" && parts.save.hidden) return false;
  if (Object.prototype.hasOwnProperty.call(ARROWS, combo)) {
    const [dx, dy] = ARROWS[combo];
    moveTo(view.x + dx, view.y + dy);
    return true;
  }

  if (!id) return false;

  parts[id].click();
  return true;
}

// onTargetSettled は IMP-228 から、対象の準備が済んだ（target が null なら失敗）ことを受ける。
//
// **開いている鍵と同じ鍵**なら、新しい要素と差し替えて倍率と位置を保つ（SHOULD）。失敗なら閉じる（FR-120 の
// 「描画が終わってから判断する」）。
export function onTargetSettled(key, target) {
  if (!view || key !== view.key) return;

  view.waiting = false;
  if (!target) {
    closeExpand();
    return;
  }
  if (target === view.target) {
    resize();
    return;
  }
  if (!target.isConnected) return;

  // 古い要素は捨てる（元の位置はもう無い）。本来の大きさが変わりうるため測り直し、倍率と位置は保つ
  restoreTarget(false);
  moveIn(target);
  render();
}

// resize は、開いている <picture> が選び直して本来の大きさが変わったときに、器の大きさを合わせる（IMP-253。BUG-100）。
// Fit の状態なら合わせ直し、そうでなければ倍率と位置を保つ。
function resize() {
  const size = naturalSize(view.target);
  if (!size.width || !size.height || (size.width === view.width && size.height === view.height)) return;

  view.width = size.width;
  view.height = size.height;
  if (view.fit) applyFit();
  else moveTo(view.x, view.y);
}

// onImagesNumbered は IMP-228 の numberImages から（再描画の手順 5a）。開いている画像の番号が count 以上なら閉じる。
//
// **再描画が始まった合図にもする**——以後、同じ鍵の対象の知らせを待つ。
export function onImagesNumbered(count) {
  if (!view) return;

  view.waiting = true;
  const match = /^image:(\d+)$/.exec(view.key);
  if (match && Number(match[1]) >= count) closeExpand();
}

// onAllDiagramsSettled は IMP-228 から。**開いている図の知らせが届いていなければ閉じる**（同じ鍵の図が文書に無い）。
export function onAllDiagramsSettled() {
  if (view && view.waiting && !view.key.startsWith("image:")) closeExpand();
}

// onDocumentSwitched は文書の切り替えと状態画面への移行で閉じる（IMP-220 の手順 0a, IMP-250）。
//
// **移していた要素は戻さず捨てる。フォーカスも戻さない**（新しい文書の IMP-220 の手順 11 が移す）。
export function onDocumentSwitched() {
  if (!view) return;

  restoreTarget(false);
  hide();
}

// moveIn は要素を拡大画面へ移し、元の位置に同じ大きさの代わりの要素を置く（IMP-253）。
//
// **本文のレイアウトを動かさない**（FR-122 の「本文のスクロール位置を保つ」）。Mermaid の SVG のインラインの
// max-width は控えて外す（IMP-228 と同じ扱い）。**<picture> の中の画像は、<picture> の要素ごと移す**（BUG-100）。大きさを
// 測る相手は中の img のまま。
function moveIn(target) {
  const unit = imageUnit(target);
  const rect = target.getBoundingClientRect();
  // 本来の大きさは本文にあるうちに測る——固有の大きさを持たない SVG の画像は、本文で描いている大きさを本来の
  // 大きさとみなす（IMP-228 の naturalSize。DSP-173）。外した後では描いている大きさが 0 になる
  const size = naturalSize(target);
  const placeholder = document.createElement("span");
  placeholder.className = "expand-placeholder";
  placeholder.style.setProperty("--placeholder-width", `${rect.width}px`);
  placeholder.style.setProperty("--placeholder-height", `${rect.height}px`);
  // Classic の PlantUML を Dark で描いた図は、明るい色なので、拡大画面でも白い地を敷く（IMP-253, MD-092。4.169.0）
  parts.content.classList.toggle("is-light-ground", target.closest(".plantuml-rendered.is-light-ground") !== null);
  unit.replaceWith(placeholder);

  view.savedMaxWidth = target.style ? target.style.maxWidth : "";
  if (view.savedMaxWidth) target.style.removeProperty("max-width");

  view.width = size.width || 1;
  view.height = size.height || 1;
  view.target = target;
  view.placeholder = placeholder;
  parts.content.replaceChildren(unit);
}

// restoreTarget は移していた要素を代わりの要素の位置へ戻す。**戻す先が無い（再描画で消えた）か、戻さない
// 指示なら捨てる**（IMP-253）。
function restoreTarget(putBack) {
  const { target, placeholder, savedMaxWidth } = view;
  if (savedMaxWidth) target.style.maxWidth = savedMaxWidth;

  const unit = imageUnit(target);
  if (putBack && placeholder.isConnected) placeholder.replaceWith(unit);
  else {
    unit.remove();
    placeholder.remove();
  }
}

function hide() {
  view = null;
  endDrag();
  parts.root.hidden = true;
  parts.root.classList.remove("is-image-file");
  parts.content.classList.remove("is-light-ground");
  $("statusbar").toggleAttribute("inert", false);
}

// applyFit は全体が舞台に収まる倍率で中央に置く（FR-122 の Fit。F / Fit ボタン / 開いた時点）。
function applyFit() {
  if (!view) return;

  const scale = clamp(Math.min(stageSize.width / view.width, stageSize.height / view.height), MIN_SCALE, MAX_SCALE);
  view.scale = scale;
  view.x = (stageSize.width - view.width * scale) / 2;
  view.y = (stageSize.height - view.height * scale) / 2;
  view.fit = true;
  render();
}

// zoomAtCenter は画面（舞台）の中心を基準に倍率を変える（UI-104 の + / - / 0）。
function zoomAtCenter(scale) {
  zoomAt(stageSize.width / 2, stageSize.height / 2, scale);
}

// zoomAt は舞台の中の点 (px, py) の下にある箇所を動かさずに倍率を変える（FR-122 のホイール）。範囲の端で丸める。
function zoomAt(px, py, scale) {
  if (!view) return;

  const next = clamp(scale, MIN_SCALE, MAX_SCALE);
  const ratio = next / view.scale;
  view.x = px - (px - view.x) * ratio;
  view.y = py - (py - view.y) * ratio;
  view.scale = next;
  view.fit = false;
  moveTo(view.x, view.y);
}

// moveTo は位置を変える。**対象の少なくとも 48px が舞台の中に残る範囲に丸める**（UI-104, IMP-253）。
function moveTo(x, y) {
  const width = view.width * view.scale;
  const height = view.height * view.scale;
  const keepX = Math.min(KEEP, width);
  const keepY = Math.min(KEEP, height);
  view.x = clamp(x, keepX - width, stageSize.width - keepX);
  view.y = clamp(y, keepY - height, stageSize.height - keepY);
  render();
}

// render は倍率と位置を画面へ写す。**倍率は transform の scale で掛けず、器の幅と高さを変える**——ビットマップの
// 引き伸ばしで SVG の輪郭がぼやけうる（FR-122）。位置の移動にだけ translate を使う（DSP-173）。
function render() {
  const style = parts.content.style;
  style.setProperty("--expand-width", `${view.width * view.scale}px`);
  style.setProperty("--expand-height", `${view.height * view.scale}px`);
  style.setProperty("--expand-x", `${view.x}px`);
  style.setProperty("--expand-y", `${view.y}px`);

  parts.zoomValue.textContent = S.expandZoom(Math.round(view.scale * 100));
  // 範囲の端は aria-disabled。**disabled 属性は付けない**——フォーカス中のボタンからフォーカスが外れる（IMP-253）
  parts.zoomOut.setAttribute("aria-disabled", String(view.scale <= MIN_SCALE));
  parts.zoomIn.setAttribute("aria-disabled", String(view.scale >= MAX_SCALE));
}

// onWheel は 1 回のホイールを 1 段とし、カーソルの位置を中心に拡大・縮小する（UI-104）。Ctrl の有無を問わない。
function onWheel(event) {
  event.preventDefault();
  if (!view || deps.isPngPanelFromExpand() || event.deltaY === 0 || event.timeStamp - lastWheel < WHEEL_MS) return;

  lastWheel = event.timeStamp;
  const rect = parts.stage.getBoundingClientRect();
  zoomAt(event.clientX - rect.left, event.clientY - rect.top, event.deltaY < 0 ? view.scale * STEP : view.scale / STEP);
}

// ドラッグは主ボタンで始め、pointermove を 1 フレームにまとめて位置を変える（NFR-012）。選択を始めない。
function onPointerDown(event) {
  if (!view || event.button !== 0 || deps.isPngPanelFromExpand()) return;

  event.preventDefault();
  try {
    // ステージの外へ出ても追う。合成したイベントなど、捕捉できないポインタでは例外になる
    parts.stage.setPointerCapture(event.pointerId);
  } catch {
    // 捕捉できなくても、ステージの中の移動は受け取れる
  }
  parts.stage.classList.add("is-dragging");
  drag = { startX: event.clientX, startY: event.clientY, x: view.x, y: view.y, clientX: event.clientX, clientY: event.clientY };
}

function onPointerMove(event) {
  if (!drag) return;

  drag.clientX = event.clientX;
  drag.clientY = event.clientY;
  if (dragFrame) return;
  dragFrame = requestAnimationFrame(() => {
    dragFrame = 0;
    if (drag && view) moveTo(drag.x + drag.clientX - drag.startX, drag.y + drag.clientY - drag.startY);
  });
}

function endDrag() {
  drag = null;
  parts.stage.classList.remove("is-dragging");
}

// onResize は Fit の状態なら合わせ直し、そうでなければ舞台の中心に見えている箇所を保つ（UI-104）。
function onResize() {
  if (!view) return;

  const before = stageSize;
  measureStage();
  if (view.fit) {
    applyFit();
    return;
  }
  moveTo(view.x + (stageSize.width - before.width) / 2, view.y + (stageSize.height - before.height) / 2);
}

function measureStage() {
  const rect = parts.stage.getBoundingClientRect();
  stageSize = { width: rect.width, height: rect.height };
}

// trapTab は Tab を操作バーの中で巡らせる（UI-104。IMP-251 と同じ形）。**保存の枚（#pngpanel）の中からのキーは
// 扱わない**（枚が自分の中で巡らせる。IMP-254）。隠したボタン（画像のときの PNG 保存）は巡らない。表の拡大画面（IMP-259）は、同じ
// #expand-view を使い、自分で巡らせる。
function trapTab(event) {
  if (!view || !isTabKey(event) || $("pngpanel").contains(event.target)) return;

  const buttons = [...parts.bar.querySelectorAll("button:not([hidden])")];
  const index = buttons.indexOf(document.activeElement);
  const next = event.shiftKey ? index - 1 : index + 1;
  event.preventDefault();
  buttons[(next + buttons.length) % buttons.length].focus();
}

function clamp(value, min, max) {
  return Math.min(max, Math.max(min, value));
}
