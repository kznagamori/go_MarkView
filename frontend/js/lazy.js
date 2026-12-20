// lazy.js — Mermaid・KaTeX・PlantUML・WaveDrom の遅延ロード（NFR-013, AR-021, IMP-230〜234）。
//
// 読み込みは frontend/vendor/ への相対パスで行う。**外部 URL を参照しない**（AR-020）。
// 一度読み込んだら state.lazy に記録し、以降は読み直さない。**読み込み中の資産は、その読み込みを待つ**
// （drawing.js の loadScript / loadStyle。同じ資産を 2 度実行しない。Mermaid は ES モジュールなので import() が受け持つ）。
//
// 呼び出し側（viewer.js）が doc.needsMermaid / doc.needsKaTeX を見て呼ぶ。
// **この条件分岐が NFR-013 の実体である。**
//
// **PlantUML は puml.js に、WaveDrom は wave.js に分けた**（400 行の目安。IMP-011）。**呼び出し側はこのモジュールだけを
// import する**——PlantUML と WaveDrom の関数もここから再 export する（IMP-230 の export の置き場所）。
// 図の器の連番・描画の世代・資産の読み込みは、3 つが使う drawing.js にある。
//
// **描くのは鍵の合う図のブロックだけであり、描く原文は ownSource から取る**（IMP-230, IMP-260）。
// `class="code-block"` と `data-mermaid` / `data-plantuml` / `data-wavedrom` / `data-source` は生 HTML でも書ける。
// 属性で選ぶと、Go 側の取り込み指令の検査（MD-084, IMP-119）を通っていない PlantUML が処理系へ
// 渡り、PlantUML を含まない文書でも資産を読む（NFR-013, NFR-030, BUG-014。v1.0.0 はこの形だった）。
// **鍵の合わないブロックは HTML のまま残し、理由も書き込まない。**

import { holdHeight, isCurrentDrawing, loadScript, loadStyle, nextDiagramId, releaseHeight, startDrawing } from "./drawing.js";
import { onAllDiagramsSettled, onDiagramSettled } from "./media.js";
import { drawPlantUML, redrawPlantUML } from "./puml.js";
import { drawWaveDrom, redrawWaveDrom } from "./wave.js";
import { isOwnRef, ownSource } from "./refs.js";
import { syncHits } from "./search.js";
import { state } from "./state.js";
import { githubEdgeBoxes, githubLabels } from "./ghlabels.js"; // GitHub view の図の、描いた後の手当て（IMP-231。4.160.0・4.168.0）

export { drawPlantUML, redrawPlantUML } from "./puml.js";
export { ensurePlantUML, renderPlantUMLImage } from "./pumlengine.js";
export { ensureWaveDrom, drawWaveDrom, redrawWaveDrom, renderWaveDromImage } from "./wave.js"; // IMP-234（4.131.0）
export { sourceElement as plantUMLSource } from "./puml.js"; // 原文の pre を作り直す（IMP-269）
export { sourceElement as waveDromSource } from "./wave.js"; // 同上
export { startDrawing } from "./drawing.js";

// Mermaid の「initialize と render の組」の順番待ち（IMP-231。4.116.0）。**mermaid.initialize はページ全体の設定**であり、
// 本文の描画・テーマの描き直しと、図の PNG 保存のための描き直し（保存の色で initialize し直す）の間に別の描画が
// 挟まると、本文の図が保存の色で描かれる。約束の鎖で 1 つずつ行う。
let mermaidTurns = Promise.resolve();
function inMermaidTurn(fn) {
  const run = mermaidTurns.then(fn);
  mermaidTurns = run.catch(() => {});
  return run;
}

