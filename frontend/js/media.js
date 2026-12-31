// media.js — 図と画像のボタンと原寸表示（FR-120, FR-121, IMP-228, UI-053, DSP-124）。
//
// **対象は、鍵の合う図のブロック（Mermaid / PlantUML / WaveDrom）と、本文の画像である**（FR-120）。生 HTML で
// 書いた図のブロックは描画されず（IMP-230）、ここでも数えない（NFR-030, BUG-014）。**WaveDrom の図は img だが、
// 画像ではなく図として扱う**（IMP-228, IMP-234。画像の番号・包み・読み込みの失敗の対象にしない）。
//
// **状態の鍵は種類と順番**（`mermaid:<n>` / `plantuml:<n>` / `wavedrom:<n>` / `image:<n>`。FR-120 の「同じ対象」）。
// 番号は描画の成否を見る前に決まる順番であり、1 つ壊れただけで後ろがすべて別の対象にならない。
//
// **viewer.js / overlay.js / main.js / navigate.js / docswitch.js / lazy.js / puml.js / wave.js / decorate.js を
// import しない**（それぞれから呼ばれるため、循環する。IMP-250）。拡大画面（IMP-253）へは main.js が
// 渡す deps で知らせる。

import { applyCodeView, dropPendingCodeViews, isCodeShown, toggleCodeView } from "./codeview.js";
import { classifyImage, frameImage, keepScrollTop } from "./imageframe.js";
import { createButtons, diagramButtons, diagramKindOf, diagramNumberOf, diagramTarget, hideForCode, placeImageButtons, planImageButtons } from "./mediabuttons.js";
import { measureImage, naturalSize, rememberDiagramImage, setActual } from "./mediasize.js";
import { state } from "./state.js";
import { setImageSize } from "./status.js";
import { $, imageUnit } from "./util.js";

export { naturalSize } from "./mediasize.js"; // 拡大画面と PNG 保存も使う（IMP-253, IMP-255）

// 画像の番号の属性（IMP-228 の手順 5a）。読み込みに失敗した画像の span へも写る（IMP-226）。
const INDEX_ATTR = "data-media-index";

// 縮小表示中の判定の許容（IMP-228）。小数の丸めで原寸の画像を縮小表示中と見なさない。
const TOLERANCE = 0.5;

// actual は原寸表示中の鍵の集合（Map<鍵, true>。IMP-228, IMP-210）。**設定に保存しない**（UI-111, NFR-042）。
const actual = new Map();

// pending は再描画の後に当て直しを待つ鍵の集合（restoreMedia が置く）。
let pending = new Map();

// entries は準備の済んだ対象（鍵ごと）。{ key, kind, frame, target, actualButton, expandButton }。
// 本文を差し替えると古い要素が残るため、使う前に frame.isConnected を見る。
const entries = new Map();

// 画像の数と、読み込みに失敗した画像の番号（numberImages が数え直す）。
let imageCount = 0;
const brokenImages = new Set();

// 縮小表示中の判定のやり直しを 1 フレームにまとめる（NFR-012）。
let frameRequest = 0;

const NO_DEPS = { onExpand() {}, onTargetSettled() {}, onImagesNumbered() {}, onAllDiagramsSettled() {}, onSavePng() {}, focusViewer() {} };
let deps = NO_DEPS;

// initMedia は依存を受け取り、縮小表示中の判定をやり直す契機を配線する（IMP-211, IMP-228）。
//
// deps: { onExpand, onTargetSettled, onImagesNumbered, onAllDiagramsSettled, onSavePng, focusViewer }（前の 4 つは IMP-253 の
// 同名。onSavePng(key, block, button) は IMP-254 の togglePngPanel へ。4.116.0）。**描画スモークは呼ばない**。
export function initMedia(given) {
  deps = Object.assign({}, NO_DEPS, given);

  const markdown = $("markdown");
  // ウィンドウとペインの幅の変化（FR-120）
  if (typeof ResizeObserver === "function") new ResizeObserver(scheduleUpdate).observe(markdown);
  // 閉じた <details> の中の要素は幅を持たないことがある。toggle は泡立たないため捕捉で受ける
  markdown.addEventListener("toggle", scheduleUpdate, true);
}

