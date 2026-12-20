// commentbubble.js — コメントの吹き出しと入力欄の組み立て・置き場所（IMP-280, UI-059, DSP-133。4.169.0）。
//
// 器（#commentbubble）は 1 つだけで、読む・書くのどちらにも使う。**状態を持たない**——何を出しているかと、押されたときの処理は
// comments.js が持つ。自前のモジュールは strings.js と util.js だけを import する（IMP-200）。
//
// **コメントの文と控えた文字は、必ず textContent で入れる**（FR-160, IMP-220, NFR-030）。どちらも文書の書き手が決められる文字列で
// ある。改行は CSS（white-space: pre-wrap）で出す。

import { S } from "./strings.js";
import { $ } from "./util.js";

const MARGIN = 8; // 見えている範囲の上下から空ける幅（DSP-133）
const INPUT_RATIO = 0.4; // 入力欄の高さの上限は、本文ペインの高さの 40 %（DSP-133）

// fillReading は読む吹き出しの中身を組み立てる。items: [{ line, quote, more, text, lost }]（ファイルに書かれた順）。more は、行の頭の
// 文字だけを控えたもの。handlers: { onEdit(i), onDelete(i), onAdd() }（i は items の何番目か）。
export function fillReading(root, items, handlers) {
  const parts = items.map((item, i) => {
    const part = box("comment-item");
    part.append(...headOf(item));
    if (item.lost) part.append(words("div", "comment-lost", S.commentLost));
    part.append(words("div", "comment-text", item.text));
    const actions = box("comment-actions");
    actions.append(
      button("comment-action comment-edit", S.commentEdit, () => handlers.onEdit(i)),
      button("comment-action comment-delete", S.commentDelete, () => handlers.onDelete(i)),
    );
    part.append(actions);
    return part;
  });
  const foot = box("comment-foot");
  foot.append(button("comment-action comment-add", S.commentAdd, () => handlers.onAdd()));

  root.classList.remove("is-input");
  root.setAttribute("aria-label", S.commentLine(items[0].line));
  root.replaceChildren(...parts, foot);
}

// enableActions は、読む吹き出しの中のボタンの押せる・押せないを合わせる（FR-161 の「書けないとき」と、前の操作が済むまでの間）。
// **押せなくする前に、フォーカスを器へ移す**（押せないボタンに残すと body へ落ちる）。
export function enableActions(root, on) {
  const { activeElement } = document;
  if (!on && root.contains(activeElement) && activeElement.matches(".comment-action")) root.focus({ preventScroll: true });
  for (const action of root.querySelectorAll(".comment-action")) action.disabled = !on;
}

// fillInput は入力欄の中身を組み立て、{ textarea, save } を返す。item は付ける相手 { line, quote, more } と、初めの文 text。
// **見出し（行番号と控えた文字）の形は、読む吹き出しと変えない**（DSP-133）。handlers: { onSave(), onCancel(), onInput(), onKey(event) }。
export function fillInput(root, item, handlers) {
  const textarea = document.createElement("textarea");
  textarea.className = "comment-input";
  textarea.rows = 3;
  textarea.spellcheck = false;
  textarea.placeholder = S.commentPlaceholder;
  textarea.setAttribute("aria-label", S.commentPlaceholder);
  textarea.value = item.text;
  textarea.addEventListener("input", () => {
    fitInput(textarea);
    handlers.onInput();
  });
  textarea.addEventListener("keydown", handlers.onKey);

  const save = button("edit-save", S.save, handlers.onSave);
  const actions = box("edit-actions");
  actions.append(button("edit-cancel", S.cancel, handlers.onCancel), save);

  root.classList.add("is-input");
  root.setAttribute("aria-label", S.commentLine(item.line));
  root.replaceChildren(...headOf(item), textarea, actions);
  return { textarea, save };
}

// fitInput は入力欄の高さを中身に合わせる（最小 3 行は CSS、上限は本文ペインの 40 %。超えたら中でスクロールする）。
export function fitInput(textarea) {
  textarea.style.setProperty("--comment-input-max", `${Math.round($("viewer").clientHeight * INPUT_RATIO)}px`);
  textarea.style.setProperty("--comment-input-height", "auto");
  textarea.style.setProperty("--comment-input-height", `${textarea.scrollHeight + 4}px`);
}

// placeBubble は吹き出しを、上端を top（#viewer の内容の座標）にそろえて置く。**見えている範囲の下にはみ出すなら上へずらす**
// （DSP-133）。左右は CSS が決める（ペインの左）。
export function placeBubble(root, top) {
  const viewer = $("viewer");
  const highest = viewer.scrollTop + MARGIN;
  const lowest = viewer.scrollTop + viewer.clientHeight - MARGIN - root.offsetHeight;
  root.style.setProperty("--bubble-top", `${Math.round(Math.max(highest, Math.min(top, lowest)))}px`);
}

// headOf は付けた相手（行番号と、あれば控えた文字）の要素を作る。1 行に省略するので、控えた文字の全文を title に入れる（IMP-247）。
function headOf({ line, quote, more }) {
  const parts = [words("div", "comment-line", S.commentLine(line))];
  if (quote) {
    const element = words("div", "comment-quote", S.commentQuote(quote, more));
    element.title = quote;
    parts.push(element);
  }
  return parts;
}

function box(className) {
  const element = document.createElement("div");
  element.className = className;
  return element;
}

function words(tag, className, text) {
  const element = document.createElement(tag);
  element.className = className;
  element.textContent = text;
  return element;
}

function button(className, label, onClick) {
  const element = words("button", className, label);
  element.type = "button";
  element.addEventListener("click", onClick);
  return element;
}
