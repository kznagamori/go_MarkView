// puml.js — PlantUML の遅延ロードと描画（FR-024, MD-083, MD-084, NFR-013, IMP-230, IMP-233）。
//
// **呼び出し側は lazy.js を通す**（lazy.js が ensurePlantUML / drawPlantUML / redrawPlantUML / renderPlantUMLImage を
// 再 export する。IMP-230 の export の置き場所）。lazy.js が 400 行の目安を超えたため分けた（IMP-011）。
//
// PlantUML は Mermaid に似ているが、**同じやり方では書けない**（IMP-233）。
//
//   1. render() は Promise を返さない  -> MutationObserver で待つ
//   2. 出力先を要素の id で指定する      -> 図ごとに一意な id を振る
//   3. viz-global.js を先に読む          -> 逆にすると Graphviz が見つからない
//   4. Graphviz 不在で描くと処理系が止まる -> 読めなければ一切描かない
//
// **描くのは鍵の合う図のブロックだけであり、描く原文は ownSource から取る**（IMP-230, IMP-260, BUG-014）。

import { holdHeight, isCurrentDrawing, loadScript, nextDiagramId, releaseHeight, sourcePre, startDrawing } from "./drawing.js";
import { onDiagramSettled } from "./media.js";
import { isOwnRef, ownSource } from "./refs.js";
import { syncHits } from "./search.js";
import { state } from "./state.js";
import { S } from "./strings.js";

// **viz-global.js を先に、plantuml.js を後に**（IMP-230, IMP-233）。
const PLANTUML_VIZ = "vendor/plantuml/viz-global.js";
const PLANTUML_JS = "vendor/plantuml/plantuml.js";

// 1 枚あたりの打ち切り。Graphviz を要する図は 1 枚 400〜700 ms かかりうる
// （NFR-011）。**待たないという選択肢は無い**——render() が完了を教えないため、
// 打ち切りを設けないと描けなかったブロックが永久に空のままになる。
//
// **描画は逐次である**（IMP-233）。打ち切りが長いと、描けない図 1 枚が
// あとに続く図をその分だけ待たせる。NFR-011 の目標（Graphviz 系 1 枚 1.0 秒）
// に対して十分な余裕を取りつつ、止まったときの待ち時間を抑える。
const PLANTUML_TIMEOUT_MS = 10000;

// SVG 以外が書き込まれたあと、SVG を待つ猶予。
//
// **処理系が「描けない」と答えたときに、打ち切りまで待たないためにある。**
// ditaa を投げると内容は即座に返るが SVG にはならず、これが無いと 1 枚につき
// 打ち切りいっぱいを空費する（実測: 30 秒。2026-09-03）。
// 猶予を挟むのは、処理系が入れ物を先に置いてから SVG を入れる場合に
// 早合点しないためである。
const PLANTUML_SETTLE_MS = 400;

// 描かせている器が文書から外れたかを見る間隔（waitForPlantUML の "gone"。4.126.0）。
const PLANTUML_GONE_CHECK_MS = 100;

// 描く図の大きさの上限（px。幅と高さのそれぞれ。MD-083, IMP-233）。**render() に必ず明示して渡す。**
//
// 上限は処理系が持つ。1.2026.7 までは 4096 px の固定で、この指定は無視される。**1.2026.8 から既定が
// 8192 px になり、この指定で変えられる**（0 で検査を外す）。省くと、同梱資産の更新（BR-043）だけで
// 描ける図の大きさが黙って変わり、plantuml-limits.md の検証（E2E-240, BUG-010）も崩れる。
//
// **値は「描いた図を画面に出す手間」で決めた**（BUG-030。4.96.0）。**処理系は配置を計算し終えてから大きさを
// 確かめる**ため、上限を下げても描画の待ち時間（その間メインスレッドは止まる）は減らず、待った末に描けなかったと
// 出るだけになる。約 10 万 px の図でも、表示・拡大画面・原寸表示・スクロールはそれぞれ 0.12 秒以内だった（実測）。
// v1.2.0-rc.1 までの 4096 px は、参加者 4 人・メッセージ 100 本ほどのシーケンス図で超えていた。
const PLANTUML_MAX_SVG_SIZE = 100000;

// plantuml.js の名前空間。ensurePlantUML が成功したときだけ入る。
let plantuml = null;

