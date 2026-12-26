// wave.js — WaveDrom の遅延ロードと描画（FR-150, FR-151, MD-088〜MD-091, NFR-013, IMP-230, IMP-234, DSP-274。4.131.0）。
//
// **呼び出し側は lazy.js を通す**（lazy.js が ensureWaveDrom / drawWaveDrom / redrawWaveDrom / renderWaveDromImage と
// sourceElement（waveDromSource の名前で）を再 export する。IMP-200）。**lazy.js を import しない。**
// 大きさの見積もり・スキン・色の置き換えは waveskin.js（純粋な関数。描画スモークが直接読む）。
//
// **WaveDrom の使い方の説明のとおりに組み込まない**（MD-089, NFR-030）。標準の読み取り（eva）は原文を JavaScript として
// 実行する。ここでは:
//
//   1. 原文は同梱の JSON5 で読む（式や関数は構文エラーになり、実行されない）
//   2. 使う WaveDrom の関数は renderAny と onml.stringify の 2 つだけ（ProcessAll・eva・RenderWaveForm・EditorRefresh を
//      呼ばない。呼び出しはこのモジュールに閉じ込める）
//   3. 作った SVG は data: URL の <img> で出す（**innerHTML や DOMParser で画面の DOM に入れない**。画像の中ではスクリプトも
//      リンクも外部の読み込みも働かず、SVG の `text { … }` の規則や多数の id が本文とほかの図に効かない）
//
// **描くのは鍵の合う図のブロックだけであり、描く原文は ownSource から取る**（IMP-230, IMP-260, BUG-014）。

import { holdHeight, isCurrentDrawing, loadScript, releaseHeight, sourcePre, startDrawing } from "./drawing.js";
import { onDiagramSettled } from "./media.js";
import { isOwnRef, ownSource } from "./refs.js";
import { syncHits } from "./search.js";
import { diagramLook, state } from "./state.js";
import { S } from "./strings.js";
import { themeCanvasColor } from "./util.js";
import { diagramKind, exceedsDrawn, exceedsLimits, MAX_SOURCE, monoShape, recolor, SHAPES, skinFor } from "./waveskin.js";

// **JSON5 → WaveDrom → スキン 5 つの順に読む**（IMP-234）。どれも <script> でグローバル（window.JSON5 / window.wavedrom /
// window.WaveSkin）に置かれる。固定の id を探さないことは 3.11.1 の配布物のソースで確かめた（BR-043 の domids）。
const WAVE_FILES = [
  "vendor/json5/index.min.js",
  "vendor/wavedrom/wavedrom.unpkg.min.js",
  ...["dark", "narrow", "narrower", "narrowerer", "lowkey"].map((name) => `vendor/wavedrom/skins/${name}.js`),
];

// 信号の名前の書体（WaveDrom のスキンの text と同じ書体と大きさ。MD-088 の全角の名前）
const NAME_FONT = "11pt Helvetica";

// 矢じりの向きを決めさせるために、曲線の制御点をずらす割合（aimArrows。BUG-130）
const AIM_SHIFT = 0.001;

// 名前の幅を測る canvas の文脈（初めて要るときに作る）
let nameContext = null;

// ensureWaveDrom は資産を読み込む（IMP-230, IMP-234）。どれかのファイルを読み込めないか、読み込んでも window.JSON5 /
// window.wavedrom / window.WaveSkin が無ければ偽を返す。**読み込み中なら同じ読み込みを待つ**（drawing.js の loadScript）。
export async function ensureWaveDrom() {
  try {
    for (const file of WAVE_FILES) await loadScript(file);
  } catch {
    return false;
  }
  state.lazy.wavedrom = Boolean(window.JSON5 && window.wavedrom && window.WaveSkin);
  return state.lazy.wavedrom;
}

