// linenumbers.js — 行番号の列（IMP-267。FR-028, UI-056, DSP-130。4.116.0）。
//
// **行を数えるのは Go である**（IMP-129。AR-031）。ここは Go が付けた目印（data-line="<鍵>:<行>"）の位置に番号を
// 置くだけで、原文の行を数えない。**目印の値は読まない**——鍵の照合と行の読み取りは refs.js の lineOf だけが行う
// （IMP-260。生 HTML で書いた data-line で偽の番号を出させない。NFR-030）。
//
// **見えている範囲（と上下に 1 画面ずつ）の目印にだけ番号を置く**（NFR-012）。全件を置き直すと、目印が 9,000 個の
// 文書で実機の Linux が 1 回あたり約 2 秒止まった（実現性検討の試作）。見張りは IntersectionObserver、置くのは
// requestAnimationFrame の 1 フレームに 1 回で、位置をまとめて読んでから番号へまとめて書く。
//
// **自前のモジュールのうち state.js・refs.js・util.js だけを import する**（IMP-200）。本文の後処理・表の並べ替え・
// 編集欄・Front Matter・テーマ・倍率など多くの所から置き直しを頼まれるため、どこから import しても循環しない側に置く。

import { saveConfig, state } from "./state.js";
import { isOwnRef, lineOf, ownFrontMatter } from "./refs.js";
import { $ } from "./util.js";

const MATCH_PX = 1; // 同じ高さとみなす差（UI-056。小さいほうを出す）
const PAD_PX = 8; // 列の左右の余白（DSP-130）

let watcher = null; // IntersectionObserver（列を出している間だけ）
let items = new Map(); // 見張る要素 → 目印の要素
const inRange = new Set(); // 見えている範囲に入っている、見張る要素
let frame = 0; // 予約した requestAnimationFrame
let digits = 0; // 列の幅を決める桁数（DocumentDTO.lineCount の桁）
let measured = { digits: 0, zoom: 0, height: 0 }; // 最後に測った桁・倍率と、番号の行箱の高さ
let followScroll = false; // 範囲より高い原文が範囲にかかっている（スクロールでも置き直す）

// initLineNumbers はボタンの押下状態を state.lineNumbers に合わせ、本文の大きさとスクロールの見張りを用意する（IMP-211）。
// 本文の大きさの変化（図・画像・折りたたみ・幅・倍率）は ResizeObserver で受け、大きさが変わらずに中が動くもの
// （並べ替え・テーマ・Front Matter・編集欄）はそれぞれが requestLineNumbers を呼ぶ（IMP-267）。**スクロールで置き直すのは、
// 範囲からはみ出す原文が範囲にかかっている間だけ**（4.125.0）——器は範囲に入ったままで IntersectionObserver が知らせない。
export function initLineNumbers() {
  syncButton();
  new ResizeObserver(() => requestLineNumbers()).observe($("markdown"));
  $("viewer").addEventListener("scroll", () => {
    if (followScroll) requestLineNumbers();
  }, { passive: true });
}

// toggleLineNumbers はボタンと Ctrl+Shift+L の共通の入口（IMP-244）。**本文を挿し直さない**（文書の切り替えでも
// 同じ文書の再描画でもない。FR-028）——編集モード・編集欄・並べ替え・原寸表示・折りたたみ・検索は触らないので保たれる。
// 文書が無いとき・画像ファイルでも押せ、設定だけが切り替わる（UI-021）。いつも true（既定の動作を止める）。
export function toggleLineNumbers() {
  state.lineNumbers = !state.lineNumbers;
  syncButton();
  keepReadingPosition(() => syncColumn($("markdown")));
  saveConfig();
  return true;
}

// prepareLineNumbers は IMP-220 の手順 0c。前の見張りを外し、列を出すか・桁・列の幅を**本文を差し替える前に**当てる
// （4.125.0）。手順 9 のスクロール位置を列のある組みで決める（後から付けると本文が狭まり、アンカーの位置が下へずれた）。
export function prepareLineNumbers(doc) {
  digits = String(Math.max(1, Number(doc && doc.lineCount) || 0)).length;
  unwatch();
  layoutColumn();
}

