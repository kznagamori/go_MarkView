// sheets.js — 枚と右クリックメニューの排他の登録簿（UI-033, UI-034, UI-058, IMP-254, IMP-271, IMP-272）。
//
// **自前の他のモジュールを import しない**（IMP-200）。図の保存の枚はほかの 3 つ（ツリーのフィルターの枚・並べ替えの
// 枚・右クリックメニュー）と、フィルターの枚と並べ替えの枚は互いに閉じ合う。**図の見た目の枚（4.169.0）は、ほかのすべてと
// 閉じ合う**（UI-028）。開く側が閉じる側を import すると循環するため、各モジュールは初期化で自分の閉じる関数をここへ登録し、開く直前に willOpen を呼ぶ。
//
// **後から開いた方を残す**（UI-058）。**右クリックメニューとツリーの 2 つの枚は同時に開ける**（UI-033, UI-034）。

// EXCLUDES は「開くもの → 閉じるもの」（IMP-254 の表）。menu は右クリックメニュー・ツリーのメニュー・文字色の一覧・コメントペインの
// 上端のメニュー。commentbubble は読むだけの吹き出し（**コメントの入力欄は閉じない**——入力を捨てない。FR-140。4.169.0）
const EXCLUDES = {
  treefilter: ["treesort", "pngpanel", "diagramstyle", "commentbubble"],
  treesort: ["treefilter", "pngpanel", "diagramstyle", "commentbubble"],
  pngpanel: ["treefilter", "treesort", "menu", "diagramstyle", "commentbubble"],
  menu: ["pngpanel", "diagramstyle", "commentbubble"],
  diagramstyle: ["treefilter", "treesort", "pngpanel", "menu", "commentbubble"],
  commentbubble: ["treefilter", "treesort", "pngpanel", "menu", "diagramstyle"],
};

// ALL_SHEETS は、拡大画面・情報ウィンドウ・エディタ選択ウィンドウを開くときに閉じる枚のすべて（UI-028, UI-033, UI-034, UI-058）。
// **枚を足したら、EXCLUDES とここに足す。**
export const ALL_SHEETS = ["treefilter", "treesort", "pngpanel", "diagramstyle", "commentbubble"];

// 名前 → close(restoreFocus)。閉じたら true を返す関数
const registry = new Map();

// registerSheet は閉じる関数を登録する（各モジュールの初期化から 1 度）。name: 'treefilter' | 'treesort' |
// 'pngpanel' | 'menu' | 'diagramstyle' | 'commentbubble'。
export function registerSheet(name, close) {
  registry.set(name, close);
}

// willOpen は name を開く直前に呼ぶ。同時に開かないものを close(false) で閉じる（自動で閉じる。フォーカスは
// 各モジュールが「閉じる枚の中にあれば本文ペインへ」移し、続けて開くものが自分の中へ移す。UI-058）。
export function willOpen(name) {
  closeSheets(EXCLUDES[name] || []);
}

// closeSheets は names の枚を自動で閉じる（拡大画面・情報ウィンドウ・エディタ選択ウィンドウを開く入口と、
// ファイルツリーペインを隠したとき。UI-033, UI-034, UI-058, FR-122）。登録されていない名前は飛ばす。
export function closeSheets(names) {
  for (const name of names) {
    const close = registry.get(name);
    if (close) close(false);
  }
}
