// collectwave.js — 描画スモークテストのページ側で、WaveDrom の描画と大きさの見積もりの事実を集める
// （BR-054, E2E-109 の 14, UT-825。FR-150, MD-088, MD-089, NFR-030, IMP-234, DSP-274。4.133.0）。
//
// **ここでも判定しない。** 期待する色・文言・真偽は Go 側（wave.go / wavelimits.go）がリテラルで持つ。
// **本番の関数（lazy.js が再 export する wave.js の drawWaveDrom / redrawWaveDrom と、waveskin.js の
// exceedsLimits）をそのまま呼ぶ**——写しを持つと、写しだけが古くなる。

// PROBE は式で書いた原文（testdata/smoke.md）が代入する変数の名前。**実行されていなければ undefined のまま。**
const PROBE = "smokeWaveProbe";

const message = (error) => (error && error.message ? error.message : String(error));

// probeIsClean は描く前に、式が触る値が undefined であることを返す。変わったかどうかを、後で見分けるためである。
export const probeIsClean = () => window[PROBE] === undefined;

// hasWaveDrom は lazy.js が WaveDrom の描画の関数を持つかを返す（IMP-230, IMP-234）。
export const hasWaveDrom = (lazy) =>
  typeof lazy.ensureWaveDrom === "function" &&
  typeof lazy.drawWaveDrom === "function" &&
  typeof lazy.redrawWaveDrom === "function";

// collectWave は WaveDrom のブロックごとの事実を、文書の順で返す。blocks は図のブロックの一覧（collect.js の
// diagramBlocks）で、Go 側はその番号で由来を引く。
export function collectWave(root, blocks) {
  return [...root.querySelectorAll(".code-block[data-wavedrom]")].map((block) => {
    const holder = block.querySelector(".wavedrom-rendered");
    const images = holder ? [...holder.querySelectorAll("img")] : [];
    const image = images[0] || null;
    const line = block.querySelector(".wavedrom-error");
    const src = image ? image.getAttribute("src") || "" : "";

    return {
      block: blocks.indexOf(block),
      source: block.getAttribute("data-source") || "",
      images: images.length,
      src: src.slice(0, 32),
      width: image ? image.naturalWidth : 0,
      height: image ? image.naturalHeight : 0,
      error: line ? (line.textContent || "").trim() : "",
      // **図の器の中だけで数える**——右上のボタンの絵柄も svg である（IMP-228）。
      inlineSvg: holder ? holder.querySelectorAll("svg").length : 0,
      ...readDrawing(src),
    };
  });
}

const EMPTY_COLORS = { marks: [], text: "", styles: [] };
const CSS_RULE = /([^{}]+)\{([^}]*)\}/g;

// readDrawing は data: URL の SVG を解いて、色と曲線を返す。**画面の DOM には入れない**（DOMParser が作る別の文書の中だけで
// 読む）。
function readDrawing(src) {
  const svg = decodeSvg(src);
  const doc = svg ? new DOMParser().parseFromString(svg, "image/svg+xml") : null;
  if (!doc || doc.querySelector("parsererror")) return { colors: EMPTY_COLORS, curves: [] };
  return { colors: readColors(doc), curves: curvesOf(doc) };
}

const NUMBER = /-?\d*\.?\d+(?:e[-+]?\d+)?/gi;

// curvesOf は、矢印の線のうち曲線（`M x,y c …` の形）の、2 つの制御点と終わりの点を、始まりからの位置で返す（UT-825。
// BUG-130。4.187.0）。直線と折れ線は返さない。
function curvesOf(doc) {
  const out = [];
  for (const path of doc.querySelectorAll("path[id^='gmark_']")) {
    const curve = (path.getAttribute("d") || "").split(/\sc\s/)[1];
    if (!curve) continue;
    const [x1, y1, x2, y2, x, y] = (curve.match(NUMBER) || []).map(Number);
    const style = path.getAttribute("style") || "";
    out.push({ id: path.id, start: style.includes("marker-start"), end: style.includes("marker-end"), c1: [x1, y1], c2: [x2, y2], to: [x, y] });
  }
  return out;
}

