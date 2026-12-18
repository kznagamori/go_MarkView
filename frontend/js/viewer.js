// viewer.js — 本文の挿入と後処理の順序（IMP-220, IMP-223）。
//
// **Go を経由しない文字列を innerHTML に渡さない**（IMP-220）。UI 文言の挿入は
// textContent を使う。doc.html は Go 側でサニタイズ済みであり（IMP-116）、
// フロントエンドで追加のサニタイズは行わない。
//
// **本文の飾り付け（Alerts のアイコン・見出しのアンカー・読み込みに失敗した画像。手順 4〜6）は
// decorate.js にある**（IMP-225, IMP-226, IMP-227）。ここは手順の順序と、リンク・スクロール・
// フォーカス・再描画で引き継ぐ状態を持つ。

import { state } from "./state.js";
import { S, warningText } from "./strings.js";
import { hideStateScreen, isAboutOpen, isEditorsOpen } from "./overlay.js";
import { isExpandOpen } from "./expand.js";
import { isTreeFilterFocused } from "./treefilter.js";
import { isTreeSortFocused } from "./treesort.js";
import { closeContextMenu } from "./contextmenu.js";
import { applyEditMode, isEditableBlock, isEditableCell } from "./editmode.js";
import { restoreSelection } from "./format.js";
import { renderOutline, observeHeadings, syncActive } from "./outline.js";
import { attachCopyButtons } from "./copy.js";
import { dismissDiagramTooltip, drawDiagrams, drawMath, startDrawing } from "./lazy.js";
import { attachImageButtons, captureMedia, numberImages, restoreMedia } from "./media.js";
import { leaveDocument } from "./docswitch.js";
import { applyPlainLinks, isOwnRef, isPlainLink } from "./refs.js";
import { closeSearch } from "./search.js";
import { decorateAlerts, decorateHeadings, markBrokenImages } from "./decorate.js";
import { attachSortButtons, captureSort, restoreSort } from "./tablesort.js";
import { applyFrontMatter } from "./frontmatter.js";
import { attachLineNumbers, prepareLineNumbers } from "./linenumbers.js";
import { closePngPanel, isPngSaving, onRenderTookFocus } from "./pngpanel.js";
import { updateStatus, showMessage } from "./status.js";
import { $, findInDocument, linkHref, openAncestorDetails } from "./util.js";

// **描画スモークは markBrokenImages を viewer.js から読む**（BR-054, UT-811）。viewer.js を動的に読むのは、
// その連結（viewer.js が import するモジュールのどれか）の失敗を 1 件の失敗として捉えるためであり、
// decorate.js を直接読むと viewer.js の連結の失敗が見えなくなる。
export { markBrokenImages };

let onFollow = null;

// initViewer は本文のイベントを配線する（IMP-211, IMP-223）。
//
// **#markdown に置く。** リンクごとに付けない。**拡大画面（#expand-view）にも置く**——
// 図を本文の外へ移すため、#markdown のリスナは届かない（IMP-253）。expand.js ではなくここに置くのは、
// リンクの既定の動作を止める規則を 1 か所にまとめるためである。
//
// **auxclick も受ける**（AR-060, BUG-016）。中ボタンなど左ボタン以外のクリックは click ではなく auxclick で届き、
// リンクをたどる処理はその既定の動作である（Chromium と WebKitGTK 2.46 以降）。click だけを受けていると、
// WebView2 では Go を通らずにブラウザへ回り、WebKitGTK ではウィンドウの中が遷移して戻れなくなる。
export function initViewer(deps) {
  onFollow = deps.onFollow;
  $("markdown").addEventListener("click", onLinkClick);
  $("expand-view").addEventListener("click", preventLinkDefault);
  for (const id of ["markdown", "expand-view"]) $(id).addEventListener("auxclick", preventLinkDefault);
}

