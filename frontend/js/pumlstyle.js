// pumlstyle.js — PlantUML に差し込む見た目の指定と、!theme・エラー図の見分け（FR-024, FR-073, MD-083, MD-085, MD-092,
// DSP-275, IMP-236）。
//
// **state.js も DOM も読まない純粋な関数だけを置き、import してよいのは diagramcolors.js だけ**（IMP-200）。値は引数で受ける。

import { colorsOf, monoOf } from "./diagramcolors.js";

// START は図の始まりの行（@startuml・@startmindmap など）。CREOLE は、後ろの行をすべて文章として描く図の始まりの行
const START = /^\s*@start/i;
const CREOLE = /^\s*@startcreole\b/i;

// BORDER_POINT は、状態遷移図の出入り口の印。
const BORDER_POINT = /<<\s*(entryPoint|exitPoint|inputPin|outputPin|expansionInput|expansionOutput)\s*>>/i;

// CONTAINERS は、ほかの部品を囲むか、名前が外に出る部品（人型・データベースなど）。**Midnight の Light でだけ使う**——箱の
// 中の文字（白）のままでは、外に出る名前と、枠の中に書かれる矢印の文字が読めない（DSP-275）。
const CONTAINERS =
  "group,partition,package,frame,folder,rectangle,node,cloud,card,storage,artifact,stack,actor,boundary,control,entity,database," +
  "collections,queue,interface,label,box,delay,composite";

// planPlantUML は、処理系へ渡す行の並びと明暗を決める（IMP-236 の表）。lines は原文（変えない。写しを返す）。
//
//   inserted    見た目の指定を差し込んだか（エラー図が返ったら、差し込まずに描き直す）
//   lightGround 図の地を白くするか（Classic を Dark で描くとき。この見た目に暗い色の版が無い）
//
// **差し込むのは @start… の行のすぐ後ろ**とする。処理系は後に書かれたものを採るので、原文の skinparam・<style>・!theme・要素の
// 後ろの色がいつも勝つ（MD-092）。@start… の無い Markdown のブロックでは先頭に置く（処理系が @startuml を補って描く）。
//
// **設定を当てない図**（followsSetting が偽）では、何を選んでいても、色なしの Default と同じに描く。
export function planPlantUML(lines, { dark, style, color }) {
  if (!followsSetting(lines)) return { lines, dark, inserted: false, lightGround: false };
  if (style === "classic") return { lines: insert(lines, ["skin rose"]), dark: false, inserted: true, lightGround: dark };
  if (style === "mono") return { lines: insert(lines, styleLines(monoOf(dark))), dark, inserted: true, lightGround: false };
  if (color !== "") return { lines: insert(lines, styleLines(colorsOf(color, dark))), dark, inserted: true, lightGround: false };
  return { lines, dark, inserted: false, lightGround: false };
}

// followsSetting は、図の見た目の設定を当てる図かを返す（MD-092。4.177.0）。当てないのは次の 2 つ:
//
//   - 原文に !theme（組み込みのテーマ）を書いた図。書いた人がテーマを選んでいる（Mermaid の theme の指定と同じ扱い。利用者の
//     判断）。重ねると、テーマの決めていない所にだけ設定が出て、文字が地に溶ける組み合わせができる
//   - @startcreole の図。差し込んだ行が、文章としてそのまま描かれる
export function followsSetting(lines) {
  return !usesTheme(lines) && !lines.some((line) => CREOLE.test(line));
}

function insert(lines, added) {
  const at = lines.findIndex((line) => START.test(line)) + 1; // 無ければ 0（先頭）
  return [...lines.slice(0, at), ...added, ...lines.slice(at)];
}

