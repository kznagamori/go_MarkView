// collectgithub.js — 描画スモークテストのページ側で、GitHub view の切り替えの事実を集める
// （BR-054, E2E-109 の 15, UT-826。FR-072, MD-003, MD-090, NFR-013, IMP-230, IMP-269, DSP-024。4.133.0）。
//
// **ここでも判定しない。** 本番の githubview.js（initGitHubView / toggleGitHubView）と lazy.js（drawDiagrams）を呼び、
// 入れる・切るを 2 回ずつ行った 4 つの時点の見え方を返す。**入れた状態から始める**——描かない図のために資産を読んで
// いないことは、図を一度も描いていないページでしか確かめられない。

import { collectBodyPlace } from "./_smoke_bodyplace.js";
import { collectFrontMatter } from "./_smoke_frontmatter.js";
import { collectCodeTurns } from "./_smoke_codeview.js";
import { collectMermaid } from "./_smoke_collect.js";
import { collectItemDrops, collectItemFigures, collectItemHeads, collectItemMarks, collectMathItems } from "./_smoke_items.js";
import { collectOverlay } from "./_smoke_overlay.js";
import { collectLinkRing } from "./_smoke_ring.js";

const message = (error) => (error && error.message ? error.message : String(error));

// 描画が落ち着くのを待つ上限。PlantUML と WaveDrom の資産の読み込みと、4 枚ほどの図を描く時間に余裕を取る。
// **部の打ち切り（60 秒）より短くする**——超えたら、そのときの見え方を集めて返す（何が終わらなかったかが分かる）。
const SETTLE_LIMIT_MS = 12000;
const SETTLE_STEP_MS = 100;
const SETTLE_STEPS = 3; // 続けてこの回数そろえば、落ち着いたとみなす

export async function collectGitHub({ lazy, refs, state, tablesort }, root, blocks, report) {
  let view = null;
  let links = null;
  let math = null;
  let copy = null;
  let decorate = null;
  try {
    view = await import("./js/githubview.js");
    links = await import("./js/githublinks.js");
    math = await import("./js/githubmath.js");
    copy = await import("./js/copy.js");
    decorate = await import("./js/decorate.js");
  } catch (error) {
    report.github.error = message(error);
    return;
  }

  if (typeof view.initGitHubView !== "function" || typeof view.toggleGitHubView !== "function") {
    report.github.error = "githubview.js に initGitHubView / toggleGitHubView がない（IMP-269 が未実装）";
    return;
  }

  report.github.imported = true;

  // 並べ替えのボタン（renderDocument の手順 6c）。切り替えが隠す・外す対象である（FR-130, DSP-024）。
  if (tablesort && typeof tablesort.initTableSort === "function" && typeof tablesort.attachSortButtons === "function") {
    tablesort.initTableSort({ closeSearch() {} });
    tablesort.attachSortButtons(root);
  }

  // **入れた状態で始める**（起動時に保存値を写した形。IMP-211）。渡すのは IMP-269 の deps の、何もしない代役である。
  state.gitHubView = true;
  view.initGitHubView({
    closeSearch() {},
    closePngPanel() {},
    isPngSaving: () => false,
    refuseIfEditing: () => false,
    updateFormatButtons() {},
    focusViewer() {},
  });
  // 裸の URL のリンクの範囲と、文字のまま出す数式（renderDocument の手順 1c。4.163.0・4.204.0。BUG-093, BUG-143）
  links.applyGitHubLinks(root);
  math.applyGitHubMath(root);
  // コードの器（renderDocument の手順 3・5。生の pre を包むのは画面の側。4.264.0。BUG-192）
  copy.attachCopyButtons(root);
  decorate.wrapListPre(root);
  decorate.markItemHeads(root); // 項目の頭の印（同じ手順 5。4.284.0・4.294.0。BUG-209, BUG-219）
  decorate.initItemMarker(); // 印の行を足すかの測定（initViewer が起動時に呼ぶ）

  // 文書の描画と同じ順で起動する（IMP-220 の手順 8）。
  await Promise.all([lazy.drawDiagrams(root, true), lazy.drawMath(root)]);
  report.github.stages.push(await collectStage(refs, state, root, blocks));

  // 切る → 入れる → 切る。**入り口はボタンと Ctrl+Shift+G が呼ぶものと同じ関数である。** 描き直しは待たずに始まるので、
  // 見え方が落ち着くのを待ってから集める。
  for (let turn = 0; turn < 3; turn += 1) {
    view.toggleGitHubView();
    report.github.stages.push(await collectStage(refs, state, root, blocks));
  }

  // 図の中のリンクのフォーカスの枠（UT-843。4.326.0）。図をすべて描いた後で、コードの表示にする前に見る
  await collectLinkRing({ state, root }, report.linkRing);

  // 本文の置き場所（UT-844。4.329.0）。本文ペインの幅と行番号の列を変えて、元に戻す
  await collectBodyPlace({ state, root }, report.bodyPlace);

  // Front Matter の見た目（UT-845。4.335.0）
  await collectFrontMatter({ refs, state, root }, report.frontMatter);

  // 最後に、図をコードにしたまま出入りする（UT-838 のケース 7・8。4.187.0）
  const { diagramLook } = await import("./js/state.js");
  const redraw = () => {
    state.theme = "dark";
    return lazy.redrawDiagrams(root);
  };
  await collectCodeTurns({ refs, root, redraw, toggle: view.toggleGitHubView, settle: () => settle(refs, state, root), look: diagramLook }, report.codeView);

  // 本文に重ねるボタンの非表示（UT-841。4.318.0）。**ボタンと表と画像を足すので、必ず最後に行う**
  await collectOverlay({ state, root }, report.overlay);
}

