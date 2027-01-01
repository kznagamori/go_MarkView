// commentplace.js — コメントの位置を求める時機と、画面の高さ（IMP-280 の「位置を求め直す契機」, IMP-281。FR-160。4.169.0）。
//
// 索引（commentpos.js の buildIndex）と、見えている行（linerows.js）を持ち、本文が変わったら求め直す。**本文の変化は、ここで自分で
// 見張る**——数式と図の描き終わり・検索の印・修飾・Front Matter・GitHub view・並べ替えは、どれも #markdown の中の変化である。
// それぞれの所から頼ませると、1 か所の頼み忘れで、数式をまたぐコメントが「見つからない」のまま残る（気づきにくい形で壊れる）。
//
// 自前のモジュールのうち state.js・util.js・linerows.js・commentpos.js・commentdots.js・linkring.js だけを import する（IMP-200）。

import { DOT_SIZE } from "./commentdots.js";
import { buildIndex, locateAll } from "./commentpos.js";
import { elementOfLine, isShownInBody, requestRows, rowOfLine, unwatchLines, watchLines } from "./linerows.js";
import { isRingOnly } from "./linkring.js";
import { state } from "./state.js";
import { $ } from "./util.js";

const CLIENT = "comments"; // linerows.js に登録する名前

// 索引を作るのに SLOW_MS より長くかかる文書では、本文の変化が SETTLE_MS 落ち着いてから作り直す。1 MB の文書では 1 回に W1 で約 40 ms・
// L1 で約 85 ms かかり、検索の 1 文字ごとに作ると入力が遅れる（NFR-012）
const SLOW_MS = 8;
const SETTLE_MS = 200;

let on = null; // { refresh(), relocated(index) }（comments.js）。見張っていなければ null
let observer = null;
let index = null;
let stale = false; // 索引を作った後に、本文の文字が変わった
let cost = 0; // 前に索引を作るのにかかった ms
let timer = 0;
let found = []; // locateAll の結果（state.comments と同じ並び）
let rows = []; // 見えている行
const spots = new Map(); // spotOf で求めた位置の控え（places の 1 つ → { y, line } か null）
let placedAt = 0; // 最後に置き直したときの、本文のスクロール位置

// startPlaces は本文の見張りを始める。given: refresh(scrolled) は●とハイライトなどを置き直す（scrolled は linerows.js の onRows と同じ）。relocated(index) は、位置を求め直したとき。
//
// **セルとコードブロックの編集欄が開いている間も、作り直してよい**——元の中身は隠れて残っており、索引は隠れているかを見ず、編集欄の
// 部品を入れないので、同じ文字になる。作り直さずにいると、検索の印で替わった文字のノードを指したまま、選んだ範囲と比べて例外になる
export function startPlaces(root, given) {
  on = given;
  stale = true;
  observer = new MutationObserver((records) => {
    if (isRingOnly(records)) return; // 図の中のリンクの枠（IMP-296）。文字は変わらない
    stale = true;
    if (cost > SLOW_MS) settleLater();
    requestRows();
  });
  observer.observe(root, { childList: true, characterData: true, subtree: true, attributes: true, attributeFilter: ["hidden"] });
  watchLines(root, { name: CLIENT, onRows });
  $("viewer").addEventListener("scroll", onScroll, { passive: true });
}

export function stopPlaces() {
  unwatchLines(CLIENT);
  $("viewer").removeEventListener("scroll", onScroll);
  if (observer) observer.disconnect();
  clearTimeout(timer);
  on = null;
  observer = null;
  index = null;
  found = [];
  rows = [];
}

// onScroll は、前に置き直した所から半画面動いたら、置き直しを頼む。●は上下 1 画面までしか置いていない。目印の出入りの知らせだけでは、
// 背の高い生 HTML のブロック（目印は先頭の 1 つだけ）の途中で届かない。
function onScroll() {
  const viewer = $("viewer");
  if (Math.abs(viewer.scrollTop - placedAt) > viewer.clientHeight / 2) requestRows(true);
}

function onRows(given, scrolled) {
  rows = given;
  placedAt = $("viewer").scrollTop;
  if (stale && (index === null || cost <= SLOW_MS)) locate();
  on.refresh(scrolled);
}

// settleLater は、本文の変化が落ち着いてから求め直す。それまでは前の結果を使う（高さは、前の結果の範囲から測り直す）。
function settleLater() {
  clearTimeout(timer);
  timer = setTimeout(() => {
    if (!on || !stale || $("app").classList.contains("is-table-expanded")) return; // 表が戻れば、また知らせが届く（IMP-259）
    locate();
    on.refresh();
  }, SETTLE_MS);
}

// locate は索引を作り直して、位置を求め直す。
function locate() {
  const begin = performance.now();
  observer.takeRecords();
  stale = false;
  index = buildIndex($("markdown"));
  cost = performance.now() - begin;
  relocate();
}

// relocate は、いまの一覧（state.comments）の位置を求め直す。置き直しは、呼び出し側が続けて行う。
export function relocate() {
  if (index === null) return;
  found = locateAll(index, state.comments, state.doc.lineCount);
  spots.clear();
  on.relocated(index);
}

