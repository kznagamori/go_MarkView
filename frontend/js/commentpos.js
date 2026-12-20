// commentpos.js — コメントの控えた文字と、本文の行の対応（IMP-281。FR-160, FR-161, MD-093。4.169.0）。
//
// 本文の見えている文字を 1 本につないだ索引を作り（buildIndex）、控えた文字のある所を探す（locateAll）・選んだ範囲や行から控えを
// 作る（anchorFromRange / anchorFromLine）。**コメントの読み書きは Go が行う**（IMP-139）。ここは位置だけを扱う。
//
// **空白とみなすのは MD-093 の 5 つだけ**（半角空白・タブ・改行・復帰・改ページ）とし、正規表現の \s と trim() を使わない——全角の
// 空白と NBSP も空白とみなし、Go の数え方と食い違う。**字は符号位置で数える。**
//
// **自前のモジュールのうち refs.js・util.js だけを import する**（描画スモークが直接読む。BR-054, UT-836）。

import { isOwnRef, lineOf, ownFrontMatter } from "./refs.js";

// BREAK はまとまりの境目に入れる区切り。**HTML の文字には決して現れない**（U+0000 は HTML の解析が取り除く）ので、境目をまたいで
// 見つかることがない。控えた文字に入っていれば（手で書かれたファイル）、見つからないものとして扱う
const BREAK = "\u0000";

const SPACES = /[ \t\n\r\f]+/g;
const NEEDS_SQUEEZE = /[\t\n\r\f]| {2}/;

// 索引に入れない要素（IMP-281）。検索の走査から外すもの（search.js の EXCLUDED。[hidden] を除く）と、控えられる文字を持たないもの
// （数式・読み込めなかった画像の代替テキスト）と、行の目印を持たない TOML の本文（front-matter-body）。図は、種類を鍵で照合する
const SKIP_TAGS = new Set(["svg", "script", "style", "textarea"]);
const SKIP_CLASSES = new RegExp(`(^| )(${[
  "katex", "math-inline", "math-block", "img-broken", "front-matter-body",
  "no-diagrams", "edit-actions", "heading-anchor", "sort-btn", "media-actions", "copy-btn",
  "plantuml-error", "mermaid-error", "wavedrom-error", "front-matter-error", "front-matter-alias",
].join("|")})( |$)`);
const HOLDERS = /(^| )(code-block|front-matter)( |$)/;
const DIAGRAMS = ["mermaid", "plantuml", "wavedrom"];

const MAX_QUOTE = 200; // 選んだ文字の控えの上限（FR-161）
const MAX_CONTEXT = 40; // 前後の文字の、それぞれの上限
const LINE_QUOTE = { first: 24, step: 6, max: 60 }; // 行の頭の文字の控え（FR-161）
const RETRY_LINE = 12; // 行の頭の文字が見つからないときに、探し直す長さ
const MAX_CANDIDATES = 5000; // 1 つのコメントで調べる候補の上限

