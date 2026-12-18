// lazy.js — Mermaid・KaTeX・PlantUML・WaveDrom の遅延ロード（NFR-013, AR-021, IMP-230〜234）。
//
// 読み込みは frontend/vendor/ への相対パスで行う。**外部 URL を参照しない**（AR-020）。
// 一度読み込んだら state.lazy に記録し、以降は読み直さない。**読み込み中の資産は、その読み込みを待つ**
// （drawing.js の loadScript / loadStyle。同じ資産を 2 度実行しない）。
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

import { holdHeight, isCurrentDrawing, loadScript, loadStyle, nextDiagramId, releaseHeight, sourcePre, startDrawing } from "./drawing.js";
import { onAllDiagramsSettled, onDiagramSettled } from "./media.js";
import { drawPlantUML, redrawPlantUML } from "./puml.js";
import { drawWaveDrom, redrawWaveDrom } from "./wave.js";
import { isOwnRef, ownSource } from "./refs.js";
import { syncHits } from "./search.js";
import { closeSheets } from "./sheets.js";
import { state } from "./state.js";
import { S } from "./strings.js";
import { afterRendering, guardMeasuring, viewBoxMatchesContent } from "./freshmeasure.js";
import { githubLabels, githubLabelsText } from "./ghlabels.js"; // GitHub view のラベルの絞り込み（IMP-231。4.160.0）

export { ensurePlantUML, drawPlantUML, redrawPlantUML, renderPlantUMLImage } from "./puml.js";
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

// GitHub の図を描くページの設定（IMP-231, DSP-024。2026-12-13 に確かめ、2026-12-16 に neo と余白を確かめ直した）。GitHub view の
// ときだけ足す。**値は DSP-024 の表と対で直す**（GitHub が変わったら追いかけるのは GitHub view だけ。MD-002）。
// **シーケンス図の 3 つの太さは、描く文字の太さ（400）と同じ "normal" を書いて、Mermaid が測った値の控えの鍵を既定の表示と
// 分ける**（4.160.0。BUG-091）。GitHub view の間は、文字を測る一時の SVG に GitHub の図のページの書体を当てる（github.css）。
// 控えの鍵に書体は入らないため、分けないと、先に描いた表示の値が使われる（4.147.0 で「書体を替えても効かない」と見た理由）。
const GITHUB_DIAGRAM = {
  flowchart: { diagramPadding: 48 },
  sequence: { diagramMarginY: 40, messageFontWeight: "normal", noteFontWeight: "normal", actorFontWeight: "normal" },
  gantt: { useWidth: 1200 },
  pie: { useWidth: 1200 },
};


const MERMAID_JS = "vendor/mermaid/mermaid.min.js";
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
  if (!state.lazy.mermaid) {
    await loadScript(MERMAID_JS);
    state.lazy.mermaid = true;
  }
  initMermaid(state.theme);
}

// renderMermaidImage は図の PNG 保存のための描き直し（FR-123, IMP-231, IMP-255。4.116.0）。保存の色（theme: light /
// dark）で initialize し直して描き、**SVG の文字列を返したうえで表示中のテーマの設定へ戻す**。本文には入れず、
// onDiagramSettled / syncHits / onAllDiagramsSettled を呼ばず、描画の世代を進めない（本文の描画ではない）。
// 呼ぶのは色が表示中のテーマと違うときだけ（IMP-255）。描けなければ例外（呼び出し側は png-create）。
export async function renderMermaidImage(source, theme) {
  if (!state.lazy.mermaid) {
    await loadScript(MERMAID_JS);
    state.lazy.mermaid = true;
  }
  return inMermaidTurn(async () => {
    initMermaid(theme);
    try {
      // 本文の図と同じく renderOnce（描く間の測定を守る。IMP-231）。保存の図は本文に入れないため、
      // 2 段目（描画が済んだ後の確かめ）は行わない
      const { svg } = await renderOnce(source);
      return state.gitHubView ? githubLabelsText(svg) : svg; // 表示中の図と同じにラベルを絞る（4.160.0。BUG-091）
    } finally {
      initMermaid(state.theme);
    }
  });
}

