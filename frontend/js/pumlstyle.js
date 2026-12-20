// pumlstyle.js — PlantUML の原文の見分け（FR-024, MD-083, MD-085, IMP-236）。
//
// **state.js も DOM も読まない純粋な関数だけを置く**（IMP-200）。描画スモーク（BR-054）が直接読めるようにするためである。

// usesTheme は、原文の行の頭に `!theme` があるかを返す（MD-083, IMP-236。BUG-104）。**真の図を描くときだけ、テーマの定義
// （vendor/plantuml/themes.js）を読む**（MD-085）。
//
// 行の頭の空白は許す。**大文字の `!THEME` は数えない**——処理系が構文エラーにする（同梱の 1.2026.10）。**`from` を伴うもの
// も数えない**——外から取り込む指令で、Go 側が拒んでおり（MD-084, IMP-119）、ここへは来ない。
export function usesTheme(lines) {
  return lines.some((line) => /^\s*!theme\b/.test(line) && !/\sfrom(\s|$)/i.test(line));
}