// onLinkClick は本文中のリンクを捕まえる（IMP-223, FR-050, AR-060）。
//
// **href があれば必ず preventDefault する。** WebView 内でのページ遷移を
// 一切発生させない。判断は Go 側に置き、ここではスキームもパスも解釈しない
// （IMP-300, IMP-312）。
function onLinkClick(event) {
  const anchor = event.target.closest("a");
  if (!anchor) return; // 埋め込まれた画像のクリックでは何も起きない（FR-053）

  // 図の中のリンクも同じ経路を通す（FR-050, MD-081）。SVG の <a> は xlink:href に書かれる（BUG-015）
  const href = linkHref(anchor);
  if (!href) return;

  event.preventDefault();

  // **左ボタン以外では何もしない**（AR-060, BUG-016。利用者の判断）。auxclick を実装していない WebKitGTK
  // （2.46 より前）は、中ボタンでも click を出す。既定の動作は上で止めてある
  if (event.button !== 0) return;

  // **編集モードの間は、編集できるセルと図の中のリンクで遷移しない**（FR-142, FR-145, FR-050 の例外）。ダブルクリックの
  // 1 回目で文書が切り替わり、編集を始める前に編集モードが終わるためである。鍵は isEditableCell / isEditableBlock が照合する
  if (isEditableCell(anchor) || isEditableBlock(anchor)) return;

  // **GitHub view の間は、文字として見せている自動リンク（生 HTML のタグの直後の www.）を押しても何もしない**（GitHub では
  // リンクにならない。MD-070, IMP-260。4.160.0。BUG-089）
  if (isPlainLink(anchor)) return;

  // 同一文書内のアンカーだけはフロントエンドで処理する（IMP-223）。
  if (href.startsWith("#")) {
    scrollToAnchor(href.slice(1));
    return;
  }

  // それ以外は生値のまま Go へ渡す（IMP-312）。target="_blank" も同じ経路。
  if (onFollow) onFollow(href);
}

// preventLinkDefault はリンクの中のクリックの**既定の動作（WebView の中での遷移・新しいウィンドウ）だけを止め、
// 何もしない**（IMP-223, AR-060）。使うのは 2 つ——拡大画面へ移した図の中のリンクの click（UI-104, BUG-015。
// 拡大画面は図を見る画面であり、リンクをたどるときは拡大画面を閉じて本文で押す）と、本文と拡大画面の
// auxclick（中ボタンなど左ボタン以外のクリック。BUG-016）である。リンクでない所のクリックは止めない。
function preventLinkDefault(event) {
  const anchor = event.target instanceof Element ? event.target.closest("a") : null;
  if (anchor && linkHref(anchor)) event.preventDefault();
}

// scrollToAnchor は同一文書内の見出しへ移動する（FR-050）。
//
// **スムーススクロールを使わない**（FR-041）。
//
// **移動先は findInDocument で本文の中だけを探す**（IMP-223, AR-053）。v1.0.0 は
// document.getElementById をフラグメントにそのまま使っており、本文に無い id（`#overlay` など）が
// 画面の要素に当たった（BUG-011）。
export function scrollToAnchor(fragment) {
  const target = findInDocument(fragment);
  if (!target) {
    showMessage(S.errLinkNotFound(`#${fragment}`), "error");
    return;
  }

  // **移動先が折りたたみの中にあれば開いてから移動する**（MD-026, IMP-223）。
  openAncestorDetails(target);
  target.scrollIntoView();
  syncActive();
}

