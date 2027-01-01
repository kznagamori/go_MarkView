// readpos.js — 見ていた本文の位置を保つ（IMP-267 の「見ていた位置を保つ」。FR-028, FR-029, FR-081, DSP-350）。
//
// 行番号の列・Front Matter の見せ方・表示倍率の切り替えは、本文の高さを変える。変える前後で、本文ペインの上端に
// 見えていたブロックを同じ高さに見せる。**基準の取り方はここ 1 か所に置く**（切り替えごとに分けない）。
//
// **図と数式は後から描かれ、画像は後から届き、そのたびに上の本文の高さが変わる。** 描き終え、読み終えるまで位置を保つのも、ここが
// 受け持つ（stay。FR-014, IMP-220。BUG-124, BUG-233）。以下の「描き終える」は、画像を読み終えることも含む（imagewait.js）。
//
// **自前のモジュールのうち refs.js・util.js だけを import する**（IMP-200。linenumbers.js が 400 行の目安（IMP-011）を
// 超えるため分けた）。ペインの開閉と幅の変更は、これではなく panes.js の相対位置を使う（IMP-240）。

import { lineOf, ownFrontMatter } from "./refs.js";
import { $, findInDocument, fragmentOf, openAncestorDetails } from "./util.js";

// 中へ入らない器。行の並びや中身が入れ替わる（並べ替え・編集欄・図）か、中身がブロックの並びではない。
const CLOSED = "table, pre, .code-block, .math-block, .math-inline[data-display], .media-image";

// 表示倍率にも本文の書体にも追随しない、後から高さの決まるもの（描いた図と画像。DSP-021）。
const FIXED = ".mermaid-rendered, .plantuml-rendered, .wavedrom-rendered, img";

// 利用者が本文を動かしうる操作（stay）。
const INPUTS = ["wheel", "keydown", "pointerdown"];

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
// 図が描かれたときにずれる。見出しを上端に保っていたのなら、その見出しを保ち続ける（倍率の割合を使わない）。当て直す値を保っていた
// のなら、値を change の後の本文での値へ写しながら保ち続ける（baseOf。4.196.0）。
export function keepReadingPosition(change, { proportional = false } = {}) {
  const viewer = $("viewer");
  const held = releaseHold();
  const heading = held && held.target.element;
  if (heading && heading.isConnected) {
    const done = change();
    stay(held.target, settled(done, held.done, waitFor(done)));
    return done;
  }
  if (held && held.target.scrollTop > 0) {
    const { scrollTop } = held.target;
    const base = baseOf(held.target); // 前に求める——テーマの切り替えなどは、描いた図を原文へ戻す（図かどうかを見分けられなくなる）
    const done = change();
    stay({ scrollTop, base, after: advances() }, settled(done, held.done, waitFor(done)));
    return done;
  }

  if (viewer.scrollTop === 0) {
    const done = change();
    waitFor(done);
    viewer.scrollTop = 0;
    return done;
  }

  const top = viewer.getBoundingClientRect().top;
  const anchor = findAnchor($("markdown"), top);
  const before = anchor ? anchor.getBoundingClientRect() : null;

  const done = change();
  waitFor(done);
  if (!anchor || !anchor.isConnected) return done;

  const after = anchor.getBoundingClientRect();
  const passed = top - before.top; // 上端より上へ流れた分（途中を読んでいれば正）
  const kept = proportional && passed > 0 && before.height > 0 ? (passed / before.height) * after.height : passed;
  // WebKitGTK は scrollTop の端数を切り捨てる。丸めておかないと、倍率を続けて変えたときに同じ向きへずれていく
  const align = () => {
    if (anchor.isConnected) viewer.scrollTop = Math.round(viewer.scrollTop + anchor.getBoundingClientRect().top - (top - kept));
  };
  const waits = settled(done, held && held.done);
  if (waits) stay({}, waits, align);
  else align();
  return done;
}

// waitFor は、change の返した Promise（図の描き直し）を、この後に決める位置（moveTo）を保つ終わりにも加える——テーマを切り替えた直後に
// 見出しへ移っても、描き直した図の分だけずれない（4.196.0）。Promise でなければ何もしない。
function waitFor(done) {
  if (done && typeof done.then === "function") holdUntil(settled(done, drawing));
}

