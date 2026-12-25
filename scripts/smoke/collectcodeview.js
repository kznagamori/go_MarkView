// collectcodeview.js — 描画スモークテストのページ側で、図とコードの切り替え（codeview.js）の事実を集める
// （BR-054, UT-838。FR-124, FR-160, IMP-257, IMP-269, IMP-281。4.187.0）。**ここでは判定しない。**

const KINDS = ["mermaid", "plantuml", "wavedrom"];
const message = (error) => (error && error.message ? error.message : String(error));

function isShown(element) {
  const box = element.getBoundingClientRect();
  return box.width > 0 && box.height > 0;
}

const shownIn = (block, selector) => [...block.querySelectorAll(selector)].filter(isShown);
const linesOf = (pre) => [...pre.querySelectorAll("span.line")].map((line) => line.textContent.replace(/\n$/, ""));

// ownDiagrams は、鍵の合う図のブロックを { key, kind, block } で返す。key は本番と同じ「種類:その種類の中の番号」（IMP-228）。
export function ownDiagrams(refs, root) {
  return KINDS.flatMap((kind) =>
    [...root.querySelectorAll(".code-block")].filter((block) => refs.isOwnRef(block, kind)).map((block, n) => ({ key: `${kind}:${n}`, kind, block })),
  );
}

// sourceLines は、**描く前の**（Go が出したままの）図の原文の行を控える。
export function sourceLines(refs, root) {
  return new Map(ownDiagrams(refs, root).map(({ block }) => [block, [...block.querySelectorAll(":scope > pre")].flatMap(linesOf)]));
}

// load は本番の codeview.js を読む。使えなければ、理由を report.error に入れて null を返す。
async function load(report) {
  try {
    const mod = await import("./js/codeview.js");
    for (const name of ["initCodeView", "toggleCodeView", "isCodeShown"]) {
      if (typeof mod[name] !== "function") throw new Error(`codeview.js に ${name} がない（IMP-257 が未実装）`);
    }
    mod.initCodeView({ closeSearch() {} });
    report.imported = true;
    return mod;
  } catch (error) {
    report.error = message(error);
    return null;
  }
}

// collectCodeViews は、描いた図の 1 つずつを、コードに替えて、図に戻す（assets 部の最後）。
export async function collectCodeViews(refs, root, blocks, original, report) {
  const mod = await load(report);
  if (!mod) return;

  try {
    const pos = await import("./js/commentpos.js");
    for (const { key, kind, block } of ownDiagrams(refs, root)) {
      const figure = block.querySelector(`:scope > .${kind}-rendered > *`);
      if (!figure) continue; // 描けなかったもの（ボタンが無い。FR-124）

      // その図のコードに付けたコメント。図の間は範囲が無く、コードの間は見えている文字を指す（IMP-281）
      const source = refs.ownSource(block) || "";
      const text = source.split("\n").find((line) => line.trim() !== "") || "";
      const comment = { line: refs.lineOf(block), kind: "text", before: "", quote: text.replace(/[ \t]+/g, " ").trim(), after: "" };
      const button = document.createElement("button");

      const view = () => {
        const [found] = pos.locateAll(pos.buildIndex(root), [comment]);
        const now = block.querySelector(`:scope > .${kind}-rendered > *`);
        const sources = shownIn(block, ":scope > pre");
        return {
          shown: mod.isCodeShown(block),
          same: now === figure,
          figures: shownIn(block, `:scope > .${kind}-rendered`).length,
          sources: sources.length,
          lines: sources.flatMap(linesOf),
          label: button.getAttribute("aria-label") || "",
          lost: found.lost,
          marked: found.range ? found.range.toString().replace(/[ \t\n]+/g, " ") : "",
        };
      };
      const item = { block: blocks.indexOf(block), kind, original: original.get(block) || [], source, quote: comment.quote, views: [view()] };
      report.blocks.push(item);
      for (let turn = 0; turn < 2; turn += 1) {
        mod.toggleCodeView(key, block, button);
        item.views.push(view());
      }
    }
  } catch (error) {
    report.error = message(error);
  }
}

// collectCodeTurns は、コードを見せたまま、テーマを替えて描き直し、GitHub view を出入りする（github 部の最後）。種類ごとに、描いた
// 図の先頭の 1 つを使う。
//
// **原文の pre を置く仕組みが 3 つある**——codeview.js・githubview.js の applySourceView・描き直しで原文へ戻す所。どれも同じ
// ブロックに置く。
export async function collectCodeTurns({ refs, root, redraw, toggle, settle, look }, report) {
  const mod = await load(report);
  if (!mod) return;

  try {
    const picked = KINDS.map((kind) => ownDiagrams(refs, root).find((d) => d.kind === kind && d.block.querySelector(`:scope > .${kind}-rendered > *`))).filter(Boolean);
    const buttons = picked.map(() => document.createElement("button"));
    const press = () => picked.forEach(({ key, block }, i) => mod.toggleCodeView(key, block, buttons[i]));
    const note = () => {
      for (const { kind, block } of picked) {
        const box = block.querySelector(`:scope > .${kind}-rendered`);
        report.turns.push({
          kind,
          sources: shownIn(block, ":scope > pre").length,
          figures: shownIn(block, `:scope > .${kind}-rendered`).length,
          fresh: Boolean(box) && box.dataset.drawnLook === look(),
        });
      }
    };

    press();
    note();
    await redraw();
    await settle();
    note();
    for (let turn = 0; turn < 2; turn += 1) {
      toggle();
      await settle();
      note();
    }
    press();
    note();
  } catch (error) {
    report.error = message(error);
  }
}
