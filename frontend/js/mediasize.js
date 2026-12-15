// mediasize.js — 図と画像の本来の大きさ（IMP-228, IMP-253, DSP-173）。
//
// 呼び出し側は media.js から使う（media.js が naturalSize を再 export する。IMP-228 の export の置き場所は変えない）。
// media.js が 400 行の目安（IMP-011）を超えるため分けた。**自前の他のモジュールを import しない。**

// 画面に置いていない画像で測った、画像の本来の大きさ（img → { width, height }）。同じ要素の本来の大きさは変わらない。
const measured = new WeakMap();

// WaveDrom の図の img の本来の大きさ（img → { width, height }。IMP-228, IMP-234。4.137.0）。rememberDiagramImage が控える。
const diagrams = new WeakMap();

// rememberDiagramImage は WaveDrom の図の img の本来の大きさを、**width / height の属性**（wave.js ができた図の大きさを
// 書く）から読んで控える（IMP-228。media.js の onDiagramSettled が描けた図ごとに呼ぶ）。**naturalWidth を使わない**——
// L1 の WebKitGTK は、縮めて出した SVG の画像の naturalWidth に表示中の幅を返す（2.52.6）。**要素ごとに控える**のは、
// 拡大画面へ移した後（器の外）や PNG 保存の枚からも、同じ値を引くためである。
export function rememberDiagramImage(img) {
  const width = parseFloat(img.getAttribute("width") || "");
  const height = parseFloat(img.getAttribute("height") || "");
  if (width > 0 && height > 0) diagrams.set(img, { width, height });
}

// measureImage は画像の本来の大きさを、**画面に置いていない画像で測って**控える（IMP-228。BUG-070）。読み込みに成功した
// 画像を包むときに 1 度だけ呼ぶ。
//
// **WebKitGTK は、縮めて出した SVG の画像の naturalWidth / naturalHeight に、表示中の大きさを返す**（2.52.6）。
// そのまま使うと、L1 でだけ縮小表示中とみなされず、原寸表示と拡大画面のボタンが出ない。SVG かどうかでは分けない
// （URL の形では見分けられず、ほかの画像でも同じ値になる）。
//
// 読んだばかりの同じ URL なので、ふつうはその場で値が取れる（もう一度通信はしない）。取れなければ読み終えてから控え、
// onLate で知らせる。それまでは本文の画像の値を使う。
export function measureImage(img, onLate) {
  const probe = new Image();
  probe.src = img.currentSrc || img.src;

  const keep = () => {
    if (probe.naturalWidth > 0) measured.set(img, { width: probe.naturalWidth, height: probe.naturalHeight });
  };
  if (probe.complete) {
    keep();
    return;
  }
  probe.decode().then(() => {
    keep();
    onLate();
  }, () => {}); // 読めなければ、本文の画像の値のまま
}

// naturalSize は対象の本来の大きさ（論理ピクセル。{ width, height }）を返す（IMP-228, IMP-253）。
//
// img は measureImage が控えた値（まだなら naturalWidth / naturalHeight）。**固有の大きさを持たない画像（width / height
// の無い SVG）なら本文で描いている大きさ**とする（4.76.0。0 のままだと画像ファイルの拡大画面で中身の大きさが 0 に
// なる。DSP-173）。**見分けは media.js の classifyImage の is-fluid と同じ**（naturalWidth が 0 か、器の中で幅 0 に
// 縮んだもの。器の印を見る）——naturalWidth が 0 かだけで決めると、Chromium（W1）は 300 を返し、拡大画面の 1:1 と Fit
// の基準が 300 × 150 になる（BUG-038。4.105.0）。拡大画面は本文から外す前に測る（器の中にある。expand.js の moveIn）。
// is-fluid を決めずに残した画像（閉じた <details> の中）は naturalWidth のまま。
//
// svg は width / height 属性が px の数値ならその値、そうでなければ viewBox の幅と高さ（Mermaid は `width="100%"` と
// `max-width`、PlantUML は数値を出す）。**getBBox を使わない**——描画の内容の外接矩形であり、図の大きさではない。
export function naturalSize(target) {
  if (target instanceof HTMLImageElement) {
    // WaveDrom の図は画像ではなく図（IMP-228）。width / height の属性から控えた値
    const diagram = diagrams.get(target);
    if (diagram) return diagram;
    const outer = target.closest(".media-image");
    const fluid = outer !== null && outer.classList.contains("is-fluid");
    if (target.naturalWidth > 0 && !fluid) return measured.get(target) ?? { width: target.naturalWidth, height: target.naturalHeight };
    const rect = target.getBoundingClientRect();
    return { width: rect.width, height: rect.height };
  }

  const box = target.viewBox && target.viewBox.baseVal;
  const length = (name, fallback) => {
    const value = (target.getAttribute(name) || "").trim();
    return /^\d+(\.\d+)?(px)?$/.test(value) ? parseFloat(value) : fallback;
  };
  return { width: length("width", box ? box.width : 0), height: length("height", box ? box.height : 0) };
}
