// treemenu.js — ファイルツリーの右クリックメニューの項目と実行（FR-036, UI-032, IMP-270）。
//
// **器・開閉・キー・フォーカス・閉じる契機は contextmenu.js（IMP-249 の場所の表の 5）が持つ。** ここは「どの項目を
// 出すか」と「押されたときに何をするか」だけを持つ。**contextmenu.js / filetree.js / navigate.js を import しない**
// （main.js が deps で配線する）。
//
// **パスの形や種類をフロントエンドで判断しない**（IMP-300 の 2）。項目の li の data-path（Go が一覧を返したときの
// 値）と state.treeRoot をそのまま渡し、検査は Go 側が行う（IMP-135, IMP-196）。

import { state } from "./state.js";
import { S } from "./strings.js";

const NO_DEPS = {
  api: null,
  notify() {},
  openFromTree() {},
  openEditorsForTree() {},
  applyTreeAction() {},
  goUp() {},
  isTreeSheetFocused: () => false,
  focusViewer() {},
};
let deps = NO_DEPS;

// initTreeMenu は依存を受け取る（IMP-211）。
//
// given: { api, notify(error), openFromTree(path), openEditorsForTree(path, opener), applyTreeAction(dto), goUp(),
//          isTreeSheetFocused(), focusViewer() }（goUp は treeup.js。後の 2 つは Open の例外のため。4.109.0。isTreeSheetFocused はフィルターの
//          枚か並べ替えの枚の中にフォーカスがあるか。4.116.0 で isTreeFilterFocused から広げた）。
//
// **右ボタンの pointerdown / mousedown の既定の動作を止める**（FR-036, DSP-330）。Chromium は右ボタンでもフォーカスを
// 移す既定の動作を持ち、ツリーの項目（tabindex）へ移ると、閉じたときにその項目へ戻り、roving tabindex も付け替わる。
// contextmenu イベントは止めても届く。mousedown も止める（pointerdown の既定の動作に委ねない。NFR-061。IMP-249 と同じ）
export function initTreeMenu(given) {
  deps = { ...NO_DEPS, ...given };

  for (const id of ["tree", "tree-root-name"]) {
    const element = document.getElementById(id);
    if (!element) continue;
    for (const type of ["pointerdown", "mousedown"]) {
      element.addEventListener(type, (event) => {
        if (event.button === 2) event.preventDefault();
      });
    }
  }
}

// treeMenuItems は右クリックした所（li.tree-item か #tree-root-name）の項目を返す（IMP-270 の表）。
// 要素は { action, label, enabled, ready } か、区切りの null。ready があれば、メニューを出した後に呼び、真が
// 返ったら使える状態にする（Set parent as tree root。**右クリックメニューの Paste の可否と同じ形**。IMP-249）。
//
// パスの項目は 2 つ（FR-036。4.100.0）。区切り線は 2 つのパスの項目の前に 1 本だけ置く（UI-032）。
// **ツリールートの名前の行には Copy relative path を出さない**（ツリールートからの相対パスは空になる。UI-032）。
export function treeMenuItems(place) {
  if (place.id === "tree-root-name") {
    return [
      item("treeFileManager", S.menuOpenInFileManager),
      // 根かどうかをフロントエンドでパスから判断しない。使えない状態で出し、Go に聞く（IMP-310）
      { ...item("treeParentRoot", S.menuSetParentRoot, false), ready: () => deps.api.canSetTreeRootUp() },
      null,
      item("treeCopyAbsolute", S.menuCopyAbsolutePath),
    ];
  }

  const copies = [null, item("treeCopyAbsolute", S.menuCopyAbsolutePath), item("treeCopyRelative", S.menuCopyRelativePath)];

  if (place.dataset.dir === "true") {
    return [item("treeFileManager", S.menuOpenInFileManager), item("treeSetRoot", S.menuSetTreeRoot), ...copies];
  }

  return [
    item("treeOpen", S.menuOpen),
    item("treeNewWindow", S.menuOpenNewWindow), // 画像ファイルでも使える（FR-054。4.186.0）
    // 画像ファイルはエディタで開かない（FR-036。種類は TreeNodeDTO.kind を写した data-kind）
    item("treeEditor", S.menuOpenInEditor, place.dataset.kind !== "image"),
    item("treeContaining", S.menuOpenContaining),
    ...copies,
  ];
}

// runTreeAction は項目を実行する（IMP-270）。contextmenu.js がメニューを閉じてフォーカスを開く前の位置へ戻して
// から呼ぶ。**Open は文書を開いて本文ペインへ、Open in editor... はエディタ選択ウィンドウへフォーカスが移る。**
export async function runTreeAction(action, place) {
  const path = place.id === "tree-root-name" ? state.treeRoot : place.dataset.path;

  switch (action) {
    case "treeOpen":
      // **Open で開いたら本文ペインへ。ツリーのフィルターの枚・並べ替えの枚の中にフォーカスがあっても**（UI-032,
      // UI-051 の例外, IMP-270。4.109.0。並べ替えの枚は 4.116.0）。メニューは閉じるときに開く前の位置（枚の中）へ
      // フォーカスを戻し、文書の表示の最後（IMP-220 の手順 11）は枚の中のフォーカスを奪わないため、ここで外して本文
      // ペインへ移してから開く。開けなかったときも本文ペインに残る（body に落とさない）。編集欄が開いていれば、拒んで
      // 編集欄へ戻す（IMP-264）
      if (deps.isTreeSheetFocused()) {
        document.activeElement.blur();
        deps.focusViewer();
      }
      await deps.openFromTree(path);
      return;
    case "treeNewWindow":
      // **このウィンドウの文書を切り替えないので、編集欄が開いていても拒まない**（FR-054, UI-032）。フォーカスは、メニューを
      // 閉じるときに開く前の位置へ戻っている（Open のように本文ペインへ移さない）
      await apply(deps.api.openInNewWindow(path));
      return;
    case "treeEditor":
      // 閉じたらツリーの項目へ戻す（右クリックだけではフォーカスを動かしていない。IMP-270, IMP-252）
      await deps.openEditorsForTree(path, place);
      return;
    case "treeContaining":
      await apply(deps.api.openContainingFolder(path));
      return;
    case "treeFileManager":
      await apply(deps.api.openInFileManager(path));
      return;
    case "treeSetRoot":
      await apply(deps.api.setTreeRoot(path));
      return;
    case "treeParentRoot":
      // **「上へ」のボタンと Alt+↑ と同じ入口を通す**（前の移動が終わるまで次を受け付けない決まりの中に入れる。FR-039,
      // IMP-273）。パスは渡さない。知らせと反映もあちらが行う
      await deps.goUp();
      return;
    case "treeCopyAbsolute":
      await apply(deps.api.copyTreePath(path));
      return;
    case "treeCopyRelative":
      // 相対パスはフロントエンドで求めない。項目のパスをそのまま渡し、Go 側が検査して相対化する（IMP-270）
      await apply(deps.api.copyTreeRelativePath(path));
      return;
    default:
  }
}

// apply は TreeActionDTO（IMP-317）を反映する。失敗はステータス領域へ（Copy absolute path と Copy relative path の
// 成功は知らせない。UI-060）。
// root が空でなければツリールートが変わった——読み直しとステータス領域のパスの差し替えは main.js が行う。
async function apply(pending) {
  const dto = await pending;
  if (!dto) return;

  if (dto.error) deps.notify(dto.error);
  if (dto.root) await deps.applyTreeAction(dto);
}

function item(action, label, enabled = true) {
  return { action, label, enabled };
}
