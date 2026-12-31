// linehead.js — 行の目印の、先頭の行の位置（IMP-267。FR-028, UI-056。4.295.0 で linerows.js から分けた）。
//
// 番号とコメントの●を置く高さを決める: 目印のあとのどの要素の、どの行で測るか。**行を数えるのは Go である**（IMP-129。AR-031）。
// 目印の値は読まず、鍵の照合は refs.js だけが行う（IMP-260。NFR-030）。見張りと、見えている範囲の行の一覧は linerows.js。
//
// **自前のモジュールのうち refs.js だけを import する**（IMP-200）。

import { isOwnRef, lineOf } from "./refs.js";

// markTarget は生 HTML のブロックの前の目印（span.line-mark）の、位置を測る要素を返す（IMP-267 の表）。
//
// 後ろの最初のノードを、ほかの目印と空白だけの文字と、表のボタンの器（tablebutton.js）を飛ばして探す（生 HTML の表の中の目印は、ブラウザの HTML パーサで
// <table> の前へ移されうる。IMP-129）。要素で、それ自身が鍵の合う目印を持てば出さない（その要素の番号を使う）。
// 文字なら目印そのものの位置。何も無ければ出さない。**画面の側が生の <pre> を包んだ器（wrapRawCode と wrapListPre）なら、中の <pre> で測る**——
// 器の上端で測ると、番号とコメントの●が、コードの 1 行目より上の余白の分だけ上に出る（BUG-192）。
export function markTarget(mark) {
  const node = skipUnseen(mark.nextSibling);
  if (!node) return null;
  if (node.nodeType === Node.TEXT_NODE) return mark;
  if (node.nodeType !== Node.ELEMENT_NODE) return null;
  if (lineOf(node) > 0) return null;
  return node.matches(".raw-code, .raw-pre") ? node.querySelector(":scope > pre") || node : node;
}

export function isLineMark(node) {
  return node.nodeType === Node.ELEMENT_NODE && node.classList.contains("line-mark");
}

// skipUnseen は node から後ろへ、目印・表のボタンの器・空白だけの文字を飛ばした最初のノードを返す。
function skipUnseen(node) {
  while (node && (isLineMark(node) || isTableActions(node) || isBlankText(node))) node = node.nextSibling;
  return node;
}

// isHollow は node が、見えるものを何も持たない a・span・p か（<a name="x"></a>、それだけの段落、ブラウザが <p><table> から作る空の p）。
// 読み込みに失敗した画像の枠（span.img-broken。IMP-226）は、代替テキストが無くて空でも、見えている。
function isHollow(node) {
  if (node.nodeType !== Node.ELEMENT_NODE || !node.matches("a, span:not(.img-broken), p")) return false;
  for (let child = node.firstChild; child; child = child.nextSibling) { // 長い段落で、子をすべて並べない
    if (!isBlankText(child) && !isHollow(child)) return false;
  }
  return true;
}

function isTableActions(node) {
  return node.nodeType === Node.ELEMENT_NODE && node.classList.contains("table-actions");
}

function isBlankText(node) {
  return node.nodeType === Node.TEXT_NODE && node.data.trim() === "";
}

export function isHolder(mark) {
  return mark.classList.contains("code-block") || mark.classList.contains("front-matter");
}

// headOf は目印の先頭の行の位置（画面の座標の { top, height }。出さなければ null）を返す（IMP-267 の表）。
//
// **codeLine があれば、その行には番号を出さない**（後ろのコードの各行に番号が出る。位置はコードの 1 行目、codeLine はその行の番号。
// UI-056。BUG-231）。null にしないのは、その行に付けたコメントの●の置き場所が要るため（linerows.js の rowOfLine）。
export function headOf(mark, target) {
  if (!isLineMark(mark)) return ownHead(mark);

  // 生 HTML のブロックの前の目印。後ろが文字なら目印そのものの位置
  if (target === mark) return rectOf(mark);
  // 後ろの要素の先頭が、自分の目印を持つブロック（div で包んだ見出しなど）・見出し・表・コードなら、そのブロックの先頭（同じ高さに
  // なり、小さいほう＝生 HTML の行が出る。UI-056。4.125.0。要素の 1 行目で測ると 2 つの番号が重なった）。囲みのコードなら、生 HTML の
  // 行の番号は出さない（codeLine。BUG-231）
  const inner = isHollow(target) ? behindHollow(target) : leadingBlock(target);
  const box = inner ? ownHead(inner) : null;
  // それ以外は要素の先頭の行
  return box || firstLine(target);
}

