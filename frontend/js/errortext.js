// errortext.js — エラーと警告の種別（ErrorDTO の Kind）から、文言と色を決める（IMP-290, IMP-315, DSP-151）。
//
// **文言そのものは strings.js に置く**（IMP-290）。ここは対応の表だけを持つ（400 行の目安（IMP-011）で strings.js から
// 分けた。4.191.0）。自前のモジュールは strings.js だけを import する。

import { S } from "./strings.js";

// IMP-315 の Kind と strings.js の文言を 1 対 1 で対応させる表。
//
// **ステータス領域に 1 行で出す種別だけをここに置く。** 状態画面へ出す
// needs-confirm / too-large / render-error は、サイズなどの要素を伴って
// overlay.js が組み立てる（IMP-250, DSP-181）。
const statusText = {
  "not-found": (e) => S.errNotFound(e.path),
  permission: (e) => S.errPermission(e.path),
  "not-supported": (e) => S.errNotSupported(e.path),
  "link-not-found": (e) => S.errLinkNotFound(e.path),
  "open-failed": (e) => S.errOpenFailed(e.path),
  "new-window-failed": () => S.errNewWindow, // FR-054（4.186.0）
  clipboard: () => S.errClipboard,
  "dialog-failed": () => S.errDialogFailed,
  removed: (e) => S.errRemoved(e.path),
  "editor-failed": () => S.errEditorFailed,
  "editor-self": () => S.errEditorSelf,
  "edit-conflict": () => S.errEditConflict,
  "edit-failed": (e) => S.errEditFailed(e.path),
  paste: () => S.errPaste,
  encoding: () => S.warnEncoding,
  "edit-rejected": () => S.errEditRejected,
  "code-locked": () => S.errCodeLocked,
  "format-rejected": () => S.errFormatRejected,
  "comment-rejected": () => S.errCommentRejected,
  "format-widened": () => S.warnFormatWidened,
  "edit-busy": () => S.warnEditBusy,
  // 以下の 4 つはフロントエンドだけが作る（編集欄はフロントエンドにしか無い。IMP-315）
  "edit-held": () => S.warnEditHeld,
  "edit-removed": () => S.warnEditRemoved,
  "removed-editing": (e) => S.warnRemovedEditing(e.path, e.editMode),
  "encoding-editing": (e) => S.warnEncodingEditing(e.editMode),
  // 図の PNG 保存（IMP-315。4.116.0）。png-create だけはフロントエンドが作る（IMP-254）
  "png-create": () => S.errPngCreate,
  "png-invalid": () => S.errPngInvalid,
  "png-exists": (e) => S.errPngExists(e.path),
  "png-permission": (e) => S.errPngPermission(e.path),
  "png-same-file": (e) => S.errPngSameFile(e.path),
  "png-failed": () => S.errPngFailed,
};

// WARNING_KINDS は警告の色（DSP-151）で出す種別（IMP-315 の「ステータス（警告）」。UI-060。4.75.0。
// 利用者の判断）。拒んだ知らせはすべて警告とする。ここに無い種別は "error" で出す。
const WARNING_KINDS = new Set([
  "edit-rejected",
  "code-locked",
  "format-rejected",
  "format-widened",
  "comment-rejected",
  "edit-busy",
  "edit-held",
  "edit-removed",
  "removed-editing",
  "encoding-editing",
]);

// errorText は ErrorDTO（IMP-307）をステータス領域の 1 行に変える。
//
// **未知の Kind は ErrorDTO.message をそのまま出す**（IMP-290, IMP-315）。
// Go 側も英語で組み立てており、文言が空欄になるより理由が読めるほうがよい。
export function errorText(dto) {
  if (!dto) return "";
  const make = statusText[dto.kind];
  return make ? make(dto) : dto.message;
}

// errorLevel は ErrorDTO を出す一時メッセージの種類（"warning" / "error"。DSP-151）を返す（IMP-315）。
// **種別と文言の対応（上の表）と同じ場所で決める**——呼び出し側ごとに決めると、同じ種別が経路によって
// 違う色で出る。
export function errorLevel(dto) {
  return dto && WARNING_KINDS.has(dto.kind) ? "warning" : "error";
}

// warningText は DocumentDTO.warnings の Kind を文言に変える（IMP-302）。
//
// **未知の Kind は無視する。** warnings にはフォールバックの message がない。
export function warningText(kind) {
  const make = statusText[kind];
  return make ? make({ kind }) : "";
}
