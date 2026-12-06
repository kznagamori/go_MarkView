// collectmarks.js — 描画スモークテストのページ側で、行番号の目印と Front Matter の器の照合の事実を集める
// （BR-054, E2E-109 の 10, UT-815 のケース 26〜31。4.118.0。FR-028, FR-029, NFR-030）。
//
// **ここでも判定しない。** どの要素が Go の出したもので、どれが生 HTML の偽の目印かは、Go 側
// （scripts/smoke の layout.go）が出現順のリテラルで持つ。本番の refs.js（IMP-260）は harness.js が
// 動的に読んだものを引数で受け取る。
//
// collect.js が 400 行の目安（IMP-011）に近いため分けた。

import { REF_KINDS, outsideDiagram } from "./_smoke_collect.js";

// valueOfLine は data-line の値をそのまま返す。**行を読み取るのは Go 側**（判定は Go。ここでは値を解かない）。
//
// 検査のページであり本番のモジュールではないため、属性を直接読む（本番で data-line を読むのは refs.js の
// lineOf だけ。IMP-260）。
const valueOfLine = (element) => element.getAttribute("data-line") || "";

// collectMarks は、data-line を持つ要素ごとの lineOf の結果と、div.front-matter ごとの照合の結果を集める。
//
// - lines: `[data-line]` の要素（段落・見出し・項目・表の thead と tr・コードブロックと図の器・数式・Alert・
//   生 HTML のブロックの前の span.line-mark・Front Matter の器と表の行）を文書の順に。図の器と svg の子孫は
//   集めない（collect.js の outsideDiagram と同じ）。
// - frontMatters: div.front-matter を文書の順に。isOwnRef をどの種類でも呼び、**その器の写しだけを子に持つ、
//   ページに挿さない div** に対する ownFrontMatter が器を返したか（alone）も返す——Go の器は本文の先頭に
//   あるため、「最初の器を返す」実装を本文だけでは見分けられない（UT-815）。
// - frontMatterBody: 本文（root）に対する ownFrontMatter が返した器の、frontMatters の中の位置。
//   null なら -1、frontMatters に無い要素なら -2。
export function collectMarks(refs, root, report) {
  if (!refs || !report.refs.imported) return;

  if (typeof refs.lineOf !== "function" || typeof refs.ownFrontMatter !== "function") {
    report.refs.marksError = "refs.js に lineOf / ownFrontMatter がない（IMP-260 が未実装）";
    return;
  }

  report.refs.marksImported = true;

  report.refs.lines = [...root.querySelectorAll("[data-line]")].filter(outsideDiagram).map((element) => {
    const line = refs.lineOf(element);
    return { line: typeof line === "number" && Number.isFinite(line) ? line : -1, value: valueOfLine(element) };
  });

  const own = (element) =>
    Object.fromEntries(REF_KINDS.map((kind) => [kind, refs.isOwnRef(element, kind) === true]));

  const holders = [...root.querySelectorAll("div.front-matter")].filter(outsideDiagram);

  report.refs.frontMatters = holders.map((holder) => {
    const detached = document.createElement("div");
    detached.appendChild(holder.cloneNode(true));

    const found = refs.ownFrontMatter(detached);
    return { own: own(holder), alone: found !== null && found !== undefined };
  });

  const body = refs.ownFrontMatter(root);
  if (body === null || body === undefined) {
    report.refs.frontMatterBody = -1;
  } else {
    const index = holders.indexOf(body);
    report.refs.frontMatterBody = index >= 0 ? index : -2;
  }
}
