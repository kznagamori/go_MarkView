// theme.js — テーマの適用と切り替え（FR-070, FR-071, IMP-243, DSP-011）。
//
// 切り替えは #app の data-theme 属性のみで行う。要素の再生成や本文の
// 再変換を伴わない（UI-105）。これにより DSP-370 が求める維持（スクロール
// 位置・検索状態・ツリー・アウトライン・倍率）は、何もしなくても成り立つ。
// **明示的に引き直すのは Mermaid だけである**（IMP-231）。
//
// **prefers-color-scheme を見ない。** OS 設定の反映は起動時に Go 側が
// 解決した値で行う（FR-071, IMP-303, IMP-175）。両方に反応させると、
// 設定値と OS 設定が食い違ったときに表示が揺れる。

import { S } from "./strings.js";
import { state, saveConfig } from "./state.js";
import { setTip } from "./toolbar.js";
import { switchPictures } from "./decorate.js";
import { redrawDiagrams, startDrawing } from "./lazy.js";
import { requestLineNumbers } from "./linenumbers.js";
import { closePngPanel, isPngSaving } from "./pngpanel.js";
import { keepReadingPosition } from "./readpos.js";
import { $, withoutTransitions } from "./util.js";

// applyTheme はテーマを画面へ反映する。値は "light" | "dark"。
//
// **設定へ保存しない。** 起動時の適用と切り替え時の適用を同じ関数で行い、
// 保存するかどうかは呼び出し側が決める。起動時にここが保存すると、
// 利用者が選んでいないテーマが記録されてしまう（FR-071）。
export function applyTheme(theme) {
  const resolved = theme === "dark" ? "dark" : "light";
  state.theme = resolved;

  const app = $("app");

  // **切り替えの瞬間だけトランジションを止める**（DSP-011）。
  //
  // ツールバーのボタンはホバーの背景を 80ms でフェードさせる（DSP-050）。
  // その指定があると、テーマを切り替えたときに ON のトグルの背景だけが
  // 80ms かけて追いつき、他の要素から遅れる（実機で確認）。DSP-011 は
  // 「テーマ切り替えは即時に完了させる」と定めているため、属性を変える
  // 前後を挟んで無効にする（util.js の withoutTransitions。GitHub view も同じ。IMP-269）。
  withoutTransitions(() => app.setAttribute("data-theme", resolved));

  // アイコンとツールチップは**切り替え先**を示す（IMP-203, UI-024）。
  const button = $("btn-theme");
  button.querySelector("use").setAttribute("href", resolved === "dark" ? "#icon-sun" : "#icon-moon");
  setTip(button, resolved === "dark" ? S.tipThemeLight : S.tipThemeDark, "theme");
}

// toggleTheme は Light と Dark を入れ替える（FR-070, UI-090）。
export function toggleTheme() {
  applyTheme(state.theme === "dark" ? "light" : "dark");

  // ここで初めて「利用者が選んだ」ことになる（FR-071）。この印が立つまで
  // 設定にはテーマを書かず、OS 設定への追従を残す（IMP-303）。
  state.themeExplicit = true;
  saveConfig();

  // 図の保存の枚を閉じる（色の初めの値は表示中のテーマで、図も描き直される）。**保存の途中なら閉じない**（作り始めた
  // 画像のまま。UI-058, FR-123, IMP-254。4.116.0）
  if (!isPngSaving()) closePngPanel(false);

  // 生 HTML の <picture> を選び直させる（FR-022, IMP-226。BUG-100）
  switchPictures($("markdown"), state.theme);

  // Mermaid と PlantUML と WaveDrom は配色を自前で持つため引き直す（IMP-231, IMP-234, IMP-243, DSP-370）。
  // **await しない。** 描画を待って画面全体の切り替えを遅らせない。
  //
  // **描画の世代は 1 つだけ進め、すべてに同じ番号を渡す**（IMP-230）。それぞれで進めると、後に
  // 呼んだほうが先に呼んだほうの描画を止める。前の描画（文書の描画や前の切り替え）は止まる。
  //
  // **描き直した図にも原寸表示を当て直す**（media.js の onDiagramSettled。FR-121, DSP-370）。
  //
  // **描き直しが終わったら行番号の置き直しを頼む**（IMP-243, IMP-267。4.116.0）。描き直しの間は高さを固定している
  // （DSP-370）ため、本文の大きさの変化では気づけないことがある（FR-028）。
  //
  // **描き終えるまで、読んでいた所を保つ**（IMP-267, DSP-350。4.196.0）。前の描画を止めて描き直すので、見出しへ移った直後（図を描いている
  // 途中）の切り替えでは、描いていなかった図の分だけ本文が伸びる。
  keepReadingPosition(() => redrawDiagrams($("markdown"), startDrawing()).then(requestLineNumbers));
}