// buildIndex は root（#markdown）の見えている文字をつないだ索引を作る（IMP-281 の「文字の並べ方」）。
//
//   text      つないだ文字。続く空白は半角空白 1 つに詰め、まとまりの境目に BREAK を入れる
//   segs      文字のノードごとの { at, node, spaced, line, unit }。at は text の中の始まり、spaced は直前が空白か境目だったか
//   heads     まとまりの頭（コードブロックと原文では、各行の頭）の位置。字下げは数えない
//   first     行 → その行の最初の文字の位置
//   lastLine  目印のある最後の行
//
// まとまり（unit）は、行の目印を持つ要素 1 つ（段落・見出し・リストの項目・表の 1 行・1 つのコードブロック）。**生 HTML のブロックは、
// 直前の span.line-mark の行を持つ 1 つのまとまり**で、次の目印の手前まで続く（書き手の要素には目印が付いていない）。
export function buildIndex(root) {
  const index = { text: "", segs: [], heads: new Set(), first: new Map(), lastLine: 1 };
  const parts = [];
  const unseen = hiddenFrontMatter(root);
  let length = 0; // つないだ文字の長さ
  let spaced = true; // 直前が空白か境目か
  let last = null; // 直前の文字のまとまり
  let atHead = false; // まとまりか行の、最初の文字を待っている
  let raw = null; // 生 HTML のブロックのまとまり { line, within }

  const addText = (node, unit, line) => {
    const starts = unit !== last;
    const before = starts || spaced;
    const text = squeeze(node.data, before);
    if (text === "") return;

    if (starts) {
      if (length > 0) {
        parts.push(BREAK);
        length += 1;
      }
      atHead = true;
    }
    index.segs.push({ at: length, node, spaced: before, line, unit });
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
        if (owner) addText(child, owner, owner.line);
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
        visit(child, unit);
      }
    }
  };

  // visitMarked は、自分の目印を持つ要素の中を読む。コードブロックと Front Matter の原文は、span.line を 1 行ずつ数える（IMP-267 と
  // 同じ）。**行が変わってもまとまりは変えない**（何行かをまたいで探せる）。Front Matter を表で見せているときは、原文の行が無く、
  // 表の行（tr の目印）がまとまりになる。
  const visitMarked = (element, unit) => {
    const rows = HOLDERS.test(element.className) ? [...element.querySelectorAll("pre span.line")].filter((row) => !unseen || !unseen.contains(row)) : [];
    if (rows.length === 0) {
      visit(element, unit);
      return;
    }

    unit.rows = true;
    index.lastLine = Math.max(index.lastLine, unit.line + rows.length - 1);
    rows.forEach((row, i) => {
      atHead = true;
      const walker = document.createTreeWalker(row, NodeFilter.SHOW_TEXT);
      for (let node = walker.nextNode(); node; node = walker.nextNode()) addText(node, unit, unit.line + i);
    });
  };

  visit(root, null);
  index.text = parts.join("");
  return index;
}