async function collectStage(refs, state, root, blocks) {
  const settled = await settle(refs, state, root);
  const mermaid = { mermaid: [] };
  collectMermaid(root, blocks, mermaid);

  // GFM の Mermaid の図のラベルの要素の名前と、器と SVG の高さ（UT-816 のケース 15〜17。4.160.0）
  const own = [...root.querySelectorAll(".code-block[data-mermaid]")].filter((block) => refs.isOwnRef(block, "mermaid"));
  const labels = new Set();
  const frames = [];
  for (const block of own) {
    const holder = block.querySelector(":scope > .mermaid-rendered");
    const svg = holder && holder.querySelector(":scope > svg");
    if (!svg) continue;
    for (const element of svg.querySelectorAll("foreignObject *")) labels.add(element.localName);
    frames.push({ holder: holder.getBoundingClientRect().height, svg: svg.getBoundingClientRect().height });
  }

  return {
    on: state.gitHubView === true,
    settled,
    blocks: collectSources(root, blocks),
    math: collectMathSides(root),
    texts: collectMathTexts(refs, root),
    ownLines: collectOwnLineMaths(root),
    tex: collectMathTeX(refs, root),
    only: collectMathOnly(refs, root),
    noLinks: collectNoLinks(refs, root),
    markers: collectMarkerLines(root),
    itemMarks: collectItemMarks(root),
    itemHeads: { ...collectItemHeads(root), drops: await collectItemDrops(root), figures: collectItemFigures(root) },
    empties: collectEmptyCodes(root),
    headings: collectHeadingMaths(root),
    ...collectMathSpaces(root),
    mathItems: collectMathItems(root),
    mermaid: mermaid.mermaid,
    resources: performance.getEntriesByType("resource").map((entry) => new URL(entry.name).pathname),
    links: collectLinkRanges(refs, root),
    labels: [...labels].sort(),
    frames,
  };
}

// collectLinkRanges は、GitHub のほうが広い範囲をリンクにする span ごとに、鍵が合うかと、中のリンクを返す（UT-826 の
// ケース 18〜22。4.163.0。BUG-093）。
function collectLinkRanges(refs, root) {
  return [...root.querySelectorAll("span[data-link-github]")].map((box) => ({
    own: refs.ownGitHubLink(box) !== null,
    text: box.textContent,
    links: [...box.querySelectorAll("a")].map((a) => ({
      text: a.textContent,
      href: a.getAttribute("href") || "",
      target: refs.ownLinkTarget(a) || "",
    })),
  }));
}

// collectMathTexts は、GitHub が文字のまま出す数式ごとに、鍵が合うかと、いま文字で出している文字（数式なら空）を返す
// （UT-826 のケース 23〜26。4.204.0。BUG-143）。
function collectMathTexts(refs, root) {
  return [...root.querySelectorAll("[data-math-github]")].map((element) => {
    const drawn = element.querySelector(".katex") !== null;
    return {
      own: refs.ownGitHubMath(element) !== null,
      drawn,
      text: drawn ? "" : element.textContent,
    };
  });
}

// collectMathTeX は、GitHub が書いたとおりには渡さない数式ごとに、鍵が合うかと、いま描いている TeX（描いていなければ空）を返す（UT-826 の
// ケース 31〜34。4.213.0。BUG-152）。
function collectMathTeX(refs, root) {
  return [...root.querySelectorAll("[data-tex-github]")].map((element) => ({
    own: refs.ownGitHubTeX(element) !== null,
    tex: element.querySelector(".katex annotation")?.textContent ?? "",
  }));
}

