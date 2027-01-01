// lazy.js — Mermaid・KaTeX・PlantUML・WaveDrom の遅延ロード（NFR-013, AR-021, IMP-230〜234）。
//
// 読み込みは frontend/vendor/ への相対パスで行う。**外部 URL を参照しない**（AR-020）。
// 一度読み込んだら state.lazy に記録し、以降は読み直さない。**読み込み中の資産は、その読み込みを待つ**
// （drawing.js の loadScript / loadStyle。同じ資産を 2 度実行しない。Mermaid は ES モジュールなので import() が受け持つ）。
//
// 呼び出し側（viewer.js）が doc.needsMermaid / doc.needsKaTeX を見て呼ぶ。**この条件分岐が NFR-013 の実体である。**
//
// **PlantUML は puml.js に、WaveDrom は wave.js に分けた**（400 行の目安。IMP-011）。**呼び出し側はこのモジュールだけを
// import する**——PlantUML と WaveDrom の関数もここから再 export する（IMP-230 の export の置き場所）。
// 図の器の連番・描画の世代・資産の読み込みは、3 つが使う drawing.js にある。
//
// **描くのは鍵の合う図のブロックだけであり、描く原文は ownSource から取る**（IMP-230, IMP-260）。
// `class="code-block"` と `data-mermaid` / `data-plantuml` / `data-wavedrom` / `data-source` は生 HTML でも書ける。
// 属性で選ぶと、Go 側の取り込み指令の検査（MD-084, IMP-119）を通っていない PlantUML が処理系へ
// 渡り、PlantUML を含まない文書でも資産を読む（NFR-013, NFR-030, BUG-014）。**鍵の合わないブロックは HTML のまま残し、理由も書かない。**

import { isCurrentDrawing, loadScript, loadStyle, nextDiagramId, putUp, releaseHeight, sourcePre, startDrawing, takeDown } from "./drawing.js";
import { onAllDiagramsSettled, onDiagramSettled } from "./media.js";
import { drawPlantUML, redrawPlantUML } from "./puml.js";
import { drawWaveDrom, redrawWaveDrom } from "./wave.js";
import { isOwnRef, ownSource } from "./refs.js";
import { syncHits } from "./search.js";
import { diagramLook, state } from "./state.js";
import { drawShadows, githubLinks, hasGradientLink } from "./diagramfix.js"; // 描いた後の影の直し（IMP-231。4.186.0）
import { fixGanttLinks } from "./linkcolor.js"; // 地に沈むリンクの文字（IMP-231。4.331.0）
import { spaceMathML } from "./githubmath.js"; // MathML の空き（IMP-232。4.305.0）
import { githubEdgeBoxes, githubLabels } from "./ghlabels.js"; // GitHub の見た目の図の、描いた後の手当て（IMP-231。4.160.0・4.168.0）
import { effectiveStyle, hasOwnStyle, labelFixes, mermaidConfig, needsParse } from "./mermaidstyle.js"; // 渡す設定（IMP-235。4.169.0）
import { themeColor } from "./util.js";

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

// switchDiagramStyle は、図の見た目の設定が変わった種類（kinds。'mermaid' / 'plantuml' / 'wavedrom'）だけを描き直す（FR-073,
// IMP-230, IMP-256。4.169.0）。**ほかの種類は、まだ描いていないものだけを続けて描く**——描画の世代が進んで、描いている途中の
// ものが止まるためである。重い PlantUML の図を、Mermaid の設定を変えただけで描き直さない（NFR-012）。知らせは drawDiagrams と同じ。
export async function switchDiagramStyle(root, kinds, gen = startDrawing()) {
  await Promise.allSettled([
    kinds.includes("mermaid") ? redrawMermaid(root, gen) : drawMermaid(root, gen),
    kinds.includes("plantuml") ? redrawPlantUML(root, gen) : drawPlantUML(root, gen),
    kinds.includes("wavedrom") ? redrawWaveDrom(root, gen) : drawWaveDrom(root, gen),
  ]);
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
  initMermaid();
}

// loadMermaid は Mermaid を 1 度だけ読む。**読み込みの途中で重なっても、import() が同じモジュールを返す**。読めなければ
// 例外のまま返し、次に描くときに読み直す（import() は、失敗したファイルを取り直す）。
async function loadMermaid() {
  if (state.lazy.mermaid) return;
  mermaid = (await import(MERMAID_JS)).default;
  state.lazy.mermaid = true;
}

