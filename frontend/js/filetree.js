// filetree.js — ファイルツリーペイン（UI-030, FR-030〜035, DSP-112, DSP-330, DSP-331）。
//
// 展開は遅延させ、開いたディレクトリの分だけ ReadDir を呼ぶ（FR-032）。
// 起動時に階層全体を走査しない。
//
// **パスの解釈をここで行わない**（IMP-300）。どのノードが表示中の文書かは
// 絶対パスの一致で判定し、経路の追跡は Go 側が算出した displayPath を
// 区切りで分けた「名前の並び」で行う。結合・正規化・大文字小文字の規則を
// フロントエンドに持ち込まない。
//
// **項目の要素の組み立てと、項目の中を読む関数は treenodes.js に、キーボード操作と Tab の着地点は treekeys.js に
// ある**（IMP-011）。

import * as api from "./api.js";
import { state } from "./state.js";
import { notifyError } from "./status.js";
import { focusTree, initTreeKeys, isKeyActive, markKeyActive, refreshFocusTarget } from "./treekeys.js";
// 項目の組み立てと項目の中を読む関数（IMP-011 で分けた）
import { childByName, childGroup, depthOf, fill, rowOf, setDirIcons } from "./treenodes.js";
import { $, clear, baseName } from "./util.js";

// ツリーの着地点へフォーカスを移す関数（treeroot.js と main.js が使う）
export { focusTree };

let deps = { onOpen: null, onRootLoaded() {}, focusViewer() {} };

// ツリーを組み直す世代（IMP-271。4.116.0）。reloadTreeKeepingState は ReadDir の応答が届いた時点で自分の番号が
// 今のものでなければ捨てる——フィルターと並べ替え（IMP-272）を続けて切り替えたとき、古い応答で組み直さない。
// loadTreeRoot も進め、自分の応答も同じく確かめる（ツリールートを読み直した後に前のルートの読み直しで組み直さない・
// 読み直しの後に自分の古い応答で行を二重に足さない）。
let generation = 0;

// 読み直しの途中で控えた展開の状態とスクロール位置（{ opened, top }）。**読み直しの途中で次の読み直しが始まったら、
// 最初に控えたものを引き継ぐ**——途中のツリーは組み直しの最中で、展開し直す前のディレクトリが閉じて見える。
// 読み直しを終えたとき・ツリールートを読み直したときに消す。**ツリールートを 1 つ上へ移す途中も控える**（{ opened, anchor }。
// IMP-273）——途中で並べ替えやフィルターを切り替えても、元のツリールートを開いたまま見せる。
let kept = null;

// initFileTree はツリーを初期化する（IMP-211）。given: { onOpen(path), onRootLoaded(), focusViewer() }。onRootLoaded は
// ツリールートを読み直すたびに呼ぶ（「上へ」のボタンの淡色を決め直す。IMP-273）。
//
// クリックもキーも #tree の 1 か所で受ける。ノードごとに購読すると、展開の
// たびに登録と解除が要る（IMP-322 と同じ考え方）。
export function initFileTree(given) {
  deps = { ...deps, ...given };

  $("tree").addEventListener("click", onClick);
  // キーボード操作（UI-031, IMP-248）。クリックと同じ入口（activate）へ回す
  initTreeKeys({ activate, expand, collapse });
}

// loadTreeRoot はツリールートを読み直す（FR-030, FR-032）。
//
// **ルート直下だけを読んで展開状態で表示する。** 以降は展開のたびに読む。options（{ keepOpen, anchor }）があれば、
// ツリールートを 1 つ上へ移したときの形で読む（swapTreeRoot。IMP-273）。
//
// **onRootLoaded はここの 1 か所で、一覧を読めなかったときも呼ぶ**（IMP-273）——根かどうかは一覧の成否と関係が無く、
// 呼ばないと「上へ」のボタンが古い淡色のまま残る。
export async function loadTreeRoot(root, options) {
  try {
    await (options ? swapTreeRoot(root, options) : readTreeRoot(root));
  } finally {
    deps.onRootLoaded();
  }
}

// showRootName は見出しの下にツリールートのディレクトリ名、ツールチップに絶対パスを出す（UI-030）。**名前の無い
// ファイルシステムの根（/）では、パスそのもの**——空の行にすると、右クリックのメニューを出す場所も無くなる（BUG-063）。
function showRootName(root) {
  const label = $("tree-root-name");
  label.textContent = baseName(root) || root;
  label.title = root;
}

async function readTreeRoot(root) {
  const list = $("tree");

  const mine = ++generation;
  kept = null;
  clear(list);

  showRootName(root || "");
  if (!root) return;

  // 空文字を渡すとツリールートを読む（IMP-310）。ここでパスを組み立てない。
  const { nodes, error } = await api.readDir("");
  // **届いた時点で次の読み込み・読み直しが始まっていれば捨てる**（IMP-271 の世代。並べ替え・フィルターの読み直しの
  // 応答が先に届いて組み直した後に、この古い応答で行を二重に足さない。4.126.0）
  if (mine !== generation) return;
  if (error) {
    notifyError(error);
    return;
  }

  fill(list, nodes, 0);
  await revealCurrent();
  refreshFocusTarget();
}