// renderOnce は図を 1 回描く。**描く間だけ、測定を guardMeasuring で包む**（IMP-231。古い形が返る WebView2 の BUG-082 と、
// 表示スケールの誤差の BUG-083。freshmeasure.js）。**順番待ち（inMermaidTurn）の中で呼ぶ**——initialize と render の組を
// 崩さず、包みが 2 つの描画で重ならない。id は描くたびに新しくし、Mermaid が body に残す作業用の要素を片付ける（画面の
// 要素であり、文書の id（user-content- で始まる。AR-053）とは重ならない）。
async function renderOnce(source) {
  const id = nextDiagramId("mermaid");
  const restore = guardMeasuring();
  try {
    return await window.mermaid.render(id, source);
  } finally {
    restore();
    const leftover = document.getElementById(`d${id}`);
    if (leftover) leftover.remove();
  }
}

// initMermaid は Mermaid をテーマ（light / dark）に合わせて初期化する。設定の残りは本文と保存で同じにする（IMP-231）。
function initMermaid(theme) {
  window.mermaid.initialize(mermaidConfig(theme, state.gitHubView));
}

// mermaidConfig は mermaid.initialize の設定を組み立てる（IMP-231。4.131.0）。本文の描画・テーマの描き直し・GitHub view の
// 切り替え・PNG 保存のための描き直しのすべてがこれを使う。**既定の表示と GitHub view で違うのは look と GITHUB_DIAGRAM だけ**
// （MD-080, DSP-024。設定の外では、ラベルの絞り込み（githubLabels）と、github.css の図の枠と測るときの書体。4.160.0）。
// securityLevel は GitHub の antiscript に合わせない（MD-081。同梱の Mermaid では strict と同じ動き）。シーケンス図の行の間隔は
// 4.160.0 から合わせる（GITHUB_DIAGRAM の太さと github.css の書体。BUG-091。4.147.0 では合わせていなかった）。
function mermaidConfig(theme, gitHubView) {
  // securityLevel は strict 固定（MD-081）。図の定義からスクリプトや
  // クリックハンドラが実行されないようにする。
  //
  // **dompurifyConfig の SANITIZE_NAMED_PROPS を落とさない**（IMP-231, AR-053）。図のラベルには
  // 書き手が HTML を書け（`A["<span id='tooltip'>x</span>"]`）、strict でもその id は SVG の中に
  // 残り、画面の要素（#tooltip）や同梱資産の決め打ち（#status）を乗っ取る（BUG-011）。
  // この設定で DOMPurify が id / name を user-content- 付きへ書き換える（Mermaid 11.17.2 で実測）。
  // 資産を更新したら描画スモーク（BR-054）でこれが効いていることを確かめる。
  //
  // **look を省かない**（MD-080, DSP-270, BUG-021）。Mermaid 12.0.0 から図種別ごとの既定が
  // neo になり、すべてのノードに灰色の影と枠のグラデーションが付く（Dark では光のにじみに見える）。
  // 省くと同梱資産の更新だけで見た目が変わる。**既定の表示は classic に固定し、GitHub view では GitHub に合わせる**（いまは
  // neo。BUG-047。4.131.0）。GitHub が変わったら GitHub view の側と描画スモークの期待値（scripts/smoke の githubLook）を変える。
  return {
    startOnLoad: false,
    securityLevel: "strict",
    theme: theme === "dark" ? "dark" : "default",
    look: gitHubView ? "neo" : "classic",
    dompurifyConfig: { SANITIZE_NAMED_PROPS: true },
    ...(gitHubView ? GITHUB_DIAGRAM : {}),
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

// dismissDiagramTooltip は、root の中のノードが出している Mermaid のツールチップ（click の説明）を消す（IMP-231。
// BUG-059）。**図を画面から取り除く・動かす前に呼ぶ。** 消す処理は Mermaid がノードの mouseout に付けており、ノードが
// 無くなると届かず、ツールチップだけが画面に残る。Mermaid は出しているノードに hover のクラスを付ける。
// **要素（body の末尾の .mermaidTooltip）は削除しない**——残った図が古い要素を持ち続け、二度と出なくなる。
export function dismissDiagramTooltip(root) {
  for (const node of root.querySelectorAll("g.hover")) {
    node.dispatchEvent(new MouseEvent("mouseout", { bubbles: true }));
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
    dismissDiagramTooltip(rendered);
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
    const { svg, bindFunctions } = await inMermaidTurn(() => renderOnce(ownSource(block) ?? ""));

    // **描いている間に世代が変わっていれば、DOM へ反映しない**（IMP-230）。
    if (!isCurrentDrawing(gen)) return;

    const holder = document.createElement("div");
    holder.className = "mermaid-rendered";
    // **Go を経由しない文字列を innerHTML へ渡す唯一の箇所**（IMP-220 の例外）。
    // Mermaid が securityLevel: 'strict' で自ら無害化したうえで返す SVG であり、
    // これ以外に図を DOM へ入れる手段がない。
    holder.innerHTML = svg;
    // GitHub view の間は、ラベルのタグを GitHub の図のページと同じ許可リストで絞る（IMP-231。4.160.0。BUG-091）
    if (state.gitHubView) githubLabels(holder);
    // 編集欄を開いている間に描き終えたら、置き換える原文と同じく隠したままにする（IMP-264。取り消したら戻す）
    holder.hidden = pre.hidden;

    pre.replaceWith(holder);
    if (bindFunctions) bindFunctions(holder);

    const stale = block.querySelector(".mermaid-error");
    if (stale) stale.remove();
    // 描き終えた図を知らせる（IMP-230, IMP-228）。**成功・失敗のどちらでも**、世代が今のときだけ。
    settleDiagram(block);
    // 描画が済んだ後に、仕上がりを確かめる（2 段目。BUG-082）。**待たない**——文書の描画を止めない
    verifyLayout(block, holder, gen);
  } catch (error) {
    if (isCurrentDrawing(gen)) {
      showBlockError(block, error);
      settleDiagram(block);
    }
  }
  // 失敗時に Mermaid が body に残す作業用の要素は、renderOnce が描くたびに片付ける
}

// pendingChecks は、まだ済んでいない 2 段目の確かめ（whenLayoutVerified が待つ）。
const pendingChecks = new Set();

// verifyLayout は、描画が済んだ後に、Mermaid が描く途中に決めた枠と表示されている中身がそろっているかを確かめる
// （2 段目。IMP-231, MD-080。BUG-082。freshmeasure.js の viewBoxMatchesContent）。**そろっていなければ、崩れた図を
// 出さない**——原文の pre に戻し、理由を添えて（FR-023, DSP-270）、描き終えた知らせをもう一度出す（原寸表示・拡大・
// PNG 保存のボタンが外れる。onDiagramSettled）。1 段目（withFreshBBox）が効いていれば、ここで見つかることは無い。
// 見つかったら、1 段目でも防げない別の破れ方である。世代が変わった・器が外れた・編集欄で隠れている・拡大画面へ移って
// いる図は確かめない。
// **自動では描き直さない**（同じ環境ではたいてい同じく崩れる。一時の乱れなら F5 で直るため、理由の文で F5 を勧める）。
// テーマの切り替えでも描き直さず、次の文書の描画（F5 を含む）でもう一度描く（DSP-370, IMP-231）。
function verifyLayout(block, holder, gen) {
  const check = afterRendering().then(() => {
    if (!isCurrentDrawing(gen) || !holder.isConnected || holder.hidden) return;
    const svg = holder.querySelector(":scope > svg");
    if (!svg || viewBoxMatchesContent(svg)) return;

    dismissDiagramTooltip(holder);
    closeSheets(["pngpanel"]); // 待つ間に開いた保存の枚から、崩れた図を保存させない
    holder.replaceWith(sourcePre("mermaid-source", ownSource(block) ?? "")); // 行番号が読む行の包みも付ける（IMP-267）
    showBlockError(block, new Error(S.mermaidMisLaid));
    settleDiagram(block);
  });
  pendingChecks.add(check);
  check.finally(() => pendingChecks.delete(check));
}

// whenLayoutVerified は、いま予約されている 2 段目の確かめがすべて済むと解決する（描画スモークが待つ。BR-054）。
export function whenLayoutVerified() {
  return Promise.all([...pendingChecks]);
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
  line.textContent = error && error.message ? error.message : String(error);
  // 編集欄を開いている間は隠す（取り消したときに codeedit.js が見せる。IMP-264）
  line.hidden = block.classList.contains("is-code-editing");
  block.insertBefore(line, block.firstChild);
}

// ownMermaidBlocks は鍵の合う Mermaid のブロックを文書の順に返す（IMP-230, IMP-231）。
function ownMermaidBlocks(root) {
  return [...root.querySelectorAll(".code-block[data-mermaid]")].filter((block) => isOwnRef(block, "mermaid"));
}
