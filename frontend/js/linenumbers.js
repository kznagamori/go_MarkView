// linenumbers.js — 行番号の列（IMP-267。FR-028, UI-056, DSP-130。4.116.0）。
//
// **行を数えるのは Go である**（IMP-129。AR-031）。ここは Go が付けた目印（data-line="<鍵>:<行>"）の位置に番号を
// 置くだけで、原文の行を数えない。
//
// **目印の見張りと、見えている範囲の行の位置は linerows.js が求める**（コメントペインと共用する。4.169.0）。ここは、届いた位置へ
// 番号をまとめて書くだけとする。番号の要素は作り直さずに使い回す（NFR-012）。
//
// **自前のモジュールのうち state.js・linerows.js・readpos.js・util.js だけを import する**（IMP-200）。本文の後処理・表の並べ替え・
// 編集欄・Front Matter・テーマ・倍率など多くの所から置き直しを頼まれるため、どこから import しても循環しない側に置く。

import { saveConfig, state } from "./state.js";
import { requestRows, unwatchLines, watchLines } from "./linerows.js";
import { keepReadingPosition } from "./readpos.js";
import { $ } from "./util.js";

const MATCH_PX = 1; // 同じ高さとみなす差（UI-056。小さいほうを出す）
const PAD_PX = 8; // 列の左右の余白（DSP-130）
const CLIENT = "numbers"; // linerows.js に登録する名前

let digits = 0; // 列の幅を決める桁数（DocumentDTO.lineCount の桁）
let measured = { digits: 0, zoom: null, height: 0 }; // 最後に測った桁・倍率と、番号の行箱の高さ

// initLineNumbers はボタンの押下状態を state.lineNumbers に合わせる（IMP-211）。見張りは、本文を出したときに linerows.js が始める。
export function initLineNumbers() {
  syncButton();
}

// toggleLineNumbers はボタンと Ctrl+Shift+L の共通の入口（IMP-244）。**本文を挿し直さない**（文書の切り替えでも
// 同じ文書の再描画でもない。FR-028）——編集モード・編集欄・並べ替え・原寸表示・折りたたみ・検索は触らないので保たれる。
// 文書が無いとき・画像ファイルでも押せ、設定だけが切り替わる（UI-021）。いつも true（既定の動作を止める）。
export function toggleLineNumbers() {
  state.lineNumbers = !state.lineNumbers;
  syncButton();
  keepReadingPosition(() => syncColumn($("markdown")));
  saveConfig();
  return true;
}

// prepareLineNumbers は IMP-220 の手順 0c。前の見張りを外し、列を出すか・桁・列の幅を**本文を差し替える前に**当てる
// （4.125.0）。手順 9 のスクロール位置を列のある組みで決める（後から付けると本文が狭まり、アンカーの位置が下へずれた）。
export function prepareLineNumbers(doc) {
  digits = String(Math.max(1, Number(doc && doc.lineCount) || 0)).length;
  unwatchLines(CLIENT);
  layoutColumn();
}

// attachLineNumbers は IMP-220 の手順 10a。差し替えた本文の目印を集めて見張る。番号を置くのは次のフレーム。
export function attachLineNumbers(root) {
  if (!$("linenumbers").hidden) watchLines(root, { name: CLIENT, onRows: place });
}

// clearLineNumbers は IMP-250 の leaveDocument。列を空にして隠す（状態画面と文書未表示には出さない。FR-028）。
export function clearLineNumbers() {
  unwatchLines(CLIENT);
  const column = $("linenumbers");
  column.replaceChildren();
  column.hidden = true;
  $("viewer").classList.remove("has-line-numbers");
}

// requestLineNumbers は置き直しを頼む。**列を隠していても止めない**（4.171.0）——表の並べ替え・テーマの描き直し・編集欄の開閉などは、
// 大きさが変わらずに中が動くことをこの関数だけで知らせており、止めると、コメントペインだけを出しているときに●が古い位置に残る。
// 1 フレームに 1 回へまとめることと、誰も見張っていなければ何もしないことは、requestRows が持つ。
export function requestLineNumbers() {
  requestRows();
}

// remeasureLineColumn は、表示倍率を変えたときに、列の幅をその場で測り直す（IMP-242）。**次のフレームに残さない**——
// 本文の左の余白が列の幅で決まるとき（DSP-130）、読んでいた位置を合わせた後に本文が折り返し直して、またずれる。
export function remeasureLineColumn() {
  const column = $("linenumbers");
  if (!column.hidden) measure(column);
}

