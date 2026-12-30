// shortcuts.js — キーボードショートカット（UI-090, IMP-244）。
//
// **キー割り当ての唯一の定義**を持つ。ツールバーのツールチップに載せる
// キー表記もここから組み立てる（IMP-290）。文言側にキーを書くと二重管理になる。
//
// window の keydown に 1 つだけリスナを置き、表を引いて処理する。
// 個々の要素にキーハンドラを分散させない（IMP-244）。

import { handleExpandKey, isExpandOpen, isTableExpandOpen } from "./pngwire.js";
import { isContextMenuOpen } from "./contextmenu.js";
import { isUnknownButton } from "./util.js";

// SHORTCUTS は UI-090 の一覧をそのまま写したもの。
//
// label は代表キー。keys が複数あってもツールチップには label だけを載せる。
// label が空のものは、ツールチップを持たない文脈依存の割り当てである。
//
// keys の表記は keyOf が組み立てる形（`Ctrl+Alt+Shift+` + KeyboardEvent.key）
// に揃える。**倍率のキーに別名が並ぶのはキーボード配列の違いによる。**
// US 配列では `+` が Shift+`=`、JIS 配列では Shift+`;` であり、テンキーの
// `+` には Shift が付かない。どの経路でも同じ動作になるよう、実際に届く
// 組み合わせをすべて表に書く。表以外の場所で例外を作らない。
export const SHORTCUTS = [
  { id: "open", keys: ["Ctrl+o"], label: "Ctrl+O" },
  { id: "reload", keys: ["F5", "Ctrl+r"], label: "F5" },
  { id: "theme", keys: ["Ctrl+Shift+t"], label: "Ctrl+Shift+T" },
  { id: "outline", keys: ["Ctrl+Shift+o"], label: "Ctrl+Shift+O" },
  { id: "filetree", keys: ["Ctrl+Shift+e"], label: "Ctrl+Shift+E" },
  { id: "edit", keys: ["Ctrl+e"], label: "Ctrl+E" },
  { id: "search", keys: ["Ctrl+f"], label: "Ctrl+F" },
  { id: "searchNext", keys: ["Enter"], label: "" },
  { id: "searchPrev", keys: ["Shift+Enter"], label: "" },
  { id: "close", keys: ["Escape"], label: "" },
  { id: "back", keys: ["Alt+ArrowLeft"], label: "Alt+←" },
  { id: "forward", keys: ["Alt+ArrowRight"], label: "Alt+→" },
  { id: "zoomIn", keys: ["Ctrl++", "Ctrl+Shift++", "Ctrl+=", "Ctrl+Shift+="], label: "Ctrl++" },
  { id: "zoomOut", keys: ["Ctrl+-", "Ctrl+Shift+-", "Ctrl+_", "Ctrl+Shift+_"], label: "Ctrl+-" },
  { id: "zoomReset", keys: ["Ctrl+0"], label: "Ctrl+0" },
  { id: "copySelection", keys: ["Ctrl+c"], label: "" },
  { id: "about", keys: ["F1"], label: "F1" },
  { id: "quit", keys: ["Ctrl+q"], label: "Ctrl+Q" },

  // v1.1.0（UI-090, IMP-244）。editMode はツールバーのボタンと同じ入口（IMP-260 の toggleEditMode）を通す。
  // undo / redo は、編集モードでもコメントペインを出してもいなければ false を返し、既定の動作を止めない（IMP-263）。
  //
  // **Shift+F10 とアプリケーションキーは載せない。** WebView がこれらのキーで contextmenu イベントを
  // 出すため、右クリックと同じ経路（IMP-249）で受ける。
  { id: "editMode", keys: ["Ctrl+Shift+m"], label: "Ctrl+Shift+M" },
  { id: "undo", keys: ["Ctrl+z"], label: "" },
  { id: "redo", keys: ["Ctrl+y", "Ctrl+Shift+z"], label: "" },

  // v1.2.0（UI-090, IMP-244。4.75.0）。strike は format.js の toggleStrike（ツールバーのボタン・メニューと同じ入口）。
  // **入力欄の中では働かない**——素通しもせず、使えないので false を返して何もしない（FR-146）
  { id: "strike", keys: ["Ctrl+Shift+x"], label: "Ctrl+Shift+X" },

  // v1.2.0 の追加要望（UI-090, IMP-244。4.116.0）。ツールバーのボタンと同じ入口（IMP-267 の toggleLineNumbers・IMP-268 の
  // toggleFrontMatter）を通す。**入力欄の中でも働く**（テキスト編集に関わるキーではない。PASS_THROUGH_IN_INPUT に入れない）。
  // Ctrl+F（search）とは Shift の有無で分かれる（keyOf が修飾子で区別する）
  { id: "lineNumbers", keys: ["Ctrl+Shift+l"], label: "Ctrl+Shift+L" },
  { id: "frontMatter", keys: ["Ctrl+Shift+f"], label: "Ctrl+Shift+F" },

  // GitHub view（FR-072, UI-090, IMP-244。4.131.0）。ツールバーのボタンと同じ入口（IMP-269 の toggleGitHubView）を通す。
  // 入力欄の中でも働く。**編集欄が開いている間は拒む**（toggleGitHubView の入口の refuseIfEditing。FR-140）
  { id: "gitHubView", keys: ["Ctrl+Shift+g"], label: "Ctrl+Shift+G" },

  // コメントペイン（FR-160, UI-090, IMP-244。4.169.0）。ツールバーのボタンと同じ入口（IMP-280 の toggleComments）を通す。入力欄の中でも
  // 働く。**コメントの入力欄が開いている間は拒む**（toggleComments の入口。FR-140）
  { id: "comments", keys: ["Ctrl+Shift+k"], label: "Ctrl+Shift+K" },

  // 本文に重ねるボタン（FR-127, UI-090, IMP-244。4.318.0）。ツールバーのボタンと同じ入口（IMP-274 の toggleOverlayButtons）を通す。
  // 入力欄の中でも働き、編集欄が開いていても拒まない
  { id: "overlayButtons", keys: ["Ctrl+Shift+b"], label: "Ctrl+Shift+B" },

  // 次 / 前の未完了のコメント（FR-164, UI-090, IMP-244。4.186.0）。コメントペインの上端のメニューと同じ入口（IMP-282 の
  // moveToOpenComment）を通す。**ペインを出していなければ false を返し、既定の動作を止めない。** 入力欄の中でも働く
  { id: "nextOpenComment", keys: ["F8"], label: "F8" },
  { id: "prevOpenComment", keys: ["Shift+F8"], label: "Shift+F8" },

  // 右クリックメニューの Select all と同じ範囲を選ぶ（FR-062, IMP-244。4.130.0。BUG-065）。ボタンは無い
  { id: "selectAll", keys: ["Ctrl+a"], label: "" },

  // 「上へ」のボタンと同じ入口（IMP-273 の goUp）を通す（FR-039, UI-035, UI-090。4.131.0）。入力欄の中でも働く
  { id: "treeUp", keys: ["Alt+ArrowUp"], label: "Alt+↑" },
];

