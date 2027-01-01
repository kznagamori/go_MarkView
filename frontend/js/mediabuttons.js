// mediabuttons.js — 図と画像の原寸表示・拡大画面のボタンを作る（IMP-228, UI-053, DSP-124）。
//
// media.js が 400 行の目安（IMP-011）を超えたため、ボタンの組み立てだけを分けた。**状態（原寸表示中の集合と
// 対象の一覧）は media.js が持ち、押されたときの処理は media.js が handlers で渡す。** このモジュールは
// 自前のモジュールのうち strings.js と util.js だけを import する（media.js の import の制約を崩さない。IMP-228）。

import { isOwnRef } from "./refs.js";
import { S } from "./strings.js";
import { $, iconSvg } from "./util.js";

// 図の種類（IMP-231, IMP-233, IMP-234）と、描いた器の直下の図の要素。鍵の合うブロックだけを数える。
// **WaveDrom の図は img だが、画像ではなく図として扱う**（IMP-228。4.131.0）
const DIAGRAMS = { mermaid: "svg", plantuml: "svg", wavedrom: "img" };

// diagramKindOf は鍵の合う図のブロックの種類を返す。合わなければ null（IMP-260）。
export function diagramKindOf(block) {
  return Object.keys(DIAGRAMS).find((kind) => isOwnRef(block, kind)) || null;
}

// diagramTarget は描き終えた図のブロックの、図の要素を返す。無ければ null（描いている間・描けなかった図。IMP-228）。
// Mermaid と PlantUML は器（.mermaid-rendered / .plantuml-rendered）の直下の svg、WaveDrom は .wavedrom-rendered の直下の
// img（IMP-234）。**図を「.code-block の中の svg」と決め打ちしない**——拡大画面への受け渡し・PNG 保存・縮小表示中の
// 判定・本来の大きさは、この 1 つで図の要素を選ぶ（4.131.0）。
export function diagramTarget(block) {
  const kind = block ? diagramKindOf(block) : null;
  return kind ? block.querySelector(`:scope > .${kind}-rendered > ${DIAGRAMS[kind]}`) : null;
}

// numbers は、差し替えた本文の図のブロックの番号（numberDiagrams）。
const numbers = new WeakMap();

// numberDiagrams は、本文を差し替えたときに、図のブロックの番号を控える（renderDocument の手順 5a）。**図は後から描き終わり、その間に、
// 図の入った表が拡大画面へ移っていることがある**（FR-126。4.196.0）——そのときに本文の中で数えると、番号がずれる。
export function numberDiagrams(root) {
  const counts = {};
  for (const block of root.querySelectorAll(".code-block")) {
    const kind = diagramKindOf(block);
    if (!kind) continue;
    counts[kind] ??= 0;
    numbers.set(block, counts[kind]++);
  }
}

// diagramNumberOf は図のブロックの番号を返す（FR-120 の「同じ対象」）。
//
// **目印の番号を読まずに数える。** 鍵を読むのは refs.js だけであり（IMP-260）、鍵の合う同じ種類の
// ブロックを文書の順に並べたときの位置は、Go 側が文書の順に振る番号（描画に失敗したもの・取り込み
// 指令で拒んだものを含む。IMP-120）と一致する。
export function diagramNumberOf(block, kind) {
  if (numbers.has(block)) return numbers.get(block);
  const scope = $("markdown") || document;
  const blocks = [...scope.querySelectorAll(".code-block")].filter((candidate) => isOwnRef(candidate, kind));
  return blocks.indexOf(block);
}

// diagramKeyOf は図のブロックのボタンの器の鍵（IMP-228 の `mermaid:<n>` / `plantuml:<n>` / `wavedrom:<n>`）を返す。図でなければ null。
// コードブロックの編集のボタン（IMP-264）が、描き終える前の図に器を先に作るときにも同じ鍵を使う。
export function diagramKeyOf(block) {
  const kind = diagramKindOf(block);
  return kind ? `${kind}:${diagramNumberOf(block, kind)}` : null;
}

