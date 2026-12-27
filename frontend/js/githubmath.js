// githubmath.js — GitHub view の間、GitHub が数式にしない `$…$` を、GitHub と同じく文字で出す（IMP-269, IMP-146, MD-003。
// 4.204.0。BUG-143）。
//
// GitHub は `関数$f(x)$は` や斜体の中の数式を、書いたとおりの文字で出す。既定の表示は数式で描く。**どれを文字にするかと、その
// 文字を決めるのは Go である**（AR-031。data-math-github）。ここは、数式の要素の中身を、その文字と入れ替えるか、元へ戻すかだけを
// 行う（本文を挿し直さない。IMP-269）。
//
// **自前のモジュールのうち state.js・refs.js だけを import する**（IMP-200。viewer.js と githubview.js が使う）。

import { state } from "./state.js";
import { ownGitHubMath } from "./refs.js";

const SELECTOR = ".math-inline[data-math-github]";

// kept は、文字で出している数式の、元の中身（描いた数式か、描く前の TeX ソース）の控え（要素 → DocumentFragment）。
const kept = new WeakMap();

// applyGitHubMath は root の中の数式を、state.gitHubView に合わせる。**鍵の合うものだけを触る**（生 HTML で同じ形を書いても
// 変わらない。NFR-030）。同じ状態で 2 度呼んでもよい。
//
// 文字で出している間は data-as-text を付ける——drawMath が描かず（IMP-232）、github.css が色を周りの文字に合わせる（DSP-024）。
// **描いていない数式ができたら true を返す**（GitHub view の間に開いた文書で戻したもの。呼び出し側が drawMath を
// 呼ぶ）。
export function applyGitHubMath(root) {
  let undrawn = false;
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
  return undrawn;
}
