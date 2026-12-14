// treeup.js — ツリールートを 1 つ上へ移すボタンと Alt+↑（FR-039, UI-035, IMP-273, DSP-117）。
//
// ボタン・Alt+↑・ツリールートの名前の行の右クリックメニュー（Set parent as tree root）の 3 つが、goUp の 1 つの入口を通る。
// **親を求めるのも、読めるか確かめるのも Go 側である**（SetTreeRootUp。IMP-196）。ここはパスを渡さず、根かどうかもパス
// から判断しない（IMP-300 の 2）。
//
// 自前のモジュールは state.js・strings.js・util.js・toolbar.js だけを import する（IMP-200）。Go の呼び出しとツリーの
// 組み直しは deps で受ける。

import { state } from "./state.js";
import { S } from "./strings.js";
import { setTip } from "./toolbar.js";
import { $ } from "./util.js";

let deps = { api: null, notify() {}, applyTreeAction: async () => {}, focusTree() {}, isBlocked: () => false };

// moving は移動の途中か。**終わるまで次を受け付けない**（連打とキーの押しっぱなし。FR-039）。
let moving = false;

// initTreeUp はボタンを配線する（IMP-211, IMP-273）。given: { api, notify(error), applyTreeAction(dto, options),
// focusTree(), isBlocked() }。isBlocked は、拡大画面・ダイアログ・右クリックメニューを表示しているか。
export function initTreeUp(given) {
  deps = { ...deps, ...given };

  const button = $("btn-treeup");
  setTip(button, S.tipTreeUp, "treeUp");
  button.addEventListener("click", goUp);
}

// goUp はツリールートを 1 つ上へ移す（IMP-273）。**フォーカスは動かさない**（続けて押せる。UI-035）。
export async function goUp() {
  if (moving || $("btn-treeup").disabled || !state.fileTreeVisible || deps.isBlocked()) return;

  // **途中でもボタンを淡色にしない**（フォーカスが外れる）。印だけを立てる
  moving = true;
  try {
    const dto = await deps.api.setTreeRootUp();
    if (!dto) return;
    // 読めない・無いときは理由を出す。**ツリールートもツリーも変わっていない**（FR-039）
    if (dto.error) deps.notify(dto.error);
    // **root が空なら何もしない**——根に着いた直後は、ボタンの淡色が決まる前に次の押下が入りうる
    else if (dto.root) await deps.applyTreeAction(dto, { up: true });
  } finally {
    moving = false;
  }
}

// refreshTreeUp はボタンの淡色を決め直す（UI-035）。ツリールートを読み直すたびに filetree.js から呼ばれる。
// **応答を待つ間にツリールートが変わっていたら捨てる**（変わった後の読み直しが、もう一度ここを呼ぶ）。
export async function refreshTreeUp() {
  const root = state.treeRoot;
  const ok = (await deps.api.canSetTreeRootUp()) === true;
  if (root !== state.treeRoot) return;

  const button = $("btn-treeup");
  // 淡色にする前に、フォーカスをツリーへ移す（画面の外へ落とさない。UI-035）
  if (!ok && document.activeElement === button) deps.focusTree();
  button.disabled = !ok;
}
