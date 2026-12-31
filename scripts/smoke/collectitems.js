// collectitems.js — 描画スモークテストのページ側で、リストの項目の印（黒丸と番号）と項目の高さに関わる事実を集める
// （BR-054, UT-826 のケース 63〜75・81〜88。DSP-121, DSP-024, IMP-220）。
//
// **ここでも判定しない。** collectgithub.js が 400 行の目安（IMP-011）に近いため分けた。

// collectItemMarks は、リストの項目の中の行番号の目印ごとに、項目の文字と、場所を取るかを返す（UT-826 のケース 63〜66。4.284.0。BUG-209）
export function collectItemMarks(root) {
  return [...root.querySelectorAll("li .line-mark")].map((mark) => ({
    text: mark.closest("li").textContent.trim().replace(/\s+/g, " "),
    out: getComputedStyle(mark).position === "absolute",
  }));
}

// collectItemHeads は、項目の頭の印（data-item-head）ごとに、項目の文字と、印を置く行が出るかを返す（UT-826 のケース 67〜72。4.294.0。BUG-219）。
// 描画スモークのブラウザでは行を足さないのが正しいので、そのまま（idle）と、要るエンジンのつもりで #app に印を付けたとき（made）の両方を見る。
export function collectItemHeads(root) {
  const app = document.getElementById("app");
  const measured = app.dataset.itemMarker ?? "";
  const line = (element) => {
    const style = getComputedStyle(element.dataset.itemHead === "rule" ? element.querySelector("hr") : element, "::before");
    return style.content !== "none" && style.display === "block" && style.height === "0px";
  };
  const heads = [...root.querySelectorAll("[data-item-head]")].map((element) => ({
    text: element.closest("li").textContent.trim().replace(/\s+/g, " "),
    kind: element.dataset.itemHead,
    idle: line(element),
  }));
  app.dataset.itemMarker = "table text rule";
  [...root.querySelectorAll("[data-item-head]")].forEach((element, i) => {
    heads[i].made = line(element);
  });
  if (measured) app.dataset.itemMarker = measured;
  else delete app.dataset.itemMarker;
  return { measured, heads };
}

// collectItemDrops は、要るエンジンのつもりで表から始まる項目を描き、印の行を表の 1 行目に合わせて下げた長さ（px）を返す（UT-826 の
// ケース 73〜75。4.300.0。BUG-223）。順に、1 行目が文字 1 行の表・2 行の表・水平線の後ろの、文字 1 行の表。見本は、その場で足して取り除く。
export async function collectItemDrops(root) {
  const { markItemHeads } = await import("./js/decorate.js");
  const app = document.getElementById("app");
  const measured = app.dataset.itemMarker;
  const box = document.createElement("div");
  box.innerHTML = ["", "<br>b", "<hr>"].map((part) => `<ul><li>${part === "<hr>" ? part : ""}<table><tbody><tr><td>a${part === "<hr>" ? "" : part}</td></tr></tbody></table></li></ul>`).join("");
  root.append(box);
  app.dataset.itemMarker = "table text rule";
  try {
    markItemHeads(box);
    for (let i = 0; i < 3; i += 1) await new Promise((resolve) => requestAnimationFrame(resolve)); // ResizeObserver の知らせ
    return [...box.querySelectorAll('[data-item-head="table"]')].map((head) => parseFloat(getComputedStyle(head, "::before").top) || 0);
  } finally {
    box.remove();
    if (measured === undefined) delete app.dataset.itemMarker;
    else app.dataset.itemMarker = measured;
  }
}

// collectItemFigures は、描いた図から始まる項目を 3 種類その場で組み立て、項目の印を置く行（器の ::before）の計算後の値と、その行が図を
// 動かすかを返す（UT-826 のケース 85〜88。4.340.0。BUG-249）。shift は図の上端、grow は項目の高さの、行があるときと無いときの差（px）。
export function collectItemFigures(root) {
  const box = document.createElement("div");
  const picture = '<svg width="80" height="60" viewBox="0 0 80 60"></svg>';
  const kinds = { mermaid: picture, plantuml: picture, wavedrom: '<img width="80" height="60" alt="">' };
  box.innerHTML = Object.entries(kinds).map(([kind, figure]) => `<ul><li><div class="code-block"><pre hidden><code>x</code></pre><div class="${kind}-rendered">${figure}</div></div></li></ul>`).join("");
  root.append(box);
  const off = document.createElement("style");
  off.textContent = ".markdown-body li .code-block::before { content: none !important; }";
  try {
    return Object.keys(kinds).map((kind) => {
      const block = box.querySelector(`.${kind}-rendered`);
      const item = block.closest("li");
      const measure = () => ({ top: block.firstElementChild.getBoundingClientRect().top - item.getBoundingClientRect().top, height: item.getBoundingClientRect().height });
      const row = getComputedStyle(block.parentElement, "::before");
      const text = getComputedStyle(item);
      const look = (style) => [style.fontFamily.split(",")[0], style.fontSize, style.lineHeight].join(" / ");
      const result = { kind, line: row.content !== "none" && row.display === "block" && row.height === "0px", look: look(row), text: look(text) };
      const made = measure();
      document.head.append(off);
      const bare = measure();
      off.remove();
      return { ...result, shift: made.top - bare.top, grow: made.height - bare.height };
    });
  } finally {
    off.remove();
    box.remove();
  }
}

// collectMathItems は、```math から始まるリストの項目ごとに、項目の高さと、式の上端の位置を返す（UT-826 のケース 81〜84。4.309.0。BUG-228）。
// ref は、**GitHub と同じ作りの項目**（同じ MathML を、li の中のブロックに直に置いたもの。式の体裁は、GitHub のページの計算後の値）を同じ
// リストに足して測ったもの。marked は、項目の印の行が要るエンジンのつもりで #app に印を付けたときの、式の箱の置き方。
export function collectMathItems(root) {
  const app = document.getElementById("app");
  const measured = app.dataset.itemMarker;
  const measure = (item, math) => {
    const box = item.getBoundingClientRect();
    return { height: box.height, top: math.getBoundingClientRect().top - box.top };
  };

  return [...root.querySelectorAll("li > .math-block[data-fence]:first-child")].map((block) => {
    const item = block.parentElement;
    const math = block.querySelector("math");
    const made = item.cloneNode(false);
    const copy = math.cloneNode(true);
    copy.style.cssText = "display:block math;padding:6px 0;font-family:math;font-size:16px;line-height:normal";
    const holder = document.createElement("div");
    holder.append(copy);
    made.append(holder);
    item.after(made);
    const ref = measure(made, copy);
    made.remove();

    app.dataset.itemMarker = "table text rule";
    const marked = getComputedStyle(block.querySelector(".katex-display")).display;
    if (measured === undefined) delete app.dataset.itemMarker;
    else app.dataset.itemMarker = measured;
    return { tex: block.querySelector("annotation").textContent, own: measure(item, math), ref, marked };
  });
}