// attachLineNumbers は IMP-220 の手順 10a。差し替えた本文の目印を集めて見張る。番号を置くのは次のフレーム。
export function attachLineNumbers(root) {
  if (!$("linenumbers").hidden) {
    watch(root);
    requestLineNumbers();
  }
}

// clearLineNumbers は IMP-250 の leaveDocument。列を空にして隠す（状態画面と文書未表示には出さない。FR-028）。
export function clearLineNumbers() {
  unwatch();
  const column = $("linenumbers");
  column.replaceChildren();
  column.hidden = true;
  $("viewer").classList.remove("has-line-numbers");
}

// requestLineNumbers は置き直しを頼む。**次のフレームで 1 回にまとめる**（IMP-267）。列を隠していれば何もしない。
export function requestLineNumbers() {
  if (frame || $("linenumbers").hidden) return;
  frame = requestAnimationFrame(() => {
    frame = 0;
    place();
  });
}

// keepReadingPosition は change() の前後で、見ていた本文の位置を保つ（FR-028, FR-029 の SHOULD。IMP-268 も使う）。
//
// #markdown の直下の要素のうち（Front Matter の器を除く。切り替えで器そのものの高さが変わる）、下端が本文ペインの
// 上端より下にあるいちばん上のものの、本文ペインの上端からのずれを保つ。**先頭にいれば先頭のまま**（出した Front
// Matter の表が上へ押し出されて見えなくならないように）。
export function keepReadingPosition(change) {
  const viewer = $("viewer");
  const markdown = $("markdown");
  if (viewer.scrollTop === 0) {
    change();
    viewer.scrollTop = 0;
    return;
  }

  const top = viewer.getBoundingClientRect().top;
  const box = ownFrontMatter(markdown);
  let anchor = null;
  let offset = 0;
  for (const child of markdown.children) {
    if (child === box || child.classList.contains("line-mark")) continue;
    const rect = child.getBoundingClientRect();
    if (rect.bottom > top) {
      anchor = child;
      offset = rect.top - top;
      break;
    }
  }

  change();
  if (anchor && anchor.isConnected) viewer.scrollTop += anchor.getBoundingClientRect().top - top - offset;
}

// syncButton は #btn-linenumbers の押下状態を合わせる（UI-021。淡色にしない）。
function syncButton() {
  $("btn-linenumbers").setAttribute("aria-pressed", String(state.lineNumbers));
}

// syncColumn は列を出すかを決め、出すなら目印を集めて見張り直す（IMP-267 の「出す・出さない」。切り替えから）。
function syncColumn(root) {
  unwatch();
  if (layoutColumn()) attachLineNumbers(root);
}

// layoutColumn は列を出すかを決め、列と has-line-numbers を切り替え、出すなら列の幅を当てる。出すなら true。
//
// 出すのは、行番号を出す設定で、文書を表示していて、画像ファイルでないときだけ（文書未表示・状態画面では
// state.doc が null。IMP-250）。
function layoutColumn() {
  const shown = state.lineNumbers && Boolean(state.doc) && state.doc.kind !== "image";
  const column = $("linenumbers");
  column.hidden = !shown;
  $("viewer").classList.toggle("has-line-numbers", shown);
  if (!shown) {
    for (const number of column.children) number.hidden = true;
    return false;
  }
  measure(column);
  return true;
}

// watch は鍵の合う目印を集めて見張る。**生 HTML のブロックの前の目印は、すぐ後ろの要素を見張る**（IMP-267）。
function watch(root) {
  watcher = new IntersectionObserver(onIntersect, { root: $("viewer"), rootMargin: "100% 0px" });
  for (const mark of root.querySelectorAll("[data-line]")) {
    if (lineOf(mark) === 0) continue;
    const target = mark.classList.contains("line-mark") ? markTarget(mark) : mark;
    if (!target || items.has(target)) continue;
    items.set(target, mark);
    watcher.observe(target);
  }
}

