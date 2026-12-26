// status.js — ステータス領域（UI-060, DSP-150, DSP-151）。
//
// 通知先はステータス領域・本文中・状態画面の 3 か所に限る。
// モーダルダイアログを使わない（FR-110, UI-052）。

import { errorLevel, errorText } from "./errortext.js";
import { S } from "./strings.js";
import { state } from "./state.js";
import { $, clear } from "./util.js";

// 一時メッセージの表示時間（DSP-151）。
const MESSAGE_MS = 5000;

// LRM は見えない「左から右」の印（DSP-150。BUG-048）。パスの行は、先頭を省略するために右から左で描く
// （components.css の .status-path-text）。**挟まないと、英字より前にある / や数字が「右から左」の並びに入り、末尾に
// 回って見える。** <bdi> や unicode-bidi: isolate は、WebKitGTK で長いパスの省略記号が文字に重なるため使わない。
const LRM = "\u200E";

let messageTimer = 0;

// imageSize は画像ファイルの本来の寸法（{ doc, width, height }。UI-060, DSP-150, IMP-228）。読み込みを待って
// media.js が setImageSize で入れる。**どの文書の寸法かを doc で持つ**——文書を差し替えるたびに DocumentDTO は
// 新しいオブジェクトになるため、前の画像の寸法が次の文書に残らない（空にし忘れる経路を作らない）。
let imageSize = null;

// setImageSize は表示中の画像ファイルの本来の寸法を受け取り、ステータス領域へ出す（IMP-228）。
// 固有の大きさを持たない SVG と読み込みに失敗した画像では呼ばれない（大きさだけを出す。UI-060）。
export function setImageSize(width, height) {
  imageSize = { doc: state.doc, width, height };
  updateStatus();
}

// updateStatus は表示中の文書、または状態画面の対象からステータス領域を組み立てる
// （DSP-150, DSP-302）。
//
// **左のパスは `state.doc ?? state.target` から出す**（IMP-250）。状態画面（confirm-large /
// too-large / render-error）の間は画面の対象のパスを出し、**右の文字コード・行数は出さない**
// （描画していない）。v1.0.0 は state.doc しか見ておらず、状態画面の間も前の文書のパスが残っていた
// （BUG-012）。
//
// 文言は textContent で入れる。Go を経由しない文字列を innerHTML へ渡さない
// （IMP-220）。
export function updateStatus() {
  const path = $("status-path");
  const meta = $("status-meta");

  clear(meta);

  const shown = state.doc ?? state.target;
  if (!shown || !shown.displayPath) {
    // 対象が分からない状態画面（回復したパニック。IMP-310）と welcome は空にする。
    // ツールチップも残さない。
    clear(path);
    path.title = "";
    return;
  }

  // ツリー外の文書は絶対パスの末尾に印を付ける（FR-052, DSP-150）。
  //
  // **印だけ淡い色にするため要素を分ける。** 1 つの textContent に
  // 混ぜると、パスと同じ --fg-muted になってしまう。
  clear(path);

  const text = document.createElement("span");
  text.className = "status-path-text";
  text.textContent = `${LRM}${shown.displayPath}${LRM}`; // 印を入れるのは見える文字だけ。title には入れない
  path.appendChild(text);

  if (shown.outsideTree) {
    const mark = document.createElement("span");
    mark.className = "status-outside";
    mark.textContent = ` ${S.outsideTree}`;
    path.appendChild(mark);
  }

  path.title = shown.path;

  // 右の項目は描画した文書にだけ出す（DSP-302）。
  if (!state.doc) return;

  // 倍率は 100 % 以外のときだけ出す（FR-081）。等倍が既定であり、常に
  // 表示すると変更されていることが目に留まらなくなる。
  const items = state.doc.kind === "image" ? imageItems(state.doc) : [state.doc.encoding, S.statusLines(state.doc.lineCount)];
  if (state.zoom !== 100) items.push(S.statusZoom(state.zoom));

  for (const text of items) {
    const item = document.createElement("span");
    item.className = "status-item";
    item.textContent = text;
    meta.appendChild(item);
  }
}

// imageItems は画像ファイルの右の項目（UI-060, DSP-150）。**文字コードと行数の代わりに、寸法とファイルの大きさ**。
// 寸法は読み込みの後に足す（それまでは大きさだけ）。
function imageItems(doc) {
  const items = [];
  if (imageSize && imageSize.doc === doc) items.push(S.statusImageSize(imageSize.width, imageSize.height));
  items.push(S.statusFileSize(doc.fileSize));
  return items;
}

// notifyError は ErrorDTO（IMP-307）をステータス領域の一時メッセージに出す（IMP-315, DSP-151）。
//
// **ErrorDTO を出すときは必ずここを通す。** 文言（errorText）と色（errorLevel。拒んだ知らせは警告）を
// 種別から決める。呼び出し側で "error" を渡すと、警告の種別（edit-busy など。IMP-315）が経路によって
// 違う色で出る。状態画面の種別は navigate.js の showError が振り分ける（IMP-250）。
export function notifyError(error) {
  if (!error) return;
  showMessage(errorText(error), errorLevel(error));
}

// sticky は 5 秒で消さない情報（`Preparing the PNG...`。UI-060, DSP-151。4.116.0）の控え（{ text, level }）。
// showing はそれをいま出しているか。
let sticky = null;
let showing = false;

// showMessage は一時メッセージを出す（DSP-151, FR-110）。
//
// level は "info" | "warning" | "error"。**積み上げない。** 表示中に新しい
// メッセージが来たら置き換えてタイマを引き直す。options.sticky なら 5 秒で消さず、clearSticky まで控える
// （IMP-254）。**ほかのメッセージに置き換えられても、それが消えるときに控えが残っていれば出し直す**（UI-060 の
// 「保存ダイアログを出すまで出し続ける」）。
export function showMessage(text, level, options) {
  if (!text) return;

  const element = $("status-message");
  element.textContent = text;
  // 溢れる場合は末尾を省略し、全文はツールチップで示す（DSP-151）。
  element.title = text;
  element.dataset.level = level || "info";
  element.hidden = false;

  clearTimeout(messageTimer);
  showing = Boolean(options && options.sticky);
  if (showing) {
    sticky = { text, level };
    return;
  }
  messageTimer = setTimeout(() => {
    if (sticky) showMessage(sticky.text, sticky.level, { sticky: true });
    else element.hidden = true;
  }, MESSAGE_MS);
}

// clearSticky は 5 秒で消さない情報の控えを消し、いま出していれば消す（IMP-254 の手順 5・7、IMP-250 の取りやめ）。
// ほかのメッセージを出している間は、それを消さない（5 秒で消える）。
export function clearSticky() {
  sticky = null;
  if (!showing) return;
  showing = false;
  $("status-message").hidden = true;
}
