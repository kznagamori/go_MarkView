// commentindex.js — コメントの位置を求めるための、本文の文字の索引（IMP-281 の「文字の並べ方」と「図のブロックの文字」。FR-160,
// MD-093。4.195.0 で commentpos.js から分けた。IMP-011）。
//
// 本文の見えている文字を 1 本につないだ索引を作り（buildIndex）、つないだ文字の位置と、本文の文字のノードの中の位置を対応させる。
//
// **空白とみなすのは MD-093 の 5 つだけ**（半角空白・タブ・改行・復帰・改ページ）とし、正規表現の \s と trim() を使わない——全角の
// 空白と NBSP も空白とみなし、Go の数え方と食い違う。
//
// **自前のモジュールのうち refs.js だけを import する**（IMP-200。描画スモークが commentpos.js を通して読む。BR-054, UT-836）。

import { lineOf, ownFrontMatter, ownSource } from "./refs.js";

// BREAK はまとまりの境目に入れる区切り。**HTML の文字には決して現れない**（U+0000 は HTML の解析が取り除く）ので、境目をまたいで
// 見つかることがない。控えた文字に入っていれば（手で書かれたファイル）、見つからないものとして扱う
export const BREAK = "\u0000";

export const SPACES = /[ \t\n\r\f]+/g;
const NEEDS_SQUEEZE = /[\t\n\r\f]| {2}/;

// 索引に入れない要素（IMP-281）。検索の走査から外すもの（search.js の EXCLUDED。[hidden] を除く）と、控えられる文字を持たないもの
// （数式・読み込めなかった画像の代替テキスト）と、行の目印を持たない TOML の本文（front-matter-body）
const SKIP_TAGS = new Set(["svg", "script", "style", "textarea"]);
const SKIP_CLASSES = new RegExp(`(^| )(${[
  "katex", "math-inline", "math-block", "img-broken", "front-matter-body",
  "no-diagrams", "edit-actions", "heading-anchor", "sort-btn", "media-actions", "copy-btn",
  "plantuml-error", "mermaid-error", "wavedrom-error", "front-matter-error", "front-matter-alias",
].join("|")})( |$)`);
const HOLDERS = /(^| )(code-block|front-matter)( |$)/;
const DIAGRAM_SOURCE = ":scope > :is(.mermaid-source, .plantuml-source, .wavedrom-source)";

