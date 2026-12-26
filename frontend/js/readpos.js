// readpos.js — 見ていた本文の位置を保つ（IMP-267 の「見ていた位置を保つ」。FR-028, FR-029, FR-081, DSP-350）。
//
// 行番号の列・Front Matter の見せ方・表示倍率の切り替えは、本文の高さを変える。変える前後で、本文ペインの上端に
// 見えていたブロックを同じ高さに見せる。**基準の取り方はここ 1 か所に置く**（切り替えごとに分けない）。
//
// **図と数式は後から描かれ、そのたびに上の本文の高さが変わる。** 描き終えるまで位置を保つのも、ここが受け持つ（stay。FR-014,
// IMP-220。BUG-124）。
//
// **自前のモジュールのうち refs.js・util.js だけを import する**（IMP-200。linenumbers.js が 400 行の目安（IMP-011）を
// 超えるため分けた）。ペインの開閉と幅の変更は、これではなく panes.js の相対位置を使う（IMP-240）。

import { ownFrontMatter } from "./refs.js";
import { $, findInDocument, openAncestorDetails } from "./util.js";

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
// **図を描き終えるのを待って位置を保っている途中（stay）なら、引き継いで、描き終えるまで保つ**——倍率を変えただけでやめると、残りの
// 図が描かれたときにずれる。見出しを上端に保っていたのなら、その見出しを保ち続ける（倍率の割合を使わない）。
export function keepReadingPosition(change, { proportional = false } = {}) {
  const viewer = $("viewer");
  const held = releaseHold();
  const heading = held && held.target.element;
  if (heading && heading.isConnected) {
    const done = change();
    stay(() => heading.scrollIntoView(), settled(done, held.done), { element: heading });
    return done;
  }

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
  const align = () => {
    if (anchor.isConnected) viewer.scrollTop = Math.round(viewer.scrollTop + anchor.getBoundingClientRect().top - (top - kept));
  };
  const waits = settled(done, held && held.done);
  if (waits) stay(align, waits);
  else align();
  return done;
}

// settled は、渡したもののうち Promise がすべて終わると済む約束。Promise が無ければ null。
function settled(...jobs) {
  const waits = jobs.filter((job) => job && typeof job.then === "function");
  return waits.length > 0 ? Promise.allSettled(waits) : null;
}

// holding は、位置を保っているもの { done, target, correct, stop }。同時に 1 つだけ。
let holding = null;

// drawing は、表示中の文書の図と数式を描き終えると済む約束。描くものが無いか、描き終えていれば null。
let drawing = null;

// holdUntil は、この後に決める位置（applyScroll・moveTo）を保つ終わりを置く。viewer.js が本文を差し替えるたびに呼ぶ（IMP-220 の
// 手順 8）。描くものが無い文書では null を渡す——位置を保つ処理を動かさない。
export function holdUntil(done) {
  drawing = done;
  if (!done) return;
  const clear = () => {
    if (drawing === done) drawing = null;
  };
  done.then(clear, clear);
}

// moveTo は本文の位置を決め、**図と数式を描いている途中なら、描き終えるまで保つ**（FR-014, DSP-350。BUG-124）——上の図が描かれると
// 高さが変わり、決めた位置からずれる。target は、上端に出す要素 { element }（見出しへのリンク）か、当て直す位置 { scrollTop }
// （戻る・進む・再描画）のどちらか。
//
// **scrollTop は、値そのものを当て直す**——控えたのは図を描き終えた本文での値であり、描く前の本文で上端に見えたブロックを保つと、
// 違う所になる。描き終えるまでに本文が短くて届かない間は、動かせる所まで動かして待つ。
export function moveTo(target) {
  const viewer = $("viewer");
  const place = () => {
    if (target.element) target.element.scrollIntoView();
    else viewer.scrollTop = target.scrollTop;
  };
  if (drawing && (target.element || target.scrollTop > 0)) stay(place, drawing, target);
  else place();
}