// 入力欄にフォーカスがある間、素通しさせる割り当て（UI-090）。
//
// **テキスト編集に関わるものだけを挙げる。** UI-090 は「テキスト編集に
// 関わるキーを優先する」と定めているのであって、入力中はすべてのショート
// カットを止める、とは定めていない。Ctrl+Shift+T などは入力中も効く。
//
// なお Ctrl+C はもともとハンドラを持たない（WebView の既定に任せる。
// FR-062）。ここに挙げるのは、後から誤って結び付けられないようにするため
// である。**Ctrl+A は、どちらのエンジンの既定もその欄の全文を選ぶ**（IMP-244。4.130.0）。
const PASS_THROUGH_IN_INPUT = new Set(["copySelection", "selectAll"]);

// RUN_IN_INPUT は、入力欄の中では素通しせず、エンジンの編集の命令を自分で実行する割り当て（FR-144, IMP-244。4.130.0。
// BUG-050）。**WebKitGTK は Ctrl+Z / Ctrl+Y を入力欄の取り消しに結び付けていない**（取り消す機能はあり、execCommand では
// 戻る）。W1 でも同じ経路を通す（片方だけで確かめた不具合を残さない）。id は execCommand の名前と同じである。
// **ファイルの書き込みの取り消し（IMP-263）へは回さない。**
const RUN_IN_INPUT = new Set(["undo", "redo"]);

// TEXT_INPUTS は「入力欄」として扱う要素（UI-090, IMP-244）。検索バーの入力欄とセル・コードブロックの編集欄とコメントの入力欄だけと
// する（コードブロックの編集欄は 4.75.0、コメントの入力欄は 4.169.0。外すと、中の Ctrl+Z がファイルの書き込みの取り消しへ回る）。
//
// **チェックボックスとラジオボタンを入力欄に数えない。** v1.0.0 は input 要素をすべて入力欄とみなしていた。
// v1.1.0 では再描画の後にフォーカスがチェックボックスへ戻る（IMP-220 の手順 11）ため、そのままでは
// チェックボックスを切り替えた直後の Ctrl+Z / Ctrl+Y が素通しされ、既定の動作にも何も無いため黙って
// 何も起きない（FR-144）。
const TEXT_INPUTS = "input.search-input, input.cell-editor, textarea.code-editor, textarea.comment-input";

