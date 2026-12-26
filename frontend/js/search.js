// search.js — 文書内検索（FR-080, UI-080, IMP-241, DSP-160, DSP-161）。
//
// 検索語をディスクへ書かない（NFR-042）。state に持つだけで、UpdateConfig
// にも含めない（IMP-303 の ConfigDTO に検索の項目はない）。
//
// **ハイライトはテキストノードの分割だけで行う**（IMP-241）。要素の入れ子を
// 変更すると、本文の見た目とアンカーの位置が壊れる。解除は分割を元へ戻す
// 形で必ず行い、解除できないハイライト実装を採らない。

import { S } from "./strings.js";
import { state } from "./state.js";
import { syncActive } from "./outline.js";
import { flushZoom } from "./zoom.js";
import { $, clear, icon, openAncestorDetails } from "./util.js";

const HIT = "search-hit";
const CURRENT = "search-hit-current";

// 走査から外す領域（IMP-241）。
//
//   svg     … Mermaid と PlantUML の描画結果。HTML の <mark> を差し込むと図が壊れる。**PlantUML の図は文字を多く含む**ため、
//             外し忘れると図の中の語が大量にヒットする（IMP-241）
//   .katex  … KaTeX の描画結果。MathML と HTML に同じ文字が二重に入っており、包むと数式が崩れるうえヒット数も倍になる
//
// どちらもフロントエンドが後から描いたもので、原文は data-source と TeX ソースとして別に残っている。
//
//   p.no-diagrams … 図のファイルの No diagrams found.（IMP-220 の 1a。4.75.0）。UI の文言であり、文書の文字ではない
//   .edit-actions … 編集欄の Save / Cancel（IMP-262, IMP-264）。同じく UI の文言（4.75.0）
//   .plantuml-error / .mermaid-error / .wavedrom-error / p.front-matter-error … 描けなかった図の理由とエラー内容（4.81.0。
//                   WaveDrom は 4.131.0）と、Front Matter を読めない理由の行（IMP-268。4.116.0）。どれも UI の文言
//   div.front-matter-alias … GitHub view の、別名を使った YAML の理由の行（IMP-268。4.160.0）。同じく UI の文言
//   [hidden] … hidden の中（4.116.0。それまでは .is-code-editing [hidden]）。隠した Front Matter の表と原文（FR-029）と、
//              編集欄で隠した元の中身。数えると、移っても見えないヒットが件数に残る（BUG-004 と同じ形）
const EXCLUDED = "svg, .katex, script, style, p.no-diagrams, .edit-actions, .plantuml-error, .mermaid-error, .wavedrom-error, p.front-matter-error, div.front-matter-alias, [hidden]";

// initSearch は検索バーを組み立てて配線する（IMP-211）。
//
// 文言は strings.js から採る（IMP-290）。textContent と setAttribute で
// 入れ、innerHTML を使わない（IMP-220）。
//
// **他のモジュールへの依存を受け取らない。** 検索は本文の DOM だけで
// 完結しており、Go 側へも通知しない（検索語を保存しない。NFR-042）。
export function initSearch() {
  const bar = $("searchbar");
  clear(bar);

  bar.appendChild(icon("icon-search", "icon search-icon"));
  bar.appendChild(createInput());
  bar.appendChild(createCount());
  bar.appendChild(createButton("search-prev", "icon-chevron-up", S.searchPrevious, () => jump(-1)));
  bar.appendChild(createButton("search-next", "icon-chevron-down", S.searchNext, () => jump(1)));
  bar.appendChild(createButton("search-close", "icon-close", S.searchClose, closeSearch));
}

// openSearch は検索バーを開く（FR-080, UI-080）。
//
// **本文を表示している状態でのみ開く**（DSP-301）。状態画面を表示中は
// 何も起きない。走査対象そのものが存在しないためである。
//
// 何もしなかった場合は false を返す（IMP-244）。
export function openSearch() {
  if (!$("state-screen").hidden) return false;

  const input = $("search-input");

  // 本文が選択されていればそれを初期値にする（UI-080）。
  if (!state.search.open) {
    const selected = selectionText();
    if (selected) input.value = selected;
  }

  state.search.open = true;
  $("searchbar").hidden = false;

  input.focus();
  input.select();

  find(input.value);
}

