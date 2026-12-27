// menuplace.js — 右クリックメニューを出す場所と、メニューの相手の判定（FR-063, UI-085, IMP-249）。
//
// contextmenu.js から分けた（400 行の目安。IMP-011。4.191.0）。**自前のモジュールを import しない。**

// PLACES は場所の判定（IMP-249 の表）。**上から順に見て、最初に当たったものを採る**——入力欄は本文ペインの
// 中にもある（セルの編集欄。FR-063）。kind が null の行（検索バーの入力欄以外の部分と本文中のボタン）では
// 出さない。
const PLACES = [
  { selector: "input.search-input, input.cell-editor, textarea.code-editor, textarea.comment-input", kind: "input" },
  { selector: ".about-licenses", kind: "licenses" },
  // コメントペインの●（FR-063。4.169.0）。**下の #viewer button より先に見る**。項目と実行は comments.js（deps.comments）
  { selector: ".comment-dot", kind: "comment" },
  // 表の拡大画面（UI-104。4.186.0）。Copy と Select all だけを出す
  { selector: "#expand-view button", kind: null },
  { selector: "#expand-view.is-table .expand-stage", kind: "expand" },
  { selector: "#searchbar, #viewer button, #treefilter, #treesort, #pngpanel, #diagramstyle, #commentbubble, #commentpane", kind: null },
  { selector: "#viewer", kind: "viewer" },
  // ファイルツリーの項目とツリールートの名前の行（FR-036。4.75.0）。項目と実行は treemenu.js（deps.treeMenu）
  { selector: "#tree .tree-item, #tree-root-name", kind: "tree" },
];

// rightPressed は、右ボタンの pointerdown の後にまだ contextmenu が来ていないかを表す。**偽のまま contextmenu が
// 来たら、キーボード（Shift+F10 とアプリケーションキー）から開いたとみなす**（UI-085）。WebView は座標を 0 に
// することがあり、座標では見分けられない。
let rightPressed = false;

// menuKeyAt は、Shift+F10 かアプリケーションキーを最後に押した時刻。**この直後に来た contextmenu だけ、相手をフォーカスの
// ある要素とする**（targetOf。BUG-122）
let menuKeyAt = -Infinity;
const MENU_KEY_MS = 1000;

// initMenuPlace はキーの監視を配線する（contextmenu.js の initContextMenu から）。
export function initMenuPlace() {
  window.addEventListener("keydown", onAnyKey, true);
}

// notePointer は、右ボタンを押したかを控える（contextmenu.js の onPointerDown から）。
export function notePointer(event) {
  rightPressed = event.button === 2;
}

// placeOf は要素のある場所 { kind, place } を返す。表のどれにも当たらなければ null。
export function placeOf(target) {
  const found = PLACES.find((entry) => target.closest(entry.selector));
  return found ? { kind: found.kind, place: target.closest(found.selector) } : null;
}

function onAnyKey(event) {
  rightPressed = false;
  if (event.key === "ContextMenu" || (event.key === "F10" && event.shiftKey)) menuKeyAt = performance.now();
}

// targetOf は、何のメニューを出すかを決める要素と、キーボードから開いたか { target, fromKeyboard } を返す。
//
// **キーボードで開いたときは、届いた相手ではなくフォーカスのある要素とする**（IMP-249。BUG-122）——WebKitGTK は、
// フォーカスのある要素の枠の左下の角にあるものへ届ける（丸い●ではその外側、中を開いているフォルダでは、中のいちばん下の
// 行）。event.button では見分けない（WebKitGTK はキーで開いても 2 を入れる）。
export function targetOf(event) {
  const fromKeyboard = !rightPressed;
  rightPressed = false;

  const active = document.activeElement;
  const byKey = fromKeyboard && performance.now() - menuKeyAt < MENU_KEY_MS;
  if (byKey && active instanceof Element && active !== document.body) return { target: active, fromKeyboard };
  return { target: event.target instanceof Element ? event.target : null, fromKeyboard };
}
