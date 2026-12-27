// closetop.js — Esc の振り分け（UI-090, IMP-244）。
//
// main.js が 400 行の目安（IMP-011）を超えるため分けた（4.177.0。中身は変えていない）。**上に重なっているものを閉じる側の
// モジュールをすべて import する**ので、ここを import してよいのは main.js だけとする（循環させない。IMP-200）。

import { cancelEditBox } from "./blockedit.js";
import { closeCommentBubble, isCommentBubbleFocused, isCommentBubbleOpen } from "./comments.js";
import { closeContextMenu, closeSubmenu } from "./contextmenu.js";
import { closeDiagramStyle, isDiagramStyleFocused, isDiagramStyleOpen } from "./diagramstyle.js";
import { hideAbout, hideEditors } from "./overlay.js";
import { closePngPanel, isPngPanelFocused, isPngPanelFromExpand, isPngPanelOpen, isPngSaving } from "./pngpanel.js";
import { closeExpand } from "./pngwire.js";
import { closeSearch, isSearchOpen } from "./search.js";
import { closeTreeFilter, isTreeFilterFocused, isTreeFilterOpen } from "./treefilter.js";
import { closeTreeSort, isTreeSortFocused, isTreeSortOpen } from "./treesort.js";
import { $ } from "./util.js";

// ESC_SHEETS は Esc の (5) で数える枚（IMP-244）。開いているか・中にフォーカスがあるか・利用者が閉じる関数。
// **保存の途中の図の保存の枚は数えない**（閉じず、検索バーへ進む。UI-090。4.116.0）。拡大画面から開いた枚は (2)
const ESC_SHEETS = [
  { open: isTreeFilterOpen, focused: isTreeFilterFocused, close: closeTreeFilter },
  { open: isTreeSortOpen, focused: isTreeSortFocused, close: closeTreeSort },
  { open: isDiagramStyleOpen, focused: isDiagramStyleFocused, close: closeDiagramStyle }, // 4.169.0
  // 読むだけの吹き出し（UI-059。4.169.0）。コメントの入力欄は (4) の編集欄
  { open: isCommentBubbleOpen, focused: isCommentBubbleFocused, close: closeCommentBubble },
  { open: () => isPngPanelOpen() && !isPngPanelFromExpand() && !isPngSaving(), focused: isPngPanelFocused, close: closePngPanel },
];

// closeTop は Esc の受け口（UI-090）。**上に重なっているものから閉じる。**
//
// **振り分けは UI-090 の順序に固定し、この 1 か所に書く**（IMP-244）。1 回の押下で 1 つだけに働かせ、
// 最初に当てはまったところで戻る。**他のモジュールは Esc を扱わない**——2 か所に書くと、
// stopPropagation の有無で順序が入れ替わる。閉じるものがなければ false を返す。
//
//   (1) 右クリックメニュー
//   (2) 拡大画面から開いた図の保存の枚（保存の途中なら何もしない）
//   (3) 拡大画面・情報ダイアログ・エディタ選択ダイアログ
//   (4) 編集欄にフォーカスがあれば取り消して、本文ペインへフォーカスを戻す
//   (5) 枚（フィルター・並べ替え・図の見た目・本文から開いた図の保存）と検索バーのうち、フォーカスのある方。どちらにも無ければ
//       枚を先に（4.73.0。IMP-271。並べ替えの枚と保存の枚は 4.116.0）
//
// **2 つのダイアログは同時に開かない**（IMP-252）ため、どちらを先に見ても
// 結果は変わらない。開いていないほうは false を返して素通りする。
export function closeTop() {
  // (1) サブメニューが開いていればサブメニューだけ。それ以外は開く前のフォーカスへ戻す（IMP-249）
  if (closeSubmenu() || closeContextMenu()) return true;

  // (2) 拡大画面から開いた図の保存の枚。**保存の途中なら何もせずに戻る**（拡大画面も閉じない。UI-090, IMP-254）
  if (isPngPanelFromExpand()) return isPngSaving() || closePngPanel(true);

  // (3) 拡大画面（表のものも。IMP-259）は情報ダイアログ・エディタ選択ダイアログと同時に開かない（IMP-251, IMP-253）
  if (closeExpand()) return true;
  if (hideAbout()) return true;
  if (hideEditors()) return true;

  // (4) 編集欄（セル・コードブロック）にフォーカスがあれば、取り消して本文ペインへ戻す（IMP-262, IMP-264, UI-055）。
  //     **フォーカスが無ければ取り消さない**（4.73.0）——検索バーを閉じるつもりの Esc で入力を捨てない
  if (cancelEditBox()) return true;

  // (5) 利用者が閉じるので、枚は開いたボタンへフォーカスを戻す（IMP-271, IMP-272）。排他により開いている枚は多くて 1 つ
  const searchFocused = isSearchOpen() && $("searchbar").contains(document.activeElement);
  const sheet = ESC_SHEETS.find((entry) => entry.open());
  if (sheet && (sheet.focused() || !searchFocused)) return sheet.close(true);
  if (!isSearchOpen()) return false;

  closeSearch();
  return true;
}
