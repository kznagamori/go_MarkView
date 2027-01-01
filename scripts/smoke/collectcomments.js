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
  let math = null;
  try {
    pos = await import("./js/commentpos.js");
    mark = await import("./js/commentmark.js");
    frontMatter = await import("./js/frontmatter.js");
    math = await import("./js/githubmath.js");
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
      const index = pos.buildIndex(root);
      const found = pos.locateAll(index, config.comments);
      return {
        frontMatter: mode,
        results: found.map((r) => ({
          line: r.line,
          lost: Boolean(r.lost),
          text: r.range ? squeeze(r.range.toString()) : "",
          again: r.range ? (pos.anchorFromRange(index, r.range)?.quote ?? "") : "",
        })),
      };
    });

  try {
    out.lines = root.querySelectorAll("[data-line]").length;
    out.before = locate();

    // 控えの作り方（UT-836 のケース 5〜7）。作った控えは、そのまま位置を求め直しても元の行に戻るはずである。**見えている図のコードの
    // 選択（early）は、描く前に作る**——位置を求め直すのは、どれも描いた後の索引とする（開き直したときの形）
    const early = pos.buildIndex(root);
    const anchors = config.selections.map((s) => (s.early ? pos.anchorFromRange(early, rangeOf(root, s)) : null));

    await lazy.drawDiagrams(root, true);
    await lazy.drawMath(root);
    out.drawn = root.querySelectorAll(".mermaid-rendered svg, .wavedrom-rendered img, .katex").length;
    out.after = locate();

    // GitHub view の間だけ数式になる文字（Front Matter の値。4.219.0。BUG-158）を数式にして、もう一度求め、元へ戻す
    state.gitHubView = true;
    math.applyGitHubMath(root);
    await lazy.drawMath(root);
    out.gitHub = locate();
    state.gitHubView = false;
    math.applyGitHubMath(root);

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
    config.selections.forEach((s, i) => out.selections.push(made(s.name, s.early ? anchors[i] : pos.anchorFromRange(index, rangeOf(root, s)))));
    for (const l of config.lines) out.anchors.push(made(l.name, pos.anchorFromLine(index, l.line)));

    // ハイライト（UT-836 のケース 9・11。4.187.0）。5 色を、開いているものと開いていないもので 1 つずつ渡す。
    // **完了したものは、開いている間だけその色で塗る**（FR-163。4.317.0）——開いている灰を完了したものにし、開いていない完了の赤を
    // 1 つ混ぜる（塗れば、赤の範囲が 2 つになる）
    out.canHighlight = "highlights" in CSS;
    const ranges = pos.locateAll(index, config.comments).map((r) => r.range).filter(Boolean);
    const marks = [];
    for (const current of [false, true]) {
      for (const color of ["red", "", "blue", "green", "gray"]) {
        marks.push({ range: ranges[marks.length], color, done: current && color === "gray", current });
      }
    }
    marks.push({ range: ranges[marks.length], color: "red", done: true, current: false });
    if (marks.some((m) => !m.range)) throw new Error(`塗る範囲が足りない（${ranges.length} 個）`);
    try {
      mark.showMarks(marks);
    } catch {
      // 受け取る形が違う（Go 側は「1 つも登録されていない」と報告する）。位置と控えの判定は続ける
    }
    if (out.canHighlight) out.highlights = [...CSS.highlights].map(([name, { priority, size }]) => ({ name, priority, size }));

    // 登録し直す・外すときに、前の範囲を空にしているか（UT-836 のケース 15〜17。4.323.0。BUG-238）
    if (out.canHighlight) {
      const sizes = (list) => list.map((highlight) => highlight.size);
      const old = [...CSS.highlights.values()];
      mark.showMarks(marks.slice(0, 1));
      const fresh = [...CSS.highlights.values()];
      out.cleared.again = sizes(old);
      out.cleared.fresh = fresh.reduce((sum, { size }) => sum + size, 0);
      mark.clearMarks();
      out.cleared.gone = sizes([...old, ...fresh]);
    }
  } catch (error) {
    out.error = message(error);
  }

  await collectCommentState(config.state, out.state);
}

// collectCommentState は、本番の commentstate.js（IMP-282）の返す値を集める（UT-839。4.187.0）。**一覧は、Go が書いて読み直した
// ものである**（色と完了の値の書き方が、Go と画面で食い違わないこと）。
async function collectCommentState({ comments, groups, steps, turns, labels }, out) {
  let mod = null;
  try {
    mod = await import("./js/commentstate.js");
    for (const name of ["heaviest", "countComments", "nextOpen", "visibleComments", "isDoneHidden", "toggleDoneHidden", "colorName", "colorAfter", "labelOf"]) {
      if (typeof mod[name] !== "function") throw new Error(`commentstate.js に ${name} がない（IMP-282 が未実装）`);
    }
    out.imported = true;

    out.colors = mod.COLORS.map((color) => `${color}=${mod.colorName(color)}`);
    out.heaviest = groups.map((group) => String(mod.heaviest(group.map((i) => comments[i]))));
    const { total, open, done, byColor } = mod.countComments(comments);
    out.count = { total, open, done, byColor };
    // Done / Reopen を押した後の色と、吹き出しに出す名前（4.317.0）
    out.after = turns.map(({ color, done, turns: turnsGray }) => String(mod.colorAfter({ color, done }, turnsGray)));
    out.labels = labels.map((comment) => mod.labelOf(comment));
    // 移る先。無ければ null か undefined か負の数 → -1
    out.next = steps.map(({ places, from, backwards }) => mod.nextOpen(places, from, backwards) ?? -1);

    const shown = () => {
      const list = mod.visibleComments(comments);
      return { hidden: mod.isDoneHidden(), items: list.map((v) => v.index), same: list.every((v) => v.comment === comments[v.index]) };
    };
    out.visible.push(shown());
    for (let turn = 0; turn < 2; turn += 1) {
      mod.toggleDoneHidden();
      out.visible.push(shown());
    }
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
