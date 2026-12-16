// readpos.js — 見ていた本文の位置を保つ（IMP-267 の「見ていた位置を保つ」。FR-028, FR-029, FR-081, DSP-350）。
//
// 行番号の列・Front Matter の見せ方・表示倍率の切り替えは、本文の高さを変える。変える前後で、本文ペインの上端に
// 見えていたブロックを同じ高さに見せる。**基準の取り方はここ 1 か所に置く**（切り替えごとに分けない）。
//
// **自前のモジュールのうち refs.js・util.js だけを import する**（IMP-200。linenumbers.js が 400 行の目安（IMP-011）を
// 超えるため分けた）。ペインの開閉と幅の変更は、これではなく panes.js の相対位置を使う（IMP-240）。

import { ownFrontMatter } from "./refs.js";
import { $ } from "./util.js";

// 中へ入らない器。行の並びや中身が入れ替わる（並べ替え・編集欄・図）か、中身がブロックの並びではない。
const CLOSED = "table, pre, .code-block, .math-block, .media-image";

// keepReadingPosition は change() の前後で、見ていた本文の位置を保つ（IMP-267）。**先頭にいれば先頭のまま**（出した
// Front Matter の表が上へ押し出されて見えなくならないように）。
//
// proportional は表示倍率だけが真を渡す（IMP-242）。**ブロックの途中を読んでいたら、ずれの px ではなく、ブロックの高さに
// 対する割合を保つ**——倍率ではブロックの中身も一緒に拡大されるため、px に戻すと、長いコードブロックの途中では読んで
// いた行が大きく動く。倍率に追随しない図と画像（DSP-021）は高さが変わらず、割合でも同じ所になる。
//
// **change が Promise を返したら、それが終わるまで、#markdown の大きさが変わるたびに同じずれへ戻す**（GitHub view の図の
// 描き直しは後から終わり、上にある図の高さが変わる。IMP-267, IMP-269。4.131.0）。その間に利用者がスクロールしたらやめる。
export function keepReadingPosition(change, { proportional = false } = {}) {
  const viewer = $("viewer");
  if (viewer.scrollTop === 0) {
    const done = change();
    viewer.scrollTop = 0;
    return done;
  }

  const top = viewer.getBoundingClientRect().top;
  const anchor = findAnchor($("markdown"), top);
  const before = anchor ? anchor.getBoundingClientRect() : null;

  const done = change();
  if (!anchor || !anchor.isConnected) return done;

  const after = anchor.getBoundingClientRect();
  const passed = top - before.top; // 上端より上へ流れた分（途中を読んでいれば正）
  const kept = proportional && passed > 0 && before.height > 0 ? (passed / before.height) * after.height : passed;
  // WebKitGTK は scrollTop の端数を切り捨てる。丸めておかないと、倍率を続けて変えたときに同じ向きへずれていく
  viewer.scrollTop = Math.round(viewer.scrollTop + after.top - (top - kept));
  if (done && typeof done.then === "function") follow(viewer, anchor, top - kept, done);
  return done;
}

// follow は done が終わるまで、anchor の上端を本文ペインの at の高さへ戻し続ける（ResizeObserver。keepReadingPosition）。
//
// **利用者がスクロールしたら（書いた scrollTop と違い、しかも anchor が at から外れていたら）やめる。** W1 の Chromium は、上の
// 要素の高さが変わると自分でも scrollTop を補正する（overflow-anchor の既定）ため、値が違うだけでは利用者の操作とみなさない。
// 終わった後の大きさの変化は次のフレームで知らせが来るので、終わったときと次のフレームでもう一度合わせてから外す。
function follow(viewer, anchor, at, done) {
  let written = viewer.scrollTop;
  let active = true;
  const observer = new ResizeObserver(() => correct());
  const stop = () => {
    active = false;
    observer.disconnect();
  };

  function correct() {
    if (!active || !anchor.isConnected) return stop();
    const off = anchor.getBoundingClientRect().top - at;
    if (viewer.scrollTop !== written && Math.abs(off) > 1) return stop();
    viewer.scrollTop = Math.round(viewer.scrollTop + off);
    written = viewer.scrollTop;
  }

  observer.observe($("markdown"));
  const finish = () => {
    correct();
    requestAnimationFrame(() => {
      correct();
      stop();
    });
  };
  done.then(finish, finish);
}

// findAnchor は基準の要素を返す。#markdown の直下の要素（Front Matter の器を除く。切り替えで器そのものの高さが変わる）
// のうち、本文ペインの上端にかかるものから、上端にかかる子のブロック（li・p・引用の中のブロックなど）をいちばん内側まで
// たどる。長いリストの途中を読んでいるときに、リストの上端を保つだけでは、行の高さが変わった分だけずれる。
function findAnchor(markdown, top) {
  const frontMatter = ownFrontMatter(markdown);
  const outer = [...markdown.children].find(
    (child) => child !== frontMatter && !child.classList.contains("line-mark") && child.getBoundingClientRect().bottom > top,
  );

  let anchor = outer ?? null;
  while (anchor && anchor.getBoundingClientRect().top < top && !anchor.matches(CLOSED)) {
    const inner = blockAt(anchor, top);
    if (!inner) break;
    anchor = inner;
  }
  return anchor;
}

// blockAt は parent の子のブロックのうち、top にかかるものを返す。top が 2 つのブロックの間の余白なら、後ろのブロック。
// parent の文字の行にかかっている（前にブロックが無い）なら null——parent を基準にする。
function blockAt(parent, top) {
  let above = null;
  for (const child of parent.children) {
    const rect = child.getBoundingClientRect();
    if (rect.bottom <= top) {
      above = child;
      continue;
    }
    if (!isBlock(child)) continue;
    return rect.top < top || (above && isBlock(above)) ? child : null;
  }
  return null;
}

// isBlock は、本文の流れの中のブロックか（見出しのアンカーのように絶対配置したものと、行の中の要素を除く）。
function isBlock(element) {
  const style = getComputedStyle(element);
  return /^(block|flow-root|list-item|flex|grid|table)$/.test(style.display) && /^(static|relative)$/.test(style.position) && style.float === "none";
}