function isSkipped(element) {
  if (SKIP_TAGS.has(element.localName)) return true;
  const name = element.className;
  if (name === "" || typeof name !== "string") return false;
  if (SKIP_CLASSES.test(name)) return true;
  return element.classList.contains("code-block") && DIAGRAMS.some((kind) => isOwnRef(element, kind));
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

const trimSpace = (text) => text.replace(/^ | $/g, ""); // 詰めた後の文字にだけ使う

// memo は、最後につないだ文字 text の中で探した結果（控え → find の結果。locateAll だけが使う）。検索の印や図の描き直しでは、文字の
// ノードが替わるだけで、つないだ文字は変わらない。コメントを 1 つ付けたときも、ほかの控えは同じである。**探すのは新しい控えだけにし、
// 範囲は毎回取り直す**（1 MB の文書で 400 個を探し直すと、L1 で約 70 ms かかる）
let memo = { text: null, found: new Map() };

function findOnce(index, comment) {
  const { line, kind, before = "", quote = "", after = "" } = comment;
  const key = [line, kind, before, quote, after].join(BREAK);
  if (!memo.found.has(key)) memo.found.set(key, find(index, comment));
  return memo.found.get(key);
}

// locateAll は、一覧の 1 つずつについて { line, range, lost } を求める（IMP-281 の「探し方」。FR-160）。range は選んだ文字のものだけ。
// lastLine は文書の最後の行（省けば、目印のある最後の行）。書いてある行番号がこれを超えていれば、これにする。
export function locateAll(index, comments, lastLine = index.lastLine) {
  if (memo.text !== index.text) memo = { text: index.text, found: new Map() };
  return comments.map((comment) => {
    const found = findOnce(index, comment);
    if (!found) return { line: Math.min(comment.line, lastLine), range: null, lost: comment.kind !== "" };
    return { line: lineAt(index, found.at), range: comment.kind === "text" ? rangeOf(index, found.at, found.length) : null, lost: false };
  });
}

// rangeOfAnchor は、作った控え 1 つの範囲を、いまの索引で求め直す（付けている途中に、文字のノードが替わったとき）。無ければ null。
export function rangeOfAnchor(index, anchor) {
  const found = anchor.kind === "text" ? find(index, anchor) : null;
  return found ? rangeOf(index, found.at, found.length) : null;
}

// find は控えた文字のある所 { at, length } を返す。行番号だけのもの（kind が空）と、見つからないものは null。
//
// **控えた文字の続く空白も、詰めてから探す**（MD-093 の「文字の書き方」の 2）。MarkView が書くものは詰めてあるが、手で書いたものは
// そうとは限らない。
function find(index, comment) {
  const { kind, line } = comment;
  const [before, quote, after] = [comment.before, comment.quote, comment.after].map((text) => (text ?? "").replace(SPACES, " "));
  if (kind === "" || quote === "" || (before + quote + after).includes(BREAK)) return null;

  if (kind === "line") {
    let at = nearest(index, quote, line, true);
    if (at < 0) at = nearest(index, trimSpace([...quote].slice(0, RETRY_LINE).join("")), line, true);
    return at < 0 ? null : { at, length: quote.length };
  }

  const at = before === "" && after === "" ? -1 : nearest(index, before + quote + after, line, false);
  if (at >= 0) return { at: at + before.length, length: quote.length };
  const alone = nearest(index, quote, line, false);
  return alone < 0 ? null : { at: alone, length: quote.length };
}

// nearest は needle のある所のうち、行 line に最も近いものの位置を返す（同じ近さなら前の方）。無ければ -1。headOnly なら、まとまりの
// 頭にあるものだけを候補にする。
function nearest(index, needle, line, headOnly) {
  let best = -1;
  let distance = Infinity;
  let at = index.text.indexOf(needle);
  for (let n = 0; at >= 0 && n < MAX_CANDIDATES && distance > 0; n += 1, at = index.text.indexOf(needle, at + 1)) {
    if (headOnly && !index.heads.has(at)) continue;
    const off = Math.abs(lineAt(index, at) - line);
    if (off < distance) [best, distance] = [at, off];
  }
  return best;
}

// isRepeated は needle が 2 度以上出るか。headOnly なら、まとまりの頭にあるものだけを数える。
function isRepeated(index, needle, headOnly) {
  let count = 0;
  for (let at = index.text.indexOf(needle); at >= 0; at = index.text.indexOf(needle, at + 1)) {
    if (!headOnly || index.heads.has(at)) count += 1;
    if (count > 1) return true;
  }
  return false;
}

// segAt は text の位置 at を含む（境目なら、その前の）文字のノードを返す。
function segAt(index, at) {
  let lo = 0;
  let hi = index.segs.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (index.segs[mid].at <= at) lo = mid + 1;
    else hi = mid;
  }
  return index.segs[lo - 1];
}

const lineAt = (index, at) => segAt(index, at).line;

// rangeOf は text の at から length 文字を、本文の Range にする。
function rangeOf(index, at, length) {
  const range = document.createRange();
  const head = segAt(index, at);
  const tail = segAt(index, at + length - 1);
  range.setStart(head.node, offsetIn(head, at - head.at));
  range.setEnd(tail.node, offsetIn(tail, at + length - 1 - tail.at) + 1);
  return range;
}

// offsetIn は、詰めた文字の n 番目が、ノードの文字の何番目かを返す。詰めていないノードは、頭の空白の分だけずれる。
function offsetIn({ node, spaced }, n) {
  const { data } = node;
  if (!NEEDS_SQUEEZE.test(data)) return n + (spaced && data[0] === " " ? 1 : 0);
  return walk(data, spaced, (count) => count === n);
}

