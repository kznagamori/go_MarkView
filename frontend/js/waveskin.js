// waveskin.js — WaveDrom の図の種類・大きさの見積もり・スキン・色の置き換え（FR-150, MD-088, DSP-274, IMP-234。4.131.0）。
//
// **純粋な関数だけを持ち、DOM に触れない。自前の他のモジュールを import しない**（IMP-200）。描画スモーク（BR-054）が
// 直接読んで、本番と同じ見積もりを確かめる（UT-825）。画面の色（矢印の上の文字の下敷き）は wave.js が読んで引数で渡す。
//
// **見積もりで止めるのは、WaveDrom の処理が途中で止められず、短い原文でも画面が固まるため**（MD-088）。

// 形（config.skin。MD-088）。**dark は形とみなさない**——明暗はアプリのテーマに従う。知らない名前は default。
export const SHAPES = ["default", "narrow", "narrower", "narrowerer", "lowkey"];

// 原文の長さの上限（文字。MD-088。4.137.0）。wave.js が JSON5 で読む前に見る。
export const MAX_SOURCE = 1000000;

// 大きさの上限（MD-088 の表。W1 と L1 で測って、図 1 枚で画面を止める時間を 2 秒以内に抑える値。4.137.0）。
// **値を変えたら、UT-825 の境界値と testdata/smoke.md・testdata/e2e/wavedrom.md の上限を超える原文も直す。**
const LIMITS = {
  parts: 10000, // 波形の部品の数
  side: 100000, // 図の幅と高さ（px。PlantUML と同じ。MD-083）
  bits: 4096, // ビットの配置のビット数
  lanes: 512, // ビットの配置の段数
  fields: 4096, // ビットの配置の欄の数
  labels: 20000, // ビットの配置のラベルの数
  nodes: 2000, // 論理回路の節の数
  drawn: 40000, // できた図の要素（配列）の数
};

// 見積もりの寸法（WaveDrom の標準の形。IMP-234）
const PART_WIDTH = 20; // 部品 1 つの幅
const LANE_HEIGHT = 30; // 信号 1 本の高さ

// 信号の長さを決める文字列（最も長いもの。MD-088。over と under は長さの 2 乗で遅くなる）
const LENGTH_KEYS = ["wave", "over", "under", "node"];

// Dark の矢印の線と先（DSP-274）
const DARK_ARROW = "#58a6ff";

// Mono（白黒の見た目。FR-073, DSP-275。4.169.0）の値。**色を 1 つも残さない**（4.177.0。利用者の判断）。
//
// INK は信号の名前と矢印（もとは青）の色。LIGHT_TO_GRAY は、幅の形（narrow など）を指定した図の置き換えの表で、灰色は lowkey の
// スキンの値。REG_* はビットの配置の欄の色（type 2〜7。WaveDrom が要素の style に書く色）と、その代わりに黒か白を塗る濃さ
// （type の無い欄の 0.1 / 0.12 と見分けられる値）。
const INK = { light: "#1f2328", dark: "#e6edf3" };
const LIGHT_TO_GRAY = {
  "#000": "#606060", "#000000": "#606060", // 線と塗り
  "#ffffb4": "#eaeaea", "#ffe0b9": "#d7d7d7", "#b9e0ff": "#c0c0c0", // データのマス 3 / 4 / 5
  "#ccfdfe": "#b0b0b0", "#cdfdc5": "#a0a0a0", "#f0c1fb": "#909090", "#f5c2c0": "#808080", // データのマス 6〜9
};

// LANE_MARKS は、上線と下線（over / under）の 2〜8 番の色（1 番は黒）。INK にする。
const LANE_MARKS = /\b(fill|stroke)\s*:\s*#(?:e90000|3edd00|0074cd|ff15db|af9800|00864f|a076ff)\b/gi;
const REG_TYPES = ["#ff0000", "#aaff00", "#00ffd5", "#ffbf00", "#00ff19", "#006aff"];
const REG_GRAYS = { light: [0.04, 0.16, 0.22, 0.28, 0.34, 0.4], dark: [0.05, 0.18, 0.24, 0.3, 0.36, 0.42] };