// drawWaveDrom は鍵の合うブロックのうち、原文が出ていて理由（.wavedrom-error）の無いものを描く（IMP-220 の手順 8, IMP-234）。
//
// **条件を付けずに呼んでよい。** 描くものが無ければ資産を読まずに戻る（MD-090, NFR-013）。**「描くもの」は鍵の合う
// ブロックで数える**——生 HTML の偽のブロックだけの文書で資産を読まない（BUG-014）。
//
// **GitHub view の間の Markdown の文書では描かず、資産も読まず、知らせも出さない**（FR-072, IMP-230）。WaveDrom ファイルでは
// 描く（MD-091）。
//
// gen は描画の世代（drawing.js の startDrawing）。文書の描画では Mermaid・PlantUML と同じ番号を渡す。省くと自分で世代を
// 進める（描画スモークのように単独で呼ぶ場合）。**描画は逐次で、待ち時間を持たない**（1 枚 3〜24 ミリ秒）。
export async function drawWaveDrom(root, gen = startDrawing()) {
  // テーマの描き直しで固定した高さは解く（描き直しの途中に GitHub view を入れたとき。IMP-230。4.149.0）
  if (state.gitHubView && state.doc && state.doc.kind === "markdown") return void ownWaveDromBlocks(root).forEach(releaseHeight);

  const targets = ownWaveDromBlocks(root)
    .filter((block) => !block.querySelector(":scope > .wavedrom-error"))
    .map((block) => block.querySelector(":scope > pre.wavedrom-source"))
    .filter((pre) => pre !== null);
  if (targets.length === 0) return;

  const loaded = await ensureWaveDrom();
  if (!isCurrentDrawing(gen)) return;

  if (!loaded) {
    // **図を 1 つも描かない場合も、ブロックそれぞれについて知らせる**（IMP-230。MD-088 の 4 つ目の理由）
    for (const pre of targets) {
      const block = pre.closest(".code-block");
      showWaveDromError(block, S.waveFailed);
      settleDiagram(block);
    }
    return;
  }

  // 矢印の上の文字の下敷きの色（テーマの --canvas-default。値を書き写さない。DSP-274）
  const canvas = themeCanvasColor(state.theme);
  for (const pre of targets) {
    // **世代が変われば残りを描かない**（IMP-230）
    if (!isCurrentDrawing(gen)) return;
    if (pre.isConnected) await drawOneWaveDrom(pre, gen, canvas);
  }
}

// redrawWaveDrom はテーマの切り替えで、描けた図を描き直す（IMP-243, FR-070）。描けなかった図は描き直さない（同じ原文
// からは描けない。DSP-370）。**編集欄を開いているブロックは飛ばす**（IMP-264。取り消したら codeedit.js が描き直す）。
//
// **描き直す図のブロックは、描き終えるまで高さを保つ**（DSP-370。drawing.js の holdHeight）。図を原文へ戻してから、
// 原文の出ているブロックを drawWaveDrom で描く。
export async function redrawWaveDrom(root, gen = startDrawing()) {
  if (state.gitHubView && state.doc && state.doc.kind === "markdown") return; // 隠している図は描き直さない（IMP-243, IMP-269）
  for (const block of ownWaveDromBlocks(root)) {
    const rendered = block.querySelector(":scope > .wavedrom-rendered");
    if (!rendered || block.classList.contains("is-code-editing")) continue;

    holdHeight(block);
    rendered.replaceWith(sourceElement(block));
  }

  await drawWaveDrom(root, gen);
}

// renderWaveDromImage は図の PNG 保存のための SVG の文字列を作る（FR-123, IMP-234, IMP-255）。theme は保存の色（'light' /
// 'dark'）。transparent なら矢印の上の文字の下敷きも塗らない。**本文には入れず**、onDiagramSettled / syncHits を呼ばず、
// 描画の世代を進めない。描けなければ例外（呼び出し側は png-create）。
export async function renderWaveDromImage(source, theme, { transparent = false } = {}) {
  if (!(await ensureWaveDrom())) throw new Error("WaveDrom is not available.");

  const result = waveSvg(source, theme, transparent ? null : themeCanvasColor(theme));
  if (result.reason) throw new Error(result.reason);
  return result.svg;
}

// sourceElement は原文（ownSource）から原文の <pre> を作り直す（IMP-234, IMP-269）。行の包みは Go の出力と同じ形
// （drawing.js の sourcePre）。
export function sourceElement(block) {
  return sourcePre("wavedrom-source", ownSource(block) ?? "");
}