// diagramButtons は描けた図のブロックのボタンを返す。無ければ作り、コピーボタンの前（左）に置く（DSP-124）。
//
// **描き直し（テーマの切り替え）ではブロックが残るため、ボタンを作り直さない。** フォーカスを失わない。描き直しの間に
// PNG 保存のボタンへ付けた aria-disabled（drawing.js の holdHeight）は、描けたここで外す（IMP-228。4.116.0）。
// handlers: { onActual(key), onExpand(key, button), onSavePng(key, button), onCode(key, button) }。
export function diagramButtons(block, key, handlers) {
  const existing = block.querySelector(":scope > .media-actions");
  if (existing && existing.dataset.mediaKey === key) {
    // **編集のボタンの器が先にあれば、それを使い、ほかのボタンを編集のボタンの右に足す**
    // （IMP-264 が描画を待つ間の図にも編集のボタンを置く。4.76.0）
    if (!existing.querySelector(".media-btn-actual")) existing.append(...createButtons(key, "div", handlers, true).actions.children);
    const png = existing.querySelector(".media-btn-png");
    if (png && !document.getElementById("app").classList.contains("is-png-saving")) png.removeAttribute("aria-disabled");
    return {
      actions: existing,
      pngButton: png,
      actualButton: existing.querySelector(".media-btn-actual"),
      expandButton: existing.querySelector(".media-btn-expand"),
      codeButton: existing.querySelector(".media-btn-code"),
    };
  }
  if (existing) existing.remove();

  const buttons = createButtons(key, "div", handlers, true);
  block.insertBefore(buttons.actions, block.querySelector(":scope > .copy-btn"));
  return buttons;
}

// createButtons は原寸表示と拡大画面のボタンを作る（UI-053, DSP-124）。器は図なら div、画像なら span
// （段落の中に置くため）。右から「拡大画面」「原寸表示」の順に見え、Tab は左から巡る。**図（withPng）には PNG 保存の
// ボタンを原寸表示の左に置く**（FR-123, UI-053。aria-haspopup と枚の開閉に合わせた aria-expanded。4.116.0）。**図とコードの切り替えは
// 拡大画面の右**（FR-124。名前とアイコンは codeview.js が替える）。
export function createButtons(key, tag, handlers, withPng) {
  const actions = document.createElement(tag);
  actions.className = "media-actions";
  if (!withPng) actions.classList.add("is-placing"); // 画像のボタン。placeImageButtons が置いたときに外す
  actions.dataset.mediaKey = key;

  const actualButton = button("media-btn-actual", S.tipActualSize, "icon-actual-size", () => handlers.onActual(key));
  actualButton.setAttribute("aria-pressed", "false");
  const expandButton = button("media-btn-expand", S.tipExpand, "icon-expand", () => handlers.onExpand(key, expandButton));

  let pngButton, codeButton;
  if (withPng) {
    pngButton = button("media-btn-png", S.tipSavePng, "icon-download", () => {
      if (pngButton.getAttribute("aria-disabled") !== "true") handlers.onSavePng(key, pngButton);
    });
    pngButton.setAttribute("aria-haspopup", "dialog");
    pngButton.setAttribute("aria-expanded", "false");
    codeButton = button("media-btn-code", S.tipShowCode, "icon-code", () => handlers.onCode(key, codeButton));
    actions.append(pngButton, actualButton, expandButton, codeButton);
  } else {
    actions.append(actualButton, expandButton);
  }
  return { actions, pngButton, actualButton, expandButton, codeButton };
}

// hideForCode は、コードの表示（on。FR-124, IMP-228）の間、図のための 3 つのボタン（PNG 保存・原寸表示・拡大画面）を隠す。**隠すボタンに
// フォーカスがあれば、先に切り替えのボタンへ移す**（IMP-202）。図の表示では、PNG 保存だけを見せる（残りは media.js が決める）。on を返す。
export function hideForCode({ pngButton, actualButton, expandButton, codeButton }, on) {
  const hiding = on ? [pngButton, actualButton, expandButton] : [];
  if (hiding.includes(document.activeElement)) codeButton.focus({ preventScroll: true });
  for (const element of hiding) element.hidden = true;
  if (!on) pngButton.hidden = false;
  return on;
}

// insets は画像のボタンの余白と間隔（{ top, right, gap }。px）。**CSS から 1 度だけ読む**（JavaScript に書き写さない。倍率でも
// テーマでも変わらない。DSP-021）。読むのは、置き場所をまだ決めていない（上書きの無い）ボタンからである。
let insets = null;

