// githubview.js — GitHub view の切り替え（IMP-269。FR-072, UI-027, MD-003, DSP-024。4.131.0）。
//
// **本文を挿し直さず、Go も呼ばない**（AR-031。設定の保存だけ）。見た目は #app の data-view と github.css が持ち、ここは属性と
// ボタンと「出すもの」（PlantUML と WaveDrom の原文・Front Matter の表・表の元の順・数式にしない `$…$`）を合わせ、図の描き直しを起動する。
//
// **自前のモジュールのうち state.js・strings.js・refs.js・util.js・toolbar.js・linenumbers.js・readpos.js・lazy.js・
// tablesort.js・frontmatter.js・githublinks.js・githubmath.js（4.204.0）・codeview.js（4.186.0）だけを import する**（IMP-200）。
// **このモジュールに依存するのは main.js だけ**で、ほかのモジュールは state.gitHubView を読む（lazy.js などが import すると
// 循環する）。検索・図の保存の枚・編集欄・修飾のボタン・本文ペインへのフォーカスは deps で受ける。

import { diagramLook, saveConfig, state } from "./state.js";
import { isOwnRef } from "./refs.js";
import { $, withoutTransitions } from "./util.js";
import { requestLineNumbers } from "./linenumbers.js";
import { keepReadingPosition } from "./readpos.js";
import { drawMath, plantUMLSource, switchDiagramView, waveDromSource } from "./lazy.js";
import { suspendSort } from "./tablesort.js";
import { applyFrontMatter, syncFrontMatterButton } from "./frontmatter.js";
import { applyGitHubLinks, inGitHubLink } from "./githublinks.js";
import { applyGitHubMath, refreshItemMarkers } from "./githubmath.js";
import { resumeCodeViews, suspendCodeViews } from "./codeview.js";

const NO_DEPS = {
  closeSearch() {},
  closePngPanel() {},
  isPngSaving: () => false,
  refuseIfEditing: () => false,
  updateFormatButtons() {},
  focusViewer() {},
  closeDiagramStyle() {},
  syncDiagramStyleButton() {},
};

// SOURCE_KINDS は GitHub view の間はコードのまま見せる図（FR-072）。器・原文・理由の行のクラスと、原文の pre を作り直す関数
// （描き直しで原文を戻すのと同じもの。IMP-269）。Go が拒んだ PlantUML（data-puml-error）も対象にする（理由の行を隠す）。
const SOURCE_KINDS = [
  { kind: "plantuml", blocks: ".code-block[data-plantuml], .code-block[data-puml-error]", name: "plantuml", make: plantUMLSource },
  { kind: "wavedrom", blocks: ".code-block[data-wavedrom]", name: "wavedrom", make: waveDromSource },
];

// HIDDEN_WHEN_ON は、入れると隠れる本文の中の部品（並べ替えのボタン、PlantUML と WaveDrom の描いた図とその右上の図のボタン。
// DSP-024）。中にフォーカスがあれば、隠す前に本文ペインへ移す（IMP-269 の手順 2。BUG-036 と同じ形）。
const HIDDEN_WHEN_ON = [
  ".sort-btn",
  ":is(.code-block[data-plantuml], .code-block[data-wavedrom]) > :is(.plantuml-rendered, .wavedrom-rendered)",
  ":is(.code-block[data-plantuml], .code-block[data-wavedrom]) > .media-actions > :is(.media-btn-actual, .media-btn-expand, .media-btn-png, .media-btn-code)",
].join(", ");

// HIDDEN_WHEN_OFF は、切ると隠れる本文の中の部品のうち、CSS が隠すもの（別名を使った YAML の原文と、生 HTML の <pre><code>
// （4.230.0）のコピーボタン。既定の表示では components.css が隠す。4.161.0）。中にフォーカスがあれば、隠す前に本文ペインへ移す。
// hidden で隠す部品（TOML の本文の部分・別名の理由の行）は、applyFrontMatter が移す。
const HIDDEN_WHEN_OFF = ":is(.front-matter > .front-matter-source, .raw-code) > .copy-btn";

