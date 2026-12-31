// main.js — 起動処理とイベント配線（IMP-211）。
//
// 各モジュールが export する初期化関数をここから順に呼ぶ（IMP-201）。
// グローバル変数を作らない。window への代入を行わない。
//
// **文書を開く経路と結果の反映（状態画面を出すことを含む）は navigate.js にある**（IMP-250）。
// ここは起動・Go からのイベントの購読・ショートカットとダイアログの配線だけにする。

import * as api from "./api.js";
import { copySavedConfig, disableConfigSave, state } from "./state.js";
import { S } from "./strings.js";
import { initToolbar, applyHistory } from "./toolbar.js";
import { initTooltip } from "./tooltip.js";
import { applyTheme, toggleTheme } from "./theme.js";
import { initZoom, setZoom, stepZoom } from "./zoom.js";
import { applyPanes, initPanes, togglePane } from "./panes.js";
import { focusTree, initFileTree, loadTreeRoot } from "./filetree.js";
import { initTreeMenu, runTreeAction, treeMenuItems } from "./treemenu.js";
import { applyTreeAction, applyTreeRoot, refreshHeldPath } from "./treeroot.js";
import { goUp, initTreeUp, refreshTreeUp } from "./treeup.js";
import { browseEditor, closeEditorDialog, openEditorsForTree, openInEditor, showEditorDialog } from "./editorflow.js";
import { initTreeFilter, isTreeFilterFocused } from "./treefilter.js";
import { initTreeSort, isTreeSortFocused } from "./treesort.js";
import { closeDiagramStyle, initDiagramStyle, isDiagramStyleFocused, syncDiagramStyleButton } from "./diagramstyle.js";
import { ALL_SHEETS, closeSheets } from "./sheets.js";
import { closeTop } from "./closetop.js";
import {
  enterStateScreen,
  followLink,
  goBack,
  goForward,
  isStateScreenError,
  openFromTree,
  openViaDialog,
  reloadCurrent,
  showDocument,
  showError,
} from "./navigate.js";
import { initOutline } from "./outline.js";
import { focusViewer, initViewer } from "./viewer.js";
import { initSearch, openSearch, closeSearch, jump } from "./search.js";
import { initShortcuts } from "./shortcuts.js";
import { initOverlay, showAbout, isAboutOpen, isEditorsOpen } from "./overlay.js";
import { initDnd } from "./dnd.js";
import { initHScroll } from "./hscroll.js";
import { updateDiagramButtons } from "./media.js";
import { andPlace, initPngWiring, isExpandOpen } from "./pngwire.js";
import { closePngPanel, isPngPanelFocused, isPngSaving } from "./pngpanel.js";
import { initTableSort } from "./tablesort.js";
import { initContextMenu, isContextMenuOpen, openButtonMenu } from "./contextmenu.js";
import * as comments from "./comments.js";
import { selectAllIn } from "./menuactions.js";
import { COLORS, applyColor, canColor, canFormat, initFormat, selectionState, toggleStrike, updateFormatButtons } from "./format.js";
import { holdIfEditing, initBlockEdit, refuseIfEditing } from "./blockedit.js";
import { initCellEdit } from "./celledit.js";
import { initCodeEdit } from "./codeedit.js";
import { initCodeView } from "./codeview.js";
import { endEditModeStarting, initEditMode, isEditModeStarting, leaveEditMode, redoEdit, toggleEditMode, undoEdit } from "./editmode.js";
import { notifyError } from "./status.js";
import { initLineNumbers, toggleLineNumbers } from "./linenumbers.js";
import { initFrontMatter, toggleFrontMatter } from "./frontmatter.js";
import { initGitHubView, toggleGitHubView } from "./githubview.js"; // ほかのモジュールは import しない（IMP-200）
import { initLinkRing } from "./linkring.js";
import { initOverlayButtons, toggleOverlayButtons } from "./overlaybuttons.js";
import { $ } from "./util.js";