// GitHub の図（Mermaid 12 の neo）に寄せる設定（IMP-231, DSP-024。4.168.0）。GitHub view のときだけ足す。**値は DSP-024 の表と
// 対で直す**（GitHub が変わったら追いかけるのは GitHub view だけ。MD-002）。
//
// Mermaid 13 には 12 の neo と同じ見た目が無い（look の指定が無くなった）。12 の配色のテーマ（classic / classic-dark）に、
// 12.4.1 の neo と並べて測った値を足す。**合わせられない所は MD-003 の 2 つ目の表に挙げてある**（シーケンス図の行の間隔ほか）。
const GITHUB_DIAGRAM = {
  fontFamily: '"trebuchet ms", verdana, arial, sans-serif', // 12 の既定の書体。13 の既定は Arimo・Arial
  flowchart: { diagramPadding: 48, curve: "basis" },
  sequence: { diagramMarginY: 40, height: 80 },
  er: { diagramPadding: 8, entityPadding: 9.4 },
  gantt: { useWidth: 1200 },
  pie: { useWidth: 1200 },
};
const GITHUB_VARIABLES = {
  arrowheadGap: 4,
  arrowheadLength: 10.5,
  arrowheadWidth: 12.78,
  circleArrowheadSize: 14,
  circleArrowheadGap: 3.15,
  crossArrowheadSize: 10.4,
  crossArrowheadGap: 2.96,
  nodePaddingX: 16,
  nodePaddingY: 12,
  stadiumPaddingX: 40,
  stadiumPaddingY: 24,
  hexagonPaddingX: 70,
  hexagonPaddingY: 32,
  hexagonSlant: 3.5,
  doubleCircleGap: 12,
  doubleCirclePadding: 16,
  circlePadding: 16,
  circleMinDiameter: 44,
  subroutinePaddingX: 28,
  subroutinePaddingY: 12,
  cylinderPaddingX: 24,
  cylinderPaddingY: 24,
  oddPaddingX: 42,
  oddPaddingY: 24,
  actorRadius: 6,
  dropShadow: "drop-shadow(1px 2px 2px rgb(185 185 185))",
};
const GITHUB_LIGHT = { edgeLabelBackground: "rgba(232, 232, 232, 0.5)" };
const GITHUB_DARK = { edgeLabelBackground: "rgba(88, 88, 88, 0.5)", useGradient: true }; // Dark は枠がグラデーションになる

// Mermaid（ES モジュール。4.168.0）。本体が、描く図の種類に要る chunks/ のファイルを、同じ場所から自分で読む（AR-021）。
const MERMAID_JS = "../vendor/mermaid/mermaid-max.esm.min.mjs";
let mermaid = null; // 読み込んだ Mermaid（既定の export）。window.mermaid は使わない
const KATEX_JS = "vendor/katex/katex.min.js";
const KATEX_CSS = "vendor/katex/katex.min.css";

// drawDiagrams は文書の図（Mermaid と PlantUML と WaveDrom）を描く（IMP-220 の手順 8, IMP-230）。
//
// **すべての知らせを出し終えたら、media.js の onAllDiagramsSettled を 1 度だけ呼ぶ**（IMP-230, IMP-228）。3 種類は並行して
// 描くため、1 つの関数の中では「すべてを出し終えた」が分からない。
// 図を含まない文書でも呼ぶ——拡大画面が画像を開いていた場合の判断に要る（IMP-253）。**世代が変わって
// いれば呼ばない**（その描画の知らせは途中で止まっている）。
//
// **PlantUML だけは条件を付けずに描く。** Go 側が取り込み指令を含むブロックを描画対象から外しており
// （IMP-119）、そのブロックは needsPlantUML を立てないが、**理由は表示しなければならない**（DSP-272）。
// drawPlantUML は描くものが無ければ資産を読まずに戻るため、NFR-013 は保たれる。**WaveDrom も needsWaveDrom を条件に
// せずに描く**（描くものが無ければ資産を読まずに戻る。MD-090, IMP-234）。
export async function drawDiagrams(root, needsMermaid, gen = startDrawing()) {
  await Promise.allSettled([needsMermaid ? drawMermaid(root, gen) : null, drawPlantUML(root, gen), drawWaveDrom(root, gen)]);
  if (isCurrentDrawing(gen)) onAllDiagramsSettled();
}

