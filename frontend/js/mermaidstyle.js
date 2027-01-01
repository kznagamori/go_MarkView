// mermaidstyle.js — Mermaid に渡す設定の組み立てと、図が自分で指定した見た目の見分け（FR-073, MD-092, DSP-275, IMP-235。
// 4.169.0 で lazy.js から分けた）。
//
// **state も DOM も読まない純粋な関数だけとし、import してよいのは diagramcolors.js だけ**（IMP-200）。値は引数で受ける。
// 呼び出し側（lazy.js）が、図 1 枚ごとに mermaid.initialize へ渡す。**initialize は、呼ぶたびに前の設定をすべて置き換える。**

import { colorsOf, groundOf, monoOf } from "./diagramcolors.js";

// GitHub の図（Mermaid 12 の neo）に寄せる設定（IMP-231, DSP-024。4.168.0）。GitHub view と、見た目の設定が GitHub のときに
// 使う。**値は DSP-024 の表と対で直す**（GitHub が変わったら追いかけるのは GitHub view だけ。MD-002）。
//
// Mermaid 13 には 12 の neo と同じ見た目が無い（look の指定が無くなった）。12 の配色のテーマ（classic / classic-dark）に、
// 12.4.1 の neo と並べて測った値を足す。**合わせられない所は MD-003 の 2 つ目の表に挙げてある**（シーケンス図の行の間隔ほか）。
const GITHUB_DIAGRAM = {
  fontFamily: '"trebuchet ms", verdana, arial, sans-serif', // 12 の既定の書体。13 の既定は Arimo・Arial
  flowchart: { diagramPadding: 48, curve: "basis" },
  sequence: { diagramMarginY: 40, height: 80 },
  er: { diagramPadding: 8, entityPadding: 9.4 },
  gantt: { useWidth: 1200 },
  pie: { useWidth: 1200 },
};
const GITHUB_VARIABLES = {
  arrowheadGap: 4,
  arrowheadLength: 10.5,
  arrowheadWidth: 12.78,
  circleArrowheadSize: 14,
  circleArrowheadGap: 3.15,
  crossArrowheadSize: 10.4,
  crossArrowheadGap: 2.96,
  nodePaddingX: 16,
  nodePaddingY: 12,
  stadiumPaddingX: 40,
  stadiumPaddingY: 24,
  hexagonPaddingX: 70,
  hexagonPaddingY: 32,
  hexagonSlant: 3.5,
  doubleCircleGap: 12,
  doubleCirclePadding: 16,
  circlePadding: 16,
  circleMinDiameter: 44,
  subroutinePaddingX: 28,
  subroutinePaddingY: 12,
  cylinderPaddingX: 24,
  cylinderPaddingY: 24,
  oddPaddingX: 42,
  oddPaddingY: 24,
  actorRadius: 6,
  dropShadow: "drop-shadow(1px 2px 2px rgb(185 185 185))",
};
const GITHUB_LIGHT = { edgeLabelBackground: "rgba(232, 232, 232, 0.5)" };
const GITHUB_DARK = { edgeLabelBackground: "rgba(88, 88, 88, 0.5)", useGradient: true }; // Dark は枠がグラデーションになる

// どの見た目でも渡す設定（IMP-231）。
const COMMON = {
  startOnLoad: false,
  securityLevel: "strict", // MD-081。図の定義からスクリプトやクリックハンドラを実行させない
  htmlLabels: true, // ラベルに書いた HTML（<span>・表など）を描く。13 の既定は false で、タグが文字のまま出る
  // 色を決まった値で書かせる。既定では var(--mermaid-…) と color-mix() になり、SVG を画面の外で画像に読む PNG 保存
  // （IMP-255）と、色を比べる描画スモーク（UT-816・UT-835）の前提が崩れる
  output: { cssVariables: false },
};

// Default のテーマの書体。**Mono（redux）に渡す**——redux が求める Recursive は同梱しておらず、渡さないと環境の書体に落ちる
// （MD-092）。
const DEFAULT_FONT = 'Arimo, Arial, "Liberation Sans", Helvetica, sans-serif';

