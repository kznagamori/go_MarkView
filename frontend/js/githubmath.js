// githubmath.js — GitHub view の間、GitHub が数式にしない `$…$` を、GitHub と同じく文字で出す（IMP-269, IMP-146, MD-003。
// 4.204.0。BUG-143）。
//
// GitHub は `関数$f(x)$は` や斜体の中の数式を、書いたとおりの文字で出す。既定の表示は数式で描く。**どれを文字にするかと、その
// 文字を決めるのは Go である**（AR-031。data-math-github）。ここは、数式の要素の中身を、その文字と入れ替えるか、元へ戻すかだけを
// 行う（本文を挿し直さない。IMP-269）。
//
// GitHub が書いたとおりには渡さない数式（data-tex-github。`\{` が `{` になるなど）は、GitHub view の間、GitHub が渡す TeX で描く
// （4.213.0。BUG-152）。この TeX を決めるのも Go である。
//
// 自分の行だけに書いた $$…$$（data-display="default"。IMP-113）は、既定の表示では独立した行に、GitHub view では GitHub と同じく文の中に
// 描く。KaTeX の出す形が違うため、切り替えで描き直す（4.206.0。BUG-145）。リスト・折りたたみ・セルの中の、段落の全体が $$…$$ のもの
// （同じ印の付いた .math-block。IMP-146）も同じ（4.220.0。BUG-159）。
//
// 逆に、Front Matter の値の中の数式（data-math-only-github）は、既定の表示では書かれたとおりの文字で出し、GitHub view の間だけ数式で描く
// （4.219.0。BUG-158）。
//
// KaTeX の MathML の空き（`\,` など）を、WebView の描ける要素に直すのもここ（spaceMathML。IMP-232。4.305.0。BUG-225）。
//
// **自前のモジュールのうち state.js・refs.js だけを import する**（IMP-200。viewer.js・githubview.js・lazy.js が使う）。

import { state } from "./state.js";
import { ownGitHubMath, ownGitHubOnlyMath, ownGitHubTeX } from "./refs.js";

const SELECTOR = ":is(.math-inline, .math-block)[data-math-github]";
const OTHER_TEX = ":is(.math-inline, .math-block)[data-tex-github]";
const ONLY = "[data-math-only-github]";
const OWN_LINE = ':is(.math-inline, .math-block)[data-display="default"][data-rendered]:not([data-as-text])';

// kept は、文字で出している数式の、元の中身（描いた数式か、描く前の TeX ソース）の控え（要素 → DocumentFragment）。
const kept = new WeakMap();

// written は、GitHub が渡す TeX で出している数式の、書いたとおりの TeX の控え（要素 → 文字列）。
const written = new WeakMap();

// SPACES は、KaTeX が MathML に文字のまま置く空きと、GitHub の MathML が同じ空きに使う幅。後ろに U+2063 の付くものは、負の空き。
const SPACES = new Map([
  ["\u200a", "0.056em"],
  ["\u2009", "0.167em"], // \,
  ["\u2005", "0.222em"], // \:
  ["\u2005\u200a", "0.278em"], // \;
  ["\u200a\u2063", "-0.056em"],
  ["\u2009\u2063", "-0.167em"], // \!
  ["\u205f\u2063", "-0.222em"],
  ["\u2005\u2063", "-0.278em"],
]);

// spaceMathML は、描いた数式の MathML の空きを、文字から要素（mspace）に置き換える（IMP-232。BUG-225）。
//
// KaTeX は、狭い空きを mrow などの中に文字のまま置く（`\quad` のような広いものは mspace にする）。MathML を描く WebView は、文字を
// 持てない要素の中の文字を無視するので、GitHub view で空きが消えていた。
export function spaceMathML(element) {
  // 隣の annotation は TeX ソースなので触らない。解釈できなかった数式には、MathML が無い（DSP-271）
  const root = element.querySelector(".katex-mathml semantics > :first-child");
  if (!root) return;

  const texts = [];
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) if (SPACES.has(walker.currentNode.data)) texts.push(walker.currentNode);
  for (const text of texts) {
    const space = document.createElementNS(root.namespaceURI, "mspace");
    space.setAttribute("width", SPACES.get(text.data));
    text.replaceWith(space);
  }
}

// texOf は、数式の要素が出している TeX を返す。KaTeX は、描いたものにソースを残している（まだ描いていないものと、描けなかったものは、
// ソースの文字のまま）。
const texOf = (element) => (element.querySelector("annotation") ?? element).textContent;