// switchDiagramView は GitHub view の切り替えで図を合わせる（IMP-230, IMP-269。4.131.0）。**同じ世代で 3 つを並べて呼び、
// すべてを待ってから onAllDiagramsSettled を 1 度だけ呼ぶ**（別々に呼ぶと、後の呼び出しが先の描画を止め、知らせが欠ける）。
// Mermaid は新しい設定で描き直す。PlantUML と WaveDrom は、入れるときは何も描かずに戻り、切るときは原文の pre が残って
// いるもの（まだ描いていない・テーマが変わって器を捨てた）だけを描く。
export async function switchDiagramView(root, needsMermaid, gen = startDrawing()) {
  await Promise.allSettled([needsMermaid ? redrawMermaid(root, gen) : null, drawPlantUML(root, gen), drawWaveDrom(root, gen)]);
  if (isCurrentDrawing(gen)) onAllDiagramsSettled();
}

// redrawDiagrams はテーマの切り替えで図を描き直す（IMP-243, IMP-231, IMP-233, IMP-234）。知らせは drawDiagrams と同じ。
//
// **描き直した図にも原寸表示を当て直す**（onDiagramSettled。FR-121, DSP-370）。
export async function redrawDiagrams(root, gen = startDrawing()) {
  await Promise.allSettled([redrawMermaid(root, gen), redrawPlantUML(root, gen), redrawWaveDrom(root, gen)]);
  if (isCurrentDrawing(gen)) onAllDiagramsSettled();
}

// ensureMermaid は未読込なら読み込み、テーマに合わせて初期化する（IMP-230, IMP-231）。
export async function ensureMermaid() {
  await loadMermaid();
  initMermaid(state.theme);
}

// loadMermaid は Mermaid を 1 度だけ読む。**読み込みの途中で重なっても、import() が同じモジュールを返す**。読めなければ
// 例外のまま返し、次に描くときに読み直す（import() は、失敗したファイルを取り直す）。
async function loadMermaid() {
  if (state.lazy.mermaid) return;
  mermaid = (await import(MERMAID_JS)).default;
  state.lazy.mermaid = true;
}

// renderMermaidImage は図の PNG 保存のための描き直し（FR-123, IMP-231, IMP-255。4.116.0）。保存の色（theme: light /
// dark）で initialize し直して描き、**SVG の文字列を返したうえで表示中のテーマの設定へ戻す**。本文（#markdown）には
// 入れず、onDiagramSettled / syncHits / onAllDiagramsSettled を呼ばず、描画の世代を進めない（本文の描画ではない）。
// 呼ぶのは色が表示中のテーマと違うときだけ（IMP-255）。描けなければ例外（呼び出し側は png-create）。
//
// **Mermaid 13 の SVG の文字列には、ラベルの中身が無い**（mountDiagram）。画面の外の見えない器に入れてラベルを差し込み、
// 文字列に戻す。
export async function renderMermaidImage(source, theme) {
  await loadMermaid();
  return inMermaidTurn(async () => {
    const host = document.createElement("div");
    host.className = "mermaid-offscreen";
    initMermaid(theme);
    try {
      const drawn = await renderOnce(source);
      document.body.appendChild(host);
      mountDiagram(host, drawn);
      return new XMLSerializer().serializeToString(host.querySelector(":scope > svg"));
    } finally {
      host.remove();
      initMermaid(state.theme);
    }
  });
}

// renderOnce は図を 1 回描く（本文の図・描き直し・PNG 保存のすべてがここを通る。IMP-231）。**順番待ち（inMermaidTurn）の中で
// 呼ぶ**——initialize と render の組を崩さない。id は描くたびに新しくする（画面の要素であり、文書の id（user-content- で
// 始まる。AR-053）とは重ならない）。
function renderOnce(source) {
  return mermaid.render(nextDiagramId("mermaid"), source);
}

