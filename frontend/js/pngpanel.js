// pngpanel.js — 図の保存の枚と保存の流れ（FR-123, UI-058, UI-060, UI-090, IMP-254, DSP-174）。
//
// **画像を作るのは pngimage.js（IMP-255）、保存先を決めて書くのは Go である**（SaveDiagramPNG。IMP-197）。保存先の
// パスを受け取らない・返さない（IMP-300）。**上限の数を書き写さない**——Go が InitialStateDTO で渡す値を使う（IMP-185）。
//
// **import の制約**（IMP-200）: PNG 保存のボタンを持つ側（media.js / mediabuttons.js / expand.js / expandbar.js）と
// viewer.js / main.js / navigate.js / docswitch.js を import しない。ボタンが押されたら main.js（pngwire.js）が
// togglePngPanel へつなぐ。ダイアログと拡大画面が開いているかは deps で受ける。**Esc はここで扱わない**（IMP-244）。
//
// 器（#pngpanel）は 1 つだけで、本文から開いたら #viewer の中、拡大画面から開いたら #expand-view の中へ移して出し、
// 閉じたら #app の直下へ戻して隠す。**#markdown の中には置かない**（再描画で消え、検索と全選択の対象になる）。
// 枚の中身の組み立てとラジオボタンの読み方は pngparts.js（状態を持たない）。

import { makePng, pngSize } from "./pngimage.js";
import { SCALES, buildPanel, checked, tabItems } from "./pngparts.js";
import { ownSource } from "./refs.js";
import { willOpen, registerSheet } from "./sheets.js";
import { saveConfig, state } from "./state.js";
import { clearSticky, showMessage } from "./status.js";
import { S } from "./strings.js";
import { $, isTabKey } from "./util.js";

// PAINT_WAIT は、画面が描かれるのを待つ上限（ms）。最小化していると requestAnimationFrame が呼ばれない。
const PAINT_WAIT = 500;

let limits = { maxPixels: 0, maxSide: 0 };
let deps = { api: null, notify() {}, focusViewer() {}, isDialogOpen: () => false, isExpandOpen: () => false };
let els = null;

// current は開いている枚の対象（{ block, key, svg, opener, fromExpand, sizes, ok }）。閉じていれば null。
let current = null;

// 保存の番号（保存ごとに 1 ずつ増やし、取りやめでも進める）と、保存の途中の控え（{ seq, docSeq, marked, tookFocus }）。
// 手順 3〜7 は、自分の番号が今の番号のときだけ画面に触る（IMP-254）。
let seq = 0;
let saving = null;

// initPngPanel は枚の中身を組み立てて配線する（IMP-254）。given: { api, notify, focusViewer, isDialogOpen, isExpandOpen }。
// lim: { maxPixels, maxSide }（InitialStateDTO の pngMaxPixels / pngMaxSide。IMP-303）。
export function initPngPanel(lim, given) {
  limits = { maxPixels: Number(lim && lim.maxPixels) || 0, maxSide: Number(lim && lim.maxSide) || 0 };
  deps = Object.assign({}, deps, given);

  els = buildPanel($("pngpanel"), {
    onClose: () => {
      if (!saving) closePngPanel(true);
    },
    onScale,
    onBackground,
    onSave: startSave,
  });
  els.panel.addEventListener("keydown", cycleTab);
  registerSheet("pngpanel", closePngPanel);
  window.addEventListener("resize", placePngPanel);
  if (typeof ResizeObserver === "function") {
    const observer = new ResizeObserver(placePngPanel);
    observer.observe($("viewer"));
    observer.observe($("markdown"));
  }
}

// togglePngPanel は図の PNG 保存のボタン（本文・拡大画面）と拡大画面の S の入口（IMP-254）。source: { block, key,
// svg, opener, fromExpand }。同じ opener の枚が開いていれば閉じ、別の図なら閉じて開き直す。**保存の途中と、svg が
// 無い（描き直しの間）ときは何もしない**（保存は 1 つずつ。描画を待っている図は対象にしない。FR-123）。
export function togglePngPanel(source) {
  if (saving || !source || !source.svg || !source.svg.isConnected) return;
  if (current) {
    if (current.opener === source.opener) {
      closePngPanel(true);
      return;
    }
    hide();
  }
  willOpen("pngpanel");
  open(source);
}

