// collectcomments.js — 描画スモークテストのページ側で、コメントの位置と控えの事実を集める
// （BR-054, E2E-109 の 22, UT-836。FR-160〜FR-162, MD-093, IMP-281。4.172.0）。**ここでは判定しない。**
//
// 本番の commentpos.js（buildIndex / locateAll / anchorFromRange / anchorFromLine）を、数式と図を描く前と描き終えた後の
// 2 回呼ぶ。Front Matter は、非表示・表・原文のそれぞれで求める。期待する行と控えは Go 側が持つ。

const message = (error) => (error && error.message ? error.message : String(error));

// 続く空白を半角空白 1 つに詰め、前後を除く。**空白とみなすのは 5 つだけ**（MD-093。正規表現の \s は全角の空白も含む）。
const squeeze = (text) => text.replace(/[ \t\n\r\f]+/g, " ").replace(/^ | $/g, "");

const FM_MODES = ["hidden", "table", "source"];

export async function collectComments(lazy, state, root, config, report) {
  const out = report.comments;
  let pos = null;
  let mark = null;
  let frontMatter = null;
  try {
    pos = await import("./js/commentpos.js");
    mark = await import("./js/commentmark.js");
    frontMatter = await import("./js/frontmatter.js");
  } catch (error) {
    out.error = message(error);
    return;
  }
  for (const name of ["buildIndex", "locateAll", "anchorFromRange", "anchorFromLine"]) {
    if (typeof pos[name] !== "function") {
      out.error = `commentpos.js に ${name} がない（IMP-281 が未実装）`;
      return;
    }
  }
  out.imported = true;
  frontMatter.initFrontMatter({ closeSearch() {}, focusViewer() {} });

  // locate は、Front Matter の見せ方ごとに、決めたコメントの位置を求める
  const locate = () =>
    FM_MODES.map((mode) => {
      state.frontMatter = mode;
      frontMatter.applyFrontMatter(root);
      const found = pos.locateAll(pos.buildIndex(root), config.comments);
      return {
        frontMatter: mode,
        results: found.map((r) => ({ line: r.line, lost: Boolean(r.lost), text: r.range ? squeeze(r.range.toString()) : "" })),
      };
    });

  try {
    out.lines = root.querySelectorAll("[data-line]").length;
    out.before = locate();

    await lazy.drawDiagrams(root, true);
    await lazy.drawMath(root);
    out.drawn = root.querySelectorAll(".mermaid-rendered svg, .katex").length;
    out.after = locate();

    // 控えの作り方（UT-836 のケース 5〜7）。作った控えは、そのまま位置を求め直しても元の行に戻るはずである
    state.frontMatter = "hidden";
    frontMatter.applyFrontMatter(root);
    const index = pos.buildIndex(root);
    const made = (name, anchor) => {
      const item = { name, anchor: null, located: 0, lost: false };
      if (anchor) {
        item.anchor = { line: anchor.line, kind: anchor.kind, before: anchor.before || "", quote: anchor.quote || "", after: anchor.after || "" };
        const [back] = pos.locateAll(index, [item.anchor]);
        item.located = back.line;
        item.lost = Boolean(back.lost);
      }
      return item;
    };
    for (const s of config.selections) out.selections.push(made(s.name, pos.anchorFromRange(index, rangeOf(root, s))));
    for (const l of config.lines) out.anchors.push(made(l.name, pos.anchorFromLine(index, l.line)));

    // ハイライト（UT-836 のケース 9）
    out.canHighlight = "highlights" in CSS;
    const ranges = pos.locateAll(index, config.comments).map((r) => r.range).filter(Boolean);
    if (typeof mark.showMarks === "function") mark.showMarks(ranges, ranges[0]);
    if (out.canHighlight) out.highlights = [...CSS.highlights.keys()].sort();
  } catch (error) {
    out.error = message(error);
  }
}

// rangeOf は、決めた選択を作る。block があれば、その要素の全体（図だけの選択）。無ければ、from の文字の skip 文字目から
// to の文字の終わりまで（どちらも文書の中で 1 度だけ出る文字。UTF-16 の単位）。
function rangeOf(root, { from, skip, to, block }) {
  const range = document.createRange();
  if (block) {
    range.selectNode(root.querySelector(block));
    return range;
  }
  const nodes = [];
  let text = "";
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    nodes.push({ node, start: text.length });
    text += node.data;
  }
  const place = (at) => {
    const found = nodes.findLast((n) => n.start <= at);
    return [found.node, at - found.start];
  };
  const start = text.indexOf(from) + skip;
  const stop = text.indexOf(to) + to.length;
  if (start < skip || stop < to.length) throw new Error(`選択の文字が見つからない: ${from} / ${to}`);
  range.setStart(...place(start));
  const [node, offset] = place(stop - 1);
  range.setEnd(node, offset + 1);
  return range;
}
