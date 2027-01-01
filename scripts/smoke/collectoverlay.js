// collectoverlay.js — 描画スモークテストのページ側で、本文に重ねるボタンの非表示の事実を集める
// （BR-054, E2E-109 の 26, UT-841。FR-127, IMP-274, DSP-136。4.318.0）。
//
// **ここでも判定しない。** ボタンは本番の関数で付ける。**画像のボタンは、消した状態のまま付けさせる**（置き場所を測れることを見る）。
// github 部の最後に呼ぶ——ボタンと、広い画像と、広い表を本文に足すので、後ろの検査に響く。

const message = (error) => (error && error.message ? error.message : String(error));

const frames = async (count) => {
  for (let i = 0; i < count; i += 1) await new Promise((resolve) => requestAnimationFrame(resolve));
};

// until は ready が真になるまで待つ（最大 2 秒）。待ちきれなければそのまま進み、判定が足りないことを言う。
async function until(ready) {
  const limit = performance.now() + 2000;
  while (!ready() && performance.now() < limit) await frames(1);
}

// 縮小表示される画像と、本文に収まらない表（1 つずつ本文の最後に足す）
const WIDE_IMAGE = `data:image/svg+xml,${encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="3000" height="900"><rect width="3000" height="900" fill="teal"/></svg>')}`;
const WIDE_CELLS = 40;

const KINDS = {
  copy: ".code-block > .copy-btn",
  diagram: ".code-block > .media-actions > .media-btn:not(.media-btn-edit)",
  image: ".media-image > .media-actions > .media-btn",
  table: ".table-actions > .media-btn",
};
const PEN = ".media-actions > .media-btn-edit";
const BUTTONS = ".copy-btn, .media-actions, .table-actions, .sort-btn";

export async function collectOverlay({ state, root }, report) {
  let mods;
  try {
    const [overlay, media, table, codeedit, stub] = await Promise.all(
      ["./js/overlaybuttons.js", "./js/media.js", "./js/tablebutton.js", "./js/codeedit.js", "./wailsjs/go/desktop/App.js"].map((path) => import(path)),
    );
    for (const name of ["initOverlayButtons", "toggleOverlayButtons"]) {
      if (typeof overlay[name] !== "function") throw new Error(`overlaybuttons.js に ${name} がない（IMP-274 が未実装）`);
    }
    mods = { overlay, media, table, codeedit, stub };
  } catch (error) {
    report.error = message(error);
    return;
  }

  report.imported = true;
  try {
    await collect(mods, state, root, report);
  } catch (error) {
    report.error = message(error);
  }
}

async function collect({ overlay, media, table, codeedit, stub }, state, root, report) {
  const app = document.getElementById("app");
  const calls = { focused: 0, closed: 0, saving: false };
  const toggle = overlay.toggleOverlayButtons;

  // 消した状態で始める（起動時に保存値を写した形。IMP-211）
  state.overlayButtons = false;
  overlay.initOverlayButtons({
    closePngPanel: () => (calls.closed += 1),
    isPngSaving: () => calls.saving,
    focusViewer: () => (calls.focused += 1),
  });

  addSamples(root);
  media.numberImages(root);
  media.attachImageButtons(root);
  for (const block of root.querySelectorAll(".code-block")) media.onDiagramSettled(block);
  codeedit.markEditableBlocks(root, true);
  table.initTableButtons({});
  table.attachTableButtons(root);
  root.lastElementChild.scrollIntoView(); // 表のボタンは、近くに来たときに初めて作られる（IMP-259）
  await until(() => root.querySelector(KINDS.image) && root.querySelector(KINDS.table));
  await frames(3);

  // ボタンを出す画像だけを数える（縮小されていない画像は、ボタンを hidden のまま持ち、置き場所も決めない。FR-120）
  const placing = [...root.querySelectorAll(".media-image > .media-actions")].filter((actions) => actions.querySelector(".media-btn:not([hidden])"));
  report.images = placing.length;
  report.placed = placing.filter((actions) => !actions.classList.contains("is-placing")).length;

  // 見た目の規則だけを切り替える（図は描き直さない。GitHub view の描き直しは、この前の検査が見る）
  toggle();
  for (const github of [false, true]) {
    if (github) app.dataset.view = "github";
    else delete app.dataset.view;
    await frames(3);

    const first = layout(root);
    const stages = [stage(root, first)];
    for (let turn = 0; turn < 2; turn += 1) {
      toggle();
      await frames(3);
      stages.push(stage(root, first));
    }
    report.views.push({ github, stages });
  }
  delete app.dataset.view;
  await frames(3);

  // フォーカスのあるボタンを消す（出している状態から始め、1 つごとに戻す）
  const focus = (name, selector) => {
    shownOf(root, selector)[0]?.focus({ preventScroll: true }); // 無ければ、上の時点の検査が言う
    calls.focused = 0;
    toggle();
    report.focus.push({ name, moved: calls.focused > 0 });
  };
  for (const [name, kind] of [["コピー", "copy"], ["図", "diagram"], ["画像", "image"], ["表", "table"]]) {
    focus(`${name}で消す`, KINDS[kind]);
    toggle();
  }
  focus("編集で消す", PEN);
  focus("編集で出す", PEN);

  for (const saving of [false, true]) {
    calls.saving = saving;
    calls.closed = 0;
    toggle();
    report.panel.push({ saving, closed: calls.closed > 0 });
  }
  calls.saving = false;

  // 設定の保存（saveConfig は前の応答を待って送るので、送り終えるのを待つ）
  for (let turn = 0; turn < 2; turn += 1) {
    await frames(3);
    stub.configs.length = 0;
    toggle();
    await until(() => stub.configs.length > 0);
    report.saved.push({ shown: state.overlayButtons, sent: stub.configs.at(-1)?.overlayButtons ?? null });
  }
}