// 処理系に描かせる順番待ち（IMP-233 の逐次）。本文の図 1 枚と、図の PNG 保存のための描き直し（4.116.0）を重ねない。
let turns = Promise.resolve();
function inTurn(fn) {
  const run = turns.then(fn);
  turns = run.catch(() => {});
  return run;
}

// ensurePlantUML は未読込なら viz-global.js -> plantuml.js の順で読む（IMP-230）。
//
// **読めなかったら false を返し、呼び出し側は一切描かない**（IMP-233 の 4）。
// Graphviz 不在のまま class 図を投げると**処理系ごと止まり、以降のすべての
// 描画が返ってこなくなる。** 例外を投げずに真偽値で返すのは、この判断を
// 呼び出し側から見落としにくくするためである。
export async function ensurePlantUML() {
  if (state.lazy.plantuml) return true;

  try {
    await loadScript(PLANTUML_VIZ);
  } catch {
    return false;
  }

  // 読み込み自体は成功しても、グローバルが置かれていなければ同じことである。
  if (typeof window.Viz === "undefined") return false;

  try {
    // 動的 import は**このモジュールからの相対**で解決されるため、
    // 他の資産と同じく文書からの相対で指定し直す。
    plantuml = await import(new URL(PLANTUML_JS, document.baseURI).href);
  } catch {
    return false;
  }

  if (typeof plantuml.render !== "function") return false;

  state.lazy.plantuml = true;
  return true;
}

// drawPlantUML は PlantUML ブロックを描画する（FR-024, IMP-233）。
//
// **条件を付けずに呼んでよい。** 描くものが無ければ資産を読まずに戻るため、
// NFR-013 は保たれる。取り込み指令で拒まれたブロック（IMP-119）は
// needsPlantUML を立てないが、**理由は出さなければならない**（DSP-272）。
//
// **「描くもの」は鍵の合うブロックで数える**（IMP-233）。生 HTML の偽のブロックだけの文書で
// 資産（5 MiB 超）を読まない（NFR-013, BUG-014）。
//
// gen は描画の世代（drawing.js の startDrawing）。文書の描画（IMP-220 の手順 8）では Mermaid と
// 同じ番号を渡す。省くと自分で世代を進める（描画スモークのように単独で呼ぶ場合）。
//
// **描けなかったブロック（理由を添えたもの）は描かない**（DSP-370, IMP-233）。効くのはテーマの切り替えに
// よる描き直しである。描き直すと、描けないまま原文の <pre> を器に置き換えるため、理由が出るまで本文が
// 動き、原文の中の検索のハイライトが外れる（v1.0.0 から）。原文は CSS だけで新しい配色に追随する。
export async function drawPlantUML(root, gen = startDrawing()) {
  // **GitHub view の間の Markdown の文書では描かず、資産も読まず、理由も知らせも出さない**（IMP-230, IMP-269）。テーマの
  // 描き直しで固定した高さは解く（描き直しの途中に入れると、解く「次の描画」が来ない。4.149.0）
  if (state.gitHubView && state.doc && state.doc.kind === "markdown") return void ownPlantUMLBlocks(root).forEach(releaseHeight);
  markRejected(root);

  const targets = ownPlantUMLBlocks(root)
    .filter((block) => !block.querySelector(":scope > .plantuml-error"))
    .map((block) => block.querySelector("pre.plantuml-source"))
    .filter((pre) => pre !== null);
  if (targets.length === 0) return;

  const loaded = await ensurePlantUML();
  if (!isCurrentDrawing(gen)) return;

  if (!loaded) {
    // **図を 1 つも描かない場合も、ブロックそれぞれについて知らせる**（IMP-230）。
    for (const pre of targets) {
      const block = pre.closest(".code-block");
      showPlantUMLError(block, S.pumlFailed);
      settleDiagram(block);
    }
    return;
  }

  // **逐次描く**（IMP-233）。完了検知の監視対象を図の数だけ同時に作らない。
  for (const pre of targets) {
    // **世代が変われば残りを描かない**（IMP-230）。
    if (!isCurrentDrawing(gen)) return;
    await inTurn(() => drawOnePlantUML(pre, gen));
  }
}