// renderDocument は DocumentDTO を画面へ反映する（IMP-220）。
//
// **処理順序を固定する。** 番号は IMP-220 の手順に対応する。
export function renderDocument(doc) {
  const viewer = $("viewer");
  const markdown = $("markdown");

  // scroll.mode === "keep" のために、差し替える前の位置を控える（IMP-321）。
  const previousTop = viewer.scrollTop;

  // 0a. 引き継ぐ状態を控える、または解除する（DSP-352）。
  //     **ここはまだ前の描画の鍵（state.doc.refKey）で照合する**——0b より前に置く。
  //     **右クリックメニューはどちらの場合も閉じる**（IMP-249。メニューが指していたリンクや選択範囲が無くなる）。
  //     **控えるより前に閉じる**——開く前のフォーカス（チェックボックス）へ戻してから、その順番を控える。
  //     **編集欄はここでは開いていない**（4.75.0）——開いている間は再描画を blockedit.js が控える（IMP-264）。
  closeContextMenu();
  //     図のノードのツールチップもどちらの場合も消す（差し替えた後では消す契機が届かない。IMP-231。BUG-059）
  dismissDiagramTooltip(markdown);
  const kept = doc.sameDocument ? captureRedraw(markdown) : null;
  if (!doc.sameDocument) leaveDocument();
  //     図の保存の枚は、同じ文書の再描画なら閉じる。**保存の途中なら閉じない**（作り始めた画像のまま。UI-058, IMP-254）。
  //     文書の切り替えでは leaveDocument が閉じ、保存の途中なら取りやめる
  else if (!isPngSaving()) closePngPanel(false);

  // 0b. 状態を新しい文書へ移す（IMP-250）。以降の照合は新しい鍵で行う（IMP-260）。
  //     **この位置から動かさない**——F5 や更新検知では鍵が変わる（IMP-102）。
  state.doc = doc;
  // 文書を表示している間、状態画面の対象は持たない（IMP-210）。ステータスとツリーは state.doc を見る。
  state.target = null;

  // 0c. 行番号の列を出すか・桁・列の幅を当てる（IMP-267。FR-028。4.125.0）。**9 より前、1 より前に行う**——
  //     9 のスクロール位置を列のある組みで決める（後から列を付けると本文が狭まり、アンカーや復元した位置が下へ
  //     ずれた）。差し替える前に測るので、新しい本文を測るためだけに組み直させない。目印を集めるのは 10a。
  prepareLineNumbers(doc);

  // 0. 検索を閉じる（FR-080, IMP-241）。包んだ <mark> を解いてから
  //    差し替える。ここを飛ばすと、検索状態が前の文書の <mark> を
  //    指したままになる。**同じ文書の再描画でも閉じる**（DSP-352）。
  closeSearch();

  // 1. 一度に挿入する。分割挿入や逐次追加を行わない（AR-052）。
  markdown.innerHTML = doc.html;
  noteDetails(markdown);

  // 1a. 文書の種類を本文の器に写す（4.75.0）。画像ファイルなら is-image-file（市松模様と中央への配置。DSP-129）。
  //     **判断は doc.kind で行い、HTML の class を見ない**——生 HTML でも .image-file を書ける（IMP-128, IMP-302）。
  markdown.classList.toggle("is-image-file", doc.kind === "image");
  //     Markdown なら is-markdown（GitHub view の体裁を当てる相手。DSP-024, IMP-269。4.131.0）
  markdown.classList.toggle("is-markdown", doc.kind === "markdown");
  //     図のファイルで図が 1 つも無ければ、本文の先頭に No diagrams found. を差し込む（FR-025, FR-026, DSP-273）。
  //     **文言はここで textContent で入れる**——UI 文言を Go に書かない（IMP-290）。Go は noDiagrams だけを渡す
  if (["plantuml", "mermaid", "wavedrom"].includes(doc.kind) && doc.noDiagrams) {
    const note = document.createElement("p");
    note.className = "no-diagrams";
    note.textContent = S.noDiagrams;
    markdown.insertBefore(note, markdown.firstChild);
  }

  // 1b. Front Matter の見せ方を当てる（IMP-268。FR-029。4.116.0）。**1 と同じタスクの中で、描かせる前に行う**——
  //     Go は表と原文の両方を hidden を付けずに出す（IMP-125）ため、遅らせると両方が一瞬見える。
  applyFrontMatter(markdown);

  // 2. 状態画面を隠す。
  hideStateScreen();

  // 3. コピーボタンを付与する（IMP-221）。
  attachCopyButtons(markdown);

  // 3b. GitHub view の間は文字として見せる自動リンクに印を付ける（IMP-260, IMP-269。4.160.0。BUG-089）。
  applyPlainLinks(markdown);

  // 4. GitHub Alerts のアイコンを付与する（IMP-225）。
  decorateAlerts(markdown);

  // 5. 見出しにアンカーを付与する（IMP-227, MD-020）。
  decorateHeadings(markdown);

  // 5a. 画像に番号を振る（IMP-228）。**6 より前**——6 で読み込みに失敗した画像が置き換わると数えられない。
  numberImages(markdown);

  // 6. 画像の読み込み失敗を捉える配線を行う（IMP-226, DSP-123）。
  //    **遅らせすぎない。** 配線までに読み込みが終わった画像は error を
  //    受け取れないため、markBrokenImages が既に失敗しているものを別途拾う。
  markBrokenImages(markdown);

  // 6a. 同じ文書なら、読み手が開閉を変えた <details> を、同じ順番のものについて同じ状態にする（FR-014, DSP-352）。
  //     **9 より前に行う**——開閉で高さが変わり、先にスクロール位置を合わせると位置がずれる。
  if (kept) restoreDetails(markdown, kept.details);

  // 6b. 控えた原寸表示を当て直しを待つ集合に置いてから、読み込みの済んだ画像を包んでボタンを置く
  //     （IMP-228, DSP-352）。図は描画が終わってから当て直す（手順 8 の onDiagramSettled）。
  restoreMedia(kept ? kept.media : null);
  attachImageButtons(markdown);

  // 6c. GFM の表に並べ替えのボタンを付け、控えた並べ替えを当て直す（IMP-229, DSP-352）。**新しい鍵で
  //     照合する**（0b の後）。書き込みの直後（trigger が edit）は行の並びを保つ（FR-130）。
  attachSortButtons(markdown);
  restoreSort(kept ? kept.sort : null, doc.trigger);

  // 6d. 編集モードの状態を画面へ写す（IMP-260）。**新しい鍵で照合する**（0b の後）。チェックボックスの
  //     有効化とセルの印は差し替えた本文に付け直す。6c の並べ替えのボタンより後に置く（セルの子を数えない）。
  applyEditMode(doc);
  //     自分の修飾の書き込みの直後（trigger が edit）なら、控えた選択を同じ文字に当て直す（IMP-265, FR-146）。
  //     それ以外の再描画では控えを捨てる（DSP-352）
  restoreSelection(doc.trigger);

  // 7. スクロール連動の監視対象を作り直す（IMP-222）。
  observeHeadings(markdown, doc.headings);

  // 8. needsMermaid / needsKaTeX に応じて遅延ロードする（IMP-230, NFR-013）。
  //    **await しない。** 読み込みと描画で本文の表示をブロックしない（NFR-012）。
  //    **描画の世代を 1 つ進め、Mermaid・PlantUML・WaveDrom に同じ番号を渡す**（IMP-230）。前の描画の図は、
  //    ここから先は描かれず、DOM にも書き込まれない。
  //    図を 1 つ描き終えるたびに media.js の onDiagramSettled が、両方を出し終えたら
  //    onAllDiagramsSettled が呼ばれる（IMP-230, IMP-228）。PlantUML と WaveDrom は条件を付けずに描く（drawDiagrams）。
  drawDiagrams(markdown, doc.needsMermaid, startDrawing());
  if (doc.needsKaTeX) drawMath(markdown);

  // 9. スクロール位置を設定する（13 章 ScrollDTO）。
  applyScroll(viewer, doc.scroll, previousTop);

  // 10. アウトラインとステータスを更新する。
  renderOutline(doc.headings);
  // 9 で位置を飛ばしているため、監視の通知を待たずにここで合わせる（IMP-222）。
  syncActive();
  updateStatus();

  // 変換時の警告はステータスの一時メッセージで伝える（IMP-302, FR-110）。
  // 未知の Kind は無視される（IMP-290）。
  const warning = doc.warnings.map(warningText).find(Boolean);
  showMessage(warning, "warning");

  // 10a. 差し替えた本文の行の目印を集めて見張る（IMP-267。FR-028。4.116.0。列の幅は 0c で当てた）。番号を置くのは
  //      次のフレーム以降であり、本文の表示を待たせない（NFR-012）。図の描き終わり・画像の読み込みで本文の大きさが
  //      変わるたびに置き直る（ResizeObserver）。
  attachLineNumbers(markdown);

  // 11. 本文ペインへフォーカスを移す（UI-051, IMP-220）。**ただし同じ文書で、控えたチェックボックスと
  //     同じ順番のものがあれば、そこへ移す**（FR-014, UI-051 の例外）。保存の途中の枚の中から移すときは、移す前に
  //     控えさせる（保存が終わった時点でまだ本文ペインにあれば、開いたボタンへ戻す。IMP-254 の手順 7。4.117.0）
  onRenderTookFocus();
  if (!focusKeptCheckbox(markdown, kept)) focusViewer();
}

