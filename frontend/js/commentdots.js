// commentdots.js — コメントペインの●・点線の丸・高さ（IMP-280 の「●の置き方」, DSP-132。FR-160, UI-059。4.169.0）。
//
// どのコメントがどの高さに出るかは comments.js が決め、ここは近いものを 1 つにまとめて、●の要素を置く。要素は使い回す。
// 自前のモジュールは strings.js・util.js・commentstate.js だけを import する（IMP-200）。

import { colorName, toneOf } from "./commentstate.js";
import { S } from "./strings.js";
import { $, iconSvg } from "./util.js";

export const DOT_SIZE = 16; // ●の直径（DSP-132。倍率に追随しない）
const MANY = 9; // これより多い数は `9+` と書く
const CHECK = "check"; // 完了したものの ✓（数の代わり）

// groups は、いま置いている●の要素 → { y, line, items, comments, lost }。items は一覧の番号（ファイルに書かれた順）、comments は
// 中のコメント（{ color, done } だけを使う。並びは問わない）
let groups = new Map();
let ghost = null; // 点線の丸

// groupOf は●の要素が表すまとまりを返す。●でなければ null。
export function groupOf(dot) {
  return groups.get(dot) ?? null;
}

// dotOf は一覧の番号 item を含む●の要素を返す。出ていなければ null。
export function dotOf(item) {
  for (const [dot, group] of groups) if (group.items.includes(item)) return dot;
  return null;
}

// dotAt は、ペインの高さ y（#viewer の内容の座標）にある●を返す。●の左右を押しても、●を押したことにする（FR-161）。
export function dotAt(y) {
  for (const [dot, group] of groups) if (Math.abs(group.y - y) <= DOT_SIZE / 2) return dot;
  return null;
}

// focusedItems は、フォーカスのある●のまとまりの番号を返す（無ければ空）。見えている範囲を外れても残すものを決めるのに使う。
export function focusedItems() {
  const group = groups.get(document.activeElement);
  return group ? group.items : [];
}

// placeDots は spots（[{ item, comment, line, y, lost }]）の●を置く。opened は吹き出しか入力欄を開いている一覧の番号。onLost は、フォーカスの
// ある●が無くなる前に呼ぶ（フォーカスを body へ落とさない）。
export function placeDots(spots, opened, onLost) {
  const pane = $("commentpane");
  const merged = merge(spots);

  // 要素を割り当てる。**フォーカスのある●は、まとまり方が変わっても、その番号を含むまとまりに残す**
  const pool = new Map([...groups].map(([dot, group]) => [group.items[0], dot]));
  const focused = groups.has(document.activeElement) ? document.activeElement : null;
  const kept = focused ? groups.get(focused).items[0] : -1;
  if (focused) pool.delete(kept);
  const next = merged.map((group) => {
    if (focused && group.items.includes(kept)) return [focused, group];
    const dot = pool.get(group.items[0]) ?? createDot();
    pool.delete(group.items[0]);
    return [dot, group];
  });
  if (focused && !next.some(([dot]) => dot === focused)) onLost();
  groups = new Map(next);

  arrange(pane, next.map(([dot]) => dot), focused);
  for (const [dot, group] of next) dress(dot, group, group.items.some((item) => opened.includes(item)));
}

// merge は上から順に見て、前の●と重なるもの（中心の差が●の高さより小さい）を、前の●にまとめる（FR-160）。
function merge(spots) {
  const merged = [];
  for (const spot of [...spots].sort((a, b) => a.y - b.y || a.item - b.item)) {
    const last = merged[merged.length - 1];
    if (last && spot.y - last.y < DOT_SIZE) {
      last.items.push(spot.item);
      last.comments.push(spot.comment);
      last.lost = last.lost && spot.lost;
    } else {
      merged.push({ y: spot.y, line: spot.line, items: [spot.item], comments: [spot.comment], lost: spot.lost });
    }
  }
  for (const group of merged) group.items.sort((a, b) => a - b);
  return merged;
}