let deps = NO_DEPS;

// initGitHubView は #app の data-view とボタンを state.gitHubView に合わせる（IMP-211。**最初の renderDocument より前に呼ぶ**）。
// given: { closeSearch, closePngPanel(byUser), isPngSaving, refuseIfEditing, updateFormatButtons, focusViewer,
// closeDiagramStyle(byUser), syncDiagramStyleButton }（後の 2 つは 4.169.0）。
export function initGitHubView(given) {
  deps = { ...NO_DEPS, ...given };
  syncView();
}

// toggleGitHubView はボタンと Ctrl+Shift+G の共通の入口（IMP-244, IMP-269 の手順 1〜8）。いつも true（既定の動作を止める）。
//
// **文書の切り替えでも、同じ文書の再描画でもない**（FR-072）——編集モード・原寸表示・開いた折りたたみは触らないので保たれる。
// 文書が無い・状態画面・画像ファイルなどでも切り替えられ、設定とボタンと data-view だけが変わる。
export function toggleGitHubView() {
  // 1. 編集欄が開いていれば拒む（表の行と図の中身が入れ替わるため。FR-140）
  if (deps.refuseIfEditing()) return true;

  // 2. Markdown の文書なら検索を閉じる（PlantUML の原文などの文字が増減する。FR-080）。保存の途中でなければ図の保存の枚を
  //    閉じる（テーマの切り替えと同じ。IMP-254）。これから隠す・淡色にする部品からフォーカスを移す（切るときは、CSS が隠す
  //    コピーボタン。4.161.0）
  const root = $("markdown");
  const markdown = isMarkdown();
  if (markdown) deps.closeSearch();
  if (!deps.isPngSaving()) deps.closePngPanel(false);
  // 入れるときは図の見た目の枚も閉じる（ボタンが淡色になる。UI-028。4.169.0）。枚の中のフォーカスは本文ペインへ移る
  if (!state.gitHubView) deps.closeDiagramStyle(false);
  if (hidesFocus(root, markdown)) deps.focusViewer();

  // 3. 反転し、読んでいた所を動かさずに 4〜7 を行う（FR-072）。図の描き直しの Promise を返す——2 つの表示では図の高さが
  //    違い、描き終えるたびに下の本文が動く（IMP-267 の keepReadingPosition が、終わるまで同じ所へ戻す）
  state.gitHubView = !state.gitHubView;
  keepReadingPosition(() => {
    // 4. data-view とボタン（トランジションを止める。IMP-243 と同じ）
    withoutTransitions(syncView);
    // 5. Markdown の文書の、出すものを合わせる
    let undrawn = false;
    if (markdown) {
      applyFrontMatter(root);
      applyGitHubLinks(root);
      undrawn = applyGitHubMath(root); // まだ描いていない数式（BUG-143）と、描き直す数式（BUG-145）
      refreshItemMarkers(root); // 項目の印（BUG-174）
      suspendSort(state.gitHubView);
      // コードの表示の図は、いったん図に戻してから合わせ、終えたら当て直す（FR-124, IMP-257。4.186.0）
      suspendCodeViews(root);
      applySourceView(root);
      resumeCodeViews();
    }
    // 6. 行番号の置き直し（本文の書体と行の高さが変わる。列の幅は測り直さない——列は #markdown の外にある。DSP-130）
    requestLineNumbers();
    // 7. 図の描き直し（待たない。lazy.js の switchDiagramView を 1 回だけ）。描き終えたら行番号をもう一度（高さを固定して
    //    描き直すため、大きさの変化で気づけないことがある。IMP-243）。**Markdown の文書と Mermaid ファイルだけ**——図と画像の
    //    ファイル・状態画面は見せ方が変わらず、呼ぶと描画の世代が進んで、描いている途中の図を捨てて描き直す（4.149.0）
    if (!state.doc || !["markdown", "mermaid"].includes(state.doc.kind)) return undefined;
    const draws = [switchDiagramView(root, state.doc.needsMermaid === true)];
    if (undrawn) draws.push(drawMath(root));
    return Promise.all(draws).then(requestLineNumbers);
  });

  // 8. 設定に保存する（UI-110）
  saveConfig();
  return true;
}