// settled は、渡したもののうち Promise がすべて終わると済む約束。Promise が無ければ null。
function settled(...jobs) {
  const waits = jobs.filter((job) => job && typeof job.then === "function");
  return waits.length > 0 ? Promise.allSettled(waits) : null;
}

// holding は、位置を保っているもの { done, target, correct, stop }。同時に 1 つだけ。
let holding = null;

// drawing は、表示中の文書の図と数式を描き終え、画像を読み終えると済む約束。待つものが無いか、済んでいれば null。
let drawing = null;

// holdUntil は、この後に決める位置（applyScroll・moveTo）を保つ終わりを置く。viewer.js が本文を差し替えるたびに呼ぶ（IMP-220 の
// 手順 8）。待つものが無い文書では null を渡す——位置を保つ処理を動かさない。
export function holdUntil(done) {
  drawing = done;
  if (!done) return;
  const clear = () => {
    if (drawing === done) drawing = null;
  };
  done.then(clear, clear);
}

// moveTo は本文の位置を決め、**図と数式を描いている途中なら、描き終えるまで保つ**（FR-014, DSP-350。BUG-124）——上の図が描かれると
// 高さが変わり、決めた位置からずれる。target は、上端に出す要素 { element }（見出しへのリンク・アウトライン）か、当て直す位置
// { scrollTop }（戻る・進む・再描画）のどちらか。scrollTop には、値を写すための { base, after }（baseOf）が付くことがある。
//
// **scrollTop は、値そのものを当て直す**——控えたのは図を描き終えた本文での値であり、描く前の本文で上端に見えたブロックを保つと、
// 違う所になる。描き終えるまでに本文が短くて届かない間は、動かせる所まで動かして待つ。
export function moveTo(target) {
  if (drawing && (target.element || target.scrollTop > 0)) stay(target, drawing);
  else placeAt(target);
}

// holdHere は、自分で位置を決めた移動（検索・コメント）の後に、element を、いまの画面の上の高さのまま、図と数式を描き終えるまで保つ
// （4.196.0）。描いている途中でなければ何もしない。**検索のハイライトと図の原文は、保っている間に消えるので、囲んでいるブロックを保つ。**
// line は、本文が差し替わったときに探し直すための行（applyScroll の keep）。表は目印を持たないので、見出し行のものを使う。
export function holdHere(element) {
  if (!drawing) return;
  const mark = element.closest("mark");
  const kept = element.closest(".code-block") ?? element.closest("[data-line]") ?? (mark ? mark.parentElement : element);
  const line = lineOf(kept) || lineOf(kept.querySelector("[data-line]"));
  stay({ element: kept, offset: offsetOf(kept), line }, drawing);
}

// holdTable は、table の中のものを保っていたら、table そのものに替える。並べ替えと、表の拡大画面を開く前に呼ぶ（4.196.0）——行と一緒に
// 動くか、本文から出ていくので、そのままでは追いかけてしまう。
export function holdTable(table) {
  const held = heldTarget();
  if (held && held.element && table.contains(held.element)) holdHere(table);
}

// boxOf は、本文での四角。拡大画面へ移している表は、本文に残した器で見る（IMP-259）。
function boxOf(element) {
  const markdown = $("markdown");
  const shown = markdown.contains(element) ? element : (markdown.querySelector(".expand-placeholder") ?? element);
  return shown.getBoundingClientRect();
}

// offsetOf は、本文ペインの上端からの高さ。
const offsetOf = (element) => boxOf(element).top - $("viewer").getBoundingClientRect().top;

function placeAt({ element, offset, ...value }) {
  const viewer = $("viewer");
  if (!element) viewer.scrollTop = topOf(value);
  else if (offset === undefined) element.scrollIntoView();
  else {
    // 長い原文の途中を見ていて、図に替わって短くなったら、図の上端を見せる
    const kept = offset + boxOf(element).height > 0 ? offset : 0;
    viewer.scrollTop = Math.round(viewer.scrollTop + offsetOf(element) - kept);
  }
}