export function isPngPanelOpen() {
  return current !== null;
}

// isPngPanelFocused は枚の中にフォーカスがあるか（IMP-244 の Esc の (5)、IMP-264 の canTakeFocus）。
export function isPngPanelFocused() {
  return current !== null && els.panel.contains(document.activeElement);
}

// isPngPanelFromExpand は拡大画面から開いた枚が開いているか（IMP-244 の Esc の (2)、IMP-253 の操作を止める判定）。
export function isPngPanelFromExpand() {
  return current !== null && current.fromExpand;
}

// isPngSaving は保存の途中か（画像を作り始めてから、Go の結果が届くまで。枚を閉じても続く）。
export function isPngSaving() {
  return saving !== null;
}

// closePngPanel は開いていれば閉じて true（IMP-254）。**保存の途中でも閉じる**（保存は続ける。利用者の操作で閉じる
// 呼び出し側は isPngSaving() を見て呼ばない）。restoreFocus: 利用者が閉じた（Esc・閉じるボタン・開いたボタン・S）
// なら true で開いたボタンへ戻す。自動で閉じるなら false——枚の中にフォーカスがあれば、隠す前に、本文から開いた枚は
// 本文ペインへ、拡大画面から開いた枚は拡大画面へ移す（続けて開くものが自分の中へ移す。UI-058）。
export function closePngPanel(restoreFocus) {
  if (!current) return false;

  const source = current;
  if (saving) saving.tookFocus = false; // 手順 7 の外で閉じたら控えを消す
  if (restoreFocus) focusBack(source);
  else if (els.panel.contains(document.activeElement)) {
    if (source.fromExpand) focusFirst([$("expand-view").querySelector(".expand-png"), expandBarButton()]);
    else deps.focusViewer();
  }
  hide();
  return true;
}

// leavePngPanel は文書の切り替えと状態画面への移行（IMP-250 の leaveDocument）。保存の途中なら取りやめ、枚を閉じる。
// 取りやめた呼び出しは、Go が docSeq を比べて書かずに取りやめる（IMP-197）。**その後すぐ新しい保存を始めてよい。**
export function leavePngPanel() {
  if (saving) cancelSave();
  closePngPanel(false);
}

// onBlockEditing はその図の編集欄を開いたら枚を閉じる（IMP-264。保存の途中でも閉じる。保存は続ける）。**ボタンの器の
// 鍵（data-media-key。IMP-228）でも比べる**——保存の途中の同じ文書の再描画では枚を残し、current.block は再描画の前の
// ブロックのまま（4.126.0）。
export function onBlockEditing(block) {
  if (!current) return;
  const actions = block.querySelector(":scope > .media-actions");
  if (current.block === block || (actions && actions.dataset.mediaKey === current.key)) closePngPanel(false);
}

// onDialogShown は png:dialog（IMP-320）を受けたら呼ぶ。**運ばれた docSeq が今の保存の控えと同じときだけ**
// `Preparing the PNG...` を消す（取りやめた前の保存の知らせで、新しい保存の知らせを消さない。4.117.0）。
export function onDialogShown(docSeq) {
  if (saving && saving.docSeq === docSeq) clearSticky();
}

// onRenderTookFocus は IMP-220 の手順 11 が、保存の途中の枚の中からフォーカスを本文ペインへ移す前に呼ぶ（手順 7 の控え）。
export function onRenderTookFocus() {
  if (saving && current && els.panel.contains(document.activeElement)) saving.tookFocus = true;
}