// numberImages は本文の画像に番号を振る（renderDocument の手順 5a）。
//
// **読み込みの成否を見る前に振る**（FR-120）。手順 6（IMP-226）で失敗した画像が span へ置き換わると、数えられなくなる。
export function numberImages(root) {
  for (const key of [...entries.keys()]) {
    if (key.startsWith("image:")) entries.delete(key);
  }
  brokenImages.clear();

  // WaveDrom の図の img は数えない（図であって画像ではない。IMP-228。手順 8 で描くため、ふつうはまだ無い）
  const images = [...root.querySelectorAll("img")].filter((img) => !img.closest(".wavedrom-rendered"));
  images.forEach((img, index) => img.setAttribute(INDEX_ATTR, String(index)));
  imageCount = images.length;

  dropMissingImages(pending);
  deps.onImagesNumbered(imageCount);
}

// onImageBroken は IMP-226 が img を span.img-broken へ置き換えた直後に呼ばれる。**失敗した画像は対象に
// しない**（FR-120）。待っていた原寸表示を捨て、拡大画面へ失敗を知らせる。focused は、置き換えた器の中（画像のボタン）に
// フォーカスがあったか（<picture> の選び直しで読めなくなったとき。BUG-100）。
export function onImageBroken(span, focused) {
  if (focused) deps.focusViewer();
  const number = indexOf(span);
  if (number === null) return;

  brokenImages.add(number);
  const key = `image:${number}`;
  pending.delete(key);
  actual.delete(key);
  entries.delete(key);
  deps.onTargetSettled(key, null);
}

// leaveExpand は、拡大画面へ移している画像を、閉じて本文へ戻す（<picture> の選び直しで読めなくなったとき。IMP-226,
// IMP-253。BUG-100）。戻ったら true。再描画の後に残っている前の本文の画像なら、何もせず false。
export function leaveExpand(img) {
  const entry = entries.get(`image:${indexOf(img)}`);
  if (!entry || entry.target !== img) return false;

  deps.onTargetSettled(entry.key, null);
  return entry.frame.contains(img);
}

// attachImageButtons は読み込みに成功した画像を包み、ボタンを置く（renderDocument の手順 6b）。
//
// **restoreMedia の後に呼ぶ。** 包んだ時点で原寸表示を当て直す。
// 成功の判定は load か、配線時に済んでいれば `img.decode()` の解決（IMP-226 と同じく、済んだものを拾う）。
// **naturalWidth > 0 で判定しない**——固有の大きさを持たない SVG は、読み込めても 0 になりうる（4.75.0）。
// **<picture> の中の画像は、選び直すたびに load が来る**（テーマの切り替え・幅の条件。BUG-100）。いつも見張る。
export function attachImageButtons(root) {
  for (const img of root.querySelectorAll(`img[${INDEX_ATTR}]`)) {
    const inPicture = imageUnit(img) !== img;
    if (img.complete) img.decode().then(() => wrapImage(img), () => {});
    if (inPicture || !img.complete) img.addEventListener("load", () => wrapImage(img), { once: !inPicture });
  }
}

// onDiagramSettled は図の描画が 1 つ終わるたびに呼ばれる（成功・失敗・描画しなかった。IMP-230）。
//
// **テーマの切り替えで描き直したときも通り、原寸表示を当て直す**（FR-121, DSP-370）。
export function onDiagramSettled(block) {
  // 前の描画の遅れた知らせ（IMP-230 の描画の世代と二重の防御）
  if (!block || !block.isConnected) return;

  const kind = diagramKindOf(block);
  if (!kind) return;

  const key = `${kind}:${diagramNumberOf(block, kind)}`;
  // 図の要素（Mermaid と PlantUML は svg、WaveDrom は img。mediabuttons.js の diagramTarget）と、その器
  const target = diagramTarget(block);
  const frame = target ? target.parentElement : null;

  if (!target) {
    // 描画に失敗した図・描画しなかった図は対象にしない（FR-120）。**編集のボタンは残す**（描けなかった図も編集
    // できる。IMP-264。4.76.0）——図のためのボタンだけを外し、器が空になったら器も外す
    const stale = block.querySelector(":scope > .media-actions");
    if (stale) {
      for (const button of stale.querySelectorAll(".media-btn:not(.media-btn-edit)")) button.remove();
      if (stale.children.length === 0) stale.remove();
    }
    entries.delete(key);
    pending.delete(key);
    actual.delete(key);
    applyCodeView(key, block); // コードの表示をやめる（FR-124）
    deps.onTargetSettled(key, null);
    return;
  }

  frame.classList.add("media-frame");
  // WaveDrom の図の本来の大きさは img の width / height の属性から読む（naturalWidth を使わない。IMP-228）
  if (target instanceof HTMLImageElement) rememberDiagramImage(target);
  const buttons = diagramButtons(block, key, handlers);
  applyCodeView(key, block); // ボタンの表示を決める前に（IMP-257）
  settle({ key, kind, frame, target, ...buttons });
}

