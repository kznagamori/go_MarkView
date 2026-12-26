// zoom.js — 表示倍率（FR-081, IMP-242, DSP-021）。
//
// --zoom は #markdown と、行番号の列（#linenumbers。4.116.0）と、状態画面（#state-screen。BUG-102）にだけ設定する。
// ツールバー・ペイン・ステータスへ波及させない（FR-081）。
//
// **続けて届いた変更は、1 回の反映にまとめる**（FR-081, IMP-242。BUG-123）。WebKitGTK では 1 回の反映が 1 秒を超えることがあり、
// キーの連打やホイールの 1 目盛りごとに反映すると、その数だけ止まる。state.zoom とステータスの数字は、その場で変える。
//
// **expand.js を import しない**（拡大画面を開いているかは deps で受ける）。検索・アウトライン・コメント・リンクの移動が、移る前に
// flushZoom を呼ぶためにこのモジュールを import する。expand.js につなぐと循環する（IMP-201）。

import { state } from "./state.js";
import { updateStatus } from "./status.js";
import { remeasureLineColumn, requestLineNumbers } from "./linenumbers.js";
import { keepReadingPosition } from "./readpos.js";
import { $ } from "./util.js";

// 倍率の範囲と刻み（FR-081）。**このモジュールだけが持つ。**
//
// 倍率は保存されないため（UI-111, UI-115）、config パッケージ側に対応する定数を
// 置かない（IMP-153, IMP-242）。ここにあるのは操作の上限・下限である。
const MIN = 50;
const MAX = 300;
const STEP = 10;

// 前の反映がこれより長くかかった文書では、最後の変更から CALM_MS 落ち着くのを待つ（IMP-242）。速い文書では次のフレームで反映する。
const SLOW_MS = 50;
const CALM_MS = 120;

let deps = { isExpandOpen: () => false, onApplied() {} };
let slow = false; // 前の反映に時間がかかったか
let frame = 0; // 予約した反映（次のフレーム）
let timer = 0; // 予約した反映（落ち着くのを待っている）

// applyZoom は表示倍率を本文へ反映する。値は百分率（100 が等倍）。
//
// 渡された値をそのまま反映する。丸めは setZoom が行う（IMP-242）。
//
// **公開しない。** 操作の入口を setZoom / stepZoom に限ることを、モジュールの
// 外から呼べないことで保証する。倍率は復元しないため（UI-111）、丸めを経ない
// 反映を外部から行う理由がない。
//
// **読んでいた所を動かさない**（FR-081, DSP-350。4.132.0）。--zoom の書き換えと列の幅の測り直しをまとめて渡す。
// 文書が無い・状態画面のときは保つ位置が無いので、書き換えだけを行う（状態画面にも、次に開いた文書にも効く）。
function applyZoom(zoom) {
  const start = performance.now();
  const write = () => {
    $("markdown").style.setProperty("--zoom", String(zoom));
    // 行番号の列にも同じ値を入れる（IMP-242, IMP-267。4.116.0）。列は #markdown の外にあって継承しないが、番号の文字は
    // 本文の倍率に従う（UI-056）
    $("linenumbers").style.setProperty("--zoom", String(zoom));
    // 状態画面も #markdown の外の兄弟で、継承しない（UI-052, DSP-180。BUG-102）
    $("state-screen").style.setProperty("--zoom", String(zoom));
    remeasureLineColumn();
  };

  if (state.doc) keepReadingPosition(write, { proportional: true });
  else write();
  requestLineNumbers();
  deps.onApplied();

  void $("viewer").scrollHeight; // 組み直しまでの時間を測る（どのみち、このフレームで行うもの）
  slow = performance.now() - start > SLOW_MS;
}

// schedule は反映を 1 回だけ予約する。予約の間に値が変わったら、最後の値で反映する。
function schedule() {
  if (slow) {
    clearTimeout(timer);
    timer = setTimeout(flushZoom, CALM_MS);
  } else if (!frame) {
    frame = requestAnimationFrame(flushZoom);
  }
}

// flushZoom は、予約が残っていれば、いま反映する。**本文の位置を決める前に呼ぶ**（検索・アウトライン・コメント・リンクの移動、本文の
// 差し替え、履歴への位置の記録。IMP-242）——後から反映すると、折り返しが変わって移った先からずれる。
export function flushZoom() {
  if (!frame && !timer) return;
  cancelAnimationFrame(frame);
  clearTimeout(timer);
  frame = 0;
  timer = 0;
  applyZoom(state.zoom);
}

// initZoom は Ctrl + ホイールを配線する（FR-081, IMP-242）。given: { isExpandOpen, onApplied }。onApplied は反映した直後に
// 呼ぶ（本文から開いた図の保存の枚の位置を求め直す。IMP-254）。
//
// window で受ける。本文の外（ペインやツールバーの上）でも、WebView 既定の
// ページ全体の拡大が起きてはならない（AR-060）。
export function initZoom(given) {
  deps = { ...deps, ...given };
  window.addEventListener("wheel", onWheel, { passive: false });
}

// setZoom は倍率を決めて反映する（IMP-242）。操作の入口はここと stepZoom。
//
// 10 の倍数へ丸めてから範囲へ収める。上限・下限がどちらも 10 の倍数のため、
// 順序を入れ替えても結果は変わらない。
//
// **設定へ保存しない**（UI-111, UI-115）。saveConfig を呼ばず、state.zoom は
// セッション内でのみ保持する。起動のたびに 100 % から始まる。
//
// **値が変わらないときは何もしない。** 上限・下限に張り付いた状態でキーを
// 押し続けたときに、同じ値の反映とステータス更新を繰り返さないため。
export function setZoom(percent) {
  const stepped = Math.round(percent / STEP) * STEP;
  const clamped = Math.max(MIN, Math.min(MAX, stepped));

  if (clamped === state.zoom) return;

  // **値はその場で変える。** 反映を待っている間に続けて押しても、押した回数の分だけ変わる（FR-081）
  state.zoom = clamped;

  // 100 % 以外のときだけステータスへ出す（FR-081, DSP-150）。
  updateStatus();
  schedule();
}

// stepZoom は 1 段だけ変える（FR-081）。delta は +1 / -1。
export function stepZoom(delta) {
  setZoom(state.zoom + delta * STEP);
}

function onWheel(event) {
  if (!event.ctrlKey) return;

  // WebView 既定の拡大を抑止する（IMP-242）。
  event.preventDefault();

  // **拡大画面を開いている間は本文の倍率を変えない**（IMP-242, UI-104）。拡大画面の倍率は expand.js の
  // 舞台が受け持つ。
  if (deps.isExpandOpen()) return;

  // deltaY は下方向が正。手前へ回す（負）と拡大する。
  stepZoom(event.deltaY < 0 ? 1 : -1);
}
