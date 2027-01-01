// commentmark.js — コメントを付けた文字のハイライト（IMP-281, DSP-132, DSP-134。FR-160, FR-163。4.169.0。色ごとの名前は 4.187.0）。
//
// CSS Custom Highlight API で塗る。**本文に要素を足さない**——検索（IMP-241）と修飾（IMP-265, IMP-266）が、本文の要素と文字を数えて
// いるためである。色と下線は CSS の ::highlight() が持つ。**使えないエンジンでは何もしない**（●だけが出る。FR-160）。エンジンの
// 名前では見分けない（NFR-061）。
//
// **自前の他のモジュールを import しない**（IMP-200。描画スモークが直接読む。BR-054）。

const PREFIX = "mv-comment-";

// LAYERS は登録する名前。**奥から手前の順**——軽い色の上に重い色を、その上に、開いているものを重ねる（Highlight.priority。DSP-134）。
const LAYERS = ["gray", "green", "blue", "yellow", "red", "gray-current", "green-current", "blue-current", "yellow-current", "red-current"];

const supported = () => "highlights" in CSS && typeof Highlight === "function";

// showMarks は marks（[{ range, color（'' は黄）, done, current（開いているか） }]）をすべて塗る。前に登録したものは置き換わる。
// **完了したものは、開いている間だけ、その色で塗る**（FR-163。4.317.0）。同じ名前のものは 1 つの Highlight にまとめて渡す——重なったコメントでも、地の
// 色が重なって濃くならない（DSP-132）。当てはまるものが無い名前は登録しない。
export function showMarks(marks) {
  if (!supported()) return;

  const layers = new Map();
  for (const { range, color, done, current } of marks) {
    if (done && !current) continue;
    const name = `${color || "yellow"}${current ? "-current" : ""}`;
    if (!layers.has(name)) layers.set(name, []);
    layers.get(name).push(range);
  }
  clearMarks();
  LAYERS.forEach((name, i) => {
    if (!layers.has(name)) return;
    const highlight = new Highlight(...layers.get(name));
    highlight.priority = i + 1;
    CSS.highlights.set(PREFIX + name, highlight);
  });
}

// clearMarks は、塗ったものをすべて外す。**外す前に、範囲を空にする**——WebKitGTK は、登録から外した・別の Highlight に置き換えただけ
// では、前に塗っていた所を描き直さず、完了・削除したコメントの色が画面に残る（BUG-238。4.323.0）。
export function clearMarks() {
  if (!supported()) return;
  for (const name of LAYERS) {
    CSS.highlights.get(PREFIX + name)?.clear();
    CSS.highlights.delete(PREFIX + name);
  }
}