// arrange は●を上から順に並べる（Tab で上から順に移れるように。UI-059）。**フォーカスのある●は動かさない**——DOM の中で動かすと
// フォーカスが外れるので、前にある要素のほうをいったん外す。
function arrange(pane, dots, focused) {
  const wanted = new Set(dots);
  for (const dot of [...pane.querySelectorAll(".comment-dot")]) if (!wanted.has(dot)) dot.remove();

  let cursor = pane.querySelector(".comment-dot");
  for (const dot of dots) {
    if (dot === focused) while (cursor && cursor !== dot) cursor = removed(cursor);
    if (cursor === dot) cursor = dot.nextElementSibling;
    else pane.insertBefore(dot, cursor);
  }
}

function removed(element) {
  const next = element.nextElementSibling;
  element.remove();
  return next;
}

function createDot() {
  const dot = document.createElement("button");
  dot.type = "button";
  dot.className = "comment-dot";
  return dot;
}

// dress は●の見た目・名前・位置を合わせる。色は CSS が data-color で選ぶ（まとめたものは、未完了のうち最も重い色。DSP-134）。中には、
// すべて完了していれば ✓ を、未完了があって 2 つ以上なら数を出す（4.317.0）。ツールチップは出さない（UI-059）。
function dress(dot, group, isOpen) {
  const { comments } = group;
  const count = comments.length;
  const open = comments.filter((comment) => !comment.done).length;
  const mark = open === 0 ? CHECK : count > MANY ? `${MANY}+` : count > 1 ? String(count) : "";
  if (dot.dataset.mark !== mark) {
    dot.dataset.mark = mark;
    dot.replaceChildren(mark === CHECK ? iconSvg("icon-check") : mark);
  }
  dot.dataset.color = toneOf(comments);
  dot.classList.toggle("is-lost", group.lost);
  const [{ color, done }] = comments;
  const name = done && color === "gray" ? "" : colorName(color); // 灰で完了したものは `Done on line 38`（UI-059）
  dot.setAttribute("aria-label", S.commentDot(count, group.line, name, done, open));
  dot.setAttribute("aria-expanded", String(isOpen));
  dot.style.setProperty("--dot-top", `${Math.round((group.y - DOT_SIZE / 2) * 100) / 100}px`);
}

// clearDots は●と点線の丸をすべて取り除き、ペインの高さの指定も消す——前の本文の高さが残ると、次に出したとき（別の文書・出し直し）、
// 合わせ直すまでの間だけ、本文が実物より長くなる（4.196.0）。
export function clearDots() {
  $("commentpane").style.removeProperty("--comment-pane-height");
  for (const dot of groups.keys()) dot.remove();
  groups = new Map();
  hideGhost();
}

// showGhost は、押すと付く高さに点線の丸を 1 つだけ出す（UI-059）。y は行の中央。
export function showGhost(y) {
  if (!ghost) {
    ghost = document.createElement("div");
    ghost.className = "comment-ghost";
  }
  ghost.style.setProperty("--dot-top", `${Math.round((y - DOT_SIZE / 2) * 100) / 100}px`);
  if (!ghost.isConnected) $("commentpane").appendChild(ghost);
}

export function hideGhost() {
  if (ghost) ghost.remove();
}

// fitPane はペインの高さを、本文の下端に合わせる（IMP-280）。スクロールする器の中の絶対配置は、top: 0; bottom: 0 では見えている
// 1 画面分にしかならない。短い文書では、CSS が本文ペインの高さにする。**本文の下端より下へは伸ばさない**（スクロールできる範囲が
// 広がる）。
export function fitPane() {
  const viewer = $("viewer");
  const bottom = $("markdown").getBoundingClientRect().bottom - viewer.getBoundingClientRect().top - viewer.clientTop + viewer.scrollTop;
  $("commentpane").style.setProperty("--comment-pane-height", `${Math.floor(bottom)}px`);
}