// CHART_TYPES は、色で項目や領域を見分ける図の種類（mermaid.parse が返す diagramType。MD-092, IMP-235）。**色の並びを渡さない**
// （渡すと、円グラフの項目がすべて同じ色になる）。知らない種類は箱の図として扱う。
export const CHART_TYPES = new Set([
  "pie", "xychart", "sankey", "quadrantChart", "journey", "timeline", "mindmap", "gitGraph", "gantt",
  "radar", "treemap", "venn", "cynefin", "wardley", "eventmodeling", // 4.177.0。領域や項目の色に意味がある
]);

// LINE_CHARTS は、項目を本文の地に直に（線と透ける塗りで）描くグラフ。Mono では、薄い灰色が地に沈むので、線の並びを渡す。
const LINE_CHARTS = new Set(["radar", "venn"]);

// FLOW_TYPES は、サブグラフの地と枠を、色の並びから取る図（フローチャートと状態遷移図。IMP-235）。
const FLOW_TYPES = /^(flowchart|graph|state)/;

// C4 の図の部品。種類ごとに決まった色を持つので、1 つずつ渡す。
const C4_PARTS = ["Person", "ExternalPerson", "System", "ExternalSystem", "Container", "ExternalContainer", "Component", "ExternalComponent"];

const twelve = (value) => Array(12).fill(value);

// hasOwnStyle は、図が自分で見た目を指定しているかを返す（MD-092）。parsed は mermaid.parse の戻り値（構文エラーなら偽）。
// `---` の config: も `%%{init: …}%%` も config に入る。**1 つの部品だけの指定（style / classDef）は数えない。**
export function hasOwnStyle(parsed) {
  const config = parsed && parsed.config;
  return Boolean(config) && ["theme", "themeVariables", "themeCSS", "look"].some((key) => config[key] !== undefined);
}

// effectiveStyle は、設定（{ style, color }）と、GitHub view の間か・図が自分で見た目を指定しているかから、使う見た目を決める
// （FR-073, MD-092）。**GitHub は図の指定を見分けない**（GitHub view と同じ。図の指定はその上に重なる）。
export function effectiveStyle({ style, color }, gitHubView, own) {
  if (gitHubView || style === "github") return { style: "github", color: "" };
  if (own) return { style: "default", color: "" };
  return { style, color: style === "default" ? color : "" };
}

// needsParse は、描く前に図の種類と自分の指定を調べる必要があるかを返す（IMP-235）。**色なしの Default と GitHub では調べない**
// ——どちらも、図が書いた指定が元から勝つ。今までの表示の速さも変わらない。
export function needsParse({ style, color }) {
  return style !== "github" && (style !== "default" || color !== "");
}

// mermaidConfig は mermaid.initialize の設定を組み立てる（IMP-231, IMP-235）。本文の描画・描き直し・PNG 保存のための描き直しの
// すべてがこれを使う。type は図の種類（調べていなければ空文字）。
//
// **色なしの Default では、見た目に関わる設定を渡さない**（MD-080, DSP-270。利用者の判断）。渡すのはテーマの名前だけで、書体・
// 線の形・余白・影は Mermaid 13 の既定のまま。黙って変わったことには、描画スモーク（UT-816）で気づく。
//
// flat は、GitHub の Dark のグラデーションを使わずに描くか（URL を付けたノードの枠の色を写す元。lazy.js の renderOnce。4.322.0）。
export function mermaidConfig({ dark, style, color, type = "", flat = false }) {
  if (style === "github") {
    return {
      ...COMMON,
      ...GITHUB_DIAGRAM,
      theme: dark ? "classic-dark" : "classic",
      themeVariables: { ...GITHUB_VARIABLES, ...(dark ? GITHUB_DARK : GITHUB_LIGHT), ...(flat ? { useGradient: false } : {}) },
    };
  }
  if (style === "classic") return { ...COMMON, theme: dark ? "classic-dark" : "classic" };
  if (style === "mono") {
    return { ...COMMON, theme: dark ? "redux-dark" : "redux", fontFamily: DEFAULT_FONT, themeVariables: monoVariables(monoOf(dark), type) };
  }

  const base = { ...COMMON, theme: dark ? "dark" : "default" };
  return color === "" ? base : { ...base, themeVariables: colorVariables(colorsOf(color, dark), type, dark) };
}