// mountDiagram は、描いた図を器へ入れる（IMP-231。4.168.0）。**入れた後に bindFunctions を必ず呼ぶ**——Mermaid 13 の SVG の
// 文字列には、HTML のラベルの置き場所だけがあり、無害化した中身はこの関数が差し込む。呼ばないと、ラベルの無い図になる。
// **器は、呼ぶ前に画面の木につないでおく**（Mermaid が器の中の要素を探し、差し込む）。
//
// GitHub view の間は、差し込んだ**後に**、ラベルのタグを GitHub の許可リストで絞り、線のラベルの箱の枠を外す（BUG-091）。
function mountDiagram(holder, { svg, bindFunctions }) {
  // **Go を経由しない文字列を innerHTML へ渡す唯一の箇所**（IMP-220 の例外）。
  // Mermaid が securityLevel: 'strict' で自ら無害化したうえで返す SVG であり、
  // これ以外に図を DOM へ入れる手段がない。
  holder.innerHTML = svg;
  if (bindFunctions) bindFunctions(holder);
  if (!state.gitHubView) return;
  githubLabels(holder);
  githubEdgeBoxes(holder);
}

// initMermaid は Mermaid をテーマ（light / dark）に合わせて初期化する。設定の残りは本文と保存で同じにする（IMP-231）。
function initMermaid(theme) {
  mermaid.initialize(mermaidConfig(theme, state.gitHubView));
}

// mermaidConfig は mermaid.initialize の設定を組み立てる（IMP-231。4.131.0）。本文の描画・テーマの描き直し・GitHub view の
// 切り替え・PNG 保存のための描き直しのすべてがこれを使う。**initialize は呼ぶたびに前の設定をすべて置き換える**。
//
// **既定の表示では、見た目に関わる設定を渡さない**（MD-080, DSP-270。4.168.0。利用者の判断）。渡すのはテーマの名前だけで、
// 書体・線の形・余白・影は Mermaid 13 の既定のまま。資産の更新で既定が変われば見た目も変わる——黙って変わったことには、
// 描画スモーク（UT-816）で気づく。
function mermaidConfig(theme, gitHubView) {
  const dark = theme === "dark";
  const common = {
    startOnLoad: false,
    securityLevel: "strict", // MD-081。図の定義からスクリプトやクリックハンドラを実行させない
    htmlLabels: true, // ラベルに書いた HTML（<span>・表など）を描く。13 の既定は false で、タグが文字のまま出る
    // 色を決まった値で書かせる。既定では var(--mermaid-…) と color-mix() になり、SVG を画面の外で画像に読む PNG 保存
    // （IMP-255）と、色を比べる描画スモーク（UT-816）の前提が崩れる
    output: { cssVariables: false },
  };

  if (!gitHubView) return { ...common, theme: dark ? "dark" : "default" };
  return {
    ...common,
    ...GITHUB_DIAGRAM,
    theme: dark ? "classic-dark" : "classic",
    themeVariables: { ...GITHUB_VARIABLES, ...(dark ? GITHUB_DARK : GITHUB_LIGHT) },
  };
}

// ensureKaTeX は未読込なら JS と CSS を読み込む（IMP-230）。
export async function ensureKaTeX() {
  if (state.lazy.katex) return;

  await Promise.all([loadStyle(KATEX_CSS), loadScript(KATEX_JS)]);
  state.lazy.katex = true;
}