// styleLines は、1 組の色を <style> の行にする（IMP-236）。**element に色を渡すと、箱でない部品まで同じ色になる**ので、後ろの
// 行で直す。省けないのは次のもの:
//
//   - arrow: 矢印も element の一種なので、無いと、線が枠の色に、矢印の文字が箱の中の文字の色になる（root の値は使われない）
//   - activityBar・circle: fork の棒と、開始・終了の丸。塗りだけで形を見せる部品なので、箱の地のままでは見えないか、意味が
//     変わる（開始の丸が白抜きになる。4.177.0）
//   - document: 題・見出し・脚注に、箱の枠が付く（同）
//   - ganttDiagram: 終えた分と残りの塗り分けが消える（同）。Mono の箱は本文の地と同じ色なので、終えた分を灰色にする
function styleLines(c) {
  const solid = [`BackgroundColor ${c.line}`, `LineColor ${c.line}`];
  const lines = [
    "<style>",
    ...rule("root", [`LineColor ${c.line}`, `FontColor ${c.outer}`]),
    ...rule("element", [`BackgroundColor ${c.box}`, `LineColor ${c.border}`, `FontColor ${c.inner}`]),
    ...rule("arrow", [`LineColor ${c.line}`, `FontColor ${c.outer}`]),
    ...rule("activityBar", solid),
    ...rule("circle", rule("start,stop,end", solid)),
    ...rule("document", rule("title,header,footer,caption", ["BackgroundColor transparent", "LineColor transparent"])),
    ...rule("ganttDiagram", [
      ...rule("task", [`BackgroundColor ${c.fills ? c.fills[2] : c.box}`]),
      ...rule("undone", ["BackgroundColor transparent"]),
      ...rule("milestone", solid),
    ]),
  ];
  if (c.inner !== c.outer) {
    const light = [`BackgroundColor ${c.container}`, `FontColor ${c.outer}`];
    lines.push(
      ...rule(CONTAINERS, light),
      ...rule("stateDiagram", rule("state", rule("body", light))),
      ...rule("port", [`FontColor ${c.outer}`]),
      ...rule("classDiagram", rule("circle", [`FontColor ${c.outer}`])),
      ...rule("ganttDiagram,timingDiagram", [...light, ...rule("timeline", light)]),
      // EBNF と正規表現は、箱の中の文字と外の文字を 1 つの指定で決める。地だけを薄い色にすれば両方読める（4.177.0）
      ...rule("element", rule("ebnf,regex", light)),
      ...rule("chartDiagram", [`FontColor ${c.outer}`]),
    );
  }
  return [...lines, "</style>"];
}

// labelFix は、<style> では色を分けられない文字の直し方（{ selector, from, to }）を返す。要らなければ null（IMP-236。4.177.0）。
//
// 状態遷移図の出入り口（<<entryPoint>> など）の名前は、状態の名前と同じ指定を使うのに、箱の外に出る。SVG では、ほかの文字と
// 違って、どの部品の組（g）にも入らず、図の一番外の g の直下に置かれる。**図の種類は SVG に書かれない**ので、原文にその印が
// あるときだけ当てる（ほかの種類の図には、直下に箱の中の文字を置くものがある）。**要るのは Midnight の Light だけ**である。
export function labelFix(lines, { dark, style, color }) {
  if (style !== "default" || color === "" || !lines.some((line) => BORDER_POINT.test(line))) return null;
  const c = colorsOf(color, dark);
  return c.inner === c.outer ? null : { selector: "svg > g > text", from: c.inner, to: c.outer };
}

const rule = (selector, body) => [`${selector} {`, ...body, "}"];

// isErrorDiagram は、処理系が返した図がエラー図かを、図の中の文字（textContent）で見分ける（IMP-236）。見出しは
// `[From … (line <数>) ]` の形。**この形が変わっても図は出る**——行番号が、差し込んだ分だけずれる（描画スモークが見張る）。
export function isErrorDiagram(text) {
  return /\[From [^\]]*\(line \d+\)/.test(text.replaceAll("\u00a0", " "));
}

// usesTheme は、原文の行の頭に `!theme` があるかを返す（MD-083, IMP-236。BUG-104）。**真の図を描くときだけ、テーマの定義
// （vendor/plantuml/themes.js）を読む**（MD-085）。
//
// 行の頭の空白は許す。**大文字の `!THEME` は数えない**——処理系が構文エラーにする（同梱の 1.2026.10）。**`from` を伴うもの
// も数えない**——外から取り込む指令で、Go 側が拒んでおり（MD-084, IMP-119）、ここへは来ない。
export function usesTheme(lines) {
  return lines.some((line) => /^\s*!theme\b/.test(line) && !/\sfrom(\s|$)/i.test(line));
}
