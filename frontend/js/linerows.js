// linerows.js — 行の目印の見張りと、見えている行の位置（IMP-267。FR-028, FR-160。4.169.0 で linenumbers.js から分けた）。
//
// 行番号の列（linenumbers.js）とコメントペイン（comments.js）が使う。**行を数えるのは Go である**（IMP-129。AR-031）。ここは Go が
// 付けた目印（data-line="<鍵>:<行>"）の位置を求めるだけで、原文の行を数えない。**目印の値は読まない**——鍵の照合と行の読み取りは
// refs.js の lineOf だけが行う（IMP-260。生 HTML で書いた data-line で偽の行を作らせない。NFR-030）。
//
// **見えている範囲（と上下に 1 画面ずつ）の目印だけを測る**（NFR-012）。全件を測ると、目印が 9,000 個の文書で実機の Linux が 1 回
// あたり約 2 秒止まった（実現性検討の試作）。見張りは IntersectionObserver、測るのは requestAnimationFrame の 1 フレームに 1 回。
//
// **自前のモジュールのうち refs.js・util.js だけを import する**（IMP-200）。

import { isOwnRef, lineOf, ownSource } from "./refs.js";
import { $ } from "./util.js";

const clients = new Map(); // 使う側の名前 → onRows(rows)。誰もいなければ見張らない
let watcher = null; // IntersectionObserver
let items = new Map(); // 見張る要素 → 目印の要素
let marks = []; // 番号を出す目印 { line, count, mark, target }。行の順（rowOfLine）。count は器の原文の行数
let holders = []; // marks のうち、原文の行を持つ器（コードブロック・図・Front Matter）
const inRange = new Set(); // 見えている範囲に入っている、見張る要素
let frame = 0; // 予約した requestAnimationFrame
let scrolledOnly = true; // 予約した求め直しが、スクロールだけで頼まれた
let followScroll = false; // 範囲より高い原文が範囲にかかっている（スクロールでも求め直す）
let listening = false;
let seen = null; // 1 回の求め直しの間だけ持つ、要素が見えているかの控え

// watchLines は root の鍵の合う目印を集めて見張り、求め直しを頼む。client: { name, onRows(rows, scrolled) }。使う側ごとに登録する。
// scrolled が真なら、頼まれたのはスクロールのためだけで、前の求め直しから本文の組みは変わっていない（内容の座標は同じ）。
// **集め直すのは、誰も見張っていなかったときだけ**——本文を差し替える前には、使う側がどちらも unwatchLines を呼ぶ（IMP-220 の 0c）。
export function watchLines(root, client) {
  clients.set(client.name, client.onRows);
  if (!watcher) collect(root);
  listen(root);
  requestRows();
}

// unwatchLines は name の登録を外す。**誰もいなくなったら見張りもやめる**（行番号もコメントペインも出していない間は見張らない）。
export function unwatchLines(name) {
  clients.delete(name);
  if (clients.size > 0) return;

  if (watcher) watcher.disconnect();
  watcher = null;
  items = new Map();
  marks = [];
  holders = [];
  inRange.clear();
  followScroll = false;
}

// requestRows は、次のフレームで 1 回だけ位置を求め、登録した全員の onRows を呼ぶ。scrolled は、スクロールのためだけに頼むとき真。
// **表の拡大画面を開いている間は、何もしない**——表が本文に無い（IMP-259）。閉じたときに、pngwire.js が頼み直す。
export function requestRows(scrolled = false) {
  if (!scrolled) scrolledOnly = false;
  if (frame || clients.size === 0) return;
  frame = requestAnimationFrame(() => {
    frame = 0;
    if (clients.size === 0 || $("app").classList.contains("is-table-expanded")) return;
    const same = scrolledOnly;
    scrolledOnly = true;
    seen = new Map();
    const rows = visibleRows();
    for (const onRows of [...clients.values()]) onRows(rows, same);
    seen = null;
  });
}