// drawMermaid は Mermaid ブロックを描画する（FR-023, IMP-231）。
//
// **ブロック単位で例外を捕捉する。** 1 つの失敗が他のブロックを止めない。
//
// gen は描画の世代（drawing.js の startDrawing。IMP-230）。文書の描画（IMP-220 の手順 8）では
// PlantUML と同じ番号を渡す。省くと自分で世代を進める（描画スモークのように単独で呼ぶ場合）。
//
// **描けなかったブロック（理由を添えたもの）は描かない**（DSP-370, IMP-231）。文書の描画では理由はまだ
// 無く、効くのはテーマの切り替えによる描き直しである。原文のコードブロックは CSS だけで新しい配色に
// 追随する。読み込めなかった資産の読み直しは、次の文書の描画（F5 を含む）で行う。
export async function drawMermaid(root, gen = startDrawing()) {
  const targets = ownMermaidBlocks(root)
    .filter((block) => !block.querySelector(":scope > .mermaid-error"))
    .map((block) => block.querySelector("pre.mermaid-source"))
    .filter((pre) => pre !== null);
  if (targets.length === 0) return;

  try {
    await inMermaidTurn(ensureMermaid);
  } catch (error) {
    if (!isCurrentDrawing(gen)) return;
    // 読み込めなければソースをコードブロックのまま残す（FR-023）。**図を 1 つも描かない場合も、
    // ブロックそれぞれについて知らせる**（IMP-230。拡大画面は「その図はもう来ない」ことを知って閉じる）。
    for (const pre of targets) {
      const block = pre.closest(".code-block");
      showBlockError(block, error);
      settleDiagram(block);
    }
    return;
  }

  for (const pre of targets) {
    // **世代が変われば残りを描かない**（IMP-230）。
    if (!isCurrentDrawing(gen)) return;
    await drawOne(pre, gen);
  }
}

// redrawMermaid はテーマ切り替え後に引き直す（IMP-231, FR-070）。
//
// 描画済みの SVG を原文（ownSource。Go 側が data-source に持たせた値）から作った <pre> へ
// 戻してから描き直す。原文を属性に持たせてあるのはこのためでもある（IMP-115）。
//
// **資産を読み込んでいる途中でも描く。** 初めての図の資産を読み込む間にテーマを切り替えると、読み込みを
// 待っていた文書の描画は世代が変わって描かずに戻る（IMP-230）。ここで「読み込み済みでなければ戻る」と、
// 図が原文のまま残る（v1.0.0 には世代が無く起きなかった）。読み込み中なら同じ読み込みを待ち
// （drawing.js の loadScript）、鍵の合うブロックが無ければ資産を読まずに戻る（drawMermaid。NFR-013）。
//
// **描き直す図のブロックは、描き終えるまで高さを保つ**（DSP-370。drawing.js の holdHeight）。
export async function redrawMermaid(root, gen = startDrawing()) {
  for (const block of ownMermaidBlocks(root)) {
    const rendered = block.querySelector(".mermaid-rendered");
    // **編集欄を開いているブロックは飛ばす**（FR-140 の表の「保ったまま」。IMP-264。取り消したら codeedit.js が描き直す）
    if (!rendered || block.classList.contains("is-code-editing")) continue;

    holdHeight(block);
    const pre = document.createElement("pre");
    pre.className = "mermaid-source";
    pre.textContent = ownSource(block) ?? "";
    rendered.replaceWith(pre);
  }

  await drawMermaid(root, gen);
}

// drawMath は数式を描画する（MD-060, IMP-232）。
//
// **auto-render を使わない。** Go 側が `.math-inline` / `.math-block` として
// 範囲を確定させており（IMP-113）、デリミタ走査は不要かつ有害である。
export function drawMath(root) {
  const targets = [
    ...root.querySelectorAll(".math-inline:not([data-rendered]), .math-block:not([data-rendered])"),
  ];
  if (targets.length === 0) return Promise.resolve();

  return ensureKaTeX().then(() => {
    for (const element of targets) {
      const source = element.textContent; // Go 側が入れた TeX ソース
      element.dataset.rendered = "1";

      // 要素ごとに呼ぶため、1 つの失敗が他へ波及しない。
      // throwOnError: false により、失敗時は元のソースが赤字で残る（DSP-271）。
      //
      // **errorColor を渡さないと KaTeX 既定の #cc0000 が
      // インラインスタイルで入り、CSS から上書きできない。** トークンを
      // 参照する式を渡し、テーマに追従させる（DSP-271）。
      window.katex.render(source, element, {
        displayMode: element.classList.contains("math-block"),
        throwOnError: false,
        errorColor: "var(--danger-fg)",
        trust: false, // NFR-030
      });
    }

    // **数式の要素の中身は描画結果へ置き換わる**（IMP-232）。描く前に包んだハイライトは
    // DOM から外れるため、検索の状態を合わせる（IMP-241, BUG-017）。
    for (const element of targets) syncHits(element);
  });
}