// PASS_IN_DIALOG はダイアログの表示中も通す割り当て（UI-090, IMP-251）。Esc と、アプリケーションの終了（Ctrl+Q。4.132.0）と、
// Ctrl+A（選ぶ場所をダイアログから決める。selectAll。4.130.0）。**下の guardAll が読み込みのときに使うため、先に置く。**
const PASS_IN_DIALOG = new Set(["close", "quit", "selectAll"]);

// SHORTCUTS の id と処理の対応（UI-090, IMP-244）。
//
// **未実装のものは載せない。** copySelection（Ctrl+C）は WebView の既定に
// 任せるためここには現れない（FR-062）。Alt+F4 と閉じるボタンは OS が処理する。
//
// editMode はツールバーのボタンと同じ入口（toggleEditMode。IMP-260）を通し、開始できない状態なら false を
// 返す。undo / redo は編集モードでなければ false を返し、既定の動作を止めない（IMP-263）。**入力欄の中の取り消しは
// shortcuts.js が実行する**（FR-144）。**右クリックメニューと拡大画面を開いている間のキーは
// shortcuts.js が扱う**（IMP-244, IMP-249, IMP-253）。
//
// 行番号・Front Matter・コメントペイン・GitHub view を切り替えたら、本文から開いた図の保存の枚の位置を求め直す（pngwire.js の andPlace。IMP-254）。
// 倍率は、反映が後から行われるので、initZoom の onApplied で求め直す（IMP-242）
const toggleLines = andPlace(toggleLineNumbers);
const toggleFront = andPlace(toggleFrontMatter);
const toggleGitHub = andPlace(toggleGitHubView);
const toggleCommentPane = andPlace(comments.toggleComments);
const SHORTCUT_HANDLERS = guardAll({
  open: () => openViaDialog(),
  reload: () => reloadCurrent(),
  theme: () => toggleTheme(),
  outline: () => togglePane("outline"),
  filetree: () => toggleFileTree(),
  search: () => openSearch(),
  searchNext: () => jump(1),
  searchPrev: () => jump(-1),
  close: () => closeTop(),
  back: () => goBack(),
  forward: () => goForward(),
  zoomIn: () => stepZoom(1),
  zoomOut: () => stepZoom(-1),
  zoomReset: () => setZoom(100),
  about: () => showAboutDialog(),
  edit: () => showEditorDialog(),
  quit: () => api.quit(),
  editMode: () => toggleEditMode(),
  undo: () => undoEdit(),
  redo: () => redoEdit(),
  strike: () => toggleStrike(),
  lineNumbers: toggleLines, // 4.116.0。編集欄が開いていても拒まない（IMP-244）
  frontMatter: toggleFront,
  gitHubView: toggleGitHub, // 4.131.0。編集欄が開いていれば拒む（toggleGitHubView の入口。IMP-244）
  comments: toggleCommentPane, // 4.169.0。コメントの入力欄が開いていれば拒む（toggleComments の入口。IMP-244）
  overlayButtons: () => toggleOverlayButtons(), // 4.318.0。編集欄が開いていても拒まない（IMP-274）
  nextOpenComment: () => comments.moveToOpenComment(false), // 4.186.0。ペインを出していなければ false（IMP-244）
  prevOpenComment: () => comments.moveToOpenComment(true),
  selectAll, // 4.130.0。ダイアログの表示中も通す（guardAll）
  treeUp: () => goUp(), // 4.131.0。編集欄が開いていても拒まない（IMP-244）
});

// ダイアログ表示中に**既定の動作を奪ってはならない**割り当て（UI-103）。
//
// `Enter` の既定の動作は「フォーカスしている操作要素を実行する」であり、
// これは背後ではなく**ダイアログ自身の操作**である。UI-103 は「初期選択が
// あれば `Open` にフォーカスを置き、ボタンと `Enter` の 2 操作で開ける」と
// 定めており、ここで `preventDefault` すると**その 2 操作目が効かなくなる。**
// 情報ダイアログの `Close` も同じである（UI-100）。
//
// 割り当て自体は止まる（背後の検索へは進まない）ので、両立する。
const KEEP_DEFAULT_IN_DIALOG = new Set(["searchNext", "searchPrev"]);

