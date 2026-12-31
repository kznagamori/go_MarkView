// collectmisc.js — 描画スモークテストのページ側で、PlantUML の処理系の動き・画面の枠・見出しの多い文書の速さ・
// 表示スケールを変えたときの Mermaid のラベル・検索のハイライトの事実を集める（BR-054, E2E-109, UT-827〜UT-829, UT-834, UT-840。
// 4.133.0・4.159.0・4.198.0）。**ここでも判定しない。**

const message = (error) => (error && error.message ? error.message : String(error));

// collectEngine は、決めた例（scripts/smoke の engine.go）を描いた後の、ブロックごとの事実を文書の順で返す
// （UT-827。BUG-051・BUG-056）。描くのは本番の drawPlantUML である。
export async function collectEngine(lazy, root, report) {
  if (typeof lazy.drawPlantUML !== "function") return;

  report.engine.imported = true;
  await lazy.drawPlantUML(root);

  report.engine.results = [...root.querySelectorAll(".code-block[data-plantuml]")].map((block) => {
    const svgs = [...block.querySelectorAll(".plantuml-rendered svg")];
    const line = block.querySelector(".plantuml-error");
    return {
      svg: svgs.length,
      text: svgs.map((svg) => svg.textContent || "").join("\n"),
      error: line ? (line.textContent || "").trim() : "",
      // 図の中の塗りと線の色（!theme が効いたかを比べる。値は決めない。UT-827 のケース 10〜12。4.172.0）
      colors: [...new Set(svgs.flatMap((svg) => [...svg.querySelectorAll("*")].flatMap((e) => [e.getAttribute("fill"), e.getAttribute("stroke"), e.style.fill, e.style.stroke])))]
        .filter((color) => color && color !== "none")
        .sort(),
    };
  });
}

// collectLateMath は、本番の drawMath を呼んだ直後（KaTeX を待っている間）に、数式を 1 つずつ、器の外へ移す・文字で出す印を付ける・
// 画面の木から外す、の 3 つの形にして、描いたかどうかを返す（UT-819 のケース 30〜33。BUG-234, BUG-143。4.320.0）。**資産が読み込み
// 済みでも、待ちは必ず 1 回入る**ので、いつ呼んでも同じに見える。足した要素は取り除く。
export async function collectLateMath(lazy) {
  const [host, stage] = [document.createElement("div"), document.createElement("div")];
  const [moved, kept, asText, gone] = ["a_1", "b_2", "c_3", "d_4"].map((source) => {
    const math = document.createElement("span");
    math.className = "math-inline";
    math.textContent = source;
    host.append(math);
    return math;
  });
  document.body.append(host, stage);

  const drawing = lazy.drawMath(host);
  stage.append(moved);
  asText.dataset.asText = "1";
  gone.remove();
  await drawing;

  const drawn = (math) => math.querySelector(".katex") !== null;
  const late = { measured: true, moved: drawn(moved), kept: drawn(kept), asText: drawn(asText), gone: drawn(gone) };
  host.remove();
  stage.remove();
  return late;
}

// collectOverflow は html と body の、中身の大きさと表示領域の大きさを返す（UT-828。BUG-057）。**図と数式を描き終えて
// から呼ぶ**——同梱資産が枠の外に足す要素は、描いた後に現れる。
export function collectOverflow(report) {
  const box = (element) => ({
    scrollWidth: element.scrollWidth,
    scrollHeight: element.scrollHeight,
    clientWidth: element.clientWidth,
    clientHeight: element.clientHeight,
  });

  report.overflow = { drawn: true, html: box(document.documentElement), body: box(document.body) };
}