function addSamples(root) {
  const paragraph = document.createElement("p");
  const image = document.createElement("img");
  image.src = WIDE_IMAGE;
  paragraph.append(image);

  const table = document.createElement("table");
  const row = table.createTBody().insertRow();
  for (let i = 0; i < WIDE_CELLS; i += 1) row.insertCell().textContent = `wide-cell-${i}`;
  root.append(paragraph, table);
}

// shownOf は、見えている（計算後の visibility と大きさ）ものだけを返す。
function shownOf(root, selector) {
  return [...root.querySelectorAll(selector)].filter((element) => {
    const box = element.getBoundingClientRect();
    return box.width > 0 && box.height > 0 && getComputedStyle(element).visibility === "visible";
  });
}

// focusable は、focus() を呼ぶと実際にフォーカスを受け取る数を返す（Tab で止まるかと同じ条件。押せないボタンは数えない）。
function focusable(root, selector) {
  let count = 0;
  for (const element of root.querySelectorAll(selector)) {
    element.focus({ preventScroll: true });
    if (document.activeElement === element) count += 1;
  }
  document.activeElement?.blur();
  return count;
}

// layout は、本文の要素（重ねるボタンと並べ替えのボタンを除く）の位置と大きさを控える。
function layout(root) {
  const top = root.getBoundingClientRect().top;
  return [...root.querySelectorAll("*")].filter((element) => !element.closest(BUTTONS)).map((element) => {
    const box = element.getBoundingClientRect();
    return { element, box: [box.top - top, box.left, box.width, box.height] };
  });
}

function stage(root, first) {
  const top = root.getBoundingClientRect().top;
  const moved = first.filter(({ element, box }) => {
    const now = element.getBoundingClientRect();
    return [now.top - top, now.left, now.width, now.height].some((value, i) => Math.abs(value - box[i]) > 0.01);
  });

  const count = (selector) => ({ shown: shownOf(root, selector).length, focusable: focusable(root, selector) });
  return {
    pressed: document.getElementById("btn-overlaybuttons")?.getAttribute("aria-pressed") ?? "",
    copy: count(KINDS.copy),
    diagram: count(KINDS.diagram),
    image: count(KINDS.image),
    table: count(KINDS.table),
    pens: [...root.querySelectorAll(PEN)].map((pen) => {
      const box = pen.getBoundingClientRect();
      const around = pen.closest(".code-block").getBoundingClientRect();
      return { shown: shownOf(pen.parentElement, ".media-btn-edit").length === 1, right: around.right - box.right, top: box.top - around.top };
    }),
    sorts: shownOf(root, ".sort-btn").length,
    moved: moved.length,
  };
}