// rowOfLine は、見えている範囲に関わらず、行 line を含むまとまりの位置を返す（FR-160, FR-162。4.171.0）。形は rows の 1 つと同じ。
//
//  1. その行そのものが目印を持つなら（原文の中の行も）、見えていればそれを、**見えなければ null を返す**（閉じた折りたたみ・隠した
//     Front Matter・開いている編集欄）。1 つの行に 2 つ以上あれば、いちばん内側（innermost と同じ）
//  2. 目印の無い行（空行・段落の 2 行目以降・注釈の行・描いた図の中の行など）なら、**その前で最も近い、見えている目印**。無ければ、
//     見えている最初の目印。1 つも無ければ null
//
// 2 で見えないものを飛ばすのは、閉じた折りたたみのすぐ後ろの空行を指すものまで消さないため。
export function rowOfLine(line) {
  const last = indexAtOrBefore(marks, line);
  const owners = [];
  for (let i = last; i >= 0 && marks[i].line === line; i -= 1) owners.push(marks[i]);
  const holder = holders[indexAtOrBefore(holders, line)];
  if (holder && holder.line !== line && line < holder.line + holder.count) owners.push(holder);

  let hidden = false;
  for (const owner of owners) {
    if (!isVisible(owner)) {
      hidden = true;
      continue;
    }
    const box = boxOfLine(owner, line);
    if (box) return rowFrom(box, line, owner.target);
  }
  if (hidden) return null;

  for (let i = last; i >= 0; i -= 1) {
    const found = nearestIn(marks[i], line);
    if (found) return found;
  }
  for (const entry of marks) {
    const found = nearestIn(entry, entry.line);
    if (found) return found;
  }
  return null;
}

// elementOfLine は、行 line そのものが持つ目印の要素を返す（見えているかは問わない）。無ければ null（FR-164。4.186.0）。
export function elementOfLine(line) {
  const entry = marks[indexAtOrBefore(marks, line)];
  const holder = holders[indexAtOrBefore(holders, line)];
  if (entry && entry.line === line) return entry.target;
  return holder && line < holder.line + holder.count ? holder.target : null;
}

// isShownInBody は、本文の要素が見えているか（IMP-267 の「見えているか」）。**大きさや offsetParent で見分けない**——W1 は閉じた
// <details> の中の要素も大きさと位置を返す（BUG-004 と同じ教訓）。checkVisibility が偽のもの（hidden と display: none の中）、
// 閉じた <details> の中（その <summary> の中を除く）、開いている編集欄のブロック（コードブロックの器・セルを編集している表）を除く。
export function isShownInBody(element) {
  const known = seen ? seen.get(element) : undefined;
  if (known !== undefined) return known;
  const shown = computeShown(element);
  if (seen) seen.set(element, shown);
  return shown;
}