// renderPlantUMLImage は図の PNG 保存のための描き直し（FR-123, IMP-233, IMP-255。4.116.0）。**#app の外に hidden の器を
// 置いて** { dark, maxSvgSize } で描かせ、1 の完了の検知で得た svg の要素を返して器を外す。本文の図 1 枚の描画が
// 終わってから描く（逐次）。onDiagramSettled / syncHits を呼ばず、描画の世代を進めない。SVG 以外が入ったら例外
// （呼び出し側は png-create）。取り込み指令の検査は Go が済ませている（鍵の合うブロックの ownSource だけを渡される）。
export async function renderPlantUMLImage(source, dark) {
  if (!(await ensurePlantUML())) throw new Error("PlantUML is not available.");
  return inTurn(async () => {
    const holder = document.createElement("div");
    holder.id = nextDiagramId("plantuml");
    holder.hidden = true;
    document.body.appendChild(holder);
    try {
      const waiting = waitForPlantUML(holder);
      plantuml.render(source.split("\n"), holder.id, { dark, maxSvgSize: PLANTUML_MAX_SVG_SIZE });
      if ((await waiting) !== "svg") throw new Error("PlantUML did not return an SVG.");
      return holder.querySelector("svg");
    } finally {
      holder.remove();
    }
  });
}

// redrawPlantUML はテーマ切り替え後に引き直す（IMP-243, FR-070）。
//
// 描画済みの SVG を原文（ownSource）から作った <pre> へ戻してから描き直す。
// 原文を属性に持たせてあるのはこのためでもある（IMP-119）。
//
// **資産を読み込んでいる途中でも描く**（lazy.js の redrawMermaid と同じ理由。IMP-233）。読み込み中なら
// 同じ読み込みを待つ——viz-global.js を 2 度実行しない（drawing.js の loadScript）。
//
// **描き直す図のブロックは、描き終えるまで高さを保つ**（DSP-370。drawing.js の holdHeight）。
export async function redrawPlantUML(root, gen = startDrawing()) {
  if (state.gitHubView && state.doc && state.doc.kind === "markdown") return; // 隠している図は描き直さない（IMP-243, IMP-269）
  for (const block of ownPlantUMLBlocks(root)) {
    const rendered = block.querySelector(".plantuml-rendered");
    // **編集欄を開いているブロックは飛ばす**（FR-140 の表の「保ったまま」。IMP-264。取り消したら codeedit.js が描き直す）
    if (!rendered || block.classList.contains("is-code-editing")) continue;

    // **描きかけ（原文がまだ出ている）なら、描かせていた器だけを外す**（DSP-272。BUG-030）。原文はそのまま描き直す。
    // 器を原文に置き換えると、原文が 2 つ並ぶ
    if (block.querySelector(":scope > pre.plantuml-source")) {
      rendered.remove();
      continue;
    }

    holdHeight(block);
    rendered.replaceWith(sourceElement(block));
  }

  await drawPlantUML(root, gen);
}

