// pngimage.js — 図を PNG にする（FR-123, IMP-255）。
//
// **import の制約**（IMP-200）: 自前のモジュールは lazy.js（保存のための描き直し。IMP-231, IMP-233）・linkring.js（dropRings。IMP-296）・media.js
// （naturalSize。IMP-228）・pumlstyle.js（エラー図の見分け。IMP-236）・state.js・util.js だけにする。mediabuttons.js / expand.js / expandbar.js と viewer.js /
// main.js / navigate.js / docswitch.js を import しない。import するのは pngpanel.js（IMP-254）。
//
// **data URL で読む**（FR-123 の NOTE）。blob URL（URL.createObjectURL）と createImageBitmap を使わない——Mermaid の
// HTML のラベル（foreignObject）を含む SVG を blob URL で読むと、W1（WebView2）でも WebKitGTK でも canvas が汚れて
// toBlob が拒まれる。data URL なら両方とも画面のとおりに（日本語のラベルも）描ける（実現性検討の試作）。**拒まれた
// ときに HTML のラベルを使わない設定で描き直して試す経路は持たない**（利用者の判断）。
//
// **大きさの上限はここで確かめない**——呼び出し側（IMP-254）が開くときと選ぶたびに確かめ、Go が保存の前にもう一度
// 確かめる（IMP-185, IMP-197）。**上限の数を JavaScript に書き写さない。** 作った文字列は保持しない。

import { renderMermaidImage, renderPlantUMLImage, renderWaveDromImage } from "./lazy.js";
import { dropRings } from "./linkring.js";
import { naturalSize } from "./media.js";
import { followsSetting, isErrorDiagram } from "./pumlstyle.js";
import { state } from "./state.js";
import { themeCanvasColor } from "./util.js";

const SVG_NS = "http://www.w3.org/2000/svg";
const XMLNS_NS = "http://www.w3.org/2000/xmlns/";

// pngSize は倍率 scale の出来上がりの画素数（{ width, height }）を返す（IMP-255）。IMP-228 の naturalSize × 倍率を
// Math.round で整数にしたもの。保存の枚（IMP-254）が倍率ごとの大きさと上限の判定に使う。
export function pngSize(svg, scale) {
  const size = naturalSize(svg);
  return { width: Math.round(size.width * scale), height: Math.round(size.height * scale) };
}

