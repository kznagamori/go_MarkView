// commentmark.js — コメントを付けた文字のハイライト（IMP-281, DSP-132。FR-160。4.169.0）。
//
// CSS Custom Highlight API で塗る。**本文に要素を足さない**——検索（IMP-241）と修飾（IMP-265, IMP-266）が、本文の要素と文字を数えて
// いるためである。色と下線は CSS の ::highlight() が持つ。**使えないエンジンでは何もしない**（●だけが出る。FR-160）。エンジンの
// 名前では見分けない（NFR-061）。
//
// **自前の他のモジュールを import しない**（IMP-200。描画スモークが直接読む。BR-054）。

const MARK = "mv-comment";
const CURRENT = "mv-comment-current";

const supported = () => "highlights" in CSS && typeof Highlight === "function";

// showMarks は ranges をすべて塗り、current（Range か、その並び。無ければ null）を濃く塗る。前に登録したものは置き換わる。
// **1 つの Highlight にまとめて渡す**——重なったコメントでも、地の色が重なって濃くならない（DSP-132）。
export function showMarks(ranges, current) {
  if (!supported()) return;

  const strong = new Highlight(...[current].flat().filter(Boolean));
  strong.priority = 1;
  CSS.highlights.set(MARK, new Highlight(...ranges));
  CSS.highlights.set(CURRENT, strong);
}

export function clearMarks() {
  if (!supported()) return;

  CSS.highlights.delete(MARK);
  CSS.highlights.delete(CURRENT);
}