// labelFixes は、変数では色を分けられない文字の直し方（{ selector, color, outside } の並び）を返す（IMP-235。4.177.0）。描いた
// 後に、器の中の文字へ当てる（lazy.js）。outside が真のものは、箱の外にある文字だけに当てる（lazy.js の isOutsideLabel）。**要るのは、箱の中と外の文字の色が違う Midnight の Light だけ**で、ほかでは空を返す。
//
//   - 箱の外に出る名前（シーケンス図の人型とデータベースの下の名前・クラス図の多重度と丸いインターフェース・ZenUML の題）と、
//     フローチャートの箱の無い形（text・brace など）と絵の下の名前は、箱の中の文字と同じ変数を使うため、白い地に白で出る
//   - 特性要因図（ishikawa）の頭と大骨の箱の中の文字は、箱の外の文字と同じ変数を使うため、濃い地に濃い色で出る
export function labelFixes({ dark, style, color, type = "" }) {
  if (style !== "default" || color === "") return [];
  const c = colorsOf(color, dark);
  if (c.inner === c.outer) return [];
  const fixes = [
    { selector: ".actor-man .html-label, .participant-database .html-label, .edgeTerminals .html-label, .zenuml-title", color: c.outer },
    { selector: ".ishikawa-head-label, .ishikawa-head-label .html-label, .ishikawa-label.cause .html-label", color: c.inner },
  ];
  if (/^class/.test(type)) fixes.push({ selector: ".node.interface .html-label", color: c.outer });
  if (/^(flowchart|graph)/.test(type)) fixes.push({ selector: ".node .html-label", color: c.outer, outside: true });
  return fixes;
}

// colorVariables は、選んだ色を当てる変数（IMP-235 の表）。**図の種類で分ける**——箱の図に渡す値をグラフに渡すと、軸の文字や
// 枝の名前が地に沈む。
function colorVariables(c, type, dark) {
  // critTextColor は、ガントの「急ぎ」の帯（赤いまま残す）の上の文字。箱の外の色だと、赤い地で読みにくい色がある
  if (CHART_TYPES.has(type)) return { textColor: c.outer, titleColor: c.outer, critTextColor: "#ffffff" };

  const flow = FLOW_TYPES.test(type);
  const ground = groundOf(c, dark); // 入れ物の地。透明のままだと、影が内側に透ける（BUG-245）
  return {
    ...boxVariables(c),
    mainBkg: c.box,
    nodeBorder: c.border,
    lineColor: c.line,
    textColor: c.outer,
    titleColor: c.outer,
    nodeTextColor: c.inner,
    primaryTextColor: c.inner,
    classText: c.inner, // 省くと、Midnight の Light でクラス図の文字が箱の地と同じ色になる
    requirementTextColor: c.inner,
    clusterBkg: ground,
    clusterBorder: c.line,
    compositeBackground: ground,
    compositeTitleBackground: ground,
    altBackground: ground, // 複合状態の中の複合状態。省くと、そこだけテーマの地が残る（BUG-131）
    signalColor: c.line,
    actorLineColor: c.line,
    signalTextColor: c.outer,
    loopTextColor: c.outer,
    labelBoxBorderColor: c.border,
    packetLabelColor: c.inner,
    jsonStringColor: c.outer, // JSON の値の行は、箱の地ではなく本文の地に乗る
    // 図の種類ごとの色分けの並び。渡さないと、シーケンス図・クラス図・ER 図に色分けが残る。**フローチャートと状態遷移図は、
    // サブグラフの色をこの並びから取る**（clusterBkg より先）ので、値を変える
    borderColorArray: twelve(flow ? c.line : c.border),
    bkgColorArray: twelve(flow ? ground : c.box),
  };
}

// boxVariables は、テーマの色と別に決まった色を持つ部品——Note・シーケンス図の番号・C4 の図・構文図（railroad）——を、箱の
// 色にそろえる変数。選んだ色でも Mono でも渡す（渡さないと、Note が黄色、C4 が青のまま残る）。
function boxVariables(c) {
  const out = {
    noteBkgColor: c.box,
    noteBorderColor: c.border,
    noteTextColor: c.inner,
    sequenceNumberColor: c.box, // autonumber の番号。線の色の丸の上に乗る
    c4ElementTextColor: c.inner,
    c4ElementAltTextColor: c.inner,
    c4RelationColor: c.line,
    c4BoundaryColor: c.line,
    railroadLineColor: c.line,
    railroadRuleNameColor: c.outer,
  };
  for (const part of ["Terminal", "NonTerminal"]) {
    out[`railroad${part}Fill`] = c.box;
    out[`railroad${part}Stroke`] = c.border;
    out[`railroad${part}TextColor`] = c.inner;
  }
  for (const part of C4_PARTS) {
    out[`c4${part}BgColor`] = c.box;
    out[`c4${part}BorderColor`] = c.border;
  }
  return out;
}

