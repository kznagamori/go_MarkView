// pumlengine.js — PlantUML の処理系の読み込みと、1 枚の描画（FR-024, NFR-013, IMP-230, IMP-233）。
//
// 図のブロックの扱い（どれを描くか・原文との入れ替え・理由・知らせ）は puml.js にある。puml.js が 400 行の目安（IMP-011）を
// 超えるため、処理系に関わる所だけを分けた。**このモジュールは図のブロックも目印も見ない。** 自前のモジュールのうち
// drawing.js・pumlstyle.js・state.js だけを import する（IMP-200）。
//
// 処理系の癖（IMP-233 の表）:
//
//   1. render() は Promise を返さない  -> MutationObserver で待つ
//   2. 出力先を要素の id で指定する      -> 図ごとに一意な id を振る
//   3. viz-global.js を先に読む          -> 逆にすると Graphviz が見つからない
//   4. Graphviz 不在で描くと処理系が止まる -> 読めなければ一切描かない
//   5. 前に描けた図の種類を覚えていて、次の図を先にその種類として読む -> 捨てる図を挟む
//   6. テーマの定義を本体に持たず、無いと !theme を黙って無視する -> themes.js を読んでから描く
//
// **図の見た目の設定（FR-073）は state から読む**——本文の図と PNG 保存のための描き直しが、同じ見た目になるようにする。

import { loadScript, nextDiagramId } from "./drawing.js";
import { fixPlantUMLLinks } from "./linkcolor.js";
import { isErrorDiagram, labelFix, planPlantUML, usesTheme } from "./pumlstyle.js";
import { state } from "./state.js";

// **viz-global.js を先に、plantuml.js を後に**（IMP-230, IMP-233）。
const PLANTUML_VIZ = "vendor/plantuml/viz-global.js";
const PLANTUML_JS = "vendor/plantuml/plantuml.js";

// 組み込みのテーマの定義（MD-083, IMP-236。BUG-104）。**!theme のある図を描くときだけ読む**（MD-085）。本体の後に読んでも効く。
const PLANTUML_THEMES = "vendor/plantuml/themes.js";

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
export const PLANTUML_MAX_SVG_SIZE = 100000;

// plantuml.js の名前空間。ensurePlantUML が成功したときだけ入る。
let plantuml = null;