// drawOnePlantUML は 1 枚描いて、完了を DOM で待つ。
//
// **render() は Promise を返さない**（IMP-233 の 1）。await しても即座に戻り、
// SVG はあとから対象要素へ書き込まれる。
async function drawOnePlantUML(pre, gen) {
  // **順番が来た時点で世代が変わっているか、原文が本文から外れていれば描かない**（順番待ちの間に文書の切り替え・
  // 再描画・テーマの切り替えが起きた。IMP-230。描かせても書く先が無い）
  if (!isCurrentDrawing(gen) || !pre.isConnected) return;

  const block = pre.closest(".code-block");

  // **文書を切り替えても衝突しない値にする**（IMP-233 の 2）。
  const id = nextDiagramId("plantuml");

  // **描き終えるまで原文を出しておく**（DSP-272 の「描画前」。BUG-030）。器は隠して原文の後ろに置き、処理系には
  // そこへ描かせる。図が得られたら原文と入れ替える。v1.2.0-rc.1 までは先に原文を器へ置き換えており、処理系が
  // 細切れに動く間（Graphviz の図）は図の場所が空になっていた。大きな図は数秒かかる。
  // **隠した器へ描かせても、得られる図は変わらない**（8 種類の図で大きさと時間が同じだった。実測）。
  // 原文は描き終えるまで DOM に残るため、その中の検索のヒットも残る（入れ替えた後に settleDiagram が合わせる。BUG-017）。
  const holder = document.createElement("div");
  holder.className = "plantuml-rendered";
  holder.id = id;
  holder.hidden = true;
  // **描いている印**（DSP-272, IMP-233。BUG-037）。図の地と角丸は、印の無い器（描き終えた図）を持つブロックにだけ
  // 当てる（components.css）。描いている間の原文はコードブロックの見た目のまま。**hidden の有無で選ばない**——描き
  // 終えた図も、編集欄を開いている間は hidden で隠れる（DSP-128, IMP-264）。印を外すのは原文と入れ替える 1 か所だけ
  // （描けずに器を外す・世代が変わる・描き直しが描きかけの器を外すときは、器ごと消える）
  holder.dataset.pending = "";
  holder.dataset.drawnTheme = state.theme; // 描いたテーマ（GitHub view を切ったときに比べる。IMP-269）
  pre.after(holder);

  const waiting = waitForPlantUML(holder);

  try {
    // **出力先は要素の id で渡す**（IMP-233 の 2）。要素そのものは渡せない。
    // **独自に HTML を組み立てて挿入しない**（IMP-220, MD-084）。DOM へ書くのは
    // 処理系であり、こちらは対象要素を用意して id を渡すだけにする。
    plantuml.render((ownSource(block) ?? "").split("\n"), id, {
      dark: state.theme === "dark",
      maxSvgSize: PLANTUML_MAX_SVG_SIZE,
    });
  } catch {
    // 処理系が例外を投げた場合の受け皿。
    //
    // **上限を超えた図はここへ来ない**（IMP-233, BUG-010）。制限に達したとき
    // render() は正常に戻り、**出力先の要素へ例外のテキストが書き込まれる**
    // （Diagram too large for browser rendering: <幅>x<高さ> (max <上限> …)。後ろは版で違う）。
    // それは下の waitForPlantUML が "other" と判定する経路で拾う。
    // **表示はどちらの経路でも pumlUnsupported であり、利用者から見た違いは無い。**
    //
    // **例外のテキストを本文へ出さない。** 文言は strings.js が持つ（IMP-290）。
    holder.remove();
    showPlantUMLError(block, S.pumlUnsupported(PLANTUML_MAX_SVG_SIZE));
    settleDiagram(block);
    return;
  }

  const outcome = await waiting;

  // **待っている間に世代が変わっていれば、結果を DOM へ反映しない**（IMP-230）。描き直し（テーマの切り替え）や
  // 文書の切り替えが始まっている。描かせていた器だけを外し、原文は新しい描画に任せる（redrawPlantUML も外す）。
  // **失敗の理由を書き込まない。**
  if (!isCurrentDrawing(gen) || !pre.isConnected) {
    holder.remove();
    return;
  }
  // 器だけが外された（描き直しが描きかけの器を外した）。描けなかったのではないので、理由を書かない
  if (outcome === "gone") return;

  if (outcome === "svg") {
    // **構文エラーは失敗ではない**（FR-024, DSP-272）。PlantUML が行番号付きの
    // エラー図を返しているので、そのまま図として見せる。
    //
    // 原文と入れ替える。**編集欄を開いている間（IMP-264）は、図も原文と同じく隠したままにする**
    // （原文の hidden を引き継ぐ。取り消したら codeedit.js が見せる）。
    holder.hidden = pre.hidden;
    // 描き終えた。印を外して図の地と角丸にする（BUG-037。外すのはここだけ）
    delete holder.dataset.pending;
    pre.replaceWith(holder);
    const stale = block.querySelector(".plantuml-error");
    if (stale) stale.remove();
    settleDiagram(block);
    return;
  }

  // 描けなかった。原文は出したままなので、器を外して理由を添えるだけでよい。
  holder.remove();
  showPlantUMLError(block, outcome === "other" ? S.pumlUnsupported(PLANTUML_MAX_SVG_SIZE) : S.pumlFailed);
  // 描けなかった図も知らせる（IMP-230）。原寸表示と拡大画面の対象にはならない（FR-120）
  settleDiagram(block);
}

// settleDiagram は図 1 つを描き終えた（成功・失敗）ことを知らせる。**描き直しの間に保っていた高さを先に解く**
// （DSP-370。lazy.js の settleDiagram と同じ）。
function settleDiagram(block) {
  releaseHeight(block);
  onDiagramSettled(block);

  // **検索が開いていれば、件数とハイライトを実際の DOM へ合わせる**（IMP-241, BUG-017）。
  // 描けなかった図は原文が新しい <pre> として戻るため、その中を探し直してハイライトを付け直す。
  syncHits(block);
}