// readColors は SVG の色を 3 つに分けて返す（UT-825。4.134.0）。
//
// **SVG の全体を文字として探さない。** 標準でない形のスキンは使われない規則（.info など）にもとの青を持ち、Dark では
// 線の色 #000 も #fff に置き換わる。どこに書いてある色かを分けないと、正しい実装で落ち、誤った実装が通る。
function readColors(doc) {
  const marks = [];
  let text = "";

  for (const style of doc.querySelectorAll("style")) {
    for (const [, selector, body] of (style.textContent || "").matchAll(CSS_RULE)) {
      const names = selector.split(",").map((name) => name.trim());
      const fill = declaration(body, "fill");

      // (a) マスと線の規則（.s1 など。番号はスキンで違う）。
      if (names.some((name) => /^\.s\d+$/.test(name))) {
        marks.push(...[fill, declaration(body, "stroke")].filter((value) => value !== ""));
      }
      // (b) 文字の規則。text の規則は 2 つ以上あるので、fill を持つ最後のものを見る。
      if (names.includes("text") && fill !== "") text = fill;
    }
  }

  // (c) 要素の style 属性（矢印の線の stroke と、marker の fill と、marker の中の線の stroke）。
  const styles = [...doc.querySelectorAll("[style]")].flatMap((element) => {
    const body = element.getAttribute("style") || "";
    return [declaration(body, "fill"), declaration(body, "stroke")].filter((value) => value !== "");
  });

  return { marks: unique(marks), text, styles: unique(styles) };
}

// declaration は宣言の並びから、名前がちょうど name のものの値を返す（後のものが勝つ。無ければ空）。
// **fill-opacity を fill と取り違えない。**
function declaration(body, name) {
  let value = "";
  for (const part of body.split(";")) {
    const at = part.indexOf(":");
    if (at > 0 && part.slice(0, at).trim().toLowerCase() === name) value = part.slice(at + 1).trim();
  }
  return value;
}

const unique = (values) => [...new Set(values)];

// decodeSvg は data: URL の中身を文字列に戻す。data: URL でなければ空。
function decodeSvg(src) {
  const comma = src.indexOf(",");
  if (!src.startsWith("data:") || comma < 0) return "";

  const body = src.slice(comma + 1);
  try {
    if (!/;base64$/i.test(src.slice(0, comma))) return decodeURIComponent(body);
    return new TextDecoder().decode(Uint8Array.from(atob(body), (char) => char.charCodeAt(0)));
  } catch {
    return "";
  }
}

// collectWaveDark は Dark に切り替えて描き直し、同じ事実を返す（DSP-274, IMP-243）。**終わったら Light に戻す**
// （図は Dark のまま。この後に見るのは画面の枠だけである）。
export async function collectWaveDark(lazy, state, root, blocks) {
  const app = document.getElementById("app");
  state.theme = "dark";
  app.dataset.theme = "dark";
  try {
    await lazy.redrawWaveDrom(root);
    return collectWave(root, blocks);
  } finally {
    state.theme = "light";
    app.dataset.theme = "light";
  }
}

// fillWaveProbe は描いた後に、式が触る値を書き込む。
export function fillWaveProbe(report) {
  report.wave.probe = window[PROBE] === undefined ? "" : String(window[PROBE]);
}

// collectWaveLimits は本番の waveskin.js の exceedsLimits と exceedsDrawn を、Go が渡した原文で呼ぶ（MD-088）。
//
// **見積もりを通った値は、そのまま WaveDrom に渡して図の木を作る**（IMP-234。exceedsLimits が、見積もりに使った数を値へ
// 書き戻している）。書き戻しを忘れると、ここから返ってこない（UT-825 の表の 24）。
//
// 原文は **本番と同じ JSON5.parse** に通す（Infinity と NaN は JSON で渡せない）。種類は本番の diagramKind で決める。
export async function collectWaveLimits(lazy, sources, report) {
  let skin = null;
  try {
    skin = await import("./js/waveskin.js");
  } catch (error) {
    report.waveLimits.error = message(error);
    return;
  }

  if (["exceedsLimits", "exceedsDrawn", "diagramKind"].some((name) => typeof skin[name] !== "function")) {
    report.waveLimits.error = "waveskin.js に exceedsLimits / exceedsDrawn / diagramKind がない（IMP-234 が未実装）";
    return;
  }

  if (!(await lazy.ensureWaveDrom()) || !window.JSON5 || !window.wavedrom) {
    report.waveLimits.error = "JSON5 か WaveDrom を読み込めない";
    return;
  }

  report.waveLimits.imported = true;
  report.waveLimits.results = sources.map((source) => {
    try {
      const value = window.JSON5.parse(source);
      const exceeds = skin.exceedsLimits(value, skin.diagramKind(value));
      if (exceeds !== false) return { value: bool(exceeds), drawn: null, error: "" };

      const tree = window.wavedrom.renderAny(0, value, { default: window.wavedrom.waveSkin.default }, false, false);
      return { value: false, drawn: bool(skin.exceedsDrawn(tree)), error: "" };
    } catch (error) {
      return { value: null, drawn: null, error: message(error) };
    }
  });
}

// bool は真偽値でなければ null にする（undefined を偽とみなさない。UT-825 の判定の 2）。
function bool(value) {
  return typeof value === "boolean" ? value : null;
}
