// diagramcolors.js — 図に当てる色の表（FR-073, DSP-275。4.169.0）。
//
// **値だけを持つ。** state も DOM も読まず、自前の他のモジュールを import しない（IMP-200）。使うのは mermaidstyle.js・
// pumlstyle.js（図に渡す設定の組み立て）と diagramstyle.js（枚の色の見本）。**値を変えたら DSP-275 の表と、描画スモークの
// 期待（scripts/smoke の stylePalette・styleGrays）を同じ変更で直す**——期待はここから読まない（UT-835）。

// palette は 1 組の色。box = 箱の地、border = 箱の枠、line = 線、inner = 箱の中の文字、outer = 箱の外の文字、
// container = ほかの部品を囲む入れ物（サブグラフ・パッケージなど）の地。**Mermaid には groundOf を通して渡す。**
const palette = (box, border, line, inner, outer, container = "transparent") => ({ box, border, line, inner, outer, container });

// 選べる 5 色。Light は Mermaid 13 の公式ページの 5 色（Emerald の線だけは枠と同じ色にした）、Dark は MarkView の値（DSP-275）。
//
// **Midnight の Light だけ、箱の中の文字（白）と外の文字（黒）が逆になる。** 入れ物の地を薄い色にするのもこの 1 つだけで、
// 使う側は「この組だけ、箱の中と外の文字の色が違う」ことを前提に、渡す値を分ける。
const COLORS = {
  indigo: {
    light: palette("#eef2ff", "#4f46e5", "#6366f1", "#1e1b4b", "#1e1b4b"),
    dark: palette("#23254a", "#8a8ff5", "#c7d2fe", "#e0e7ff", "#e0e7ff"),
  },
  emerald: {
    light: palette("#ecfdf5", "#059669", "#059669", "#064e3b", "#064e3b"),
    dark: palette("#06281f", "#34d399", "#6ee7b7", "#d1fae5", "#d1fae5"),
  },
  rose: {
    light: palette("#fff1f2", "#e0095f", "#e11d48", "#881337", "#881337"),
    dark: palette("#3b0a1d", "#fb7185", "#fda4af", "#ffe4e6", "#ffe4e6"),
  },
  amber: {
    light: palette("#fffbeb", "#d97706", "#d97706", "#78350f", "#78350f"),
    dark: palette("#33210a", "#fbbf24", "#fcd34d", "#fef3c7", "#fef3c7"),
  },
  midnight: {
    light: palette("#0f172a", "#38bdf8", "#0284c7", "#f8fafc", "#0f172a", "#e0f2fe"),
    dark: palette("#0f172a", "#38bdf8", "#38bdf8", "#f8fafc", "#f8fafc"),
  },
};

// COLOR_NAMES は選べる色の名前（枚に並べる順。UI-028）。保存する値と同じ（IMP-150）。
export const COLOR_NAMES = Object.keys(COLORS);

// colorsOf は色の名前と明暗から 1 組の色を返す。
export function colorsOf(name, dark) {
  return COLORS[name][dark ? "dark" : "light"];
}

// groundOf は、Mermaid の入れ物（サブグラフ・名前空間・複合状態）の地。透明の組では、画面の地の色（--canvas-default と同じ値）に
// する（DSP-275。4.336.0）——透明だと、入れ物の影が内側に透け、複合状態の下の角で枠が二重に見える（BUG-245）。
export function groundOf(c, dark) {
  if (c.container !== "transparent") return c.container;
  return dark ? "#0d1117" : "#ffffff";
}

// Mono（白黒）の色と、グラフの項目を見分ける灰色（DSP-275。4.177.0。利用者が候補の画像から選んだ）。
//
//   fills = 項目の地（円グラフ・タイムライン・マインドマップなど）。濃いものと薄いものを交互に並べ、隣り合う項目を
//           見分けやすくする。**どれも、その上に乗る文字（redux は #28253d、redux-dark は #cccccc）と 3 以上の
//           コントラスト比がある**
//   lines = 本文の地に直に描く線と棒（xychart・レーダー・ベン図）。地に沈まない濃さのもの
//   group / groupBorder = Mermaid の、ほかの部品を囲む入れ物（サブグラフ・名前空間・複合状態）の地と枠。渡さないと、
//           テーマの紫がかった地が残る（4.186.0。BUG-127）。PlantUML の入れ物（container）とは別の値
const MONO = {
  light: {
    ...palette("#ffffff", "#1f2328", "#1f2328", "#1f2328", "#1f2328"),
    group: "#f6f8fa",
    groupBorder: "#8c959f",
    fills: ["#9aa4ae", "#eaeef2", "#c4ccd4", "#7d8793", "#f6f8fa", "#b0b9c2", "#d8dee4", "#8b959f", "#ffffff", "#bac3cc", "#a5aeb8", "#e1e6eb"],
    lines: ["#8c959f", "#1f2328", "#57606a", "#7d8590", "#32383f", "#6e7781", "#424a53", "#848d97"],
  },
  dark: {
    ...palette("#0d1117", "#e6edf3", "#e6edf3", "#e6edf3", "#e6edf3"),
    group: "#161b22",
    groupBorder: "#8b949e",
    fills: ["#57606a", "#21262d", "#444c56", "#161b22", "#656d77", "#30363d", "#4d5561", "#1c2128", "#606872", "#373e47", "#2d333b", "#505962"],
    lines: ["#7d8590", "#f0f6fc", "#b1bac4", "#6e7681", "#d0d7de", "#8b949e", "#c9d1d9", "#a0a8b1"],
  },
};

// monoOf は Mono の色と灰色の並びを返す。
export function monoOf(dark) {
  return MONO[dark ? "dark" : "light"];
}