// guardAll はダイアログ表示中の割り当てを止める（UI-100, UI-103）。
//
// 「表示中は背後のメインウィンドウの操作を受け付けない」を、マウス（暗幕が
// 覆う）だけでなくキーボードでも成り立たせる。**通すのは PASS_IN_DIALOG だけ。**
//
// **2 つのダイアログを同じ条件で止める。** 片方だけ止めると、開いている
// ダイアログの種類で背後の効き方が変わる（IMP-252）。
function guardAll(handlers) {
  const guarded = {};

  for (const [id, handler] of Object.entries(handlers)) {
    guarded[id] = PASS_IN_DIALOG.has(id) ? handler : () => guard(id, handler);
  }

  return guarded;
}

// guard は 1 つの割り当てをダイアログ表示中だけ止める（UI-100, UI-103）。
//
// 止めるときは原則 true を返し、既定の動作も抑止する。false を返すと、
// たとえば `Ctrl` + `+` が WebView 自身のページ拡大として処理されてしまう。
// **例外は KEEP_DEFAULT_IN_DIALOG だけである。**
function guard(id, handler) {
  if (!isDialogOpen()) return handler();

  return !KEEP_DEFAULT_IN_DIALOG.has(id);
}

// isDialogOpen はどちらかのダイアログが開いているかを返す（IMP-252）。
//
// **判定をこの 1 か所にまとめる。** 呼ぶ場所ごとに 2 つを並べて書くと、
// 片方を足し忘れたときに「あるダイアログの表示中だけ背後が効く」になる。
function isDialogOpen() {
  return isAboutOpen() || isEditorsOpen();
}

// selectAll は Ctrl+A の場所を決め、右クリックメニューの Select all と同じ関数で選ぶ（FR-062 の表, IMP-244。BUG-065）。
// **情報ダイアログの表示中はライセンス欄、エディタ選択ダイアログの表示中は何も選ばない**（どちらも既定の動作は止める）。
function selectAll() {
  if (!isEditorsOpen()) selectAllIn(isAboutOpen() ? document.querySelector(".about-licenses") : $("viewer"));
}