// SEARCH_MOVES は検索の移動（Enter / Shift+Enter）。**検索バーの入力欄・本文ペインそのもの（#viewer）・body（どの部品にも
// フォーカスが無い）のときだけ移動へ回す**（FR-080, UI-090, IMP-244。4.115.0 / 4.116.0。**v1.0.0〜v1.2.0-rc.4 の振る舞いを
// 変えた**——それまでは検索バーを開いて一致がある間、どこで Enter を押しても移動になり、ボタンを Enter で押せなかった）。
// それ以外（ボタン・ツリーの項目・枚のラジオボタン・本文の中のリンクとボタンとチェックボックス・編集欄）では表を引いた
// 結果を捨て、既定の動作に任せる（その部品を動かす）。編集欄にフォーカスがある間に回さない決まり（FR-142, FR-145）も
// これに含まれる。
const SEARCH_MOVES = new Set(["searchNext", "searchPrev"]);
const SEARCH_INPUT = "input.search-input";

// 拡大画面を開いている間も既定の動作を残す割り当て（Enter はフォーカスしているボタンの実行。IMP-253）。
const KEEP_DEFAULT_IN_EXPAND = SEARCH_MOVES;

// keys から id を引く表。起動時に 1 度だけ組み立てる。
const byKey = new Map();
for (const shortcut of SHORTCUTS) {
  for (const key of shortcut.keys) byKey.set(key, shortcut.id);
}

let handlers = {};

// initShortcuts は keydown を配線する（IMP-211, IMP-244）。
//
// handlers は id をキーとする処理の表。**未実装のものは渡さない。**
// 押しても無反応になるが、動かない処理を仮に繋ぐより状態がはっきりする。
//
// Alt+F4 と閉じるボタンは OS とウィンドウマネージャが処理するため、
// ここでは扱わない（UI-090）。
export function initShortcuts(deps) {
  handlers = deps || {};

  window.addEventListener("keydown", onKeyDown);

  // マウスのサイドボタン（FR-051 の SHOULD, UI-090, IMP-244。4.75.0）。キャプチャで受ける。
  window.addEventListener("mouseup", onSideButton, true);
  window.addEventListener("mousedown", blockSideButton, true);
  window.addEventListener("auxclick", blockSideButton, true);
}

// SIDE_BUTTONS は MouseEvent.button の値と割り当て（3 が戻る、4 が進む。IMP-244）。
const SIDE_BUTTONS = { 3: "back", 4: "forward" };

// onSideButton はサイドボタンを Alt+← / Alt+→ と同じ入口（back / forward の処理）へ回す（IMP-244）。
//
// **先に既定の動作を止める**——WebView 自身のページの履歴を戻らせない（AR-060）。**Alt+← / Alt+→ と同じ場面
// （右クリックメニュー・文字色の一覧・拡大画面・ダイアログの表示中）では何もしない**（既定の動作は止める）。
// ダイアログの表示中は main.js の guardAll が処理を止める。**L1 ではサイドボタンが左ボタンに化けて届き、戻る・進むには
// 使えない**（FR-051。4.130.0。BUG-064）。
function onSideButton(event) {
  const id = SIDE_BUTTONS[event.button];
  if (!id) return;

  event.preventDefault();
  if (isContextMenuOpen() || isExpandOpen()) return;

  const handler = handlers[id];
  if (handler) handler();
}

// blockSideButton は mousedown と auxclick のサイドボタンの既定の動作を止める（AR-060, IMP-244）。左ボタンに化けた L1 の
// サイドボタンの mousedown も止める（止めないと、編集欄や入力欄からフォーカスが外れる。4.130.0。BUG-064）。
function blockSideButton(event) {
  if (SIDE_BUTTONS[event.button] || isUnknownButton(event)) event.preventDefault();
}

// BLOCKED_WITH_MENU は、右クリックメニューを開いている間も既定の動作だけは止める割り当て（IMP-244）。働かせはしない。
// 戻る・進むは WebView 自身のページの履歴を戻らせない（AR-060。サイドボタンと同じ。4.76.0）。Ctrl+A は、止めないと画面の
// 全体が選ばれ、メニューが控えている選択と食い違う（FR-062。4.130.0）。Alt+↑ は 4.131.0。
const BLOCKED_WITH_MENU = new Set(["back", "forward", "selectAll", "treeUp"]);