// renderMermaidImage は図の PNG 保存のための描き直し（FR-123, IMP-231, IMP-255。4.116.0）。保存の色（theme: light /
// dark）で initialize し直して描き、**SVG の文字列を返したうえで表示中のテーマの設定へ戻す**。**見た目は表示中のものと同じ**で
// （state から読む。FR-073）、替えるのは明暗だけとする。本文（#markdown）には入れず、onDiagramSettled / syncHits / onAllDiagramsSettled を呼ばず、描画の世代を進めない（本文の描画ではない）。
// 呼ぶのは色が表示中のテーマと違うときだけ（IMP-255）。描けなければ例外（呼び出し側は png-create）。
//
// **Mermaid 13 の SVG の文字列には、ラベルの中身が無い**（mountDiagram）。画面の外の見えない器に入れてラベルを差し込み、
// 文字列に戻す。
export async function renderMermaidImage(source, theme) {
  await loadMermaid();
  return inMermaidTurn(async () => {
    const host = document.createElement("div");
    host.className = "mermaid-offscreen";
    try {
      const drawn = await renderOnce(source, theme);
      document.body.appendChild(host);
      mountDiagram(host, drawn);
      return new XMLSerializer().serializeToString(host.querySelector(":scope > svg"));
    } finally {
      host.remove();
      initMermaid();
    }
  });
}

// renderOnce は図を 1 回描く（本文の図・描き直し・PNG 保存のすべてがここを通る。IMP-231）。**順番待ち（inMermaidTurn）の中で
// 呼ぶ**——initialize と render の組を崩さない。id は描くたびに新しくする（画面の要素であり、文書の id（user-content- で
// 始まる。AR-053）とは重ならない）。
//
// **設定は図ごとに変わりうる**（グラフか・図が自分で見た目を書いているか。IMP-235）ので、1 枚ごとに initialize する。
// 戻り値には、当てた見た目（look）を添える（mountDiagram が使う）。構文エラーの図は、調べられなくてもそのまま描かせ、
// Mermaid の理由を出す（FR-023）。
async function renderOnce(source, theme = state.theme) {
  const setting = { style: state.mermaidTheme, color: state.mermaidColor };
  let parsed = null;
  if (!state.gitHubView && needsParse(setting)) parsed = await mermaid.parse(source, { suppressErrors: true });

  const look = { dark: theme === "dark", ...effectiveStyle(setting, state.gitHubView, hasOwnStyle(parsed)), type: parsed ? parsed.diagramType : "" };
  const draw = (flat) => {
    mermaid.initialize(mermaidConfig({ ...look, flat }));
    return mermaid.render(nextDiagramId("mermaid"), source);
  };
  const drawn = await draw(false);
  // GitHub の見た目で、URL を付けたノードの枠にグラデーションが付いたら、1 色の枠を写す元を、もう一度描く（BUG-236。4.322.0）
  const plain = look.style === "github" && hasGradientLink(drawn.svg) ? (await draw(true)).svg : "";
  return { ...drawn, look, plain };
}

// mountDiagram は、描いた図を器へ入れる（IMP-231。4.168.0）。**入れた後に bindFunctions を必ず呼ぶ**——Mermaid 13 の SVG の
// 文字列には、HTML のラベルの置き場所だけがあり、無害化した中身はこの関数が差し込む。呼ばないと、ラベルの無い図になる。
// **器は、呼ぶ前に画面の木につないでおく**（Mermaid が器の中の要素を探し、差し込む）。
// GitHub の見た目（GitHub view か、見た目の設定が GitHub。FR-073）では、差し込んだ**後に**、ラベルのタグを GitHub の許可リストで
// 絞り、線のラベルの箱の枠と、GitHub には無い影を外す（BUG-091, BUG-117）。器の is-github は、枠の最低の高さに使う（github.css。
// IMP-235）。**影の置き換え（BUG-118）は、どの見た目でも最後に行う。**
function mountDiagram(holder, { svg, bindFunctions, look, plain }) {
  // **Go を経由しない文字列を innerHTML へ渡す唯一の箇所**（IMP-220 の例外）。Mermaid が securityLevel: 'strict' で
  // 自ら無害化したうえで返す SVG であり、これ以外に図を DOM へ入れる手段がない。
  holder.innerHTML = svg;
  if (bindFunctions) bindFunctions(holder);
  // 変数では色を分けられない文字（IMP-235 の labelFixes）。HTML のラベルは color、SVG の文字は fill で描かれる
  for (const { selector, color, outside } of labelFixes(look)) {
    for (const label of holder.querySelectorAll(selector)) {
      if (!outside || isOutsideLabel(label)) Object.assign(label.style, { color, fill: color });
    }
  }
  const drawn = holder.querySelector(":scope > svg");
  if (look.style === "github") {
    holder.classList.add("is-github");
    githubLabels(holder);
    githubEdgeBoxes(holder);
    githubLinks(drawn, themeColor(look.dark ? "dark" : "light", "--accent-fg"), plain);
  } else {
    fixGanttLinks(drawn, look.dark); // GitHub の見た目では替えない（MD-092）
  }
  drawShadows(drawn);
}