// openByDocument は、文書に open と書かれていて、はじめから開いている <details>（BUG-081）。読み手が開閉を変えたかを、
// いまの状態と比べて見分けるために持つ。本文を差し替えた要素は、誰も持たなくなれば消える。
let openByDocument = new WeakSet();

// noteDetails は、差し替えた直後の（まだ誰も触っていない）<details> の開閉を控える（IMP-220 の手順 1）。
function noteDetails(markdown) {
  openByDocument = new WeakSet(markdown.querySelectorAll("details[open]"));
}

// captureRedraw は、同じ文書の再描画（1.7）で引き継ぐ状態を差し替える前の DOM から控える
// （IMP-220 の手順 0a, DSP-352）。**state.doc を差し替える前に呼ぶ**（前の描画の鍵で照合する）。
//
//   details      **開閉が文書に書かれたものと違う** <details> の、順番（#markdown の中の出現順）といまの開閉
//   checkbox     フォーカスのあるチェックボックスの順番（鍵の合う task の目印を持つものの中で）。無ければ -1
//   sort         表の並べ替えの写し（IMP-229 の captureSort）。無ければ null
//   media        原寸表示の写し（IMP-228 の captureMedia）。無ければ null
//
// **チェックボックスの順番は目印の番号を読まずに数える。** 鍵を読むのは refs.js だけであり（IMP-260）、
// 鍵の合う task の要素を文書の順に並べたときの位置は、目印の番号（Go 側が文書の順に振る。IMP-120）と
// 一致する。
function captureRedraw(markdown) {
  const details = [];
  markdown.querySelectorAll("details").forEach((element, index) => {
    if (element.open !== openByDocument.has(element)) details.push({ index, open: element.open });
  });

  const active = document.activeElement;
  const checkbox = markdown.contains(active) ? ownTaskCheckboxes(markdown).indexOf(active) : -1;

  return { details, checkbox, sort: captureSort(), media: captureMedia() };
}