// putTeX は、数式を TeX ソースに戻して、drawMath が描く相手にする。
function putTeX(element, tex) {
  element.textContent = tex;
  element.removeAttribute("data-rendered");
}

// applyOnlyMath は、GitHub view の間だけ数式にする文字を合わせる。**描いていない数式ができたら true を返す。**
//
// 数式で出している間は、書かれたとおりの文字を data-as-math に控える。コメントの位置を求めるとき（commentindex.js）もこれを読む——
// どちらの表示で付けたコメントも、もう一方で見つかる。
function applyOnlyMath(root) {
  let undrawn = false;
  for (const element of root.querySelectorAll(ONLY)) {
    const tex = ownGitHubOnlyMath(element);
    if (tex === null || state.gitHubView === element.hasAttribute("data-as-math")) continue;

    if (state.gitHubView) {
      element.setAttribute("data-as-math", element.textContent);
      element.className = "math-inline";
      putTeX(element, tex);
      undrawn = true;
    } else {
      putTeX(element, element.getAttribute("data-as-math"));
      element.removeAttribute("data-as-math");
      element.removeAttribute("class");
    }
  }
  return undrawn;
}

// applyGitHubMath は root の中の数式を、state.gitHubView に合わせる。**鍵の合うものだけを触る**（生 HTML で同じ形を書いても
// 変わらない。NFR-030）。同じ状態で 2 度呼んでもよい。
//
// 文字で出している間は data-as-text を付ける——drawMath が描かず（IMP-232）、github.css が色を周りの文字に合わせる（DSP-024）。
// **描いていない数式ができたら true を返す**（GitHub view の間に開いた文書で戻したものと、描き方の変わるもの。呼び出し側が drawMath を
// 呼ぶ）。
export function applyGitHubMath(root) {
  let undrawn = applyOnlyMath(root);
  for (const element of root.querySelectorAll(SELECTOR)) {
    const text = ownGitHubMath(element);
    if (text === null) continue;

    if (state.gitHubView && !kept.has(element)) {
      const content = document.createDocumentFragment();
      content.append(...element.childNodes);
      kept.set(element, content);
      element.textContent = text;
      element.setAttribute("data-as-text", "1");
    } else if (!state.gitHubView && kept.has(element)) {
      element.replaceChildren(kept.get(element));
      kept.delete(element);
      element.removeAttribute("data-as-text");
      undrawn = undrawn || !element.hasAttribute("data-rendered");
    }
  }

  // TeX か描き方の変わるものは、TeX ソースに戻して drawMath に渡す。KaTeX は読み終えているので、画面に出る前に描き直る
  for (const element of root.querySelectorAll(OTHER_TEX)) {
    const tex = ownGitHubTeX(element);
    if (tex === null || state.gitHubView === written.has(element)) continue;

    if (state.gitHubView) {
      written.set(element, texOf(element));
      putTeX(element, tex);
    } else {
      putTeX(element, written.get(element));
      written.delete(element);
    }
    undrawn = true;
  }
  for (const element of root.querySelectorAll(OWN_LINE)) {
    if ((element.querySelector(".katex-display") !== null) !== state.gitHubView) continue;
    putTeX(element, texOf(element));
    undrawn = true;
  }
  return undrawn;
}

// refreshItemMarkers は、独立した行と文の中を行き来する数式のある項目の印（黒丸と番号）を、WebView に付け直させる（IMP-269。4.245.0。
// BUG-174）。切り替えでは、項目の書体と行の高さも同時に変わる。WebKitGTK は、そのとき外側の項目の印を元の行に残すことがあり、式がその
// 1 行分下がる。印の置き方を一度変えて戻すと、置き直す。**計算させるのはスタイルだけ**（配置はやり直させない）。
export function refreshItemMarkers(root) {
  const items = new Set();
  for (const math of root.querySelectorAll('li .math-inline[data-display="default"]')) {
    for (let item = math.closest("li"); item && root.contains(item); item = item.parentElement.closest("li")) items.add(item);
  }
  if (items.size === 0) return;

  for (const item of items) item.style.listStylePosition = "inside";
  void getComputedStyle(root).listStylePosition;
  for (const item of items) {
    item.style.removeProperty("list-style-position");
    if (item.getAttribute("style") === "") item.removeAttribute("style"); // 読んでから消す。読まないと、エンジンが後から空の属性を書き出す
  }
}