// placePngPanel は開いている枚の位置を求め直す（行番号・Front Matter・倍率の切り替えの後と、大きさの変化）。
// **開いたボタンが DOM から外れていれば（保存の途中の再描画）、外れる前の位置に残す。** 本文のスクロールでは
// 求め直さない（#viewer の中にあり、一緒に動く）。
export function placePngPanel() {
  if (!current || !current.opener || !current.opener.isConnected) return;

  const host = els.panel.parentElement;
  const h = host.getBoundingClientRect();
  const b = current.opener.getBoundingClientRect();
  // **開いたボタンが隠れていれば（矩形が 0）、その前の位置に残す**（GitHub view を入れて PlantUML と WaveDrom の図のボタンが
  // 隠れた。IMP-254。P55 の独立したレビュー）
  if (b.width === 0 && b.height === 0) return;
  const width = els.panel.offsetWidth;
  const right = b.right - h.left - host.clientLeft + host.scrollLeft;
  // 右端をボタンの右端に。左端は器の左端から 8px 以上、右端は器の右端から 8px 以内（#viewer は横にスクロールしない）
  const left = Math.max(8, Math.min(right - width, host.clientWidth - 8 - width));
  els.panel.style.setProperty("--pngpanel-left", `${left}px`);
  els.panel.style.setProperty("--pngpanel-top", `${b.bottom - h.top - host.clientTop + host.scrollTop + 4}px`);
}

// open は枚を開く（IMP-254 の「開く」）。倍率ごとの大きさから作れない倍率を淡色にし、前回の倍率が作れなければ
// 作れる最大の倍率を選ぶ（設定は変えない）。フォーカスは選んだ倍率へ（1x でも作れなければ閉じるボタンへ）。
function open(source) {
  const sizes = SCALES.map((n) => pngSize(source.svg, n));
  const ok = sizes.map(fits);
  current = Object.assign({}, source, { sizes, ok });

  const allowed = SCALES.filter((n, i) => ok[i]);
  const scale = allowed.includes(state.pngScale) ? state.pngScale : allowed.length > 0 ? allowed[allowed.length - 1] : 1;
  SCALES.forEach((n, i) => {
    const input = els.scale.get(String(n));
    input.disabled = !ok[i];
    input.checked = n === scale;
    const label = input.parentElement;
    if (ok[i]) delete label.dataset.tip;
    else label.dataset.tip = S.pngTooLargeAt(n, sizes[i].width, sizes[i].height);
  });
  els.colors.get(state.theme === "dark" ? "dark" : "light").checked = true;
  els.background.get(state.pngTransparent ? "transparent" : "fill").checked = true;
  els.note.hidden = allowed.length > 0;
  if (allowed.length > 0) els.save.removeAttribute("aria-disabled");
  else els.save.setAttribute("aria-disabled", "true");
  els.close.disabled = false;
  showSize(scale);

  (source.fromExpand ? $("expand-view") : $("viewer")).appendChild(els.panel);
  els.panel.hidden = false;
  if (source.opener) source.opener.setAttribute("aria-expanded", "true");
  placePngPanel();
  (allowed.length > 0 ? els.scale.get(String(scale)) : els.close).focus({ preventScroll: true });
}

// hide は枚を #app の直下へ戻して隠す（フォーカスを動かさない内部の閉じる処理。IMP-254 の「閉じたら」）。
function hide() {
  if (!current) return;
  els.panel.hidden = true;
  $("app").appendChild(els.panel);
  if (current.opener) current.opener.setAttribute("aria-expanded", "false");
  current = null;
}

// fits は大きさが上限の内か（一辺 maxSide・面積 maxPixels。FR-123, UI-058）。
function fits(size) {
  return size.width > 0 && size.height > 0 && size.width <= limits.maxSide && size.height <= limits.maxSide && size.width * size.height <= limits.maxPixels;
}

function showSize(scale) {
  const size = current.sizes[SCALES.indexOf(scale)];
  els.size.textContent = S.pngSize(size.width, size.height);
}

// onScale / onBackground は選んだ値を写し、その場で設定に保存する（UI-114, FR-123）。色は保存しない。
function onScale(value) {
  state.pngScale = Number(value);
  showSize(state.pngScale);
  saveConfig();
}

