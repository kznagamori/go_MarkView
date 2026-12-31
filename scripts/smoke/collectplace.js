// collectplace.js — 画像のある文書を開いたときの位置の事実を集める（BR-054, UT-842。IMP-220, IMP-228。BUG-233。4.325.0）。
//
// **本番の renderDocument を呼ぶ**——画像を待つ関数だけを呼ぶと、それを位置を保つ側へ渡し忘れても見えない。画像は、検証用の
// サーバーが決めた時間だけ遅らせて返す（place.go の serveLate）。**ここでは判定しない。**
//
// 文書は、画像・すき間・見出し・すき間の順に並べる。すき間の高さは px で決める（文字の高さは環境で違う）。

import { state } from "./js/state.js";

const LATE_MS = 400; // 遅れて届く画像
const NEVER_MS = 4500; // 待つのをやめた後に届く画像（IMP-220 の上限は 3,000 ms）
const LIMIT_MS = 8000; // 1 場面の打ち切り
const DECODE_MS = 100; // 読み終えている画像の decode() を遅らせる時間（again）

const message = (error) => (error && error.message ? error.message : String(error));
const frame = () => new Promise((resolve) => requestAnimationFrame(resolve));

let count = 0; // URL を毎回変える（前の場面の画像の控えを使わせない）

// image は、ms だけ遅れて届く画像の要素。
const image = (ms, name) => `<p><img alt="${name}" src="/_late/${ms}/${name}?n=${(count += 1)}"></p>`;
const gap = (height) => `<div style="height: ${height}px"></div>`;
const heading = '<h2 id="user-content-place">行き先</h2>';

// documentOf は、renderDocument に渡す最小の文書（IMP-302）。
const documentOf = (html, scroll) => ({
  path: "/place.md", displayPath: "place.md", name: "place.md", outsideTree: false, html,
  headings: [{ level: 2, id: "user-content-place", text: "行き先" }], lineCount: 1, encoding: "UTF-8",
  needsMermaid: false, needsKaTeX: false, needsPlantUML: false, needsWaveDrom: false,
  scroll: { mode: "anchor", anchor: "place", top: 0, ...scroll }, warnings: [], sameDocument: false, trigger: "open",
  refKey: "0123456789abcdef", editable: false, editMode: false, editSeq: 0, kind: "markdown", noDiagrams: false,
  comments: [], commentSeq: 0, frontMatter: null,
});

export async function collectPlaces(root, out) {
  let renderDocument = null;
  try {
    ({ renderDocument } = await import("./js/viewer.js"));
  } catch (error) {
    out.error = message(error);
    return;
  }
  if (typeof renderDocument !== "function") {
    out.error = "viewer.js に renderDocument がない（IMP-220）";
    return;
  }
  out.imported = true;

  const viewer = document.getElementById("viewer");
  const far = viewer.clientHeight + 2000; // 見出しの後ろの長いすき間
  const near = viewer.clientHeight + 60; // 見出しが上端に来る所が、ほぼ文書の終わりになるすき間
  const late = (tail) => image(LATE_MS, "photo.png") + image(LATE_MS, "nosize.svg") + gap(1500) + heading + gap(tail);

  // open は文書を開き、画像が届いて落ち着くまで待って、位置を返す。act は、開いた後にすること。
  const open = async (name, html, { scroll = {}, anchoring = "none", act = null, same = false, settle = 0 } = {}) => {
    const scene = { name, error: "", offset: 0, top: 0, want: scroll.top ?? 0, held: false, heldMs: 0, heldWhenArrived: false, before: 0, after: 0 };
    out.scenes.push(scene);
    try {
      viewer.style.overflowAnchor = anchoring;
      const started = performance.now();
      renderDocument({ ...documentOf(html, scroll), sameDocument: same, trigger: same ? "watch" : "open" });
      const holding = () => viewer.classList.contains("is-holding");
      scene.held = holding();
      scene.before = root.scrollHeight;
      if (act) scene.want = await act();

      const images = [...root.querySelectorAll("img")];
      let arrived = images.every((img) => img.complete);
      while (performance.now() - started < LIMIT_MS && (!arrived || holding())) {
        if (holding()) scene.heldMs = Math.round(performance.now() - started);
        await frame();
        const now = images.every((img) => img.complete);
        if (now && !arrived) scene.heldWhenArrived = holding();
        arrived = now;
      }
      // 器に入れる処理（decode を待つ）と、保つのをやめた後の動き
      await new Promise((resolve) => setTimeout(resolve, settle));
      for (let i = 0; i < 6; i += 1) await frame();

      scene.after = root.scrollHeight;
      scene.top = viewer.scrollTop;
      scene.offset = root.querySelector("h2").getBoundingClientRect().top - viewer.getBoundingClientRect().top;
    } catch (error) {
      scene.error = message(error);
    }
    return scene;
  };

  const anchor = await open("anchor", late(far));
  const top = Math.round(anchor.top + anchor.offset); // 画像がそろった本文での、見出しの所（ずれていても同じ値になる）
  // 戻る: 画像がそろった本文での値を渡す。restore は、エンジンが位置を直す働きを動かしたまま見る（Chromium でずれた形）。
  // clamped は、画像が届くまでは本文が短く、その値まで動かせない
  await open("restore", late(far), { scroll: { mode: "restore", top: top + 200 }, anchoring: "" });
  await open("clamped", late(near), { scroll: { mode: "restore", top } });

  // 更新: 原寸表示にした画像（読み終えている）のある文書を、同じ URL でもう一度開く。当て直すまでは縮小表示で、本文が短い
  const wide = image(0, "photo.png") + gap(1500) + heading + gap(near);
  renderDocument(documentOf(wide, {}));
  const button = () => root.querySelector(".media-btn-actual:not([hidden])");
  for (const until = performance.now() + LIMIT_MS; !button() && performance.now() < until; ) await frame();
  button()?.click(); // 出てこなければ、本文の高さが変わらず、判定が落ちる
  for (let i = 0; i < 3; i += 1) await frame();
  viewer.scrollTop = root.querySelector("h2").offsetTop;
  await frame();
  // **decode() を遅らせる**——器に入れるのはその後で、小さい画像では 1 フレームのうちに済み、待っているかを見分けられない
  const { decode } = HTMLImageElement.prototype;
  HTMLImageElement.prototype.decode = function slowly() {
    return decode.call(this).then(() => new Promise((resolve) => setTimeout(resolve, DECODE_MS)));
  };
  await open("again", wide, { scroll: { mode: "keep", anchor: "", top: viewer.scrollTop }, same: true, settle: DECODE_MS * 2 });
  HTMLImageElement.prototype.decode = decode;

  await open("broken", image(LATE_MS, "missing.png") + image(LATE_MS, "missing.svg") + gap(1500) + heading + gap(far));

  // 読み終えた画像: 先に読んでおき、同じ URL で開く
  const ready = image(0, "nosize.svg");
  const loaded = new Image();
  loaded.src = ready.match(/src="([^"]+)"/)[1];
  await loaded.decode();
  await open("ready", ready + gap(1500) + heading + gap(near));

  await open("scrolled", late(far), {
    act: async () => {
      for (let i = 0; i < 3; i += 1) await frame();
      window.dispatchEvent(new WheelEvent("wheel", { deltaY: 200 }));
      viewer.scrollTop += 200;
      return viewer.scrollTop;
    },
  });
  await open("late", image(NEVER_MS, "photo.png") + gap(1500) + heading + gap(far));
  await open("none", gap(1500) + heading + gap(far));

  viewer.style.overflowAnchor = "";
  root.replaceChildren();
  state.doc = null;
}