function unwatch() {
  if (watcher) watcher.disconnect();
  watcher = null;
  items = new Map();
  inRange.clear();
  followScroll = false;
}

function onIntersect(entries) {
  for (const entry of entries) {
    if (entry.isIntersecting) inRange.add(entry.target);
    else inRange.delete(entry.target);
  }
  requestLineNumbers();
}

// markTarget は生 HTML のブロックの前の目印（span.line-mark）の、番号を置く位置の要素を返す（IMP-267 の表）。
//
// 後ろの最初のノードを、ほかの目印と空白だけの文字を飛ばして探す（生 HTML の表の中の目印は、ブラウザの HTML パーサで
// <table> の前へ移されうる。IMP-129）。要素で、それ自身が鍵の合う目印を持てば出さない（その要素の番号を使う）。
// 文字なら目印そのものの位置。何も無ければ出さない。
function markTarget(mark) {
  let node = mark.nextSibling;
  while (node && (isLineMark(node) || (node.nodeType === Node.TEXT_NODE && node.data.trim() === ""))) node = node.nextSibling;
  if (!node) return null;
  if (node.nodeType === Node.TEXT_NODE) return mark;
  if (node.nodeType !== Node.ELEMENT_NODE) return null;
  return lineOf(node) > 0 ? null : node;
}

function isLineMark(node) {
  return node.nodeType === Node.ELEMENT_NODE && node.classList.contains("line-mark");
}

// measure は列の幅（桁数分の数字の幅 ＋ 左右の余白）と番号の行箱の高さを、桁数か倍率が変わったときだけ測る
// （IMP-267, IMP-242）。**CSS の ch に頼らない**——本文の書体の 1ch は列の数字の幅と同じにならない。
function measure(column) {
  if (measured.digits === digits && measured.zoom === state.zoom && measured.height > 0) return;

  const probe = document.createElement("div");
  probe.className = "line-number";
  probe.textContent = "0".repeat(digits);
  column.appendChild(probe);
  const rect = probe.getBoundingClientRect();
  probe.remove();

  $("viewer").style.setProperty("--line-col-width", `${Math.ceil(rect.width) + PAD_PX * 2}px`);
  measured = { digits, zoom: state.zoom, height: rect.height };
}

// place は見えている範囲の目印に番号を置く（IMP-267 の「置き方」）。位置をまとめて読んでから、まとめて書く。
function place() {
  const column = $("linenumbers");
  if (column.hidden) return;
  measure(column);

  const viewer = $("viewer");
  const frameRect = viewer.getBoundingClientRect();
  const origin = frameRect.top + viewer.clientTop - viewer.scrollTop; // 内容の座標の原点（画面の座標）
  const range = { top: frameRect.top - viewer.clientHeight, bottom: frameRect.bottom + viewer.clientHeight };
  const half = measured.height / 2;

  // 読む。y は番号の行箱の中央（内容の座標）
  const found = [];
  followScroll = false;
  for (const target of inRange) {
    const mark = items.get(target);
    if (!mark || !mark.isConnected || !isShown(mark) || (target !== mark && !isShown(target))) continue;
    for (const spot of spotsOf(mark, target, range)) found.push({ line: spot.line, y: spot.y - origin });
  }

  // 同じ高さ（1px 以内）に 2 つ来たら小さいほうを出す（UI-056）
  found.sort((a, b) => a.y - b.y || a.line - b.line);
  const shown = [];
  for (const spot of found) {
    const last = shown[shown.length - 1];
    if (last && spot.y - last.y <= MATCH_PX) {
      if (spot.line < last.line) last.line = spot.line;
      continue;
    }
    shown.push(spot);
  }

  // 書く。番号の要素は作り直さずに使い回し、余れば hidden にして残す
  while (column.children.length < shown.length) {
    const number = document.createElement("div");
    number.className = "line-number";
    column.appendChild(number);
  }
  shown.forEach((spot, i) => {
    const number = column.children[i];
    const text = String(spot.line);
    if (number.textContent !== text) number.textContent = text;
    number.style.setProperty("--line-top", `${Math.round((spot.y - half) * 100) / 100}px`);
    number.hidden = false;
  });
  for (let i = shown.length; i < column.children.length; i += 1) column.children[i].hidden = true;
}

