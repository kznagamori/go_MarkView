// commentstate.js — コメントの色と完了・未完了の移動と数（IMP-282, FR-163, FR-164。4.186.0）。
//
// **ここに置くのは、画面に触れない判断だけとする**（描画スモークが直接読む。BR-054, UT-839）。●・吹き出し・ハイライトへの当て方は
// commentview.js・commentdots.js・commentmark.js、書き込みは commentedit.js、移動は commentnav.js が持つ。
// 自前のモジュールは strings.js だけを import する（IMP-200）。

import { S } from "./strings.js";

// COLORS は一覧と入力欄の並び（重い順）。'' は黄（色を選んでいないもの。ファイルにも書かない。MD-093）。
export const COLORS = ["red", "", "blue", "green"];

let doneHidden = false; // Hide done。**設定に保存せず、文書を替えても保つ**（利用者の判断）

// colorName は色の名前（Must fix ほか）を返す。
export function colorName(color) {
  return S.commentColors[color];
}

// heaviest は、まとめた●の色を返す。未完了のうち最も重い色。すべて完了なら 'done'（FR-163）。
export function heaviest(comments) {
  const open = comments.filter((comment) => !comment.done);
  if (open.length === 0) return "done";
  return COLORS.find((color) => open.some((comment) => comment.color === color)) ?? "";
}

// toneOf は、見た目を選ぶ名前（data-color。red / yellow / blue / green / done）を返す。
export function toneOf(comments) {
  return heaviest(comments) || "yellow";
}

// visibleComments は、見せるもの [{ index, comment }] を返す。Hide done の間は、未完了だけ。index は元の一覧の番号。
export function visibleComments(comments) {
  return comments.map((comment, index) => ({ index, comment })).filter(({ comment }) => !doneHidden || !comment.done);
}

export function isDoneHidden() {
  return doneHidden;
}

export function toggleDoneHidden() {
  doneHidden = !doneHidden;
}

// countComments は { open, done, byColor } を返す。byColor は、未完了だけを色ごとに数えたもの（鍵は COLORS の値）。
export function countComments(comments) {
  const open = comments.filter((comment) => !comment.done);
  const byColor = Object.fromEntries(COLORS.map((color) => [color, open.filter((comment) => comment.color === color).length]));
  return { open: open.length, done: comments.length - open.length, byColor };
}

// nextOpen は、移る先の一覧の番号を返す。無ければ null（IMP-282 の「移動」）。
//   places: ●を出せるもの [{ item, y, rank, done }]。並びの順は問わない。y は縦の位置、rank は閉じた折りたたみの中での文書の順（1 から。
//           中に無ければ省く。4.196.0）
//   from: { y, rank, item }。comparePlaces の順で、これより後ろ（backwards では前）の、未完了の最初のもの。無ければ反対の端から
export function nextOpen(places, from, backwards) {
  const open = places.filter((place) => !place.done).sort(comparePlaces);
  if (open.length === 0) return null;
  if (backwards) return (open.findLast((place) => comparePlaces(place, from) < 0) ?? open[open.length - 1]).item;
  return (open.find((place) => comparePlaces(place, from) > 0) ?? open[0]).item;
}

// comparePlaces は、移動の順（縦の位置 → 折りたたみの中の順 → ファイルに書かれた順）で比べる。
export function comparePlaces(a, b) {
  return a.y - b.y || (a.rank ?? 0) - (b.rank ?? 0) || a.item - b.item;
}