// makePng は図の svg から PNG の base64（data: の接頭辞なし）を作る（IMP-255 の手順 1〜6）。作れなければ例外を投げる。
//
// options: { scale, colors: 'light' | 'dark', transparent, kind: 'mermaid' | 'plantuml' | 'wavedrom', source, drawn }。
// source は鍵の合うブロックの原文（ownSource。色を変えて描き直すときと、WaveDrom の図で使う）。drawn は svg を描いたときのテーマ。
//
// **WaveDrom の図**（4.131.0）では svg に表示中の img を受け、**色が表示中のテーマと同じでも、いつも source から SVG を作り
// 直す**（画面には img しか無い。1 枚 3〜24 ミリ秒。IMP-234）。Transparent では矢印の上の文字の下敷きも塗らない。
//
// **図の見た目の設定（FR-073）は表示中のものと同じで、替わるのは明暗だけである。** PlantUML の Classic はいつも同じ明るい図
// なので、色が違っても描き直さず、Fill の地もいつも Light の色にする（MD-092）。**エラー図と、設定を当てない図（!theme を
// 書いた図など）は除く**——テーマの色で描いているため、ほかの図と同じに扱う。器の印（is-light-ground）では見分けない（アプリが Light のときは付かない）。
export async function makePng(svg, options) {
  const applied = options.kind === "plantuml" && followsSetting((options.source || "").split("\n")) && !isErrorDiagram(svg.textContent);
  const classic = applied && state.plantumlTheme === "classic";
  // 1. 使う SVG: 色が、図を描いたときのテーマ（drawn。無ければ表示中のもの）と同じなら画面の図（描き直さない）。違えば保存の色で描き直す（本文には入れない）
  let used = svg;
  if (options.kind === "wavedrom") used = await redrawWaveDrom(options);
  else if (!classic && options.colors !== (options.drawn || state.theme)) used = await redraw(options);

  // 2. 複製して（表示中の図を変えない）、本来の大きさ × 倍率を width / height に書く（ベクタのまま目的の大きさで描かせる）
  const size = pngSize(used, options.scale);
  if (!(size.width > 0 && size.height > 0)) throw new Error("The diagram has no size.");
  const natural = naturalSize(used);
  const copy = used.cloneNode(true);
  if (!copy.getAttribute("viewBox")) copy.setAttribute("viewBox", `0 0 ${natural.width} ${natural.height}`);
  copy.setAttribute("width", `${size.width}px`);
  copy.setAttribute("height", `${size.height}px`);
  // ルートの style（Mermaid の max-width、PlantUML の大きさと地の色）を外す。地は 4 で塗る
  copy.removeAttribute("style");
  dropRings(copy); // 図の中のリンクの、フォーカスの枠（IMP-296）。CSS の無い画像の中では、黒く塗った四角になる
  if (!copy.hasAttribute("xmlns")) copy.setAttributeNS(XMLNS_NS, "xmlns", SVG_NS);

  // 3. data URL で読む
  const text = new XMLSerializer().serializeToString(copy);
  const img = new Image();
  img.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(text);
  await img.decode();

  // 4. canvas に描く。Fill なら先に、選んだ色のテーマの --canvas-default で塗る（値を書き写さない。DSP-010）
  //
  // **canvas は CPU で描かせる**（willReadFrequently: true。利用者の判断。4.126.0）。GPU の canvas は、W1（WebView2）の
  // 実機で WebView2 の GPU のプロセスが画像の大きさの十数倍のメモリを取った——2,800 万画素の 1x で MarkView 全体が
  // 2.3 GB を超えた（CPU の canvas では 631 MB。6,100 万画素でも 955 MB で、増えたのは画像の大きさほど。NFR-020 の
  // 例外の範囲）。保存は 1 回描いて PNG にするだけで GPU の得が無く、時間も変わらなかった（90.6.5 の PNG の上限の行。2026-12-07）。
  // **外さない**——ヘッドレスの Edge（DOM 検査。--disable-gpu）はもともと CPU で描くため、外しても検査の結果が
  // 変わらず、実機でしか気づけない（DOM 検査は引数を見る）。本文の表示とスクロールは今までどおり GPU を使う
  const canvas = document.createElement("canvas");
  canvas.width = size.width;
  canvas.height = size.height;
  try {
    const context = canvas.getContext("2d", { willReadFrequently: true });
    if (!context) throw new Error("The canvas is not available.");
    if (!options.transparent) {
      context.fillStyle = themeCanvasColor(classic ? "light" : options.colors);
      context.fillRect(0, 0, size.width, size.height);
    }
    context.drawImage(img, 0, 0, size.width, size.height);

    // 5. PNG にする（null や SecurityError は作れなかったとする）
    const blob = await new Promise((resolve, reject) => {
      try {
        canvas.toBlob(resolve, "image/png");
      } catch (error) {
        reject(error);
      }
    });
    if (!blob) throw new Error("The image could not be encoded.");

    // 6. base64 にする（data:image/png;base64, を除く）
    const url = await new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result));
      reader.onerror = () => reject(reader.error);
      reader.readAsDataURL(blob);
    });
    const comma = url.indexOf(",");
    if (comma < 0) throw new Error("The image could not be read.");
    return url.slice(comma + 1);
  } finally {
    // 手放す（大きな canvas はメモリを多く使う）
    canvas.width = 0;
    canvas.height = 0;
  }
}

// redraw は保存の色で描き直した svg の要素を返す（IMP-255 の手順 1・2）。Mermaid は SVG の文字列を DOMParser の
// text/html で読む（image/svg+xml で読むと、ラベルの中の &nbsp; などの HTML の実体参照で失敗しうる）。
async function redraw(options) {
  if (options.kind === "plantuml") return renderPlantUMLImage(options.source || "", options.colors === "dark");

  const text = await renderMermaidImage(options.source || "", options.colors);
  const svg = new DOMParser().parseFromString(text, "text/html").querySelector("svg");
  if (!svg) throw new Error("Mermaid did not return an SVG.");
  return svg;
}

// redrawWaveDrom は WaveDrom の図の SVG を保存の色で作り直し、svg の要素を返す（IMP-255, IMP-234。4.131.0）。文字列は
// DOMParser の image/svg+xml で読む（画面の DOM には入れない。MD-089）。大きさは width / height の属性（naturalSize）。
async function redrawWaveDrom(options) {
  const text = await renderWaveDromImage(options.source || "", options.colors, { transparent: options.transparent });
  const parsed = new DOMParser().parseFromString(text, "image/svg+xml");
  const svg = parsed.documentElement;
  if (parsed.querySelector("parsererror") || !svg || svg.localName !== "svg") throw new Error("WaveDrom did not return an SVG.");
  return svg;
}