// onAllDiagramsSettled はその文書の図の知らせを出し終えたときに呼ばれ、**待つ集合に残った図の鍵を捨てる**
// （IMP-230, IMP-228）。残すと、次の再描画で図の数が戻ったときに、戻していない原寸表示が当たる。**GitHub view の間の Markdown
// の文書では plantuml: と wavedrom: の鍵を捨てない**（描かずにいるだけ。切って描き終えたときに当て直す。IMP-230。4.131.0）。
export function onAllDiagramsSettled() {
  const keep = state.gitHubView && state.doc && state.doc.kind === "markdown" ? /^(image|plantuml|wavedrom):/ : /^image:/;
  for (const key of [...pending.keys()]) {
    if (!keep.test(key)) pending.delete(key);
  }
  dropPendingCodeViews(keep);
  deps.onAllDiagramsSettled();
}

// captureMedia は原寸表示の写しを返す（手順 0a。同じ文書の再描画のときだけ呼ぶ）。無ければ null。
//
// **当て直しを待っている鍵も含める。** 図の描画を待つ間に次の再描画が来た（外部エディタで保存を
// 繰り返した。UC-03）とき、まだ当て直していない原寸表示を落とさないためである。
export function captureMedia() {
  const snapshot = new Map([...actual, ...pending]);
  return snapshot.size > 0 ? snapshot : null;
}

// restoreMedia は写しを当て直しを待つ集合として置き、原寸表示中の集合を空にする（手順 6b）。
//
// **attachImageButtons より前に呼ぶ。** 以後、対象の準備ができた時点（画像は包んだ時点、図は onDiagramSettled）で当て直す。
// 画像の数（手順 5a）を超える番号と、既に読み込みに失敗した画像（手順 6）の鍵は、ここで捨てる。
export function restoreMedia(snapshot) {
  actual.clear();
  pending = new Map(snapshot || []);
  dropMissingImages(pending);
}

// clearMedia は原寸表示の状態を空にする（文書の切り替えと状態画面への移行。IMP-250 の leaveDocument）。
export function clearMedia() {
  actual.clear();
  pending.clear();
  entries.clear();
  brokenImages.clear();
  imageCount = 0;
}

// isReduced は対象が縮小表示中か（本来の幅が本文での表示幅を超えているか）を返す（FR-120）。
function isReduced(target) {
  return naturalSize(target).width > target.getBoundingClientRect().width + TOLERANCE;
}

// wrapImage は読み込みに成功した画像を `span.media-image > (span.media-frame > img) + span.media-actions` に
// 包む（IMP-228）。**ボタンをスクロールする器（media-frame）の中に置かない**——中の絶対配置は内容と一緒に
// 流れる（DSP-124）。
function wrapImage(img) {
  if (!img.isConnected) return;

  const number = indexOf(img);
  if (number === null) return;
  const key = `image:${number}`;

  const wrapped = entries.get(key);
  if (wrapped && wrapped.target === img) {
    if (wrapped.source !== img.currentSrc) onReselected(wrapped); // 同じ画像の知らせが 2 度来ただけなら、何もしない
    return;
  }
  // 再描画の後に拡大画面へ残っている前の本文の画像（<picture> の選び直し）も包まない（新しい画像を待っている。IMP-253）
  if (img.closest(".media-frame, .expand-content")) return;

  // 器の組み立て（align と % の幅の写しを含む）は imageframe.js。**器に入れる前に位置を控え、見分けた後に戻す**（BUG-233）
  const putBack = keepScrollTop();
  const { outer, frame } = frameImage(img);
  const buttons = createButtons(key, "span", handlers);
  outer.appendChild(buttons.actions);
  brokenImages.delete(number);

  const entry = { key, kind: "image", outer, frame, target: img, source: img.currentSrc, fluid: null, ...buttons };
  measure(entry);
  classifyImage(entry);
  putBack();
  settle(entry);
  showFileSize(entry);
}