// baseOf は、図を描き終えた本文での値 target.scrollTop を、本文の高さの変わる操作（倍率・行番号・ペインの幅・Front Matter など）の後も
// 保てるように、操作の前の長さ base を返す。**操作の前に呼ぶ**（4.196.0）。
//
// **値は、操作の前の本文でのものなので、そのまま当てると違う所になる。描いていない図の高さはまだ分からないので、描き終えるたびに写し直す**
// ——本文の直下の要素ごとに、操作の前の長さ base と後の長さ after を控えておき、上から数え直す（topOf）。
function baseOf(target) {
  const before = advances();
  return target.base && target.base.length === before.length ? before.map((now, i) => lengthBefore(target, i, now)) : before;
}

// topOf は、target.scrollTop を、いまの本文での値へ写す。要素の途中なら、その中の割合を保つ。
function topOf({ scrollTop, base, after }) {
  const now = base ? advances() : [];
  if (!base || now.length !== base.length) return scrollTop;

  let [old, top] = [0, 0];
  for (let i = 0; i < now.length; i += 1) {
    const length = lengthBefore({ base, after }, i, now[i]);
    if (old + length > scrollTop) return Math.round(top + ((scrollTop - old) / length) * now[i]);
    old += length;
    top += now[i];
  }
  return Math.round(top + scrollTop - old);
}

// lengthBefore は、いま長さが now の i 番目が、操作の前の本文ではどれだけの長さだったかを返す。操作の後に変わっていなければ base。図と
// 画像は操作で大きさが変わらないので now、数式などは本文と同じ割合で変わったとみなす。
function lengthBefore({ base, after }, i, now) {
  if (Math.abs(now - after[i]) < 1) return base[i];
  const child = i > 0 ? $("markdown").children[i - 1] : null;
  if (after[i] <= 0 || (child && (child.matches(FIXED) || child.querySelector(FIXED)))) return now;
  return (now * base[i]) / after[i];
}

// advances は、本文の直下の要素ごとに、その上端から次の上端までの長さを返す。先頭は、1 つ目の上端までの長さ。見えていないものは 0。
function advances() {
  const markdown = $("markdown");
  const tops = [markdown.getBoundingClientRect().bottom];
  for (let child = markdown.lastElementChild; child; child = child.previousElementSibling) {
    tops.push(child.getClientRects().length > 0 ? child.getBoundingClientRect().top : tops[tops.length - 1]);
  }
  const viewer = $("viewer");
  tops.push(viewer.getBoundingClientRect().top - viewer.scrollTop);
  tops.reverse();
  return tops.slice(1).map((top, i) => top - tops[i]);
}

// applyScroll は ScrollDTO の mode に従って位置を決める（IMP-302, IMP-220 の手順 9）。
//
// previous は差し替える前の位置 { scrollTop, element }（keep が使う）。element は前の本文の要素なので、同じ id か name のもの、
// 無ければ同じ行のものを探し直す。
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
      // 見出しが見つからない場合は先頭へ。位置を動かさないと、リンクを踏んだのに何も起きていないように見える。戻る・進むで
      // 控えた見出しが無くなっていたら、控えた値へ（4.196.0）。
      moveTo({ scrollTop: scroll.top });
      return;
    }

    case "restore":
      moveTo({ scrollTop: scroll.top });
      return;

    case "keep": {
      const element = previous.element ? (findInDocument(fragmentOf(previous.element)) ?? blockAtLine(previous.line)) : null;
      moveTo({ ...previous, element });
      return;
    }

    default:
      viewer.scrollTop = 0;
  }
}

// blockAtLine は、行 line の目印を持つ要素を返す。無ければ null。
function blockAtLine(line) {
  return line > 0 ? ([...$("markdown").querySelectorAll("[data-line]")].find((element) => lineOf(element) === line) ?? null) : null;
}

// releaseHold は保つのをやめ、保っていたもの { done, target } を返す。保っていないか、利用者が既にスクロールしていれば null。
// 本文を差し替える前と、文書を離れるとき、**先頭へ移る前**に呼ぶ（4.196.0）——描きかけの本文が短くて動く余地が無いと、移動しても
// scrollTop が変わらず、利用者が動かしたことに気づけない（描き終えたときに、前の行き先へ引き戻す）。検索などの移動では stay が呼ぶ。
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