// Dark での色の置き換え（標準以外の形。DSP-274 の表）。**クラスの番号ではなく色の値で置き換える**——dark と narrowerer は
// 番号が 1 つずれており、番号で対応を取ると白地に白文字のマスができた（IMP-234）。短い形と長い形の両方を持つ。
const LIGHT_TO_DARK = {
  "#000": "#fff", "#000000": "#fff", // 線・文字
  "#606060": "#c9d1d9", // 補助の線
  "#fff": "#000", "#ffffff": "#000", // 塗り
  "#ffffb4": "#0010c0", "#ffe0b9": "#2d6500", "#b9e0ff": "#870500", // データのマス 3 / 4 / 5
  "#ccfdfe": "#007a80", "#cdfdc5": "#680066", "#f0c1fb": "#5f5f5f", "#f5c2c0": "#2e005e", // データのマス 6〜9
  "#eaeaea": "#1c2128", "#d7d7d7": "#2d333b", "#c0c0c0": "#373e47", "#b0b0b0": "#444c56", // lowkey の灰色
  "#a0a0a0": "#545d68", "#909090": "#636e7b", "#808080": "#768390",
};

// スキンの <style> の規則（セレクタと宣言）と、規則の中の色の宣言。**色は rgb( … ) の形でも書かれている**（narrowerer の 1 か所。
// 9 のマスが続くときに使われ、# の形だけを見ると Dark で薄い桃色が残った。4.177.0）
const RULE = /([^{}]+)\{([^}]*)\}/g;
const COLOR = /\b(fill|stroke|color)\s*:\s*(#[0-9a-f]+|rgb\([^)]*\))/gi;
// 信号の名前と矢印の青（Light と、dark の規則の値）
const BLUES = ["#0041c4", "#b8fffc"];
// マスと線の規則（.s1 など）。**dark のこの規則は足さない**（番号がずれている）
const MARK_RULE = /^\.s\d+$/;

// recolor が見る style 属性の形（WaveDrom 3.11.1 の出力。IMP-234）
const UNDERLAY = /^fill:(?:white|#fff|#ffffff|#1f1f1f);?$/i; // 矢印の上の文字の下敷き（render-label）
const GAP = /^fill:#(?:ffffff|1f1f1f)cc;stroke:none$/i; // 波形の切れ目（|）が下の線を隠す塗り（render-gaps）
const ARROW = /\b(fill|stroke)\s*:\s*#(?:00f|0000ff|0041c4)\b/gi; // 矢印の線（先の無い線は #00f）と、矢じりの定義
// WaveDrom が要素の style に書き込む黒（切れ目（gaps）の線・区分的な線（pw）・上線と下線（over / under）の 1 番の色）。
// **要素の style はスキンの <style> より強い**ため、WaveDrom の dark スキンでも黒のまま残り、暗い地では見えない
const BLACK = /\b(fill|stroke)\s*:\s*#(?:000|000000)\b/gi;

// isObject は値が普通のオブジェクト（JSON5 の {}）かを返す。配列と null は含めない。
function isObject(value) {
  return Object.prototype.toString.call(value) === "[object Object]";
}

// within は value が上限以下かを返す。**「上限以下である」を条件にする**——NaN と Infinity をすり抜けさせない
// （NaN > 上限 は偽になる。JSON5 は Infinity を数として読む。MD-088）。
function within(value, limit) {
  return value <= limit;
}

// readNumber は数と、数の形の文字列（"1e6"）だけを数として読む。ほかの値（配列・真偽値・空の文字列など）と読めない値は
// fallback とする（MD-088。4.137.0）。**読んだ数は値へ書き戻してから WaveDrom に渡す**——WaveDrom は場所ごとに違う読み方を
// し、bits が文字列だと足さずにつなげる。
function readNumber(value, fallback) {
  if ((typeof value !== "number" && typeof value !== "string") || value === "") return fallback;
  const number = Number(value);
  return Number.isNaN(number) ? fallback : number;
}

// lanesOf は signal の配列から信号（普通のオブジェクト）を、入れ子のグループの中まで集める（IMP-234）。**再帰ではなく
// 積み上げでたどる**——入れ子が数千段の原文で、見積もりそのものがスタックを使い切る（4.137.0）。
function lanesOf(list) {
  const lanes = [];
  const stack = [list];
  while (stack.length > 0) {
    for (const item of stack.pop()) {
      if (Array.isArray(item)) stack.push(item);
      else if (isObject(item)) lanes.push(item);
    }
  }
  return lanes;
}

// diagramKind は図の種類（'signal' | 'reg' | 'assign'）を返す。無い・空なら null（MD-088, IMP-234 の手順 2）。
//
// **WaveDrom の renderAny と同じ順に、真の値を持つ最初のキーで決める**（signal → assign → reg）。決めたキーが空でない配列で
// なければ null とする——別のキーで見積もり、WaveDrom が別のキーで描く食い違いを作らない。signal は入れ子のグループの中まで
// 見て、信号が 1 つも無ければ空とみなす。
export function diagramKind(value) {
  if (!isObject(value)) return null;

  for (const kind of ["signal", "assign", "reg"]) {
    if (!value[kind]) continue;
    const list = value[kind];
    if (!Array.isArray(list) || list.length === 0) return null;
    if (kind === "signal" && lanesOf(list).length === 0) return null;
    return kind;
  }
  return null;
}

// exceedsLimits は描く前の見積もりが MD-088 の上限を超えるかを返す（IMP-234 の手順 3）。**見積もりに使った数を value に
// 書き戻す**（4.137.0）——書き戻さずに渡すと、WaveDrom が別の数として読む。書き戻しても、ふつうの図の SVG は変わらない。
// kind は diagramKind の結果。config が普通のオブジェクトでなければ、空のオブジェクトに置き換える。
export function exceedsLimits(value, kind) {
  if (!isObject(value.config)) value.config = {};
  const config = value.config;

  if (kind === "signal") return signalExceeds(value.signal, config);
  if (kind === "reg") return regExceeds(value.reg, config);
  return assignExceeds(value.assign);
}

// signalExceeds は波形の見積もり（MD-088, IMP-234）。部品の数は、信号ごとの「最も長い文字列の長さ × 2 × period ×
// hscale」の合計に、左へ隠れる部品（phase × 2 ＋ hbounds の始まり × 2。負なら 0）を足したもの。
function signalExceeds(signal, config) {
  // hscale は WaveDrom と同じく 1〜100 に丸める
  config.hscale = Math.min(100, Math.max(1, Math.round(readNumber(config.hscale, 1))));

  // hbounds は 2 つの数でなければ消す。始まりは全部の信号の phase に足される（負の始まりは 0）
  const bounds = Array.isArray(config.hbounds) && config.hbounds.length === 2 ? config.hbounds.map((x) => readNumber(x, 0)) : null;
  if (bounds) config.hbounds = bounds;
  else delete config.hbounds;
  const hidden = bounds && Math.floor(bounds[0]) < Math.ceil(bounds[1]) ? Math.max(0, 2 * Math.floor(bounds[0])) : 0;

  const lanes = lanesOf(signal);
  let parts = 0;
  let longest = 0;
  for (const lane of lanes) {
    // **period の 1 より小さい値は、見積もりだけで丸め、WaveDrom へは書かれた値を渡す**（period: 0.5 は使われる書き方。
    // 0 は WaveDrom も 1 と読む）。phase は WaveDrom が隠れる部品を 1 つずつ取り除くループを回す数
    lane.period = readNumber(lane.period, 1) || 1;
    lane.phase = readNumber(lane.phase, 0);

    let length = 0;
    for (const key of LENGTH_KEYS) {
      if (typeof lane[key] === "string") length = Math.max(length, lane[key].length);
    }
    // **下限を割る値は下限に丸めてから足す**——負の値と大きな値を並べて合計を小さく見せる書き方を通さない
    const own = length * 2 * Math.max(1, lane.period) * config.hscale;
    parts += own + Math.max(0, lane.phase * 2 + hidden);
    longest = Math.max(longest, own);
  }

  return !(within(parts, LIMITS.parts) && within(longest * PART_WIDTH, LIMITS.side) && within(lanes.length * LANE_HEIGHT, LIMITS.side));
}

// regExceeds はビットの配置の見積もり（MD-088, IMP-234）。ビット数は config.bits があればそれと欄の合計の大きい方、
// 高さは vspace（無ければ（attr の数の最大 ＋ 4）× fontsize）× lanes、幅は hspace。
function regExceeds(reg, config) {
  const fields = reg.filter(isObject);
  // 欄の bits は 0 に丸めて書き戻す（文字列の "99" を 5 つ並べると、WaveDrom は足さずにつなげて 99 億ビットと読む）
  for (const field of fields) field.bits = Math.max(0, readNumber(field.bits, 0));
  const total = fields.reduce((sum, field) => sum + field.bits, 0);

  // config.bits は欄の合計を上書きする。1 未満なら消す
  const given = Math.round(readNumber(config.bits, 0));
  if (given >= 1) config.bits = given;
  else delete config.bits;
  const bits = given >= 1 ? given : total;

  const lanes = Math.max(1, Math.round(readNumber(config.lanes, 1)));
  config.lanes = lanes;
  config.hspace = readNumber(config.hspace, 800);
  if ("vspace" in config) config.vspace = readNumber(config.vspace, 0);
  if ("fontsize" in config) config.fontsize = readNumber(config.fontsize, 14);

  // 段の高さ（WaveDrom と同じく、6 未満の fontsize は 14）。attr の数は欄の数の上限までで数える（超えれば欄の数で止まる）
  const fontsize = readNumber(config.fontsize, 14);
  let attrs = 0;
  for (const field of fields.slice(0, LIMITS.fields)) attrs = Math.max(attrs, attrCount(field.attr));
  const tall = config.vspace || (attrs + 4) * (fontsize >= 6 ? fontsize : 14);

  return !(
    within(Math.max(bits, total), LIMITS.bits) &&
    within(lanes, LIMITS.lanes) &&
    within(fields.length, LIMITS.fields) &&
    within(regLabels(fields, config, bits, lanes), LIMITS.labels) &&
    within(config.hspace, LIMITS.side) &&
    within(tall * lanes, LIMITS.side)
  );
}

// attrCount は欄の attr が出す行の数（配列なら要素の数）。
function attrCount(attr) {
  if (Array.isArray(attr)) return attr.length;
  return attr === undefined ? 0 : 1;
}

// regLabels はビットの配置のラベルの数（MD-088）。**またがる段の数だけ出るので、段ごとに数える。** 欄の name と attr
// （配列なら 1 つずつ）と、段の左右の config.label。
function regLabels(fields, config, bits, lanes) {
  const perLane = Math.max(1, Math.ceil(bits / lanes));
  let labels = 0;
  let at = 0;
  for (const field of fields) {
    const span = Math.min(lanes, Math.floor(Math.max(at, at + field.bits - 1) / perLane) - Math.floor(at / perLane) + 1);
    at += field.bits;
    let weight = labelWeight(field.name, field.bits);
    for (const item of Array.isArray(field.attr) ? field.attr : [field.attr]) weight += labelWeight(item, field.bits);
    labels += span * weight;
  }
  if (isObject(config.label)) labels += lanes * (labelWeight(config.label.left, 1) + labelWeight(config.label.right, 1));
  return labels;
}

// labelWeight はラベル 1 つの重み。数値のラベルは 1 ビットに 1 文字ずつ出るのでビットの数、文字のラベルは 1 に 100 文字
// ごとに 1 を足した数（MD-088）。
function labelWeight(label, bits) {
  if (typeof label === "number") return Math.max(1, bits);
  return 1 + Math.floor((typeof label === "string" ? label.length : 0) / 100);
}

// assignExceeds は論理回路の見積もり（MD-088）。assign の配列の要素を、入れ子の配列とその中の要素まで 1 つずつ数える。
function assignExceeds(assign) {
  let nodes = 0;
  const stack = [assign];
  while (stack.length > 0) {
    for (const item of stack.pop()) {
      nodes += 1;
      if (nodes > LIMITS.nodes) return true;
      if (Array.isArray(item)) stack.push(item);
    }
  }
  return false;
}

// exceedsDrawn はできた図の木（renderAny の戻り値）の幅・高さ・要素の数が上限を超えるかを返す（IMP-234 の手順 5。
// 4.137.0）。**見積もりに入らないもの——矢印の本数・信号の名前の長さ・上線の数——をここで止める。** 図の木を作るまでは
// 軽く、時間がかかるのは img に入れた後である。
export function exceedsDrawn(tree) {
  const head = Array.isArray(tree) && isObject(tree[1]) ? tree[1] : {};
  if (!(within(head.width, LIMITS.side) && within(head.height, LIMITS.side))) return true;

  let count = 0;
  const stack = [tree];
  while (stack.length > 0) {
    const node = stack.pop();
    count += 1;
    if (count > LIMITS.drawn) return true;
    for (const child of node) if (Array.isArray(child)) stack.push(child);
  }
  return false;
}

// monoShape は、見た目が Mono のときの波形の形を返す（MD-088, MD-092, IMP-234。4.169.0）。**幅の形は原文に従い**（幅が意味を
// 持つことがある）、指定が無ければ lowkey（灰色の形。幅は標準と同じ）にする。
export function monoShape(shape) {
  return shape === "default" ? "lowkey" : shape;
}

// skinFor は形（SHAPES のどれか）とテーマ（'light' | 'dark'）からスキンを作る（MD-088, DSP-274, IMP-234）。skins は
// 標準（window.wavedrom.waveSkin）と同梱の 5 つ（window.WaveSkin）を合わせたもの。mono なら、色を灰色に置き換えてから
// （lowkey はもともと灰色なので、信号の名前の青だけ）、Dark の表を当てる（DSP-275。4.169.0）。**shape は monoShape を通した
// もの**を渡す。
//
// **写しを返す**——WaveDrom はスキンの <style> と <defs> の要素をそのまま図の木に入れ、recolor がそれを書き換える。写さないと
// Dark で描いた矢じりの色が、後から Light で描く図に残る。
//
//   - Light: 形のスキンのまま
//   - Dark の標準の形: WaveDrom の dark スキンのまま（形は標準と同じ）
//   - Dark のほかの形: <style> の色の値を置き換えの表で置き換え、dark の文字と見出しの規則（.s + 番号の形でないもの）を
//     後ろに足す。ほかの形のスキンは文字の色を指定しておらず、足さないと信号の名前が黒いまま残る
export function skinFor(shape, theme, skins, mono = false) {
  const dark = theme === "dark";
  if (!dark && !mono) return structuredClone(skins[shape]);
  if (dark && shape === "default") return structuredClone(skins.dark);

  const skin = structuredClone(skins[shape]);
  const at = styleIndex(skin);
  let rules = skin[at][2];
  if (mono && shape !== "lowkey") rules = recolorRules(rules, (color, name) => (name === "color" ? null : LIGHT_TO_GRAY[color]));
  if (dark) {
    rules = recolorRules(rules, (color) => LIGHT_TO_DARK[color]);
    for (const [rule, selector] of skins.dark[styleIndex(skins.dark)][2].matchAll(RULE)) {
      if (!MARK_RULE.test(selector.trim())) rules += rule;
    }
  }
  if (mono) rules = recolorRules(rules, (color) => (BLUES.includes(color) ? INK[theme] : null));
  skin[at] = [skin[at][0], skin[at][1], rules];
  return skin;
}

// styleIndex はスキン（['svg', {…}, ['style', {…}, 規則], ['defs', …], …]）の <style> の位置を返す。
function styleIndex(skin) {
  return skin.findIndex((item) => Array.isArray(item) && item[0] === "style");
}

// recolorRules はスキンの規則の色を置き換える。swap は #rrggbb（書かれたまま短い形もある）と宣言の名前から新しい色を返し、
// 変えない色（表に無いもの）では空を返す（DSP-274, DSP-275）。
function recolorRules(rules, swap) {
  return rules.replace(RULE, (rule, selector, body) => {
    const swapped = body.replace(COLOR, (declaration, name, color) => {
      const to = swap(hexColor(color), name.toLowerCase());
      return to ? `${name}:${to}` : declaration;
    });
    return `${selector}{${swapped}}`;
  });
}

// hexColor は rgb( … ) の形の色を #rrggbb にする。# の形は小文字にするだけ。
function hexColor(color) {
  const parts = /^rgb\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*\)$/i.exec(color);
  if (!parts) return color.toLowerCase();
  return "#" + parts.slice(1).map((part) => Number(part).toString(16).padStart(2, "0")).join("");
}

// recolor はできた図の木の、地・下敷き・矢印の色を直す（DSP-274, IMP-234）。木をそのまま書き換える。
//
//   - 地の矩形（g#waves_<n> の直下の rect）は塗らない（fill: none）。図の地にはページの色を見せる
//   - 矢印の上の文字の下敷きと、波形の切れ目が下の線を隠す塗りは、canvas（テーマの --canvas-default の値）で塗る。
//     canvas が null なら塗らない（PNG 保存の Transparent。IMP-255）
//   - Dark では、矢印の線と矢じり（#0041c4 と、先の無い線の #00f）を DSP-274 の色にし、要素の style に書き込まれた黒の
//     線を、置き換えの表（DSP-274）と同じく #fff にする
//   - mono なら、矢印と上線・下線を文字と同じ黒か白に、ビットの配置の欄の色（type）を黒か白の濃淡にする（DSP-275。4.177.0）
//
// **画面の色の値を、ここに書き写さない**（canvas は wave.js が見本の要素の計算後の値から読む）。
export function recolor(tree, theme, canvas, mono = false) {
  const stack = [[tree, ""]];
  while (stack.length > 0) {
    const [node, parentId] = stack.pop();
    const attrs = isObject(node[1]) ? node[1] : null;
    if (attrs && typeof attrs.style === "string") attrs.style = restyle(node[0], attrs.style, parentId, theme, canvas, mono);

    const id = attrs && typeof attrs.id === "string" ? attrs.id : "";
    for (const child of node) if (Array.isArray(child)) stack.push([child, id]);
  }
}

// restyle は要素 1 つの style 属性を直す（recolor の規則）。
function restyle(tag, style, parentId, theme, canvas, mono) {
  const dark = theme === "dark";
  if (tag === "rect" && parentId.startsWith("waves_")) return "stroke:none;fill:none";
  if (UNDERLAY.test(style)) return canvas ? `fill:${canvas};` : "fill:none;";
  if (GAP.test(style)) return canvas ? `fill:${canvas};fill-opacity:0.8;stroke:none` : "fill:none;stroke:none";
  if (mono) {
    const type = REG_TYPES.findIndex((color) => style.includes(`fill:${color}`));
    if (type >= 0) style = style.replace(/fill-opacity:[\d.]+/, `fill-opacity:${REG_GRAYS[theme][type]}`).replace(`fill:${REG_TYPES[type]}`, "fill:#000");
    for (const colored of [ARROW, LANE_MARKS]) style = style.replace(colored, (declaration, name) => `${name}:${INK[theme]}`);
  }
  if (!dark) return style;
  return style.replace(ARROW, (declaration, name) => `${name}:${DARK_ARROW}`).replace(BLACK, (declaration, name) => `${name}:${LIGHT_TO_DARK["#000"]}`);
}