// waitForPlantUML は対象要素に SVG が現れるのを待つ（IMP-233 の 1）。
//
// 戻り値は 3 通り。**判定は「SVG が得られたか」だけで行う**（DSP-272）。
// 図種別ごとの判定をフロントエンドに持たない。
//
//   "svg"      図が得られた
//   "other"    処理系が何か書いたが SVG ではない（未対応の図種別など）
//   "timeout"  何も起きなかった（資産の不調）
//   "gone"     器が文書から外れた（描いている途中の文書の切り替え・描き直しが描きかけの器を外した）
//
// **器が外れたら打ち切りを待たずに終える**（IMP-233。4.126.0）。plantuml.js は描き終えて出力先を getElementById で探し、
// 無ければ何も書かない——外れた器は打ち切り（10 秒）まで順番待ちの後ろの図を止めていた（P43 の独立したレビュー）。
function waitForPlantUML(holder) {
  return new Promise((resolve) => {
    let deadline = null;
    let settle = null;
    let watch = null;

    const observer = new MutationObserver(() => {
      if (holder.querySelector("svg")) {
        done("svg");
        return;
      }

      // SVG 以外が入った。処理系は答えているので、猶予だけ待って打ち切る。
      if (holder.childNodes.length > 0 && settle === null) {
        settle = setTimeout(() => {
          done(holder.querySelector("svg") ? "svg" : "other");
        }, PLANTUML_SETTLE_MS);
      }
    });

    function done(outcome) {
      observer.disconnect();
      clearTimeout(deadline);
      clearTimeout(settle);
      clearInterval(watch);
      resolve(outcome);
    }

    // 何も起きないまま尽きた場合。資産の不調やタイムアウトに当たる（DSP-272）。
    deadline = setTimeout(() => done("timeout"), PLANTUML_TIMEOUT_MS);
    // 器が外れたか（MutationObserver は器そのものが外れたことを知らせない）
    watch = setInterval(() => {
      if (!holder.isConnected) done("gone");
    }, PLANTUML_GONE_CHECK_MS);

    observer.observe(holder, { childList: true, subtree: true });
  });
}

// markRejected は Go 側が拒んだブロックに理由を添える（IMP-119, DSP-272）。
//
// **資産を読まない。** 拒まれたブロックしか無い文書で 5 MiB を読むのは無駄で
// あり、IMP-119 が needsPlantUML を立てないのもそのためである（NFR-013）。
//
// **拒んだのが Go 側だと分かるのは鍵が合うときだけである。** 拒んだブロックも plantuml の目印を
// 持つ（IMP-120）。生 HTML で data-puml-error を書いたブロックには理由を書き込まない（IMP-230）。
function markRejected(root) {
  for (const block of root.querySelectorAll('.code-block[data-puml-error="include"]')) {
    if (!isOwnRef(block, "plantuml")) continue;

    showPlantUMLError(block, S.pumlInclude);
    // 描画しなかった図も知らせる（IMP-230）。番号は数える（FR-120）が、対象にはならない
    onDiagramSettled(block);
  }
}

// sourceElement は原文（ownSource）から元のソース表示を作り直す（IMP-119, IMP-269）。行の包みは drawing.js の sourcePre。
export function sourceElement(block) {
  return sourcePre("plantuml-source", ownSource(block) ?? "");
}

// ownPlantUMLBlocks は、鍵の合う PlantUML のブロックのうち描くものを文書の順に返す（IMP-233）。
//
// **拒んだブロック（data-puml-error）は含めない**——data-plantuml を持たない（IMP-119）。
function ownPlantUMLBlocks(root) {
  return [...root.querySelectorAll(".code-block[data-plantuml]")].filter((block) => isOwnRef(block, "plantuml"));
}

// showPlantUMLError は理由をブロックの上に添える（FR-110, DSP-272）。
//
// **図が出ていないときにだけ使う。** 構文エラーは PlantUML 自身がエラー図を
// 返すため、こちらでは何も書かない（FR-024）。
function showPlantUMLError(block, reason) {
  const stale = block.querySelector(".plantuml-error");
  if (stale) stale.remove();

  const line = document.createElement("p");
  line.className = "plantuml-error";
  line.textContent = reason;
  // 編集欄を開いている間は隠す（取り消したときに codeedit.js が見せる。IMP-264）
  line.hidden = block.classList.contains("is-code-editing");
  block.insertBefore(line, block.firstChild);
}
