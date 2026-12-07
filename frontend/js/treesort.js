// treesort.js — ファイルツリーの並べ替えの枚（FR-038, UI-030, UI-034, IMP-272, DSP-116）。
//
// ペインの見出しのボタン（#btn-treesort。フィルターボタンの左）で開く重ね表示の枚で、基準（名前・作成日時・更新日時）と
// 向き（昇順・降順）を選ぶ。**並べるのは Go である**（IMP-137。ReadDir が App.cfg の並び順で並べてから 1000 件で
// 切る）。ここは選んだ並び順を設定として送り、ツリーを読み直すだけにする。**並び順を ReadDir に渡さない**
// （Go は UpdateConfig で受け取った値で並べる。IMP-303）。
//
// **Esc はここで扱わない**（IMP-244 の振り分けの (5)）。**外のクリックでは閉じない**（UI-034）。モーダルではない
// ため、Tab も閉じ込めない。**viewer.js と treefilter.js を import しない**（IMP-200）——フィルターの枚との排他は
// sheets.js、本文ペインへのフォーカスは deps.focusViewer で受ける（treefilter.js と同じ形）。

import { reloadTreeKeepingState } from "./filetree.js";
import { registerSheet, willOpen } from "./sheets.js";
import { state, saveConfig } from "./state.js";
import { S } from "./strings.js";
import { $, icon, placeUnder } from "./util.js";

// 基準（値は ConfigDTO.treeSortKey。Go の filetree.SortName などと同じ文字列）と、枚の文言・ツールチップ・
// ボタンのツールチップに出す名前（UI-034, UI-024）
const KEYS = [
  { value: "name", text: S.sortName, tip: S.tipSortName },
  { value: "created", text: S.sortCreated, tip: S.tipSortCreated },
  { value: "modified", text: S.sortModified, tip: S.tipSortModified },
];

let deps = { focusViewer() {} };

// 基準のラジオボタン（値 → input）と、向きのボタン（false: 昇順・true: 降順）
let radios = null;
let dirs = null;

// initTreeSort はボタンと枚の中身を組み立てて配線する（IMP-211, IMP-272）。初めの値は state から（main.js が
// init.config から写す）。given は { focusViewer }（自動で閉じたときに、枚の中のフォーカスを本文ペインへ移す）。
export function initTreeSort(given) {
  deps = Object.assign({ focusViewer() {} }, given);

  const sheet = $("treesort");
  sheet.setAttribute("aria-label", S.sortTitle);

  const head = document.createElement("div");
  head.className = "treesort-head";
  const title = document.createElement("span");
  title.className = "treesort-title";
  title.textContent = S.sortTitle;
  const close = document.createElement("button");
  close.type = "button";
  close.className = "pane-btn treesort-close";
  close.setAttribute("aria-label", S.close);
  close.appendChild(icon("icon-close"));
  close.addEventListener("click", () => closeTreeSort(true));
  head.append(title, close);
  sheet.appendChild(head);

  radios = new Map();
  for (const key of KEYS) {
    const label = document.createElement("label");
    label.className = "treesort-option";
    label.dataset.tip = key.tip;
    const input = document.createElement("input");
    input.type = "radio";
    input.name = "tree-sort-key";
    input.value = key.value;
    input.addEventListener("change", () => {
      if (input.checked) choose(key.value, state.treeSortDesc);
    });
    const span = document.createElement("span");
    span.textContent = key.text;
    label.append(input, span);
    sheet.appendChild(label);
    radios.set(key.value, input);
  }

  const row = document.createElement("div");
  row.className = "treesort-dirs";
  dirs = [direction(false, "icon-sort-asc", S.sortAscending, S.tipSortAscending), direction(true, "icon-sort-desc", S.sortDescending, S.tipSortDescending)];
  row.append(...dirs);
  sheet.appendChild(row);

  sync();
  $("btn-treesort").addEventListener("click", toggleTreeSort);
  registerSheet("treesort", closeTreeSort);
  // ウィンドウとファイルツリーのペインの幅が変わったら、位置を合わせ直す（UI-034。フィルターの枚と同じ）
  window.addEventListener("resize", place);
  if (typeof ResizeObserver === "function") new ResizeObserver(place).observe($("pane-filetree"));
}

