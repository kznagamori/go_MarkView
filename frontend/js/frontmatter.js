// frontmatter.js — Front Matter の見せ方の切り替え（IMP-268。FR-029, UI-057, DSP-131。4.116.0）。
//
// **表と原文は Go が両方を組み立てて出す**（IMP-125。AR-031。フロントエンドは YAML / TOML を解かない）。ここは、
// どちらを見せるかを hidden で切り替えるだけとする。**切り替えるのは refs.js の ownFrontMatter が返す器（鍵の合う
// もの）だけ**——生 HTML で同じ形を書いても、鍵が合わないので触らない（NFR-030）。
//
// **自前のモジュールのうち state.js・refs.js・strings.js・util.js・linenumbers.js・toolbar.js だけを import する**
// （IMP-200）。検索を閉じる処理と本文ペインへのフォーカスは deps で受ける（IMP-229 と同じ）。

import { saveConfig, state } from "./state.js";
import { isRejectedByGitHub, ownFrontMatter } from "./refs.js";
import { S } from "./strings.js";
import { $ } from "./util.js";
import { requestLineNumbers } from "./linenumbers.js";
import { keepReadingPosition } from "./readpos.js";
import { setTip } from "./toolbar.js";

// NEXT は押すたびに巡る順（非表示 → 表 → 原文 → 非表示。FR-029）。知らない値は非表示とみなす。
const NEXT = { hidden: "table", table: "source", source: "hidden" };

let deps = { closeSearch() {}, focusViewer() {} };

// initFrontMatter は #btn-frontmatter の押下状態とツールチップを state.frontMatter に合わせる（IMP-211）。
export function initFrontMatter(given) {
  deps = Object.assign({ closeSearch() {}, focusViewer() {} }, given);
  syncFrontMatterButton();
}

// toggleFrontMatter はボタンと Ctrl+Shift+F の共通の入口（IMP-244）。**本文を挿し直さない**（文書の切り替えでも
// 同じ文書の再描画でもない。FR-029）——編集モード・編集欄・並べ替え・原寸表示・折りたたみは触らないので保たれる。
// 表示中の文書に鍵の合う Front Matter の器があれば、**検索の状態はリセットする**（検索バーを閉じる。本文の文字が
// 増減する。FR-080, DSP-361）。文書が無いとき・Markdown 以外・Front Matter が無いときも押せ、設定だけが切り替わる
// （**検索バーも閉じない**——本文の文字は変わらない。FR-029。4.125.0）。いつも true（既定の動作を止める）。
// **GitHub view の間は何もしない**（ボタンは淡色。Ctrl+Shift+F は既定の動作だけを止める。FR-029, IMP-244。4.131.0）。
export function toggleFrontMatter() {
  if (state.gitHubView) return true;
  state.frontMatter = NEXT[state.frontMatter] || "table";
  syncFrontMatterButton();
  saveConfig();

  const markdown = $("markdown");
  if (state.doc && ownFrontMatter(markdown)) {
    deps.closeSearch();
    keepReadingPosition(() => applyFrontMatter(markdown));
    requestLineNumbers();
  }
  return true;
}

// applyFrontMatter は IMP-220 の手順 1b。root の Front Matter の器へ state.frontMatter を当てる（IMP-268 の表）。
//
//   hidden            器を hidden（中の表と原文だけでなく器ごと。DSP-121 の先頭の余白の判定から除く）
//   table（読めた）    表だけを見せる
//   table（読めない）  理由の行と原文を見せる（data-error がある。UI-057）
//   table（中身が無い） 器を hidden（表も data-error も無い。MD-073 の「表の状態でも何も出さない」）
//   source            原文だけを見せる
//
// hidden を付け外しするのは器・表・理由の行・原文の 4 つだけで、中の要素に触れない。**隠す部分の中にフォーカスが
// あれば、隠す前に本文ペインへ移す**（隠した要素にフォーカスが残ると body へ落ちる。IMP-202）。
export function applyFrontMatter(root) {
  const box = ownFrontMatter(root);
  if (!box) return;

  const mode = effectiveFrontMatter();
  const table = part(box, "front-matter-table");
  const source = part(box, "front-matter-source");
  const body = part(box, "front-matter-body");
  const failed = box.hasAttribute("data-error");

  // GitHub view の間は、GitHub と同じに見せる（4.160.0。MD-073。BUG-092）: TOML は本文の部分だけ（読めなくても）、GitHub が断る
  // YAML（別名と、二重引用符の中の \'。4.259.0。BUG-187。読めないもの。4.282.0。BUG-207）は GitHub の文言の理由の行と原文。
  // **表を組めない（data-error もある）別名も**（GitHub は最初の別名で拒む。4.161.0）
  const asBody = state.gitHubView && box.getAttribute("data-format") === "toml" && body !== null;
  const rejected = state.gitHubView && !asBody && isRejectedByGitHub(box);

  const showError = !asBody && !rejected && mode === "table" && failed;
  const showTable = !asBody && !rejected && mode === "table" && !failed && table !== null;
  const showSource = !asBody && (mode === "source" || showError || rejected);
  const showBox = showTable || showSource || asBody;

  let error = part(box, "front-matter-error");
  if (showError && !error && source) {
    error = document.createElement("p");
    error.className = "front-matter-error";
    error.textContent = errorText(box);
    box.insertBefore(error, source);
  }
  let reason = part(box, "front-matter-alias");
  if (rejected && !reason && source) {
    reason = document.createElement("div");
    reason.className = "front-matter-alias";
    reason.textContent = gitHubErrorText(box);
    box.insertBefore(reason, source);
  }

  const wanted = [
    [box, showBox],
    [table, showTable],
    [error, showError],
    [reason, rejected],
    [source, showSource],
    [tailOf(box, source), state.gitHubView],
    [body, asBody],
  ].filter(([element]) => element !== null);
  const active = document.activeElement;
  if (wanted.some(([element, shown]) => !shown && !element.hidden && element.contains(active))) deps.focusViewer();
  for (const [element, shown] of wanted) element.hidden = !shown;
}

