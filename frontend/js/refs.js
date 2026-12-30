// refs.js — 目印の照合（IMP-260, IMP-120）。
//
// **目印（data-ref / data-link / data-link-github / data-math-github / data-tex-github / data-math-only-github / data-no-link-github /
// data-line）の鍵を読むのはこのモジュールだけにする**
// （IMP-260。data-line は 4.116.0、data-link-github は 4.163.0、data-math-github は 4.204.0、data-tex-github は 4.213.0、
// data-math-only-github は 4.219.0、data-no-link-github は 4.250.0）。
// サニタイズを通った後の HTML では、生 HTML で書いた属性と、GFM や図のブロックに
// Go 側が付けた属性を**形で区別できない**。区別できるのは、変換ごとに作る乱数の鍵
// （state.doc.refKey。IMP-102）が合うかどうかだけである。照合を 1 か所でも忘れると、
// 生 HTML の要素が編集・並べ替え・図の描画・コピーの対象になる（NFR-030, BUG-014）。
//
// **state.js 以外を import しない。** lazy.js / copy.js / media.js からも使うため、
// editmode.js などへ依存すると循環しうる（viewer.js → lazy.js → editmode.js → …）。

import { state } from "./state.js";

// REF_SHAPES は data-ref の鍵より後ろの形（IMP-120 の表）。番号は 0 起点の 10 進数だけを受け付ける
// （Go 側の ParseRef と同じ。`+3` や空を通さない）。
//
// code（フェンス付きのコードブロック。FR-145）と text（修飾できるブロック。FR-146, FR-147）は
// v1.2.0 で足した。text は編集モードの間の描画（Options.TextRefs）にだけ付く（IMP-120）。
// frontmatter（Front Matter の器。番号を持たない。IMP-125, FR-029）は 4.116.0 で、wavedrom（WaveDrom の図のブロック。
// FR-150, IMP-115）は 4.131.0 で足した。
//
// **図とコードブロックの番号の前の h は、生 HTML の <pre lang> から作ったブロック**（IMP-115, IMP-120。4.160.0。BUG-088）。
// 描画・コピー・図のボタンはフェンス付きと同じに扱い、**書き換え（FR-145）の入口は isEditableRef で h を除く**。
const REF_SHAPES = {
  task: /^task:[0-9]+$/,
  table: /^table:[0-9]+$/,
  cell: /^cell:[0-9]+:[0-9]+:[0-9]+$/,
  mermaid: /^mermaid:h?[0-9]+$/,
  plantuml: /^plantuml:h?[0-9]+$/,
  wavedrom: /^wavedrom:h?[0-9]+$/,
  code: /^code:h?[0-9]+$/,
  text: /^text:[0-9]+$/,
  frontmatter: /^frontmatter$/,
};

// LINE_SHAPE は data-line の鍵より後ろの形（IMP-129）。1 以上の行で、先頭に 0 を付けない（Go 側のサニタイズの
// lineRefPattern と同じ形。IMP-116）。
const LINE_SHAPE = /^[1-9][0-9]*$/;

// currentKey は表示中の文書の鍵を返す。文書が無い・鍵が空なら null。
//
// **空の鍵を「合う」と扱わない。** 空のまま接頭辞を作ると `:task:0` のような生 HTML が通る。
function currentKey() {
  const key = state.doc && state.doc.refKey;
  return typeof key === "string" && key !== "" ? key : null;
}

// keyedValue は element の属性 name が「<鍵>:」で始まれば、その後ろを返す。合わなければ null。
function keyedValue(element, name) {
  const key = currentKey();
  if (!key || !element || typeof element.getAttribute !== "function") return null;

  const value = element.getAttribute(name);
  const prefix = key + ":";
  if (typeof value !== "string" || !value.startsWith(prefix)) return null;

  return value.slice(prefix.length);
}

// isOwnRef は data-ref の鍵が state.doc.refKey と合い、種類が kind か
// （task / table / cell / mermaid / plantuml / wavedrom / code / text / frontmatter）を返す。
//
// **鍵と種類の両方が合い、番号の形が IMP-120 の表のとおりのときだけ真とする。** 種類を見ないと、
// セルの目印を持つ要素がチェックボックスとして扱われる（Go 側の Check も種類を拒む。UT-115）。
export function isOwnRef(element, kind) {
  const shape = Object.prototype.hasOwnProperty.call(REF_SHAPES, kind) ? REF_SHAPES[kind] : null;
  if (!shape) return false;

  const rest = keyedValue(element, "data-ref");
  return rest !== null && shape.test(rest);
}

// isEditableRef は、isOwnRef が真で、番号が h で始まらない（書き換えの対象になる）かを返す（IMP-260。4.160.0。BUG-088）。
// **編集のボタンと、編集モードの間に図の中のリンクを止める判定は、これを使う。** 生 HTML の <pre lang> から作ったブロックは、
// ソースの上の位置が言語指定と囲いの形でないため、書き換えない（Go 側の ParseRef も拒む）。
export function isEditableRef(element, kind) {
  if (!isOwnRef(element, kind)) return false;
  const rest = keyedValue(element, "data-ref");
  return !/:h[0-9]+$/.test(rest);
}

