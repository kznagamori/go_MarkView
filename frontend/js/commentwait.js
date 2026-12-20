// commentwait.js — コメントの操作の「1 つずつ」（IMP-280。FR-161。4.169.0）。
//
// **コメントの書き込みの応答を待つ間は、次のコメントの操作を受け付けない。** コメントは番号と一覧の版で指す（IMP-324）ので、前の応答の
// 前に送ると必ず古い指示になり、消したコメントが理由も無く戻る。**送る直前の版に付け替える作りにしない**——版の照合は、古い一覧で
// 作った指示が別のコメントや別の文書に当たるのを防ぐためのもので、付け替えると守りが働かない（IMP-109）。
//
// 自前のモジュールのうち state.js だけを import する（IMP-200）。

import { state } from "./state.js";

// tokens は、応答か描き直しを待っている操作 { rev, history, loose, answered, waits }。rev は送ったときの一覧の版、answered は応答が
// 届いたか、waits は描き直しを待つものか。**続けて送った取り消しは、すべての応答と、待つべき数の描き直しが届くまで待つ**——1 つ目の
// 描き直しで待つのをやめると、残りで一覧がずれる間に、次の操作を受け付けてしまう。renders は、その間に文書が描かれた回数
// （どの描き直しがどの取り消しのものかは、届いたものからは分からないので、数で見る）
const tokens = new Set();
let renders = 0;
let configWait = null; // ペインの出し入れの設定が Go へ届くのを待つ間
let epoch = 0; // 文書を切り替えるたびに進める。前の文書の応答を捨てる
let onChange = () => {};

// initCommentWait は、受け付けるかどうかが変わったときに呼ぶ関数を受け取る。
export function initCommentWait(changed) {
  onChange = changed;
}

// isCommentBusy は、コメントの操作をいま受け付けないか（前の操作の応答・描き直し・設定の到着を待っている）。
export function isCommentBusy() {
  return tokens.size > 0 || configWait !== null;
}

// isCommentPending は、取り消し・やり直しを受け付けないか（IMP-263）。**編集モードの取り消しどうしは、続けて押せる**（FR-143。
// 取り消しは一覧の版を持たず、前の応答を待たなくても取り違えない）。
export function isCommentPending() {
  return [...tokens].some((token) => !token.loose);
}

// waitEpoch は、文書を切り替えるたびに変わる番号を返す（待つ間に切り替わったかを見分ける）。
export function waitEpoch() {
  return epoch;
}

// waitForConfig は、ペインを出す設定が Go へ届くまで、コメントの操作を受け付けなくする（届く前の書き込みは拒まれる。IMP-303）。
export function waitForConfig(wait) {
  configWait = wait;
  const done = () => {
    if (configWait === wait) configWait = null;
    onChange();
  };
  wait.then(done, done);
}

// noteCommentRender は、文書を描いたとき（IMP-220 の 0c。state.commentRev を写した後）と、描き直しが届いて控えたときに呼ぶ。待っていた描き直しが届いていれば、
// 待つのをやめる。**取り消し・やり直しは、描き直されたことで見分ける**——本文だけが戻ったときは、一覧の版が変わらない（IMP-109）。
export function noteCommentRender() {
  renders += 1;
  for (const token of tokens) if (!token.history && state.commentRev > token.rev) tokens.delete(token);
  settleHistory();
}

// settleHistory は、続けて送った取り消し・やり直しの応答と描き直しが出そろっていれば、待つのをやめる。
function settleHistory() {
  const sent = [...tokens].filter((token) => token.history);
  if (sent.every((token) => token.answered) && sent.filter((token) => token.waits).length <= renders) {
    for (const token of sent) tokens.delete(token);
  }
}

// endCommentPending は待つのをやめる。leave が真なら文書を離れたとみなし、後から届く応答を捨てる。
export function endCommentPending(leave) {
  tokens.clear();
  if (leave) epoch += 1;
}

// sendComment は書き込みを 1 つ送り、応答（CommentResultDTO）を返す。待つ間に文書が切り替わっていれば null（何もしない）。呼び出しの
// 失敗は、古い指示と同じに扱う。**描き直しを待つときは、届くまで待ち続ける**（応答より先に届いていれば待たない）。
export async function sendComment(call) {
  const token = begin(false);
  const { result, gone } = await answer(call);
  if (gone) return null;
  finish(token, Boolean(result && result.redraw) && state.commentRev <= token.rev);
  return result ?? { changed: false, stale: true, error: null, redraw: false, count: 0, list: null };
}

// sendHistory は取り消し・やり直しを送り、応答（EditResultDTO）を返す。呼び出しが失敗したか、文書が切り替わっていれば null。本文が描き
// 直されるもの（changed が真で comments が null）は、その描き直しが届くまで、コメントの操作を受け付けない。
export async function sendHistory(call) {
  const token = begin(true);
  const { result, gone } = await answer(call);
  if (gone) return null;
  finish(token, Boolean(result && result.changed && !result.comments));
  return result;
}

function begin(history) {
  if (tokens.size === 0) renders = 0;
  const token = { rev: state.commentRev, history, loose: history && state.editMode, answered: false, waits: false };
  tokens.add(token);
  onChange();
  return token;
}

// answer は応答を待つ。呼び出しの失敗は、応答が無かったものとする。gone は、待つ間に文書が切り替わったか。
async function answer(call) {
  const mine = epoch;
  let result = null;
  try {
    result = await call();
  } catch {
    // result は null のまま
  }
  return { result, gone: mine !== epoch };
}

function finish(token, waits) {
  token.answered = true;
  token.waits = waits;
  if (token.history) settleHistory();
  else if (!waits) tokens.delete(token);
  onChange();
}
