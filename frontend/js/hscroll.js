// hscroll.js — 重ねて出す横スクロールバー（IMP-258, FR-125, DSP-135。4.186.0）。
//
// 縦に長い表やコードを、下端まで行かなくても横に動かせるように、**本文ペインの下端に自分で描いたスクロールバーを重ねる。**
// WebView のスクロールバーは借りない——L1 では、出した後に薄れて見えなくなり、触るまで戻らない（NFR-061）。
//
// **本文には手を入れない。** 高さも、見出しへの移動も、検索の位置も変わらない。動かすのは対象の scrollLeft だけで、対象の側を動かした
// ときは、つまみが追いかける。
//
// **util.js と linkring.js だけを import する**（IMP-200）。

import { isRingOnly } from "./linkring.js";
import { $, isUnknownButton } from "./util.js";

// 本文の中で、横に動かせる器（FR-125 の「横に動かせるものすべて」）。表は display: block で、それ自体が動く（DSP-122）。pre は、コード・図の
// 原文・Front Matter の原文・生 HTML のもの。原寸表示にしていない図の器（is-actual の無い .media-frame）は動かないので選ばない。
// 数式で横に動くのは、独立した行のものは中の .katex-display、GitHub view で文の中に描くものは .math-inline と .math-block の中の .katex
// （DSP-271, DSP-024。4.245.0）。
const MATH = ".katex-display, .math-inline[data-display], .math-block > .katex";
const CANDIDATES = `table, pre, ${MATH}, .media-frame`;
const SCROLLERS = `table, pre, ${MATH}, .media-frame.is-actual`;

const HEIGHT = 14; // バーの高さ（DSP-135）
const MIN_THUMB = 32; // つまみの最小の幅（DSP-135）
const SETTLE = 100; // スクロールがこれだけ落ち着いてから選び直す（ms）。1 コマごとに選ぶと、L1 で 1 コマが 52 → 70 ms になった
const PAGE = 0.9; // 溝を押したときに動かす量（見えている幅に対する割合）

let viewer, markdown, bar;
let candidates = []; // 本文の中の器
let stale = false; // 本文の要素が入れ替わり、器を集め直す
let spots = null; // 器の、本文の中での上端と下端。本文の大きさが変わったら捨てる
let timer = 0;

// initHScroll は #hscroll の配線をし、見張りを始める（main.js。最初の renderDocument より前に呼ぶ）。
export function initHScroll() {
  viewer = $("viewer");
  markdown = $("markdown");
  bar = createBar($("hscroll"), scrollViewer);

  // **スクロールの 1 コマごとに見るのは、いまの対象だけ**とし、下端が見えたら、その場で消す。選び直すのは、落ち着いてから。器の
  // すべてを IntersectionObserver で見張ると、表が 1,000 個ある文書で、L1 の 1 コマが 3 ms 延びた（NFR-012）
  viewer.addEventListener("scroll", () => {
    if (bar.target && !isCrossing(bar.target, viewer.getBoundingClientRect())) bar.hide();
    selectSoon();
  }, { passive: true });
  new MutationObserver((records) => {
    if (isRingOnly(records)) return; // 図の中のリンクの枠（IMP-296）。器は変わらない
    stale = true;
    selectSoon();
  }).observe(markdown, { childList: true, subtree: true });
  // ペインの開閉・ウィンドウ・倍率・図の描き終わりなどで、器の位置と幅が変わる。描く前に合わせ、ずれた所に出さない
  const resized = new ResizeObserver(() => {
    spots = null;
    select();
  });
  resized.observe(viewer);
  resized.observe(markdown);
}

function selectSoon() {
  clearTimeout(timer);
  timer = setTimeout(select, SETTLE);
}

// isCrossing は、器が本文ペイン（pane はその位置）の下端をまたいでいるか。見え始めたばかりのものは数えない（バーが、器の上端や見出しの
// 行を隠す）。
function isCrossing(element, pane) {
  const { top, bottom } = element.getBoundingClientRect();
  return bottom > pane.bottom && pane.bottom - top >= HEIGHT * 2;
}

// select は対象を選び、バーを合わせる。**またいでいる器のうち、横にはみ出しているもの。** 2 つ以上当たれば（表の中のコードなど）、
// いちばん外側にする。
function select() {
  if ($("app").classList.contains("is-table-expanded")) return bar.hide(); // 表が本文に無い（IMP-259）
  if (stale) {
    stale = false;
    candidates = [...markdown.querySelectorAll(CANDIDATES)];
    spots = null;
  }
  const pane = viewer.getBoundingClientRect();
  const origin = pane.top - viewer.scrollTop;
  if (!spots) spots = candidates.map((element) => element.getBoundingClientRect()).map(({ top, bottom }) => [top - origin, bottom - origin]);
  // 控えた位置で絞ってから、いまの位置で確かめる。W1 は、閉じた折りたたみの中の要素も位置と大きさを返すので、checkVisibility で除く
  const line = pane.bottom - origin;
  const near = candidates.filter((_, i) => spots[i][0] <= line && line <= spots[i][1]);
  const found = near.filter((element) => isCrossing(element, pane) && element.matches(SCROLLERS) && element.scrollWidth > element.clientWidth + 1 && element.checkVisibility());
  const target = found.find((element) => !found.some((other) => other !== element && other.contains(element)));
  if (!target) return bar.hide();

  // 左右は、対象の見えている端にそろえる（IMP-258）。バーは #viewer-frame の中にあり、左端は #viewer と同じ
  const rect = target.getBoundingClientRect();
  const left = Math.max(rect.left, pane.left);
  const right = Math.min(rect.left + target.clientWidth, pane.left + viewer.clientWidth);
  bar.show(target, left - pane.left, right - left);
}

