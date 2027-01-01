// overlaybuttons.js — 本文に重ねるボタンの表示・非表示（IMP-274。FR-127, UI-020, UI-053, DSP-136。4.318.0）。
//
// **ボタンを作る側（copy.js・mediabuttons.js・tablebutton.js・codeedit.js）は、消しているかを知らないまま作る。** 見せるかは
// #app の is-overlay-hidden と CSS（markdown.css）だけが決める。後から描き終えた図や、別の文書のボタンにも、そのまま効く。
//
// **自前のモジュールのうち state.js・util.js だけを import する**（IMP-200）。依存するのは main.js だけ。

import { saveConfig, state } from "./state.js";
import { $ } from "./util.js";

// 消すボタン。編集のボタン（鉛筆）と、表の並べ替えのボタンは残す（FR-127）
const HIDDEN = ".copy-btn, .media-actions > .media-btn:not(.media-btn-edit), .table-actions > .media-btn";

let deps = { closePngPanel() {}, isPngSaving: () => false, focusViewer() {} };

// initOverlayButtons は、起動時に写した state.overlayButtons を画面に合わせる（IMP-211）。given: { closePngPanel(restoreFocus),
// isPngSaving(), focusViewer() }。
export function initOverlayButtons(given) {
  deps = { ...deps, ...given };
  sync();
}

// toggleOverlayButtons はツールバーのボタンと Ctrl+Shift+B の共通の入口（IMP-244）。いつも true（既定の動作を止める）。
//
// 文書が無くても、編集欄が開いていても切り替わる（FR-127）。本文の寸法は 1 つも変わらないので、読んでいた所を保つ処理も、
// 行番号とコメントの位置の求め直しも要らない。
export function toggleOverlayButtons() {
  // 開いたボタンが消えて、枚だけが残らないように閉じる。保存の途中は閉じない（IMP-254）
  if (!deps.isPngSaving()) deps.closePngPanel(false);
  // **消す前に移す**——消した後では、フォーカスが body へ落ちて PageDown が効かない（IMP-202）
  if (state.overlayButtons && document.activeElement?.closest(HIDDEN)) deps.focusViewer();

  state.overlayButtons = !state.overlayButtons;
  sync();
  saveConfig();
  return true;
}

function sync() {
  $("app").classList.toggle("is-overlay-hidden", !state.overlayButtons);
  $("btn-overlaybuttons").setAttribute("aria-pressed", String(state.overlayButtons));
}