// swapTreeRoot は、ツリールートを 1 つ上へ移したときの読み直し（FR-039, IMP-273）。
//
// **新しい一覧と、開いておくディレクトリ（keepOpen）の中身をすべて受け取ってから、1 回で差し替える。** 待つ間は今の
// ツリーを見せておく（巨大なディレクトリでは数秒かかる）。一覧に出ないもの・読めなかったものは飛ばす（知らせない）。
// スクロールは元のツリールート（anchor）の行が見える位置に合わせる。
async function swapTreeRoot(root, { keepOpen, anchor }) {
  const mine = ++generation;
  kept = { opened: keepOpen, anchor };

  const list = $("tree");
  const next = document.createElement("ul");
  const { nodes, error } = await api.readDir("");
  if (mine !== generation) return;
  if (!error) {
    fill(next, nodes, 0);
    for (const path of keepOpen) {
      const item = itemOf(next, path);
      const children = item ? await api.readDir(path) : null;
      if (mine !== generation) return;
      if (children && !children.error) showChildren(item, children.nodes);
    }
  }

  kept = null;
  const focused = list.contains(document.activeElement) ? document.activeElement.closest("li[data-path]") : null;
  const byKey = Boolean(focused) && isKeyActive(focused);

  showRootName(root);
  list.replaceChildren(...next.childNodes);
  markSelected();
  refreshFocusTarget();
  if (focused) restoreFocus(focused.dataset.path, byKey);
  if (error) {
    notifyError(error);
    return;
  }

  await revealCurrent({ scroll: false });
  if (mine === generation) showAnchor(anchor);
}

// restoreFocus は、差し替えで消えた項目と同じ項目へフォーカスを戻す。無ければツリーの着地点へ（IMP-273。Alt+↑ はツリーを
// キーで動かしている途中でも働く）。**「キーで選んだ項目」の印も引き継ぐ**（BUG-054）。
function restoreFocus(path, byKey) {
  const same = itemOf($("tree"), path);
  if (same) same.focus({ preventScroll: true });
  else if (!focusTree()) deps.focusViewer();

  const item = document.activeElement.closest("#tree li[data-path]");
  if (byKey && item) markKeyActive(item);
}

// showAnchor は元のツリールートの行を見える位置へ出す。一覧に無ければ先頭を見せる（FR-039）。**li ではなく行を見る**——
// 開いた li は配下の全体を含み、器より高いと「もう見えている」とみなされて動かない。
function showAnchor(path) {
  const item = itemOf($("tree"), path);
  if (item) rowOf(item).scrollIntoView({ block: "nearest" });
  else $("tree").closest(".pane-body").scrollTop = 0;
}

// itemOf は root の中から、パスが path の項目を返す。無ければ null。
function itemOf(root, path) {
  return root.querySelector(`li[data-path="${CSS.escape(path)}"]`);
}

// openPaths は開いているディレクトリのパスを上から順に返す（IMP-271, IMP-273）。**組み直しの途中なら、最初に控えたものを
// 返す**（kept）——途中のツリーは、展開し直す前のディレクトリが閉じて見える。
export function openPaths() {
  if (kept) return kept.opened;
  return [...$("tree").querySelectorAll('li[data-path][aria-expanded="true"]')].map((item) => item.dataset.path);
}

// reloadTreeKeepingState は、展開の状態・強調・スクロール位置を保ってツリーを読み直す（FR-037 のフィルターの
// 切り替え・FR-038 の並べ替え。FR-035 の 5・6 番目の契機。IMP-271, IMP-272）。
//
// **loadTreeRoot と違い、表示中の文書までの経路を開き直さない**——利用者が畳んだ経路は畳んだまま（ほかの契機の
// 読み直しとの違い。FR-037）。展開していたディレクトリを上から順に展開し直し、**隠した種類だけを含む
// ディレクトリは一覧から無くなるため、展開し直さない。** 強調は state.doc ?? state.target から付け直す
// （表示中のファイルの種類を隠したら、強調する行は無くなる）。**読み終えてから入れ替える**（空の一覧を挟まない）。
// **応答が届いた時点で世代が進んでいれば捨てる**（続けて切り替えたとき、古い応答で組み直さない。4.116.0）。
export async function reloadTreeKeepingState() {
  const mine = ++generation;
  const list = $("tree");
  const body = list.closest(".pane-body");
  if (!kept) kept = { opened: openPaths(), top: body ? body.scrollTop : 0 };
  const { opened, top, anchor } = kept;

  const { nodes, error } = await api.readDir("");
  if (mine !== generation) return;
  // 1 つ上へ移す途中の読み直しを引き継いだ（名前の行は、まだ前のツリールートのもの。読めなければ前のツリーを残さない）
  if (anchor) showRootName(state.treeRoot);
  if (error) {
    kept = null;
    if (anchor) clear(list);
    notifyError(error);
    return;
  }

  clear(list);
  fill(list, nodes, 0);
  for (const path of opened) {
    const item = itemOf(list, path);
    if (item && item.getAttribute("aria-expanded") !== "true") await expand(item);
    if (mine !== generation) return;
  }

  kept = null;
  markSelected();
  refreshFocusTarget();
  if (!anchor) {
    if (body) body.scrollTop = top;
    return;
  }

  // 引き継いだ「上へ」の続き（swapTreeRoot と同じ。表示中の文書までの経路を開き、元のツリールートの行を見せる）
  await revealCurrent({ scroll: false });
  if (mine === generation) showAnchor(anchor);
}

