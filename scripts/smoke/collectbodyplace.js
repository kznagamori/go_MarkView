// collectbodyplace.js — 描画スモークテストのページ側で、本文の置き場所の事実を集める
// （BR-054, E2E-109 の 29, UT-844。UI-050, UI-056, NFR-012, IMP-202, IMP-267, DSP-120, DSP-130, DSP-132。BUG-240。4.329.0）。
//
// **ここでも判定しない。** 本文ペインの幅をそろえ、行番号の列とコメントペインを出した形・出さない形で、本文の左右の端と、
// #markdown そのものの余白を返す。行番号の列は本番の linenumbers.js で出し、コメントペインは、余白を決めるクラスだけを付ける。
// 終わったら元に戻す（1 つの処理の中で済ませるので、大きさの変化を見張る側には届かない）。

const message = (error) => (error && error.message ? error.message : String(error));

const WIDTHS = [1300, 1115, 700];
const LINES = 1234; // 4 桁の行番号

export async function collectBodyPlace({ state, root }, report) {
  const viewer = document.getElementById("viewer");
  const pane = document.getElementById("viewer-frame");
  let numbers;
  try {
    if (!document.getElementById("markdown-frame")?.contains(root)) throw new Error("#markdown を包む #markdown-frame が無い（IMP-202 が未実装）");
    numbers = await import("./js/linenumbers.js");
  } catch (error) {
    report.error = message(error);
    return;
  }

  report.imported = true;
  const before = { lines: state.lineNumbers, pane: pane.getAttribute("style") };
  try {
    pane.style.flex = "none";
    for (const width of WIDTHS) {
      for (const lines of [false, true]) {
        for (const comments of [false, true]) report.places.push(place({ numbers, state, viewer, pane, root }, { width, lines, comments, bar: 0 }));
      }
    }
    report.places.push(place({ numbers, state, viewer, pane, root }, { width: 700, lines: false, comments: true, bar: 21 }));

    show(numbers, state, true);
    report.column = document.getElementById("linenumbers").getBoundingClientRect().width;
    report.written = [...document.querySelectorAll("[style*='--line-col-width']")].map((element) => element.id).sort();
  } catch (error) {
    report.error = message(error);
  }

  viewer.classList.remove("has-comments");
  show(numbers, state, before.lines);
  if (before.pane === null) pane.removeAttribute("style");
  else pane.setAttribute("style", before.pane);
}

// show は、行番号の列を出す・隠す（本文を差し替える前に当てる本番の入り口。IMP-220 の手順 0c）。
function show(numbers, state, lines) {
  state.lineNumbers = lines;
  numbers.prepareLineNumbers({ lineCount: LINES });
}

// place は、1 つの組にして、本文の端を読む。
function place({ numbers, state, viewer, pane, root }, want) {
  pane.style.setProperty("--overlay-scrollbar-width", `${want.bar}px`);
  viewer.classList.toggle("has-comments", want.comments);
  show(numbers, state, want.lines);
  pane.style.width = `${want.width + viewer.offsetWidth - viewer.clientWidth}px`; // スクロールバーの幅を除いてそろえる

  const origin = viewer.getBoundingClientRect().left + viewer.clientLeft;
  const body = root.getBoundingClientRect();
  const { marginLeft, marginRight } = getComputedStyle(root);
  return { ...want, width: viewer.clientWidth, left: body.left - origin, right: body.right - origin, margins: `${marginLeft} ${marginRight}` };
}