// ownRef は isOwnRef が真なら data-ref の値そのもの（`<鍵>:<種類>:<番号…>`）を、偽なら null を返す
// （IMP-260, IMP-316）。チェックボックス・セル・コードブロックと図・修飾するブロックの書き込みの
// 指示に載せて Go へ渡す。
//
// **値を分解しない。** 解くのは Go 側（document.ParseRef）であり、鍵の照合を省く経路を作らない（IMP-316）。
// **呼び出し側で getAttribute('data-ref') を読まない**——data-ref を読む箇所をこのモジュールだけに保つ。
export function ownRef(element, kind) {
  return isOwnRef(element, kind) ? element.getAttribute("data-ref") : null;
}

// ownLinkTarget は data-link の鍵が合えば書かれたとおりのリンク先を、合わなければ null を返す
// （IMP-249, FR-063）。
//
// **リンク先はコロンを含みうる**（`https://…`）。鍵の直後の 1 つだけを区切りとし、残りをそのまま
// 返す。生 HTML の `<a>` は目印を持たないため null になり、呼び出し側は href を使う（IMP-120）。
export function ownLinkTarget(anchor) {
  return keyedValue(anchor, "data-link");
}

// ownGitHubLink は、GitHub のほうが広い範囲をリンクにする span（data-link-github。IMP-120, IMP-138。4.163.0）の鍵が合えば、
// GitHub のリンクの文字 written と、足す a の data-link にする値 mark（`<鍵>:<文字>`）を、合わなければ null を返す（IMP-269）。
export function ownGitHubLink(box) {
  const written = keyedValue(box, "data-link-github");
  return written === null ? null : { written, mark: box.getAttribute("data-link-github") };
}

// isOwnNoLink は、GitHub が文字だけで出すリンクの印（data-no-link-github。IMP-120。4.250.0）の鍵が合うかを返す（IMP-269）。
export function isOwnNoLink(anchor) {
  return keyedValue(anchor, "data-no-link-github") !== null;
}

// ownGitHubMath は、GitHub が文字のまま出すインラインの数式（data-math-github。IMP-120, IMP-146。4.204.0）の鍵が合えば、
// GitHub が出す文字を、合わなければ null を返す（IMP-269）。
export function ownGitHubMath(element) {
  return keyedValue(element, "data-math-github");
}

// ownGitHubTeX は、GitHub が書いたとおりには渡さない数式（data-tex-github。IMP-120, IMP-146。4.213.0）の鍵が合えば、GitHub が渡す
// TeX を、合わなければ null を返す（IMP-269）。
export function ownGitHubTeX(element) {
  return keyedValue(element, "data-tex-github");
}

// ownGitHubOnlyMath は、GitHub view の間だけ数式にする文字（data-math-only-github。IMP-120, IMP-125。4.219.0）の鍵が合えば、その TeX を、
// 合わなければ null を返す（IMP-269）。
export function ownGitHubOnlyMath(element) {
  return keyedValue(element, "data-math-only-github");
}

// ownSource は鍵の合う図のブロック（mermaid / plantuml / wavedrom）なら data-source を、それ以外は null を返す
// （IMP-221, IMP-230）。
//
// **data-mermaid / data-plantuml / data-wavedrom / data-source の有無では判断しない**（IMP-260）。これらは生 HTML でも
// 書けるため、有無で判断すると Go 側の検査（MD-084）を経ない原文が描画され、見えている内容と違う
// 原文がコピーされる（BUG-014）。
export function ownSource(block) {
  if (!["mermaid", "plantuml", "wavedrom"].some((kind) => isOwnRef(block, kind))) return null;

  const source = block.getAttribute("data-source");
  return typeof source === "string" ? source : null;
}

// lineOf は data-line（`<鍵>:<行>`。IMP-129）の鍵が合えば行（1 以上の整数）を、合わなければ 0 を返す
// （IMP-260, IMP-267。FR-028, NFR-030。4.116.0）。
//
// **data-line を読むのはここだけにする**（IMP-260）。生 HTML で書いた data-line（別の鍵・鍵の無いもの）は 0 になり、
// 行番号の列（linenumbers.js）は番号を出さない——偽の番号を出させない。形の崩れた値（`0`・`+3`・空）も 0 とする。
export function lineOf(element) {
  const rest = keyedValue(element, "data-line");
  if (rest === null || !LINE_SHAPE.test(rest)) return 0;

  const line = Number(rest);
  return Number.isSafeInteger(line) ? line : 0;
}

// ownFrontMatter は root の直下の、鍵の合う Front Matter の器（.front-matter。data-ref が `<鍵>:frontmatter`。
// IMP-125）を返す。無ければ null（IMP-260, IMP-268。FR-029, NFR-030。4.116.0）。
//
// **直下の子だけを見る**（Go は器を本文の先頭に置く。IMP-125）。クラスと鍵の両方が合うものだけを器とする——
// 生 HTML で同じ形（`<div class="front-matter" data-ref="…:frontmatter">`）を書いても、鍵が合わないので触らない。
export function ownFrontMatter(root) {
  if (!root || !root.children) return null;

  for (const child of root.children) {
    if (child.classList.contains("front-matter") && isOwnRef(child, "frontmatter")) return child;
  }
  return null;
}

// isRejectedByGitHub は、GitHub が表にせずエラーと原文で出す YAML の器かを返す（MD-073, IMP-268）: 別名を使ったもの（data-alias。
// 4.160.0。BUG-092）、二重引用符の中に \' のあるもの（data-escape。4.259.0。BUG-187）、YAML として読めないもの（data-problem。4.282.0。
// BUG-207）。**渡すのは ownFrontMatter が返した器だけ**（どの属性も生 HTML で書ける）。
export function isRejectedByGitHub(box) {
  return ["data-alias", "data-escape", "data-problem"].some((name) => box.hasAttribute(name));
}