function onBackground(value) {
  state.pngTransparent = value === "transparent";
  saveConfig();
}

// painted は、いま変えた画面が 1 回描かれるのを待つ（手順 2b。4.338.0。BUG-247）。
//
// **画像を作る処理は画面と同じスレッドで動く**ので、待たずに始めると、終わるまで知らせもボタンの淡色も見えない。WebKitGTK では、
// 同じ図の 2 回目から、画像の読み込みを待つ間が無くなり、知らせが 1.5〜2 秒遅れた。描く合図（requestAnimationFrame）は描く前に
// 届くので、次のタスクまで待つ。
function painted() {
  return new Promise((resolve) => {
    setTimeout(resolve, PAINT_WAIT);
    requestAnimationFrame(() => setTimeout(resolve, 0));
  });
}

// startSave は保存の流れ（IMP-254 の表の手順 1〜7）。
async function startSave() {
  const source = current;
  if (!source || saving || !state.doc) return;

  // 1. 番号を進めて控え、保存の途中にする
  const mine = ++seq;
  saving = { seq: mine, docSeq: state.doc.docSeq, marked: [], tookFocus: false };
  setSaving(true);
  // 2. 保存ダイアログを出すまで消さない情報（UI-060）
  showMessage(S.pngPreparing, "info", { sticky: true });

  // 渡すものは、待つ前に読む（待つ間の再描画とテーマの切り替えで、図と食い違わないように）
  const [kind, number] = source.key.split(":");
  const options = {
    scale: Number(checked(els.scale)),
    colors: checked(els.colors),
    transparent: checked(els.background) === "transparent",
    kind,
    source: source.block ? ownSource(source.block) : null,
    drawn: state.theme,
  };
  // 2b. 知らせとボタンの状態が画面に出てから作り始める
  await painted();
  if (mine !== seq) return; // 待つ間に取りやめた

  let data;
  try {
    // 3. PNG の base64 を作る（色が、図を描いたときのテーマと違えば描き直す。IMP-255）
    data = await makePng(source.svg, options);
  } catch {
    if (mine === seq) {
      deps.notify({ kind: "png-create", message: "", path: "" });
      finish(mine);
    }
    return;
  }

  // 4. 文書が切り替わっていないか（切り替わっていれば leavePngPanel が取りやめて枚を閉じている）
  if (mine !== seq) return;
  if (!state.doc || state.doc.docSeq !== saving.docSeq) {
    cancelSave();
    closePngPanel(false);
    return;
  }

  // 5. Go へ渡す。Go は確かめてから png:dialog を送り、保存ダイアログを出す
  let result;
  try {
    result = await deps.api.saveDiagramPNG(saving.docSeq, kind, Number(number), data);
  } catch {
    result = { error: { kind: "png-failed", message: "", path: "" } };
  }
  data = null;

  // 6. 保存したなら、番号が今のものでなくても知らせる（Go の最後の確かめの後に切り替わったときは、書かれている）
  if (result && result.saved) showMessage(S.pngSaved(result.name), "info");
  else if (mine === seq && result && result.error) deps.notify(result.error);
  // 7.
  finish(mine);
}

// finish は手順 7: 保存の途中を解き、枚が開いていれば閉じる。**(a) 戻すかを決め、(b) 戻すなら戻し先へ移し、(c) 隠す**。
// 戻すのは、フォーカスが枚の中か body にあるか、手順 11 が枚から本文ペインへ移した後も本文ペインにあり、かつ
// ダイアログが開いていず、本文から開いた枚なら拡大画面も開いていないときだけ（利用者が移した先から奪わない。UI-051）。
function finish(mine) {
  if (mine !== seq || !saving) return;

  const done = saving;
  let back = false;
  if (current) {
    const active = document.activeElement;
    const inside = els.panel.contains(active) || !active || active === document.body;
    const took = done.tookFocus && active === $("viewer");
    back = (inside || took) && !deps.isDialogOpen() && (current.fromExpand || !deps.isExpandOpen());
  }
  saving = null;
  setSaving(false, done.marked);
  clearSticky();
  if (back) focusBack(current);
  hide();
}