// applySourceView は、描いた PlantUML と WaveDrom の図と原文の見せ方を、state.gitHubView に合わせる（IMP-269）。Markdown の
// 文書だけで呼ぶ（呼び出し側が見る）。**renderDocument からは呼ばない**——GitHub view の間に描いた文書は、手順 8 の描画が
// PlantUML と WaveDrom を飛ばすので、原文の pre がそのまま見えている（IMP-230）。
//
//   入れる: 描いた器（描いている印の無いもの）に hidden を付け、その前に原文の pre を作り直して置く。理由の行を隠す
//   切る:   作った pre を取り除いて器の hidden を外す。**描いたときの見え方（テーマ）が今と違えば器を捨てて pre を残す**（手順 7 の
//           描画が、まだ描いていない図として今のテーマで描く）。理由の行を見せる
//
// **鍵の合うブロックだけを触る**（isOwnRef。生 HTML の偽のブロックは描かれていない。NFR-030）。描いている印（data-pending）の
// 付いた PlantUML の器は描き終えていない（原文が出たまま）ので触らない——世代が変わり、描き終えたら外れる（IMP-233）。
export function applySourceView(root) {
  const on = state.gitHubView;

  for (const { kind, blocks, name, make } of SOURCE_KINDS) {
    for (const block of root.querySelectorAll(blocks)) {
      if (!isOwnRef(block, kind)) continue;

      const error = block.querySelector(`:scope > .${name}-error`);
      if (error) error.hidden = on;

      const box = block.querySelector(`:scope > .${name}-rendered:not([data-pending])`);
      if (!box) continue;

      const made = box.previousElementSibling;
      const pre = made && made.matches(`pre.${name}-source`) ? made : null;

      if (on) {
        if (pre || box.hidden) continue;
        box.before(make(block));
        box.hidden = true;
      } else if (pre && box.hidden) {
        if (box.dataset.drawnLook !== diagramLook()) box.remove();
        else {
          pre.remove();
          box.hidden = false;
        }
      }
    }
  }
}

// syncView は #app の data-view とボタンの状態を合わせる（IMP-269 の「ボタンの状態」）。GitHub view のボタンの aria-pressed、
// Front Matter のボタン（入れている間は淡色・押していない見た目・Table のツールチップ。frontmatter.js）、文字色のボタン
// （入れている間は淡色。format.js の canColor）、図の見た目のボタン（同じく淡色。diagramstyle.js。4.169.0）。
function syncView() {
  const app = $("app");
  if (state.gitHubView) app.dataset.view = "github";
  else delete app.dataset.view;

  $("btn-githubview").setAttribute("aria-pressed", String(state.gitHubView));
  syncFrontMatterButton();
  deps.updateFormatButtons();
  deps.syncDiagramStyleButton();
}

// hidesFocus は、これからの切り替えで隠れる・淡色になる・動かす部品にフォーカスがあるかを返す。入れるときは Front Matter と文字色と
// 図の見た目のボタンと本文の中の HIDDEN_WHEN_ON、切るときは本文の中の HIDDEN_WHEN_OFF。本文の中の部品が隠れるのは Markdown の文書だけ。
function hidesFocus(root, markdown) {
  const active = document.activeElement;
  if (!active || active === document.body) return false;
  if (markdown && root.contains(active) && inGitHubLink(active)) return true; // 中の a を動かすとフォーカスが外れる（BUG-093）
  if (state.gitHubView) return markdown && root.contains(active) && active.closest(HIDDEN_WHEN_OFF) !== null;
  if (["btn-frontmatter", "btn-color", "btn-diagramstyle"].includes(active.id)) return true;
  return markdown && root.contains(active) && active.closest(HIDDEN_WHEN_ON) !== null;
}

// isMarkdown は表示中の文書が Markdown かを返す（GitHub view が本文に効くのは Markdown の文書だけ。FR-072）。
function isMarkdown() {
  return state.doc !== null && state.doc.kind === "markdown";
}