function computeShown(element) {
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

// listen は、本文の大きさの変化（図・画像・折りたたみ・幅・倍率）とスクロールを受ける（初めの 1 回だけ）。大きさが変わらずに中が
// 動くもの（並べ替え・テーマ・Front Matter・編集欄）は、それぞれが requestLineNumbers を呼ぶ（IMP-267）。**スクロールで求め直すのは、
// 範囲からはみ出す原文が範囲にかかっている間だけ**（4.125.0）——器は範囲に入ったままで IntersectionObserver が知らせない。
function listen(root) {
  if (listening) return;
  listening = true;
  new ResizeObserver(() => requestRows()).observe(root);
  $("viewer").addEventListener("scroll", () => {
    if (followScroll) requestRows(true);
  }, { passive: true });
}

// collect は鍵の合う目印を集めて見張る。**生 HTML のブロックの前の目印は、すぐ後ろの要素を見張る**（IMP-267）。
function collect(root) {
  watcher = new IntersectionObserver(onIntersect, { root: $("viewer"), rootMargin: "100% 0px" });
  for (const mark of root.querySelectorAll("[data-line]")) {
    const line = lineOf(mark);
    if (line === 0) continue;
    const target = isLineMark(mark) ? markTarget(mark) : mark;
    if (!target || items.has(target)) continue;
    items.set(target, mark);
    const count = isHolder(mark) ? Math.max(1, countLines(mark)) : 1;
    marks.push({ line, count, mark, target });
    watcher.observe(target);
  }
  // 脚注は末尾へ移り、並べ替えた表は行の順が変わるので、行の順に並べ直す（同じ行は文書の順のまま）
  marks.sort((a, b) => a.line - b.line);
  holders = marks.filter((entry) => isHolder(entry.mark));
}

// countLines は器の原文の行数を返す。**図は data-source から数える**——描いた図は、原文の要素を持たない（コメントペインや行番号を後から
// 出すと、集めるのは描き終えた後になる。FR-160）。
function countLines(mark) {
  const source = ownSource(mark);
  return source === null ? mark.querySelectorAll("pre span.line").length : (source.match(/[^\n]*\n|[^\n]+$/g) || []).length;
}

function onIntersect(entries) {
  for (const entry of entries) {
    if (entry.isIntersecting) inRange.add(entry.target);
    else inRange.delete(entry.target);
  }
  // 本文の組みが変わって出入りしたときは、大きさの変化（listen）か、変えた側からも頼まれている
  requestRows(true);
}

// markTarget は生 HTML のブロックの前の目印（span.line-mark）の、位置を測る要素を返す（IMP-267 の表）。
//
// 後ろの最初のノードを、ほかの目印と空白だけの文字と、表のボタンの器（tablebutton.js）を飛ばして探す（生 HTML の表の中の目印は、ブラウザの HTML パーサで
// <table> の前へ移されうる。IMP-129）。要素で、それ自身が鍵の合う目印を持てば出さない（その要素の番号を使う）。
// 文字なら目印そのものの位置。何も無ければ出さない。**画面の側が生の <pre> を包んだ器（wrapRawCode と wrapListPre）なら、中の <pre> で測る**——
// 器の上端で測ると、番号とコメントの●が、コードの 1 行目より上の余白の分だけ上に出る（BUG-192）。
function markTarget(mark) {
  let node = mark.nextSibling;
  while (node && (isLineMark(node) || isBlankText(node) || isTableActions(node))) node = node.nextSibling;
  if (!node) return null;
  if (node.nodeType === Node.TEXT_NODE) return mark;
  if (node.nodeType !== Node.ELEMENT_NODE) return null;
  if (lineOf(node) > 0) return null;
  return node.matches(".raw-code, .raw-pre") ? node.querySelector(":scope > pre") || node : node;
}

function isLineMark(node) {
  return node.nodeType === Node.ELEMENT_NODE && node.classList.contains("line-mark");
}

function isTableActions(node) {
  return node.nodeType === Node.ELEMENT_NODE && node.classList.contains("table-actions");
}

function isBlankText(node) {
  return node.nodeType === Node.TEXT_NODE && node.data.trim() === "";
}

function isHolder(mark) {
  return mark.classList.contains("code-block") || mark.classList.contains("front-matter");
}

function isVisible({ mark, target }) {
  return mark.isConnected && isShownInBody(mark) && (target === mark || isShownInBody(target));
}

// visibleRows は、見えている範囲の行の位置 [{ line, top, height, atTop, element }] を、1 つの行に 1 つずつ返す。座標は #viewer の内容。
// atTop が真なら、行の中央ではなく上端にそろえる（描いた図と数式。height は 0）。
function visibleRows() {
  const viewer = $("viewer");
  const rect = viewer.getBoundingClientRect();
  const range = { top: rect.top - viewer.clientHeight, bottom: rect.bottom + viewer.clientHeight };
  const origin = originOf(viewer);

  const rows = [];
  followScroll = false;
  for (const target of inRange) {
    const mark = items.get(target);
    if (!mark || !isVisible({ mark, target })) continue;
    const line = lineOf(mark);
    const source = isHolder(mark) ? sourceLines(mark) : null;
    const found = source ? codeRows(source, line, range) : [{ line, box: headOf(mark, target) }];
    for (const { line: at, box } of found) if (box) rows.push(rowFrom(box, at, target, origin));
  }
  return innermost(rows);
}

// innermost は、1 つの行に 2 つ以上の位置があれば、いちばん内側のブロック（文書の順で最も後ろ）のものだけを残す（UI-056。BUG-201）。
// 見出しや表から始まる項目では、項目と中のブロックの 1 行目の高さが違い、両方を出すと同じ番号が重なる。**高さでは選ばない**——
// 水平線から始まる項目は、内側のほうが上にある。
function innermost(rows) {
  const kept = new Map();
  for (const row of rows) {
    const other = kept.get(row.line);
    if (!other || other.element.compareDocumentPosition(row.element) & Node.DOCUMENT_POSITION_FOLLOWING) kept.set(row.line, row);
  }
  return [...kept.values()];
}

// originOf は #viewer の内容の座標の原点（画面の座標の y）を返す。
function originOf(viewer) {
  return viewer.getBoundingClientRect().top + viewer.clientTop - viewer.scrollTop;
}

function rowFrom(box, line, element, origin = originOf($("viewer"))) {
  return { line, top: box.top - origin, height: box.height, atTop: box.atTop === true, element };
}

// boxOfLine は、行 line を持つ目印の中の、その行の位置を返す。描いた図・表で見せている Front Matter の中の行は null。
function boxOfLine({ line: first, mark, target }, line) {
  const source = isHolder(mark) ? sourceLines(mark) : null;
  if (source) return line - first < source.length ? rectOf(source[line - first]) : null;
  return line === first ? headOf(mark, target) : null;
}

// nearestIn は、entry が見えていれば、line までの行のうち最も後ろの行の位置を返す。
function nearestIn(entry, line) {
  if (!isVisible(entry)) return null;
  const source = isHolder(entry.mark) ? sourceLines(entry.mark) : null;
  const at = source ? entry.line + Math.min(source.length - 1, Math.max(0, line - entry.line)) : entry.line;
  const box = boxOfLine(entry, at);
  return box ? rowFrom(box, at, entry.target) : null;
}

// headOf は目印の先頭の行の位置（画面の座標の { top, height }。出さなければ null）を返す（IMP-267 の表）。
function headOf(mark, target) {
  if (!isLineMark(mark)) return ownHead(mark);

  // 生 HTML のブロックの前の目印。後ろが文字なら目印そのものの位置
  if (target === mark) return rectOf(mark);
  // 後ろの要素の先頭が、自分の目印を持つブロック（div で包んだ見出し・コードなど）かコードなら、そのブロックの先頭（同じ高さに
  // なり、小さいほう＝生 HTML の行が出る。UI-056。4.125.0。要素の 1 行目で測ると 2 つの番号が重なった）
  const inner = leadingBlock(target);
  const box = inner ? ownHead(inner) : null;
  if (box) return box;
  // それ以外は要素の先頭の行。表は最初のセル
  return firstLine(target.tagName === "TABLE" ? target.querySelector("tr > :is(th, td)") || target : target);
}

// ownHead は自分の目印を持つ要素の先頭の位置を返す。原文は 1 行目、描いた図と数式（と、それから始まる項目）は上端、水平線は中央、thead と tr は最初のセル、
// それ以外は要素の先頭の行。**Front Matter の表の状態は表の行（tr の目印）が出すので、器は出さない。**
function ownHead(element) {
  const source = isHolder(element) ? sourceLines(element) : null;
  if (source) return rectOf(source[0]);
  if (element.classList.contains("front-matter")) return null;
  if (element.classList.contains("code-block") && !["mermaid", "plantuml", "wavedrom"].some((kind) => isOwnRef(element, kind))) return null;
  if (element.matches(".code-block, .math-block:not([data-as-text])")) { // 文字で出している数式（IMP-269）は、段落と同じ
    return { top: element.getBoundingClientRect().top, height: 0, atTop: true };
  }
  if (element.tagName === "HR") return rectOf(element);
  // 描いた図か数式から始まる項目は、その上端。項目の行（囲いの行）と中身の 1 行目の番号が同じ高さになり、小さいほうだけが出る（BUG-211）
  if (element.tagName === "LI") {
    const inner = leadingBlock(element);
    const head = inner ? ownHead(inner) : null;
    if (head && head.atTop) return head;
  }
  let box = element;
  if (element.tagName === "THEAD") box = element.querySelector("tr > :is(th, td)") || element;
  else if (element.tagName === "TR") box = element.querySelector(":scope > :is(th, td)") || element;
  return firstLine(box);
}

// leadingBlock は要素の先頭にある、自分の目印（鍵の合う data-line）を持つ見えている子孫か、コード（生 HTML の <pre lang> の器と、
// 生の <pre>。要素そのものも含む）を返す。無ければ null。**コードの器は自分の行の目印を持たない**ので、器や包みの上端で測ると、番号と
// コメントの●が、余白の分だけ 1 行目より上に出る（BUG-210）。画面の側が生の <pre> を包んだ器（.raw-code・.raw-pre）は、中の <pre> まで進む。
// 最初の子を、空白だけの文字とほかの span.line-mark を飛ばしてたどり、先頭が文字ならやめる（1 行目はその文字の行）。
function leadingBlock(element) {
  for (let node = element; ;) {
    if (node.matches(".code-block:not(.raw-code), pre")) return isShownInBody(node) ? node : null;
    let child = node.firstChild;
    while (child && (isLineMark(child) || isBlankText(child))) child = child.nextSibling;
    if (!child || child.nodeType !== Node.ELEMENT_NODE) return null;
    if (lineOf(child) > 0) return isShownInBody(child) ? child : null;
    node = child;
  }
}

// sourceLines は器（コードブロック・図・Front Matter）の、見えている原文の行（pre の span.line）を返す。見えていなければ null。
function sourceLines(element) {
  for (const pre of element.querySelectorAll("pre")) {
    if (!isShownInBody(pre)) continue;
    const lines = pre.querySelectorAll("span.line");
    if (lines.length > 0) return lines;
  }
  return null;
}

// codeRows は原文の行のうち、範囲に入る行の位置を返す。i 番目は「器の行 ＋ i」。行は上から順に並ぶので、範囲の端は
// 二分探索で求める（IMP-267）。**原文が範囲からはみ出していれば、スクロールでも求め直す**（followScroll。4.125.0）。
function codeRows(lines, first, range) {
  const head = lines[0].getBoundingClientRect();
  const tail = lines[lines.length - 1].getBoundingClientRect();
  if (head.top < range.top || tail.bottom > range.bottom) followScroll = true;

  let lo = 0; // 下端が範囲の上端より下にある、最初の行
  let hi = lines.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (lines[mid].getBoundingClientRect().bottom < range.top) lo = mid + 1;
    else hi = mid;
  }

  const found = [];
  for (let i = lo; i < lines.length; i += 1) {
    const box = rectOf(lines[i]);
    if (box.top > range.bottom) break;
    found.push({ line: first + i, box });
  }
  return found;
}

function rectOf(element) {
  const rect = element.getBoundingClientRect();
  return { top: rect.top, height: rect.height };
}

// firstLine は要素の先頭の行箱（画面の座標）を返す。上端 ＋ 上の枠と余白から、行の高さ
// （line-height が normal なら文字の大きさの 1.2 倍。IMP-267）。
function firstLine(element) {
  const style = getComputedStyle(element);
  const size = parseFloat(style.fontSize) || 16;
  const height = style.lineHeight === "normal" ? size * 1.2 : parseFloat(style.lineHeight) || size * 1.2;
  const inset = (parseFloat(style.borderTopWidth) || 0) + (parseFloat(style.paddingTop) || 0);
  return { top: element.getBoundingClientRect().top + inset, height };
}

// indexAtOrBefore は、行の順の list の中で、行が line 以下の最後のものの位置を返す。無ければ -1。
function indexAtOrBefore(list, line) {
  let lo = 0;
  let hi = list.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (list[mid].line <= line) lo = mid + 1;
    else hi = mid;
  }
  return lo - 1;
}