// toggleTreeSort は並べ替えボタンの入口（UI-034）。開いていれば閉じてボタンへフォーカスを戻す。開くときは
// フィルターの枚と図の保存の枚を閉じ（後から開いた方を残す。IMP-254）、選んでいる基準のラジオボタンへ移す。
export function toggleTreeSort() {
  if (isTreeSortOpen()) {
    closeTreeSort(true);
    return;
  }

  willOpen("treesort");
  sync();
  $("treesort").hidden = false;
  $("btn-treesort").setAttribute("aria-expanded", "true");
  place();
  radios.get(currentKey()).focus({ preventScroll: true });
}

export function isTreeSortOpen() {
  return !$("treesort").hidden;
}

// isTreeSortFocused は枚の中にフォーカスがあるか（IMP-244 の Esc の (5)、IMP-220 の手順 11、IMP-264 の
// canTakeFocus、IMP-270 の Open）。**「開いている」ではなく「中にフォーカスがある」で判定する**（BUG-039）。
export function isTreeSortFocused() {
  return isTreeSortOpen() && $("treesort").contains(document.activeElement);
}

// closeTreeSort は枚を閉じる。閉じたら true、開いていなければ false。
//
// restoreFocus: 利用者が閉じたとき（Esc・閉じるボタン・並べ替えボタン）は true でボタンへ戻す。自動で閉じるときは
// false——**枚の中にフォーカスがあれば、隠す前に控えて本文ペインへ移す**（続けて開いたダイアログ・拡大画面・枚は、
// その後で自分へフォーカスを移す。ファイルツリーペインを隠したときは本文ペインに残る。IMP-272, IMP-271）。
export function closeTreeSort(restoreFocus) {
  const sheet = $("treesort");
  if (sheet.hidden) return false;

  const hadFocus = sheet.contains(document.activeElement);
  sheet.hidden = true;
  $("btn-treesort").setAttribute("aria-expanded", "false");

  if (restoreFocus) $("btn-treesort").focus({ preventScroll: true });
  else if (hadFocus) deps.focusViewer();
  return true;
}

// direction は向きのボタン（button.treesort-dir。aria-pressed）を作る（DSP-116）。
function direction(desc, iconId, text, tip) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "treesort-dir";
  button.dataset.tip = tip;
  const span = document.createElement("span");
  span.textContent = text;
  button.append(icon(iconId), span);
  // いま選ばれている向きを押し直したときは何もしない（IMP-272）
  button.addEventListener("click", () => {
    if (state.treeSortDesc !== desc) choose(currentKey(), desc);
  });
  return button;
}

// choose は選んだ並び順を写し、**設定を保存し終えてから**ツリーを読み直す（FR-038, IMP-272）。Go の ReadDir は
// 保存した設定で並べるため、保存を待たずに読み直すと古い並びが出る。続けて選び直したときは、読み直しの世代で
// 古い応答を捨てる（filetree.js。IMP-271）。
async function choose(key, desc) {
  state.treeSortKey = key;
  state.treeSortDesc = desc;
  sync();

  await saveConfig();
  await reloadTreeKeepingState();
}

// currentKey は state の基準を返す。知らない値なら名前（Go の Normalize と同じ既定。UI-113）。
function currentKey() {
  return radios.has(state.treeSortKey) ? state.treeSortKey : "name";
}

// sync はラジオボタン・向きのボタン・並べ替えボタンのツールチップを、いまの並び順に合わせる（UI-034, IMP-247）。
// **ボタンの見た目は変えない**——いまの並び順はツールチップと読み上げ名で示す（DSP-116）。
function sync() {
  const key = currentKey();
  radios.get(key).checked = true;
  dirs[0].setAttribute("aria-pressed", String(!state.treeSortDesc));
  dirs[1].setAttribute("aria-pressed", String(state.treeSortDesc));

  const name = KEYS.find((k) => k.value === key).text;
  const tip = S.tipTreeSort(name, state.treeSortDesc ? S.sortDesc : S.sortAsc);
  const button = $("btn-treesort");
  button.dataset.tip = tip;
  button.setAttribute("aria-label", tip);
}

// place は枚をボタンの下に置く（DSP-116。フィルターの枚と同じ求め方。util.js の placeUnder）。
function place() {
  const sheet = $("treesort");
  if (!sheet.hidden) placeUnder(sheet, $("btn-treesort"));
}
