// commentstate.js — コメントの色と完了・未完了の移動と数（IMP-282, FR-163, FR-164。4.186.0。灰と colorAfter は 4.317.0）。
//
// **ここに置くのは、画面に触れない判断だけとする**（描画スモークが直接読む。BR-054, UT-839）。●・吹き出し・ハイライトへの当て方は
// commentview.js・commentdots.js・commentmark.js、書き込みは commentedit.js、移動は commentnav.js が持つ。
// 自前のモジュールは strings.js だけを import する（IMP-200）。設定（state.commentGrayDone）も、ここでは読まずに受け取る。

import { S } from "./strings.js";

// COLORS は一覧と入力欄の並び（重い順）。'' は黄（色を選んでいないもの。ファイルには yellow と書く。MD-093。4.317.0）。
export const COLORS = ["red", "", "blue", "green", "gray"];

let doneHidden = false; // Hide done。**設定に保存せず、文書を替えても保つ**（利用者の判断）

// colorName は色の名前（Must fix ほか）を返す。
export function colorName(color) {
  return S.commentColors[color];
}

// labelOf は、コメント 1 つの名前を返す（`Must fix` / `Done (Must fix)`）。灰で完了したものは `Done` だけ（FR-163。4.317.0）。
export function labelOf({ color, done }) {
  if (!done) return colorName(color);
  return color === "gray" ? S.commentDone : S.commentDoneOf(colorName(color));
}

// colorAfter は、Done / Reopen を押した後の色を返す（FR-163。4.317.0）。done は押す前の状態、turnsGray は設定の Turn gray when done。
// Done は灰にし、Reopen は灰だけを黄に戻す。元の色は残していないので、灰でなければ色を変えない。
export function colorAfter({ color, done }, turnsGray) {
  if (!turnsGray) return color;
  if (!done) return "gray";
  return color === "gray" ? "" : color;
}

// heaviest は、まとめた●の色を返す。未完了のうち最も重い色。すべて完了なら、その中で最も重い色（FR-163。4.317.0）。
export function heaviest(comments) {
  const open = comments.filter((comment) => !comment.done);
  const among = open.length > 0 ? open : comments;
  return COLORS.find((color) => among.some((comment) => comment.color === color)) ?? "";
}

// toneOf は、見た目を選ぶ名前（data-color。red / yellow / blue / green / gray）を返す。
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

// countComments は { total, open, done, byColor } を返す。byColor は、**完了したものも含めて**色ごとに数えたもの（鍵は COLORS の値。合計は
// total と同じ。FR-162。4.317.0）。
export function countComments(comments) {
  const done = comments.filter((comment) => comment.done).length;
  const byColor = Object.fromEntries(COLORS.map((color) => [color, comments.filter((comment) => comment.color === color).length]));
  return { total: comments.length, open: comments.length - done, done, byColor };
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
