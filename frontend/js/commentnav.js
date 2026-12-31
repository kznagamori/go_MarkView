// commentnav.js — 未完了のコメントの移動と、行番号を押した移動（IMP-282, FR-164, FR-160, UI-059, DSP-134。4.186.0）。
//
// 移る先の決め方は commentstate.js の nextOpen が持つ。ここは、画面の上の位置を集めることと、移った先を見せることだけを行う。
// import してよいのは comments.js と commentmenu.js だけとする（IMP-200）。

import { refuseIfEditing } from "./blockedit.js";
import { showCode } from "./codeview.js";
import { DOT_SIZE, dotOf } from "./commentdots.js";
import { compareInFold, currentIndex, foldOf, placeOf, spotOf } from "./commentplace.js";
import { comparePlaces, nextOpen } from "./commentstate.js";
import { closeCommentBubble, deps, flash, isCommentPaneShown, openCommentBubble, refresh, view } from "./commentview.js";
import { elementOfLine } from "./linerows.js";
import { holdHere } from "./readpos.js";
import { state } from "./state.js";
import { showMessage } from "./status.js";
import { S } from "./strings.js";
import { $, openAncestorDetails } from "./util.js";
import { flushZoom } from "./zoom.js";

// moveToOpenComment は、次（backwards が真なら前）の未完了のコメントへ移り、吹き出しを開く（F8 / Shift+F8 と、上端のメニュー）。
// ペインを出していなければ false（既定の動作を止めない。IMP-244）。**Hide done には左右されない。** from は、メニューを開く前に開いて
// いた吹き出し { reading（無ければ null）, rev: そのときの一覧の版 }（メニューから選んだときだけ。BUG-235。4.321.0）。
export function moveToOpenComment(backwards, from = null) {
  if (!isCommentPaneShown()) return false;
  if (refuseIfEditing() || !currentIndex()) return true;

  flushZoom(); // 反映を待っている倍率があれば、先に済ませる（IMP-242）
  const places = reachable();
  const reading = from && from.rev === state.commentRev ? from.reading : view.reading;
  const item = nextOpen(places, startOf(places, backwards, reading), backwards);
  if (item === null) {
    showMessage(S.commentsNoOpen, "info");
    return true;
  }
  reveal(item);
  const dot = dotOf(item);
  if (dot) openCommentBubble(dot);
  return true;
}

// jumpToComment は、一覧の item 番目の所へ移り、付けた文字をしばらく目立たせる（吹き出しの行番号と、控えた文字のボタン）。元の文字が
// 見つからないものでは、書いてある行番号の所へ移る。**描いた図のコードに付けたものなら、その図をコードの表示にしてから移る**（FR-124,
// FR-160）。
export function jumpToComment(item) {
  closeCommentBubble(false);
  deps.focusViewer(); // WebKit は、押したボタンにフォーカスを移さない
  flushZoom();
  const { line, lost } = placeOf(item);
  const element = lost ? null : elementOfLine(line);
  const diagram = element && element.closest(".code-block");
  if (diagram) {
    showCode(diagram);
    currentIndex(); // 見えるようになったコードの行で、位置を求め直す
  }
  flash(item);
  reveal(item);
}

// reachable は、●を出せるコメントの位置 [{ item, y, rank, done }]。閉じた折りたたみの中のものは、見えている見出しの下端の高さとし、
// 文書の順に rank を振る（どれも同じ高さになる。4.196.0）。移るときに開く。隠した Front Matter の中のものは入れない（FR-164）。
function reachable() {
  const folded = [];
  const places = state.comments.flatMap(({ done }, item) => {
    const at = placeOf(item);
    const spot = spotOf(at);
    const fold = spot ? null : foldOf(at);
    if (!spot && !fold) return [];
    const place = { item, y: (spot ?? fold).y, rank: 0, done };
    if (fold) folded.push(place);
    return [place];
  });
  folded.sort((a, b) => compareInFold(placeOf(a.item), placeOf(b.item)) || a.item - b.item);
  folded.forEach((place, i) => (place.rank = i + 1));
  return places;
}

// startOf は、移り始める所 { y, rank, item }。吹き出し（reading）を開いていれば、その●の最後（backwards なら最初）のもの。無ければ、
// 見えている範囲の端——番号は、同じ高さのものを飛ばさない値にする。
function startOf(places, backwards, reading) {
  const open = reading ? places.filter(({ item }) => reading.items.includes(item)) : [];
  if (open.length > 0) {
    open.sort(comparePlaces);
    return open[backwards ? 0 : open.length - 1];
  }
  const { scrollTop, clientHeight } = $("viewer");
  return backwards ? { y: scrollTop + clientHeight, rank: Infinity, item: state.comments.length } : { y: scrollTop, rank: 0, item: -1 };
}

// reveal は、一覧の item 番目の●が見える所までスクロールして、●とハイライトを置き直す。折りたたみの中なら開く。見えていなければ、
// 本文ペインの上から 1/3 に来るようにする（スムーズにしない。FR-041）。
function reveal(item) {
  const at = placeOf(item);
  const fold = spotOf(at) ? null : foldOf(at);
  if (fold) openAncestorDetails(fold.element);

  const spot = spotOf(at);
  const viewer = $("viewer");
  const top = spot ? spot.y - DOT_SIZE / 2 - viewer.scrollTop : 0;
  if (top < 0 || top + DOT_SIZE > viewer.clientHeight) viewer.scrollTop = spot.y - viewer.clientHeight / 3;
  const element = at.range ? at.range.startContainer.parentElement : elementOfLine(at.line);
  if (spot && element) holdHere(element); // 図を描いている途中でも、前の行き先へ引き戻さず、移った所を同じ高さに保つ（IMP-267。4.196.0）
  refresh();
}