// currentIndex は、利用者の操作の時点の索引を返す（落ち着くのを待っている間なら、待たずに作る）。見張っていなければ null。
export function currentIndex() {
  if (!observer) return null;
  if (observer.takeRecords().length > 0) stale = true;
  if (stale || index === null) {
    locate();
    requestRows(); // 範囲を取り直したので、塗り直す
  }
  return index;
}

// places は、一覧の位置 { line, range, lost } の並びを返す。placeOf はその 1 つ（まだ求めていなければ undefined）。
export const places = () => found;
export const placeOf = (item) => found[item];

// shownLine は、一覧の item 番目を出している行の番号を返す。**控えた文字の無いもので、画面に無い行を指すものは、●が出ている行**（FR-160,
// FR-162）。元の文字が見つからないものは、書いてある番号のまま（正しい行が分からない）。
export function shownLine(item) {
  const at = found[item];
  return state.comments[item].kind === "" ? (rowOfLine(at.line) ?? at).line : at.line;
}

// spotOf は、位置 at（places の 1 つか、足している途中のもの）の { y, line } を返す。y は中央の高さ（#viewer の内容の座標）。
// **見えていなければ null**（閉じた折りたたみ・隠した Front Matter・開いている編集欄。FR-160）。文字を選んだものは、その文字の最初の
// 行。ほかは行の番号の高さで、画面に無い行を指すものは、その前の見えている行になる。
//
// known が真なら、前に求めた位置をそのまま返す（**スクロールだけの置き直し**。y は内容の座標で、スクロールでは変わらない。数百個を
// 毎フレーム測り直すと、1 MB の文書でスクロールが重くなる。NFR-012）。
export function spotOf(at, known = false) {
  if (!known || !spots.has(at)) spots.set(at, measure(at));
  return spots.get(at);
}

function measure(at) {
  if (!at.range) {
    const row = rowOfLine(at.line);
    return row ? { y: centerOf(row), line: row.line } : null;
  }
  const element = at.range.startContainer.parentElement;
  if (!element || !element.isConnected || !isShownInBody(element)) return null;
  const rect = [...at.range.getClientRects()].find((r) => r.height > 0);
  return rect ? { y: rect.top + rect.height / 2 - originTop(), line: at.line } : null;
}

// foldOf は、閉じた折りたたみの中にあって見えていない位置 at を、{ y, element } で返す（FR-164, IMP-282）。y は、折りたたみの見えている
// 見出し（<summary>）の下端の高さ（見出しそのものに付けたものより後。4.196.0）、element は、開くときに openAncestorDetails（util.js）へ渡す要素。**ほかの理由で見えないもの（隠した
// Front Matter）は null。**
export function foldOf(at) {
  const element = at.range ? at.range.startContainer.parentElement : elementOfLine(at.line);
  let closed = null; // いちばん外の、閉じた折りたたみ
  for (let fold = element && element.closest("#markdown details"); fold; fold = fold.parentElement.closest("#markdown details")) {
    if (!fold.open) closed = fold;
  }
  if (!closed || !isShownInBody(closed)) return null;
  const rect = (closed.querySelector(":scope > summary") ?? closed).getBoundingClientRect();
  return { y: rect.bottom - originTop(), element };
}

// compareInFold は、閉じた折りたたみの中の 2 つの位置を、文書の順で比べる（IMP-282。4.196.0）。**見えないものの高さは比べられない**ので、
// 要素の並びで決める。同じまとまりの中では、行、選んだ文字の始まりの順。
export function compareInFold(a, b) {
  const [x, y] = [a, b].map((at) => elementOfLine(at.line) ?? at.range.startContainer.parentElement);
  if (x !== y) return x.compareDocumentPosition(y) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1;
  if (a.line !== b.line) return a.line - b.line;
  return a.range && b.range ? a.range.compareBoundaryPoints(Range.START_TO_START, b.range) : 0;
}

// rowAt は、高さ y を押すと付く行を返す（FR-161）。**段落の 2 行目以降の高さなら、段落の最初の行**——y より上で始まる行のうち最も下の
// もので、まとまりがそこまで続いているもの。まとまりの間の余白なら、近いほう。高さの近さだけで選ぶと、折り返しの多い段落の途中で、
// 次の段落の行になる。
export function rowAt(y) {
  const sorted = [...rows].sort((a, b) => a.top - b.top || a.line - b.line);
  // 同じ高さ（1px 以内）に 2 つあれば、行番号の列と同じに、行の小さいほう（UI-056）
  const lowest = (from) => sorted.filter((row) => Math.abs(row.top - from.top) <= 1).reduce((x, row) => (row.line < x.line ? row : x));
  const below = sorted.find((row) => row.top > y);
  const next = below ? lowest(below) : null;
  const above = sorted.findLast((row) => row.top <= y);
  if (!above) return next;

  const row = lowest(above);
  const past = y - (row.element.getBoundingClientRect().bottom - originTop()); // まとまりの下端から、どれだけ下か
  return next && past > 0 && next.top - y < past ? next : row;
}

// centerOf は行の中央の高さを返す。描いた図と数式（atTop）は、●の上端を行の上端にそろえる。
export function centerOf(row) {
  return row.atTop ? row.top + DOT_SIZE / 2 : row.top + row.height / 2;
}

// originTop は、#viewer の内容の座標の原点（画面の座標の y）を返す。
export function originTop() {
  const viewer = $("viewer");
  return viewer.getBoundingClientRect().top + viewer.clientTop - viewer.scrollTop;
}