// scrollViewer は、バーの上で回したホイールを本文へ渡す（バーは #viewer の外にあり、そのままでは本文が動かない）。
function scrollViewer(top) {
  viewer.scrollTop += top;
}

// pinHScroll は、器 scroller の横スクロールバーを、host の下端にいつも出す（表の拡大画面。IMP-259）。戻り値は外す関数。はみ出して
// いない間は隠す。**スクロールバーが重なる形のとき（L1）だけ使う**——場所を取る形では、元のものがいつも見えている。
export function pinHScroll(scroller, host) {
  const element = document.createElement("div");
  element.className = "hscroll";
  element.setAttribute("aria-hidden", "true");
  element.hidden = true;
  element.appendChild(document.createElement("div")).className = "hscroll-thumb";
  host.appendChild(element);

  const pinned = createBar(element, (top) => {
    scroller.scrollTop += top;
  });
  const fit = () => {
    if (scroller.scrollWidth > scroller.clientWidth + 1) pinned.show(scroller, 0, scroller.clientWidth);
    else pinned.hide();
  };
  const resized = new ResizeObserver(fit);
  // 出すと、器は下にバーの分の余白を取る（components.css）。枠の大きさで見張り、その変化で呼び直さない
  resized.observe(scroller, { box: "border-box" });
  for (const child of scroller.children) resized.observe(child);

  return () => {
    resized.disconnect();
    pinned.hide();
    element.remove();
  };
}

// createBar は 1 本のバーを操作する部品を作る。element は溝で、最初の子がつまみ。onWheel(top) は、縦のホイールの渡し先。
function createBar(element, onWheel) {
  const thumb = element.firstElementChild;
  let target = null;
  let rightToLeft = false; // dir="rtl" の器。scrollLeft が 0（右端）から負へ動く
  let drag = null; // ドラッグの始まりの { x, left }
  let pointer = 0; // 最後に届いた横の位置
  let frame = 0;

  // つまみの大きさと、動ける幅
  function measure() {
    const range = target.scrollWidth - target.clientWidth;
    const track = element.clientWidth;
    const size = Math.min(track, Math.max(MIN_THUMB, (track * target.clientWidth) / target.scrollWidth));
    return { range, size, room: track - size };
  }

  function draw() {
    const { range, size, room } = measure();
    const left = target.scrollLeft + (rightToLeft ? range : 0);
    thumb.style.width = `${size}px`;
    thumb.style.transform = `translateX(${range > 0 ? room * Math.min(1, Math.max(0, left / range)) : 0}px)`;
  }

  function show(next, left, width) {
    if (next !== target) {
      hide();
      target = next;
      rightToLeft = getComputedStyle(target).direction === "rtl";
      target.addEventListener("scroll", draw, { passive: true });
    }
    element.style.left = `${left}px`;
    element.style.width = `${width}px`;
    element.hidden = false;
    draw();
  }

  function hide() {
    if (!target) return;
    target.removeEventListener("scroll", draw);
    target = null;
    drop();
    element.hidden = true;
  }

  function drop() {
    drag = null;
    cancelAnimationFrame(frame);
    frame = 0;
    thumb.classList.remove("is-dragging");
  }

  // 押しても、フォーカスと選択を動かさない（FR-125。マウスのための補助）
  element.addEventListener("mousedown", (event) => event.preventDefault());

  element.addEventListener("pointerdown", (event) => {
    if (event.button !== 0 || isUnknownButton(event) || !target) return;
    if (event.target === thumb) {
      drag = { x: event.clientX, left: target.scrollLeft };
      thumb.setPointerCapture(event.pointerId);
      thumb.classList.add("is-dragging");
      return;
    }
    const before = event.clientX < thumb.getBoundingClientRect().left;
    target.scrollLeft += (before ? -1 : 1) * PAGE * target.clientWidth;
  });

  thumb.addEventListener("pointermove", (event) => {
    if (!drag) return;
    pointer = event.clientX;
    frame ||= requestAnimationFrame(() => {
      frame = 0;
      const { range, room } = measure();
      if (room > 0) target.scrollLeft = drag.left + ((pointer - drag.x) * range) / room;
    });
  });
  thumb.addEventListener("pointerup", drop);
  thumb.addEventListener("lostpointercapture", drop);

  // 縦のホイールは onWheel へ、横（Shift を押したものを含む）は対象へ。Ctrl を押したものは倍率の操作なので触らない（IMP-242）
  element.addEventListener("wheel", (event) => {
    if (event.ctrlKey || !target) return;
    event.preventDefault();
    const unit = event.deltaMode === WheelEvent.DOM_DELTA_PAGE ? target.clientHeight : event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
    const sideways = event.deltaX || (event.shiftKey ? event.deltaY : 0);
    if (sideways) target.scrollLeft += sideways * unit;
    else onWheel(event.deltaY * unit);
  }, { passive: false });

  return {
    show,
    hide,
    get target() {
      return target;
    },
  };
}
