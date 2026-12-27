// codeview.js — 図とコードの切り替え（FR-124, IMP-257, UI-053。4.186.0）。
//
// 描いた図（Mermaid・PlantUML・WaveDrom）を、1 つごとに、元のコードの表示に替える。**図は描き直さず、隠して残す**——戻したときに、同じ
// 図をそのまま見せる。コードは、Go が出すものと同じ形の pre を作って置く（drawing.js の sourcePre）ので、行番号・検索・コピー・コメントは、
// 普通のコードブロックと同じに働く。隠した pre を本文に残さない（検索とコメントが、隠れた文字を二重に数える）。
//
// 自前のモジュールのうち state.js・strings.js・refs.js・util.js・drawing.js・linenumbers.js・sheets.js だけを import する（IMP-200）。

import { isCodeShown, sourcePre } from "./drawing.js";
import { requestLineNumbers } from "./linenumbers.js";
import { isOwnRef, ownSource } from "./refs.js";
import { closeSheets } from "./sheets.js";
import { S } from "./strings.js";
import { $, drawIcon } from "./util.js";

export { isCodeShown } from "./drawing.js";

const KINDS = ["mermaid", "plantuml", "wavedrom"];

// 図の途中を見ていてコードに替えたときに、ブロックの下端を見せておく高さ（px）
const LEAST_VISIBLE = 96;

// shown はコードの表示にした図（鍵 → ブロック）。鍵は IMP-228 の `mermaid:<n>` など。**設定に保存しない**（UI-111）。GitHub view の間の
// PlantUML と WaveDrom は、入ったまま、見せ方だけを GitHub view に任せる（suspendCodeViews）。
const shown = new Map();

// pending は、再描画の後に当て直しを待つ鍵（restoreCodeViews が置く）。
let pending = new Set();

const NO_DEPS = { closeSearch() {}, onSwitched() {} };
let deps = NO_DEPS;

// initCodeView は依存を受け取る（IMP-211）。given: { closeSearch, onSwitched(key) }。onSwitched は、図のボタンの表示を決め直す
// （media.js の updateDiagramButtons）。
export function initCodeView(given) {
  deps = { ...NO_DEPS, ...given };
}

// toggleCodeView は、図の表示とコードの表示を入れ替える（図の右上のボタン。IMP-228）。
//
// **描き直しの途中と、PNG を保存している途中は、何もしない**（IMP-228, IMP-257）。
export function toggleCodeView(key, block, button) {
  const on = !isCodeShown(block);
  if (kindOf(block) === null || block.classList.contains("is-redrawing") || $("app").classList.contains("is-png-saving")) return;
  const box = boxOf(block);
  if (on && (!box || box.hidden)) return; // 原文が見えている（まだ描いていないか、GitHub view の PlantUML と WaveDrom。4.196.0）

  // 見えている文字が変わるので検索を閉じ（FR-080）、図から開いた保存の枚も閉じる（IMP-254）
  deps.closeSearch();
  closeSheets(["pngpanel"]);

  keepTop(block, () => {
    if (on) show(block);
    else hide(block);
    label(button, on);
  });
  if (on) shown.set(key, block);
  else shown.delete(key);

  deps.onSwitched(key);
  requestLineNumbers();
}

// showCode は、図をコードの表示にする（コメントの行番号を押したとき。IMP-282）。既にコードが見えているもの・図でないものでは、何も
// しない。
export function showCode(block) {
  const button = ownButton(block);
  if (button && !isCodeShown(block)) toggleCodeView(button.parentElement.dataset.mediaKey, block, button);
}

// captureCodeViews は、コードの表示の鍵の写しを返す（IMP-220 の手順 0a。同じ文書の再描画のときだけ呼ぶ）。無ければ null。
// **当て直しを待っている鍵も含める**——図を描き終える前に、次の再描画が来ることがある（原寸表示と同じ。IMP-228）。
export function captureCodeViews() {
  const keys = new Set([...shown.keys(), ...pending]);
  return keys.size > 0 ? keys : null;
}

// restoreCodeViews は、写しを当て直しを待つ集合として置く（手順 6b）。描く前はどの図も原文が見えているので、図が描けた時点で当てる
// （applyCodeView）。
export function restoreCodeViews(snapshot) {
  shown.clear();
  pending = new Set(snapshot || []);
}

// clearCodeViews は状態を空にする（文書の切り替えと状態画面への移行。IMP-250 の leaveDocument）。
export function clearCodeViews() {
  restoreCodeViews(null);
}