// closeSearch は検索を終了する（FR-080, UI-080, IMP-241）。
//
// 文書の切り替えと再描画からも呼ぶ。**ハイライトを必ず解除する。**
export function closeSearch() {
  const input = $("search-input");
  if (!input) return false; // initSearch より前に呼ばれた場合

  clearHighlights();

  state.search.open = false;
  state.search.query = "";
  state.search.hits = [];
  state.search.index = -1;

  input.value = "";
  updateCount();

  // フォーカスが検索欄にあるときだけ本文へ戻す（UI-080）。ツリーから
  // 開いた場合などにフォーカスを奪わない。
  if (document.activeElement === input) $("viewer").focus();

  $("searchbar").hidden = true;
}

// find は検索語を適用する（FR-080）。入力のたびに呼ばれる。
export function find(query) {
  clearHighlights();

  state.search.query = query;
  state.search.hits = [];
  state.search.index = -1;

  // **正規表現を組み立てない**（IMP-241）。メタ文字を含む入力をそのまま
  // 扱えるうえ、エスケープ漏れの余地が残らない。
  const needle = query.toLowerCase();

  if (needle) {
    for (const node of textNodes($("markdown"))) {
      for (const mark of wrap(node, needle)) state.search.hits.push(mark);
    }
  }

  updateCount();

  // 画面に見えている位置から探し始める。先頭へ戻すと、入力を 1 文字足す
  // たびに文書の冒頭へ引き戻される。
  if (state.search.hits.length > 0) select(firstFromViewport());
}

// jump は次・前のヒットへ移動する（FR-080）。delta は +1 / -1。
//
// 端では反対側へ回り込む。ヒットが 1 件でも操作が空振りしない。
export function jump(delta) {
  // 検索を開いていないときの Enter はここへ来る。false を返して
  // 既定の動作（フォーカス中のボタンの実行。UI-021）を妨げない。
  if (!state.search.open || state.search.hits.length === 0) return false;

  select(state.search.index + delta);
  return true;
}

// isSearchOpen は検索バーが開いているかを返す。
export function isSearchOpen() {
  return state.search.open;
}

// syncHits は、図か数式を 1 つ描き終えたときに、検索の状態を実際の DOM へ合わせる
// （FR-080, IMP-241。[BUG-017](../../docs/bugs/2026-09-18-bug-017-search-hits-before-rendering.md)）。
//
// **描画は原文の要素を置き換える。** Mermaid と PlantUML は `<pre>` を図の器へ、KaTeX は
// 数式の要素の中身を描画結果へ置き換えるため、**描く前に包んだ `<mark>` は DOM から外れる。**
// 外れたものを件数から除き、**描けずに原文へ戻ったブロック**の中は探し直して、見えている文字にハイライトを付け直す。
// （Mermaid と PlantUML は描き終えるまで原文を残し、描けなければそのまま出す。描き直し（テーマの切り替え）は図を新しい
// `<pre>` へ戻す。PlantUML は v1.2.0-rc.1 まで、描き始めに原文を外し、描けなければ新しい `<pre>` を作っていた。BUG-030）
//
// **画面は動かさない。** 読んでいる途中に描画が終わっただけでスクロールしてはならない
// （移動は利用者の操作＝`jump` でだけ行う）。**現在位置が外れていたら、文書の順でその後ろに
// 残っている最初のヒットへ移す**（利用者の判断。2026-09-18）。末尾だったときは先頭へ回る。
//
// **編集欄の開閉と確定でも呼ぶ**（IMP-264, IMP-262）。**走査から外れたヒット（隠した中身の中）も落とし**、探し直す前に
// そのブロックに残る古い <mark> を解く（解かずに探すと二重に包む）。**件数が 0 でも戻らない**（0 件になった中身が戻る）。
// root は描き終えたブロック（省略時は本文の全体）。
export function syncHits(root) {
  const { open, query, hits, index } = state.search;
  if (!open || !query) return;

  const current = index >= 0 ? hits[index] : null;
  const dropped = Boolean(current) && gone(current);

  // 1. DOM から外れたヒットを落とす。現在位置が外れていたら、その後ろで生きている最初のものを覚える。
  const kept = [];
  let next = null;
  hits.forEach((mark, at) => {
    if (gone(mark)) return;

    kept.push(mark);
    if (next === null && dropped && at > index) next = mark;
  });

  // 2. 原文へ戻ったブロックの中を探し直す。**そのブロックのヒットが 1 つでも残っていれば触らない**
  //    ——描けなかった Mermaid のように原文がそのまま残る場合は、二重に包むことになる。
  const area = root && root.isConnected ? root : null;
  const added = [];
  if (area && !kept.some((mark) => area.contains(mark))) {
    clearHighlights(area);
    for (const node of textNodes(area)) {
      for (const mark of wrap(node, query.toLowerCase())) added.push(mark);
    }
  }

  const merged = added.length === 0 ? kept : kept.concat(added).sort(inDocumentOrder);
  if (merged.length === hits.length && added.length === 0) return;

  const target = (dropped ? next : current) ?? merged[0] ?? null;
  for (const mark of merged) mark.classList.toggle(CURRENT, mark === target);

  state.search.hits = merged;
  state.search.index = target ? merged.indexOf(target) : -1;

  updateCount();
}