// effectiveFrontMatter は当てる見せ方を返す（IMP-268）。**GitHub view の間は state.frontMatter に関わらず table**（GitHub は
// 表で見せる。FR-029, FR-072。4.131.0）。state.frontMatter は書き換えない。知らない値は非表示とみなす。
function effectiveFrontMatter() {
  if (state.gitHubView) return "table";
  return NEXT[state.frontMatter] ? state.frontMatter : "hidden";
}

// syncFrontMatterButton は押下状態（hidden 以外で真）と、いまの見せ方を示すツールチップを合わせる（UI-021, UI-024）。
// **GitHub view の間は淡色（disabled）・押していない見た目・Table のツールチップ**（IMP-269。4.131.0）。githubview.js も呼ぶ。
export function syncFrontMatterButton() {
  const button = $("btn-frontmatter");
  const mode = effectiveFrontMatter();
  button.disabled = state.gitHubView;
  button.setAttribute("aria-pressed", String(!state.gitHubView && (mode === "table" || mode === "source")));
  const tips = { table: S.tipFrontMatterTable, source: S.tipFrontMatterSource };
  setTip(button, tips[mode] || S.tipFrontMatterHidden, "frontMatter");
}

// gitHubErrorText は、GitHub が断る YAML に GitHub が出す文言を作る（IMP-268, MD-073）。**両方あれば \' のほう**——GitHub の読み手は
// 木を組み終えてから別名を断るので、読む途中の誤りが先になる（4.259.0。読み手の作りからの見込み。実物の例は無い）。
// 読めない YAML（data-problem）には、位置を除いた文を出す（4.282.0。BUG-207。MD-003）。
function gitHubErrorText(box) {
  const problem = box.getAttribute("data-problem");
  if (problem) return S.fmGitHubProblem(problem);
  const at = /^(\d+):(\d+)$/.exec(box.getAttribute("data-escape") || "");
  return at ? S.fmGitHubEscape(at[1], at[2]) : S.fmGitHubAlias;
}

// errorText は読めない理由の文言を作る（UI-057。**文言は Go が書かない**。IMP-125, IMP-290）。data-error は行
// （分からなければ空文字）。形の崩れた値は行が分からないものとして扱う。
function errorText(box) {
  const value = box.getAttribute("data-error") || "";
  const line = /^[1-9][0-9]*$/.test(value) ? value : "";
  return box.getAttribute("data-format") === "toml" ? S.fmErrorToml(line) : S.fmErrorYaml(line);
}

// tailOf は、原文の終わりに足した空行（span.front-matter-tail）を返す。要るときに作り、無ければ null（IMP-268。4.273.0。BUG-199）。
// GitHub は、エラーと一緒に出す原文に、閉じの区切りの後ろの空行も含める（数は Go が data-tail に書く。IMP-125）。見せるのは
// GitHub view の間だけ。**span.line にしない**——行番号は、原文の行（span.line）だけを数える（IMP-267）。
function tailOf(box, source) {
  const count = Number(box.getAttribute("data-tail"));
  const code = source && source.querySelector("pre code");
  if (!code || !(count > 1)) return null;

  let tail = code.querySelector(":scope > .front-matter-tail");
  if (!tail) {
    tail = document.createElement("span");
    tail.className = "front-matter-tail";
    tail.textContent = "\n".repeat(count);
    code.append(tail);
  }
  return tail;
}

// part は器の直下の、クラス name を持つ要素を返す。無ければ null。
function part(box, name) {
  for (const child of box.children) {
    if (child.classList.contains(name)) return child;
  }
  return null;
}