// isOutsideLabel は、フローチャートの部品の文字が、塗った箱の外にあるかを返す（IMP-235 の labelFixes）。箱の無い形（text・
// brace など。はじめの形の塗りが none）・絵の名前（image と、形の無いもの）・絵の箱の上下に出る名前（icon）がそうなる。**SVG の
// 中の位置の属性で見る**——描いた大きさは、編集欄を開いて隠している間は 0 になる。**click を付けた部品は作りが違う**（BUG-242）
// ——URL を付けると形と名前が a の中に入り、説明を付けると title が前に入る。
function isOutsideLabel(label) {
  const parts = [...label.closest(".node").querySelectorAll(":scope > :not(a, title), :scope > a > :not(title)")];
  const shape = parts[0];
  if (shape.contains(label) || shape.localName === "image" || shape.getAttribute("fill") === "none") return true;
  // 円か四角の上下の端。ほかの形は、名前が中にあるので 0 のまま
  const [y, height, cy, r] = ["y", "height", "cy", "r"].map((name) => Number(shape.getAttribute(name)) || 0);
  const [from, to] = r > 0 ? [cy - r, cy + r] : [y, y + height];
  const place = parts.find((part) => part.contains(label)).getAttribute("transform") || "";
  const top = Number(/translate\([^,]+,\s*([-\d.]+)\)/.exec(place)?.[1] ?? 0);
  const bottom = top + (Number(label.closest("foreignObject")?.getAttribute("height")) || 0);
  return to > from && (top >= to || bottom <= from);
}

// initMermaid は Mermaid を、表示中のテーマと見た目の設定で初期化する（IMP-231, IMP-235）。図ごとの違いは renderOnce が足す。
function initMermaid() {
  const look = effectiveStyle({ style: state.mermaidTheme, color: state.mermaidColor }, state.gitHubView, false);
  mermaid.initialize(mermaidConfig({ dark: state.theme === "dark", ...look }));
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
// 追随する。読み込めなかった資産の読み直しは、次の文書の描画（F5 を含む）で行う。**描き終えた図も描かない**——コードの表示の間は、
// 器を隠して原文を見せている（FR-124）。
export async function drawMermaid(root, gen = startDrawing()) {
  const targets = ownMermaidBlocks(root)
    .filter((block) => !block.querySelector(":scope > :is(.mermaid-error, .mermaid-rendered)"))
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
// **描き直す図のブロックは、描き終えるまで高さを保つ**（DSP-370。drawing.js の takeDown）。コードの表示の図は、原文を見せたまま、
// 隠れている器の中で描き直す（FR-124）。
export async function redrawMermaid(root, gen = startDrawing()) {
  for (const block of ownMermaidBlocks(root)) {
    const rendered = block.querySelector(".mermaid-rendered");
    // **編集欄を開いているブロックは飛ばす**（FR-140 の表の「保ったまま」。IMP-264。取り消したら codeedit.js が描き直す）
    if (!rendered || block.classList.contains("is-code-editing")) continue;

    takeDown(block, rendered, () => sourcePre("mermaid-source", ownSource(block) ?? ""));
  }

  await drawMermaid(root, gen);
}

// drawMath は数式を描画する（MD-060, IMP-232）。
//
// **auto-render を使わない。** Go 側が `.math-inline` / `.math-block` として
// 範囲を確定させており（IMP-113）、デリミタ走査は不要かつ有害である。
//
// **GitHub view の間に文字で出しているもの（data-as-text。IMP-269）は描かない。** KaTeX を待つ間に切り替わりうるので、描いてよいかは
// 読み終えてから確かめる——先に決めると、`$` を含む文字を TeX ソースとして描く（BUG-143）。**描く相手には、始めるときに集めたものも
// 入れる**——待つ間に拡大画面へ移った表（IMP-259）の中の数式は、root の外にある（BUG-234。4.320.0）。
export function drawMath(root) {
  const UNDRAWN = ":is(.math-inline, .math-block):not([data-rendered], [data-as-text])";
  const undrawn = () => [...root.querySelectorAll(UNDRAWN)];
  const first = undrawn();
  if (first.length === 0) return Promise.resolve();

  return ensureKaTeX().then(() => {
    const targets = [...new Set([...first, ...undrawn()])].filter((element) => element.isConnected && element.matches(UNDRAWN));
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
        displayMode: isDisplayMath(element),
        throwOnError: false,
        errorColor: "var(--danger-fg)",
        trust: false, // NFR-030
      });
      spaceMathML(element);
    }

    // **数式の要素の中身は描画結果へ置き換わる**（IMP-232）。描く前に包んだハイライトは
    // DOM から外れるため、検索の状態を合わせる（IMP-241, BUG-017）。
    for (const element of targets) syncHits(element);
  });
}

// isDisplayMath は、数式を独立した行に大きく描くか。段落の途中のものと、リストなどの中のブロックは Go の付けた印（data-display。IMP-113,
// IMP-146）で決め、default は既定の表示の間だけにする（GitHub は文の中に描く。MD-003）。
function isDisplayMath(element) {
  const { display } = element.dataset;
  if (display === "default") return !state.gitHubView;
  return display === "block" || element.classList.contains("math-block");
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
    holder.dataset.drawnLook = diagramLook();

    putUp(pre, holder);
    try {
      mountDiagram(holder, drawn);
    } catch (error) {
      if (pre.isConnected) holder.remove();
      else holder.replaceWith(pre); // ラベルを差し込めなければ、文字の無い図を残さず、原文と理由を出す（FR-023）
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