// dropPendingCodeViews は、すべての図を描き終えたときに、待ったままの鍵を捨てる（media.js の onAllDiagramsSettled）。残すと、後で図の
// 数が戻ったときに、頼んでいないコードの表示になる。keep に合う鍵は残す（GitHub view の間に描かなかった種類）。
export function dropPendingCodeViews(keep) {
  pending = new Set([...pending].filter((key) => keep.test(key)));
}

// applyCodeView は、図を 1 つ描き終えたとき（media.js の onDiagramSettled）に、コードの表示を当て直す。**描けなかった図では、コードの
// 表示をやめる**——原文と理由が見えており、ボタンも無い（FR-124）。
export function applyCodeView(key, block) {
  const wanted = pending.delete(key) || shown.delete(key);
  if (!boxOf(block)) {
    block.classList.remove("is-code-shown");
    return;
  }
  if (!wanted) return;

  shown.set(key, block);
  show(block);
  label(ownButton(block), true);
}

// suspendCodeViews は、GitHub view の切り替えの前に、root の中のコードの表示を図の表示へ戻す（IMP-269）。**同じブロックに原文の pre を
// 置く仕組みが 2 つある**ので、重ならないようにする。集合は残し、切り替えの後に resumeCodeViews で当て直す。
export function suspendCodeViews(root) {
  for (const block of root.querySelectorAll(".code-block.is-code-shown")) {
    hide(block);
    label(ownButton(block), false);
  }
}

// resumeCodeViews は、控えたコードの表示を当て直す（GitHub view の切り替えの後）。GitHub view が隠している図（PlantUML と WaveDrom）と、
// 描き直すために器を捨てた図には当てない——描けた時点で applyCodeView が当てる。
export function resumeCodeViews() {
  for (const [key, block] of shown) {
    const box = boxOf(block);
    if (!block.isConnected || !box || box.hidden) continue;
    show(block);
    label(ownButton(block), true);
    deps.onSwitched(key);
  }
}

// show は、描いた図の器を隠し、その前に原文の pre を置く。
function show(block) {
  const box = boxOf(block);
  if (isCodeShown(block)) return;

  leaveFocus(box);
  const pre = sourcePre(`${kindOf(block)}-source`, ownSource(block) ?? "");
  pre.hidden = box.hidden; // 編集欄を開いている間に描き終えたら、取り消すまで隠しておく（IMP-264）
  box.before(pre);
  box.hidden = true;
  block.classList.add("is-code-shown");
}

// hide は、原文の pre を取り除いて、図を見せる。**器が無ければ描き直しの途中**——出ている原文は、描き終えた図が置き換える。
function hide(block) {
  block.classList.remove("is-code-shown");
  const box = boxOf(block);
  if (!box) return;

  const pre = block.querySelector(":scope > pre");
  leaveFocus(pre);
  pre.remove();
  box.hidden = false;
}

// leaveFocus は、これから隠すものの中（図の中のリンク・横に動かせる原文）にフォーカスがあれば、本文ペインへ移す（IMP-202）。
function leaveFocus(element) {
  if (element.contains(document.activeElement)) $("viewer").focus({ preventScroll: true });
}

// keepTop は change の前後で、ブロックの上端の、画面の上の位置を保つ（FR-124, DSP-350）。**図の途中を見ていて、替えた後のブロックが
// 短く、上端より上に出てしまうときは、ブロックの下端が見える所までにする。**
function keepTop(block, change) {
  const viewer = $("viewer");
  if (!viewer) return change(); // 描画スモーク

  const offset = () => block.getBoundingClientRect().top - viewer.getBoundingClientRect().top;
  const before = offset();
  change();
  const height = block.getBoundingClientRect().height;
  viewer.scrollTop += offset() - Math.max(before, Math.min(height, LEAST_VISIBLE) - height);
}

// label は、ボタンの名前とアイコンを、押すと出るほうのものにする（UI-053）。**要素は使い回す**（フォーカスを失わない）。
function label(button, on) {
  if (!button) return;
  const text = on ? S.tipShowDiagram : S.tipShowCode;
  button.dataset.tip = text;
  button.setAttribute("aria-label", text);
  const icon = button.querySelector("svg");
  if (icon) drawIcon(icon, on ? "icon-diagram" : "icon-code");
}

// boxOf は、描き終えた図の器を返す。無ければ null。
function boxOf(block) {
  return block.querySelector(":scope > :is(.mermaid-rendered, .plantuml-rendered, .wavedrom-rendered):not([data-pending])");
}

// kindOf は、鍵の合う図のブロックの種類を返す。合わなければ null（生 HTML で書いた偽の図。NFR-030, IMP-260）。
function kindOf(block) {
  return KINDS.find((kind) => isOwnRef(block, kind)) ?? null;
}

function ownButton(block) {
  return block.querySelector(":scope > .media-actions > .media-btn-code");
}