// cancelSave は保存を取りやめる（番号を進め、保存の途中を解く）。
function cancelSave() {
  const done = saving;
  seq += 1;
  saving = null;
  setSaving(false, done ? done.marked : []);
  clearSticky();
}

// setSaving は保存の途中の見た目と押せなさを切り替える（IMP-254 の手順 1・7, DSP-124, DSP-173, DSP-174）。
// **Save... と PNG 保存のボタンは aria-disabled**（disabled にしない——フォーカスが body へ落ちる）。ラジオボタンと
// 閉じるボタンは disabled。解くときは、付けたものだけを外す（描き直しの間のボタンは描き終えるまで残す）。
function setSaving(on, marked) {
  $("app").classList.toggle("is-png-saving", on);
  if (on) {
    saving.marked = [...document.querySelectorAll(".media-btn-png, .expand-png, .pngpanel-save")].filter((b) => b.getAttribute("aria-disabled") !== "true");
    for (const button of saving.marked) button.setAttribute("aria-disabled", "true");
  } else {
    // 付けたものに加えて、描き直しの途中でない本文の PNG 保存のボタンをすべて戻す——保存を始めたときに描き直しの途中
    // だったボタンは控えに入らず、保存の途中に描き終えても diagramButtons は外さない（IMP-228。4.126.0）。本文の PNG 保存の
    // ボタンに aria-disabled を付けるのは、描き直し（holdHeight）とここだけ
    for (const button of new Set([...(marked || []), ...document.querySelectorAll("#markdown .media-btn-png")])) {
      if (!button.closest(".is-redrawing")) button.removeAttribute("aria-disabled");
    }
  }
  const ok = current ? current.ok : SCALES.map(() => true);
  SCALES.forEach((n, i) => (els.scale.get(String(n)).disabled = on || !ok[i]));
  for (const map of [els.colors, els.background]) for (const input of map.values()) input.disabled = on;
  els.close.disabled = on;
}

// focusBack は利用者が閉じたとき（と手順 7）の戻し先へ移す: 開いたボタン → 同じ鍵の本文の PNG 保存のボタン（再描画で
// 作り直されたもの） → 拡大画面から開いていたなら操作バーの最初のボタン、本文からなら本文ペイン。**見えていること**も確かめる。
function focusBack(source) {
  const sameKey = document.querySelector(`.media-actions[data-media-key="${source.key}"] .media-btn-png`);
  if (focusFirst([source.opener, sameKey, source.fromExpand ? expandBarButton() : null])) return;
  if (!source.fromExpand) deps.focusViewer();
}

// focusFirst は候補を順に focus({ preventScroll: true }) し、**実際に受け取った**所で止める。移したら true。見えているかを先に調べない
// ——本文に重ねるボタンを消している間（FR-127）のボタンは visibility: hidden で、checkVisibility() は引数なしでは見ない（4.318.0）。
function focusFirst(candidates) {
  return candidates.some((el) => {
    el?.focus({ preventScroll: true });
    return el && document.activeElement === el;
  });
}

function expandBarButton() {
  return $("expand-view").querySelector(".expand-bar button:not([hidden])");
}

// cycleTab は Tab / Shift+Tab を枚の中で巡らせる（端で折り返す。UI-058）。途中は既定の動作に任せる。
function cycleTab(event) {
  if (!isTabKey(event) || event.ctrlKey || event.altKey || event.metaKey) return;
  const items = tabItems(els);
  const active = document.activeElement;
  const edge = event.shiftKey ? items[0] : items[items.length - 1];
  if (active !== edge && els.panel.contains(active)) return;
  event.preventDefault();
  (event.shiftKey ? items[items.length - 1] : items[0]).focus({ preventScroll: true });
}
