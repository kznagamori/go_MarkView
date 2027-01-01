// collectfrontmatter.js — 描画スモークテストのページ側で、Front Matter の見た目の事実を集める
// （BR-054, E2E-109 の 30, UT-845。FR-028, FR-029, UI-056, UI-057, DSP-013, IMP-114, IMP-267。BUG-244・BUG-246。4.335.0）。
//
// **ここでも判定しない。** 本文の Front Matter の原文と、その pre の写しを入れた YAML のコードブロックを並べ、字句の種類ごとの
// 計算後の色と太さを返す。続けて表の状態にして、行ごとに、番号と値の文字の高さの差を返す。終わったら元に戻す。

const message = (error) => (error && error.message ? error.message : String(error));

export async function collectFrontMatter({ refs, state, root }, report) {
  const app = document.getElementById("app");
  const before = { theme: app.dataset.theme, view: app.dataset.view };
  const block = document.createElement("div");
  try {
    const source = refs.ownFrontMatter(root)?.querySelector(":scope > .front-matter-source");
    if (!source) throw new Error("Front Matter の原文が無い");
    block.className = "code-block";
    block.dataset.lang = "yaml";
    block.append(source.querySelector(":scope > pre").cloneNode(true));
    root.append(block);

    for (const theme of ["light", "dark"]) {
      for (const view of ["", "github"]) {
        put(app, "theme", theme);
        put(app, "view", view);
        report.looks.push({ theme, view, source: tokensOf(source), code: tokensOf(block) });
      }
    }
    await collectRows({ refs, state, root }, report.rows);
    report.imported = true;
  } catch (error) {
    report.error = message(error);
  }

  block.remove();
  put(app, "theme", before.theme);
  put(app, "view", before.view);
}

// collectRows は、表の状態の行ごとに、本番の headOf（linehead.js）の答えの中央と、値の 1 行目の文字の中央の差を返す。
async function collectRows({ refs, state, root }, rows) {
  const { headOf, markTarget } = await import("./js/linehead.js");
  const { applyFrontMatter } = await import("./js/frontmatter.js");
  const before = state.frontMatter;
  state.frontMatter = "table";
  applyFrontMatter(root);
  try {
    for (const row of refs.ownFrontMatter(root).querySelectorAll(".front-matter-table tr")) {
      const line = refs.lineOf(row);
      if (line === 0) continue; // 入れ子の表の行
      const value = row.querySelector(":scope > td");
      const text = firstTextRect(value);
      const head = headOf(row, markTarget(row));
      let depth = 0;
      for (let cell = value; cell?.firstElementChild?.localName === "table"; cell = cell.querySelector("th, td")) depth += 1;
      rows.push({ line, depth, gap: head.top + head.height / 2 - (text.top + text.height / 2) });
    }
  } finally {
    state.frontMatter = before;
    applyFrontMatter(root);
  }
}

function firstTextRect(element) {
  const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    if (!walker.currentNode.data.trim()) continue;
    const range = document.createRange();
    range.selectNodeContents(walker.currentNode);
    return range.getClientRects()[0];
  }
  return null;
}

function put(app, name, value) {
  if (value) app.dataset[name] = value;
  else delete app.dataset[name];
}

// tokensOf は、字句の種類（chroma のクラス）ごとに、最初の 1 つの色と太さを返す。
function tokensOf(element) {
  const tokens = new Map();
  for (const span of element.querySelectorAll("pre span[class]")) {
    if (span.matches(".line, .cl") || tokens.has(span.className)) continue;
    const { color, fontWeight } = getComputedStyle(span);
    tokens.set(span.className, { class: span.className, color, weight: fontWeight });
  }
  return [...tokens.values()].sort((a, b) => (a.class < b.class ? -1 : 1));
}