// buildIndex は root（#markdown）の見えている文字をつないだ索引を作る（IMP-281 の「文字の並べ方」）。
//
//   text      つないだ文字。続く空白は半角空白 1 つに詰め、まとまりの境目に BREAK を入れる
//   segs      文字のノードごとの { at, length, node, spaced, line, unit, box }。at は text の中の始まり、spaced は直前が空白か境目だったか。
//             **図を見せている間の、図のコードの行は、node が null**（画面に文字が無い。FR-160）。GitHub view の間だけ数式で出して
//             いる文字（Front Matter の値。IMP-269）も null で、box がその数式の要素
//   heads     まとまりの頭（コードブロックと原文では、各行の頭）の位置。字下げは数えない
//   first     行 → その行の最初の文字の位置
//   drawn     図を見せているブロックの行（中身の 1 行目） → そのコードの行数
//   hasUnseen node が null のものがある
//   lastLine  目印のある最後の行
//
// まとまり（unit）は、行の目印を持つ要素 1 つ（段落・見出し・リストの項目・表の 1 行・1 つのコードブロック）。**生 HTML のブロックは、
// 直前の span.line-mark の行を持つ 1 つのまとまり**で、次の目印の手前まで続く（書き手の要素には目印が付いていない）。
export function buildIndex(root) {
  const index = { text: "", segs: [], heads: new Set(), first: new Map(), drawn: new Map(), hasUnseen: false, lastLine: 1 };
  const parts = [];
  const unseen = hiddenFrontMatter(root);
  let length = 0; // つないだ文字の長さ
  let spaced = true; // 直前が空白か境目か
  let last = null; // 直前の文字のまとまり
  let atHead = false; // まとまりか行の、最初の文字を待っている
  let raw = null; // 生 HTML のブロックのまとまり { line, within }

  const addText = (data, node, unit, line, box = null) => {
    const starts = unit !== last;
    const before = starts || spaced;
    const text = squeeze(data, before);
    if (text === "") return;

    if (starts) {
      if (length > 0) {
        parts.push(BREAK);
        length += 1;
      }
      atHead = true;
    }
    index.segs.push({ at: length, length: text.length, node, spaced: before, line, unit, box });
    if (atHead && text !== " ") {
      const head = length + (text[0] === " " ? 1 : 0);
      index.heads.add(head);
      if (!index.first.has(line)) index.first.set(line, head);
      atHead = false;
    }
    parts.push(text);
    length += text.length;
    spaced = text.endsWith(" ");
    last = unit;
  };

  // unit は、いちばん内側の、自分の目印を持つ要素のまとまり（無ければ null）
  const visit = (parent, unit) => {
    // 1 MB の文書で 10 万のノードを通るので、childNodes の並びと classList を使わない（どちらも 1 つごとに重い。NFR-012）
    for (let child = parent.firstChild; child; child = child.nextSibling) {
      if (child.nodeType === Node.TEXT_NODE) {
        const owner = raw && raw.within === unit ? raw : unit;
        if (owner) addText(child.data, child, owner, owner.line);
        continue;
      }
      if (child.nodeType !== Node.ELEMENT_NODE || child === unseen) continue;

      const line = lineOf(child);
      if (line > index.lastLine) index.lastLine = line;
      if (child.className === "line-mark") {
        if (line > 0) raw = { line, within: unit };
      } else if (line > 0) {
        raw = null;
        if (!isSkipped(child)) visitMarked(child, { line });
        raw = null; // 目印を持つ要素を出たら、その中の生 HTML の続きとはみなさない
      } else if (!isSkipped(child)) {
        // 生 HTML の <pre lang> から作った図（行の目印が無い。IMP-115）は、普通のコードと同じく、まわりの生 HTML のまとまりに入れる
        const source = sourceOf(child);
        const owner = raw && raw.within === unit ? raw : unit;
        if (source === null) visit(child, unit);
        else if (owner) visitDiagram(child, source, owner, false);
      } else if (unit) {
        // 書かれたとおりの文字で入れる——既定の表示で付けたコメントが、GitHub view でも見つかる（逆も）
        const written = child.getAttribute("data-as-math");
        if (written !== null) {
          index.hasUnseen = true;
          addText(written, null, unit, unit.line, child);
        }
      }
    }
  };

  // visitMarked は、自分の目印を持つ要素の中を読む。コードブロックと Front Matter の原文は、span.line を 1 行ずつ数える（IMP-267 と
  // 同じ）。**行が変わってもまとまりは変えない**（何行かをまたいで探せる）。Front Matter を表で見せているときは、原文の行が無く、
  // 表の行（tr の目印）がまとまりになる。
  const visitMarked = (element, unit) => {
    const source = sourceOf(element);
    if (source !== null) {
      visitDiagram(element, source, unit, true);
      return;
    }

    const rows = HOLDERS.test(element.className) ? [...element.querySelectorAll("pre span.line")].filter((row) => !unseen || !unseen.contains(row)) : [];
    if (rows.length === 0) {
      visit(element, unit);
      return;
    }

    unit.rows = true;
    index.lastLine = Math.max(index.lastLine, unit.line + rows.length - 1);
    rows.forEach((row, i) => {
      atHead = true;
      addRow(row, unit, unit.line + i);
    });
  };

  const addRow = (row, unit, line) => {
    const walker = document.createTreeWalker(row, NodeFilter.SHOW_TEXT);
    for (let node = walker.nextNode(); node; node = walker.nextNode()) addText(node.data, node, unit, line);
  };

  // visitDiagram は図のブロックの、コードの行を読む。**描く前・描いた後・描けなかったとき・GitHub view・コードの表示のどれでも、同じ行を
  // 同じ文字で入れる**——描いたかで変えると、同じコメントが見つかったり見つからなかったりする。原文が出ていれば、その文字のノードを
  // 指し、図を見せていれば、文字だけを入れる。numbered は、器が行の目印を持つか（持たなければ、行もまとまりも器の外のもの）。
  const visitDiagram = (block, source, unit, numbered) => {
    const pre = block.querySelector(DIAGRAM_SOURCE);
    const shown = pre ? pre.querySelectorAll("span.line") : [];
    const lines = source.match(/[^\n]*\n|[^\n]+$/g) || [];
    index.hasUnseen ||= !pre;
    if (numbered) {
      unit.rows = true;
      index.lastLine = Math.max(index.lastLine, unit.line + lines.length - 1);
      if (!pre) index.drawn.set(unit.line, lines.length);
    }
    lines.forEach((text, i) => {
      const line = numbered ? unit.line + i : unit.line;
      if (numbered) atHead = true;
      if (shown[i]) addRow(shown[i], unit, line);
      else addText(text, null, unit, line);
    });
  };

  visit(root, null);
  index.text = parts.join("");
  return index;
}