// drawOneWaveDrom は 1 枚描き、原文の <pre> と入れ替える（IMP-234）。**描き終えるまで原文を見せる**（Mermaid と同じ）。
async function drawOneWaveDrom(pre, gen, canvas) {
  const block = pre.closest(".code-block");
  const result = waveSvg(ownSource(block) ?? "", state.theme, canvas);

  let reason = result.reason || "";
  const image = document.createElement("img");
  if (!reason) {
    image.alt = S.waveAlt;
    // **width / height にできた図の大きさを書く**——本来の大きさをここから読む（IMP-228。L1 の WebKitGTK は、縮めて出した
    // SVG の画像の naturalWidth に表示中の幅を返す）。表示の大きさは CSS（max-width: 100%; height: auto）で決まる
    image.setAttribute("width", String(result.width));
    image.setAttribute("height", String(result.height));
    image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(result.svg)}`;
    try {
      await image.decode();
    } catch {
      reason = S.waveFailed;
    }
  }

  // **待っている間に世代が変わっていれば、DOM へ反映しない**（IMP-230）。文書の切り替えか描き直しが始まっている
  if (!isCurrentDrawing(gen) || !pre.isConnected) return;

  if (reason) {
    // 描けなかった。原文は出したままなので、理由を添えるだけでよい（DSP-274）
    showWaveDromError(block, reason);
    settleDiagram(block);
    return;
  }

  const holder = document.createElement("div");
  holder.className = "wavedrom-rendered media-frame";
  // 描いたときの見え方（GitHub view を切ったときと、編集欄を閉じたときに、今と違えば描き直す。IMP-269, IMP-264）
  holder.dataset.drawnLook = diagramLook();
  // 編集欄を開いている間に描き終えたら、置き換える原文と同じく隠したままにする（IMP-264。取り消したら戻す）
  holder.hidden = pre.hidden;
  holder.appendChild(image);
  pre.replaceWith(holder);

  const stale = block.querySelector(":scope > .wavedrom-error");
  if (stale) stale.remove();
  settleDiagram(block);
}

// waveSvg は 1 つの図の SVG の文字列と大きさを作る（IMP-234 の手順 1〜5）。描けなければ { reason }（MD-088 の文言）。
// canvas は矢印の上の文字の下敷きの色（null なら塗らない）。**図の見た目の設定（FR-073）は state から読む**——本文の図と PNG
// 保存のための描き直しが、同じ見た目になるようにする。
function waveSvg(source, theme, canvas) {
  const mono = state.wavedromTheme === "mono";
  // 1. 長さを確かめてから JSON5 で読む（式や関数は構文エラーになり、実行されない。MD-089）
  if (source.length > MAX_SOURCE) return { reason: S.waveTooLarge };
  let value;
  try {
    value = window.JSON5.parse(source);
  } catch (error) {
    // 行と桁を含む解析器の文言を出す。頭の「JSON5: 」は除く。構文エラーでない例外（深すぎる入れ子など）は描けなかったとする
    if (!(error instanceof SyntaxError)) return { reason: S.waveFailed };
    return { reason: S.waveSyntax(String(error.message).replace(/^JSON5: /, "")) };
  }

  // 2. 種類を決める
  const kind = diagramKind(value);
  if (!kind) return { reason: S.waveKind };

  try {
    // 3. 大きさを見積もる（見積もりに使った数を value へ書き戻す）
    if (exceedsLimits(value, kind)) return { reason: S.waveTooLarge };

    // 4. 形は原文の config.skin、明暗はアプリのテーマ（MD-088）。reg と assign は、テーマに合わせて標準か dark。見た目が Mono なら、
    //    波形は灰色の形にする（幅の形は原文のまま。IMP-234）
    let shape = kind === "signal" && SHAPES.includes(value.config.skin) ? value.config.skin : "default";
    if (mono && kind === "signal") shape = monoShape(shape);
    const name = shape !== "default" ? shape : theme === "dark" ? "dark" : "default";
    value.config.skin = name;
    if (kind === "signal") measureNames(value.signal);
    const skins = { ...window.wavedrom.waveSkin, ...window.WaveSkin };
    const skin = skinFor(shape, theme, skins, mono && kind === "signal");

    // 5. 図の木を作り、できた図の大きさを確かめ、色と矢じりの向きを直して文字列にする
    const tree = window.wavedrom.renderAny(0, value, { [name]: skin }, false, false);
    if (exceedsDrawn(tree)) return { reason: S.waveTooLarge };
    const width = tree[1].width;
    const height = tree[1].height;
    if (!(width > 0 && height > 0)) return { reason: S.waveFailed };
    recolor(tree, theme, canvas, mono);
    aimArrows(tree);
    return { svg: window.wavedrom.onml.stringify(tree), width, height };
  } catch {
    // 描く途中の例外（WaveDrom の中・深すぎる入れ子など）
    return { reason: S.waveFailed };
  }
}

// aimArrows は、できた図の木の、矢じりを持つ曲線の向きを決まるようにする（MD-088, NFR-061。4.186.0。BUG-130）。木をそのまま
// 書き換える。
//
// 矢じりの向きは、曲線の端と、その隣の制御点を結ぶ方向で決まる。WaveDrom は `-~>` と `<-~>` の 2 つを同じ位置に書くので、
// **WebKitGTK は向きを決められず、いつも右へ向ける**（Chromium は 1 つ先の制御点から決める）。同じ位置の制御点だけを、もう
// 1 つの制御点の方へ 0.1 % ずらす（線の形は見分けられないほどしか変わらない）。W1 と L1 で分けない——分けると、保存した PNG が
// 環境で変わる。**同梱の WaveDrom は改変しない**（BR-042）。
function aimArrows(tree) {
  const stack = [tree];
  while (stack.length > 0) {
    const node = stack.pop();
    if (node[0] === "path" && /marker-/.test(node[1].style)) aimCurve(node[1]);
    for (const child of node) if (Array.isArray(child)) stack.push(child);
  }
}

// aimCurve は曲線 1 本（`M x,y c x1, y1 x2, y2 x, y`。c からは始まりの点からの位置）を直す。直線と折れ線は触らない。
function aimCurve(path) {
  const [start, curve] = path.d.split(" c ");
  if (!curve) return;

  const [x1, y1, x2, y2, x, y] = curve.split(/[\s,]+/).map(Number);
  const shift = (from, to) => from + (to - from) * AIM_SHIFT;
  const first = path.style.includes("marker-start") && x1 === 0 && y1 === 0;
  const last = path.style.includes("marker-end") && x2 === x && y2 === y;
  if (!first && !last) return;

  const c1 = first ? [shift(x1, x2), shift(y1, y2)] : [x1, y1];
  const c2 = last ? [shift(x2, x1), shift(y2, y1)] : [x2, y2];
  path.d = `${start} c ${c1.join(", ")} ${c2.join(", ")} ${x}, ${y}`;
}

// measureNames は全角の文字を含む信号の名前の幅を測って、WaveDrom が幅として読む形（['tspan', 名前] に textWidth を
// 持たせたもの）にする（MD-088。WaveDrom は全角の文字幅を狭く見積もり、長い日本語の名前の左端が切れる）。
// **名前が文字列で、ASCII の外の文字を含み、`<` を含まないときだけ**——`<` を含む名前は WaveDrom の書式（`<b>` など）
// なので触らない（触ると書式が効かなくなる）。信号は入れ子のグループの中までたどる（積み上げで。waveskin.js と同じ）。
function measureNames(signal) {
  const stack = [signal];
  while (stack.length > 0) {
    for (const item of stack.pop()) {
      if (Array.isArray(item)) {
        stack.push(item);
        continue;
      }
      if (!item || typeof item.name !== "string" || !/[^\x00-\x7f]/.test(item.name) || item.name.includes("<")) continue;
      if (!nameContext) nameContext = document.createElement("canvas").getContext("2d");
      nameContext.font = NAME_FONT;
      item.name = Object.assign(["tspan", item.name], { textWidth: nameContext.measureText(item.name).width });
    }
  }
}

// settleDiagram は図 1 つを描き終えた（成功・失敗）ことを知らせる（IMP-230, IMP-228）。**描き直しの間に保っていた高さを
// 先に解く**（DSP-370。lazy.js・puml.js と同じ）。検索が開いていれば、件数とハイライトを実際の DOM へ合わせる（IMP-241）。
function settleDiagram(block) {
  releaseHeight(block);
  onDiagramSettled(block);
  syncHits(block);
}

// showWaveDromError は理由の行を原文の上に添える（FR-150, DSP-274）。文言は strings.js（IMP-290）。
function showWaveDromError(block, reason) {
  const stale = block.querySelector(":scope > .wavedrom-error");
  if (stale) stale.remove();

  const line = document.createElement("p");
  line.className = "wavedrom-error";
  line.textContent = reason;
  // 編集欄を開いている間は隠す（取り消したときに codeedit.js が見せる。IMP-264）
  line.hidden = block.classList.contains("is-code-editing");
  block.insertBefore(line, block.firstChild);
}

// ownWaveDromBlocks は鍵の合う WaveDrom のブロックを文書の順に返す（IMP-230, IMP-234）。
function ownWaveDromBlocks(root) {
  return [...root.querySelectorAll(".code-block[data-wavedrom]")].filter((block) => isOwnRef(block, "wavedrom"));
}