// planImageButtons は、画像のボタンの置き場所を決めて返す（DSP-124）。**画面は変えない**（読むだけ）。画像が小さくボタンが収まら
// ないときは、画像の右上の外側に、上端を画像にそろえて出す（4.81.0。画像ファイルの .ico など）。entry は media.js の画像の対象
// （{ outer, target, actions }）。ボタンの表示を決めた後に呼ぶ。隠れていれば null（決めなくてよい）。
//
// **置いてみてはみ出すかを見るのではなく、計算で決める**（BUG-105）。L1 の WebKitGTK（2.52.6）は、いちど外へ出したものを
// 戻しても、はみ出した幅を器が持ち続け、本文や表が横に動かせるままになる。
//
// **読むこと（ここ）と書くこと（placeImageButtons）を分ける**（NFR-012）。画像ごとに読んで書くのを繰り返すと、1 枚ごとに
// 配置の計算が走り、画像の多い文書で、幅を変えるたびに画面が止まる。
export function planImageButtons(entry) {
  const { actions, target, outer } = entry;
  const { width, height } = actions.getBoundingClientRect();
  if (width === 0) return null;

  if (!insets) {
    const css = getComputedStyle(actions);
    insets = { top: parseFloat(css.top) || 0, right: parseFloat(css.right) || 0, gap: parseFloat(css.columnGap) || 0 };
  }
  const { top, right, gap } = insets;
  const box = target.getBoundingClientRect();
  const around = outer.getBoundingClientRect();
  if (around.right - right - width >= box.left && around.top + top + height <= box.bottom) return { top: "", outside: false };

  // **外側に出す余地が無ければ内側のまま**（画像を含む要素の右端を越える。本文の幅に縮めた、縦に短い横長の画像で起こる）。
  // 外側に出すと本文ペインが横にはみ出す（UI-050）。親がインラインの要素（リンク）なら余地を測れないため、内側のまま
  const outside = around.right + gap + width <= outer.parentElement.getBoundingClientRect().right + 0.5;
  // 外側に出すときの上端は画像の上端（行の高さより小さい画像は、器の上端より下に描かれる）
  const at = outside ? box.top - around.top : top;
  const over = Math.max(0, around.top + at + height - bottomOfTable(outer));
  return { top: `${at - over}px`, outside };
}

// placeImageButtons は planImageButtons が決めたとおりに置く（書くだけ）。**変わらなければ何も書かない。** 初めて置くまでは、
// はみ出しに数えられない置き方（is-placing。position: fixed）のままである——初めに置いた時点ではみ出すだけでも、L1 では幅が残る。
export function placeImageButtons(entry, plan) {
  if (!plan) return;

  const { actions, outer } = entry;
  // 幅が狭まって外側に居られなくなったとき。知らせが届くまでの間にはみ出しており、L1 ではその幅が残るので、器を組み直す
  const back = actions.classList.contains("is-outside") && !plan.outside;
  if (actions.style.getPropertyValue("--media-actions-top") !== plan.top) actions.style.setProperty("--media-actions-top", plan.top);
  actions.classList.toggle("is-outside", plan.outside);
  actions.classList.remove("is-placing");
  if (!back) return;

  outer.style.display = "block";
  outer.getBoundingClientRect();
  outer.style.removeProperty("display");
}

// bottomOfTable は、画像の入っている表の下端（枠を除く）を返す。表の中でなければ無限大。
//
// **表の最後の行の低い画像では、ボタンが表の下へはみ出す分だけ上へずらす**（DSP-124。BUG-110）。表は横にスクロールする器
// （overflow: auto）なので、はみ出すと縦のスクロールバーが出て、中身の幅が狭くなる。
function bottomOfTable(outer) {
  const table = outer.closest("table");
  if (!table) return Infinity;

  const { top, bottom } = table.getBoundingClientRect();
  return Math.min(bottom, top + table.clientTop + table.clientHeight); // clientHeight は整数に丸められている
}

// button はツールチップと同じ読み上げ名を持つアイコンのボタンを作る（IMP-247, IMP-295）。
//
// **押下を本文へ伝えない**（preventDefault と stopPropagation。UI-053, IMP-223）。画像がリンクに
// 囲まれていても遷移させない。
function button(className, label, symbol, onClick) {
  const element = document.createElement("button");
  element.type = "button";
  element.className = `media-btn ${className}`;
  element.dataset.tip = label;
  element.setAttribute("aria-label", label);
  element.appendChild(iconSvg(symbol));
  element.addEventListener("click", (event) => {
    event.preventDefault();
    event.stopPropagation();
    onClick();
  });
  return element;
}