// ownHead は自分の目印を持つ要素の先頭の位置を返す。原文は 1 行目、描いた図と数式（と、それから始まる項目）は上端、水平線は中央、thead と tr は最初のセル
// （Front Matter の表で値が入れ子の表の行は、その表の最初のセル）、それ以外は要素の先頭の行。**Front Matter の表の状態は表の行（tr の目印）が出すので、器は出さない。**
function ownHead(element) {
  const source = isHolder(element) ? sourceLines(element) : null;
  if (source) return { ...rectOf(source[0]), codeLine: lineOf(element) }; // <pre lang> の器は行の目印が無く、0（番号は 1 つだけ）
  if (element.classList.contains("front-matter")) return null;
  if (element.classList.contains("code-block") && !["mermaid", "plantuml", "wavedrom"].some((kind) => isOwnRef(element, kind))) return null;
  if (element.matches(".code-block, .math-block:not([data-as-text])")) { // 文字で出している数式（IMP-269）は、段落と同じ
    return { top: element.getBoundingClientRect().top, height: 0, atTop: true };
  }
  if (element.tagName === "HR") return rectOf(element);
  // 描いた図か数式から始まる項目は、その上端。項目の行（囲いの行）と中身の 1 行目の番号が同じ高さになり、小さいほうだけが出る（BUG-211）。
  // 見出し・表・コード（- <a name="x"></a><table> など、自分の目印を持たないものも）から始まる項目は、その 1 行目（BUG-220・BUG-221）
  if (element.tagName === "LI") {
    const inner = leadingBlock(element);
    const head = inner ? ownHead(inner) : null;
    if (head && (head.atTop || head.codeLine || startsRow(inner, element))) return head;
  }
  // 見えるものの無い段落（<a name="x"></a> だけの行）は、すぐ後ろのブロックの先頭の行（BUG-220・BUG-221）
  if (isHollow(element)) {
    const inner = behindHollow(element);
    if (inner) return ownHead(inner);
  }
  let box = element;
  if (element.tagName === "THEAD") box = element.querySelector("tr > :is(th, td)") || element;
  else if (element.tagName === "TR") box = nestedCell(element) || element.querySelector(":scope > :is(th, td)") || element;
  return firstLine(box);
}

// nestedCell は、Front Matter の表の行 row の、値の中の表の最初のセルを返す（そのセルの中も表なら、その中へ進む）。値が表でなければ
// null。**キーのセルで測ると、中の表の枠とセルの余白の分だけ、番号が値の文字より上に出る**（1 段で約 7px。BUG-246）。
function nestedCell(row) {
  if (!row.closest(".front-matter-table")) return null;
  let found = null;
  for (let cell = row.querySelector(":scope > td"); cell; cell = found) {
    const table = cell.querySelector(":scope > table:first-child");
    if (!table) return found;
    found = table.querySelector("tr > :is(th, td)");
  }
  return null;
}

// leadingBlock は要素の先頭にある、自分の目印（鍵の合う data-line）を持つ見えている子孫か、見出しか、表の最初のセルか、コード（生 HTML
// の <pre lang> の器と、生の <pre>）を返す。要素そのものも含む。無ければ null。
//
// **HTML で書いた見出し・表・コードは自分の行の目印を持たない**ので、包みの 1 行目で測ると、行の高さや余白の違いの分だけ、番号と
// コメントの●が 1 行目からずれる（BUG-210・BUG-220・BUG-221）。画面の側が生の <pre> を包んだ器（.raw-code・.raw-pre）は、中の <pre> まで進む。
// 最初の子を、空白だけの文字とほかの span.line-mark を飛ばしてたどり、先頭が文字ならやめる（1 行目はその文字の行）。表の中では、
// 最初のセルの中もたどり、何も無ければそのセルを返す。
function leadingBlock(element) {
  let cell = null;
  for (let node = element; ;) {
    if (node.matches(".code-block:not(.raw-code), pre, h1, h2, h3, h4, h5, h6")) return isShownInBody(node) ? node : cell;
    if (node.tagName === "TABLE") {
      const first = node.querySelector("tr > :is(th, td)");
      if (!first || !isShownInBody(first)) return cell;
      cell = first;
      node = first;
      continue;
    }
    const child = skipUnseen(node.firstChild);
    if (!child || child.nodeType !== Node.ELEMENT_NODE) return cell;
    if (isHollow(child)) {
      const behind = behindHollow(child);
      if (behind) return behind;
    }
    if (lineOf(child) > 0 && child.tagName !== "TABLE") return isShownInBody(child) ? child : cell;
    node = child;
  }
}

// behindHollow は、見えるものの無い要素 hollow のすぐ後ろのブロックのうち、位置を測る要素を返す。無ければ null。
//
// hollow は高さが無く、その場所で測ると、後ろのブロックの番号と少しずれて重なる（見出しで 8〜11px。BUG-221）。後ろで測れば同じ高さに
// なり、小さいほう（hollow の行）だけが出る（UI-056）。囲みのコードなら、hollow の行の番号は出さない（headOf の codeLine。BUG-231）。
function behindHollow(hollow) {
  let node = hollow;
  while (node && isHollow(node)) node = skipUnseen(node.nextSibling);
  if (!node || node.nodeType !== Node.ELEMENT_NODE) return null;
  const inner = lineOf(node) > 0 ? node : leadingBlock(node);
  return inner && isShownInBody(inner) ? inner : null;
}

// startsRow は、項目 root の先頭の inner（leadingBlock の答え）が、見出しか、コードか、表の最初のセル（か、その中のブロック）か。
function startsRow(inner, root) {
  if (lineOf(inner) === 0 || /^H[1-6]$/.test(inner.tagName)) return true;
  const table = inner.closest("table");
  return table !== null && root.contains(table);
}

// sourceLines は器（コードブロック・図・Front Matter）の、見えている原文の行（pre の span.line）を返す。見えていなければ null。
export function sourceLines(element) {
  for (const pre of element.querySelectorAll("pre")) {
    if (!isShownInBody(pre)) continue;
    const lines = pre.querySelectorAll("span.line");
    if (lines.length > 0) return lines;
  }
  return null;
}

export function rectOf(element) {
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

let seen = null; // rememberShown の間だけ持つ、要素が見えているかの控え

// rememberShown は、run の間だけ isShownInBody の答えを控えて使い回す（1 回の求め直しの間に、同じ要素を何度も尋ねる）。
export function rememberShown(run) {
  seen = new Map();
  try {
    run();
  } finally {
    seen = null;
  }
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