// restoreDetails は控えた順番の <details> を、控えた開閉に戻す（IMP-220 の手順 6a, FR-014）。
//
// **開いたものだけでなく、閉じたものも戻す**——はじめから開いている折りたたみ（<details open>）を閉じた読み手に、再描画の
// たびに開いて見せない。**触っていないものは文書のとおりのままにする**——書き手がエディタで open を書き足せば開き、
// 消せば閉じる。順番が文書の中に無くなっていれば何もしない（折りたたみを消す編集の後など）。
function restoreDetails(markdown, details) {
  const all = markdown.querySelectorAll("details");
  for (const { index, open } of details) {
    if (index < all.length) all[index].open = open;
  }
}

// focusKeptCheckbox は控えた順番のチェックボックスへフォーカスを戻し、戻したら true を返す
// （IMP-220 の手順 11, FR-014）。**ダイアログ・拡大画面の表示中は動かさない**（focusViewer と同じ）。
function focusKeptCheckbox(markdown, kept) {
  if (!kept || kept.checkbox < 0 || isFocusHeldElsewhere()) return false;

  const target = ownTaskCheckboxes(markdown)[kept.checkbox];
  if (!target) return false;

  target.focus({ preventScroll: true });
  return true;
}

// ownTaskCheckboxes は鍵の合うタスクのチェックボックスを文書の順に返す（IMP-260）。
function ownTaskCheckboxes(markdown) {
  return [...markdown.querySelectorAll('input[type="checkbox"]')].filter((input) => isOwnRef(input, "task"));
}

