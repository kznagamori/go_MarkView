// imagewait.js — 本文の画像を読み終えるのを待つ（IMP-220 の手順 8。FR-014, FR-051, DSP-350。BUG-233。4.325.0）。
//
// 画像は、読めるまで高さが無く、読めなければ別の高さの枠（DSP-123）に替わる。図と同じように、決めた位置からずれるので、読み終えるまで
// 位置を保たせる（readpos.js の holdUntil）。**自前のモジュールを import しない**（IMP-200）。

// 待つ時間の上限（ミリ秒。IMP-220。利用者の判断）。**いつまでも届かない画像（遅いネットワーク）のために、位置を保ち続けない**——
// 過ぎた後に届いた画像の分は保たない。
const IMAGE_WAIT_MS = 3000;

// imagesSettled は、root の画像がどれも読めるか失敗するかしたら（遅くとも上限で）済む約束を返す。画像が無ければ null。
//
// **画像の配線（手順 6 と 6b）より後に呼ぶ**——同じ知らせを受けて、器に入れる処理と枠に替える処理が、先に済む。
export function imagesSettled(root) {
  const images = [...root.querySelectorAll("img")];
  if (images.length === 0) return null;

  const limit = new Promise((resolve) => setTimeout(resolve, IMAGE_WAIT_MS));
  return Promise.race([Promise.all(images.map(settled)), limit]);
}

// settled は、img が読めるか失敗するかしたら済む約束。**読み終えているものも、decode() が済むまで待つ**——器に入れて原寸表示を当て直す
// のも、読めない画像を枠に替えるのも、その後である（IMP-226, IMP-228）。
function settled(img) {
  if (img.complete) return img.decode().catch(() => {});
  return new Promise((resolve) => {
    img.addEventListener("load", resolve, { once: true });
    img.addEventListener("error", resolve, { once: true });
  });
}