// gone は、ヒットが DOM から外れたか、走査から外れた（隠した元の中身の中など）かを返す（IMP-241）。
function gone(mark) {
  return !mark.isConnected || Boolean(mark.parentElement && mark.parentElement.closest(EXCLUDED));
}

// inDocumentOrder は 2 つの要素を文書の順に並べる比較関数（IMP-241）。
function inDocumentOrder(a, b) {
  return a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1;
}

// select は現在位置を移す（IMP-241, DSP-161）。
//
// **クラスの付け替えだけで済ませる。** ハイライトを作り直すと、文書が
// 大きいほど入力の反応が鈍る。
function select(index) {
  const hits = state.search.hits;

  const previous = hits[state.search.index];
  if (previous) previous.classList.remove(CURRENT);

  const count = hits.length;
  const wrapped = ((index % count) + count) % count;

  state.search.index = wrapped;
  hits[wrapped].classList.add(CURRENT);

  // **移動の前に、移動先が見える状態を作る**（MD-026, IMP-241）。
  openAncestorDetails(hits[wrapped]);
  flushZoom(); // 反映を待っている倍率があれば、先に済ませる（IMP-242）

  // **スムーススクロールを使わない**（FR-041 と同じ理由）。
  hits[wrapped].scrollIntoView({ block: "center" });
  syncActive();

  updateCount();
}

// updateCount は件数表示を更新する（UI-080, DSP-160）。
function updateCount() {
  const element = $("search-count");
  const { query, hits, index } = state.search;

  element.dataset.empty = String(Boolean(query) && hits.length === 0);

  if (!query) {
    element.textContent = "";
    return;
  }

  element.textContent = hits.length === 0 ? S.searchNoResults : S.searchCount(index + 1, hits.length);
}

// textNodes は走査対象のテキストノードを集める（IMP-241）。
//
// **先にすべて集めてから包む。** 包む処理はテキストノードを分割するため、
// 走査しながら変更すると同じ箇所を二重に処理する。
function textNodes(root) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
    acceptNode(node) {
      if (!node.nodeValue) return NodeFilter.FILTER_REJECT;

      const parent = node.parentElement;
      if (!parent || parent.closest(EXCLUDED)) return NodeFilter.FILTER_REJECT;

      return NodeFilter.FILTER_ACCEPT;
    },
  });

  const nodes = [];
  for (let node = walker.nextNode(); node; node = walker.nextNode()) nodes.push(node);

  return nodes;
}

