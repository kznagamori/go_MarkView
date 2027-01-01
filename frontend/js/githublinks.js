// githublinks.js — GitHub view の間、リンクを GitHub と同じ所だけにする（IMP-269, IMP-138, MD-003。4.163.0。BUG-093, BUG-178）。
//
// **1. 裸の URL のリンクの範囲。** GitHub は、URL の後ろに空白なしで続く日本語もリンクに入れる（`（https://example.com/a）` の `）`）。既定の表示は日本語の手前で
// 終える。**範囲を決めるのは Go である**（AR-031）——Go は範囲の違う所だけを `span[data-link-github]` で囲み、値に GitHub の
// リンクの文字を書く。ここは、その中身を 1 つの a に入れるか、元へ戻すかだけを行う（本文を挿し直さない。IMP-269）。
//
// **2. GitHub が文字だけで出すリンク**（4.250.0。BUG-178）。GitHub は、行き先の最初の `/` より前に `:` があるもの（`[図](#fig:a)`）を
// リンクにしない。既定の表示では、押すと移れるのでリンクのまま出す。Go が `a[data-no-link-github]` の印を付け、ここは、入れている間
// だけ行き先を外す（行き先の無い a は、markdown.css が文字だけの見た目にする。BUG-094）。
//
// **自前のモジュールのうち state.js・refs.js だけを import する**（IMP-200。viewer.js と githubview.js が使う）。

import { state } from "./state.js";
import { isOwnNoLink, ownGitHubLink } from "./refs.js";

const SELECTOR = "span[data-link-github]";
const NO_LINK = "a[data-no-link-github]";

// widened は、広げた範囲ごとの、足した a と、その中で外した a の控え（box → { anchor, inner: [[代わりの span, a], …] }）。
const widened = new WeakMap();

// unlinked は、行き先を外した a ごとの、外す前の属性の控え（a → [[名前, 値], …]。書かれた順）。
const unlinked = new WeakMap();

// applyGitHubLinks は root の中の範囲を、state.gitHubView に合わせる。**鍵の合うものだけを触る**（生 HTML で同じ形を書いても
// 変わらない。NFR-030）。同じ状態で 2 度呼んでもよい。
export function applyGitHubLinks(root) {
  for (const box of root.querySelectorAll(SELECTOR)) {
    const link = ownGitHubLink(box);
    if (!link) continue;
    if (state.gitHubView) widen(box, link);
    else restore(box);
  }
  for (const a of root.querySelectorAll(NO_LINK)) {
    if (!isOwnNoLink(a)) continue;
    if (state.gitHubView) unlink(a);
    else relink(a);
  }
}

// inGitHubLink は、切り替えると element からフォーカスが外れるか（範囲の中の要素は動かし、文字にする a は行き先を外す）を返す
// （IMP-269 の手順 2）。
export function inGitHubLink(element) {
  if (element.matches(NO_LINK) && isOwnNoLink(element)) return true;
  const box = element.closest(SELECTOR);
  return box !== null && ownGitHubLink(box) !== null;
}

// widen は範囲の中身をすべて 1 つの a に入れる。中のリンクは GitHub ではリンクの文字の一部なので、a を span に替えておく
// （a の中に a を置かない。クリックと右クリックが内側の URL を拾う）。**要素は作り直さずに動かす**（画像の配線などを保つ）。
function widen(box, { written, mark }) {
  if (widened.has(box)) return;

  const anchor = document.createElement("a");
  anchor.setAttribute("href", hrefOf(written));
  anchor.setAttribute("data-link", mark); // Copy link address は書かれたとおりの文字列（FR-063）
  const inner = [...box.querySelectorAll("a")].map((a) => {
    const span = document.createElement("span");
    span.append(...a.childNodes);
    a.replaceWith(span);
    return [span, a];
  });
  anchor.append(...box.childNodes);
  box.append(anchor);
  widened.set(box, { anchor, inner });
}

// restore は widen の前の形へ戻す。
function restore(box) {
  const kept = widened.get(box);
  if (!kept) return;

  for (const [span, a] of kept.inner) {
    a.append(...span.childNodes);
    span.replaceWith(a);
  }
  kept.anchor.replaceWith(...kept.anchor.childNodes);
  widened.delete(box);
}

// unlink は a の行き先と、行き先のための属性を外す（リンク先の写し・題のツールチップ）。GitHub は a ごと外し、id か name があれば、
// それと題だけを残す。**要素は残す**（中の画像の配線・見える文字の数え方・コメントの控えが変わらない）。
function unlink(a) {
  if (unlinked.has(a)) return;

  const names = a.getAttributeNames();
  unlinked.set(a, names.map((name) => [name, a.getAttribute(name)]));
  a.removeAttribute("href");
  a.removeAttribute("data-link");
  if (!a.id && !a.name) a.removeAttribute("title");
}

// relink は unlink の前の形へ戻す。**属性の順も戻す**（切った後の HTML は、入れる前と 1 文字も違わない）。
function relink(a) {
  const kept = unlinked.get(a);
  if (!kept) return;

  for (const [name, value] of kept) {
    a.removeAttribute(name);
    a.setAttribute(name, value);
  }
  unlinked.delete(a);
}

// hrefOf は開く URL を返す。www. には http:// を足し、ASCII でない文字は GitHub と同じく % で書く。
function hrefOf(written) {
  const url = /^www\./i.test(written) ? `http://${written}` : written;
  return url.replace(/[^\x00-\x7f]+/g, encodeURIComponent);
}