// collectMathOnly は、GitHub view の間だけ数式にする文字ごとに、鍵が合うかと、いま描いている TeX か、出している文字を返す（UT-826 の
// ケース 35〜38。4.219.0。BUG-158）。
function collectMathOnly(refs, root) {
  return [...root.querySelectorAll("[data-math-only-github]")].map((element) => {
    const tex = element.querySelector(".katex annotation")?.textContent ?? "";
    return { own: refs.ownGitHubOnlyMath(element) !== null, tex, text: tex ? "" : element.textContent };
  });
}

// collectNoLinks は、GitHub が文字だけで出すリンクごとに、鍵が合うかと、いまの行き先と属性の順を返す（UT-826 のケース 45〜48。4.250.0。
// BUG-178）。
function collectNoLinks(refs, root) {
  return [...root.querySelectorAll("a[data-no-link-github]")].map((a) => ({
    own: refs.isOwnNoLink(a),
    text: a.textContent,
    href: a.getAttribute("href") ?? "",
    target: refs.ownLinkTarget(a) ?? "",
    attrs: a.getAttributeNames().join(" "),
  }));
}

// collectMarkerLines は、リストの項目の中のコードごとに、項目の印を置く行（器の ::before）の計算後の値を返す（UT-826 のケース 49〜53。4.264.0。
// BUG-192）。擬似要素の位置は測れないので、行の高さの半分（高さ 0 の器の頭から始まる行の真ん中）を、1 行目の文字の真ん中と比べる。
function collectMarkerLines(root) {
  return [...root.querySelectorAll("li pre")].map((pre) => {
    const box = pre.parentElement;
    const before = getComputedStyle(box, "::before");
    const range = document.createRange();
    range.selectNodeContents(document.createTreeWalker(pre, NodeFilter.SHOW_TEXT).nextNode());
    const first = range.getBoundingClientRect();
    return {
      text: pre.textContent.trim(),
      line: before.content === '"\u200b"' && before.display === "block" && before.height === "0px",
      clips: getComputedStyle(box).overflowX !== "visible",
      offset: (parseFloat(before.lineHeight) || 0) / 2 - (first.top + first.height / 2 - box.getBoundingClientRect().top),
      indent: pre.getBoundingClientRect().left - box.getBoundingClientRect().left,
    };
  });
}

// collectEmptyCodes は、中身が空のコードブロックごとに、高さと、コピーボタンの下の余りを返す（UT-826 のケース 54〜58。4.265.0。BUG-193）。
// 図の原文と、リストの項目の中のものは数えない（見本に無い）。
function collectEmptyCodes(root) {
  return [...root.querySelectorAll(".code-block")].filter((box) => box.querySelector(":scope > pre > code:empty")).map((box) => {
    const rect = box.getBoundingClientRect();
    const button = box.querySelector(":scope > .copy-btn")?.getBoundingClientRect();
    return {
      name: box.classList.contains("raw-code") ? "raw" : box.dataset.lang ?? "",
      height: rect.height,
      below: button && button.height > 0 ? rect.bottom - button.bottom : null,
    };
  });
}

// collectHeadingMaths は、数式のある見出しごとに、高さを返す（UT-826 のケース 59〜62。4.266.0。BUG-194）
function collectHeadingMaths(root) {
  return [...root.querySelectorAll("h1, h2, h3, h4, h5, h6")].filter((heading) => heading.querySelector(".math-inline .katex")).map((heading) => ({
    level: Number(heading.tagName[1]),
    height: heading.getBoundingClientRect().height,
  }));
}

// collectMathSpaces は、空きを書いた数式（p で始まり q で終わるもの）の MathML の空きと、MathML に要素の外の文字が残っている数式を返す
// （UT-826 のケース 76〜80。4.305.0。BUG-225）。後のものは、文書のすべての数式を見る
function collectMathSpaces(root) {
  const TOKENS = ["mi", "mn", "mo", "mtext", "ms", "annotation"]; // 文字を持てる要素
  const maths = [...root.querySelectorAll(".katex-mathml math")].map((math) => ({ math, tex: math.querySelector("annotation")?.textContent ?? "" }));
  const loose = ({ math }) => [math, ...math.querySelectorAll("*")].some((element) => !TOKENS.includes(element.localName) && [...element.childNodes].some((node) => node.nodeType === Node.TEXT_NODE));

  return {
    loose: maths.filter(loose).map(({ tex }) => tex),
    spaces: maths.filter(({ tex }) => /^p.*q$/.test(tex)).map(({ math, tex }) => ({
      tex,
      spaces: [...math.querySelectorAll("mspace")].map((space) => space.getAttribute("width")),
      width: math.getBoundingClientRect().width,
    })),
  };
}

