// collectmisc.js — 描画スモークテストのページ側で、PlantUML の処理系の動き・画面の枠・見出しの多い文書の速さ・
// 表示スケールを変えたときの Mermaid のラベルの事実を集める（BR-054, E2E-109, UT-827〜UT-829, UT-834。4.133.0・4.159.0）。
// **ここでも判定しない。**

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
    };
  });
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
}

// collectScale は表示スケールを変えて描いた Mermaid の図の、題とラベルの事実を集める（UT-834。BUG-083・BUG-082）。
// **ブラウザを 175 % で起動して呼ぶ**（scale.go）。文字の幅は、器（foreignObject）の中の要素の scrollWidth で測る——
// 折り返されずに切れた文字も、その幅に含まれる。
export async function collectScale(lazy, root, report) {
  await lazy.drawMermaid(root);
  if (typeof lazy.whenLayoutVerified === "function") await lazy.whenLayoutVerified();

  const out = report.scale;
  out.dpr = window.devicePixelRatio;
  try {
    const { stats } = await import("./js/freshmeasure.js");
    out.snapped = stats.snapped;
    out.checked = stats.checked;
  } catch {
    out.snapped = -1; // 読めなければ checked が 0 のままになり、判定で落ちる
  }

  for (const block of root.querySelectorAll(".code-block[data-mermaid]")) {
    const svgs = block.querySelectorAll(":scope > .mermaid-rendered > svg");
    const line = block.querySelector(":scope > .mermaid-error");
    const title = svgs.length > 0 ? svgs[0].querySelector(':scope > text[class$="TitleText"]') : null;
    const labels = svgs.length > 0 ? [...svgs[0].querySelectorAll("foreignObject")] : [];
    out.diagrams.push({
      svg: svgs.length,
      error: line ? line.textContent : "",
      title: title ? title.textContent : "",
      scale: svgs.length > 0 ? svgs[0].getBoundingClientRect().width / (svgs[0].viewBox.baseVal.width || 1) : 0,
      labels: labels
        .filter((label) => label.textContent.trim() !== "")
        .map((label) => ({
          width: label.width.baseVal.value,
          height: label.height.baseVal.value,
          text: label.firstElementChild ? label.firstElementChild.scrollWidth : 0,
        })),
    });
  }
}