// syncButton は #btn-linenumbers の押下状態を合わせる（UI-021。淡色にしない）。
function syncButton() {
  $("btn-linenumbers").setAttribute("aria-pressed", String(state.lineNumbers));
}

// syncColumn は列を出すかを決め、出すなら目印を集めて見張り直す（IMP-267 の「出す・出さない」。切り替えから）。
function syncColumn(root) {
  unwatchLines(CLIENT);
  if (layoutColumn()) attachLineNumbers(root);
}

// layoutColumn は列を出すかを決め、列と has-line-numbers を切り替え、出すなら列の幅を当てる。出すなら true。
//
// 出すのは、行番号を出す設定で、文書を表示していて、画像ファイルでないときだけ（文書未表示・状態画面では
// state.doc が null。IMP-250）。
function layoutColumn() {
  const shown = state.lineNumbers && Boolean(state.doc) && state.doc.kind !== "image";
  const column = $("linenumbers");
  column.hidden = !shown;
  $("viewer").classList.toggle("has-line-numbers", shown);
  if (!shown) {
    for (const number of column.children) number.hidden = true;
    return false;
  }
  measure(column);
  return true;
}

// measure は列の幅（桁数分の数字の幅 ＋ 左右の余白）と番号の行箱の高さを、桁数か倍率が変わったときだけ測る
// （IMP-267, IMP-242）。**CSS の ch に頼らない**——本文の書体の 1ch は列の数字の幅と同じにならない。
//
// **倍率は、列に反映した値（--zoom）で比べる。state.zoom を見ない**——反映は後から行う（IMP-242）ので、その間に測ると、前の大きさの
// 幅を新しい倍率のものとして覚えてしまう。
function measure(column) {
  const zoom = column.style.getPropertyValue("--zoom");
  if (measured.digits === digits && measured.zoom === zoom && measured.height > 0) return;

  const probe = document.createElement("div");
  probe.className = "line-number";
  probe.textContent = "0".repeat(digits);
  column.appendChild(probe);
  const rect = probe.getBoundingClientRect();
  probe.remove();

  // 使うのは列の幅と本文の左の余白だけなので、その 2 つに書く（IMP-246, DSP-130。BUG-121）。**#viewer に書かない**——本文の
  // 全体に継承され、書くたびに体裁が計算し直される。器の中へは、tokens.css の @property（inherits: false）が伝えない。**#markdown にも
  // 書かない**——書体を決めている要素の体裁を変えると、WebKitGTK が本文の全体を計算し直すことがある（IMP-202。BUG-240）
  const width = `${Math.ceil(rect.width) + PAD_PX * 2}px`;
  for (const { style } of [$("markdown-frame"), column]) {
    if (style.getPropertyValue("--line-col-width") !== width) style.setProperty("--line-col-width", width);
  }
  measured = { digits, zoom, height: rect.height };
}

// place は、見えている行の位置（linerows.js の rows。#viewer の内容の座標）へ番号を置く（IMP-267 の「置き方」）。番号の行箱の中央を、
// 本文の行の中央にそろえる。描いた図と数式（atTop）は上端どうしをそろえる。
function place(rows) {
  const column = $("linenumbers");
  if (column.hidden) return;
  measure(column);

  const half = measured.height / 2;
  const found = rows.map((row) => ({ line: row.line, y: row.atTop ? row.top + half : row.top + row.height / 2 }));

  // 同じ高さ（1px 以内）に 2 つ来たら小さいほうを出す（UI-056）
  found.sort((a, b) => a.y - b.y || a.line - b.line);
  const shown = [];
  for (const spot of found) {
    const last = shown[shown.length - 1];
    if (last && spot.y - last.y <= MATCH_PX) {
      if (spot.line < last.line) last.line = spot.line;
      continue;
    }
    shown.push(spot);
  }

  // 書く。番号の要素は作り直さずに使い回し、余れば hidden にして残す
  while (column.children.length < shown.length) {
    const number = document.createElement("div");
    number.className = "line-number";
    column.appendChild(number);
  }
  shown.forEach((spot, i) => {
    const number = column.children[i];
    const text = String(spot.line);
    if (number.textContent !== text) number.textContent = text;
    number.style.setProperty("--line-top", `${Math.round((spot.y - half) * 100) / 100}px`);
    number.hidden = false;
  });
  for (let i = shown.length; i < column.children.length; i += 1) column.children[i].hidden = true;
}