// spotsOf は 1 つの目印が出す番号の位置（画面の座標の y と行）を返す（IMP-267 の表）。
function spotsOf(mark, target, range) {
  const line = lineOf(mark);

  // 生 HTML のブロックの前の目印
  if (mark.classList.contains("line-mark")) {
    // 後ろが文字: 目印そのものの位置
    if (target === mark) return [{ line, y: centerOf(mark) }];
    // 後ろの要素の先頭が自分の目印を持つブロック（div で包んだ見出し・コードなど）なら、その番号の位置（同じ高さに
    // なり、小さいほう＝生 HTML の行が出る。UI-056。4.125.0。要素の 1 行目で測ると 2 つの番号が重なった）
    const inner = leadingMarked(target);
    if (inner) {
      const y = headOf(inner);
      if (y !== null) return [{ line, y }];
    }
    // それ以外は要素の先頭の行。表は最初のセル
    const box = target.tagName === "TABLE" ? target.querySelector("tr > :is(th, td)") || target : target;
    return [{ line, y: firstLineCenter(box) }];
  }

  // コードブロック・図の器と Front Matter の器: 原文を見せていれば、見えている原文の各行（器の行 ＋ i）
  const lines = sourceLines(mark);
  if (lines) return codeLines(lines, line, range);
  // 描いた図は図の上端に器の行だけ。Front Matter の表の状態は表の行（tr の目印）が出すので、器は出さない
  if (mark.classList.contains("front-matter")) return [];
  if (mark.classList.contains("code-block") && !(isOwnRef(mark, "mermaid") || isOwnRef(mark, "plantuml"))) return [];
  const y = headOf(mark);
  return y === null ? [] : [{ line, y }];
}

// headOf は自分の目印を持つ要素の先頭の番号の位置（画面の座標の y。出さなければ null）を返す（IMP-267 の表）。原文は
// 1 行目、描いた図と数式は上端、水平線は中央、thead と tr は最初のセル、それ以外は要素の先頭の行。
function headOf(element) {
  const lines = sourceLines(element);
  if (lines) return centerOf(lines[0]);
  if (element.classList.contains("front-matter")) return null;
  if (element.classList.contains("code-block") || element.classList.contains("math-block")) return topOf(element);
  if (element.tagName === "HR") return centerOf(element);
  let box = element;
  if (element.tagName === "THEAD") box = element.querySelector("tr > :is(th, td)") || element;
  else if (element.tagName === "TR") box = element.querySelector(":scope > :is(th, td)") || element;
  return firstLineCenter(box);
}

// leadingMarked は要素の先頭にある、自分の目印（鍵の合う data-line）を持つ見えている子孫を返す。無ければ null。
// 最初の子を、空白だけの文字とほかの span.line-mark を飛ばしてたどり、先頭が文字ならやめる（1 行目はその文字の行）。
function leadingMarked(element) {
  for (let node = element; ;) {
    let child = node.firstChild;
    while (child && (isLineMark(child) || isBlankText(child))) child = child.nextSibling;
    if (!child || child.nodeType !== Node.ELEMENT_NODE) return null;
    if (lineOf(child) > 0) return isShown(child) ? child : null;
    node = child;
  }
}

