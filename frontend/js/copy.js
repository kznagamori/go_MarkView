// copy.js — コードブロックのコピーボタン（FR-060, FR-061, IMP-221, DSP-251, DSP-252）。
//
// **クリップボードへの書き込みは Go 側の API を経由する**（AR-062）。
// navigator.clipboard は権限や実行文脈によって失敗しうるため、既定経路にしない。

import * as api from "./api.js";
import { isRejectedByGitHub, ownFrontMatter, ownSource } from "./refs.js";
import { S } from "./strings.js";
import { notifyError } from "./status.js";
import { drawIcon, iconSvg } from "./util.js";

// 成功表示を戻すまでの時間（DSP-252）。
const RESET_MS = 1500;

// ボタンごとの復帰タイマ。要素に生えたプロパティで持たない。
const timers = new WeakMap();

// attachCopyButtons は各コードブロックにボタンを付ける（IMP-221）。
//
// ボタンは常に置く。**`display: none` にして隠さない**（FR-060）。
export function attachCopyButtons(root) {
  wrapRawCode(root);
  for (const block of root.querySelectorAll(".code-block")) {
    block.appendChild(createButton(block));
  }

  // GitHub が断る YAML（別名と \'。refs.js）の Front Matter の原文にも付ける（IMP-221。4.160.0。BUG-092, BUG-187）。
  // **見せるのは GitHub view の間だけ**（GitHub はその原文をコピーボタン付きのコードブロックで出す）。既定の表示では CSS が出さない
  // （UI-057）。鍵の合う器だけ
  const box = ownFrontMatter(root);
  const source = box && isRejectedByGitHub(box) ? box.querySelector(":scope > .front-matter-source") : null;
  if (source) source.appendChild(createButton(source));
}

// wrapRawCode は、生 HTML の <pre> のうち、すぐ中が <code> だけ（間は空白だけ）のものを、コードブロックと同じ器で包む（IMP-221。
// 4.230.0）。GitHub は、この形だけをコピーボタンの付いた箱に入れ、中が文字だけの <pre> は箱に入れない（公開ファイルで確かめた）。
//
// **どちらの表示でも包み、ボタンを見せるのは GitHub view の間だけ**（既定の表示では components.css が出さない）。表示を切り替える
// ときに要素を動かさないので、フォーカス・横に動かした位置・検索とコメントの控えが保たれる。目印（data-ref）は付かないので、編集の
// ボタンも図も付かない（refs.js）。
function wrapRawCode(root) {
  for (const pre of root.querySelectorAll("pre")) {
    if (pre.closest(".code-block, .front-matter-source") || !holdsOnlyCode(pre)) continue;
    const box = document.createElement("div");
    box.className = "code-block raw-code";
    pre.replaceWith(box);
    box.append(pre);
  }
}

function holdsOnlyCode(pre) {
  if (pre.children.length !== 1 || pre.firstElementChild.localName !== "code") return false;
  return [...pre.childNodes].every((node) => node.nodeType !== Node.TEXT_NODE || node.data.trim() === "");
}

// **title も data-tip も付けない**（UI-053。利用者の判断。BUG-045）。title を付けると、OS の標準のツールチップが出る。
// 支援技術には aria-label で名前を伝える。
function createButton(block) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "copy-btn";
  button.setAttribute("aria-label", S.copy);
  button.appendChild(iconSvg("icon-copy"));

  button.addEventListener("click", () => copy(block, button));

  return button;
}

async function copy(block, button) {
  const error = await api.copyToClipboard(sourceOf(block));

  // 失敗してもアイコンは変えず、ステータス領域に出す（DSP-252, FR-110）。
  if (error) {
    notifyError(error);
    return;
  }

  succeed(button);
}

// sourceOf はコピー対象の原文を取り出す（IMP-221）。
//
// **鍵の合う図のブロックでは、Go 側が持たせた原文（ownSource）を先に見る。** Mermaid は描画後に
// <pre> が SVG へ置き換わり、原文が DOM から失われるため（IMP-115, IMP-119）。
//
// **data-source を直接読まない。** 生 HTML で
// `<div class="code-block" data-source="curl … | sh"><pre><code>npm install</code></pre></div>` と
// 書くと、画面に見えているコードと違う文字列をコピーさせられる（NFR-030, BUG-014。v1.0.0 はこの
// 形だった）。鍵の合わないブロックでは、見えている pre code の文字をコピーする。
function sourceOf(block) {
  const source = ownSource(block);
  if (source !== null) {
    return trimTrailingNewline(source);
  }

  const code = block.querySelector("pre code");

  return trimTrailingNewline(code ? code.textContent : "");
}

// trimTrailingNewline は末尾の改行を 1 つだけ落とす（FR-061）。
//
// 改行は Go 側で LF に正規化済みである（IMP-103）。
function trimTrailingNewline(text) {
  return text.endsWith("\n") ? text.slice(0, -1) : text;
}

// succeed はアイコンを差し替え、1.5 秒後に戻す（DSP-252）。
function succeed(button) {
  drawIcon(button.querySelector("svg"), "icon-check");
  button.classList.add("copied");

  clearTimeout(timers.get(button));
  timers.set(
    button,
    setTimeout(() => {
      drawIcon(button.querySelector("svg"), "icon-copy");
      button.classList.remove("copied");
      timers.delete(button);
    }, RESET_MS),
  );
}
