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
// **項目の要素の組み立てと、項目の中を読む関数は treenodes.js にある**（IMP-011）。

import * as api from "./api.js";
import { state } from "./state.js";
import { notifyError } from "./status.js";
// 項目の組み立てと項目の中を読む関数（IMP-011 で分けた）
import { childByName, childGroup, depthOf, fill, setDirIcons } from "./treenodes.js";
import { $, clear, baseName } from "./util.js";

let openFile = null;

// ツリーを組み直す世代（IMP-271。4.116.0）。reloadTreeKeepingState は ReadDir の応答が届いた時点で自分の番号が
// 今のものでなければ捨てる——フィルターと並べ替え（IMP-272）を続けて切り替えたとき、古い応答で組み直さない。
// loadTreeRoot も進め、自分の応答も同じく確かめる（ツリールートを読み直した後に前のルートの読み直しで組み直さない・
// 読み直しの後に自分の古い応答で行を二重に足さない）。
let generation = 0;

// 読み直しの途中で控えた展開の状態とスクロール位置（{ opened, top }）。**読み直しの途中で次の読み直しが始まったら、
// 最初に控えたものを引き継ぐ**——途中のツリーは組み直しの最中で、展開し直す前のディレクトリが閉じて見える。
// 読み直しを終えたとき・ツリールートを読み直したときに消す。
let kept = null;

// initFileTree はツリーを初期化する（IMP-211）。
//
// クリックもキーも #tree の 1 か所で受ける。ノードごとに購読すると、展開の
// たびに登録と解除が要る（IMP-322 と同じ考え方）。
export function initFileTree(deps) {
  openFile = deps.onOpen;

  const tree = $("tree");
  tree.addEventListener("click", onClick);
  // キーボード操作（UI-031, IMP-248）。
  tree.addEventListener("keydown", onKeyDown);
  // **roving tabindex の付け替えはここ 1 か所で行う**（IMP-248）。
  // クリック・Tab・キーでの移動のどれで来ても同じ規則になる。
  tree.addEventListener("focusin", onFocusIn);
}

// loadTreeRoot はツリールートを読み直す（FR-030, FR-032）。
//
// **ルート直下だけを読んで展開状態で表示する。** 以降は展開のたびに読む。
export async function loadTreeRoot(root) {
  const label = $("tree-root-name");
  const list = $("tree");

  const mine = ++generation;
  kept = null;
  clear(list);

  if (!root) {
    label.textContent = "";
    label.title = "";
    return;
  }

  // 見出しの下にツリールートのディレクトリ名、ツールチップに絶対パス（UI-030）。**名前の無いファイルシステムの根（/）
  // では、パスそのもの**——空の行にすると、右クリックのメニューを出す場所も無くなる（BUG-063）。
  label.textContent = baseName(root) || root;
  label.title = root;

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
  if (!kept) {
    const opened = [...list.querySelectorAll('li[data-path][aria-expanded="true"]')].map((item) => item.dataset.path);
    kept = { opened, top: body ? body.scrollTop : 0 };
  }
  const { opened, top } = kept;

  const { nodes, error } = await api.readDir("");
  if (mine !== generation) return;
  if (error) {
    kept = null;
    notifyError(error);
    return;
  }

  clear(list);
  fill(list, nodes, 0);
  for (const path of opened) {
    const item = list.querySelector(`li[data-path="${CSS.escape(path)}"]`);
    if (item && item.getAttribute("aria-expanded") !== "true") await expand(item);
    if (mine !== generation) return;
  }

  kept = null;
  markSelected();
  refreshFocusTarget();
  if (body) body.scrollTop = top;
}

// revealCurrent は表示中の文書（状態画面の間はその対象）までの経路を展開し、可視にする
// （DSP-331, DSP-302）。
//
// ツリールートの外を表示している場合は、選択もせず展開もしない（FR-052, UI-030）。
export async function revealCurrent() {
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
  if (target) target.scrollIntoView({ block: "nearest" });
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
  if (openFile) await openFile(item.dataset.path);
}