// collectOwnLineMaths は、独立した行に描く印（data-display）の付いた数式ごとに、描き方を返す（UT-826 のケース 27〜30。4.206.0。BUG-145）。
// 独立した行かは、KaTeX の描き方（katex-display）と、要素がブロックとして置かれているかの両方で見る。リストなどの中のブロックも同じ（4.220.0。
// BUG-159）。GitHub が文字のまま出すものは、collectMathTexts が見る。ブロックとして置いた器は、overflow が visible かも見る（ケース 43・44。
// 4.245.0。BUG-174）。
function collectOwnLineMaths(root) {
  return [...root.querySelectorAll("[data-display]:not([data-math-github])")].map((element) => {
    const { display, overflowX } = getComputedStyle(element);
    return {
      display: element.dataset.display,
      drawn: element.querySelector(".katex") !== null,
      own: element.querySelector(".katex-display") !== null && display === "block",
      clips: display === "block" && overflowX !== "visible",
    };
  });
}

// settle は図の描画が落ち着くのを待つ。固定の時間では待たない（UT-037 と同じ理由）。
//
// 落ち着いたとは、描き直しの印（is-redrawing）と描きかけの器（data-pending）が無く、鍵の合う Mermaid がすべて図か
// 理由を持ち、切っている間は PlantUML と WaveDrom もすべて図か理由を持つことをいう。**鍵の合わないブロックは待たない**
// （描かれないのが正しい）。
async function settle(refs, state, root) {
  const limit = performance.now() + SETTLE_LIMIT_MS;
  let steps = 0;

  while (performance.now() < limit) {
    steps = isSettled(refs, state, root) ? steps + 1 : 0;
    if (steps >= SETTLE_STEPS) return true;
    await new Promise((resolve) => setTimeout(resolve, SETTLE_STEP_MS));
  }
  return false;
}

function isSettled(refs, state, root) {
  if (root.querySelector(".is-redrawing, [data-pending]")) return false;

  const done = (kind) =>
    [...root.querySelectorAll(`.code-block[data-${kind}]`)]
      .filter((block) => refs.isOwnRef(block, kind))
      .every((block) => block.querySelector(`.${kind}-rendered svg, .${kind}-rendered img, .${kind}-error`) !== null);

  return done("mermaid") && (state.gitHubView || (done("plantuml") && done("wavedrom")));
}

// isShown は要素が見えているかを、計算後の大きさで返す（hidden・display: none・大きさ 0 を区別しない）。
function isShown(element) {
  if (!element) return false;
  const box = element.getBoundingClientRect();
  return box.width > 0 && box.height > 0;
}

const countShown = (block, selector) => [...block.querySelectorAll(selector)].filter(isShown).length;

// collectSources は PlantUML と WaveDrom のブロックごとに、見えている原文と図の器の数と、理由の行が見えているかを返す。
//
// **Go 側が拒んだ PlantUML（data-puml-error）も含める**——data-plantuml を持たないが、理由の行は GitHub view の間は
// 出さない（IMP-230, IMP-269）。
function collectSources(root, blocks) {
  return [
    ...root.querySelectorAll(
      ".code-block[data-plantuml], .code-block[data-puml-error], .code-block[data-wavedrom]",
    ),
  ].map((block) => {
    const kind = block.hasAttribute("data-wavedrom") ? "wavedrom" : "plantuml";
    return {
      block: blocks.indexOf(block),
      kind,
      sources: countShown(block, `pre.${kind}-source`),
      figures: countShown(block, `.${kind}-rendered`),
      reason: countShown(block, `.${kind}-error`) > 0,
    };
  });
}

// collectMathSides は数式ごとに、MathML の側と HTML の側の計算後の大きさを返す（DSP-024, DSP-271）。
function collectMathSides(root) {
  const size = (element) => (element ? element.getBoundingClientRect() : { width: 0, height: 0 });

  // 文字のまま出しているものは、collectMathTexts が見る
  return [...root.querySelectorAll(":is(.math-inline, .math-block):not([data-as-text])")].map((element) => {
    const mathml = size(element.querySelector(".katex-mathml"));
    const html = size(element.querySelector(".katex-html"));
    return {
      mathmlWidth: mathml.width,
      mathmlHeight: mathml.height,
      htmlWidth: html.width,
      htmlHeight: html.height,
    };
  });
}
