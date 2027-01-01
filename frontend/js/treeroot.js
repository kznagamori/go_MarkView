// treeroot.js — ツリールートが変わったことの画面への反映（FR-030, FR-052。IMP-270, IMP-319, IMP-264）。
//
// ツリールートが変わる契機は 2 つに分かれる。**どちらも、表示用パスを差し替えてからツリーを読み直す**——
// 表示中の文書までの経路と強調（filetree.js の revealCurrent）は、表示用パスから決まる（BUG-068）。
//
//   tree:root-changed のイベント  ダイアログ・ドロップで開いた結果（TreeRootDTO）。applyTreeRoot
//   ツリーの右クリックメニューと「上へ」  戻り値（TreeActionDTO）。applyTreeAction
//
// **表示用パスは Go 側が求める。** ここで相対化しない（IMP-300 の 2）。main.js が 400 行の目安（IMP-011）を超えたため
// 分けた。**このモジュールは main.js / navigate.js を import しない**（呼ぶのは main.js）。

import { focusTree, loadTreeRoot, openPaths } from "./filetree.js";
import { state } from "./state.js";
import { updateStatus } from "./status.js";

// takeShownPath は、文書か状態画面の対象（to）の表示用パスを from の値へ差し替える。
function takeShownPath(to, from) {
  to.displayPath = from.displayPath;
  to.outsideTree = from.outsideTree;
}

// moveTreeRoot は変わったツリールートを反映する。shown は表示用パスを差し替える相手（無ければ null）、options は
// loadTreeRoot へ渡すもの（1 つ上へ移したとき）。
async function moveTreeRoot(dto, shown, options) {
  state.treeRoot = dto.root;
  if (shown) takeShownPath(shown, dto);
  updateStatus();
  await loadTreeRoot(dto.root, options);
}

// applyTreeRoot は tree:root-changed（TreeRootDTO。IMP-319）を反映する。
//
// **画面の対象が dto.path と違えば、表示用パスに触らない**——文書を開く経路でも届くイベントであり、届くまでに別の
// 文書へ切り替わっていれば、その文書は新しいツリールートからの値を持っている。
export function applyTreeRoot(dto) {
  const shown = state.doc ?? state.target;
  return moveTreeRoot(dto, shown && shown.path === dto.path ? shown : null);
}

// applyTreeAction はツリーの右クリックメニューか「上へ」でツリールートを変えた結果（TreeActionDTO。IMP-317）を反映する
// （IMP-270, IMP-273。ツリーの読み直しは FR-035 の 4 番目の契機）。**表示中の文書・履歴・編集モードは変えない。**
//
// **up（1 つ上へ移した）なら、元のツリールートと、開いていたディレクトリを開いたまま見せる**（FR-039）。フォーカスは
// 動かさない（ツリーの項目にあったときの扱いは loadTreeRoot）。そうでなければ（Set as tree root）、メニューを開いた項目が
// 組み直しで消えてフォーカスが body に落ちたら、組み直したツリーの着地点（tabindex="0"。IMP-248）へ移す（DSP-330）。
export async function applyTreeAction(dto, { up = false } = {}) {
  const from = state.treeRoot;
  await moveTreeRoot(dto, state.doc ?? state.target, up ? { keepOpen: [from, ...openPaths()], anchor: from } : undefined);
  if (up) return;

  if (!document.activeElement || document.activeElement === document.body) focusTree();
}

// refreshHeldPath は、編集欄を開いている間に控えた再描画か状態画面（DocumentDTO / ErrorDTO）を当てる直前に、同じ文書
// なら表示用パスを今の値へ差し替える（IMP-264）。**控えている間もツリールートは変えられる**（FR-140）。差し替えないと、
// 閉じた後にパスと強調が前のツリールートのものへ戻る（BUG-073）。
export function refreshHeldPath(held) {
  if (state.doc && held && held.path === state.doc.path) takeShownPath(held, state.doc);
}