// monoVariables は、白黒の見た目（redux / redux-dark）に足す変数（DSP-275）。箱の図はテーマのままで白黒なので、テーマの色と
// 別に決まった色を持つ部品と、**入れ物（サブグラフ・名前空間・複合状態）の地と枠**だけを渡す——入れ物の地は、テーマのままでは
// 紫がかる（Dark は #1e1a2e と #16141f。BUG-127）。複合状態の枠だけを変える変数は Mermaid 13 に無く、テーマの線の色のまま。
function monoVariables(c, type) {
  if (CHART_TYPES.has(type)) return grayVariables(c, type);
  // JSON の図の、値の種類ごとの色（文字）
  const json = Object.fromEntries(["Key", "String", "Number", "Boolean", "Null"].map((kind) => [`json${kind}Color`, c.outer]));
  const groups = {
    clusterBkg: c.group,
    clusterBorder: c.groupBorder,
    compositeBackground: c.group,
    compositeTitleBackground: c.group,
    altBackground: c.group,
  };
  return { ...boxVariables(c), ...json, ...groups };
}

// grayVariables は、グラフの項目を灰色の濃淡で見分けさせる変数（MD-092, DSP-275。4.177.0）。**グラフごとに色の出どころが違う**
// ため、同じ並びをそれぞれの名前で渡す（その図に無い名前は使われない）。**サンキーの項目の色は Mermaid に書き込まれていて、
// 変数では替えられない**（色が残る。利用者向け文書に書く）。
function grayVariables(c, type) {
  const { fills, lines, line: ink, box } = c;
  const scale = LINE_CHARTS.has(type) ? lines : fills;
  const out = {
    bkgColorArray: fills,
    // 円グラフ: 塗りを透かさない（既定の 0.7 では、凡例の見本と違う濃さになる）。項目と凡例に細い枠を付ける
    pieOpacity: 1,
    pieStrokeColor: ink,
    pieOuterStrokeColor: ink,
    pieLegendStrokeWidth: 1,
    xyChart: { plotColorPalette: lines.join(",") },
    radarGraticuleColor: ink,
    quadrant1Fill: fills[1],
    quadrant2Fill: fills[0],
    quadrant3Fill: fills[1],
    quadrant4Fill: fills[0],
    // ジャーニーの顔・ガントの「急ぎ」と今日の線
    faceColor: box,
    critBkgColor: fills[0],
    critBorderColor: ink,
    todayLineColor: ink,
    // イベントモデリング（命令・出来事・読み取りなどの箱）
    emUiFill: box,
    emProcessorFill: fills[1],
    emReadModelFill: fills[2],
    emCommandFill: fills[3],
    emEventFill: fills[0],
    // クネビン（5 つの領域と崖）・ウォードリーの地図の矢印
    cynefinComplexBg: fills[1],
    cynefinComplicatedBg: fills[2],
    cynefinChaoticBg: fills[0],
    cynefinClearBg: fills[3],
    cynefinConfusionBg: box,
    cynefinCliffColor: ink,
    wardleyEvolutionColor: ink,
  };
  for (const part of ["Ui", "Processor", "ReadModel", "Command", "Event"]) out[`em${part}Stroke`] = ink;
  for (let i = 0; i < 12; i += 1) {
    out[`pie${i + 1}`] = fills[i];
    out[`pieStroke${i + 1}`] = ink;
    out[`cScale${i}`] = scale[i % scale.length];
    out[`fillType${i}`] = fills[i];
    out[`actor${i}`] = lines[i % lines.length];
    out[`venn${i + 1}`] = scale[i % scale.length];
  }
  // Git グラフは、枝の名前の地を色の並びの「枠」から取る。ほかのグラフでは、その値が箱の枠になる
  if (type !== "gitGraph") out.borderColorArray = twelve(ink);
  return out;
}