// collectSpeed は、見出しの多い文書でアウトラインの組み立て・監視の登録・末尾での現在位置の判定を呼び、かかった時間を
// 返す（UT-829。AR-051, IMP-222, IMP-223。BUG-043）。
//
// **末尾へ動かしてから判定させる**——先頭のままだと、判定は最初の見出しで打ち切られて一瞬で終わる。
export async function collectSpeed(root, headings, report) {
  let outline = null;
  try {
    outline = await import("./js/outline.js");
  } catch (error) {
    report.speed.error = message(error);
    return;
  }

  if (
    typeof outline.renderOutline !== "function" ||
    typeof outline.observeHeadings !== "function" ||
    typeof outline.syncActive !== "function"
  ) {
    report.speed.error = "outline.js に renderOutline / observeHeadings / syncActive がない（IMP-222, IMP-224）";
    return;
  }

  report.speed.imported = true;
  report.speed.headings = root.querySelectorAll("h1, h2, h3, h4, h5, h6").length;

  // 初めのレイアウトの時間を、計る時間に混ぜない。
  const viewer = document.getElementById("viewer");
  viewer.getBoundingClientRect();

  const timed = (fn) => {
    const started = performance.now();
    fn();
    return performance.now() - started;
  };

  report.speed.renderMs = timed(() => outline.renderOutline(headings));
  report.speed.observeMs = timed(() => outline.observeHeadings(root, headings));

  viewer.scrollTop = viewer.scrollHeight;
  report.speed.syncMs = timed(() => outline.syncActive());

  const items = [...document.querySelectorAll("#outline li[data-id]")];
  report.speed.items = items.length;

  // 強調された項目の id を、渡した見出しの並びの番号（1 起点）に直す。決まっていなければ 0。
  const current = items.find((item) => item.classList.contains("current"));
  report.speed.current = current ? headings.findIndex((heading) => heading.id === current.dataset.id) + 1 : 0;

  // 項目を押した後に、フォーカスが本文ペインにあるか（FR-041, UI-051。BUG-243）。**先にどこにもフォーカスの無い形にする**——
  // 合成のクリックは、本物のマウスと違ってフォーカスを動かさない。
  try {
    const { focusViewer } = await import("./js/viewer.js");
    outline.initOutline({ focusViewer });
    document.activeElement?.blur();
    items[0].click();
    report.speed.clickFocus = document.activeElement.id || document.activeElement.nodeName;
  } catch (error) {
    report.speed.clickFocus = message(error);
  }
}

// TITLE は図の題（title:）の文字の要素（Mermaid 13。4.168.0）。
const TITLE = ':scope > g[class$="TitleText"]';

// overhang は、ラベル label の文字が、器（foreignObject）の左右の端より外へ出た幅を返す（図の座標。収まっていれば 0 以下）。
// **大きさだけを比べても、ずれは分からない**——器と同じ幅の文字が右へずれて、終わりが切れていた（BUG-218）。
function overhang(label) {
  const box = label.getBoundingClientRect();
  const scale = box.width / label.width.baseVal.value || 1;
  const walker = document.createTreeWalker(label, NodeFilter.SHOW_TEXT);
  let over = -Infinity;
  while (walker.nextNode()) {
    const range = document.createRange();
    range.selectNodeContents(walker.currentNode);
    for (const rect of range.getClientRects()) {
      if (rect.width > 0) over = Math.max(over, rect.right - box.right, box.left - rect.left);
    }
  }
  return Number.isFinite(over) ? over / scale : 0;
}

// labelSizes は、図 svg の文字のあるラベルの、器と文字の大きさと、横へのはみ出しを集める。
function labelSizes(svg) {
  return [...svg.querySelectorAll("foreignObject")]
    .filter((label) => label.textContent.trim() !== "")
    .map((label) => ({
      width: label.width.baseVal.value,
      height: label.height.baseVal.value,
      text: label.firstElementChild ? label.firstElementChild.scrollWidth : 0,
      textHeight: label.firstElementChild ? label.firstElementChild.offsetHeight : 0,
      over: overhang(label),
    }));
}

// collectScale は表示スケールを変えて描いた Mermaid の図の、題とラベルの事実を集める（UT-834。BUG-083・BUG-082）。
// **ブラウザを 175 % で起動して呼ぶ**（scale.go）。文字の幅は、器（foreignObject）の中の要素の scrollWidth で測る——
// 折り返されずに切れた文字も、その幅に含まれる。最後に、描き直さずに本文の倍率（--zoom。IMP-242）だけを 200 % にして、
// ラベルを測り直す（BUG-206。図は倍率に従わない）。
export async function collectScale(lazy, root, report) {
  await lazy.drawMermaid(root);

  const out = report.scale;
  out.dpr = window.devicePixelRatio;

  for (const block of root.querySelectorAll(".code-block[data-mermaid]")) {
    const svgs = block.querySelectorAll(":scope > .mermaid-rendered > svg");
    const line = block.querySelector(":scope > .mermaid-error");
    const title = svgs.length > 0 ? svgs[0].querySelector(TITLE) : null;
    out.diagrams.push({
      svg: svgs.length,
      error: line ? line.textContent : "",
      title: title ? title.textContent : "",
      scale: svgs.length > 0 ? svgs[0].getBoundingClientRect().width / (svgs[0].viewBox.baseVal.width || 1) : 0,
      labels: svgs.length > 0 ? labelSizes(svgs[0]) : [],
      keys: svgs.length > 0 ? svgs[0].querySelectorAll("foreignObject kbd").length : 0,
      codes: svgs.length > 0 ? svgs[0].querySelectorAll("foreignObject code").length : 0,
    });
  }

  root.style.setProperty("--zoom", "2");
  [...root.querySelectorAll(".code-block[data-mermaid]")].forEach((block, i) => {
    const svg = block.querySelector(":scope > .mermaid-rendered > svg");
    out.diagrams[i].zoomed = svg ? labelSizes(svg) : [];
  });
  root.style.removeProperty("--zoom");

  try {
    await collectRecords(root, out);
  } catch (error) {
    out.recordError = message(error);
  }
}

