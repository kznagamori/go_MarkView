// freshmeasure.js — Mermaid が図を描く間の測定を守り、描き終えた図が崩れていないかを確かめる（IMP-231, MD-080）。
//
// **自前の他のモジュールを import しない**（lazy.js と描画スモークが直接読む）。
//
// Mermaid は、描く途中で要素を作り・属性を変え・測る、を繰り返して配置を決める。その測定に、2 つの弱さがあった。
//
// 1. **古い形が返る**（BUG-082）。SVG 2 と CSSOM View は、getBBox / getBoundingClientRect が「呼んだ時点の」形を返すと
//    定めている。**一部の Windows の PC の WebView2 は、この約束を破った**——属性を変えた要素を同じフレームの中で測ると、
//    変える前の形が返る（ラベルの器を 120 × 96 に縮めた直後の getBBox が 1200 × 1200）。ノードの間隔が広がり、辺が途切れ、
//    図の枠が 1 万 6 千 px 級になった。同じ版の Edge と別の PC の WebView2 では起きない（なぜその PC だけかは不明）。
//    **「測る前に更新を促す」方式に替えない**——約束が破れている以上、どの促し方にも保証は無い。代わりに、壊れる PC でも
//    成り立っていた 2 つの事実だけに頼る。
//      - 作ったばかりの要素は、作った時の属性どおりに測れる → 1 段目（withFreshBBox）で崩れを防ぐ
//      - 描画（フレーム）が済んだ後は、すべての要素が今の属性どおりに測れる → 2 段目（viewBoxMatchesContent）で見つける
// 2. **幅にごく小さな誤差が乗る**（BUG-083）。Windows の表示スケールが 175 % などのとき、測った幅は 200 ではなく
//    200.00001 のような値になる。Mermaid は「測った幅 === 折り返しの幅」で折り返すかを決めるため、長いラベルが折り返されず、
//    文字が途中で切れる → withExactWidth で、折り返しの幅とみなせる値をその幅に直す。

// stats は描画スモークが読む数（BR-054）。substituted は 1 段目が複製の値を使った回数（正常なエンジンでは 0）、snapped は
// 幅の誤差を直した回数、checked / mismatched は 2 段目が確かめた図の数と、そろっていなかった図の数。
export const stats = { substituted: 0, snapped: 0, checked: 0, mismatched: 0 };

const SAME = 0.5; // 1 段目で「同じ値」とみなす差（px）。浮動小数の丸めの差だけを許す

// EXACT は、折り返しの幅とみなす差（px）。Chromium の配置の刻み（1/64 px）の丸めより大きく取る。**折り返しの幅より
// わずかに狭いだけの（折り返さなくてよい）ラベルを直しても害は無い**——その幅に収まるので、1 行のままになる。
const EXACT = 0.05;

// guardMeasuring は、Mermaid が描く間の測定を守る。戻り値は元に戻す関数。**描く間だけ包み、finally で必ず戻す**——
// MarkView のほかの測定には効かせない。
export function guardMeasuring() {
  const undo = [withFreshBBox(), withExactWidth()];
  return () => undo.forEach((restore) => restore());
}

// withFreshBBox は、getBBox を「元の要素」と「作ったばかりの複製」の両方で測り、違えば複製の値を返すように包む（BUG-082）。
//
// 複製は **同じ親の中の、元の要素のすぐ後ろ** に置く。図の <style>（図の id で始まるセレクタ）と座標系が元と同じに
// 効くため。visibility="hidden" にして測り、すぐ取り除く。正常なエンジンでは 2 つの値は一致し、元の値を返す
// （結果は何も変わらない）。
function withFreshBBox() {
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

// withExactWidth は、折り返しの幅（Mermaid がラベルに書く max-width）まで広がったラベルの getBoundingClientRect の幅を、
// ちょうどその値にして返すように包む（BUG-083）。誤差の無い環境（表示スケール 100 %・WebKitGTK）では、何も変えない。
function withExactWidth() {
  const original = Element.prototype.getBoundingClientRect;
  Element.prototype.getBoundingClientRect = function () {
    const measured = original.call(this);
    const max = this instanceof HTMLElement ? this.style.maxWidth : ""; // ラベルは HTML の div。図の svg にも max-width があるが、対象にしない
    const limit = max.endsWith("px") ? parseFloat(max) : NaN; // 無ければ NaN（下の比較は偽になる）
    if (measured.width === limit || !(Math.abs(measured.width - limit) < EXACT)) return measured;
    stats.snapped++;
    return new DOMRect(measured.x, measured.y, limit, measured.height);
  };
  return () => {
    Element.prototype.getBoundingClientRect = original;
  };
}

// FITTED は、Mermaid が図の枠（viewBox）を「中身の外接矩形 + 上下左右に同じ余白」で決める図種別（svg の
// aria-roledescription）。sequence・gantt・pie は枠を別の計算で決めるため、2 段目の対象にしない。
// 余白は flowchart などが 8 px（GitHub view の flowchart は 48 px）、mindmap が 10 px——値ではなく「そろっているか」を見る。
const FITTED = new Set(["flowchart-v2", "classDiagram", "er", "stateDiagram", "mindmap"]);

// TOLERANCE は、余白の左右・上下の差として許す大きさ。**図の座標ではなく、画面の px で見る**——図の題は SVG の文字で、縮めて
// 出すと、エンジンが高さを画面の画素に丸める。図の座標に戻した高さは縮尺で変わり、縮尺 0.25 の正常な図で 1.1、0.1 で 5 近く
// ずれる（画面ではどれも 0.5 px 以内）。崩れた図のずれは、縮めて出しても数百 px ある。
const TOLERANCE = 2;

// viewBoxMatchesContent は、描画が済んだ後の中身の外接矩形と、Mermaid が描く途中に決めた viewBox が、上下左右に
// 同じ余白でそろっているかを返す（2 段目）。**描画が済んだ後に呼ぶ。** そろっていなければ、描く途中の測定が表示されて
// いる形と食い違っていた——利用者が見ている図は崩れている。対象外の図種別・表示されていない図（大きさが 0）は真を返す。
//
// **中身は svg の全体で測る。中の g だけを測らない**——Mermaid は図の題（title:）を g の外（svg の直下）に足してから枠を
// 決めるため、g だけを測ると、題のある正常な図をすべて弾く。
export function viewBoxMatchesContent(svg) {
  if (!FITTED.has(svg.getAttribute("aria-roledescription"))) return true;
  const box = svg.viewBox && svg.viewBox.baseVal;
  if (!box || box.width <= 0 || box.height <= 0) return true;

  const content = svg.getBBox();
  const scale = svg.getBoundingClientRect().width / box.width; // 図の座標 1 が、画面の何 px になるか
  if (content.width <= 0 || content.height <= 0 || scale <= 0) return true; // 表示されていない（hidden の器・閉じた折りたたみなど）

  stats.checked++;
  const left = content.x - box.x;
  const right = box.x + box.width - (content.x + content.width);
  const top = content.y - box.y;
  const bottom = box.y + box.height - (content.y + content.height);
  const fits = Math.abs(left - right) * scale <= TOLERANCE && Math.abs(top - bottom) * scale <= TOLERANCE;
  if (!fits) stats.mismatched++;
  return fits;
}

// afterRendering は、描画（フレーム）が 2 回済んだ後に解決する。ウィンドウが見えていない間はフレームが来ないため、
// 見えてから解決する（見えていない間に測っても、描画の済んだ形ではない）。
export function afterRendering() {
  return new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve())));
}