// readingPlace は、いま読んでいる所 { top, anchor }（履歴に記録する値。IMP-311）。**図を描き終えるのを待っている間は、保っているものを
// 返す**——描きかけの本文では、そこまで動かせていないことがある。見出しなどを上端に保っていれば、anchor はその名前（戻ったときは、
// 描き終えた本文でそこへ移る。4.196.0）。ほかは空。**top は整数に丸める**——Go は int で受け、端数を断る。表示スケールが 125 % などの
// ときは scrollTop が端数になる（BUG-136）。
export function readingPlace() {
  const held = heldTarget();
  const top = held && !held.element ? topOf(held) : $("viewer").scrollTop;
  return { top: Math.round(top), anchor: held && held.element ? fragmentOf(held.element) : "" };
}

// isHoldingPlace は、見出しか当て直す値を保っている間か。その間は、本文の相対位置で位置を決めない（IMP-240。4.196.0）。
export function isHoldingPlace() {
  return heldTarget() !== null;
}

// heldTarget は、保っている見出しか当て直す値を返す。無ければ null。
function heldTarget() {
  if (holding) holding.correct(); // releaseHold と同じ理由。利用者が動かしていれば、ここでやめる
  return holding && (holding.target.element || holding.target.scrollTop > 0) ? holding.target : null;
}

// stay は done が終わるまで、本文の大きさが変わるたびに place()（省けば target の所）へ位置を合わせ直す（ResizeObserver）。コメント
// ペインの高さも見る——本文に遅れて縮み、下端で切り詰める（IMP-280）。終わった後の大きさの変化は次のフレームで知らせが来るので、
// 終わったときと次のフレームでもう一度合わせてから外す。
//
// **利用者がスクロールしたら（自分の書いた scrollTop と違えば）やめる**（引き戻さない。FR-014）。検索やアウトラインでの移動も同じ。
// 本文が短くなって、下端で切り詰められただけのものは数えない。
//
// **保っている間は、エンジンが自分で位置を直す働き（Chromium の overflow-anchor。WebKitGTK には無い）を止める**（is-holding。
// NFR-061）——動かしていると、利用者のスクロールと見分けられない。
function stay(target, done, place = () => placeAt(target)) {
  releaseHold();
  const viewer = $("viewer");
  const range = () => viewer.scrollHeight - viewer.clientHeight; // 動かせる最も下
  let written = 0;
  let writtenRange = 0; // written を書いたときの range()
  let touched = false; // 保ち始めてから、利用者が操作したか

  // 本文が短くなって下端で切り詰められただけのものは数えない。**合わせ直す前にまた伸びると、下端には居ない**（図の差し替えの途中）ので、
  // 利用者が何も操作していなければ、動かせる範囲が変わっていたら切り詰めとみなす（4.196.0）
  const moved = () => {
    const at = viewer.scrollTop;
    if (Math.abs(at - written) <= 1) return false;
    return at > written || (at < range() - 1 && (touched || range() === writtenRange));
  };
  const write = () => {
    place();
    [written, writtenRange] = [viewer.scrollTop, range()];
  };
  const correct = () => {
    if (holding !== hold) return;
    if (moved() || (target.element && !target.element.isConnected)) return stop(); // 利用者が動かしたか、行き先が無くなった
    write();
  };
  // すぐに気づいてやめる。待つと、その間にエンジンの働きも止まったまま、上の図の分だけ本文が動く
  const onScroll = () => {
    if (moved()) stop();
  };
  const onInput = () => {
    touched = true;
  };
  const observer = new ResizeObserver(correct);
  const stop = () => {
    observer.disconnect();
    viewer.removeEventListener("scroll", onScroll);
    for (const type of INPUTS) window.removeEventListener(type, onInput, true);
    if (holding !== hold) return;
    holding = null;
    viewer.classList.remove("is-holding");
  };
  const hold = { done, target, correct, stop };

  holding = hold;
  viewer.classList.add("is-holding");
  write();
  observer.observe($("markdown"));
  observer.observe($("commentpane"));
  viewer.addEventListener("scroll", onScroll, { passive: true });
  for (const type of INPUTS) window.addEventListener(type, onInput, { capture: true, passive: true });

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