async function drawOne(pre, gen) {
  const block = pre.closest(".code-block");

  try {
    // 呼び出し元が鍵の合うブロックに絞っているため、ownSource は文字列を返す。保存のための描き直しと重ねない
    const drawn = await inMermaidTurn(() => renderOnce(ownSource(block) ?? ""));

    // **描いている間に世代が変わっていれば、DOM へ反映しない**（IMP-230）。
    if (!isCurrentDrawing(gen)) return;

    const holder = document.createElement("div");
    holder.className = "mermaid-rendered";
    // 編集欄を開いている間に描き終えたら、置き換える原文と同じく隠したままにする（IMP-264。取り消したら戻す）
    holder.hidden = pre.hidden;

    pre.replaceWith(holder);
    try {
      mountDiagram(holder, drawn);
    } catch (error) {
      holder.replaceWith(pre); // ラベルを差し込めなければ、文字の無い図を残さず、原文と理由を出す（FR-023）
      throw error;
    }

    const stale = block.querySelector(".mermaid-error");
    if (stale) stale.remove();
    // 描き終えた図を知らせる（IMP-230, IMP-228）。**成功・失敗のどちらでも**、世代が今のときだけ。
    settleDiagram(block);
  } catch (error) {
    if (isCurrentDrawing(gen)) {
      showBlockError(block, error);
      settleDiagram(block);
    }
  }
}

// settleDiagram は図 1 つを描き終えた（成功・失敗）ことを知らせる（IMP-230, IMP-228）。**描き直しの間に保っていた
// 高さを先に解く**（DSP-370）——原寸表示の判定は図の本来の配置で測る。
function settleDiagram(block) {
  releaseHeight(block);
  onDiagramSettled(block);

  // **検索が開いていれば、件数とハイライトを実際の DOM へ合わせる**（IMP-241, BUG-017）。
  // 描き終えた図の原文は DOM から外れており、そのままでは件数だけが残る。
  syncHits(block);
}

// showBlockError はコードブロックの上にエラー内容を添える（FR-023, DSP-270）。
//
// 元のソースはコードブロックのまま残す。文言は Mermaid が返す英語をそのまま
// 出す。利用者向けの定型文ではなく、原因の手掛かりだからである。
function showBlockError(block, error) {
  const stale = block.querySelector(".mermaid-error");
  if (stale) stale.remove();

  const line = document.createElement("p");
  line.className = "mermaid-error";
  // **1 行目だけを出す**（IMP-231。4.168.0）。Mermaid 13 の文言は、2 行目から原文の抜き書きと `^` の印が続く——すぐ下に
  // 原文が出ており、1 行につなげると読みにくい
  line.textContent = (error && error.message ? error.message : String(error)).split("\n")[0];
  // 編集欄を開いている間は隠す（取り消したときに codeedit.js が見せる。IMP-264）
  line.hidden = block.classList.contains("is-code-editing");
  block.insertBefore(line, block.firstChild);
}

// ownMermaidBlocks は鍵の合う Mermaid のブロックを文書の順に返す（IMP-230, IMP-231）。
function ownMermaidBlocks(root) {
  return [...root.querySelectorAll(".code-block[data-mermaid]")].filter((block) => isOwnRef(block, "mermaid"));
}