// wrap は 1 つのテキストノード内の一致箇所を <mark> で包む（IMP-241）。
//
// splitText で切り出したテキストノードをそのまま <mark> の中へ移す。
// 新しいテキストを作らないため、原文の文字がここで変わることはない。
function wrap(node, needle) {
  const lower = node.nodeValue.toLowerCase();
  const marks = [];

  let current = node; // まだ調べていない残りのテキストノード
  let consumed = 0; // current が元のテキストの何文字目から始まるか
  let from = 0;

  for (;;) {
    const at = lower.indexOf(needle, from);
    if (at < 0) break;

    // 一致部分を単独のテキストノードとして切り出す。
    const hit = current.splitText(at - consumed);
    const rest = hit.splitText(needle.length);

    const mark = document.createElement("mark");
    mark.className = HIT;
    hit.replaceWith(mark);
    mark.appendChild(hit);

    marks.push(mark);

    current = rest;
    consumed = at + needle.length;
    from = consumed;
  }

  return marks;
}

// clearHighlights は root（省略時は本文の全体）の中の包んだ <mark> を解いて元へ戻す（IMP-241）。
function clearHighlights(root = $("markdown")) {
  const parents = new Set();

  for (const mark of root.querySelectorAll(`mark.${HIT}`)) {
    const parent = mark.parentNode;

    while (mark.firstChild) parent.insertBefore(mark.firstChild, mark);
    parent.removeChild(mark);
    parents.add(parent);
  }

  // **分割したテキストノードを 1 つへ結合し直す。** これを省くと、次の
  // 検索で分割の境界をまたぐ語が見つからなくなる。
  for (const parent of parents) parent.normalize();
}

// firstFromViewport は本文ペインの上端以降にある最初のヒットを返す。
function firstFromViewport() {
  const top = $("viewer").getBoundingClientRect().top;
  const index = state.search.hits.findIndex((mark) => mark.getBoundingClientRect().bottom >= top);

  return index < 0 ? 0 : index;
}

// selectionText は本文中の選択文字列を返す（UI-080）。
function selectionText() {
  const selection = window.getSelection();
  if (!selection || selection.isCollapsed) return "";
  if (!$("markdown").contains(selection.anchorNode)) return "";

  const text = selection.toString().trim();

  // 行をまたぐ選択は初期値にしない。走査は 1 つのテキストノードの中で
  // 行うため、必ず 0 件になる。
  return text.includes("\n") ? "" : text;
}

function createInput() {
  const input = document.createElement("input");
  input.id = "search-input";
  input.className = "search-input";
  input.type = "text";
  input.spellcheck = false;
  input.autocomplete = "off";
  input.placeholder = S.searchPlaceholder;
  input.setAttribute("aria-label", S.searchPlaceholder);

  input.addEventListener("input", () => find(input.value));

  return input;
}

function createCount() {
  const element = document.createElement("span");
  element.id = "search-count";
  element.className = "search-count";
  // 件数が変わったことを支援技術へ伝える（UI-080）。
  element.setAttribute("aria-live", "polite");

  return element;
}

function createButton(id, symbol, label, handler) {
  const button = document.createElement("button");
  button.id = id;
  button.className = "search-btn";
  button.type = "button";
  button.title = label;
  button.setAttribute("aria-label", label);
  button.appendChild(icon(symbol));

  button.addEventListener("click", () => {
    handler();

    // 操作の続きをキーボードで行えるよう、入力欄へ戻す（UI-080）。
    //
    // **preventScroll を外さない**（IMP-241）。focus() は既定で対象を可視域へ
    // スクロールし、jump() が行った移動を打ち消す。FR-080 は「移動時は該当箇所まで
    // スクロールする」と定めており、**それを自分で取り消してはならない。**
    //
    // 検索バーは常に見えている（IMP-202 の受け皿）ため、いまは focus() が
    // スクロールを起こす条件が無い。それでも書くのは、**レイアウトを変えたときに
    // 同じ罠へ戻らないようにするため**である。
    if (state.search.open) $("search-input").focus({ preventScroll: true });
  });

  return button;
}
