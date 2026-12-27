// pngwire.js — 図と画像と表のボタン・拡大画面・図の保存の枚の配線（IMP-228, IMP-253, IMP-254, IMP-259。4.116.0）。
//
// main.js が 400 行の目安（IMP-011）を超えるため、枚と PNG 保存の配線（IMP-200 の逃がし先。保存の枚の初期化・
// png:dialog の購読・media.js と expand.js へ渡す deps・切り替えの後の placePngPanel()）をここへ分けた。**main.js を
// import しない**（main.js が initPngWiring を 1 回呼び、andPlace で切り替えを包む）。**pngpanel.js を import して
// よいのは、ボタンを持つ側（media.js / expand.js）ではなくここ**である（IMP-200）。
//
// **拡大画面は 2 つある**（図と画像の expand.js と、表の tableexpand.js。4.186.0）。同じ #expand-view を使い、同時には開かない。開いている
// 側への振り分けはここに置き、**ほかのモジュールは、2 つのどちらも直に import しない。**

import { ALL_SHEETS, closeSheets } from "./sheets.js";
import { initMedia } from "./media.js";
import * as figure from "./expand.js";
import * as table from "./tableexpand.js";
import { attachTableButtons, initTableButtons, refreshTableButtons } from "./tablebutton.js";
import { refuseIfEditing } from "./blockedit.js";
import { requestLineNumbers } from "./linenumbers.js";
import { diagramTarget } from "./mediabuttons.js";
import { closePngPanel, initPngPanel, isPngPanelFromExpand, onDialogShown, placePngPanel, togglePngPanel } from "./pngpanel.js";
import { $ } from "./util.js";

export { isTableExpandOpen } from "./tableexpand.js";

// 図と画像の拡大画面か、表の拡大画面が開いているか（FR-122, FR-126）。
export const isExpandOpen = () => figure.isExpandOpen() || table.isTableExpandOpen();

// closeExpand は開いている方を閉じる。閉じたら true（IMP-244 の Esc の振り分け）。
export const closeExpand = () => figure.closeExpand() || table.closeTableExpand();

// handleExpandKey は、開いている方のキーを扱う（扱ったら true。IMP-244）。
export const handleExpandKey = (event) => figure.handleExpandKey(event) || table.handleTableExpandKey(event);

// leaveExpand は、文書の切り替えと状態画面への移行で、移していたものを捨てて閉じる（IMP-250）。
export function leaveExpand() {
  figure.onDocumentSwitched();
  table.dropTableExpand();
}

// 表の拡大画面を開いたまま、同じ文書が描き直されるときの受け渡し（IMP-220 の手順 0a と 10c。4.196.0）。
export { lendTable, onTablesReady } from "./tableexpand.js";

// attachTables は、本文の表に拡大画面のボタンを置く（IMP-220 の手順 6c）。
export const attachTables = attachTableButtons;

// andPlace は、行番号・Front Matter・倍率の切り替え（fn）の後に、本文から開いた図の保存の枚の位置を求め直す関数を返す
// （ボタンの位置が動く。IMP-254。linenumbers.js / frontmatter.js / zoom.js は pngpanel.js を import しない）。fn の
// 戻り値はそのまま返す（ショートカットの割り当ては、扱ったかを返す。IMP-244）。
export function andPlace(fn) {
  return () => {
    const result = fn();
    placePngPanel();
    return result;
  };
}

// initPngWiring は起動時に 1 度だけ呼ぶ（IMP-211）。given: { api, notify, focusViewer, isDialogOpen, isExpandOpen,
// limits }。limits は InitialStateDTO の { maxPixels: pngMaxPixels, maxSide: pngMaxSide }（IMP-303）。
export function initPngWiring(given) {
  const { api, notify, focusViewer, isDialogOpen, isExpandOpen, limits } = given;
  initPngPanel(limits, { api, notify, focusViewer, isDialogOpen, isExpandOpen });
  // 保存ダイアログを出す直前（受け取った docSeq を運ぶ。IMP-320）。今の保存の知らせだけを消す
  api.on(api.EVENT.pngDialog, onDialogShown);

  // 図と画像のボタンから拡大画面を開き、対象の準備と数を拡大画面へ知らせる（IMP-228, IMP-253）。拡大画面を開くときは
  // 枚を閉じる（同時に開かない。保存の途中の保存の枚も閉じ、保存は続ける。FR-122, IMP-254）
  const onExpand = (target, key, opener) => {
    closeSheets(ALL_SHEETS);
    figure.openExpand(target, key, opener);
  };
  // 表の拡大画面（IMP-259）。**編集欄が開いていれば開かない**——セルの編集欄は表の中にあり、移すと入力の途中でフォーカスを失う（FR-140）
  const onExpandTable = (element, key, opener) => {
    if (refuseIfEditing()) return;
    closeSheets(ALL_SHEETS);
    table.openTableExpand(element, key, opener);
  };
  initTableButtons({ onExpand: onExpandTable, focusViewer });
  table.initTableExpand({
    focusViewer,
    onClosed: () => {
      refreshTableButtons();
      requestLineNumbers();
    },
  });
  // 本文の図の PNG 保存のボタン（IMP-228）。表示中の図の要素（svg。WaveDrom は img）を渡す（描き直しの間は無く、枚は
  // 開かない。IMP-254）
  const onSavePng = (key, block, button) => togglePngPanel({ block, key, svg: diagramTarget(block), opener: button, fromExpand: false });
  const { onTargetSettled, onImagesNumbered, onAllDiagramsSettled } = figure;
  initMedia({ onExpand, onTargetSettled, onImagesNumbered, onAllDiagramsSettled, onSavePng, focusViewer });

  figure.initExpand({
    focusViewer,
    // 拡大画面の PNG 保存のボタンと S（IMP-253）。**ブロックは本文に残っているボタンの器から求める**（拡大画面へ
    // 移しているのは図の要素（svg。WaveDrom は img）だけ）
    onSavePng: (key, target, button) => togglePngPanel({ block: blockOf(key), key, svg: target, opener: button, fromExpand: true }),
    isPngPanelFromExpand,
    // 拡大画面を閉じるときは、先に拡大画面から開いた保存の枚を閉じる（UI-058）
    onClosing: () => {
      if (isPngPanelFromExpand()) closePngPanel(false);
    },
  });
}

// blockOf は鍵（IMP-228 の mermaid:<n> / plantuml:<n> / wavedrom:<n>）のボタンの器が置かれた本文の図のブロックを返す
// （IMP-253）。
function blockOf(key) {
  const actions = [...$("markdown").querySelectorAll(".media-actions")].find((element) => element.dataset.mediaKey === key);
  return actions ? actions.closest(".code-block") : null;
}