// sourceLines は器（コードブロック・図・Front Matter）の、見えている原文の行（pre の span.line）を返す。
// 器でないか、原文が見えていなければ null。
function sourceLines(element) {
  if (!element.classList.contains("code-block") && !element.classList.contains("front-matter")) return null;
  for (const pre of element.querySelectorAll("pre")) {
    if (!isShown(pre)) continue;
    const lines = pre.querySelectorAll("span.line");
    if (lines.length > 0) return lines;
  }
  return null;
}

// codeLines は原文の行のうち、範囲に入る行の位置を返す。i 番目は「器の行 ＋ i」。行は上から順に並ぶので、範囲の端は
// 二分探索で求める（IMP-267）。**原文が範囲からはみ出していれば、スクロールでも置き直す**（followScroll。4.125.0）。
function codeLines(lines, first, range) {
  const head = lines[0].getBoundingClientRect();
  const tail = lines[lines.length - 1].getBoundingClientRect();
  if (head.top < range.top || tail.bottom > range.bottom) followScroll = true;

  const spots = [];
  for (let i = lowerBound(lines, range.top); i < lines.length; i += 1) {
    const rect = lines[i].getBoundingClientRect();
    if (rect.top > range.bottom) break;
    spots.push({ line: first + i, y: rect.top + rect.height / 2 });
  }
  return spots;
}

// centerOf は要素の矩形の中央（画面の座標の y）を返す。
function centerOf(element) {
  const rect = element.getBoundingClientRect();
  return rect.top + rect.height / 2;
}

function isBlankText(node) {
  return node.nodeType === Node.TEXT_NODE && node.data.trim() === "";
}

// lowerBound は下端が top より下にある最初の行の位置を返す。
function lowerBound(lines, top) {
  let lo = 0;
  let hi = lines.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (lines[mid].getBoundingClientRect().bottom < top) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

// topOf は要素の上端に番号の上端をそろえるときの、番号の行箱の中央（画面の座標）を返す（描いた図・数式のブロック）。
function topOf(element) {
  return element.getBoundingClientRect().top + measured.height / 2;
}

// firstLineCenter は要素の先頭の行の中央（画面の座標）を返す。上端 ＋ 上の枠と余白 ＋ 行の高さの半分
// （line-height が normal なら文字の大きさの 1.2 倍。IMP-267）。
function firstLineCenter(element) {
  const rect = element.getBoundingClientRect();
  const style = getComputedStyle(element);
  const size = parseFloat(style.fontSize) || 16;
  const lineHeight = style.lineHeight === "normal" ? size * 1.2 : parseFloat(style.lineHeight) || size * 1.2;
  return rect.top + (parseFloat(style.borderTopWidth) || 0) + (parseFloat(style.paddingTop) || 0) + lineHeight / 2;
}

// isShown は番号を出してよい要素か（IMP-267 の「見えているか」）。**大きさや offsetParent で見分けない**——W1 は閉じた
// <details> の中の要素も大きさと位置を返す（BUG-004 と同じ教訓）。checkVisibility が偽のもの（hidden と display: none の
// 中）、閉じた <details> の中（その <summary> の中を除く）、開いている編集欄のブロック（コードブロックの器・セルを
// 編集している表）を除く。
function isShown(element) {
  if (typeof element.checkVisibility === "function" && !element.checkVisibility()) return false;
  if (inClosedDetails(element)) return false;
  if (element.closest(".is-code-editing")) return false;
  const table = element.closest("table");
  return !(table && table.querySelector(".is-cell-editing"));
}

// inClosedDetails は element が閉じた <details> の中（その <summary> の中を除く）にあるか。**祖先から数える**——閉じた
// <details> そのもの（生 HTML の前の目印が指す）は、見出しが見えているので隠れていない。
function inClosedDetails(element) {
  const outer = (node) => (node.parentElement ? node.parentElement.closest("details") : null);
  for (let details = outer(element); details; details = outer(details)) {
    if (details.open) continue;
    const summary = details.querySelector(":scope > summary");
    if (!(summary && summary.contains(element))) return true;
  }
  return false;
}