// measure は本来の大きさを、画面に置いていない画像で測る（BUG-070）。後から分かったら、ボタンと原寸表示の幅を決め直す。
function measure(entry) {
  measureImage(entry.target, () => {
    if (actual.has(entry.key)) setActual(entry, true);
    scheduleUpdate();
    showFileSize(entry);
    if (imageUnit(entry.target) !== entry.target) deps.onTargetSettled(entry.key, entry.target);
  });
}

// onReselected は、包んだ後の <picture> が選び直した（テーマの切り替え・幅の条件）画像の読み込みが済んだときに、大きさを測り
// 直して、ボタン・原寸表示の幅・拡大画面の大きさを決め直す（IMP-228, IMP-253。BUG-100）。
//
// **大きさを持たない画像かは、印（is-fluid）を外してから見分け直す**——付けたままだと本文の幅いっぱいに描かれており、「大きさが
// ある」と誤って決めて、幅 0 に縮む（BUG-029 の形）。**拡大画面へ移している間は見分けない**（拡大画面の幅で決めてしまう）。
// 閉じたときに expand.js が scheduleUpdate を呼んで決め直す。
function onReselected(entry) {
  entry.source = entry.target.currentSrc;
  entry.fluid = null;
  const putBack = keepScrollTop();
  entry.outer.classList.remove("is-fluid");
  measure(entry);
  if (entry.frame.contains(entry.target)) classifyImage(entry);
  putBack();
  if (actual.has(entry.key)) setActual(entry, true);
  scheduleUpdate();
  deps.onTargetSettled(entry.key, entry.target);
}

// showFileSize は、画像ファイルの画像の本来の寸法をステータス領域へ出す（UI-060, DSP-150）。**固有の大きさを持たない
// 画像では出さない**（大きさだけ。BUG-029——Chromium はその naturalWidth を 300 と返す）。判断は state.doc.kind で行う
// （.image-file を見ない。IMP-128）。画像ファイルの画像は閉じた <details> の中に無いため、fluid は決まっている。
// **naturalWidth をそのまま使わない**（L1 は、縮めて出した SVG で表示中の大きさを返す。BUG-070）。
function showFileSize(entry) {
  if (!isImageFile() || entry.fluid !== false || !entry.frame.isConnected) return;
  const size = naturalSize(entry.target);
  setImageSize(size.width, size.height);
}

// isImageFile は表示中の文書が画像ファイルか（FR-027）。**DocumentDTO.kind で決める**（IMP-228, IMP-302）。
function isImageFile() {
  return state.doc !== null && state.doc.kind === "image";
}

// settle は準備の済んだ対象を登録し、待っていた原寸表示を当て、ボタンの表示を決め、拡大画面へ知らせる。
function settle(entry) {
  entries.set(entry.key, entry);

  if (pending.has(entry.key)) {
    pending.delete(entry.key);
    actual.set(entry.key, true);
  }
  setActual(entry, actual.has(entry.key));
  updateButtons(entry);

  deps.onTargetSettled(entry.key, entry.target);
}

// handlers はボタンが押されたときの処理（mediabuttons.js へ渡す）。
const handlers = {
  onActual: (key) => toggleActual(key),
  onExpand: (key, button) => {
    const entry = liveEntry(key);
    if (entry) deps.onExpand(entry.target, key, button);
  },
  onSavePng: (key, button) => {
    const entry = liveEntry(key);
    if (entry) deps.onSavePng(key, entry.frame.closest(".code-block"), button);
  },
  onCode: (key, button) => toggleCodeView(key, button.closest(".code-block"), button),
};