// collectRecords は、見出しへ移るたびに本番の recordScroll（navigate.js。IMP-311）を呼び、Go へ渡った値を集める（UT-834。
// BUG-136）。代役の SetScrollTop（stub-app.js）は、本物と同じく整数でない値を断る。
async function collectRecords(root, out) {
  const { recordScroll } = await import("./js/navigate.js");
  const { moveTo } = await import("./js/readpos.js");
  const { scrollTops } = await import("./wailsjs/go/desktop/App.js");
  const viewer = document.getElementById("viewer");
  const record = () => recordScroll().then(() => "", message);

  for (const element of root.querySelectorAll("h2")) {
    moveTo({ element });
    scrollTops.sent.length = 0;
    const error = await record();
    out.records.push({ shown: viewer.scrollTop, sent: scrollTops.sent[0] ?? null, error });
  }

  scrollTops.refuse = true;
  out.refused = await record();
  scrollTops.refuse = false;
}


const PICTURE_LIMIT_MS = 5000;
const PICTURE_STEP_MS = 50;
const PICTURE_STEPS = 6; // 続けてこの回数、選ばれた画像が変わらず読み終えていれば、落ち着いたとみなす

// collectPicture は、<picture> を Light → Dark → Light と切り替えたときに選ばれた画像を返す（UT-811 のケース 15〜20。
// 4.172.0。BUG-100）。**切り替えは本番の applyPictureTheme だけで行う**（WebView は media の書き換えを見て選び直す。
// IMP-226）。はじめの Light は、本文を挿した直後（drawDocument の初め）に当ててある。
export async function collectPicture(apply, root, report) {
  const out = report.picture;
  const picture = root.querySelector("picture");
  if (!picture) return;

  const parent = picture.parentElement;
  const find = () => {
    const img = parent.querySelector("picture > img");
    return { img, file: img ? decodeURIComponent((img.currentSrc.split("?")[0] || "").split("/").pop()).split("/").pop().split("\\").pop() : "" };
  };

  for (const [i, theme] of ["light", "dark", "light"].entries()) {
    if (i > 0) apply(root, theme);
    const limit = performance.now() + PICTURE_LIMIT_MS;
    let last = "";
    for (let steps = 0; steps < PICTURE_STEPS && performance.now() < limit; ) {
      await new Promise((resolve) => setTimeout(resolve, PICTURE_STEP_MS));
      const { img, file } = find();
      steps = (!img || img.complete) && file === last ? steps + 1 : 0;
      last = file;
    }
    const { img, file } = find();
    out.stages.push({ theme, current: file, naturalWidth: img ? img.naturalWidth : 0, broken: !img && parent.querySelector(".img-broken") !== null });
  }
}

// themesLoaded は、PlantUML のテーマの定義を読み込んだかを返す（UT-827 のケース 14。MD-085。4.172.0）。
export const themesLoaded = () =>
  performance.getEntriesByType("resource").some((entry) => new URL(entry.name).pathname.endsWith("/vendor/plantuml/themes.js"));

// collectSearch は、本番の searchmark.js で決めた検索をして、ハイライトした文字と、解いて元へ戻ったかを返す（UT-840。BUG-137）。
// 本文につないでいない器の中で行うので、ほかの検査の対象は変わらない。
export async function collectSearch(cases, out) {
  let mod = null;
  try {
    mod = await import("./js/searchmark.js");
  } catch (error) {
    out.error = message(error);
    return;
  }
  if (typeof mod.highlight !== "function" || typeof mod.clearHighlights !== "function") {
    out.error = "searchmark.js に highlight / clearHighlights がない（IMP-241）";
    return;
  }
  out.imported = true;

  out.results = cases.map(({ html, query }) => {
    const box = document.createElement("div");
    box.innerHTML = html;
    const before = box.innerHTML;
    const result = { query, error: "", hits: [], restored: false };
    try {
      result.hits = mod.highlight(box, query).map((mark) => mark.textContent);
      mod.clearHighlights(box);
      result.restored = box.innerHTML === before;
    } catch (error) {
      result.error = message(error);
    }
    return result;
  });
}