// boot は起動時の 1 回だけ実行する（IMP-211）。
async function boot() {
  const init = await api.getInitialState();
  // GetInitialState がパニックを回復してゼロ値を返したか（IMP-211。4.105.0）。往路の config.theme は必ず light / dark
  // （解決済み。IMP-303）であり、空文字はゼロ値でしか届かない。**ゼロ値の設定を当てず**（アウトラインもツリーも
  // 隠れ、フィルターの Diagrams も外れる）、state の初期値（UI-110 の既定値と同じ）で進め、**このウィンドウでは
  // 設定を保存しない**（送れば保存してある設定を既定値で上書きする）。NoteWindowSize は呼んでよい（値を渡さず、
  // ディスクへも書かない。大きさは Go 側が読む。IMP-194）
  const zero = !init.config.theme;
  if (zero) disableConfigSave();

  // OS ごとに変える見た目（DSP-011, DSP-020）の目印。**最初の文書を描く前に入れる**（IMP-211。4.186.0）
  if (init.platform) $("app").dataset.platform = init.platform;

  // テーマの適用を最優先で行い、既定色から切り替わるちらつきを防ぐ（UI-105）。
  applyTheme(zero ? state.theme : init.config.theme);

  // 倍率は復元しない。常に 100 % から始まる（UI-111, UI-115, IMP-242）。
  // state.zoom の初期値が 100 であり、--zoom も未設定時は 100 として効く
  // （DSP-021）ため、起動時に適用する処理は要らない。
  // ゼロ値なら state の初期値をそのまま画面へ書き出す（applyPanes は渡した値を state へ写してから描く）
  applyPanes(zero ? state : init.config);
  // ツリーのフィルター（FR-037。4.76.0）と 4.116.0 の 6 項目（IMP-211）。**写さないと、最初の saveConfig が既定値を
  // 送って保存値を上書きする**（Go 側の ReadDir は保存値で絞り・並べており、画面の状態とも食い違う）
  if (!zero) copySavedConfig(init.config);

  initToolbar({
    onBack: () => goBack(),
    onForward: () => goForward(),
    onOpen: openViaDialog,
    onReload: reloadCurrent,
    onTheme: toggleTheme,
    onOutline: () => togglePane("outline"),
    onFileTree: toggleFileTree,
    onLineNumbers: toggleLines,
    onFrontMatter: toggleFront,
    onComments: toggleCommentPane,
    onOverlayButtons: () => toggleOverlayButtons(),
    onGitHubView: toggleGitHub,
    onEdit: showEditorDialog,
    onEditMode: () => toggleEditMode(),
    onAbout: showAboutDialog,
  });
  initTooltip();
  initFileTree({ onOpen: openFromTree, onRootLoaded: refreshTreeUp, focusViewer });
  // 「上へ」のボタン（IMP-273。4.131.0）。ツリーに項目が無ければ本文ペインへ（フォーカスを body へ落とさない）
  const isBlocked = () => isDialogOpen() || isExpandOpen() || isContextMenuOpen();
  initTreeUp({ api, notify: notifyError, applyTreeAction, focusTree: () => focusTree() || focusViewer(), isBlocked });
  // ツリーのフィルターの枚（IMP-271）と並べ替えの枚（IMP-272）。文言の拡張子は Go の定義から（FR-037）。上で写した値を使う
  initTreeFilter(init.extensions, { focusViewer });
  initTreeSort({ focusViewer });
  initOutline({ focusViewer });
  initViewer({ onFollow: followLink });
  initPanes({ focusViewer });
  initSearch();
  // 行番号の列と Front Matter の切り替え（IMP-267, IMP-268。4.116.0）。押下状態とツールチップを写した値に合わせる
  initLineNumbers();
  initFrontMatter({ closeSearch, focusViewer });
  // GitHub view（IMP-269。4.131.0）。#app の data-view を、最初の renderDocument より前に当てる
  initGitHubView({ closeSearch, closePngPanel, isPngSaving, refuseIfEditing, updateFormatButtons, focusViewer, closeDiagramStyle, syncDiagramStyleButton });
  initOverlayButtons({ closePngPanel, isPngSaving, focusViewer }); // 本文に重ねるボタン（IMP-274。4.318.0）。最初の renderDocument より前
  initLinkRing($("markdown")); // 図の中のリンクのフォーカスの枠（IMP-296。4.326.0）
  initDiagramStyle({ focusViewer }); // 図の見た目の枚（IMP-256。4.169.0）
  initZoom({ isExpandOpen, onApplied: andPlace(() => {}) });
  // エディタ選択ウィンドウを Open 以外で閉じたら Go の控えを捨てさせる（IMP-252）
  initOverlay({ onLink: followLink, onBrowse: browseEditor, onOpenEditor: openInEditor, onCloseEditors: closeEditorDialog });
  initDnd();
  // 図と画像と表のボタン・拡大画面・図の保存の枚（IMP-228, IMP-253, IMP-254, IMP-259。配線は pngwire.js）。上限は Go の定数（IMP-185）
  const limits = { maxPixels: init.pngMaxPixels, maxSide: init.pngMaxSide };
  initPngWiring({ api, notify: notifyError, focusViewer, isDialogOpen, isExpandOpen, limits });
  initTableSort({ closeSearch });
  initCodeView({ closeSearch, onSwitched: updateDiagramButtons }); // 図とコードの切り替え（IMP-257。4.186.0）
  initHScroll(); // 重ねる横スクロールバー（IMP-258。4.186.0）
  // 編集モード（IMP-260〜IMP-263）。書き込みの失敗はステータス領域に出す（DSP-321）
  initEditMode({ api, notify: notifyError, focusViewer });
  // コメントペイン（IMP-280。4.169.0）。最初の renderDocument より前に配線する
  comments.initComments({ api, notify: notifyError, focusViewer, openButtonMenu, isEditModeStarting });
  // 編集欄の共通の部品（IMP-264）とセルの編集欄（IMP-262）。控えたものは届いたときと同じ処理で当てる
  const isTreeSheetFocused = () => isTreeFilterFocused() || isTreeSortFocused();
  const isSheetFocused = () => isTreeSheetFocused() || isPngPanelFocused() || isDiagramStyleFocused();
  initBlockEdit({ api, notify: notifyError, focusViewer, isModalOpen: () => isDialogOpen() || isExpandOpen(), isSheetFocused, applyHeld });
  initCellEdit({ api, notify: notifyError, focusViewer });
  initCodeEdit({ api, notify: notifyError, focusViewer });
  // 選んだ文字の修飾（IMP-265）。ツールバーのボタンと選択の監視
  initFormat({ api, notify: notifyError });
  // 右クリックメニュー（IMP-249）。Copy は WebView 自身のコピー（execCommand）であり、Go を通すのは
  // Copy link address・execCommand が効かなかったときの代わりの経路・Paste の読み取りだけ（AR-062）。
  // セルの編集欄から開いてメニューの外を押したら、フォーカスが外れたものとして取り消す（IMP-262）。
  // ファイルツリーの右クリックメニュー（IMP-270）。項目と実行は treemenu.js、器と開閉は contextmenu.js
  initTreeMenu({ api, notify: notifyError, openFromTree, openEditorsForTree, applyTreeAction, goUp, isTreeSheetFocused, focusViewer });
  initContextMenu({
    copyText: api.copyToClipboard,
    readClipboard: api.readClipboard,
    notify: notifyError,
    extensions: init.extensions,
    openLinkInNewWindow: api.openLinkInNewWindow,
    treeMenu: { items: treeMenuItems, run: runTreeAction },
    comments, // Add comment と、●のメニュー（IMP-280。4.169.0）
    format: { enabled: () => state.editMode, canFormat, canColor, selectionState, toggleStrike, applyColor, colors: COLORS },
  });
  // 戻る・進むの淡色（IMP-323）。起動時の値は InitialStateDTO.History で受け取る——購読より前に起きた
  // 積む処理を取りこぼさない。history:changed と同じ applyHistory を通す
  applyHistory(init.history);
  initShortcuts(SHORTCUT_HANDLERS);

  subscribe();

  state.treeRoot = init.treeRoot;

  if (init.document) {
    showDocument(init.document);
  } else {
    enterStateScreen(init.stateKind || "welcome", init.error);
    // 起動時のパスが読めなかった場合、操作案内はそのままに理由を添える
    // （FR-012, IMP-193）。
    if (init.error && !isStateScreenError(init.error)) {
      notifyError(init.error);
    }
  }

  if (init.treeRoot) await loadTreeRoot(init.treeRoot);
}

