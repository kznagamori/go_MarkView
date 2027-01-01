// searchmark.js — 検索のハイライトを本文に付け外しする（FR-080, IMP-241, IMP-145。4.196.0 で search.js から分けた）。
//
// **テキストノードを分け、一致した所を <mark> で包むだけにする**（IMP-241）。要素の入れ子を変えると、本文の見た目とアンカーの位置が
// 壊れる。解除は分割を元へ戻す形で必ず行い、解除できないハイライトの付け方をしない。
//
// **自前のモジュールのうち util.js だけを import する**（IMP-200）。

import { $ } from "./util.js";

const HIT = "search-hit";
const EMOJI = "span.emoji-lg"; // 大きく出す絵文字の包み（IMP-145。Go が付け、書き手は書けない）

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
//   div.front-matter-alias … GitHub view の、GitHub が断る YAML の理由の行（IMP-268。4.160.0）。同じく UI の文言
//   [hidden] … hidden の中（4.116.0。それまでは .is-code-editing [hidden]）。隠した Front Matter の表と原文（FR-029）と、
//              編集欄で隠した元の中身。数えると、移っても見えないヒットが件数に残る（BUG-004 と同じ形）
export const EXCLUDED = "svg, .katex, script, style, p.no-diagrams, .edit-actions, .plantuml-error, .mermaid-error, .wavedrom-error, p.front-matter-error, div.front-matter-alias, [hidden]";

// highlight は、root の中の query（空でない検索語）に一致する所をすべて包み、<mark> を文書の順に返す。大文字と小文字は区別しない。
//
// **絵文字の包みは、またいで探す**（4.196.0）——`⚠️ 注意` は、画面では続いた 1 つの文字に見える。ほかの要素（太字・リンクなど）は、
// またがない。
export function highlight(root, query) {
  const needle = fold(query);
  return textRuns(root).flatMap((run) => wrap(run, needle));
}

// fold は、大文字と小文字の違いを除く（IMP-241。4.198.0。BUG-137）。
//
// **文字の数を変えず、前後の文字にも左右されない**——見つけた位置を、そのまま本文の位置として使う。toLowerCase() だけでは、
// 2 つの文字で崩れる: İ（U+0130）は 2 文字になって後ろの位置がずれ、Σ は語の終わりでだけ ς になって途中の σ と合わない。
function fold(text) {
  return text.replaceAll("İ", "i").toLowerCase().replaceAll("ς", "σ");
}

// textRuns は、つながりとして探すテキストノードの並びを、文書の順に返す。絵文字の包みと、そのすぐ隣の文字を 1 つにつなぐ。
//
// **先にすべて集めてから包む。** 包む処理はテキストノードを分割するため、走査しながら変更すると同じ箇所を二重に処理する。
function textRuns(root) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
    acceptNode(node) {
      if (!node.nodeValue) return NodeFilter.FILTER_REJECT;

      const parent = node.parentElement;
      if (!parent || parent.closest(EXCLUDED)) return NodeFilter.FILTER_REJECT;

      return NodeFilter.FILTER_ACCEPT;
    },
  });

  const joins = root.querySelector(EMOJI) !== null; // 包みが無ければ、つなぐものも無い（大きな文書で、ノードごとに隣を見ない。NFR-012）
  const runs = [];
  let last = null;
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (joins && last && unitOf(last).nextSibling === unitOf(node)) runs[runs.length - 1].push(node);
    else runs.push([node]);
    last = node;
  }
  return runs;
}

// unitOf は、並びの中で動かす単位。絵文字なら包みごと、ほかはテキストノードそのもの。
function unitOf(node) {
  return node.parentElement.matches(EMOJI) ? node.parentElement : node;
}

// wrap は 1 つの並びの中の一致箇所を <mark> で包む（IMP-241）。**後ろから包む**——前の位置がずれない。始まりを含むノード first も、
// 後ろからたどる（絵文字がたくさん並ぶ文書で、一致のたびに先頭から数えない。NFR-012）。
function wrap(run, needle) {
  const text = fold(run.map((node) => node.nodeValue).join(""));
  const found = [];
  for (let at = text.indexOf(needle); at >= 0; at = text.indexOf(needle, at + needle.length)) found.push(at);

  let first = run.length;
  let start = run.reduce((sum, node) => sum + node.length, 0);
  const marks = found.reverse().map((at) => {
    while (start > at) start -= run[--first].length;
    return wrapRange(run, first, at - start, needle.length);
  });
  return marks.reverse();
}

// wrapRange は、並びの first 番目のノードの from 文字目から、count 文字を 1 つの <mark> で包む。
//
// splitText で切り出したテキストノードをそのまま <mark> の中へ移す。新しいテキストを作らないため、原文の文字がここで変わることは
// ない。**絵文字の途中で始まるか終わって、ほかの文字へ続くものは、絵文字ごと包む**（ハイライトを 1 つにする）。
function wrapRange(run, first, from, count) {
  let [last, to] = [first, from + count]; // 終わりを含むノードと、その中での終わりの位置
  while (run[last].length < to) to -= run[last++].length;

  let tail; // 包む最後のもの
  let head; // 包む最初のもの
  if (first === last) {
    head = run[first].splitText(from);
    head.splitText(count);
    tail = head;
  } else {
    tail = unitOf(run[last]);
    if (tail === run[last]) tail.splitText(to);
    head = unitOf(run[first]);
    if (head === run[first]) head = head.splitText(from);
    if (tail.parentNode !== head.parentNode) tail = head; // その絵文字は、次の一致が包んだ
  }

  const mark = document.createElement("mark");
  mark.className = HIT;
  head.before(mark);
  while (mark.lastChild !== tail && mark.nextSibling) mark.appendChild(mark.nextSibling);
  return mark;
}

// clearHighlights は root（省略時は本文の全体）の中の包んだ <mark> を解いて元へ戻す（IMP-241）。
export function clearHighlights(root = $("markdown")) {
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