function isSkipped(element) {
  if (SKIP_TAGS.has(element.localName)) return true;
  const name = element.className;
  return name !== "" && typeof name === "string" && SKIP_CLASSES.test(name);
}

// sourceOf は、**鍵の合う**図のブロックのコード（data-source）を返す。図でなければ null。生 HTML で書いた偽の図は null になり、中に
// 書かれた文字だけを読む（data-source は画面のどこにも出ていない。NFR-030）。
function sourceOf(element) {
  const name = element.className;
  return typeof name === "string" && name.includes("code-block") ? ownSource(element) : null;
}

// hiddenFrontMatter は、Front Matter の表と原文のうち、索引に入れない側を返す（IMP-281）。**見せているほうだけを入れ、非表示の間は
// 表（読めなければ原文）を入れる**——両方を入れると同じ文字が 2 度出ることになり、どちらも外すと、同じ文字が本文の別の所に
// あるときに●がそちらへ付く。
function hiddenFrontMatter(root) {
  const box = ownFrontMatter(root);
  if (!box) return null;

  const table = box.querySelector(":scope > .front-matter-table");
  const source = box.querySelector(":scope > .front-matter-source");
  if (!table || !source) return null;
  const showsSource = box.hidden ? box.hasAttribute("data-error") : !source.hidden;
  return showsSource ? table : source;
}

// squeeze は続く空白を半角空白 1 つに詰める。spaced なら頭の空白を落とす（前の文字と合わせて 1 つにする）。
function squeeze(data, spaced) {
  const text = NEEDS_SQUEEZE.test(data) ? data.replace(SPACES, " ") : data;
  return spaced && text[0] === " " ? text.slice(1) : text;
}

// segAt は text の位置 at を含む（境目なら、その前の）segs の 1 つを返す。
export function segAt(index, at) {
  let lo = 0;
  let hi = index.segs.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (index.segs[mid].at <= at) lo = mid + 1;
    else hi = mid;
  }
  return index.segs[lo - 1];
}

// offsetIn は、詰めた文字の n 番目が、ノードの文字の何番目かを返す。詰めていないノードは、頭の空白の分だけずれる。
export function offsetIn({ node, spaced }, n) {
  const { data } = node;
  if (!NEEDS_SQUEEZE.test(data)) return n + (spaced && data[0] === " " ? 1 : 0);
  return walk(data, spaced, (count) => count === n);
}

// countBefore は、ノードの offset より前にある、詰めた文字の数を返す（offsetIn の逆）。
export function countBefore({ node, spaced }, offset) {
  let count = 0;
  walk(node.data, spaced, (n, i) => {
    if (i >= offset) return true;
    count = n + 1;
    return false;
  });
  return count;
}

// walk は data を squeeze と同じに詰めながら進み、残る文字ごとに stop(詰めた後の位置, 元の位置) を呼ぶ。真が返れば、その元の位置を返す。
function walk(data, spaced, stop) {
  let space = spaced;
  let n = 0;
  for (let i = 0; i < data.length; i += 1) {
    const isSpace = " \t\n\r\f".includes(data[i]);
    if (isSpace && space) continue;
    if (stop(n, i)) return i;
    space = isSpace;
    n += 1;
  }
  return data.length;
}