// revealCurrent は表示中の文書（状態画面の間はその対象）までの経路を展開し、可視にする
// （DSP-331, DSP-302）。
//
// ツリールートの外を表示している場合は、選択もせず展開もしない（FR-052, UI-030）。**scroll が偽ならスクロールしない**
// （1 つ上へ移したときは、元のツリールートの行に合わせる。2 つのスクロールを競わせない。IMP-273）。
export async function revealCurrent({ scroll = true } = {}) {
  markSelected();

  const shown = shownTarget();
  if (!shown || shown.outsideTree || !shown.displayPath) return;

  const segments = shown.displayPath.split(/[\\/]/).filter(Boolean);
  let container = $("tree");

  for (let i = 0; i < segments.length - 1; i += 1) {
    const item = childByName(container, segments[i]);
    if (!item) return;

    if (item.getAttribute("aria-expanded") !== "true") {
      const ok = await expand(item);
      if (!ok) return;
    }
    container = childGroup(item);
  }

  markSelected();

  const target = childByName(container, segments[segments.length - 1]);
  if (target && scroll) target.scrollIntoView({ block: "nearest" });
}

async function onClick(event) {
  const item = event.target.closest("li[data-path]");
  if (!item) return; // 「… and N more」はクリック不可（DSP-112）

  await activate(item);
}

// activate はクリックと Enter の共通の入口（IMP-248）。
//
// **同じ操作を 2 通りに分けない。** 分けると、片方だけが壊れている状態を
// 検証で通してしまう（DSP-360 の IMPORTANT と同じ理由）。
async function activate(item) {
  if (item.dataset.dir === "true") {
    await toggle(item);
    return;
  }

  // ファイルを選んでもツリールートは変わらない（FR-030）。判断は Go 側。
  //
  // **開いた後、フォーカスは本文ペインへ移る**（UI-051, IMP-220 の手順 11）。
  // ここでツリーに残すと PageUp / PageDown が効かず、利用者から見れば
  // BUG-007 と同じ症状になる。経路ごとに分けない。
  if (deps.onOpen) await deps.onOpen(item.dataset.path);
}

async function toggle(item) {
  if (item.getAttribute("aria-expanded") === "true") {
    collapse(item);
    return;
  }
  await expand(item);
}

// expand は子を**毎回読み直して**展開する。
//
// 折りたたんで開き直す操作が、そのまま手動更新を兼ねる（FR-035, DSP-330）。
async function expand(item) {
  const { nodes, error } = await api.readDir(item.dataset.path);
  if (error) {
    notifyError(error);
    return false;
  }

  showChildren(item, nodes);
  markSelected();
  refreshFocusTarget();

  return true;
}

// showChildren はディレクトリの項目の中身を入れて、開いた形にする。
function showChildren(item, nodes) {
  const group = childGroup(item);
  clear(group);
  fill(group, nodes, depthOf(item) + 1);
  group.hidden = false;

  item.setAttribute("aria-expanded", "true");
  setDirIcons(item, true);
}

function collapse(item) {
  childGroup(item).hidden = true;
  item.setAttribute("aria-expanded", "false");
  setDirIcons(item, false);
  // 畳んだ中に着地点が居ることがある（IMP-248）。
  refreshFocusTarget();
}

// shownTarget は、ツリーで強調する対象を返す（DSP-302, IMP-250）。
//
// **`state.doc ?? state.target`** とする。状態画面の間は画面の対象を強調する——v1.0.0 は state.doc
// しか見ておらず、状態画面の間も前の文書が強調されたまま残っていた（BUG-012）。
function shownTarget() {
  return state.doc ?? state.target;
}

// markSelected は表示中の文書（状態画面の間はその対象）のノードだけを選択状態にする（DSP-330）。同じ文書の再描画では、
// これだけを呼ぶ（navigate.js の showDocument。BUG-101）。
export function markSelected() {
  const shown = shownTarget();
  const current = shown && !shown.outsideTree ? shown.path : "";

  for (const item of $("tree").querySelectorAll("li[data-path]")) {
    const selected = item.dataset.path === current;
    item.classList.toggle("selected", selected);

    if (selected) {
      item.setAttribute("aria-selected", "true");
    } else {
      item.removeAttribute("aria-selected");
    }
  }
}
