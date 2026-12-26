// commentbubble.js — コメントの吹き出しと入力欄の組み立て・置き場所（IMP-280, IMP-282, UI-059, DSP-133, DSP-134。4.169.0）。
//
// 器（#commentbubble）は 1 つだけで、読む・書くのどちらにも使う。**状態を持たない**——何を出しているかと、押されたときの処理は
// commentview.js と commentedit.js が持つ。自前のモジュールは strings.js・util.js・commentstate.js だけを import する（IMP-200）。
//
// **コメントの文と控えた文字は、必ず textContent で入れる**（FR-160, IMP-220, NFR-030）。どちらも文書の書き手が決められる文字列で
// ある。改行は CSS（white-space: pre-wrap）で出す。

import { COLORS, colorName, toneOf } from "./commentstate.js";
import { S } from "./strings.js";
import { $, iconSvg } from "./util.js";

const MARGIN = 8; // 見えている範囲の上下から空ける幅（DSP-133）
const INPUT_RATIO = 0.4; // 入力欄の高さの上限は、本文ペインの高さの 40 %（DSP-133）
const WRITES = "[data-writes]"; // 書き込むボタン（書けない文書と、前の操作が済むまでの間は押せない）

// fillReading は読む吹き出しの中身を組み立てる。items: [{ item, line, quote, more, text, color, done, lost }]（ファイルに書かれた順）。
// item は一覧の番号、more は、行の頭の文字だけを控えたもの。onAction(role, item, event) は、ボタンを押したとき。role は color（色の
// 名前）・line・quote・done（Done と Reopen）・edit・delete。onAdd() は Add comment。
export function fillReading(root, items, { onAction, onAdd }) {
  const parts = items.map((data) => {
    const part = box("comment-item");
    part.dataset.color = toneOf([data]);
    part.classList.toggle("is-done", data.done);
    // 役と番号を持つボタン。押したボタンを組み立て直した後にも見つけられる（buttonOf）
    const act = (role, className, label) => {
      const element = button(className, label, (event) => onAction(role, data.item, event));
      Object.assign(element.dataset, { role, item: data.item });
      return element;
    };
    const write = (role, label) => writes(act(role, `comment-action comment-${role}`, label));

    const name = writes(act("color", "comment-name", data.done ? S.commentDoneOf(colorName(data.color)) : colorName(data.color)));
    name.setAttribute("aria-haspopup", "menu");
    name.setAttribute("aria-expanded", "false");
    name.prepend(swatchOf(part.dataset.color));
    name.append(iconSvg("icon-chevron-down"));

    const where = box("comment-where");
    where.append(act("line", "comment-line", S.commentLine(data.line)));
    if (data.quote) where.append(quoted(act("quote", "comment-quote", ""), data));

    part.append(name, where);
    if (data.lost) part.append(words("div", "comment-lost", S.commentLost));
    part.append(words("div", "comment-text", data.text));
    const actions = box("comment-actions");
    actions.append(write("done", data.done ? S.commentReopen : S.commentDone), write("edit", S.commentEdit), write("delete", S.commentDelete));
    part.append(actions);
    return part;
  });
  const foot = box("comment-foot");
  foot.append(writes(button("comment-action comment-add", S.commentAdd, onAdd)));

  root.classList.remove("is-input");
  delete root.dataset.color;
  root.setAttribute("aria-label", S.commentLine(items[0].line));
  root.replaceChildren(...parts, foot);
}

// buttonOf は、読む吹き出しの中の、一覧の item 番目の role のボタンを返す。無いか、押せなければ null。
export function buttonOf(root, { role, item }) {
  return root.querySelector(`[data-role="${role}"][data-item="${item}"]:not(:disabled)`);
}

// enableActions は、読む吹き出しの中の書き込むボタンの押せる・押せないを合わせる（FR-161 の「書けないとき」と、前の操作が済むまでの
// 間）。**押せなくする前に、フォーカスを器へ移す**（押せないボタンに残すと body へ落ちる）。
export function enableActions(root, on) {
  const { activeElement } = document;
  if (!on && root.contains(activeElement) && activeElement.matches(WRITES)) root.focus({ preventScroll: true });
  for (const action of root.querySelectorAll(WRITES)) action.disabled = !on;
}

// fillInput は入力欄の中身を組み立て、{ textarea, save } を返す。item は付ける相手 { line, quote, more } と、初めの文 text と色 color。
// **見出し（行番号と控えた文字）の形は、読む吹き出しと変えない**（DSP-133。押せないことだけが違う）。handlers: { onSave(), onCancel(),
// onInput(), onKey(event), onColor(color) }。onColor は、選んでよければ true を返す（確定の応答を待つ間は偽）。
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

  const where = box("comment-where");
  where.append(words("div", "comment-line", S.commentLine(item.line)));
  if (item.quote) where.append(quoted(words("div", "comment-quote", ""), item));

  root.classList.add("is-input");
  root.setAttribute("aria-label", S.commentLine(item.line));
  root.replaceChildren(where, colorChoice(root, item.color, handlers.onColor), textarea, actions);
  return { textarea, save };
}

// colorChoice は 4 色の●と、選んでいる色の名前の行を作る（UI-059, IMP-282）。role="radiogroup" で、← / → で移ると同時に選び、選んだ
// ものだけが Tab の相手になる。root の data-color（控えた文字の左の線の色。DSP-133）も合わせる。
function colorChoice(root, first, onColor) {
  const row = box("comment-colors");
  row.setAttribute("role", "radiogroup");
  row.setAttribute("aria-label", S.commentColorLabel);
  // **押しても、書いている文からフォーカスを移さない**（色を選んだ後、そのまま続きを書ける）
  row.addEventListener("mousedown", (event) => event.preventDefault());

  const name = words("span", "comment-color-name", "");
  const show = (chosen) => {
    root.dataset.color = toneOf([{ color: chosen, done: false }]);
    name.textContent = colorName(chosen);
    radios.forEach((radio, i) => {
      radio.setAttribute("aria-checked", String(COLORS[i] === chosen));
      radio.tabIndex = COLORS[i] === chosen ? 0 : -1;
    });
  };
  const choose = (color) => {
    if (onColor(color)) show(color);
  };
  const radios = COLORS.map((color) => {
    const radio = button("comment-color", "", () => choose(color));
    radio.setAttribute("role", "radio");
    radio.setAttribute("aria-label", colorName(color));
    radio.append(swatchOf(toneOf([{ color, done: false }])));
    return radio;
  });
  row.addEventListener("keydown", (event) => {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key];
    const at = radios.indexOf(document.activeElement);
    if (!step || at < 0 || event.altKey || event.ctrlKey || event.metaKey) return;
    event.preventDefault();
    const next = (at + step + radios.length) % radios.length;
    radios[next].focus({ preventScroll: true });
    choose(COLORS[next]);
  });

  row.append(...radios, name);
  show(first);
  return row;
}

// swatchOf は色の●（飾り）を作る。tone は見た目の名前（red / yellow / blue / green / done）。大きさは置く所の CSS が決める。
export function swatchOf(tone) {
  const element = document.createElement("span");
  element.className = "comment-swatch";
  element.dataset.color = tone;
  element.setAttribute("aria-hidden", "true");
  return element;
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

// quoted は element に控えた文字を入れる。1 行に省略するので、全文を title に入れる（IMP-247）。
function quoted(element, { quote, more }) {
  element.textContent = S.commentQuote(quote, more);
  element.title = quote;
  return element;
}

// writes は、書き込むボタンの印を付ける。
function writes(element) {
  element.dataset.writes = "";
  return element;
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