// onKeyDown はツリーのキーボード操作を扱う（UI-031, IMP-248）。
async function onKeyDown(event) {
  // **修飾キー付きは扱わない。** Alt+← / Alt+→ は履歴の移動である
  // （UI-090, IMP-244）。ここで奪うと戻れなくなる。
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;

  const item = event.target.closest("li[data-path]");
  if (!item) return;

  switch (event.key) {
    case "ArrowDown":
      event.preventDefault();
      moveFocus(item, 1);

      return;

    case "ArrowUp":
      event.preventDefault();
      moveFocus(item, -1);

      return;

    case "ArrowRight":
      // **展開するだけ。子へは移らない**（UI-031）。
      event.preventDefault();
      if (isDir(item) && item.getAttribute("aria-expanded") !== "true") {
        await expand(item);
      }

      return;

    case "ArrowLeft":
      // **折りたたむだけ。親へは移らない**（UI-031, IMP-248 の NOTE）。
      event.preventDefault();
      if (isDir(item) && item.getAttribute("aria-expanded") === "true") {
        collapse(item);
      }

      return;

    case "Enter":
      event.preventDefault();
      await activate(item);

      return;

    default:
      // 他のキーは素通りさせる。
  }
}

// onFocusIn は着地点を、いまフォーカスした項目へ移す（IMP-248）。
function onFocusIn(event) {
  const item = event.target.closest("li[data-path]");
  if (item) setRovingTarget(item);
}

function isDir(item) {
  return item.dataset.dir === "true";
}

// moveFocus は見えている項目の間を 1 つ動く（IMP-248）。
function moveFocus(item, step) {
  const items = visibleItems();
  const next = items[items.indexOf(item) + step];
  if (!next) return;

  next.focus({ preventScroll: true });
  // **block を省かない。** 既定値では本文ペインまで動きうる。
  next.scrollIntoView({ block: "nearest" });
}

// visibleItems は見えている項目を上から順に返す（IMP-248）。
//
// **折りたたまれた中へは降りない。** 群は hidden 属性で切り替えており
// （IMP-202）、hidden ならその配下は見えていない。
// 切り詰めの行（li.tree-more）は data-path を持たないため入らない。
function visibleItems() {
  const out = [];

  walkVisible($("tree"), out);

  return out;
}

function walkVisible(container, out) {
  for (const item of container.children) {
    if (!item.dataset.path) continue;

    out.push(item);

    const group = childGroup(item);
    if (group && !group.hidden) walkVisible(group, out);
  }
}

// refreshFocusTarget は Tab の着地点を 1 つに保つ（IMP-248 の roving tabindex）。
//
// **ツリーを組み直すたびに呼ぶ。** 着地点の要素が組み直しで消えると、
// Tab がツリーを素通りする。
function refreshFocusTarget() {
  const items = visibleItems();
  if (items.length === 0) return;

  const focused = items.find((item) => item === document.activeElement);
  const selected = items.find((item) => item.classList.contains("selected"));

  setRovingTarget(focused || selected || items[0]);
}

// setRovingTarget は tabindex="0" を 1 つだけにする（IMP-248）。
function setRovingTarget(wanted) {
  for (const item of $("tree").querySelectorAll("li[data-path]")) {
    item.tabIndex = item === wanted ? 0 : -1;
  }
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

  const group = childGroup(item);
  clear(group);
  fill(group, nodes, depthOf(item) + 1);
  group.hidden = false;

  item.setAttribute("aria-expanded", "true");
  setDirIcons(item, true);
  markSelected();
  refreshFocusTarget();

  return true;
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

// markSelected は表示中の文書（状態画面の間はその対象）のノードだけを選択状態にする（DSP-330）。
function markSelected() {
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