// toggleActual は対象を縮小表示と原寸表示の間で切り替える（FR-121）。
//
// **切り替えの前後で、押したボタンの画面上の位置を保つ**（DSP-350）。切り替えは要素の高さを変え、後ろの本文を押し下げる。
function toggleActual(key) {
  const entry = liveEntry(key);
  if (!entry) return;

  const before = entry.actualButton.getBoundingClientRect().top;
  const on = !actual.has(key);
  if (on) actual.set(key, true);
  else actual.delete(key);

  setActual(entry, on);
  updateButtons(entry);

  const viewer = $("viewer");
  if (viewer && !entry.actualButton.hidden) {
    viewer.scrollTop += entry.actualButton.getBoundingClientRect().top - before;
  }
}

// showButtons はボタンの表示を決める（FR-120 の表。hidden で切り替える。IMP-202）。
//
// 原寸表示のボタンは「縮小表示中 **または** 原寸表示中」。拡大画面のボタンは、図なら常に、画像なら原寸表示のボタンと同じ条件。
// **画像ファイルの画像は、読み込めていれば常に**（FR-027）。**コードの表示の図では、縮小表示中かを判定しない**（幅が 0。FR-124）。
function showButtons(entry) {
  if (entry.kind !== "image" && hideForCode(entry, isCodeShown(entry.frame.closest(".code-block")))) return;

  const shown = actual.has(entry.key) || isReduced(entry.target);
  entry.actualButton.hidden = !shown;
  entry.expandButton.hidden = entry.kind === "image" ? !(shown || isImageFile()) : false;
}

// updateButtons は 1 つの対象のボタンの表示と置き場所を決める。小さい画像では、右上の外側に出す（DSP-124。mediabuttons.js）。
function updateButtons(entry) {
  showButtons(entry);
  if (entry.kind === "image") placeImageButtons(entry, planImageButtons(entry));
}

// updateDiagramButtons は、図とコードを切り替えた後に、その図のボタンの表示を決め直す（codeview.js の deps.onSwitched）。
export function updateDiagramButtons(key) {
  const entry = liveEntry(key);
  if (entry) showButtons(entry);
}

// scheduleUpdate は縮小表示中の判定のやり直しを次のフレームへまとめる（IMP-228, NFR-012）。**拡大画面へ
// 移している対象（器の中に無い）は判定しない**——閉じたときにフォーカスを戻すボタンが隠れうる（IMP-253）。
export function scheduleUpdate() {
  if (frameRequest) return;

  frameRequest = requestAnimationFrame(() => {
    frameRequest = 0;
    const images = [];
    for (const [key, entry] of [...entries]) {
      if (!entry.frame.isConnected) entries.delete(key);
      else if (entry.frame.contains(entry.target)) {
        // 閉じた <details> の中で包んだ画像は、描かれた時点で見分ける（BUG-029）
        if (entry.kind === "image") classifyImage(entry);
        showButtons(entry);
        if (entry.kind === "image") images.push(entry);
      }
    }
    // **置き場所は、すべて読んでから、まとめて書く**（NFR-012）
    const plans = images.map(planImageButtons);
    images.forEach((entry, at) => placeImageButtons(entry, plans[at]));
  });
}

// liveEntry は DOM に残っている対象を返す。本文が差し替わって外れていれば null。
function liveEntry(key) {
  const entry = entries.get(key);
  return entry && entry.frame.isConnected ? entry : null;
}

// indexOf は画像（または置き換えた span）の番号を返す。無ければ null。
function indexOf(element) {
  const value = element.getAttribute(INDEX_ATTR);
  return value !== null && /^\d+$/.test(value) ? Number(value) : null;
}

// dropMissingImages は、画像の数を超える番号と、読み込みに失敗した画像の鍵を捨てる（IMP-228）。
function dropMissingImages(keys) {
  for (const key of [...keys.keys()]) {
    const match = /^image:(\d+)$/.exec(key);
    if (!match) continue;

    const number = Number(match[1]);
    if (number >= imageCount || brokenImages.has(number)) keys.delete(key);
  }
}