// 処理系に描かせる順番待ち（IMP-233 の逐次）。本文の図 1 枚と、図の PNG 保存のための描き直し（4.116.0）を重ねない。
let turns = Promise.resolve();
export function inTurn(fn) {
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

// ensureThemes は、原文に !theme があれば、テーマの定義を読む（IMP-236）。描いてよければ true を返す——!theme の無い図と、
// 読み終えているときは、すぐに戻る（drawing.js の loadScript）。
//
// **読めなければ false を返し、呼び出し側はその図を描かない。** 描くと、処理系は !theme を黙って無視し、既定の見た目の図を
// 返す——正しく描けた図と見分けが付かない（BUG-104 の形）。
//
// **順番待ち（inTurn）の外で呼ぶ。** 中で待つと、読む間、切り替えた先の文書の図まで止める。
export async function ensureThemes(lines) {
  if (!usesTheme(lines)) return true;
  try {
    await loadScript(PLANTUML_THEMES);
  } catch {
    return false;
  }
  return typeof window.PLANTUML_THEMES === "object";
}

// PRIMER は捨てる図の原文（IMP-233 の 6。BUG-103）。**participant を省かない**——ほかの種類の図としては読めない形にしておく。
const PRIMER = ["@startuml", "participant A", "A -> A", "@enduml"];

// primePlantUML は、処理系が覚えている「前に描けた図の種類」を、シーケンス図に戻す（MD-083, IMP-233 の 6。BUG-103）。
//
// 処理系は、10 行以上の原文では前に描けた図の種類の読み手を先に試す。クラス図の後の `Alice -> Bob: …` は、クラス図としても
// 読めるので、エラーも出さずにクラス図になる。シーケンス図はもともと最初に試される種類なので、ほかの種類の図は変わらない。
//
// **図を 1 つ描くたびに、その直前に、同じ順番待ち（inTurn）の中で呼ぶ。** 原文の行の数では省かない（境目は処理系の版で
// 変わりうる）。1 回 4〜10 ms。**描けなくても、待つ時間を過ぎても、そのまま本物を描く。**
export async function primePlantUML() {
  const holder = hiddenHolder();
  await paintPlantUML(holder, PRIMER, false);
  holder.remove();
}

// paintPlantUML は holder（文書の中の要素。id で探される）に 1 枚描かせ、終わり方を返す（waitForPlantUML の 4 通り）。
// **呼ぶ前に ensureThemes を待つ**（捨てる図を除く）。
//
// **独自に HTML を組み立てて挿入しない**（IMP-220, MD-084）。DOM へ書くのは処理系であり、こちらは要素を用意して id を渡す
// だけにする。**処理系が例外を投げたら "other"**（描けなかった）とする。**上限を超えた図は例外ではない**（BUG-010）——
// render() は正常に戻り、出力先の要素へ例外のテキスト（Diagram too large for browser rendering: …）が書き込まれ、
// waitForPlantUML が "other" と判定する。**例外のテキストを本文へ出さない。** 文言は strings.js が持つ（IMP-290）。
export async function paintPlantUML(holder, lines, dark) {
  const waiting = waitForPlantUML(holder);
  try {
    plantuml.render(lines, holder.id, { dark, maxSvgSize: PLANTUML_MAX_SVG_SIZE });
  } catch {
    return "other";
  }
  return waiting;
}

// paintStyled は、図の見た目の設定（FR-073）を当てて holder に 1 枚描かせ、{ outcome, lightGround } を返す（IMP-236）。
// outcome は paintPlantUML と同じ。lightGround は、図の地を白くするか（Classic を Dark で描いたとき）。lines は原文、dark は
// テーマ（PNG 保存では保存の色）。
//
// **エラー図か、何も描かれていない図が返ってきたら、見た目の指定を差し込まずに描き直す**（MD-092）。エラー図は、差し込んだ行の
// 分だけ行番号がずれる。中身の無い図（@startuml と @enduml だけなど）は、差し込むとエラーではなく空の図になり、理由が出ない
// （4.177.0）。1 回だけ、同じ順番待ちの中で続けて行う。
//
// 描けたら、地に沈むリンクの文字を直す（BUG-241。4.331.0）。**見た目の指定を差し込まない図でも行う。**
export async function paintStyled(holder, lines, dark) {
  const painted = await paintWithSetting(holder, lines, dark);
  const svg = painted.outcome === "svg" ? holder.querySelector("svg") : null;
  if (svg) fixPlantUMLLinks(svg, dark, painted.lightGround);
  return painted;
}

async function paintWithSetting(holder, lines, dark) {
  const style = state.plantumlTheme;
  const setting = { dark, style, color: style === "default" ? state.plantumlColor : "" };
  const plan = planPlantUML(lines, setting);
  const outcome = await paintPlantUML(holder, plan.lines, plan.dark);
  if (outcome !== "svg" || !plan.inserted) return { outcome, lightGround: plan.lightGround };
  if (!isBlank(holder) && !isErrorDiagram(holder.textContent)) {
    const fix = labelFix(lines, setting);
    for (const text of fix ? holder.querySelectorAll(fix.selector) : []) {
      if ((text.getAttribute("fill") || "").toLowerCase() === fix.from) text.setAttribute("fill", fix.to);
    }
    return { outcome, lightGround: plan.lightGround };
  }

  holder.replaceChildren();
  await primePlantUML();
  return { outcome: await paintPlantUML(holder, lines, dark), lightGround: false };
}

// isBlank は、処理系が何も描かなかったかを返す。Dark では、地の四角が 1 つだけ入る。
function isBlank(holder) {
  const drawn = holder.querySelector("svg :is(text, ellipse, circle, path, polygon, polyline, line, image)");
  return drawn === null && holder.querySelectorAll("svg rect").length <= 1;
}

// hiddenHolder は #app の外に、描かせるための隠した器を置く（捨てる図と、PNG 保存のための描き直し）。使い終えたら外す。
function hiddenHolder() {
  const holder = document.createElement("div");
  holder.id = nextDiagramId("plantuml");
  holder.hidden = true;
  document.body.appendChild(holder);
  return holder;
}

// renderPlantUMLImage は図の PNG 保存のための描き直し（FR-123, IMP-233, IMP-255。4.116.0）。**見た目は表示中のものと同じ**で、
// 替えるのは明暗だけとする（FR-073）。**#app の外に hidden の器を置いて** 描かせ、1 の完了の検知で得た svg の要素を返して器を外す。本文の図 1 枚の描画が
// 終わってから描く（逐次）。onDiagramSettled / syncHits を呼ばず、描画の世代を進めない。SVG 以外が入ったら例外
// （呼び出し側は png-create）。取り込み指令の検査は Go が済ませている（鍵の合うブロックの ownSource だけを渡される）。
export async function renderPlantUMLImage(source, dark) {
  const lines = source.split("\n");
  if (!(await ensurePlantUML()) || !(await ensureThemes(lines))) throw new Error("PlantUML is not available.");
  return inTurn(async () => {
    await primePlantUML();
    const holder = hiddenHolder();
    try {
      if ((await paintStyled(holder, lines, dark)).outcome !== "svg") throw new Error("PlantUML did not return an SVG.");
      return holder.querySelector("svg");
    } finally {
      holder.remove();
    }
  });
}

// waitForPlantUML は対象要素に SVG が現れるのを待つ（IMP-233 の 1）。
//
// 戻り値は 4 通り。**判定は「SVG が得られたか」だけで行う**（DSP-272）。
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