// keyLabel はツールチップに載せる代表キーを返す。未定義なら空文字。
export function keyLabel(id) {
  const found = SHORTCUTS.find((s) => s.id === id);
  return found ? found.label : "";
}

function onKeyDown(event) {
  // IME の変換中は何も割り当てない。変換確定の Enter を検索の移動として
  // 拾ってしまう。
  if (event.isComposing) return;

  const id = byKey.get(keyOf(event));

  // **右クリックメニューを開いている間は、Esc 以外の割り当てを働かせず、既定の動作も止めない**（IMP-244）。
  // メニューの中の ↑ / ↓ / Enter / Space / Tab は #contextmenu の keydown が受ける（IMP-249）。止めないと、
  // 検索バーの入力欄でメニューを開いて Paste で Enter を押したとき、Enter が検索の移動へ回る。
  // **ただし Alt+← / Alt+→・Alt+↑・Ctrl+A は、働かせずに既定の動作だけを止める**（上の BLOCKED_WITH_MENU）。
  if (isContextMenuOpen() && id !== "close") {
    if (BLOCKED_WITH_MENU.has(id)) event.preventDefault();
    return;
  }

  // **拡大画面を開いている間は、Esc を下の振り分け（close）で先に扱い、UI-104 の表の残りのキーを
  // 開いている拡大画面へ渡し、それ以外の割り当てを止める**（Ctrl+Q を除く。IMP-244）。止めるときは既定の動作も
  // 抑止する（Ctrl + `+` が WebView 自身の拡大になる）。ただし Enter / Shift+Enter はフォーカスしている
  // 操作バーのボタンの実行に任せる（IMP-253。ダイアログの KEEP_DEFAULT_IN_DIALOG と同じ理由）。**表の拡大画面では、選んだ文字の
  // コピーも WebView に任せる**（FR-126, IMP-259。4.186.0）。
  if (isExpandOpen() && id !== "close" && id !== "quit") {
    if (id === "copySelection" && isTableExpandOpen()) return;
    if (handleExpandKey(event) || (id && !KEEP_DEFAULT_IN_EXPAND.has(id))) event.preventDefault();
    return;
  }

  if (!id) return;

  if (isTextInput(event.target)) {
    if (PASS_THROUGH_IN_INPUT.has(id)) return;
    if (RUN_IN_INPUT.has(id)) {
      event.preventDefault();
      document.execCommand(id);
      return;
    }
  }
  if (SEARCH_MOVES.has(id) && !isSearchMoveTarget(event.target)) return;

  const handler = handlers[id];
  if (!handler) return;

  // **preventDefault はここで一括して呼ぶ**（IMP-244）。個々のハンドラに
  // 書き漏らす余地を残さない。
  //
  // ただしハンドラが false を返したときは「何もしなかった」とみなし、
  // 既定の動作を止めない。検索が閉じているときの Enter が、
  // フォーカス中のボタンの実行（UI-021）を妨げないようにするためである。
  if (handler() === false) return;

  event.preventDefault();
}

// keyOf は KeyboardEvent を SHORTCUTS の表記へ変える。
//
// 修飾子の順序は Ctrl → Alt → Shift に固定する。表と同じ順で並べないと
// 引けない。
//
// **1 文字のキーは小文字へ揃える。** Shift と CapsLock で KeyboardEvent.key の
// 大小が変わるためであり、Shift の有無は修飾子側で区別する。
// CapsLock が入っているだけで Ctrl+O が効かない、という事態を避ける。
function keyOf(event) {
  const parts = [];

  if (event.ctrlKey) parts.push("Ctrl");
  if (event.altKey) parts.push("Alt");
  if (event.shiftKey) parts.push("Shift");
  parts.push(event.key.length === 1 ? event.key.toLowerCase() : event.key);

  return parts.join("+");
}

// isSearchMoveTarget は Enter / Shift+Enter を検索の移動へ回してよいフォーカスの先かを返す（上の SEARCH_MOVES）。
// **本文ペインは #viewer そのものであり、本文の中の要素ではない**（リンクにフォーカスがあれば Enter はリンクを開く）。
function isSearchMoveTarget(target) {
  return target === document.body || target === document.getElementById("viewer") || matches(target, SEARCH_INPUT);
}

// isTextInput はテキストの入力欄にフォーカスがあるかを返す（UI-090, IMP-244）。
function isTextInput(target) {
  return matches(target, TEXT_INPUTS);
}

// matches は target が要素で、selector に合うかを返す。
function matches(target, selector) {
  return Boolean(target) && typeof target.matches === "function" && target.matches(selector);
}
