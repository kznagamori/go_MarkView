// linerows.js — 行の目印の見張りと、見えている行の位置（IMP-267。FR-028, FR-160。4.169.0 で linenumbers.js から分けた）。
//
// 行番号の列（linenumbers.js）とコメントペイン（comments.js）が使う。**行を数えるのは Go である**（IMP-129。AR-031）。ここは Go が
// 付けた目印（data-line="<鍵>:<行>"）の位置を求めるだけで、原文の行を数えない。**目印の値は読まない**——鍵の照合と行の読み取りは
// refs.js の lineOf だけが行う（IMP-260。生 HTML で書いた data-line で偽の行を作らせない。NFR-030）。
//
// **見えている範囲（と上下に 1 画面ずつ）の目印だけを測る**（NFR-012）。全件を測ると、目印が 9,000 個の文書で実機の Linux が 1 回
// あたり約 2 秒止まった（実現性検討の試作）。見張りは IntersectionObserver、測るのは requestAnimationFrame の 1 フレームに 1 回。
//
// 目印の先頭の行の位置（どの要素のどの高さで測るか）は linehead.js が決める（4.295.0 で分けた）。
//
// **自前のモジュールのうち linehead.js・refs.js・util.js だけを import する**（IMP-200）。

import { headOf, isHolder, isLineMark, isShownInBody, markTarget, rectOf, rememberShown, sourceLines } from "./linehead.js";
import { lineOf, ownSource } from "./refs.js";
import { $ } from "./util.js";

export { isShownInBody };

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
    rememberShown(() => {
      const rows = visibleRows();
      for (const onRows of [...clients.values()]) onRows(rows, same);
    });
  });
}

// rowOfLine は、見えている範囲に関わらず、行 line を含むまとまりの位置を返す（FR-160, FR-162。4.171.0）。形は rows の 1 つと同じ。
//
//  1. その行そのものが目印を持つなら（原文の中の行も）、見えていればそれを、**見えなければ null を返す**（閉じた折りたたみ・隠した
//     Front Matter・開いている編集欄）。1 つの行に 2 つ以上あれば、いちばん内側（innermost と同じ）
//  2. 目印の無い行（空行・段落の 2 行目以降・注釈の行・描いた図の中の行など）なら、**その前で最も近い、見えている目印**。無ければ、
//     見えている最初の目印。1 つも無ければ null
//
// 2 で見えないものを飛ばすのは、閉じた折りたたみのすぐ後ろの空行を指すものまで消さないため。**見つけた目印が、後ろのコードのために番号を
// 出さないもの（headOf の codeLine）なら、行もコードの 1 行目になる**（●の出る所と、書く行番号をそろえる。FR-162。BUG-231）。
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
    if (box) return rowFrom(box, box.codeLine || line, owner.target);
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
    for (const { line: at, box } of found) if (box && !box.codeLine) rows.push(rowFrom(box, at, target, origin));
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
  return box ? rowFrom(box, box.codeLine || at, entry.target) : null;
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
