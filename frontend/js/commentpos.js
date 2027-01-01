// commentpos.js — コメントの控えた文字と、本文の行の対応（IMP-281。FR-160, FR-161, MD-093。4.169.0）。
//
// 本文の見えている文字を 1 本につないだ索引を作り（buildIndex）、控えた文字のある所を探す（locateAll）・選んだ範囲や行から控えを
// 作る（anchorFromRange / anchorFromLine）。**コメントの読み書きは Go が行う**（IMP-139）。ここは位置だけを扱う。
//
// 索引（buildIndex）は commentindex.js が作る。**空白とみなすのは MD-093 の 5 つだけ**とし、正規表現の \s と trim() を使わない（Go の
// 数え方と食い違う）。**字は符号位置で数える。**
//
// **自前のモジュールのうち commentindex.js だけを import する**（描画スモークが直接読む。BR-054, UT-836）。

import { BREAK, countBefore, offsetIn, segAt, SPACES } from "./commentindex.js";

export { buildIndex } from "./commentindex.js"; // 呼び出し側の入口は、このモジュールのまま

const MAX_QUOTE = 200; // 選んだ文字の控えの上限（FR-161）
const MAX_CONTEXT = 40; // 前後の文字の、それぞれの上限
const LINE_QUOTE = { first: 24, step: 6, max: 60 }; // 行の頭の文字の控え（FR-161）
const RETRY_LINE = 12; // 行の頭の文字が見つからないときに、探し直す長さ
const MAX_CANDIDATES = 5000; // 1 つのコメントで調べる候補の上限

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

const lineAt = (index, at) => segAt(index, at).line;

// rangeOf は text の at から length 文字を、本文の Range にする。**図を見せている間の、図のコードの文字なら null**（塗る所が無い。FR-160）。
// GitHub view の間だけ数式で出している文字（box がある）にかかる端は、数式の全体に広げる。
function rangeOf(index, at, length) {
  const range = document.createRange();
  const head = segAt(index, at);
  const tail = segAt(index, at + length - 1);
  if (!(head.node ?? head.box) || !(tail.node ?? tail.box)) return null;
  if (head.node) range.setStart(head.node, offsetIn(head, at - head.at));
  else range.setStart(head.box, 0);
  if (tail.node) range.setEnd(tail.node, offsetIn(tail, at + length - 1 - tail.at) + 1);
  else range.setEnd(tail.box, tail.box.childNodes.length);
  return range;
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
  // 図を見せているコードは選べない。GitHub view の間だけ数式で出している文字は、数式の全体を 1 つとして選べる
  const segs = index.hasUnseen ? index.segs.filter((seg) => seg.node ?? seg.box) : index.segs;
  const endOf = ({ node, box }) => (node ? range.comparePoint(node, node.length) : range.comparePoint(box, box.childNodes.length));
  let lo = 0;
  let hi = segs.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (endOf(segs[mid]) < 0) lo = mid + 1;
    else hi = mid;
  }

  let start = -1;
  let stop = -1;
  for (let i = lo; i < segs.length; i += 1) {
    const seg = segs[i];
    if (range.comparePoint(seg.node ?? seg.box, 0) > 0) break;
    const from = seg.node === range.startContainer ? countBefore(seg, range.startOffset) : 0;
    const to = seg.node === range.endContainer ? countBefore(seg, range.endOffset) : Infinity;
    const head = seg.at + from;
    const tail = seg.at + Math.min(seg.length, to);

    if (start >= 0 && index.text.slice(stop, head).includes(BREAK)) {
      if (trimSpace(index.text.slice(start, stop)) !== "") break;
      start = -1;
    }
    if (head >= tail) continue;
    if (start < 0) start = head;
    stop = tail;
  }
  return start < 0 || stop <= start ? null : { start, stop };
}

// anchorFromLine は、行全体へのコメントの控え { line, kind: "line", quote } を作る（FR-161, IMP-281）。文字の無い行（画像・数式・
// 水平線）は { line, kind: "" }。頭から 24 字とし、同じ書き出しがほかにあれば 6 字ずつ、最大 60 字まで延ばす。
//
// **図を見せているブロックの行なら、図全体へのコメント**——コードの最初の空でない行と、その頭の文字にする（すべて空なら、器の行）。
export function anchorFromLine(index, pressed) {
  const line = firstCodeLine(index, pressed);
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

function firstCodeLine(index, line) {
  const count = index.drawn.get(line) ?? 0;
  for (let i = 0; i < count; i += 1) if (index.first.has(line + i)) return line + i;
  return line;
}