// applyScroll は ScrollDTO の mode に従って位置を決める（IMP-302, IMP-220 の手順 9）。
//
// previous は差し替える前の位置 { scrollTop, element }（keep が使う）。element は前の本文の要素なので、同じ id のものを探し直す。
//
// **スムーススクロールを使わない。** アンカーへは即座に移動する（FR-041）。
export function applyScroll(scroll, previous) {
  const viewer = $("viewer");
  switch (scroll.mode) {
    case "anchor": {
      // 開いた直後のアンカー復元も、本文のリンクと同じ findInDocument を通す（IMP-223）。
      // scroll.anchor は Go 側が復号したフラグメントで、接頭辞を付けていない（IMP-302）。
      const element = scroll.anchor ? findInDocument(scroll.anchor) : null;
      if (element) {
        openAncestorDetails(element);
        moveTo({ element });
        return;
      }
      // 見出しが見つからない場合は先頭へ。位置を動かさないと、リンクを
      // 踏んだのに何も起きていないように見える。
      viewer.scrollTop = 0;
      return;
    }

    case "restore":
      moveTo({ scrollTop: scroll.top });
      return;

    case "keep": {
      const id = previous.element ? previous.element.id : "";
      const element = id ? $("markdown").querySelector(`#${CSS.escape(id)}`) : null;
      moveTo(element ? { element } : { scrollTop: previous.scrollTop });
      return;
    }

    default:
      viewer.scrollTop = 0;
  }
}

// releaseHold は保つのをやめ、保っていたもの { done, target } を返す。保っていないか、利用者が既にスクロールしていれば null。
// 本文を差し替える前と、文書を離れるときに呼ぶ。
//
// **やめる前に、一度合わせ直す。** 図が置き換わってから ResizeObserver の知らせが届くまでの間は、位置がずれている。そのまま引き継ぐと、
// ずれた所を基準に取る。
export function releaseHold() {
  const held = holding;
  if (!held) return null;
  held.correct();
  const kept = holding === held;
  held.stop();
  return kept ? held : null;
}

// readingTop は、いま読んでいる scrollTop（履歴に記録する値。IMP-311）。**図を描き終えるのを待っている間は、当て直す値を返す**——
// 描きかけの本文では、そこまで動かせていないことがある。
export function readingTop() {
  if (holding) holding.correct(); // releaseHold と同じ理由。利用者が動かしていれば、ここでやめる
  const top = holding ? holding.target.scrollTop : undefined;
  return top ?? $("viewer").scrollTop;
}

// stay は done が終わるまで、本文の大きさが変わるたびに place() で位置を合わせ直す（ResizeObserver）。終わった後の大きさの変化は
// 次のフレームで知らせが来るので、終わったときと次のフレームでもう一度合わせてから外す。
//
// **利用者がスクロールしたら（自分の書いた scrollTop と違えば）やめる**（引き戻さない。FR-014）。検索やアウトラインでの移動も同じ。
// 本文が短くなって、下端で切り詰められただけのものは数えない。
//
// **保っている間は、エンジンが自分で位置を直す働き（Chromium の overflow-anchor。WebKitGTK には無い）を止める**（is-holding。
// NFR-061）——動かしていると、利用者のスクロールと見分けられない。
function stay(place, done, target = {}) {
  releaseHold();
  const viewer = $("viewer");
  let written = 0;

  const moved = () => {
    const at = viewer.scrollTop;
    return Math.abs(at - written) > 1 && !(at < written && at >= viewer.scrollHeight - viewer.clientHeight - 1);
  };
  const correct = () => {
    if (holding !== hold) return;
    if (moved()) return stop();
    place();
    written = viewer.scrollTop;
  };
  // すぐに気づいてやめる。待つと、その間にエンジンの働きも止まったまま、上の図の分だけ本文が動く
  const onScroll = () => {
    if (moved()) stop();
  };
  const observer = new ResizeObserver(correct);
  const stop = () => {
    observer.disconnect();
    viewer.removeEventListener("scroll", onScroll);
    if (holding !== hold) return;
    holding = null;
    viewer.classList.remove("is-holding");
  };
  const hold = { done, target, correct, stop };

  holding = hold;
  viewer.classList.add("is-holding");
  place();
  written = viewer.scrollTop;
  observer.observe($("markdown"));
  viewer.addEventListener("scroll", onScroll, { passive: true });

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
