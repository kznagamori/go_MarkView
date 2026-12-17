// freshmeasure.js — Mermaid の描画中の測定を、古いレイアウトから守る（BUG-078。仮の対応）。
//
// **自前の他のモジュールを import しない**（lazy.js と描画スモークが直接読む）。
//
// SVG 2 と CSSOM View は、getBBox / getBoundingClientRect が「呼んだ時点の」形を返すと定めている（エンジンは必要なら
// その場で同期的にスタイルとレイアウトを更新する）。Mermaid はこの約束を前提に、描く途中で要素を作り・属性を変え・
// 測る、を繰り返す。**一部の Windows の PC の WebView2 は、この約束を破った**——属性を変えた要素を同じフレームの中で
// 測ると、変える前の形が返る（ラベルの器を 120 × 96 に縮めた直後の getBBox が 1200 × 1200）。ノードが器の大きさの
// 物として並び、間隔が広がり、辺が途切れ、図の枠が 1 万 6 千 px 級になった。同じ版の Edge と別の PC の WebView2 では
// 起きない（原因は不明。端末ごとの機能の差と見ている）。
//
// **壊れる PC で効く「更新の促し方」は探さない**——約束が破れている以上、どの促し方にも保証は無く、原因の細部が違う
// 別の環境ではまた崩れうる。代わりに、壊れる PC でも成り立っていた 2 つの事実だけに頼る。
//   - 作ったばかりの要素は、作った時の属性どおりに測れる（前のレイアウトの状態を持たない）
//   - 描画（フレーム）が済んだ後は、すべての要素が今の属性どおりに測れる
// 1 段目（withFreshBBox）は前者で崩れを防ぎ、2 段目（viewBoxMatchesContent）は後者で崩れを見つける。

// stats は描画スモークが読む数（BR-054）。substituted は 1 段目が複製の値を使った回数（正常なエンジンでは 0）、
// checked / mismatched は 2 段目が確かめた図の数と、そろっていなかった図の数。
export const stats = { substituted: 0, checked: 0, mismatched: 0 };

const SAME = 0.5; // 1 段目で「同じ値」とみなす差（px）。浮動小数の丸めの差だけを許す

// withFreshBBox は、getBBox を「元の要素」と「作ったばかりの複製」の両方で測り、違えば複製の値を返すように包む。
// 戻り値は元に戻す関数。**Mermaid の描画の間だけ包み、finally で必ず戻す**——MarkView のほかの測定には効かせない。
//
// 複製は **同じ親の中の、元の要素のすぐ後ろ** に置く。図の <style>（図の id で始まるセレクタ）と座標系が元と同じに
// 効くため。visibility="hidden" にして測り、すぐ取り除く。正常なエンジンでは 2 つの値は一致し、元の値を返す
// （結果は何も変わらない）。
export function withFreshBBox() {
  const original = SVGGraphicsElement.prototype.getBBox;
  SVGGraphicsElement.prototype.getBBox = function (...args) {
    const measured = original.apply(this, args);
    const parent = this.parentNode;
    if (!parent || !this.isConnected) return measured;

    const clone = this.cloneNode(true);
    clone.setAttribute("visibility", "hidden");
    parent.insertBefore(clone, this.nextSibling);
    let fresh;
    try {
      fresh = original.apply(clone, args);
    } finally {
      clone.remove();
    }

    if (sameBox(measured, fresh)) return measured;
    stats.substituted++;
    return fresh;
  };
  return () => {
    SVGGraphicsElement.prototype.getBBox = original;
  };
}

function sameBox(a, b) {
  return Math.abs(a.x - b.x) < SAME && Math.abs(a.y - b.y) < SAME && Math.abs(a.width - b.width) < SAME && Math.abs(a.height - b.height) < SAME;
}

// FITTED は、Mermaid が図の枠（viewBox）を「中身の外接矩形 + 上下左右に同じ余白」で決める図種別（svg の
// aria-roledescription）。sequence・gantt・pie は枠を別の計算で決めるため、2 段目の対象にしない。
// 余白は flowchart などが 8 px（GitHub view の flowchart は 48 px）、mindmap が 10 px——値ではなく「そろっているか」を見る。
const FITTED = new Set(["flowchart-v2", "classDiagram", "er", "stateDiagram", "mindmap"]);
const TOLERANCE = 1; // 余白の左右・上下の差として許す px

// viewBoxMatchesContent は、描画が済んだ後の中身の外接矩形と、Mermaid が描く途中に決めた viewBox が、上下左右に
// 同じ余白でそろっているかを返す（2 段目）。**描画が済んだ後に呼ぶ。** そろっていなければ、描く途中の測定が表示されて
// いる形と食い違っていた——利用者が見ている図は崩れている。対象外の図種別・表示されていない図（大きさが 0）は真を返す。
export function viewBoxMatchesContent(svg) {
  if (!FITTED.has(svg.getAttribute("aria-roledescription"))) return true;
  const box = svg.viewBox && svg.viewBox.baseVal;
  const root = svg.querySelector(":scope > g");
  if (!box || box.width <= 0 || box.height <= 0 || !root) return true;

  const content = root.getBBox();
  if (content.width <= 0 || content.height <= 0) return true; // 表示されていない（hidden の器など）

  stats.checked++;
  const left = content.x - box.x;
  const right = box.x + box.width - (content.x + content.width);
  const top = content.y - box.y;
  const bottom = box.y + box.height - (content.y + content.height);
  const fits = Math.abs(left - right) <= TOLERANCE && Math.abs(top - bottom) <= TOLERANCE;
  if (!fits) stats.mismatched++;
  return fits;
}

// afterRendering は、描画（フレーム）が 2 回済んだ後に解決する。ウィンドウが見えていない間はフレームが来ないため、
// 見えてから解決する（見えていない間に測っても、描画の済んだ形ではない）。
export function afterRendering() {
  return new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve())));
}