// countBefore は、ノードの offset より前にある、詰めた文字の数を返す（offsetIn の逆）。
function countBefore({ node, spaced }, offset) {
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

// anchorFromRange は、選んだ範囲の控え { line, kind: "text", before, quote, after, range } を作る（FR-161, IMP-281）。控えられる文字が
// 無ければ null。**選択の始まりのあるまとまりの中だけ**に詰め、先頭から 200 字で切る。range は、実際に控えた文字の範囲。
//
// 文書の中で 1 度しか出なければ前後を付けない。何度も出るなら、**前と後を 1 字ずつ一緒に足してから**、1 度になったかを確かめる
// （まとまりの端か 40 字に届いた側は、そこで止める）。片側ずつ足すと別の控えになり、ファイルに書かれる内容が決まらない。
export function anchorFromRange(index, range) {
  const span = spanOf(index, range);
  if (!span) return null;

  const { text } = index;
  let { start, stop } = span;
  if (text[start] === " ") start += 1;
  const chars = [...text.slice(start, stop)].slice(0, MAX_QUOTE);
  const quote = trimSpace(chars.join(""));
  if (quote === "") return null;
  stop = start + quote.length;

  const head = text.lastIndexOf(BREAK, start) + 1; // まとまりの始まり
  const end = text.indexOf(BREAK, stop);
  const front = [...text.slice(Math.max(head, start - MAX_CONTEXT * 2), start)];
  const back = [...text.slice(stop, Math.min(end < 0 ? text.length : end, stop + MAX_CONTEXT * 2))];
  let before = "";
  let after = "";
  for (let n = 1; n <= MAX_CONTEXT && n <= Math.max(front.length, back.length); n += 1) {
    if (!isRepeated(index, before + quote + after, false)) break;
    before = front.slice(Math.max(0, front.length - n)).join("");
    after = back.slice(0, n).join("");
  }
  return { line: lineAt(index, start), kind: "text", before, quote, after, range: rangeOf(index, start, quote.length) };
}

// spanOf は、選んだ範囲のうち、最初のまとまりに入っている分の { start, stop }（text の位置）を返す。空白のほかに文字が無いまとまりは
// 飛ばす。1 つも無ければ null。**文字のノードは文書の順に並んでいるので、二分探索で求める**（全件を比べると大きな文書で止まる）。
function spanOf(index, range) {
  const { segs } = index;
  let lo = 0;
  let hi = segs.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (range.comparePoint(segs[mid].node, segs[mid].node.length) < 0) lo = mid + 1;
    else hi = mid;
  }

  let start = -1;
  let stop = -1;
  for (let i = lo; i < segs.length; i += 1) {
    const seg = segs[i];
    if (range.comparePoint(seg.node, 0) > 0) break;
    const limit = i + 1 < segs.length ? segs[i + 1].at : index.text.length;
    const from = seg.node === range.startContainer ? countBefore(seg, range.startOffset) : 0;
    const to = seg.node === range.endContainer ? countBefore(seg, range.endOffset) : Infinity;
    const head = seg.at + from;
    const tail = Math.min(limit, seg.at + to);

    if (start >= 0 && index.text.slice(stop, head).includes(BREAK)) {
      if (trimSpace(index.text.slice(start, stop)) !== "") break;
      start = -1;
    }
    if (head >= tail) continue;
    if (start < 0) start = head;
    stop = tail;
    if (index.text[stop - 1] === BREAK) stop -= 1;
  }
  return start < 0 || stop <= start ? null : { start, stop };
}

// anchorFromLine は、行全体へのコメントの控え { line, kind: "line", quote } を作る（FR-161, IMP-281）。文字の無い行（図・画像・数式・
// 水平線）は { line, kind: "" }。頭から 24 字とし、同じ書き出しがほかにあれば 6 字ずつ、最大 60 字まで延ばす。
export function anchorFromLine(index, line) {
  const at = index.first.get(line);
  if (at === undefined) return { line, kind: "" };

  let stop = index.text.indexOf(BREAK, at);
  if (stop < 0) stop = index.text.length;
  if (segAt(index, at).unit.rows) {
    const next = index.segs.find((seg) => seg.at > at && seg.line !== line);
    if (next) stop = Math.min(stop, next.at); // 原文の行は、その行の終わりまで
  }

  const chars = [...index.text.slice(at, stop)];
  const quoteOf = (size) => trimSpace(chars.slice(0, size).join("")); // **区別が付くかは、端の空白を除いた、控える文字そのもので見る**
  let size = LINE_QUOTE.first;
  while (size < LINE_QUOTE.max && size < chars.length && isRepeated(index, quoteOf(size), true)) size += LINE_QUOTE.step;
  const quote = quoteOf(size);
  return quote === "" ? { line, kind: "" } : { line, kind: "line", quote };
}