// focusViewer は本文ペインへフォーカスを移す（UI-051, IMP-220 の手順 11）。
//
// **キーボードでのスクロールは、スクロールする器がフォーカスを持って初めて
// 効く。** html と body は overflow: hidden であり、実際にスクロールするのは
// #viewer だけである。外にフォーカスがあると PageUp / PageDown / Home / End /
// 方向キーは届いていても動かせる器が無い。
//
// **preventScroll: true とする。** フォーカス移動に伴うスクロールが、直前の
// 手順 9（applyScroll。DSP-350）を打ち消しうる。F5 で位置が維持されず
// （FR-015）、Alt+← で復元されない（FR-051）。
//
// **ダイアログを表示している間は奪わない。** ダイアログは開いたままファイル
// 更新の自動検知（FR-014）を受けうる。背後の本文へフォーカスが移ると、
// フォーカストラップ（IMP-251, IMP-252）が破れる。
//
// **検索バーへの配慮は要らない。** 手順 0 の closeSearch が既に閉じており、
// 入力欄にフォーカスがあれば自分で本文へ戻している（IMP-241）。
//
// **本文ペインへフォーカスを移す箇所は、すべてこの関数を通す**（手順 11、IMP-244 の Esc による編集の
// 取り消し、IMP-253 の拡大画面を閉じたとき、IMP-260 / IMP-262 の編集欄を閉じたとき）。他のモジュール
// へは main.js が deps.focusViewer として渡す（viewer.js を import すると循環しうる。IMP-201）。
export function focusViewer() {
  if (isFocusHeldElsewhere()) return;

  $("viewer").focus({ preventScroll: true });
}

// isFocusHeldElsewhere は、本文へフォーカスを移してはならない画面（ダイアログ・拡大画面）が開いて
// いるか、ツリーのフィルターの枚・並べ替えの枚の中にフォーカスがあるかを返す（IMP-220 の手順 11 の条件 2, UI-051。
// 並べ替えの枚は 4.116.0）。**図の保存の枚は数えない**（手順 0a で閉じる。保存の途中の枚は操作できない。UI-051）。
//
// **枚は「開いている」ではなく「中にフォーカスがある」で判定する**（BUG-039）。枚は再描画と文書の切り替えでも
// 開いたまま残る（DSP-352）。開いているだけで奪わないと、枚を開いたままツリーから開いた文書で PageUp / PageDown が
// 効かない（BUG-007 と同じ症状。IMP-248）。**別の文書へ切り替わっても、枚の中のフォーカスは残す**（利用者の判断）。
// 枚を自動で閉じる経路（closeTreeFilter(false) / closeTreeSort(false)）は、閉じてからここを通るため当たらない。
function isFocusHeldElsewhere() {
  return isAboutOpen() || isEditorsOpen() || isExpandOpen() || isTreeFilterFocused() || isTreeSortFocused();
}

// applyScroll は ScrollDTO の mode に従って位置を決める（IMP-302）。
//
// **スムーススクロールを使わない。** アンカーへは即座に移動する（FR-041）。
function applyScroll(viewer, scroll, previousTop) {
  switch (scroll.mode) {
    case "anchor": {
      // 開いた直後のアンカー復元も、本文のリンクと同じ findInDocument を通す（IMP-223）。
      // scroll.anchor は Go 側が復号したフラグメントで、接頭辞を付けていない（IMP-302）。
      const target = scroll.anchor ? findInDocument(scroll.anchor) : null;
      if (target) {
        openAncestorDetails(target);
        target.scrollIntoView();
        return;
      }
      // 見出しが見つからない場合は先頭へ。位置を動かさないと、リンクを
      // 踏んだのに何も起きていないように見える。
      viewer.scrollTop = 0;
      return;
    }

    case "restore":
      viewer.scrollTop = scroll.top;
      return;

    case "keep":
      viewer.scrollTop = previousTop;
      return;

    default:
      viewer.scrollTop = 0;
  }
}