// subscribe は Go からのイベントを購読する。**起動時の 1 回のみ**（IMP-322）。
function subscribe() {
  // **編集欄が開いている間は、画面を差し替えるものを控える**（IMP-264 の「保留する」）。閉じた時点で applyHeld が当てる
  const onDocument = (doc) => {
    if (holdIfEditing({ type: "doc", doc })) comments.noteCommentRender(); // 控えたものは 1 つにまとまるので、届いた時点で数える
    else showDocument(doc);
  };
  api.on(api.EVENT.documentOpened, onDocument);
  api.on(api.EVENT.documentChanged, onDocument);

  // 削除されても本文とタイトルは維持する（FR-110, UI-013）。**編集モードは終える**——Go 側は既に終えており、
  // 次に読み込めるまで開始させない（IMP-260, IMP-320, FR-140 の表）。編集欄が開いていれば控え、閉じた時点で終える
  api.on(api.EVENT.documentRemoved, (error) => {
    if (holdIfEditing({ type: "removed", error })) return;
    applyRemoved();
    notifyError(error);
  });

  // ダイアログとドロップでツリールートが変わった（TreeRootDTO。IMP-319）
  api.on(api.EVENT.treeRootChanged, applyTreeRoot);

  // 状態画面の種別は、編集欄が開いていれば控える（IMP-264）。**ドロップを Go が拒んだ edit-busy**（IMP-245）は、
  // 編集欄が開いていれば押して拒んだときと同じく警告を出し、フォーカスを編集欄へ戻す（ダイアログ・拡大画面の
  // 表示中は動かさない。refuseIfEditing）。閉じた後に届いたら警告だけ
  api.on(api.EVENT.error, (error) => {
    // 読み直しに失敗した（描き直しは届かない）。待っているものをやめる（IMP-260, IMP-280）。ドロップを拒んだ知らせは別のこと
    if (error && error.kind !== "edit-busy") {
      endEditModeStarting();
      comments.endCommentWait();
    }
    if (error && isStateScreenError(error) && holdIfEditing({ type: "state", error })) return;
    if (error && error.kind === "edit-busy" && refuseIfEditing()) return;
    showError(error);
  });
  // 戻れるか・進めるか（IMP-323）。seq の古い値は applyHistory が捨てる
  api.on(api.EVENT.historyChanged, applyHistory);
}

// applyRemoved は、表示中のファイルが削除されたことを画面へ写す。編集モードを終え、コメントを書けなくする（FR-140, FR-161）。
function applyRemoved() {
  leaveEditMode();
  comments.endCommentWait();
}

// applyHeld は、編集欄を閉じた時点で控えたものを当てる（IMP-264）。**届いたときと同じ処理へ渡す**——再描画は
// showDocument、状態画面は showError、削除は編集モードを終える（知らせは控えたときに removed-editing で出した）。
// 控えている間にツリールートが変わっていることがあるので、表示用パスを今の値にしてから当てる（BUG-073）。
function applyHeld(item) {
  refreshHeldPath(item.doc ?? item.error);

  if (item.type === "doc") showDocument(item.doc);
  else if (item.type === "state") showError(item.error);
  else if (item.type === "removed") applyRemoved();
}

// toggleFileTree はツリーペインを開閉し、**表示になったらツリーを読み直す**
// （FR-035 の 1 番目の契機。IMP-240）。
//
// **ツールバーのボタンとショートカットの両方がここを通る。** 片方だけに足すと、
// 経路によって挙動が変わる。
//
// **表示になったときだけ読む。** ReadDir は毎回ディスクを読む（IMP-310）ため、
// 閉じる操作や、既に開いている状態で読み直すと、大きなディレクトリで引っかかる
// （NFR-020）。
//
// loadTreeRoot はツリーを作り直すため、利用者が開いていたディレクトリの展開状態は
// 失われ、表示中の文書までの経路だけが開き直される（revealCurrent。DSP-331）。
// FR-035 は展開状態の保持を求めていない。
async function toggleFileTree() {
  // 隠したらツリーの枚（フィルター・並べ替え）も閉じる。枚の中のフォーカスは本文ペインへ（IMP-271, IMP-272）
  if (!togglePane("filetree")) {
    closeSheets(["treefilter", "treesort"]);
    return;
  }

  await loadTreeRoot(state.treeRoot);
}

// showAboutDialog は情報ダイアログを開く（FR-100, UI-100）。
//
// **Go を呼ぶのはここだけとし、overlay.js は受け取った値を描くだけにする**
// （IMP-201）。
async function showAboutDialog() {
  const about = await api.getAbout();

  // **応答を待つ間に拡大画面が開いていれば出さない**（IMP-251）。同じ層（DSP-015）で #expand-view が
  // #overlay より後ろにあるため、出すと拡大画面の下に隠れる。
  if (isExpandOpen()) return;
  closeSheets(ALL_SHEETS); // 同時に開かない（IMP-254, IMP-271, IMP-272）
  showAbout(about);
}

boot();
